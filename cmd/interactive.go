package cmd

import (
	"context"
	"fmt"

	"github.com/shinnk10000/supabase-chat/internal/tui"
	"github.com/spf13/cobra"
)

func newInteractiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "interactive",
		Aliases: []string{"i"},
		Short:   "Run interactive TUI chat",
		RunE: func(cmd *cobra.Command, args []string) error {
			runtime, err := buildRuntime(cmd, true)
			if err != nil {
				return err
			}
			if runtime.Verbose {
				fmt.Printf("interactive start room=%s user=%s\n", runtime.Room, runtime.User)
			}
			return tui.Run(context.Background(), runtime.Service, runtime.User, runtime.Room, runtime.Verbose)
		},
	}
}
