package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shinnk10000/supabase-chat/internal/chat"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		headerHeight := 2
		footerHeight := 7
		if !m.ready {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - headerHeight - footerHeight
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - headerHeight - footerHeight
		}
		m.input.SetWidth(max(10, msg.Width-4))
		m.input.SetHeight(4)
		m.syncViewport()
		return m, nil

	case incomingMsg:
		if m.shouldSkipMessage(msg.Message) {
			return m, waitIncoming(m.messages)
		}
		m.trackMessageID(msg.Message)
		m.lines = append(m.lines, renderedLine{Text: formatMessage(msg.Message), Own: isOwnMessage(m.user, msg.Message), System: false})
		m.syncViewport()
		return m, waitIncoming(m.messages)

	case watchErrMsg:
		if msg.Err != nil {
			m.status = "watch error: " + msg.Err.Error()
		}
		return m, nil

	case sentMsg:
		if msg.Err != nil {
			m.status = "send error: " + msg.Err.Error()
			return m, nil
		}
		m.trackMessageID(msg.Message)
		m.lines = append(m.lines, renderedLine{Text: formatMessage(msg.Message), Own: true, System: false})
		m.syncViewport()
		m.status = "sent"
		return m, nil

	case tea.KeyMsg:
		if updated, cmd, handled := m.handleKeyMsg(msg); handled {
			return updated, cmd
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd, bool) {
	switch msg.String() {
	case "ctrl+c", "esc":
		m.cancel()
		return *m, tea.Quit, true
	case "ctrl+s":
		updated, cmd := m.submitCurrentInput()
		return updated, cmd, true
	case "ctrl+l":
		m.clearTranscript("cleared")
		m.syncViewport()
		return *m, nil, true
	case "ctrl+j":
		m.input.InsertRune('\n')
		return *m, nil, true
	case "up":
		m.historyUp()
		return *m, nil, true
	case "down":
		m.historyDown()
		return *m, nil, true
	case "enter":
		updated, cmd := m.submitCurrentInput()
		return updated, cmd, true
	}

	return *m, nil, false
}

func (m *model) submitCurrentInput() (tea.Model, tea.Cmd) {
	value := m.input.Value()
	body := strings.TrimSpace(value)
	if body == "" {
		return *m, nil
	}

	m.appendHistory(value)

	if handled, quit, cmd := m.handleSlashCommand(body); handled {
		m.input.SetValue("")
		m.syncViewport()
		if quit {
			m.cancel()
			return *m, tea.Quit
		}
		return *m, cmd
	}

	m.input.SetValue("")
	m.status = "sending..."
	payload := chat.Message{Room: m.room, UserID: m.user, Body: body}
	return *m, sendMessageCmd(m.ctx, m.service, payload)
}
