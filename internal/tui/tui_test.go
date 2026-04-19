package tui

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"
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

func TestPastedEnterDoesNotSubmit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	m.input.SetValue("/clear")

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter, Paste: true})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m1.status != "connected" {
		t.Fatalf("expected no submit during paste enter, got status=%q", m1.status)
	}
	if m1.input.Value() != "/clear\n" {
		t.Fatalf("expected pasted enter to insert newline, got %q", m1.input.Value())
	}
}

func TestViewportScrollKeys(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	m.ready = true
	m.viewport.Width = 80
	m.viewport.Height = 6
	for i := 0; i < 80; i++ {
		m.lines = append(m.lines, renderedLine{Text: fmt.Sprintf("line %d", i), System: true})
	}
	m.syncViewport()

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyHome})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m1.viewport.YOffset != 0 {
		t.Fatalf("expected home to go top, got offset=%d", m1.viewport.YOffset)
	}

	updated, _ = m1.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m2, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m2.viewport.YOffset == 0 {
		t.Fatalf("expected pgdown to scroll down")
	}

	updated, _ = m2.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m3, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if !m3.viewport.AtBottom() {
		t.Fatalf("expected end to go bottom")
	}
}

func TestIncomingMessageKeepsManualScrollPosition(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)
	m.ready = true
	m.viewport.Width = 80
	m.viewport.Height = 6
	for i := 0; i < 60; i++ {
		m.lines = append(m.lines, renderedLine{Text: fmt.Sprintf("line %d", i), System: true})
	}
	m.syncViewport()
	m.viewport.GotoTop()

	updated, _ := m.Update(incomingMsg{Message: chat.Message{ID: "new-1", UserID: "other", Body: "hello"}})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if m1.viewport.YOffset != 0 {
		t.Fatalf("expected manual top scroll position to be preserved, got offset=%d", m1.viewport.YOffset)
	}
	if m1.viewport.AtBottom() {
		t.Fatalf("expected to remain away from bottom after incoming message while manually scrolled")
	}
}

func TestRenderViewportScrollbar(t *testing.T) {
	v := viewport.New(40, 8)
	lines := make([]string, 0, 80)
	for i := 0; i < 80; i++ {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	v.SetContent(strings.Join(lines, "\n"))
	v.SetYOffset(30)

	bar := stripANSI(renderViewportScrollbar(v))
	parts := strings.Split(bar, "\n")
	if len(parts) != 8 {
		t.Fatalf("expected scrollbar height 8, got %d", len(parts))
	}
	if !strings.Contains(bar, "█") {
		t.Fatalf("expected scrollbar thumb to be rendered")
	}
}

func TestWrapTextHard(t *testing.T) {
	input := "1234567890ABCDEFG"
	wrapped := wrapTextHard(input, 8)
	parts := strings.Split(wrapped, "\n")
	if len(parts) != 3 {
		t.Fatalf("expected 3 wrapped lines, got %d", len(parts))
	}
	for _, p := range parts {
		if runewidth.StringWidth(p) > 8 {
			t.Fatalf("expected wrapped chunk display width <= 8, got %q", p)
		}
	}
}

func TestWrapTextHardKorean(t *testing.T) {
	input := strings.Repeat("가", 10)
	wrapped := wrapTextHard(input, 8)
	parts := strings.Split(wrapped, "\n")
	if len(parts) != 3 {
		t.Fatalf("expected 3 wrapped lines for korean text, got %d", len(parts))
	}
	for _, p := range parts {
		if runewidth.StringWidth(p) > 8 {
			t.Fatalf("expected korean wrapped chunk display width <= 8, got %q", p)
		}
	}
}

func TestAlignChatLineWrapsLongUnbrokenText(t *testing.T) {
	long := strings.Repeat("X", 240)
	rendered := stripANSI(alignChatLine(long, false, false, 40))
	if !strings.Contains(rendered, "\n") {
		t.Fatalf("expected long unbroken chat text to wrap across lines")
	}
}

func TestAlignChatLineWrapsLongKoreanText(t *testing.T) {
	long := strings.Repeat("한", 160)
	rendered := stripANSI(alignChatLine(long, false, false, 40))
	if !strings.Contains(rendered, "\n") {
		t.Fatalf("expected long korean chat text to wrap across lines")
	}
}

func TestWindowSizeLayoutDoesNotClipHeader(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel(ctx, cancel, cancel, nil, "shinnk", "general", make(chan chat.Message), make(chan error), false)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m1, ok := updated.(model)
	if !ok {
		t.Fatalf("expected updated model type")
	}

	headerHeight, footerHeight := layoutHeights(80, m1.room, m1.user, m1.status, m1.input, len(m1.lines), m1.verbose)
	want := max(minViewportHeight, 24-headerHeight-footerHeight-layoutSectionGapRows)
	if m1.viewport.Height != want {
		t.Fatalf("expected viewport height=%d from dynamic layout, got %d", want, m1.viewport.Height)
	}
}

func stripANSI(s string) string {
	re := regexp.MustCompile("\\x1b\\[[0-9;]*m")
	return re.ReplaceAllString(s, "")
}
