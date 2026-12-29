//go:build windows || darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/centre"
	"burnmon/internal/settings"
)

// B26.4, F1: the Git page reads through the one function (settings.ReadGitList), so the cache
// file and the read time are the same ones znd git list prints.
func TestGitViewReadsThroughTheOneFunction(t *testing.T) {
	e, _, _ := rootEnv(t, false)
	data := t.TempDir()
	e.dataDir = data
	writeTo(t, data, "znd.json", `{"git_read":"local"}`)
	cache := filepath.Join(t.TempDir(), "git_read.json")
	calls := 0
	e.gitRead = newGitReadBox(func(refresh bool) settings.GitListEnv {
		calls++
		d := centre.GitDeps{StatusWhy: centre.GitMissingLine}
		return settings.GitListEnv{DataDir: data, Root: e.rootNow(), CachePath: cache, Refresh: refresh, Deps: &d}
	})
	e.git = centre.NewGitScanner(centre.GitDeps{StatusWhy: centre.GitMissingLine})
	// A reading that still runs writes into the temp folders when the test ends, and on macOS the folder
	// removal then fails with "directory not empty". This cleanup runs before the TempDir removal
	// (cleanups run last in, first out) and lets it finish.
	t.Cleanup(func() {
		e.gitRead.wait()
		e.git.Wait()
	})
	v := gitView(e, GitRequest{Rows: 10})
	e.gitRead.wait()
	e.git.Wait()
	if calls != 1 {
		t.Fatalf("the one function ran %d times, want 1", calls)
	}
	if _, err := os.Stat(cache); err != nil {
		t.Fatalf("no cache file written by the one function: %v", err)
	}
	v = gitView(e, GitRequest{Rows: 10})
	c, ok := centre.LoadGitReadCache(cache)
	if !ok || v.ReadAt != c.ReadAt {
		t.Errorf("page read time %q, cache read time %q (ok %v): they must be the same", v.ReadAt, c.ReadAt, ok)
	}
}

// The page asks again while Loading is true, so a poll must not start the next reading: only
// Refresh, another root or setting, or an old reading does.
func TestGitViewPollDoesNotReadAgain(t *testing.T) {
	e, _, _ := rootEnv(t, false)
	data := t.TempDir()
	e.dataDir = data
	writeTo(t, data, "znd.json", `{"git_read":"local"}`)
	cache := filepath.Join(t.TempDir(), "git_read.json")
	calls := 0
	e.gitRead = newGitReadBox(func(refresh bool) settings.GitListEnv {
		calls++
		d := centre.GitDeps{StatusWhy: centre.GitMissingLine}
		return settings.GitListEnv{DataDir: data, Root: e.rootNow(), CachePath: cache, Refresh: refresh, Deps: &d}
	})
	e.git = centre.NewGitScanner(centre.GitDeps{StatusWhy: centre.GitMissingLine})
	wait := func() {
		e.gitRead.wait()
		e.git.Wait()
	}
	t.Cleanup(wait)
	gitView(e, GitRequest{Rows: 10})
	wait()
	if v := gitView(e, GitRequest{Rows: 10}); v.Loading || calls != 1 {
		t.Fatalf("a poll after the reading: loading %v, %d readings, want false and 1", v.Loading, calls)
	}
	if v := gitView(e, GitRequest{Rows: 10, Refresh: true}); !v.Loading || calls != 2 {
		t.Fatalf("Refresh: loading %v, %d readings, want true and 2", v.Loading, calls)
	}
	wait()
	writeTo(t, data, "znd.json", `{"git_read":"github"}`)
	gitView(e, GitRequest{Rows: 10})
	wait()
	if calls != 3 {
		t.Fatalf("another setting: %d readings, want 3", calls)
	}
}

// B26.4, F3: the Control Centre looks for znd.json beside its exe first, as znd does.
func TestGitViewReadsSettingBesideTheExe(t *testing.T) {
	e, _, _ := rootEnv(t, false)
	exe, data := t.TempDir(), t.TempDir()
	e.exeDir, e.dataDir = exe, data
	writeTo(t, exe, "znd.json", `{"git_read":"off"}`)
	writeTo(t, data, "znd.json", `{"git_read":"local"}`)
	e.git = centre.NewGitScanner(centre.GitDeps{StatusWhy: centre.GitMissingLine})
	v := gitView(e, GitRequest{Rows: 10})
	if !strings.Contains(v.Line, "Git reading is off") {
		t.Errorf("znd.json beside the exe says off, the page shows %q", v.Line)
	}
	if got := gitReadNow(e); got != "off" {
		t.Errorf("gitReadNow = %q, want off", got)
	}
}

// B26.4, F2: the row "Git reading" saves git_read to znd.json through internal\settings.
func TestGitReadRowSavesToZndJSON(t *testing.T) {
	e, _, _ := rootEnv(t, false)
	data := t.TempDir()
	e.dataDir = data
	if err := gitReadSet(e, "github"); err != nil {
		t.Fatal(err)
	}
	if got := settings.GitRead("", data); got != "github" {
		t.Errorf("saved value reads %q, want github", got)
	}
	b, _ := os.ReadFile(filepath.Join(data, "znd.json"))
	if !strings.Contains(string(b), `"git_read"`) {
		t.Errorf("znd.json lacks git_read: %s", b)
	}
	if err := gitReadSet(e, "sometimes"); err == nil {
		t.Error("a value outside off, local, github was accepted")
	}
}

// B26.4, F2: the page shows the row with three values, and the old switch is gone.
func TestSettingsPageHasGitReadRow(t *testing.T) {
	ps := pageFunc(t, "pageSettings")
	for _, want := range []string{"row('git_read', 'Git reading'", "'Off'", "'Local git only'", "'Git and GitHub'"} {
		if !strings.Contains(ps, want) {
			t.Errorf("pageSettings lacks %s", want)
		}
	}
	if strings.Contains(ps, "row('git_prs'") || strings.Contains(ps, "'GitHub pull requests'") {
		t.Error("pageSettings still shows the git_prs switch")
	}
	for _, want := range []string{"ccGitRead", "ccGitReadSet"} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	_ = time.Second
}
