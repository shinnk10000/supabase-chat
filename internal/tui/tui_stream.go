package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shinnk10000/supabase-chat/internal/chat"
	supabaseclient "github.com/shinnk10000/supabase-chat/internal/supabase"
)

func (m *model) trackMessageID(message chat.Message) {
	id := strings.TrimSpace(message.ID)
	if id == "" {
		return
	}
	m.seenIDs[id] = struct{}{}
}

func (m model) shouldSkipMessage(message chat.Message) bool {
	id := strings.TrimSpace(message.ID)
	if id == "" {
		return false
	}
	_, exists := m.seenIDs[id]
	return exists
}

func (m *model) appendChatMessage(message chat.Message, own bool) {
	m.trackMessageID(message)
	m.lines = append(m.lines, renderedLine{Text: formatMessage(message), Own: own, System: false})
}

func waitIncoming(messages <-chan chat.Message) tea.Cmd {
	return func() tea.Msg {
		message, ok := <-messages
		if !ok {
			return watchErrMsg{Err: nil}
		}
		return incomingMsg{Message: message}
	}
}

func waitWatchErr(errs <-chan error) tea.Cmd {
	return func() tea.Msg {
		err, ok := <-errs
		if !ok {
			return watchErrMsg{Err: nil}
		}
		return watchErrMsg{Err: err}
	}
}

func sendMessageCmd(service *supabaseclient.Service, message chat.Message) tea.Cmd {
	return func() tea.Msg {
		sent, err := service.SendMessage(message)
		return sentMsg{Message: sent, Err: err}
	}
}
