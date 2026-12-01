package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/livecmd"
	"burnmon/internal/livecmd/livecmdtest"
	"burnmon/internal/pricing"
	"burnmon/internal/store"
)

// liveDeps runs "znd live" on a temp store, a fixed clock and a fake collect
// pass: a test never touches the real store or the real session trails.
func liveDeps(t *testing.T) deps {
	path := livecmdtest.Store(t)
	return deps{live: func(warn io.Writer) livecmd.Env {
		return livecmd.Env{
			Now:       func() time.Time { return livecmdtest.FixedNow },
			Warn:      warn,
			StorePath: path,
			Collect:   func(*store.Store, *pricing.Config) error { return nil },
		}
	}}
}

// live_read_only: --dry-run and --yes exit 2 (usage), print nothing on stdout
// and write no audit line.
func TestLiveReadOnly(t *testing.T) {
	auditPath := filepath.Join(t.TempDir(), "controls-audit.ndjson")
	d := liveDeps(t)
	d.audit = func() auditEnv { return auditEnv{Path: auditPath, Now: time.Now} }
	for _, flag := range []string{"--dry-run", "--yes"} {
		var out, errb bytes.Buffer
		if code := run([]string{"live", "--json", flag}, &out, &errb, d); code != exitUsage {
			t.Fatalf("%s: exit %d, want %d", flag, code, exitUsage)
		}
		if out.Len() != 0 {
			t.Fatalf("%s: stdout not empty: %s", flag, out.String())
		}
		if !strings.Contains(errb.String(), "read command") {
			t.Fatalf("%s: stderr = %q", flag, errb.String())
		}
	}
	if _, err := os.Stat(auditPath); err == nil {
		t.Fatal("an audit line was written by a read command")
	}
}

// znd live --json gives the golden bytes that burnmon-cli live -json also
// gives (the alias_live_same test in cmd\burnmon-cli reads the same file).
// LIVE_GOLDEN_WRITE=1 writes the golden once from this command.
func TestLiveJSONGolden(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"live", "--json"}, &out, &errb, liveDeps(t)); code != exitOK {
		t.Fatalf("exit %d, stderr %s", code, errb.String())
	}
	if os.Getenv("LIVE_GOLDEN_WRITE") == "1" {
		if err := os.MkdirAll(filepath.Dir(livecmdtest.GoldenPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(livecmdtest.GoldenPath, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(livecmdtest.GoldenPath)
	if err != nil {
		t.Fatalf("no golden; output was:\n%s", out.String())
	}
	if got := strings.ReplaceAll(out.String(), "\r\n", "\n"); got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Fatalf("output differs from golden:\n%s", got)
	}
}

func TestLiveListedInUsage(t *testing.T) {
	var out, errb bytes.Buffer
	run(nil, &out, &errb, deps{})
	if !strings.Contains(errb.String(), "znd live") {
		t.Fatalf("usage lacks znd live:\n%s", errb.String())
	}
}
