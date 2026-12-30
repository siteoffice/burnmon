package act

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	shaOld = "1111111111111111111111111111111111111111"
	shaNow = "2222222222222222222222222222222222222222"
)

// fakeVerdicts holds the commits that have a ship verdict.
type fakeVerdicts map[string]bool

func (f fakeVerdicts) Ship(repo, commit string) (bool, error) { return f[repo+"@"+commit], nil }

func TestLandAndTagNeedVerdict(t *testing.T) {
	rows := []struct {
		name     string
		caller   string
		console  bool
		verdicts Verdicts
		runs     bool
	}{
		{"agent, no verdict", "agent claude", false, nil, false},
		{"agent in a console, no verdict", "agent codex", true, nil, false},
		{"agent, older commit", "agent claude", false, fakeVerdicts{"r@" + shaOld: true}, false},
		{"agent, this commit", "agent claude", false, fakeVerdicts{"r@" + shaNow: true}, true},
		{"script", CallerUnknown, false, nil, false},
		{"no caller", "", true, nil, false},
		{"not known in a console", CallerUnknown, true, nil, true},
		{"terminal", CallerTerminal, false, nil, true},
		{"herdr", CallerHerdr, false, nil, true},
		{"window", CallerWindow, false, nil, true},
	}
	for _, name := range []string{"git land", "git tag"} {
		for _, r := range rows {
			t.Run(name+"/"+r.name, func(t *testing.T) {
				log := testLog(t, theCase{})
				log.Caller, log.Console, log.Verdicts = r.caller, r.console, r.verdicts
				ran := 0
				p := Plan{Control: name, Target: "r", Facts: []string{"main", shaNow}}
				_, err := Do(log, Action{Name: name, Plan: p, Yes: true, Seen: p.Hash(), Commit: shaNow,
					Run: func(context.Context) Result { ran++; return Result{} }})
				if r.runs != (ran == 1) || r.runs == errors.Is(err, ErrNoVerdict) {
					t.Errorf("ran %d, err %v", ran, err)
				}
				lines := readLines(t, log.Path)
				if !r.runs && (len(lines) != 1 || !strings.Contains(lines[0].Refused, "ship verdict")) {
					t.Errorf("lines %+v", lines)
				}
			})
		}
	}
	// Save needs no verdict.
	log := testLog(t, theCase{})
	log.Caller = "agent claude"
	if _, err := Do(log, Action{Name: "git save", Plan: Plan{Control: "git_save"}, Yes: true,
		Run: func(context.Context) Result { return Result{} }}); err != nil {
		t.Error(err)
	}
}

func TestHead(t *testing.T) {
	repo := t.TempDir()
	write := func(rel, text string) {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(".git/HEAD", "ref: refs/heads/work/x\n")
	write(".git/refs/heads/work/x", shaNow+"\n")
	write("sub/file", "")
	for _, dir := range []string{repo, filepath.Join(repo, "sub")} {
		if b, c, err := Head(dir); err != nil || b != "work/x" || c != shaNow {
			t.Errorf("%s: %q %q %v", dir, b, c, err)
		}
	}
	write(".git/HEAD", shaOld+"\n")
	if b, c, err := Head(repo); err != nil || b != "" || c != shaOld {
		t.Errorf("detached: %q %q %v", b, c, err)
	}
	// A linked worktree keeps its HEAD apart and its branches in the common dir.
	wt := t.TempDir()
	write(".git/worktrees/w/HEAD", "ref: refs/heads/work/x\n")
	write(".git/worktrees/w/commondir", "../..\n")
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+filepath.Join(repo, ".git", "worktrees", "w")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, c, err := Head(wt); err != nil || b != "work/x" || c != shaNow {
		t.Errorf("worktree: %q %q %v", b, c, err)
	}
	write(".git/HEAD", "ref: refs/heads/none\n")
	if _, _, err := Head(repo); err == nil {
		t.Error("a branch with no commit gave no error")
	}
}
