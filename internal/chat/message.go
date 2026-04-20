package chat

import "time"

const MaxBodyChars = 4000

// Message is the canonical chat payload shared across CLI, API, and realtime layers.
type Message struct {
	ID        string    `json:"id,omitempty"`
	Room      string    `json:"room"`
	UserID    string    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at,omitempty"`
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
