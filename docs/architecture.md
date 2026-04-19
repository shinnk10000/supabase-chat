# Supabase Chat CLI Architecture

## 1. Purpose and Scope
This document describes the current runtime architecture of the Supabase terminal chat CLI.

User-facing command groups:
- send
- watch
- interactive
- doctor

Primary goals:
- stable delivery for send
- resilient receive path for watch
- predictable keyboard behavior in TUI
- graceful behavior when realtime infrastructure is degraded

## 2. Top-Level Layout
- main.go: entrypoint
- cmd/: cobra command and flags
- internal/config/: config and local state
- internal/supabase/: rest/realtime integration
- internal/tui/: interactive model, update, render, command handling
- internal/chat/: message domain model
- supabase.sql: idempotent schema reset/bootstrap

## 3. Configuration and Local State
Config priority:
1. environment variables
2. .env files
3. internal defaults

State file:
- ~/.supabase-chat.local

Persisted values:
- last_user_id
- last_room_id
- updated_at

## 4. CLI Runtime Architecture
Root command:
- use: supabase-chat
- alias: sc

Subcommands:
- send (s)
- watch (w)
- interactive (i)
- doctor (d)

Global flags:
- -u, --user
- -r, --room
- -v, --verbose

Command flags:
- send: -m, --massage, --message
- watch: -d, --duration

## 5. Supabase Integration
### 5.1 Send path (REST)
- validates room/user/body
- inserts into public.messages via PostgREST
- returns inserted representation

### 5.2 Watch path (Realtime + fallback)
Primary:
- recent room history preload (ordered by created_at)
- websocket join to realtime:public:messages
- room filter
- heartbeat and decode pipeline

Failure handling:
- join timeout/error detection
- bounded retries with backoff
- fallback to REST polling when realtime is unavailable

### 5.3 Doctor path
- env visibility
- config validation
- API reachability
- select query validation

## 6. Interactive TUI Architecture
Framework:
- bubbletea
- bubbles/textarea
- bubbles/viewport
- lipgloss

### 6.1 File split
- internal/tui/tui.go
  - model structure, runtime bootstrap, Init
- internal/tui/tui_update.go
  - Update loop, key handling, submit flow
- internal/tui/tui_commands.go
  - slash commands (/help, /clear, /nick, /room, /quit)
- internal/tui/tui_view.go
  - header/viewport/footer rendering and styles
- internal/tui/tui_history.go
  - input history append/up/down behavior
- internal/tui/tui_stream.go
  - watch/send command helpers and message dedupe tracking

### 6.2 Key behavior
- Enter: send
- Ctrl+J: newline
- Ctrl+S: send (fallback)
- Ctrl+L: clear transcript
- Up/Down: input history navigation
- PgUp/PgDn: transcript page scroll
- Home/End: transcript top/bottom
- Mouse wheel: transcript scroll
- Esc/Ctrl+C: quit

### 6.3 Paste-aware behavior
Current implementation uses Bubble Tea v1 paste metadata (`KeyMsg.Paste`) to avoid accidental submit on multiline paste:
- when paste is active, key events are routed to textarea update
- pasted newlines are treated as input content, not immediate send

### 6.4 Viewport scroll behavior
- manual transcript scroll position is preserved when new messages arrive
- auto-follow to bottom is applied only when the viewport was already at bottom
- right-side scrollbar is rendered to indicate transcript position

### 6.5 Shift+Enter note
Shift+Enter is not guaranteed across terminals/multiplexers.
Many environments deliver Shift+Enter indistinguishably from Enter, so it is not used as a primary newline key.

## 7. Dependency Baseline
- Go: 1.24+
- bubbletea: v1.3.10
- bubbles: v0.16.1
- lipgloss: v1.1.0

## 8. Testing and Validation
Current tests cover:
- command wiring/aliases
- realtime parsing/behavior
- TUI alignment and slash commands
- history navigation (Up/Down)
- clear behavior (Ctrl+L)
- newline behavior (Ctrl+J)
- submit behavior (Ctrl+S)
- paste-aware enter behavior

Recommended smoke checks:
1. go test ./...
2. go build ./...
3. go run . interactive -u <user> -r <room>
4. paste multiline text and confirm it does not auto-send per line
