package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var evalBugID string

var evalCmd = &cobra.Command{
	Use:   "eval",
	Short: "Evaluate trained agent against a specific bug",
	RunE:  runEval,
}

func init() {
	evalCmd.Flags().StringVarP(&evalBugID, "bug", "b", "", "Bug ID to evaluate against")
}

func runEval(cmd *cobra.Command, args []string) error {
	if evalBugID == "" {
		return fmt.Errorf("please specify a bug ID with --bug <id>")
	}

	// TODO: Phase 4 — launch TUI visualization with Bubble Tea
	// This will show the agent's thought process and live diffs
	fmt.Printf("Evaluating agent against bug: %s\n", evalBugID)
	fmt.Println("(TUI visualization coming in Phase 4)")

	return nil
}
