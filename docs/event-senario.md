# Event and Scenario Guide

## 1. Purpose
This document describes concrete runtime event sequences for each command mode.
It is written as a practical execution runbook for future agents and maintainers.

## 2. Actors and Systems
Actors:
- CLI user
- local command process
- Supabase PostgREST
- Supabase Realtime websocket gateway
- Postgres storage

Key channels:
- user keyboard input
- outbound send request
- inbound realtime stream
- fallback polling query stream

## 3. Scenario: send Command (success)
Initial conditions:
- valid config loaded
- messages table exists

Sequence:
1. user runs send with room/user/message flags
2. command layer builds runtime context
3. service validates non-empty room/user/body
4. service inserts into public.messages using PostgREST
5. inserted row payload is decoded to Message
6. CLI prints success line (or minimal sent)
7. process exits zero

Expected output example:
- send ok room=general user=alice id=<uuid> created_at=<timestamp>

Failure variants:
- missing message body -> immediate validation error
- missing table in schema cache -> PostgREST error
- network timeout -> request failed error

## 4. Scenario: watch Command (realtime healthy)
Initial conditions:
- realtime channel join accepted

Sequence:
1. user runs watch with duration
2. watch opens websocket to realtime endpoint
3. watch sends phx_join with postgres_changes config
4. server replies join ok
5. heartbeat ticker starts
6. on postgres_changes event, payload is decoded to Message
7. message is printed to stdout
8. at duration timeout, watch closes channel and exits

Expected verbose signals:
- watch start ...
- [realtime] {raw frame json}
- rendered message lines
- watch finished

## 5. Scenario: watch Command (realtime degraded, fallback path)
Initial conditions:
- realtime join returns error or no response

Sequence:
1. watch attempts realtime join
2. join fails by error reply or timeout
3. watch retries with backoff
4. after retry threshold, watch logs fallback activation
5. watch starts polling messages table periodically
6. polling filters by room and created_at lower bound
7. unseen message ids are printed
8. timeout occurs and command exits gracefully

Expected verbose signals:
- watch attempt failed: ...
- falling back to REST polling
- printed messages from polling path

## 6. Scenario: doctor Command
Initial conditions:
- command invoked with user/room

Checks:
1. env file load visibility
2. config required fields
3. API reachability status
4. select query validation

Exit behavior:
- any failed check -> non-zero exit
- all checks pass -> doctor passed

## 7. Scenario: interactive Start and Basic Messaging
Initial conditions:
- terminal supports alt screen

Sequence:
1. user starts interactive mode
2. bubbletea program enters alt-screen UI
3. header shows room/user/status
4. user types one or more lines (Enter adds newline, Shift+Enter also newline)
5. user presses Ctrl+S to send
6. send request is dispatched asynchronously
7. on success, local line is appended immediately
8. incoming remote lines are appended from watch channel
9. esc or ctrl+c exits mode

Expected UX behavior:
- own message left aligned
- peer message right aligned
- status badge updates (sending, sent, error)
- input footer shows char counter and hints

## 8. Scenario: interactive Slash Commands
Commands:
- /help
- /clear
- /quit
- /exit

Behavior:
- /help appends command guidance lines
- /clear clears visible transcript
- /quit and /exit terminate program
- unknown command appends system warning line

## 9. Failure Scenarios and Recovery Rules
### 9.1 Send failure in interactive mode
- status becomes send error: <reason>
- UI remains active
- user can retry without restarting

### 9.2 Watch channel closes
- watchErr event may update status
- UI does not panic
- user can continue typing but may not receive remote events if backend unavailable

### 9.3 Duplicate message delivery
- dedupe map tracks message ids
- already-seen ids are ignored

## 10. Example Validation Runs
### 10.1 Baseline validation
1. go test ./...
2. go build ./...
3. go run . doctor -v -u shinnk -r general

### 10.2 send and watch validation
1. terminal A: go run . watch --verbose --duration 30s -u shinnk -r general
2. terminal B: go run . send -v -u shinnk -r general -m "hello world"
3. terminal B: go run . s -v -u shinnk -r general -m "hello alias"
4. terminal A confirms output for both messages

### 10.3 interactive validation
1. go run . interactive -u shinnk -r general
2. type multi-line text (Enter for newline)
3. press Ctrl+S to send
4. verify local message appears immediately on left
5. type /help, /nick neo, /room dev, /clear to verify command handling
6. press Esc to exit

## 11. Future Extension Scenarios
Potential next features:
- typing indicator events
- room switch command in interactive mode
- local history paging and search
- structured system events (join/leave/notice)
- richer status model (connected/retrying/fallback)

For each feature, keep these invariants:
- no UI freeze on network delay
- graceful cancellation via context
- deterministic output for verbose mode
- tests for command and event behavior
