package chat

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxBodyChars = 4000

var (
	ErrRoomRequired        = errors.New("room is required")
	ErrUserRequired        = errors.New("user is required")
	ErrMessageBodyRequired = errors.New("message body is required")
)

// Message is the canonical chat payload shared across CLI, API, and realtime layers.
type Message struct {
	ID        string    `json:"id,omitempty"`
	Room      string    `json:"room"`
	UserID    string    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

func NormalizeForSend(message Message) Message {
	message.Room = strings.TrimSpace(message.Room)
	message.UserID = strings.TrimSpace(message.UserID)
	message.Body = strings.TrimSpace(message.Body)
	return message
}

func ValidateForSend(message Message) error {
	if strings.TrimSpace(message.Room) == "" {
		return ErrRoomRequired
	}
	if strings.TrimSpace(message.UserID) == "" {
		return ErrUserRequired
	}
	return ValidateBody(message.Body)
}

func ValidateBody(body string) error {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return ErrMessageBodyRequired
	}
	if utf8.RuneCountInString(trimmed) > MaxBodyChars {
		return fmt.Errorf("message is too long: max %d characters", MaxBodyChars)
	}
	return nil
}

func (m Message) Display() string {
	ts := m.DisplayTime().Format(time.RFC3339)
	return ts + " [" + m.Room + "] " + m.UserID + ": " + m.Body
}

func (m Message) DisplayTime() time.Time {
	if m.CreatedAt.IsZero() {
		return time.Now().UTC()
	}
	return m.CreatedAt
}
