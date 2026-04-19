package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestRootCommandHasShortAliases(t *testing.T) {
	root := newRootCmd()

	assertHasAlias(t, root.Aliases, "sc")

	send := findSubcommand(root, "send")
	watch := findSubcommand(root, "watch")
	doctor := findSubcommand(root, "doctor")
	interactive := findSubcommand(root, "interactive")

	if send == nil || watch == nil || doctor == nil || interactive == nil {
		t.Fatalf("expected send/watch/doctor/interactive commands to be registered")
	}

	assertHasAlias(t, send.Aliases, "s")
	assertHasAlias(t, watch.Aliases, "w")
	assertHasAlias(t, doctor.Aliases, "d")
	assertHasAlias(t, interactive.Aliases, "i")
}

func findSubcommand(root *cobra.Command, name string) *cobra.Command {
	for _, command := range root.Commands() {
		if command.Name() == name {
			return command
		}
	}
	return nil
}

func assertHasAlias(t *testing.T, aliases []string, want string) {
	t.Helper()
	for _, alias := range aliases {
		if alias == want {
			return
		}
	}
	t.Fatalf("expected alias %q in %v", want, aliases)
}
