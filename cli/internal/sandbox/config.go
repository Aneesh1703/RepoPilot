package sandbox

import (
	"os"
	"path/filepath"
	"time"
)

// Config holds all configurable settings for the Sandbox Manager.
type Config struct {
	// BaseDir is the root directory for all RepoPilot data (e.g., ~/.repopilot)
	BaseDir string

	// ReposDir is where bare-cloned master repositories live
	// Default: <BaseDir>/repos
	ReposDir string

	// RunsDir is where active worktrees (agent sandboxes) are created
	// Default: <BaseDir>/runs
	RunsDir string

	// CommandTimeout is the maximum duration for any single git command
	CommandTimeout time.Duration

	// MaxWorktrees is the maximum number of concurrent worktrees allowed
	MaxWorktrees int
}

// DefaultConfig returns a Config with sensible defaults rooted in ~/.repopilot
func DefaultConfig() (*Config, error) {
	// Step 1: Resolve the user's home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	baseDir := filepath.Join(homeDir, ".repopilot")

	return &Config{
		BaseDir:        baseDir,
		ReposDir:       filepath.Join(baseDir, "repos"),
		RunsDir:        filepath.Join(baseDir, "runs"),
		CommandTimeout: 60 * time.Second,
		MaxWorktrees:   32,
	}, nil
}

// EnsureDirectories creates the BaseDir, ReposDir, and RunsDir if they don't exist.
func (c *Config) EnsureDirectories() error {
	for _, dir := range []string{c.BaseDir, c.ReposDir, c.RunsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}
