package dataset

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"burnmon/internal/pricing"
)

// secondLogin makes a second login folder with one session, sess-c, and points
// the default login at an empty home.
func secondLogin(t *testing.T, fix []byte) string {
	t.Helper()
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, home)
	}
	login := filepath.Join(t.TempDir(), "login-two")
	dir := filepath.Join(login, "projects", "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := bytes.ReplaceAll(fix, []byte("2026-09-10"), []byte("2026-09-12"))
	if err := os.WriteFile(filepath.Join(dir, "sess-c.jsonl"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	return login
}

func sessionRows(t *testing.T, env *keepHistoryEnv, id string) int {
	t.Helper()
	events, err := env.st.EventsForSession(id)
	if err != nil {
		t.Fatal(err)
	}
	return len(events)
}

// A session of the second folder is in the history, and counts once when the
// folder is also in extra_sources, as itself and as its projects folder.
func TestSecondClaudeLoginIsInTheHistory(t *testing.T) {
	env := newKeepHistoryEnv(t)
	login := secondLogin(t, env.fix)
	cfg := pricing.Defaults()
	cfg.WSLScan = "off"
	cfg.ClaudeConfigDirs = []string{login}
	cfg.ExtraSources = []string{login, filepath.Join(login, "projects")}
	if _, err := env.c.Collect(&cfg, CollectOpts{Seat: "Standard", MonthsN: 1200, RefreshSlow: true}, nil); err != nil {
		t.Fatal(err)
	}
	if sessionRows(t, env, "sess-c") == 0 {
		t.Fatal("no rows from the second login")
	}
	if len(env.c.Files) != 1 {
		t.Errorf("files = %q, want sess-c once", env.c.Files)
	}
}

// A login added after the last full pass is read by the next fast pass. An
// offline login keeps its history, also without keep_history.
func TestSecondClaudeLoginAddedAndOffline(t *testing.T) {
	env := newKeepHistoryEnv(t)
	login := secondLogin(t, env.fix)
	cfg := pricing.Defaults()
	cfg.WSLScan = "off"
	cfg.KeepHistory = false
	cfg.ExtraSources = []string{env.srcDir}
	collect := func(full bool) {
		t.Helper()
		if _, err := env.c.Collect(&cfg, CollectOpts{Seat: "Standard", MonthsN: 1200, RefreshSlow: full}, nil); err != nil {
			t.Fatal(err)
		}
	}
	collect(true)
	cfg.ClaudeConfigDirs = []string{login}
	collect(false)
	rows := sessionRows(t, env, "sess-c")
	if rows == 0 {
		t.Fatal("a login added after the full pass is not read")
	}
	if err := os.Rename(login, login+"-away"); err != nil {
		t.Fatal(err)
	}
	collect(true)
	collect(false)
	if got := sessionRows(t, env, "sess-c"); got != rows {
		t.Errorf("login offline: %d rows, want %d", got, rows)
	}
}
