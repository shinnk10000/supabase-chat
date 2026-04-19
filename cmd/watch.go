package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var (
	flagDuration time.Duration
)

func newWatchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "watch",
		Aliases: []string{"w"},
		Short:   "Watch realtime messages",
		RunE: func(cmd *cobra.Command, args []string) error {
			runtime, err := buildRuntime(cmd, true)
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), flagDuration)
			defer cancel()

			messages, errs := runtime.Service.WatchMessages(ctx, runtime.Room, runtime.Verbose)
			if runtime.Verbose {
				fmt.Printf("watch start room=%s user=%s duration=%s\n", runtime.Room, runtime.User, flagDuration)
			}

			for {
				select {
				case message, ok := <-messages:
					if !ok {
						messages = nil
						if errs == nil {
							return nil
						}
						continue
					}
					fmt.Println(message.Display())
				case err, ok := <-errs:
					if !ok {
						errs = nil
						if messages == nil {
							return nil
						}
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
		},
	}

	cmd.Flags().DurationVarP(&flagDuration, "duration", "d", 30*time.Second, "watch duration")
	return cmd
}
