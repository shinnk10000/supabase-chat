package cmd

import (
	"context"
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

type runtimeHandler func(*runtimeContext) error

func buildRuntime(cmd *cobra.Command) (*runtimeContext, error) {
	cfg, meta, err := config.LoadWithMeta()
	if err != nil {
		return nil, err
	}

	state, err := config.LoadState()
	if err != nil {
		return nil, err
	}

	userValue, userExplicit, err := getStringFlag(cmd, "user", config.DefaultUser)
	if err != nil {
		return nil, err
	}
	roomValue, roomExplicit, err := getStringFlag(cmd, "room", config.DefaultRoom)
	if err != nil {
		return nil, err
	}
	verbose, _, err := getBoolFlag(cmd, "verbose", false)
	if err != nil {
		return nil, err
	}

	resolvedUser, resolvedRoom := config.ResolveUserRoomWithExplicit(userValue, roomValue, state, userExplicit, roomExplicit)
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
		Verbose: verbose,
	}

	service, err := supabaseclient.NewService(cfg)
	if err != nil {
		return nil, err
	}
	runtime.Service = service

	return runtime, nil
}

func runWithRuntime(cmd *cobra.Command, handler runtimeHandler) error {
	runtime, err := buildRuntime(cmd)
	if err != nil {
		return err
	}
	return handler(runtime)
}

func getStringFlag(cmd *cobra.Command, name, fallback string) (string, bool, error) {
	if cmd == nil {
		return fallback, false, nil
	}
	flag := cmd.Flags().Lookup(name)
	if flag == nil {
		return fallback, false, nil
	}
	value, err := cmd.Flags().GetString(name)
	if err != nil {
		return "", false, fmt.Errorf("read %s flag: %w", name, err)
	}
	return value, flag.Changed, nil
}

func getBoolFlag(cmd *cobra.Command, name string, fallback bool) (bool, bool, error) {
	if cmd == nil {
		return fallback, false, nil
	}
	flag := cmd.Flags().Lookup(name)
	if flag == nil {
		return fallback, false, nil
	}
	value, err := cmd.Flags().GetBool(name)
	if err != nil {
		return false, false, fmt.Errorf("read %s flag: %w", name, err)
	}
	return value, flag.Changed, nil
}

func commandContext(cmd *cobra.Command) context.Context {
	if cmd == nil || cmd.Context() == nil {
		return context.Background()
	}
	return cmd.Context()
}
