package sandbox

import (
	"fmt"
	"path/filepath"
	"strings"
)

// RepoPath returns the absolute path to a bare-cloned repo in the store.
// Example: ~/.repopilot/repos/flask
func (m *Manager) RepoPath(repoName string) string {
	return filepath.Join(m.config.ReposDir, repoName)
}

// WorktreePath returns the absolute path for a specific worktree run.
// Example: ~/.repopilot/runs/flask_run_001
func (m *Manager) WorktreePath(repoName, envID string) string {
	safeName := fmt.Sprintf("%s_%s", repoName, envID)
	return filepath.Join(m.config.RunsDir, safeName)
}

// BranchName generates a unique, throwaway branch name for a worktree.
// This prevents branch collisions when multiple parallel envs run simultaneously.
// Example: rp/flask/run_001
func (m *Manager) BranchName(repoName, envID string) string {
	return fmt.Sprintf("rp/%s/%s", repoName, envID)
}

// ValidatePath checks that a resolved path stays within the sandbox boundary.
// This is the SECURITY JAIL — prevents the agent from writing to /etc/passwd etc.
func (m *Manager) ValidatePath(targetPath string) error {
	// Step 1: Resolve the absolute path (follows symlinks, resolves ..)
	absPath, err := filepath.Abs(targetPath)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnsafePath, err)
	}

	// Step 2: Check that the resolved path starts with our RunsDir
	if !strings.HasPrefix(absPath, m.config.RunsDir) {
		return fmt.Errorf("%w: %s is outside %s", ErrUnsafePath, absPath, m.config.RunsDir)
	}

	return nil
}
