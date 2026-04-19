package config

import "testing"

func TestResolveUserRoomWithExplicit(t *testing.T) {
	state := LocalState{LastUserID: "saved-user", LastRoomID: "saved-room"}

	t.Run("explicit default values must win over state", func(t *testing.T) {
		user, room := ResolveUserRoomWithExplicit(DefaultUser, DefaultRoom, state, true, true)
		if user != DefaultUser {
			t.Fatalf("expected explicit user %q, got %q", DefaultUser, user)
		}
		if room != DefaultRoom {
			t.Fatalf("expected explicit room %q, got %q", DefaultRoom, room)
		}
	})

	t.Run("non-explicit default values may use state", func(t *testing.T) {
		user, room := ResolveUserRoomWithExplicit(DefaultUser, DefaultRoom, state, false, false)
		if user != "saved-user" {
			t.Fatalf("expected saved user fallback, got %q", user)
		}
		if room != "saved-room" {
			t.Fatalf("expected saved room fallback, got %q", room)
		}
	})

	t.Run("blank explicit values use built-in defaults", func(t *testing.T) {
		user, room := ResolveUserRoomWithExplicit("", "", state, true, true)
		if user != DefaultUser {
			t.Fatalf("expected default user for explicit blank, got %q", user)
		}
		if room != DefaultRoom {
			t.Fatalf("expected default room for explicit blank, got %q", room)
		}
	})
}
