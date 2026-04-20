package supabaseclient

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shinnk10000/supabase-chat/internal/chat"
)

func TestToRealtimeWebSocketURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "https URL", input: "https://hhkmiyqvktwtkkjnaeqc.supabase.co", want: "wss://hhkmiyqvktwtkkjnaeqc.supabase.co/realtime/v1/websocket?apikey=test-key&vsn=1.0.0"},
		{name: "http URL", input: "http://localhost:54321", want: "ws://localhost:54321/realtime/v1/websocket?apikey=test-key&vsn=1.0.0"},
		{name: "invalid", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toRealtimeWebSocketURL(tt.input, "test-key")
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for input %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("project ref mismatch: got %q want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeRealtimeMessage(t *testing.T) {
	t.Run("postgres_changes data.new payload", func(t *testing.T) {
		raw := []byte(`{"topic":"realtime:public:messages","event":"postgres_changes","payload":{"data":{"eventType":"INSERT","new":{"id":"1","room":"general","user_id":"alice","body":"hello"}}}}`)
		message, ok, err := decodeRealtimeMessage(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ok {
			t.Fatalf("expected payload to be accepted")
		}
		if message.Body != "hello" || message.UserID != "alice" {
			t.Fatalf("unexpected message decoded: %+v", message)
		}
	})

	t.Run("postgres_changes record payload", func(t *testing.T) {
		raw := []byte(`{"topic":"realtime:public:messages","event":"postgres_changes","payload":{"type":"INSERT","record":{"id":"2","room":"general","user_id":"bob","body":"hi"}}}`)
		message, ok, err := decodeRealtimeMessage(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ok {
			t.Fatalf("expected payload to be accepted")
		}
		if message.Body != "hi" || message.UserID != "bob" {
			t.Fatalf("unexpected message decoded: %+v", message)
		}
	})

	t.Run("postgres_changes data.record payload", func(t *testing.T) {
		raw := []byte(`{"topic":"realtime:public:messages","event":"postgres_changes","payload":{"data":{"type":"INSERT","record":{"id":"3","room":"general","user_id":"carol","body":"from data.record"}}}}`)
		message, ok, err := decodeRealtimeMessage(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ok {
			t.Fatalf("expected payload to be accepted")
		}
		if message.Body != "from data.record" || message.UserID != "carol" {
			t.Fatalf("unexpected message decoded: %+v", message)
		}
	})

	t.Run("non postgres event", func(t *testing.T) {
		raw := []byte(`{"topic":"realtime:public:messages","event":"phx_reply","payload":{"status":"ok"}}`)
		_, ok, err := decodeRealtimeMessage(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ok {
			t.Fatalf("expected non-postgres event to be ignored")
		}
	})
}

func TestEmitUniqueMessage(t *testing.T) {
	ctx := context.Background()
	out := make(chan chat.Message, 4)
	seen := map[string]struct{}{}

	first := chat.Message{ID: "1", Body: "hello"}
	if !emitUniqueMessage(ctx, out, seen, first) {
		t.Fatalf("expected first message to emit")
	}
	if len(out) != 1 {
		t.Fatalf("expected one emitted message, got %d", len(out))
	}

	duplicate := chat.Message{ID: "1", Body: "hello again"}
	if !emitUniqueMessage(ctx, out, seen, duplicate) {
		t.Fatalf("duplicate should be treated as successful no-op")
	}
	if len(out) != 1 {
		t.Fatalf("expected duplicate id to be skipped")
	}

	withoutID := chat.Message{Body: "no id"}
	if !emitUniqueMessage(ctx, out, seen, withoutID) {
		t.Fatalf("expected message without id to emit")
	}
	if len(out) != 2 {
		t.Fatalf("expected message without id to be delivered")
	}
}

func TestPollMessagesRequiresRoom(t *testing.T) {
	service := &Service{}
	err := service.pollMessages(context.Background(), "   ", make(chan chat.Message), map[string]struct{}{}, time.Now().UTC(), false)
	if err == nil {
		t.Fatalf("expected room validation error")
	}
	if !errors.Is(err, chat.ErrRoomRequired) {
		t.Fatalf("expected ErrRoomRequired, got %v", err)
	}
}

func TestWatchMessagesContextCanceledClosesChannels(t *testing.T) {
	service := &Service{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	messages, errs := service.WatchMessages(ctx, "general", false)

	select {
	case _, ok := <-messages:
		if ok {
			t.Fatalf("expected messages channel to be closed")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("timed out waiting for messages channel close")
	}

	select {
	case _, ok := <-errs:
		if ok {
			t.Fatalf("expected errs channel to be closed")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("timed out waiting for errs channel close")
	}
}

func TestExponentialBackoffCapsAtMax(t *testing.T) {
	got := exponentialBackoff(time.Second, 10, 8*time.Second)
	if got != 8*time.Second {
		t.Fatalf("expected capped backoff 8s, got %s", got)
	}
}
