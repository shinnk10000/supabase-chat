package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shinnk10000/supabase-chat/internal/chat"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.applyWindowSize(msg)
		return m, nil

	case incomingMsg:
		return m, m.applyIncomingMessage(msg)

	case watchErrMsg:
		m.applyWatchErr(msg)
		return m, nil

	case sentMsg:
		m.applySentMessage(msg)
		return m, nil

	case tea.KeyMsg:
		if msg.Paste {
			return m, m.applyPasteInput(msg)
		}
		if updated, cmd, handled := m.handleScrollKey(msg); handled {
			return updated, cmd
		}
		if updated, cmd, handled := m.handleKeyMsg(msg); handled {
			return updated, cmd
		}

	case tea.MouseMsg:
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) applyWindowSize(msg tea.WindowSizeMsg) {
	viewportWidth := max(minViewportWidth, msg.Width-transcriptScrollbarWidth)
	m.windowW = msg.Width
	m.input.SetWidth(max(minViewportWidth, msg.Width-inputWidthPadding))
	m.input.SetHeight(inputHeightRows)

	headerHeight, footerHeight := layoutHeights(msg.Width, m.room, m.user, m.status, m.input, len(m.lines), m.verbose)
	viewportHeight := max(minViewportHeight, msg.Height-headerHeight-footerHeight-layoutSectionGapRows)

	m.viewport.Width = viewportWidth
	m.viewport.Height = viewportHeight
	if !m.ready {
		m.ready = true
	}
	m.syncViewport()
}

func (m *model) applyIncomingMessage(msg incomingMsg) tea.Cmd {
	if m.shouldSkipMessage(msg.Message) {
		return waitIncoming(m.messages)
	}
	m.appendChatMessage(msg.Message, isOwnMessage(m.user, msg.Message))
	m.syncViewport()
	return waitIncoming(m.messages)
}

func (m *model) applyWatchErr(msg watchErrMsg) {
	if msg.Err != nil {
		m.status = "watch error: " + msg.Err.Error()
	}
}

func (m *model) applySentMessage(msg sentMsg) {
	if msg.Err != nil {
		m.status = "send error: " + msg.Err.Error()
		return
	}
	m.appendChatMessage(msg.Message, true)
	m.syncViewport()
	m.status = "sent"
}

func (m *model) applyPasteInput(msg tea.KeyMsg) tea.Cmd {
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

func (m *model) handleScrollKey(msg tea.KeyMsg) (tea.Model, tea.Cmd, bool) {
	switch msg.String() {
	case "pgup":
		m.viewport.ViewUp()
		return *m, nil, true
	case "pgdown":
		m.viewport.ViewDown()
		return *m, nil, true
	case "home":
		m.viewport.GotoTop()
		return *m, nil, true
	case "end":
		m.viewport.GotoBottom()
		return *m, nil, true
	case "ctrl+u":
		m.viewport.HalfViewUp()
		return *m, nil, true
	case "ctrl+d":
		m.viewport.HalfViewDown()
		return *m, nil, true
	}

	return *m, nil, false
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
	return *m, sendMessageCmd(m.service, payload)
}
