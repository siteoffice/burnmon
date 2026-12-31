package act

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"burnmon/internal/gitrefs"
)

// Verdicts is the place where Wilco's ship verdict is read: did he give one for
// exactly this commit of this repo. No record of verdicts exists yet, so a nil
// Verdicts answers no for every commit.
type Verdicts interface {
	Ship(repo, commit string) (bool, error)
}

// ErrNoVerdict is the refusal of a land or a tag that nobody approved.
var ErrNoVerdict = errors.New("no ship verdict of the owner for this commit: an agent or a script cannot land or tag it")

// shipOnly says whether a command needs the ship verdict.
func shipOnly(name string) bool { return name == "git land" || name == "git tag" }

// needsVerdict says whether this caller needs a recorded verdict. A press of
// Wilco in a window, in Herdr or in a terminal is the verdict. A caller that is
// not known and has no console on standard input counts as a script.
func (l Log) needsVerdict() bool {
	switch l.Caller {
	case CallerWindow, CallerHerdr, CallerTerminal:
		return false
	case CallerUnknown:
		return !l.Console
	}
	return true
}

// shipped is true only for a commit with a recorded verdict. A read that fails
// is a no.
func (l Log) shipped(repo, commit string) bool {
	if l.Verdicts == nil || commit == "" {
		return false
	}
	ok, err := l.Verdicts.Ship(repo, commit)
	return ok && err == nil
}

// repoRoot is the folder at or above dir that holds .git.
func repoRoot(dir string) (string, error) {
	root := filepath.Clean(dir)
	for {
		if _, err := os.Lstat(filepath.Join(root, ".git")); err == nil {
			return root, nil
		}
		up := filepath.Dir(root)
		if up == root {
			return "", errors.New("not a git repository: " + dir)
		}
		root = up
	}
}

// Head reads the branch and the commit that dir stands on from git's files. The
// branch is "" on a detached HEAD.
func Head(dir string) (branch, commit string, err error) {
	root, err := repoRoot(dir)
	if err != nil {
		return "", "", err
	}
	own, err := gitrefs.WorktreeGitDir(root)
	if err != nil {
		return "", "", err
	}
	b, err := os.ReadFile(filepath.Join(own, "HEAD"))
	if err != nil {
		return "", "", err
	}
	v := strings.TrimSpace(string(b))
	ref, symbolic := strings.CutPrefix(v, "ref:")
	if !symbolic {
		if len(v) < 40 {
			return "", "", errors.New("HEAD is not a commit")
		}
		return "", v, nil
	}
	ref = strings.TrimSpace(ref)
	common, err := gitrefs.GitDir(root)
	if err != nil {
		return "", "", err
	}
	commit, err = gitrefs.ResolveRef(common, ref)
	if err != nil {
		return "", "", err
	}
	return strings.TrimPrefix(ref, "refs/heads/"), commit, nil
}
