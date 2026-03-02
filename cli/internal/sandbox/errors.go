package sandbox

import "errors"

// Sentinel errors for the sandbox package.
// These allow callers to check error types with errors.Is().
var (
	// ErrRepoNotFound is returned when the requested repo has not been ingested yet
	ErrRepoNotFound = errors.New("sandbox: repository not found in local store")

	// ErrWorktreeExists is returned when trying to create a worktree with a duplicate ID
	ErrWorktreeExists = errors.New("sandbox: worktree with this ID already exists")

	// ErrWorktreeNotFound is returned when trying to reset/destroy a non-existent worktree
	ErrWorktreeNotFound = errors.New("sandbox: worktree not found")

	// ErrMaxWorktreesReached is returned when the concurrency limit is hit
	ErrMaxWorktreesReached = errors.New("sandbox: maximum number of concurrent worktrees reached")

	// ErrCommandTimeout is returned when a git command exceeds the configured timeout
	ErrCommandTimeout = errors.New("sandbox: command timed out")

	// ErrUnsafePath is returned when the agent tries to escape the sandbox jail
	ErrUnsafePath = errors.New("sandbox: path escapes sandbox boundary")
)
