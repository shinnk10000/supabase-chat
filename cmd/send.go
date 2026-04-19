package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shinnk10000/supabase-chat/internal/chat"
	"github.com/spf13/cobra"
)

var (
	flagMessage string
)

func newSendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "send",
		Aliases: []string{"s"},
		Short:   "Send one chat message",
		RunE: func(cmd *cobra.Command, args []string) error {
			message := normalizeSendMessage(flagMessage)
			if message == "" {
				return errors.New("message is required: use -m, --massage, or --message")
			}

			runtime, err := buildRuntime(cmd, true)
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			sent, err := runtime.Service.SendMessage(ctx, chat.Message{
				Room:   runtime.Room,
				UserID: runtime.User,
				Body:   message,
			})
			if err != nil {
				return err
			}

			if runtime.Verbose {
				fmt.Printf("send ok room=%s user=%s id=%s created_at=%s\n", sent.Room, sent.UserID, sent.ID, sent.CreatedAt.Format(time.RFC3339))
			} else {
				fmt.Println("sent")
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&flagMessage, "massage", "m", "", "message body")
	cmd.Flags().StringVar(&flagMessage, "message", "", "message body (alias)")
	return cmd
}

func normalizeSendMessage(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	return strings.ReplaceAll(trimmed, "\\n", "\n")
}
