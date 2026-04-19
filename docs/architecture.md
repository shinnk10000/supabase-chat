# Supabase Chat CLI Architecture

## 1. Purpose and Scope
This document describes the runtime and code architecture of the Supabase terminal chat tool.
The project provides four user-facing command groups:
- send
- watch
- interactive
- doctor

Primary goals:
- stable message delivery
- resilient message observation
- clear terminal user experience
- predictable behavior under partial infra failure

## 2. Top-Level Layout
- main.go: process entrypoint, delegates to Cobra root command
- cmd/: CLI command definitions and flag wiring
- internal/config/: config loading and local state persistence
- internal/supabase/: Supabase REST and realtime integration
- internal/tui/: interactive terminal UI model and rendering logic
- internal/chat/: chat domain model
- supabase.sql: idempotent schema reset script

## 3. Configuration Architecture
Config is loaded with priority:
1. environment variables
2. .env files
3. internal defaults

Relevant keys:
- SUPABASE_URL
- PUBLISHABLE_KEY
- SECRET_KEY
- SUPABASE_ANON_KEY (fallback alias for publishable usage)

Key points:
- URL normalization accepts host-only values and converts to https URL
- runtime validation rejects empty URL or missing API key
- config metadata tracks which env files were loaded

Source:
- internal/config/config.go

## 4. Local Session State Architecture
State is intentionally separated from config.

State file:
- ~/.supabase-chat.local

Persisted fields:
- last_user_id
- last_room_id
- updated_at

Persistence properties:
- JSON format
- atomic write (tmp file + rename)
- loaded at command start, saved during runtime build

Source:
- internal/config/state.go

## 5. CLI Command Architecture
Root command:
- use: supabase-chat
- alias: sc

Subcommands and aliases:
- send (s)
- watch (w)
- doctor (d)
- interactive (i)

Global flags:
- -u, --user
- -r, --room
- -v, --verbose

Command-specific flags:
- send: -m, --massage, --message
- watch: -d, --duration

Runtime object creation:
- cmd/runtime.go builds a runtime context
- resolves config
- resolves user/room from flags + local state
- initializes service client when required

## 6. Domain Model
Message model:
- id
- room
- user_id
- body
- created_at

Used consistently across:
- send payload
- watch receive path
- interactive rendering

Source:
- internal/chat/message.go

## 7. Supabase Integration Architecture
### 7.1 REST write path
send uses PostgREST through supabase-go:
- table: public.messages
- operation: insert with representation return
- input validation: room/user/body required

Source:
- internal/supabase/client.go

### 7.2 Doctor checks
doctor performs:
- env file visibility check
- config validation
- REST reachability test (HTTP status)
- select query validation against messages table

Source:
- cmd/doctor.go
- internal/supabase/client.go

### 7.3 Watch resilient read path
Primary path:
- websocket subscription to Supabase Realtime
- join channel: realtime:public:messages
- filter room=eq.<room>
- heartbeat to keep session alive

Failure handling:
- join error detection from phx_reply payload
- join timeout detection
- bounded retry with exponential backoff
- fallback to REST polling after repeated realtime failures

Fallback path:
- periodic polling query against messages table
- room filter + created_at lower bound + ascending order
- dedupe by message id

Design reason:
- realtime service can return initialization or database connection errors
- fallback keeps watch usable when websocket path is not healthy

Source:
- internal/supabase/realtime.go

## 8. Interactive TUI Architecture
Framework stack:
- bubbletea for event loop and model updates
- bubbles/textarea for multiline editable input
- bubbles/viewport for scrollable transcript
- lipgloss for layout and styling

Model responsibilities:
- process key events
- process incoming messages
- process watch errors
- process send result messages
- maintain dedupe map for seen ids

Rendering model:
- styled header with room/user/status badge
- centered system lines
- own message bubbles left aligned
- peer message bubbles right aligned
- footer with input, character counter, mode and hints

Input command support:
- /help: show interactive help in transcript
- /clear: clear visible transcript
- /room <name>: switch room and restart watch subscription
- /nick <name>: change sender nickname instantly
- /quit or /exit: quit interactive mode

Input key behavior:
- Enter/Shift+Enter: insert newline in textarea
- Ctrl+S: send current textarea content
- Up/Down: input history navigation
- Ctrl+L: clear transcript

Source:
- internal/tui/tui.go

## 9. Concurrency and Lifecycle
Concurrency components:
- watch goroutine for incoming realtime/polling messages
- read goroutine for websocket message stream
- tea event loop for UI updates

Cancellation model:
- context propagated from command layer
- ctrl+c or esc triggers cancel + program quit
- watch loop closes channels on termination

## 10. Testing Strategy
Existing tests cover:
- root and subcommand aliases
- realtime URL and payload decode behavior
- TUI own-message logic
- TUI alignment behavior
- slash-command behavior

Recommended additions:
- integration test with mocked websocket server
- fallback polling test with deterministic fixtures
- doctor output contract test

## 11. Operational Notes
Known external dependency behavior:
- Supabase realtime may transiently fail to connect project DB
- watch command now handles this through retry + fallback

Database prerequisite:
- public.messages table must exist and be available in schema cache
- run supabase.sql to reset and bootstrap schema

## 12. Handoff Checklist for Next Agent
Before editing features:
1. run go test ./...
2. run go build ./...
3. run go run . doctor -v -u <user> -r <room>

For messaging validation:
1. start watch in one terminal
2. send from another terminal
3. confirm watch output includes sent message

For interactive validation:
1. start interactive
2. send local message and confirm immediate render
3. verify own/peer alignment and slash commands
