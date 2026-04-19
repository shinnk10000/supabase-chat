package cmd

import (
	"github.com/shinnk10000/supabase-chat/internal/config"
	"github.com/spf13/cobra"
)

var (
	flagUser    string
	flagRoom    string
	flagVerbose bool
)

func Execute() error {
	return newRootCmd().Execute()
}

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:     "supabase-chat",
		Aliases: []string{"sc"},
		Short:   "Terminal chat client for Supabase Realtime",
		Long:    "A standard Go CLI for send/watch/doctor/interactive Supabase chat workflows. Short aliases: s/w/i/d.",
	}

	rootCmd.PersistentFlags().StringVarP(&flagUser, "user", "u", config.DefaultUser, "chat user id")
	rootCmd.PersistentFlags().StringVarP(&flagRoom, "room", "r", config.DefaultRoom, "chat room id")
	rootCmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "verbose logs for send/watch")

	rootCmd.AddCommand(newSendCmd())
	rootCmd.AddCommand(newWatchCmd())
	rootCmd.AddCommand(newDoctorCmd())
	rootCmd.AddCommand(newInteractiveCmd())

	return rootCmd
}
