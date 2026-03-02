package sandbox

import (
	"fmt"
	"time"
)

// WorktreeInfo holds metadata about an active worktree sandbox.
type WorktreeInfo struct {
	ID         string    // Unique identifier (e.g., "run_001")
	RepoName   string    // Which repo this worktree belongs to
	AbsPath    string    // Full filesystem path to the worktree
	BranchName string    // The throwaway branch name
	CommitHash string    // The commit the worktree was created at
	CreatedAt  time.Time // When this worktree was provisioned
}

// CreateWorktree provisions a new isolated worktree for an RL episode.
func (m *Manager) CreateWorktree(repoName, commitHash, envID string) (*WorktreeInfo, error) {
	// Step 1: Verify the repo has been ingested
	if !m.RepoExists(repoName) {
		return nil, fmt.Errorf("%w: %s", ErrRepoNotFound, repoName)
	}

	// Step 2: Check concurrency limits
	if m.registry.Count() >= m.config.MaxWorktrees {
		return nil, ErrMaxWorktreesReached
	}

	// Step 3: Build paths and branch name
	wtPath := m.WorktreePath(repoName, envID)
	branch := m.BranchName(repoName, envID)

	// Step 4: Acquire lock for this specific worktree ID
	worktreeID := fmt.Sprintf("%s_%s", repoName, envID)
	m.locks.Acquire(worktreeID)
	defer m.locks.Release(worktreeID)

	// Step 5: Check for duplicate worktree
	if m.registry.Exists(worktreeID) {
		return nil, fmt.Errorf("%w: %s", ErrWorktreeExists, worktreeID)
	}

	// Step 6: Execute git worktree add
	//   git worktree add -b <branch> <path> <commit>
	repoPath := m.RepoPath(repoName)
	_, err := m.runGit(repoPath, "worktree", "add", "-b", branch, wtPath, commitHash)
	if err != nil {
		return nil, fmt.Errorf("failed to create worktree %s: %w", worktreeID, err)
	}

	// Step 7: Register the worktree in our in-memory tracking
	info := &WorktreeInfo{
		ID:         worktreeID,
		RepoName:   repoName,
		AbsPath:    wtPath,
		BranchName: branch,
		CommitHash: commitHash,
		CreatedAt:  time.Now(),
	}
	m.registry.Register(info)

	return info, nil
}

// ResetWorktree performs a sub-millisecond rollback of all agent modifications.
// This is called between RL episodes to restore the worktree to its original state.
func (m *Manager) ResetWorktree(worktreeID string) error {
	// Step 1: Look up the worktree
	info, err := m.registry.Get(worktreeID)
	if err != nil {
		return err
	}

	// Step 2: Acquire per-worktree lock
	m.locks.Acquire(worktreeID)
	defer m.locks.Release(worktreeID)

	// Step 3: Hard reset all tracked file modifications
	if _, err := m.runGit(info.AbsPath, "reset", "--hard", info.CommitHash); err != nil {
		return fmt.Errorf("reset failed for %s: %w", worktreeID, err)
	}

	// Step 4: Clean all untracked files the agent may have created
	if _, err := m.runGit(info.AbsPath, "clean", "-fd"); err != nil {
		return fmt.Errorf("clean failed for %s: %w", worktreeID, err)
	}

	return nil
}
