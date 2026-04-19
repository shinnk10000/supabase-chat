package cmd

import (
	"fmt"
	"time"

	"github.com/shinnk10000/supabase-chat/internal/config"
	supabaseclient "github.com/shinnk10000/supabase-chat/internal/supabase"
	"github.com/spf13/cobra"
)

type runtimeContext struct {
	Config  config.AppConfig
	Meta    config.LoadMeta
	Service *supabaseclient.Service
	User    string
	Room    string
	Verbose bool
}

func buildRuntime(cmd *cobra.Command, requireService bool) (*runtimeContext, error) {
	cfg, meta, err := config.LoadWithMeta()
	if err != nil {
		return nil, err
	}

	state, err := config.LoadState()
	if err != nil {
		return nil, err
	}

	userExplicit := false
	roomExplicit := false
	if cmd != nil {
		if flag := cmd.Flags().Lookup("user"); flag != nil {
			userExplicit = flag.Changed
		}
		if flag := cmd.Flags().Lookup("room"); flag != nil {
			roomExplicit = flag.Changed
		}
	}

	resolvedUser, resolvedRoom := config.ResolveUserRoomWithExplicit(flagUser, flagRoom, state, userExplicit, roomExplicit)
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
