package sandbox

// Manager is the top-level orchestrator for all sandbox operations.
// It ties together the config, git executor, worktree registry, and lock map.
//
// Usage:
//   cfg, _ := DefaultConfig()
//   mgr, _ := NewManager(cfg)
//   mgr.InitRepo("https://github.com/pallets/flask.git", "flask")
//   wt, _ := mgr.CreateWorktree("flask", "abc123", "run_001")
//   // ... agent works inside wt.AbsPath ...
//   mgr.ResetWorktree(wt.ID)   // instant rollback
//   mgr.DestroyWorktree(wt.ID) // full cleanup
type Manager struct {
	config   *Config
	registry *Registry
	locks    *WorktreeLockMap
}

// NewManager initializes the sandbox manager and ensures all required
// directories exist on disk.
func NewManager(cfg *Config) (*Manager, error) {
	// Step 1: Ensure the directory tree exists
	if err := cfg.EnsureDirectories(); err != nil {
		return nil, err
	}

	// Step 2: Build the manager with all sub-components
	mgr := &Manager{
		config:   cfg,
		registry: NewRegistry(),
		locks:    NewWorktreeLockMap(),
	}

	return mgr, nil
}

// Config returns the current sandbox configuration.
func (m *Manager) Config() *Config {
	return m.config
}

// Registry returns the worktree registry for lookups.
func (m *Manager) Registry() *Registry {
	return m.registry
}

// ActiveWorktrees returns a list of all currently active worktree IDs.
func (m *Manager) ActiveWorktrees() []string {
	return m.registry.ListAll()
}

// Shutdown gracefully tears down all worktrees and cleans up resources.
// Should be called when the gRPC daemon receives SIGTERM / SIGINT.
func (m *Manager) Shutdown() error {
	return m.DestroyAll()
}
