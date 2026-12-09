package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"burnmon/internal/centre"
	"burnmon/internal/settings"
)

// listRig builds a data folder with a settings file, a root with one repo folder and a cache path
// of its own, so no test touches the real .burnmon folder.
func listRig(t *testing.T, zndJSON string) (deps, *atomic.Int32, string) {
	t.Helper()
	data := t.TempDir()
	if zndJSON != "" {
		if err := os.WriteFile(filepath.Join(data, "znd.json"), []byte(zndJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "one", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "one", ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(t.TempDir(), "git_read.json")
	var calls atomic.Int32
	d := deps{gitList: func() settings.GitListEnv {
		return settings.GitListEnv{DataDir: data, CachePath: cache, Now: time.Now,
			Deps: &centre.GitDeps{Status: func(string) (string, error) { calls.Add(1); return "", nil }}}
	}}
	return d, &calls, root
}

func TestGitListPrintsCacheShape(t *testing.T) {
	d, calls, root := listRig(t, `{"git_read":"local"}`)
	var out, errb bytes.Buffer
	if code := run([]string{"git", "list", "--json", "--root", root}, &out, &errb, d); code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	for _, k := range []string{"read_at", "setting", "root", "line", "pr_line", "repos"} {
		if _, ok := got[k]; !ok {
			t.Errorf("output has no %q", k)
		}
	}
	var repos []map[string]json.RawMessage
	if err := json.Unmarshal(got["repos"], &repos); err != nil || len(repos) != 1 {
		t.Fatalf("repos = %s, %v", got["repos"], err)
	}
	for _, k := range []string{"open_branches", "worktrees", "published", "stops_at"} {
		if _, ok := repos[0][k]; !ok {
			t.Errorf("repo has no %q", k)
		}
	}
	if calls.Load() == 0 {
		t.Error("no git ran for a local reading")
	}
}

func TestGitListRefreshReadsAgain(t *testing.T) {
	d, calls, root := listRig(t, `{"git_read":"local"}`)
	var out, errb bytes.Buffer
	run([]string{"git", "list", "--json", "--root", root}, &out, &errb, d)
	n := calls.Load()
	run([]string{"git", "list", "--json", "--root", root}, &out, &errb, d)
	if calls.Load() != n {
		t.Error("a second call inside 30 s read git again")
	}
	run([]string{"git", "list", "--json", "--refresh", "--root", root}, &out, &errb, d)
	if calls.Load() == n {
		t.Error("--refresh did not read git again")
	}
}

func TestGitListOffReadsNothing(t *testing.T) {
	d, calls, root := listRig(t, `{"git_read":"off"}`)
	var out, errb bytes.Buffer
	if code := run([]string{"git", "list", "--json", "--root", root}, &out, &errb, d); code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}
	if calls.Load() != 0 {
		t.Errorf("off ran git %d times", calls.Load())
	}
	if !strings.Contains(out.String(), `"setting": "off"`) {
		t.Errorf("output does not say off: %s", out.String())
	}
}

func TestGitListIsAReadCommand(t *testing.T) {
	d, _, root := listRig(t, "")
	for _, a := range []string{"--dry-run", "--yes"} {
		var out, errb bytes.Buffer
		if code := run([]string{"git", "list", "--json", "--root", root, a}, &out, &errb, d); code != exitUsage {
			t.Errorf("%s: exit %d, want %d", a, code, exitUsage)
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"git", "list", "--bogus"}, &out, &errb, d); code != exitUsage {
		t.Errorf("unknown flag: exit %d, want %d", code, exitUsage)
	}
}
