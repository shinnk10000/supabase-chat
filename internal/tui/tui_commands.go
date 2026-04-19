package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) handleSlashCommand(input string) (bool, bool, tea.Cmd) {
	if !strings.HasPrefix(strings.TrimSpace(input), "/") {
		return false, false, nil
	}

	parts := strings.Fields(strings.TrimSpace(input))
	if len(parts) == 0 {
		return true, false, nil
	}

	command := strings.ToLower(parts[0])
	switch command {
	case "/help":
		m.lines = append(m.lines,
			renderedLine{Text: "commands: /help /clear /quit /room <name> /nick <name>", System: true},
			renderedLine{Text: "keys: Enter/Ctrl+S send, Ctrl+J newline, Up/Down history, PgUp/PgDn scroll, Home/End jump, Ctrl+L clear, Esc quit", System: true},
		)
		m.status = "help"
		return true, false, nil
	case "/clear":
		m.clearTranscript("cleared")
		return true, false, nil
	case "/quit", "/exit":
		m.status = "bye"
		return true, true, nil
	case "/nick":
		if len(parts) < 2 {
			m.lines = append(m.lines, renderedLine{Text: "usage: /nick <name>", System: true})
			m.status = "invalid nick"
			return true, false, nil
		}
		newNick := strings.TrimSpace(strings.Join(parts[1:], " "))
		if newNick == "" {
			m.lines = append(m.lines, renderedLine{Text: "usage: /nick <name>", System: true})
			m.status = "invalid nick"
			return true, false, nil
		}
		oldNick := m.user
		m.user = newNick
		m.lines = append(m.lines, renderedLine{Text: fmt.Sprintf("nick changed: %s -> %s", oldNick, m.user), System: true})
		m.status = "nick changed"
		return true, false, nil
	case "/room":
		if len(parts) < 2 {
			m.lines = append(m.lines, renderedLine{Text: "usage: /room <name>", System: true})
			m.status = "invalid room"
			return true, false, nil
		}
		newRoom := strings.TrimSpace(parts[1])
		if newRoom == "" {
			m.lines = append(m.lines, renderedLine{Text: "usage: /room <name>", System: true})
			m.status = "invalid room"
			return true, false, nil
		}
		if newRoom == m.room {
			m.lines = append(m.lines, renderedLine{Text: fmt.Sprintf("already in room: %s", m.room), System: true})
			m.status = "same room"
			return true, false, nil
		}
		oldRoom := m.room
		m.room = newRoom
		m.lines = append(m.lines, renderedLine{Text: fmt.Sprintf("room changed: %s -> %s", oldRoom, m.room), System: true})
		m.status = "room changed"
		return true, false, m.restartWatch()
	default:
		m.lines = append(m.lines, renderedLine{Text: "unknown command: " + command, System: true})
		m.status = "unknown command"
		return true, false, nil
	}
}

func (m *model) restartWatch() tea.Cmd {
	if m.service == nil {
		return nil
	}
	if m.watchCancel != nil {
		m.watchCancel()
	}
	watchCtx, watchCancel := context.WithCancel(m.ctx)
	m.watchCancel = watchCancel
	m.messages, m.errs = m.service.WatchMessages(watchCtx, m.room, m.verbose)
	return tea.Batch(waitIncoming(m.messages), waitWatchErr(m.errs))
}

func (m *model) clearTranscript(status string) {
	m.lines = []renderedLine{}
	m.status = status
}
