package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/shinnk10000/supabase-chat/internal/chat"
	supabaseclient "github.com/shinnk10000/supabase-chat/internal/supabase"
)

type renderedLine struct {
	Text   string
	Own    bool
	System bool
}

type incomingMsg struct {
	Message chat.Message
}

type watchErrMsg struct {
	Err error
}

type sentMsg struct {
	Message chat.Message
	Err     error
}

type model struct {
	ctx         context.Context
	cancel      context.CancelFunc
	watchCancel context.CancelFunc
	service     *supabaseclient.Service
	user        string
	room        string

	messages <-chan chat.Message
	errs     <-chan error

	input    textarea.Model
	viewport viewport.Model
	ready    bool
	lines    []renderedLine
	seenIDs  map[string]struct{}
	status   string
	verbose  bool
}

func Run(ctx context.Context, service *supabaseclient.Service, user, room string, verbose bool) error {
	baseCtx, cancel := context.WithCancel(ctx)
	watchCtx, watchCancel := context.WithCancel(baseCtx)
	messages, errs := service.WatchMessages(watchCtx, room, verbose)

	m := newModel(baseCtx, cancel, watchCancel, service, user, room, messages, errs, verbose)
	program := tea.NewProgram(m, tea.WithAltScreen())
	_, err := program.Run()
	cancel()
	return err
}

func newModel(
	ctx context.Context,
	cancel context.CancelFunc,
	watchCancel context.CancelFunc,
	service *supabaseclient.Service,
	user string,
	room string,
	messages <-chan chat.Message,
	errs <-chan error,
	verbose bool,
) model {
	input := textarea.New()
	input.Placeholder = "Type message. Enter sends, Shift+Enter inserts newline."
	input.Prompt = "┃ "
	input.ShowLineNumbers = false
	input.CharLimit = 4000
	input.SetHeight(4)
	input.Focus()

	return model{
		ctx:         ctx,
		cancel:      cancel,
		watchCancel: watchCancel,
		service:     service,
		user:        user,
		room:        room,
		messages:    messages,
		errs:        errs,
		input:       input,
		viewport:    viewport.New(0, 0),
		status:      "connected",
		lines:       []renderedLine{},
		seenIDs:     map[string]struct{}{},
		verbose:     verbose,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(waitIncoming(m.messages), waitWatchErr(m.errs))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		headerHeight := 2
		footerHeight := 7
		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-headerHeight-footerHeight)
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
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancel()
			return m, tea.Quit
		case "shift+enter":
			m.input.InsertRune('\n')
			return m, nil
		case "enter":
			return m.submitCurrentInput()
		}

		if strings.HasPrefix(msg.String(), "shift+") && strings.HasSuffix(msg.String(), "enter") {
			m.input.InsertRune('\n')
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) submitCurrentInput() (tea.Model, tea.Cmd) {
	body := strings.TrimSpace(m.input.Value())
	if body == "" {
		return *m, nil
	}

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

func sendMessageCmd(ctx context.Context, service *supabaseclient.Service, message chat.Message) tea.Cmd {
	return func() tea.Msg {
		sent, err := service.SendMessage(ctx, message)
		return sentMsg{Message: sent, Err: err}
	}
}
