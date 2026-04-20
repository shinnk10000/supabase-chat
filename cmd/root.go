package cmd

import (
	"github.com/shinnk10000/supabase-chat/internal/config"
	"github.com/spf13/cobra"
)

var rootSubcommandFactories = []func() *cobra.Command{
	newSendCmd,
	newWatchCmd,
	newDoctorCmd,
	newInteractiveCmd,
}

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

	rootCmd.PersistentFlags().StringP("user", "u", config.DefaultUser, "chat user id")
	rootCmd.PersistentFlags().StringP("room", "r", config.DefaultRoom, "chat room id")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose logs for send/watch")

	registerRootSubcommands(rootCmd, rootSubcommandFactories...)

	return rootCmd
}

func registerRootSubcommands(root *cobra.Command, factories ...func() *cobra.Command) {
	for _, factory := range factories {
		root.AddCommand(factory())
	}
}
