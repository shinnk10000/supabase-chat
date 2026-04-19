package cmd

import "testing"

func TestNormalizeSendMessage(t *testing.T) {
	got := normalizeSendMessage("line1\\nline2")
	if got != "line1\nline2" {
		t.Fatalf("expected newline conversion, got %q", got)
	}

	if normalizeSendMessage("   ") != "" {
		t.Fatalf("expected empty result for blank message")
	}
}
