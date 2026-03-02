package main

import (
	"fmt"

	"repopilot/cli/internal/sandbox"
	"repopilot/cli/internal/server"

	"github.com/spf13/cobra"
)

var daemonPort int

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Start the RepoPilot gRPC daemon",
	RunE:  runDaemon,
}

func init() {
	daemonCmd.Flags().IntVarP(&daemonPort, "port", "p", 50051, "Port for gRPC server")
}

func runDaemon(cmd *cobra.Command, args []string) error {
	cfg, err := sandbox.DefaultConfig()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	mgr, err := sandbox.NewManager(cfg)
	if err != nil {
		return fmt.Errorf("sandbox init error: %w", err)
	}

	d := server.NewDaemon(daemonPort, mgr)
	return d.Start()
}
