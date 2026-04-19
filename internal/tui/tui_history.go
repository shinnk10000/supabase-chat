package tui

import "strings"

func (m *model) appendHistory(value string) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return
	}
	if len(m.history) == 0 || m.history[len(m.history)-1] != trimmed {
		m.history = append(m.history, trimmed)
	}
	m.historyIndex = len(m.history)
	m.historyDraft = ""
}

func (m *model) historyUp() {
	if len(m.history) == 0 {
		return
	}
	if m.historyIndex == len(m.history) {
		m.historyDraft = m.input.Value()
	}
	if m.historyIndex > 0 {
		m.historyIndex--
	}
	m.input.SetValue(m.history[m.historyIndex])
	m.input.CursorEnd()
}

func (m *model) historyDown() {
	if len(m.history) == 0 {
		return
	}
	if m.historyIndex < len(m.history)-1 {
		m.historyIndex++
		m.input.SetValue(m.history[m.historyIndex])
		m.input.CursorEnd()
		return
	}
	if m.historyIndex == len(m.history)-1 {
		m.historyIndex = len(m.history)
		m.input.SetValue(m.historyDraft)
		m.input.CursorEnd()
	}
}
