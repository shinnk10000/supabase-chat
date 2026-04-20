# Event and Scenario Guide

## 1. Purpose
This document describes runtime event sequences for each mode and the expected behavior after recent input-system updates.

## 2. Actors and Systems
Actors:
- CLI user
- local process
- Supabase PostgREST
- Supabase Realtime gateway
- Postgres storage

Channels:
- keyboard input
- outbound send request
- inbound realtime stream
- fallback polling stream

## 3. Scenario: send (success)
Initial:
- valid config
- messages table exists

Sequence:
1. user runs send
2. runtime resolves config/user/room
3. service normalizes payload and validates room/user/body
4. insert into public.messages
5. print sent result
6. exit 0

Validation notes:
- missing room/user/body are exposed as sentinel validation errors from domain layer

## 4. Scenario: watch (realtime healthy)
1. user runs watch with duration
2. watch joins realtime channel
3. heartbeat starts
4. postgres_changes payload is decoded
5. messages are printed
6. timeout -> graceful exit

## 5. Scenario: watch (realtime degraded)
1. join fails or times out
2. retries with bounded exponential backoff
3. after failure threshold, fallback to REST polling
4. polling query failures increase polling interval with backoff (instead of immediate process failure)
5. successful polling resets interval to base
6. new unseen ids are printed
7. timeout -> graceful exit

Default runtime policy:
- realtime retry: base 1s, cap 8s
- fallback threshold: 2 consecutive realtime failures
- polling interval: base 2s, cap 10s

Cancellation behavior:
- when context is canceled, watcher exits and closes output/error channels

## 6. Scenario: doctor
Checks:
1. env file visibility
2. config validity
3. API reachability
4. select query validation

Error classification:
- unauthorized/forbidden API responses are mapped to auth sentinel errors
- other non-2xx responses are mapped to unexpected-status sentinel errors

Exit:
- any fail -> non-zero
- all pass -> doctor passed

## 7. Scenario: interactive baseline
1. start interactive
2. recent room history is preloaded first
3. header shows room/user/status
4. user types message
5. Enter sends current input
6. send result updates status/transcript
7. incoming messages append to viewport
8. Esc or Ctrl+C exits

Implementation note:
- update flow uses focused state-transition helpers (window/incoming/sent/error/paste) to keep behavior deterministic

## 8. Scenario: interactive input controls
Keys:
- Enter: send
- Ctrl+J: newline
- Ctrl+S: send fallback
- Ctrl+L: clear transcript
- Up/Down: history navigation
- PgUp/PgDn: transcript page scroll
- Home/End: transcript top/bottom
- Mouse wheel: transcript scroll

Expected:
- Up recalls older input
- Down moves forward or restores draft
- Ctrl+L clears visible transcript only
- manual scroll position is preserved on incoming messages unless user is already at bottom
- right-side scrollbar shows current viewport position

## 9. Scenario: multiline paste safety (paste-aware)
Initial:
- terminal supports bracketed paste
- Bubble Tea v1 input path active

Sequence:
1. user pastes multi-line text
2. paste key messages arrive with paste metadata
3. update loop bypasses submit shortcut path
4. textarea receives pasted content including newlines
5. user explicitly sends with Enter/Ctrl+S

Expected:
- no line-by-line auto-send during paste
- pasted content remains in input box until explicit send

## 10. Scenario: slash commands
Commands:
- /help
- /clear
- /nick <name>
- /room <name>
- /quit, /exit

Behavior:
- /room restarts watch stream for the new room
- invalid usage appends system guidance

## 11. Shift+Enter Compatibility Note
Shift+Enter is not a reliable cross-terminal signal.
Some terminals emit the same code as Enter, so this project treats Ctrl+J as the stable newline key.

## 12. Validation Runbook
1. go test ./...
2. go build ./...
3. start watch in dedicated room:
	- go run . watch -v -d 20s -u shinnk -r smoke-sync-room
4. while watch is running, send message to same room:
	- go run . send -v -u shinnk -r smoke-sync-room -m "sync smoke"
5. verify watch receives the sent message and exits on timeout
6. go run . interactive -u shinnk -r general
7. type one message and send with Enter
8. use Ctrl+J for multiline input
9. paste multiline text and verify no immediate multi-send
10. use Ctrl+S to send the pasted block
11. verify PgUp/PgDn and Home/End scroll transcript as expected
