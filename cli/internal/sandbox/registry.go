package sandbox

import (
	"fmt"
	"sync"
)

// Registry is an in-memory tracker of all active worktrees.
// It provides O(1) lookup by worktree ID and safe concurrent access.
type Registry struct {
	mu        sync.RWMutex
	worktrees map[string]*WorktreeInfo
}

// NewRegistry creates an empty worktree registry.
func NewRegistry() *Registry {
	return &Registry{
		worktrees: make(map[string]*WorktreeInfo),
	}
}

// Register adds a newly created worktree to the registry.
func (r *Registry) Register(info *WorktreeInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.worktrees[info.ID] = info
}

// Get looks up a worktree by its ID.
func (r *Registry) Get(worktreeID string) (*WorktreeInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	info, exists := r.worktrees[worktreeID]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrWorktreeNotFound, worktreeID)
	}
	return info, nil
}

// Exists checks whether a worktree ID is currently registered.
func (r *Registry) Exists(worktreeID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.worktrees[worktreeID]
	return exists
}

// Unregister removes a worktree from the registry after it's been destroyed.
func (r *Registry) Unregister(worktreeID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.worktrees, worktreeID)
}

// Count returns the number of currently active worktrees.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.worktrees)
}

// ListAll returns a snapshot of all active worktree IDs.
func (r *Registry) ListAll() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]string, 0, len(r.worktrees))
	for id := range r.worktrees {
		ids = append(ids, id)
	}
	return ids
}
