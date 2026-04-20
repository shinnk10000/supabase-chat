package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func newWatchCmd() *cobra.Command {
	var duration time.Duration

	cmd := &cobra.Command{
		Use:     "watch",
		Aliases: []string{"w"},
		Short:   "Watch realtime messages",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWithRuntime(cmd, func(runtime *runtimeContext) error {
				ctx, cancel := context.WithTimeout(commandContext(cmd), duration)
				defer cancel()

				messages, errs := runtime.Service.WatchMessages(ctx, runtime.Room, runtime.Verbose)
				if runtime.Verbose {
					fmt.Printf("watch start room=%s user=%s duration=%s\n", runtime.Room, runtime.User, duration)
				}

				for messages != nil || errs != nil {
					select {
					case message, ok := <-messages:
						if !ok {
							messages = nil
							continue
						}
						fmt.Println(message.Display())
					case err, ok := <-errs:
						if !ok {
							errs = nil
							continue
						}
						return err
					case <-ctx.Done():
						if runtime.Verbose {
							fmt.Println("watch finished")
						}
						return nil
					}
				}

				if runtime.Verbose {
					fmt.Println("watch finished")
				}
				return nil
			})
		},
	}

	cmd.Flags().DurationVarP(&duration, "duration", "d", 30*time.Second, "watch duration")
	return cmd
}
