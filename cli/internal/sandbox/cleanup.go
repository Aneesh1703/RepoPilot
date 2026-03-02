package sandbox

import "fmt"

func (m *Manager) DestroyWorktree(worktreeID string) error {
	// Step 1: Look up the worktree
	info, err := m.registry.Get(worktreeID)
	if err != nil {
		return err
	}

	// Step 2: Acquire per-worktree lock
	m.locks.Acquire(worktreeID)
	defer m.locks.Release(worktreeID)

	// Step 3: Force-remove the worktree directory
	repoPath := m.RepoPath(info.RepoName)
	if _, err := m.runGit(repoPath, "worktree", "remove", "--force", info.AbsPath); err != nil {
		return fmt.Errorf("failed to remove worktree %s: %w", worktreeID, err)
	}

	// Step 4: Delete the throwaway branch from the bare repo
	if _, err := m.runGit(repoPath, "branch", "-D", info.BranchName); err != nil {
		// Log warning but don't fail the operation
	}

	// Step 5: Unregister from our tracking
	m.registry.Unregister(worktreeID)

	// Step 6: Remove the per-worktree lock entry
	m.locks.Remove(worktreeID)

	return nil
}

// DestroyAll tears down every active worktree. Called on graceful shutdown.
func (m *Manager) DestroyAll() error {
	ids := m.registry.ListAll()

	var firstErr error
	for _, id := range ids {
		if err := m.DestroyWorktree(id); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			// Continue destroying remaining worktrees even if one fails
		}
	}
	return firstErr
}
