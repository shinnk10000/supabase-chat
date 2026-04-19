package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/lipgloss"
	"github.com/shinnk10000/supabase-chat/internal/chat"
)

func (m model) View() string {
	if !m.ready {
		return "loading..."
	}

	header := renderHeader(m.viewport.Width, m.room, m.user, m.status)
	footer := renderFooter(m.viewport.Width, m.input, len(m.lines), m.verbose)
	return header + "\n" + m.viewport.View() + "\n" + footer
}

func (m *model) syncViewport() {
	if !m.ready {
		return
	}
	rendered := make([]string, 0, len(m.lines))
	for _, line := range m.lines {
		rendered = append(rendered, alignChatLine(line.Text, line.Own, line.System, m.viewport.Width))
	}
	m.viewport.SetContent(strings.Join(rendered, "\n"))
	m.viewport.GotoBottom()
}

func formatMessage(message chat.Message) string {
	ts := message.CreatedAt.Format("2006-01-02 15:04:05")
	if ts == "0001-01-01T00:00:00Z" {
		ts = time.Now().Format("2006-01-02 15:04:05")
	}
	name := strings.TrimSpace(message.UserID)
	if name == "" {
		name = "unknown"
	}
	body := strings.TrimSpace(message.Body)
	if body == "" {
		body = "(empty message)"
	}

	return fmt.Sprintf("%s / @%s\n%s", ts, name, body)
}

func isOwnMessage(currentUser string, message chat.Message) bool {
	return strings.TrimSpace(currentUser) != "" && strings.TrimSpace(currentUser) == strings.TrimSpace(message.UserID)
}

func alignChatLine(text string, own bool, system bool, width int) string {
	if width <= 0 {
		return text
	}

	if system {
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Italic(true)
		return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(style.Render(text))
	}

	bubbleWidth := width * 3 / 4
	if bubbleWidth < 24 {
		bubbleWidth = width
	}

	bubbleStyle := lipgloss.NewStyle().
		MaxWidth(bubbleWidth).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder())

	if own {
		bubbleStyle = bubbleStyle.
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("236")).
			BorderForeground(lipgloss.Color("243"))
	} else {
		bubbleStyle = bubbleStyle.
			Foreground(lipgloss.Color("250")).
			Background(lipgloss.Color("235")).
			BorderForeground(lipgloss.Color("240"))
	}

	bubble := bubbleStyle.Render(text)

	container := lipgloss.NewStyle().Width(width)
	if own {
		return container.Align(lipgloss.Left).Render(bubble)
	}
	return container.Align(lipgloss.Right).Render(bubble)
}

func renderHeader(width int, room, user, status string) string {
	base := lipgloss.NewStyle().
		Width(width).
		Padding(0, 1).
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("255"))

	title := lipgloss.NewStyle().Bold(true).Render("supabase-chat")
	meta := lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Render(fmt.Sprintf("room=%s user=%s", room, user))
	badge := statusBadge(status)

	line := lipgloss.JoinHorizontal(lipgloss.Left, title, "  ", meta, "  ", badge)
	separator := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(strings.Repeat("-", max(width, 1)))
	return base.Render(line) + "\n" + separator
}

func renderFooter(width int, input textarea.Model, lineCount int, verbose bool) string {
	counter := fmt.Sprintf("%d/%d", input.Length(), input.CharLimit)
	mode := "normal"
	if verbose {
		mode = "verbose"
	}

	inputBox := lipgloss.NewStyle().
		Width(width).
		Padding(0, 1).
		BorderTop(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		Render(input.View())

	meta := lipgloss.NewStyle().
		Width(width).
		Padding(0, 1).
		Foreground(lipgloss.Color("247")).
		Render(fmt.Sprintf("messages=%d chars=%s mode=%s", lineCount, counter, mode))

	hint := lipgloss.NewStyle().
		Width(width).
		Padding(0, 1).
		Foreground(lipgloss.Color("244")).
		Render("Enter/Ctrl+S: send | Ctrl+J: newline | Up/Down: history | Ctrl+L: clear | Esc: quit")

	return inputBox + "\n" + meta + "\n" + hint
}

func statusBadge(status string) string {
	st := strings.TrimSpace(strings.ToLower(status))
	style := lipgloss.NewStyle().
		Padding(0, 1).
		Foreground(lipgloss.Color("255")).
		Background(lipgloss.Color("34"))

	if strings.Contains(st, "error") {
		style = style.Background(lipgloss.Color("160"))
	} else if strings.Contains(st, "sending") {
		style = style.Background(lipgloss.Color("172"))
	}

	return style.Render(status)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
