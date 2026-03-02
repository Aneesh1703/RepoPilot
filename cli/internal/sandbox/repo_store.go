package sandbox

import (
	"fmt"
	"os"
	"time"
)

// InitRepo clones a remote repository as a bare repo into the local store.
// This is called ONCE per target project. All future worktrees share this .git database.
//
// Example: InitRepo("https://github.com/pallets/flask.git", "flask")
// Result:  ~/.repopilot/repos/flask (bare clone, no working directory)
func (m *Manager) InitRepo(remoteURL, repoName string) error {
	repoPath := m.RepoPath(repoName)

	// Step 1: Check if repo already exists
	if _, err := os.Stat(repoPath); err == nil {
		// Already cloned — pull latest instead
		_, err := m.runGit(repoPath, "fetch", "--all")
		return err
	}

	// Step 2: Bare clone the repo
	_, err := m.runGitWithCustomTimeout(
		m.config.ReposDir,
		5*time.Minute,
		"clone", "--bare", remoteURL, repoPath,
	)
	if err != nil {
		return fmt.Errorf("failed to clone %s: %w", remoteURL, err)
	}

	return nil
}

// ListRepos returns the names of all locally ingested repositories.
func (m *Manager) ListRepos() ([]string, error) {
	entries, err := os.ReadDir(m.config.ReposDir)
	if err != nil {
		return nil, err
	}

	var repos []string
	for _, entry := range entries {
		if entry.IsDir() {
			repos = append(repos, entry.Name())
		}
	}
	return repos, nil
}

// RepoExists checks whether a given repo has been ingested.
func (m *Manager) RepoExists(repoName string) bool {
	_, err := os.Stat(m.RepoPath(repoName))
	return err == nil
}
