package settings

import (
	"os"
	"os/exec"
	"time"

	"burnmon/internal/centre"
	"burnmon/internal/gitrefs"
)

// NoRootLine is what a reading says when no folder to scan is set.
const NoRootLine = "No folder to scan. Set the root in the Control Centre Settings."

// GitListEnv is one call of ReadGitList. The empty fields take the real values: the
// cache %USERPROFILE%\.burnmon\git_read.json, the real git and gh, the clock.
type GitListEnv struct {
	ExeDir, DataDir string
	Root            string // the --root flag; empty takes the Control Centre root
	Cwd             string // relative roots are read from here; empty takes the working folder
	CachePath       string
	Refresh         bool
	Deps            *centre.GitDeps // tests pass fakes
	Now             func() time.Time
}

// ReadGitList is the one reader both ways in use: znd git list and the Control Centre Git page.
// It takes the setting git_read, the root and the cache path, then calls centre.ReadGit.
func ReadGitList(e GitListEnv) (centre.GitReadResult, error) {
	setting := GitRead(e.ExeDir, e.DataDir)
	cs, _ := centre.LoadSettings(e.ExeDir, e.DataDir)
	cwd := e.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	root := centre.ResolveRoot(e.Root, cs.Root, cwd)
	if root == "" {
		return centre.GitReadResult{Setting: setting, Line: NoRootLine, Repos: []centre.GitReadRepo{}}, nil
	}
	path := e.CachePath
	if path == "" {
		var err error
		if path, err = centre.DefaultGitReadPath(); err != nil {
			return centre.GitReadResult{}, err
		}
	}
	var deps centre.GitDeps
	if e.Deps != nil {
		deps = *e.Deps
	} else {
		status, why := centre.GitStatusRunner(exec.LookPath)
		deps = centre.GitDeps{Status: status, StatusWhy: why, PRs: centre.GhPRRunner(exec.LookPath),
			Merged: gitrefs.NewChecker().Merged}
	}
	return centre.ReadGit(centre.GitReadOptions{CachePath: path, Root: root, Setting: setting,
		Refresh: e.Refresh, Deps: deps, Now: e.Now})
}
