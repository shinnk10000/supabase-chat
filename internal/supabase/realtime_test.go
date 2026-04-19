package supabaseclient

import "testing"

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
