package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		Aliases: []string{"d"},
		Short:   "Check config, network, and query health",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWithRuntime(cmd, func(runtime *runtimeContext) error {
				failed := false

				if len(runtime.Meta.LoadedEnvFiles) == 0 {
					fmt.Println("WARN env file: none found, using defaults/env only")
				} else {
					fmt.Printf("OK env file: %v\n", runtime.Meta.LoadedEnvFiles)
				}

				if err := runtime.Config.ValidateRuntime(); err != nil {
					fmt.Printf("FAIL config: %v\n", err)
					failed = true
				} else {
					fmt.Println("OK config: required keys are set")
				}

				ctx, cancel := context.WithTimeout(commandContext(cmd), 10*time.Second)
				defer cancel()

				status, err := runtime.Service.CheckAPIReachability(ctx)
				if err != nil {
					fmt.Printf("FAIL network: %v\n", err)
					failed = true
				} else {
					fmt.Printf("OK network: status=%d\n", status)
				}

				count, err := runtime.Service.ValidateSelect()
				if err != nil {
					fmt.Printf("FAIL query: %v\n", err)
					failed = true
				} else {
					fmt.Printf("OK query: select works (count=%d)\n", count)
				}

				if runtime.Verbose {
					fmt.Printf("verbose config url=%s room=%s user=%s\n", runtime.Config.SupabaseURL, runtime.Room, runtime.User)
				}

				if failed {
					return fmt.Errorf("doctor checks failed")
				}
				fmt.Println("doctor passed")
				return nil
			})
		},
	}
}
