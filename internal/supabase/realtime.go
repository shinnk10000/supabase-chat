package supabaseclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shinnk10000/supabase-chat/internal/chat"
	postgrest "github.com/supabase-community/postgrest-go"
)

type realtimeEnvelope struct {
	Topic   string          `json:"topic"`
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
	Ref     string          `json:"ref"`
}

const (
	realtimeTopicMessages = "realtime:public:messages"
	phoenixTopic          = "phoenix"
	phoenixJoinEvent      = "phx_join"
	phoenixLeaveEvent     = "phx_leave"
	phoenixReplyEvent     = "phx_reply"
	heartbeatEvent        = "heartbeat"
	postgresChangesEvent  = "postgres_changes"
)

const (
	defaultPreloadLimit            = 200
	defaultRealtimeFailureLimit    = 2
	defaultRealtimeRetryBase       = time.Second
	defaultRealtimeRetryMax        = 8 * time.Second
	defaultPollBaseInterval        = 2 * time.Second
	defaultPollMaxInterval         = 10 * time.Second
	defaultPollQueryLimit          = 100
	defaultPollSinceOverlapSeconds = 2
)

type watchConfig struct {
	preloadLimit         int
	realtimeFailureLimit int
	realtimeRetryBase    time.Duration
	realtimeRetryMax     time.Duration
	pollBaseInterval     time.Duration
	pollMaxInterval      time.Duration
	pollQueryLimit       int
}

func defaultWatchConfig() watchConfig {
	return watchConfig{
		preloadLimit:         defaultPreloadLimit,
		realtimeFailureLimit: defaultRealtimeFailureLimit,
		realtimeRetryBase:    defaultRealtimeRetryBase,
		realtimeRetryMax:     defaultRealtimeRetryMax,
		pollBaseInterval:     defaultPollBaseInterval,
		pollMaxInterval:      defaultPollMaxInterval,
		pollQueryLimit:       defaultPollQueryLimit,
	}
}

func (s *Service) WatchMessages(ctx context.Context, room string, verbose bool) (<-chan chat.Message, <-chan error) {
	messages := make(chan chat.Message, 64)
	errs := make(chan error, 1)

	go func() {
		defer close(messages)
		defer close(errs)

		if ctx.Err() != nil {
			return
		}

		seenIDs := map[string]struct{}{}
		preloaded, preloadErr := s.loadRecentMessages(room, s.watchCfg.preloadLimit)
		if preloadErr != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "[history] preload failed: %v\n", preloadErr)
			}
		} else {
			for _, message := range preloaded {
				if !emitUniqueMessage(ctx, messages, seenIDs, message) {
					return
				}
			}
		}

		if err := s.watchLoop(ctx, room, messages, seenIDs, verbose); err != nil {
			if !isContextDone(err) {
				select {
				case errs <- err:
				case <-ctx.Done():
				}
			}
		}
	}()

	return messages, errs
}

func (s *Service) watchLoop(ctx context.Context, room string, out chan<- chat.Message, seenIDs map[string]struct{}, verbose bool) error {
	consecutiveFailures := 0
	startedAt := time.Now().UTC()

	for {
		if ctx.Err() != nil {
			return nil
		}

		err := s.watchOnce(ctx, room, out, seenIDs, verbose)
		if err == nil {
			return nil
		}
		if isContextDone(err) {
			return nil
		}

		consecutiveFailures++
		if verbose {
			fmt.Fprintf(os.Stderr, "[realtime] watch attempt failed: %v\n", err)
		}

		if consecutiveFailures >= s.watchCfg.realtimeFailureLimit {
			if verbose {
				fmt.Fprintln(os.Stderr, "[realtime] falling back to REST polling")
			}
			return s.pollMessages(ctx, room, out, seenIDs, startedAt, verbose)
		}

		backoff := exponentialBackoff(s.watchCfg.realtimeRetryBase, consecutiveFailures, s.watchCfg.realtimeRetryMax)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff):
		}
	}
}

func (s *Service) watchOnce(ctx context.Context, room string, out chan<- chat.Message, seenIDs map[string]struct{}, verbose bool) error {
	wsURL, err := toRealtimeWebSocketURL(s.cfg.SupabaseURL, s.cfg.EffectiveKey())
	if err != nil {
		return err
	}

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return fmt.Errorf("connect realtime websocket: %w", err)
	}
	defer conn.Close()

	var refCounter int64 = 1
	nextRef := func() string {
		return strconv.FormatInt(atomic.AddInt64(&refCounter, 1), 10)
	}

	joinPayload := map[string]interface{}{
		"config": map[string]interface{}{
			"broadcast": map[string]bool{"self": false},
			"presence":  map[string]string{"key": ""},
			"postgres_changes": []map[string]string{{
				"event":  "INSERT",
				"schema": "public",
				"table":  "messages",
				"filter": fmt.Sprintf("room=eq.%s", room),
			}},
		},
		"access_token": s.cfg.EffectiveKey(),
	}

	joinMessage := map[string]interface{}{
		"topic":   realtimeTopicMessages,
		"event":   phoenixJoinEvent,
		"payload": joinPayload,
		"ref":     nextRef(),
	}
	if err := conn.WriteJSON(joinMessage); err != nil {
		return fmt.Errorf("join realtime channel: %w", err)
	}

	readRaw := make(chan []byte, 32)
	readErr := make(chan error, 1)
	stopReader := make(chan struct{})
	defer close(stopReader)
	go func() {
		for {
			select {
			case <-stopReader:
				return
			default:
			}

			_, payload, err := conn.ReadMessage()
			if err != nil {
				select {
				case readErr <- err:
				case <-stopReader:
				}
				return
			}

			select {
			case readRaw <- payload:
			case <-stopReader:
				return
			}
		}
	}()

	heartbeatTicker := time.NewTicker(25 * time.Second)
	defer heartbeatTicker.Stop()
	joinTimer := time.NewTimer(6 * time.Second)
	defer joinTimer.Stop()
	joined := false

	for {
		select {
		case <-ctx.Done():
			if err := conn.WriteJSON(map[string]interface{}{
				"topic":   realtimeTopicMessages,
				"event":   phoenixLeaveEvent,
				"payload": map[string]string{},
				"ref":     nextRef(),
			}); err != nil && verbose {
				fmt.Fprintf(os.Stderr, "[realtime] leave write failed: %v\n", err)
			}
			if err := conn.WriteControl(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
				time.Now().Add(2*time.Second),
			); err != nil && verbose {
				fmt.Fprintf(os.Stderr, "[realtime] close control write failed: %v\n", err)
			}
			return nil

		case <-heartbeatTicker.C:
			heartbeat := map[string]interface{}{
				"topic":   phoenixTopic,
				"event":   heartbeatEvent,
				"payload": map[string]string{},
				"ref":     nextRef(),
			}
			if err := conn.WriteJSON(heartbeat); err != nil {
				return fmt.Errorf("send heartbeat: %w", err)
			}

		case raw := <-readRaw:
			if verbose {
				fmt.Fprintf(os.Stderr, "[realtime] %s\n", string(raw))
			}
			if !joined {
				if reason, hasJoinError := decodePhoenixJoinError(raw); hasJoinError {
					return fmt.Errorf("join realtime channel failed: %s", reason)
				}
				if isJoinAck(raw) {
					joined = true
					continue
				}
				continue
			}
			if reason, hasJoinError := decodePhoenixJoinError(raw); hasJoinError {
				return fmt.Errorf("join realtime channel failed: %s", reason)
			}
			message, ok, err := decodeRealtimeMessage(raw)
			if err != nil {
				if verbose {
					fmt.Fprintf(os.Stderr, "[realtime] decode error: %v\n", err)
				}
				continue
			}
			if !ok {
				continue
			}
			if strings.TrimSpace(message.Room) == "" {
				message.Room = room
			}
			if !emitUniqueMessage(ctx, out, seenIDs, message) {
				return nil
			}

		case err := <-readErr:
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("realtime read failed: %w", err)

		case <-joinTimer.C:
			if !joined {
				return fmt.Errorf("join realtime channel timed out")
			}
		}
	}
}

func (s *Service) pollMessages(ctx context.Context, room string, out chan<- chat.Message, seenIDs map[string]struct{}, startedAt time.Time, verbose bool) error {
	if strings.TrimSpace(room) == "" {
		return chat.ErrRoomRequired
	}

	interval := s.watchCfg.pollBaseInterval
	timer := time.NewTimer(interval)
	defer timer.Stop()

	since := startedAt.Add(-defaultPollSinceOverlapSeconds * time.Second).UTC().Format(time.RFC3339Nano)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			messages, err := s.queryRoomMessages(room, since, s.watchCfg.pollQueryLimit)
			if err != nil {
				if verbose {
					fmt.Fprintf(os.Stderr, "[poll] query failed: %v\n", err)
				}
				interval = nextBackoffInterval(interval, s.watchCfg.pollBaseInterval, s.watchCfg.pollMaxInterval)
				resetTimer(timer, interval)
				continue
			}

			interval = s.watchCfg.pollBaseInterval

			for _, message := range messages {
				if !emitUniqueMessage(ctx, out, seenIDs, message) {
					return nil
				}
			}

			resetTimer(timer, interval)
		}
	}
}

func (s *Service) loadRecentMessages(room string, limit int) ([]chat.Message, error) {
	messages, err := s.queryRoomMessages(room, "", limit)
	if err != nil {
		return nil, fmt.Errorf("load recent messages: %w", err)
	}

	return messages, nil
}

func (s *Service) queryRoomMessages(room, since string, limit int) ([]chat.Message, error) {
	if strings.TrimSpace(room) == "" {
		return nil, chat.ErrRoomRequired
	}
	if limit <= 0 {
		limit = defaultPreloadLimit
	}

	query := s.client.
		From("messages").
		Select("id,room,user_id,body,created_at", "", false).
		Eq("room", room)

	if strings.TrimSpace(since) != "" {
		query = query.Gte("created_at", since)
	}

	var messages []chat.Message
	_, err := query.
		Order("created_at", &postgrest.OrderOpts{Ascending: true}).
		Limit(limit, "").
		ExecuteTo(&messages)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func emitUniqueMessage(ctx context.Context, out chan<- chat.Message, seenIDs map[string]struct{}, message chat.Message) bool {
	id := strings.TrimSpace(message.ID)
	if id != "" {
		if _, exists := seenIDs[id]; exists {
			return true
		}
		seenIDs[id] = struct{}{}
	}

	select {
	case out <- message:
		return true
	case <-ctx.Done():
		return false
	}
}

func decodeRealtimeMessage(raw []byte) (chat.Message, bool, error) {
	var envelope realtimeEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return chat.Message{}, false, err
	}
	if envelope.Event != postgresChangesEvent {
		return chat.Message{}, false, nil
	}

	var pgChange struct {
		Data struct {
			EventType string       `json:"eventType"`
			Type      string       `json:"type"`
			New       chat.Message `json:"new"`
			Record    chat.Message `json:"record"`
		} `json:"data"`
	}
	if err := json.Unmarshal(envelope.Payload, &pgChange); err == nil {
		eventType := strings.TrimSpace(pgChange.Data.EventType)
		if eventType == "" {
			eventType = strings.TrimSpace(pgChange.Data.Type)
		}
		if !isInsertEventType(eventType) {
			return chat.Message{}, false, nil
		}
		if strings.TrimSpace(pgChange.Data.New.Body) != "" {
			return pgChange.Data.New, true, nil
		}
		if strings.TrimSpace(pgChange.Data.Record.Body) != "" {
			return pgChange.Data.Record, true, nil
		}
	}

	var fallback struct {
		Record chat.Message `json:"record"`
		Type   string       `json:"type"`
	}
	if err := json.Unmarshal(envelope.Payload, &fallback); err != nil {
		return chat.Message{}, false, err
	}
	if !isInsertEventType(fallback.Type) {
		return chat.Message{}, false, nil
	}
	if strings.TrimSpace(fallback.Record.Body) == "" {
		return chat.Message{}, false, nil
	}
	return fallback.Record, true, nil
}

func isInsertEventType(eventType string) bool {
	eventType = strings.TrimSpace(eventType)
	if eventType == "" {
		return true
	}
	return strings.EqualFold(eventType, "INSERT")
}

func isContextDone(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func exponentialBackoff(base time.Duration, attempt int, max time.Duration) time.Duration {
	if base <= 0 {
		base = time.Second
	}
	if max < base {
		max = base
	}
	if attempt <= 1 {
		return base
	}

	backoff := base * time.Duration(1<<uint(attempt-1))
	if backoff > max {
		return max
	}
	return backoff
}

func nextBackoffInterval(current, base, max time.Duration) time.Duration {
	if base <= 0 {
		base = time.Second
	}
	if current < base {
		current = base
	}
	if max < base {
		max = base
	}

	next := current * 2
	if next > max {
		return max
	}
	return next
}

func resetTimer(timer *time.Timer, d time.Duration) {
	if d <= 0 {
		d = time.Second
	}

	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	timer.Reset(d)
}

func toRealtimeWebSocketURL(baseURL, apiKey string) (string, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parse SUPABASE_URL: %w", err)
	}

	switch parsed.Scheme {
	case "https":
		parsed.Scheme = "wss"
	case "http":
		parsed.Scheme = "ws"
	default:
		return "", fmt.Errorf("unsupported url scheme for websocket: %s", parsed.Scheme)
	}

	parsed.Path = path.Join(parsed.Path, "realtime", "v1", "websocket")
	query := parsed.Query()
	query.Set("apikey", apiKey)
	query.Set("vsn", "1.0.0")
	parsed.RawQuery = query.Encode()

	return parsed.String(), nil
}

func decodePhoenixJoinError(raw []byte) (string, bool) {
	var envelope struct {
		Event   string `json:"event"`
		Payload struct {
			Status   string `json:"status"`
			Response struct {
				Reason string `json:"reason"`
			} `json:"response"`
		} `json:"payload"`
	}

	if err := json.Unmarshal(raw, &envelope); err != nil {
		return "", false
	}
	if envelope.Event != phoenixReplyEvent {
		return "", false
	}
	if strings.ToLower(strings.TrimSpace(envelope.Payload.Status)) != "error" {
		return "", false
	}
	reason := strings.TrimSpace(envelope.Payload.Response.Reason)
	if reason == "" {
		reason = "unknown join error"
	}
	return reason, true
}

func isJoinAck(raw []byte) bool {
	var envelope struct {
		Event   string `json:"event"`
		Topic   string `json:"topic"`
		Payload struct {
			Status string `json:"status"`
		} `json:"payload"`
	}

	if err := json.Unmarshal(raw, &envelope); err != nil {
		return false
	}
	if envelope.Event != phoenixReplyEvent {
		return false
	}
	if envelope.Topic != realtimeTopicMessages {
		return false
	}
	return strings.ToLower(strings.TrimSpace(envelope.Payload.Status)) == "ok"
}
