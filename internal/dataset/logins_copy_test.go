package dataset

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/pricing"
)

// copiedLogins is a main login and a second one made as a copy of it: both hold
// sess-a, the copy has the newer file and only keep lines of it.
func copiedLogins(t *testing.T, env *keepHistoryEnv, keep int) (cfg pricing.Config, second string) {
	t.Helper()
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, home)
	}
	second = filepath.Join(t.TempDir(), "login-two")
	lines := bytes.SplitAfter(env.fix, []byte("\n"))
	if keep <= 0 || keep > len(lines) {
		keep = len(lines)
	}
	for i, d := range []string{filepath.Join(home, ".claude"), second} {
		p := filepath.Join(d, "projects", "demo", "sess-a.jsonl")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		body := env.fix
		if i == 1 {
			body = bytes.Join(lines[:keep], nil)
		}
		if err := os.WriteFile(p, body, 0o644); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(time.Duration(i-2) * time.Hour)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	cfg = pricing.Defaults()
	cfg.WSLScan = "off"
	return cfg, second
}

func collectAll(t *testing.T, env *keepHistoryEnv, cfg *pricing.Config) {
	t.Helper()
	if _, err := env.c.Collect(cfg, CollectOpts{Seat: "Standard", MonthsN: 1200, RefreshSlow: true}, nil); err != nil {
		t.Fatal(err)
	}
}

// Without keep_history, a session that is in both logins stays, also after the
// copy is removed again.
func TestSessionInBothLoginsStays(t *testing.T) {
	env := newKeepHistoryEnv(t)
	cfg, second := copiedLogins(t, env, 0)
	cfg.KeepHistory = false
	collectAll(t, env, &cfg)
	rows := sessionRows(t, env, "sess-a")
	if rows == 0 {
		t.Fatal("no rows from the main login")
	}
	cfg.ClaudeConfigDirs = []string{second}
	for i := 0; i < 2; i++ {
		collectAll(t, env, &cfg)
		if got := sessionRows(t, env, "sess-a"); got != rows {
			t.Fatalf("read %d with the copy added: %d rows, want %d", i+1, got, rows)
		}
	}
	cfg.ClaudeConfigDirs = nil
	collectAll(t, env, &cfg)
	if got := sessionRows(t, env, "sess-a"); got != rows {
		t.Errorf("copy removed again: %d rows, want %d", got, rows)
	}
}

// A session continued in both logins counts the turns of both, once each.
func TestSessionContinuedInBothLogins(t *testing.T) {
	alone := newKeepHistoryEnv(t)
	cfg, _ := copiedLogins(t, alone, 0)
	collectAll(t, alone, &cfg)
	want := sessionRows(t, alone, "sess-a")

	env := newKeepHistoryEnv(t)
	cfg, second := copiedLogins(t, env, 3)
	cfg.ClaudeConfigDirs = []string{second}
	collectAll(t, env, &cfg)
	if got := sessionRows(t, env, "sess-a"); got != want || want < 2 {
		t.Errorf("rows = %d, want %d", got, want)
	}
}
