package tui

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shinnk10000/supabase-chat/internal/chat"
)

func TestIsOwnMessage(t *testing.T) {
	if !isOwnMessage("shinnk", chat.Message{UserID: "shinnk"}) {
		t.Fatalf("expected same user to be treated as own message")
	}
	if isOwnMessage("shinnk", chat.Message{UserID: "other"}) {
		t.Fatalf("expected different user to be treated as other message")
	}
}

func TestAlignChatLine(t *testing.T) {
	left := stripANSI(alignChatLine("hello", true, false, 40))
	right := stripANSI(alignChatLine("hello", false, false, 40))

	leftIndent := len(left) - len(strings.TrimLeft(left, " "))
	rightIndent := len(right) - len(strings.TrimLeft(right, " "))

	if rightIndent <= leftIndent {
		t.Fatalf("expected right-aligned message to have more leading padding: left=%d right=%d", leftIndent, rightIndent)
	}
}

func TestHandleSlashCommand(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)

	handled, quit, _ := m.handleSlashCommand("/help")
	if !handled || quit {
		t.Fatalf("/help should be handled without quitting")
	}
	if len(m.lines) == 0 {
		t.Fatalf("/help should append system lines")
	}

	handled, quit, _ = m.handleSlashCommand("/quit")
	if !handled || !quit {
		t.Fatalf("/quit should request quit")
	}
}

func TestFormatMessageUsesMetaAndBodyLines(t *testing.T) {
	message := chat.Message{
		UserID:    "shinnk",
		Body:      "hello world",
		CreatedAt: time.Date(2026, 4, 20, 12, 34, 56, 0, time.UTC),
	}

	formatted := formatMessage(message)
	lines := strings.Split(formatted, "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines (date+name/body), got %d: %q", len(lines), formatted)
	}

	if lines[0] != "2026-04-20 12:34:56 / @shinnk" {
		t.Fatalf("unexpected meta line: %q", lines[0])
	}
	if lines[1] != "hello world" {
		t.Fatalf("unexpected body line: %q", lines[1])
	}
}

func TestNickAndRoomCommands(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	handled, quit, cmd := m.handleSlashCommand("/nick neo")
	if !handled || quit {
		t.Fatalf("expected /nick to be handled without quitting")
	}
	if cmd != nil {
		t.Fatalf("expected /nick to return nil command")
	}
	if m.user != "neo" {
		t.Fatalf("expected nick change to neo, got %q", m.user)
	}

	handled, quit, cmd = m.handleSlashCommand("/room dev")
	if !handled || quit {
		t.Fatalf("expected /room to be handled without quitting")
	}
	if m.room != "dev" {
		t.Fatalf("expected room change to dev, got %q", m.room)
	}
	if cmd != nil {
		t.Fatalf("expected nil command when service is unavailable")
	}
}

func TestHistoryNavigationKeys(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	m.appendHistory("first")
	m.appendHistory("second")
	m.input.SetValue("draft")

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m1.input.Value() != "second" {
		t.Fatalf("expected first up to show latest history, got %q", m1.input.Value())
	}

	updated, _ = m1.Update(tea.KeyMsg{Type: tea.KeyUp})
	m2, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m2.input.Value() != "first" {
		t.Fatalf("expected second up to show older history, got %q", m2.input.Value())
	}

	updated, _ = m2.Update(tea.KeyMsg{Type: tea.KeyDown})
	m3, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m3.input.Value() != "second" {
		t.Fatalf("expected down to move forward in history, got %q", m3.input.Value())
	}

	updated, _ = m3.Update(tea.KeyMsg{Type: tea.KeyDown})
	m4, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m4.input.Value() != "draft" {
		t.Fatalf("expected down at latest to restore draft, got %q", m4.input.Value())
	}
}

func TestCtrlLClearsTranscript(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	m.lines = append(m.lines, renderedLine{Text: "sample", System: true})
	m.status = "busy"

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if len(m1.lines) != 0 {
		t.Fatalf("expected transcript to be cleared")
	}
	if m1.status != "cleared" {
		t.Fatalf("expected cleared status, got %q", m1.status)
	}
}

func TestCtrlJInsertsNewline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	m.input.SetValue("hello")

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlJ})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m1.input.Value() != "hello\n" {
		t.Fatalf("expected ctrl+j to append newline, got %q", m1.input.Value())
	}
}

func TestCtrlSSubmitsInput(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	m.input.SetValue("/clear")

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m1.status != "cleared" {
		t.Fatalf("expected ctrl+s submit path to execute slash command, got status=%q", m1.status)
	}
	if m1.input.Value() != "" {
		t.Fatalf("expected input to be cleared after submit, got %q", m1.input.Value())
	}
}

func stripANSI(s string) string {
	re := regexp.MustCompile("\\x1b\\[[0-9;]*m")
	return re.ReplaceAllString(s, "")
}
