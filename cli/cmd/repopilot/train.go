package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
)

var trainSteps int

var trainCmd = &cobra.Command{
	Use:   "train",
	Short: "Start RL training (launches daemon + Python trainer)",
	RunE:  runTrain,
}

func init() {
	trainCmd.Flags().IntVarP(&trainSteps, "steps", "s", 10000, "Number of PPO training steps")
}

func runTrain(cmd *cobra.Command, args []string) error {
	homeDir, _ := os.UserHomeDir()
	venvDir := filepath.Join(homeDir, ".repopilot", "venv")

	// Check Python env exists
	if _, err := os.Stat(venvDir); os.IsNotExist(err) {
		return fmt.Errorf("python env not found — run `repopilot init` first")
	}

	// Resolve python binary inside venv
	pythonBin := filepath.Join(venvDir, pythonPath())

	fmt.Printf("Starting PPO training for %d steps...\n", trainSteps)

	// Launch the Python training script
	pyCmd := exec.Command(pythonBin, "scripts/train.py",
		"--steps", fmt.Sprintf("%d", trainSteps),
	)
	pyCmd.Stdout = os.Stdout
	pyCmd.Stderr = os.Stderr

	return pyCmd.Run()
}

func pythonPath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join("Scripts", "python.exe")
	}
	return filepath.Join("bin", "python3")
}
