package tui

import (
	"context"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/shinnk10000/supabase-chat/internal/chat"
	supabaseclient "github.com/shinnk10000/supabase-chat/internal/supabase"
)

const (
	transcriptScrollbarWidth = 1
	minViewportWidth         = 10
	minViewportHeight        = 3
	inputWidthPadding        = 4
	inputHeightRows          = 6
	layoutSectionGapRows     = 0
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
	windowW  int
	ready    bool
	lines    []renderedLine
	seenIDs  map[string]struct{}
	status   string
	verbose  bool

	history      []string
	historyIndex int
	historyDraft string
}

func Run(ctx context.Context, service *supabaseclient.Service, user, room string, verbose bool) error {
	baseCtx, cancel := context.WithCancel(ctx)
	watchCtx, watchCancel := context.WithCancel(baseCtx)
	messages, errs := service.WatchMessages(watchCtx, room, verbose)

	m := newModel(baseCtx, cancel, watchCancel, service, user, room, messages, errs, verbose)
	program := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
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
	input.Placeholder = "Type message. Enter sends, Ctrl+J inserts newline."
	input.Prompt = "┃ "
	input.ShowLineNumbers = false
	input.CharLimit = chat.MaxBodyChars
	input.SetHeight(inputHeightRows)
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
		history:     []string{},
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(waitIncoming(m.messages), waitWatchErr(m.errs))
}
