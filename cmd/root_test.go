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

func TestRegisterRootSubcommands(t *testing.T) {
	root := &cobra.Command{Use: "root"}
	factories := []func() *cobra.Command{
		func() *cobra.Command { return &cobra.Command{Use: "alpha"} },
		func() *cobra.Command { return &cobra.Command{Use: "beta"} },
	}

	registerRootSubcommands(root, factories...)

	if findSubcommand(root, "alpha") == nil || findSubcommand(root, "beta") == nil {
		t.Fatalf("expected explicit registration helper to add all subcommands")
	}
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
