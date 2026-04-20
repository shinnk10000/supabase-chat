package supabaseclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/shinnk10000/supabase-chat/internal/chat"
	"github.com/shinnk10000/supabase-chat/internal/config"
	supabase "github.com/supabase-community/supabase-go"
)

type Service struct {
	cfg        config.AppConfig
	client     *supabase.Client
	httpClient *http.Client
	watchCfg   watchConfig
}

func NewService(cfg config.AppConfig) (*Service, error) {
	if err := cfg.ValidateRuntime(); err != nil {
		return nil, err
	}
	client, err := supabase.NewClient(cfg.SupabaseURL, cfg.EffectiveKey(), nil)
	if err != nil {
		return nil, fmt.Errorf("create supabase client: %w", err)
	}

	return &Service{
		cfg:    cfg,
		client: client,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		watchCfg: defaultWatchConfig(),
	}, nil
}

func (s *Service) SendMessage(msg chat.Message) (chat.Message, error) {
	msg = chat.NormalizeForSend(msg)
	if err := chat.ValidateForSend(msg); err != nil {
		return chat.Message{}, err
	}

	payload := map[string]string{
		"room":    msg.Room,
		"user_id": msg.UserID,
		"body":    msg.Body,
	}

	data, _, err := s.client.
		From("messages").
		Insert(payload, false, "", "representation", "").
		Execute()
	if err != nil {
		return chat.Message{}, fmt.Errorf("insert message: %w", err)
	}

	var inserted []chat.Message
	if err := json.Unmarshal(data, &inserted); err != nil {
		return chat.Message{}, fmt.Errorf("decode inserted message: %w", err)
	}
	if len(inserted) == 0 {
		return chat.Message{}, fmt.Errorf("supabase returned empty insert response")
	}
	if inserted[0].CreatedAt.IsZero() {
		inserted[0].CreatedAt = time.Now().UTC()
	}

	return inserted[0], nil
}

func (s *Service) CheckAPIReachability(ctx context.Context) (int, error) {
	endpoint, err := s.buildRESTURL("messages")
	if err != nil {
		return 0, err
	}
	query := endpoint.Query()
	query.Set("select", "id")
	query.Set("limit", "1")
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("apikey", s.cfg.EffectiveKey())
	req.Header.Set("Authorization", "Bearer "+s.cfg.EffectiveKey())

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return 0, fmt.Errorf("drain response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return resp.StatusCode, fmt.Errorf("%w: %d", ErrSupabaseUnauthorized, resp.StatusCode)
		}
		return resp.StatusCode, fmt.Errorf("%w: %d", ErrSupabaseUnexpectedCode, resp.StatusCode)
	}
	return resp.StatusCode, nil
}

func (s *Service) ValidateSelect() (int64, error) {
	_, count, err := s.client.
		From("messages").
		Select("id", "exact", false).
		Limit(1, "").
		Execute()
	if err != nil {
		return 0, fmt.Errorf("select validation failed: %w", err)
	}
	return count, nil
}

func (s *Service) buildRESTURL(table string) (*url.URL, error) {
	base, err := url.Parse(s.cfg.SupabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse supabase url: %w", err)
	}
	base.Path = path.Join(base.Path, "rest", "v1", table)
	return base, nil
}
