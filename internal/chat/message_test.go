package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeForSend(t *testing.T) {
	message := NormalizeForSend(Message{
		Room:   "  general  ",
		UserID: "  alice  ",
		Body:   "  hello world  ",
	})

	if message.Room != "general" {
		t.Fatalf("expected trimmed room, got %q", message.Room)
	}
	if message.UserID != "alice" {
		t.Fatalf("expected trimmed user, got %q", message.UserID)
	}
	if message.Body != "hello world" {
		t.Fatalf("expected trimmed body, got %q", message.Body)
	}
}

func TestValidateBody(t *testing.T) {
	if err := ValidateBody("   "); !errors.Is(err, ErrMessageBodyRequired) {
		t.Fatalf("expected ErrMessageBodyRequired, got %v", err)
	}

	tooLong := strings.Repeat("가", MaxBodyChars+1)
	if err := ValidateBody(tooLong); err == nil {
		t.Fatalf("expected too long validation error")
	}

	if err := ValidateBody("hello"); err != nil {
		t.Fatalf("expected valid body, got %v", err)
	}
}

func TestValidateForSend(t *testing.T) {
	if err := ValidateForSend(Message{UserID: "alice", Body: "hello"}); !errors.Is(err, ErrRoomRequired) {
		t.Fatalf("expected ErrRoomRequired, got %v", err)
	}
	if err := ValidateForSend(Message{Room: "general", Body: "hello"}); !errors.Is(err, ErrUserRequired) {
		t.Fatalf("expected ErrUserRequired, got %v", err)
	}
	if err := ValidateForSend(Message{Room: "general", UserID: "alice", Body: "  "}); !errors.Is(err, ErrMessageBodyRequired) {
		t.Fatalf("expected ErrMessageBodyRequired, got %v", err)
	}
	if err := ValidateForSend(Message{Room: "general", UserID: "alice", Body: "hello"}); err != nil {
		t.Fatalf("expected valid message, got %v", err)
	}
}
