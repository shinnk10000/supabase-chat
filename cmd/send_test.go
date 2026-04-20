package cmd

import (
	"strings"
	"testing"

	"github.com/shinnk10000/supabase-chat/internal/chat"
)

func TestNormalizeSendMessage(t *testing.T) {
	got := normalizeSendMessage("line1\\nline2")
	if got != "line1\nline2" {
		t.Fatalf("expected newline conversion, got %q", got)
	}

	if normalizeSendMessage("   ") != "" {
		t.Fatalf("expected empty result for blank message")
	}
}

func TestValidateSendMessage(t *testing.T) {
	if _, err := validateSendMessage("   "); err == nil {
		t.Fatalf("expected error for empty message")
	}

	tooLong := strings.Repeat("가", chat.MaxBodyChars+1)
	if _, err := validateSendMessage(tooLong); err == nil {
		t.Fatalf("expected error for oversized message")
	}

	valid, err := validateSendMessage("hello\\nworld")
	if err != nil {
		t.Fatalf("expected valid message, got error: %v", err)
	}
	if valid != "hello\nworld" {
		t.Fatalf("expected newline-expanded message, got %q", valid)
	}
}
