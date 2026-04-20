package cmd

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shinnk10000/supabase-chat/internal/chat"
	"github.com/spf13/cobra"
)

func newSendCmd() *cobra.Command {
	var messageFlag string

	cmd := &cobra.Command{
		Use:     "send",
		Aliases: []string{"s"},
		Short:   "Send one chat message",
		RunE: func(cmd *cobra.Command, args []string) error {
			message, err := validateSendMessage(messageFlag)
			if err != nil {
				return err
			}

			runtime, err := buildRuntime(cmd)
			if err != nil {
				return err
			}

			sent, err := runtime.Service.SendMessage(chat.Message{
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

	cmd.Flags().StringVarP(&messageFlag, "message", "m", "", "message body")
	return cmd
}

func normalizeSendMessage(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	return strings.ReplaceAll(trimmed, "\\n", "\n")
}

func validateSendMessage(raw string) (string, error) {
	message := normalizeSendMessage(raw)
	if message == "" {
		return "", errors.New("message is required: use -m or --message")
	}
	if utf8.RuneCountInString(message) > chat.MaxBodyChars {
		return "", fmt.Errorf("message is too long: max %d characters", chat.MaxBodyChars)
	}
	return message, nil
}
