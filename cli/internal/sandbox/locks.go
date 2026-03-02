package sandbox

import "sync"

// WorktreeLockMap provides per-worktree fine-grained locking.
type WorktreeLockMap struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

// NewWorktreeLockMap creates an initialized lock map.
func NewWorktreeLockMap() *WorktreeLockMap {
	return &WorktreeLockMap{
		locks: make(map[string]*sync.Mutex),
	}
}

// Acquire returns the mutex for a given worktree ID
func (wl *WorktreeLockMap) Acquire(worktreeID string) {
	wl.mu.Lock()
	lock, exists := wl.locks[worktreeID]
	if !exists {
		lock = &sync.Mutex{}
		wl.locks[worktreeID] = lock
	}
	wl.mu.Unlock()

	lock.Lock()
}

// Release unlocks the mutex for a given worktree ID.
func (wl *WorktreeLockMap) Release(worktreeID string) {
	wl.mu.Lock()
	lock, exists := wl.locks[worktreeID]
	wl.mu.Unlock()

	if exists {
		lock.Unlock()
	}
}

// Remove cleans up the lock entry for a destroyed worktree.
func (wl *WorktreeLockMap) Remove(worktreeID string) {
	wl.mu.Lock()
	delete(wl.locks, worktreeID)
	wl.mu.Unlock()
}
