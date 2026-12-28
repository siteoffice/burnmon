//go:build windows || darwin

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The live watcher gets the projects folder of both logins, and the gear adds
// and removes one.
func TestSecondClaudeLogin(t *testing.T) {
	home, second := t.TempDir(), filepath.Join(t.TempDir(), "login-two")
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "CODEX_HOME"} {
		t.Setenv(k, home)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	for _, d := range []string{filepath.Join(home, ".claude"), second} {
		if err := os.MkdirAll(filepath.Join(d, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	a := &app{cloudCfgPath: filepath.Join(t.TempDir(), "burnmon.json")}
	got, err := a.claudeLogins("add", second)
	if err != nil || len(got) != 1 || !got[0].Found {
		t.Fatalf("add = %+v, %v", got, err)
	}
	claude, _ := a.nativeRoots()
	for _, d := range []string{filepath.Join(home, ".claude"), second} {
		if !slices.Contains(claude, filepath.Join(d, "projects")) {
			t.Errorf("watcher roots %q lack %s", claude, d)
		}
	}
	if got, err = a.claudeLogins("remove", second); err != nil || len(got) != 0 || len(a.cfg.ClaudeConfigDirs) != 0 {
		t.Fatalf("remove = %+v, %v, in memory %q", got, err, a.cfg.ClaudeConfigDirs)
	}
	for _, want := range []string{`id="secLogins"`, `id="secLoginAdd"`, "window.bdevClaudeLogin", "agent view are read for your main login only"} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page.html lacks %q", want)
		}
	}
}
