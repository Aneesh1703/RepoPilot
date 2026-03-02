package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"
)

// GitResult holds the output of a git command execution.
type GitResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// runGit executes a git command inside a given working directory with a timeout.
func (m *Manager) runGit(workDir string, args ...string) (*GitResult, error) {
	// Step 1: Create a context with the configured timeout
	ctx, cancel := context.WithTimeout(context.Background(), m.config.CommandTimeout)
	defer cancel()

	// Step 2: Build the command
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = workDir

	// Step 3: Capture stdout and stderr separately
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Step 4: Execute the command
	err := cmd.Run()

	result := &GitResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	// Step 5: Check for timeout
	if ctx.Err() == context.DeadlineExceeded {
		return result, fmt.Errorf("%w: git %v in %s", ErrCommandTimeout, args, workDir)
	}

	// Step 6: Extract exit code
	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
		return result, fmt.Errorf("git %v failed (exit %d): %s", args, result.ExitCode, result.Stderr)
	}

	if err != nil {
		return result, fmt.Errorf("git %v error: %w", args, err)
	}

	result.ExitCode = 0
	return result, nil
}

// runGitWithCustomTimeout is the same as runGit but allows overriding the timeout.
// Useful for long-running operations like cloning large repos.
func (m *Manager) runGitWithCustomTimeout(workDir string, timeout time.Duration, args ...string) (*GitResult, error) {
	originalTimeout := m.config.CommandTimeout
	m.config.CommandTimeout = timeout
	defer func() { m.config.CommandTimeout = originalTimeout }()
	return m.runGit(workDir, args...)
}
