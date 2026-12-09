package ingest

import (
	"os"
	"os/exec"

	"burnmon/internal/centre"
	"burnmon/internal/gitrefs"
	"burnmon/internal/store"
)

// gitReposSource returns the writer's git_repos reader: a GitScanner over the
// root the Control Centre scans (controlcentre.json, read again on every call
// so a changed root counts at the next tick), with the same pull request
// switch. Items never waits on git or gh; the scan runs in the background.
// No root gives nil, an empty list in the snapshot.
func gitReposSource(exeDir, dataDir string, look func(string) (string, error)) func() []centre.GitRepoItem {
	status, why := centre.GitStatusRunner(look)
	sc := centre.NewGitScanner(centre.GitDeps{Status: status, StatusWhy: why,
		PRs: centre.GhPRRunner(look), Merged: gitrefs.NewChecker().Merged})
	return func() []centre.GitRepoItem {
		settings, _ := centre.LoadSettings(exeDir, dataDir)
		cwd, _ := os.Getwd()
		root := centre.ResolveRoot("", settings.Root, cwd)
		if root == "" {
			return nil
		}
		return sc.Items(root, settings.GitPRs)
	}
}

// defaultGitReposSource reads the folders the apps use for their settings.
func defaultGitReposSource() func() []centre.GitRepoItem {
	exeDir, dataDir := store.ExeAndDataDir()
	return gitReposSource(exeDir, dataDir, exec.LookPath)
}
