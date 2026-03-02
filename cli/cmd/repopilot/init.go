package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize RepoPilot and install Python backend",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	baseDir := filepath.Join(homeDir, ".repopilot")
	venvDir := filepath.Join(baseDir, "venv")
	agentDir := filepath.Join(baseDir, "agent")

	// Step 1: Create directory structure
	fmt.Println("Setting up RepoPilot...")
	for _, dir := range []string{baseDir, agentDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// Step 2: Check if venv already exists
	if _, err := os.Stat(venvDir); err == nil {
		fmt.Println("Python environment already exists. Skipping.")
		return nil
	}

	// Step 3: Find python binary
	pythonBin := findPython()
	if pythonBin == "" {
		return fmt.Errorf("python3 not found. Please install Python >= 3.10")
	}
	fmt.Printf("Using Python: %s\n", pythonBin)

	// Step 4: Create virtual environment
	fmt.Println("Creating isolated Python environment...")
	if err := run(pythonBin, "-m", "venv", venvDir); err != nil {
		return fmt.Errorf("failed to create venv: %w", err)
	}

	// Step 5: Install dependencies
	pipBin := filepath.Join(venvDir, pipPath())
	fmt.Println("Installing RepoPilot agent dependencies...")
	if err := run(pipBin, "install", "-r", "requirements.txt"); err != nil {
		return fmt.Errorf("pip install failed: %w", err)
	}

	// Step 6: Write config
	configPath := filepath.Join(baseDir, "config.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		defaultConfig := []byte(`{"daemon_port": 50051, "log_level": "INFO"}`)
		os.WriteFile(configPath, defaultConfig, 0644)
	}

	fmt.Println("RepoPilot initialized successfully.")
	return nil
}

func findPython() string {
	candidates := []string{"python3", "python", "py"}
	for _, c := range candidates {
		if path, err := exec.LookPath(c); err == nil {
			return path
		}
	}
	return ""
}

func pipPath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join("Scripts", "pip.exe")
	}
	return filepath.Join("bin", "pip")
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// suppress unused import warning
var _ = log.Println
