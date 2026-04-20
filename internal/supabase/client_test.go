package supabaseclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shinnk10000/supabase-chat/internal/config"
)

func TestCheckAPIReachabilityMapsUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	service := &Service{
		cfg:        config.AppConfig{SupabaseURL: server.URL, PublishableKey: "test-key"},
		httpClient: server.Client(),
	}

	_, err := service.CheckAPIReachability(context.Background())
	if err == nil {
		t.Fatalf("expected unauthorized error")
	}
	if !errors.Is(err, ErrSupabaseUnauthorized) {
		t.Fatalf("expected ErrSupabaseUnauthorized, got %v", err)
	}
}

func TestCheckAPIReachabilityMapsUnexpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	service := &Service{
		cfg:        config.AppConfig{SupabaseURL: server.URL, PublishableKey: "test-key"},
		httpClient: server.Client(),
	}

	_, err := service.CheckAPIReachability(context.Background())
	if err == nil {
		t.Fatalf("expected unexpected status error")
	}
	if !errors.Is(err, ErrSupabaseUnexpectedCode) {
		t.Fatalf("expected ErrSupabaseUnexpectedCode, got %v", err)
	}
}
