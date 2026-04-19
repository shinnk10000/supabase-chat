package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultUser = "anonymous"
	DefaultRoom = "general"
)

type LocalState struct {
	LastUserID string    `json:"last_user_id"`
	LastRoomID string    `json:"last_room_id"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func StateFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	return filepath.Join(home, ".supabase-chat.local"), nil
}

func LoadState() (LocalState, error) {
	path, err := StateFilePath()
	if err != nil {
		return LocalState{}, err
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return LocalState{}, nil
		}
		return LocalState{}, fmt.Errorf("read state file: %w", err)
	}

	var state LocalState
	if err := json.Unmarshal(payload, &state); err != nil {
		return LocalState{}, fmt.Errorf("decode state file: %w", err)
	}
	return state, nil
}

func SaveState(state LocalState) error {
	path, err := StateFilePath()
	if err != nil {
		return err
	}
	payload, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, payload, 0o600); err != nil {
		return fmt.Errorf("write temp state file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("atomic state replace: %w", err)
	}
	return nil
}

func ResolveUserRoom(inputUser, inputRoom string, state LocalState) (string, string) {
	return ResolveUserRoomWithExplicit(inputUser, inputRoom, state, false, false)
}

func ResolveUserRoomWithExplicit(inputUser, inputRoom string, state LocalState, userExplicit, roomExplicit bool) (string, string) {
	user := strings.TrimSpace(inputUser)
	if user == "" {
		user = DefaultUser
	}
	if !userExplicit && user == DefaultUser && strings.TrimSpace(state.LastUserID) != "" {
		user = state.LastUserID
	}

	room := strings.TrimSpace(inputRoom)
	if room == "" {
		room = DefaultRoom
	}
	if !roomExplicit && room == DefaultRoom && strings.TrimSpace(state.LastRoomID) != "" {
		room = state.LastRoomID
	}

	return user, room
}
