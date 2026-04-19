package cmd

import (
	"fmt"
	"time"

	"github.com/shinnk10000/supabase-chat/internal/config"
	supabaseclient "github.com/shinnk10000/supabase-chat/internal/supabase"
)

type runtimeContext struct {
	Config  config.AppConfig
	Meta    config.LoadMeta
	Service *supabaseclient.Service
	User    string
	Room    string
	Verbose bool
}

func buildRuntime(requireService bool) (*runtimeContext, error) {
	cfg, meta, err := config.LoadWithMeta()
	if err != nil {
		return nil, err
	}

	state, err := config.LoadState()
	if err != nil {
		return nil, err
	}

	resolvedUser, resolvedRoom := config.ResolveUserRoom(flagUser, flagRoom, state)
	if err := config.SaveState(config.LocalState{
		LastUserID: resolvedUser,
		LastRoomID: resolvedRoom,
		UpdatedAt:  time.Now().UTC(),
	}); err != nil {
		return nil, fmt.Errorf("save local state: %w", err)
	}

	runtime := &runtimeContext{
		Config:  cfg,
		Meta:    meta,
		User:    resolvedUser,
		Room:    resolvedRoom,
		Verbose: flagVerbose,
	}

	if requireService {
		service, err := supabaseclient.NewService(cfg)
		if err != nil {
			return nil, err
		}
		runtime.Service = service
	}

	return runtime, nil
}
