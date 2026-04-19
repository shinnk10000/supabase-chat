package chat

import "time"

// Message is the canonical chat payload shared across CLI, API, and realtime layers.
type Message struct {
	ID        string    `json:"id,omitempty"`
	Room      string    `json:"room"`
	UserID    string    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

func (m Message) Display() string {
	ts := m.CreatedAt.Format(time.RFC3339)
	if ts == "0001-01-01T00:00:00Z" {
		ts = time.Now().Format(time.RFC3339)
	}
	return ts + " [" + m.Room + "] " + m.UserID + ": " + m.Body
}
