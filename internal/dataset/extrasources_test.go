package dataset

import (
	"bytes"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/pricing"
	"burnmon/internal/scan"
)

// A folder of extra_sources is a root: a rollout-*.jsonl in it is read as
// Codex, any other .jsonl as Claude, each counted once. A folder that does not
// exist is named once in the log.
func TestExtraSourcesReachTheirAdapter(t *testing.T) {
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, home)
	}
	env := newKeepHistoryEnv(t)
	codexTrail := strings.Join([]string{
		`{"timestamp":"2026-09-22T10:41:36.550Z","type":"session_meta","payload":{"session_id":"cx1","id":"cx1","cwd":"C:\\proj\\demo","originator":"codex-tui","source":"cli"}}`,
		`{"timestamp":"2026-09-22T10:41:40.000Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":500,"cached_input_tokens":0,"output_tokens":20,"total_tokens":520}}}}`,
	}, "\n") + "\n"
	rollout := filepath.Join(env.srcDir, "rollout-2026-09-22T10-41-36-cx1.jsonl")
	if err := os.WriteFile(rollout, []byte(codexTrail), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "gone")

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	cfg := pricing.Defaults()
	cfg.WSLScan = "off"
	cfg.ExtraSources = []string{env.srcDir, missing}
	opts := CollectOpts{Seat: "Standard", MonthsN: 1200, RefreshSlow: true}
	for range 2 {
		if _, err := env.c.Collect(&cfg, opts, nil); err != nil {
			t.Fatal(err)
		}
	}
	events, err := env.st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, e := range events {
		if e.Model == "" && e.Input == 0 && e.Output == 0 {
			continue
		}
		got[e.Vendor]++
	}
	// sess-a and sess-b hold the same two request ids in two sessions.
	if got["anthropic"] != 4 || got["openai"] != 1 {
		t.Errorf("turns per vendor = %v, want anthropic 4 and openai 1", got)
	}
	if n := strings.Count(logged.String(), missing); n != 1 {
		t.Errorf("missing folder named %d time(s), want 1", n)
	}
}

// An extra folder that is offline loses no rows, also without keep_history. A
// file deleted from a folder that is there still loses its rows.
func TestOfflineExtraFolderKeepsItsRows(t *testing.T) {
	env := newKeepHistoryEnv(t)
	other := t.TempDir()
	body := bytes.ReplaceAll(env.fix, []byte("2026-09-10"), []byte("2026-09-12"))
	if err := os.WriteFile(filepath.Join(other, "sess-c.jsonl"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	cfg.WSLScan = "off"
	cfg.KeepHistory = false
	// A trailing separator, as a user can type it.
	cfg.ExtraSources = []string{env.srcDir + string(os.PathSeparator)}
	collect := func() {
		t.Helper()
		opts := CollectOpts{Seat: "Standard", MonthsN: 1200, Sources: []string{other}, RefreshSlow: true}
		if _, err := env.c.Collect(&cfg, opts, nil); err != nil {
			t.Fatal(err)
		}
	}
	rows := func(id string) int {
		t.Helper()
		events, err := env.st.EventsForSession(id)
		if err != nil {
			t.Fatal(err)
		}
		return len(events)
	}

	collect()
	a, b := rows("sess-a"), rows("sess-b")
	if a == 0 || b == 0 {
		t.Fatalf("first read: %d and %d rows", a, b)
	}
	away := env.srcDir + "-away"
	if err := os.Rename(env.srcDir, away); err != nil {
		t.Fatal(err)
	}
	collect()
	collect()
	if gotA, gotB := rows("sess-a"), rows("sess-b"); gotA != a || gotB != b {
		t.Fatalf("folder offline: %d and %d rows, want %d and %d", gotA, gotB, a, b)
	}

	if err := os.Rename(away, env.srcDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(env.path("sess-b")); err != nil {
		t.Fatal(err)
	}
	collect()
	if gotA, gotB := rows("sess-a"), rows("sess-b"); gotA != a || gotB != 0 {
		t.Fatalf("file deleted: %d and %d rows, want %d and 0", gotA, gotB, a)
	}
}

// A folder that is there but refuses to list says nothing about its files, so
// their rows stay, also without keep_history. This holds for an extra folder
// itself and for a folder below it.
func TestExtraFolderThatRefusesToListKeepsItsRows(t *testing.T) {
	for _, name := range []string{"the folder", "a folder below it"} {
		t.Run(name, func(t *testing.T) {
			env := newKeepHistoryEnv(t)
			other, root := t.TempDir(), t.TempDir()
			body := bytes.ReplaceAll(env.fix, []byte("2026-09-10"), []byte("2026-09-12"))
			if err := os.WriteFile(filepath.Join(other, "sess-c.jsonl"), body, 0o644); err != nil {
				t.Fatal(err)
			}
			sub := filepath.Join(root, "sub")
			if err := os.Mkdir(sub, 0o755); err != nil {
				t.Fatal(err)
			}
			body = bytes.ReplaceAll(env.fix, []byte("2026-09-10"), []byte("2026-09-13"))
			if err := os.WriteFile(filepath.Join(sub, "sess-d.jsonl"), body, 0o644); err != nil {
				t.Fatal(err)
			}
			cfg := pricing.Defaults()
			cfg.WSLScan = "off"
			cfg.KeepHistory = false
			cfg.ExtraSources = []string{root}
			// A full pass, then a fast pass that reuses what the full pass saw.
			collect := func(full bool) int {
				t.Helper()
				opts := CollectOpts{Seat: "Standard", MonthsN: 1200, Sources: []string{other}, RefreshSlow: full}
				if _, err := env.c.Collect(&cfg, opts, nil); err != nil {
					t.Fatal(err)
				}
				events, err := env.st.EventsForSession("sess-d")
				if err != nil {
					t.Fatal(err)
				}
				return len(events)
			}

			before := collect(true)
			if before == 0 {
				t.Fatal("first read: no rows")
			}
			refused := root
			if name == "a folder below it" {
				refused = sub
			}
			defer func(walk func(string, fs.WalkDirFunc) error) { scan.WalkDir = walk }(scan.WalkDir)
			scan.WalkDir = func(dir string, fn fs.WalkDirFunc) error {
				return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
					if err == nil && p == refused {
						_ = fn(p, d, fs.ErrPermission)
						return fs.SkipDir
					}
					return fn(p, d, err)
				})
			}
			for _, full := range []bool{true, false} {
				if got := collect(full); got != before {
					t.Fatalf("listing refused (full %v): %d rows, want %d", full, got, before)
				}
			}
		})
	}
}
