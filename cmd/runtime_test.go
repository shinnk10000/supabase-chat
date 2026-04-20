package cmd

import (
	"context"
	"testing"

	"github.com/spf13/cobra"
)

type testContextKey string

func TestCommandContextFallback(t *testing.T) {
	if got := commandContext(nil); got == nil {
		t.Fatalf("expected non-nil context for nil command")
	}

	cmd := &cobra.Command{}
	if got := commandContext(cmd); got == nil {
		t.Fatalf("expected non-nil context for command without context")
	}
}

func TestCommandContextUsesCommandContext(t *testing.T) {
	parent := context.WithValue(context.Background(), testContextKey("key"), "value")
	cmd := &cobra.Command{}
	cmd.SetContext(parent)

	got := commandContext(cmd)
	if got != parent {
		t.Fatalf("expected command context to be returned")
	}
}
