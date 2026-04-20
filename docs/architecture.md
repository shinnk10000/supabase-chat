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
- cmd/: cobra command/flags and explicit subcommand registration
- internal/config/: config and local state
- internal/supabase/: rest/realtime integration, watch fallback policy, API error mapping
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

Subcommand registration:
- root command builds subcommands through explicit factory list
- registration is handled by a dedicated helper for deterministic wiring and isolated tests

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
- send: -m, --message
- watch: -d, --duration

## 5. Supabase Integration
### 5.1 Send path (REST)
- normalizes and validates room/user/body in domain layer
- uses sentinel validation errors from chat domain (room/user/body required)
- inserts into public.messages via PostgREST
- returns inserted representation

### 5.2 Watch path (Realtime + fallback)
Primary:
- recent room history preload (ordered by created_at)
- websocket join to realtime:public:messages
- room filter
- heartbeat and decode pipeline
- dedupe by message id across preload/realtime/fallback streams

Failure handling:
- join timeout/error detection
- bounded realtime retries with exponential backoff (defaults: base 1s, max 8s)
- fallback to REST polling when realtime is unavailable
- polling query failures do not terminate watch immediately; polling interval backs off (defaults: 2s -> max 10s) and resets on successful query
- context cancellation is checked in all streaming phases; output/error channels are closed when watch goroutine exits

Current watch default policy:
- preload limit: 200
- realtime failure limit before fallback: 2
- poll query limit: 100
- poll since overlap: 2 seconds

### 5.3 Doctor path
- env visibility
- config validation
- API reachability
- select query validation
- API reachability maps auth failures and unexpected status codes to sentinel errors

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
  - Update dispatcher and focused state-transition helpers (window/apply incoming/apply sent/apply error)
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
- explicit root subcommand registration helper
- realtime parsing/behavior
- watch cancellation channel-close behavior
- realtime/polling backoff helper behavior
- API reachability error mapping (unauthorized/unexpected status)
- TUI alignment and slash commands
- history navigation (Up/Down)
- clear behavior (Ctrl+L)
- newline behavior (Ctrl+J)
- submit behavior (Ctrl+S)
- paste-aware enter behavior

Recommended smoke checks:
1. go test ./...
2. go build ./...
3. go run . watch -v -d 20s -u <user> -r <unique-room>
4. while watch is running, go run . send -v -u <user> -r <unique-room> -m "smoke"
5. verify watch prints the sent message and exits gracefully on timeout
6. go run . interactive -u <user> -r <room>
7. paste multiline text and confirm it does not auto-send per line
