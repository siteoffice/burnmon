//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/store"
	"burnmon/internal/sysmon"
)

// sandboxExport points every place runExport reads at temp folders and puts one
// row with e's owner and client in the store under the temp data folder.
func sandboxExport(t *testing.T, e schema.Event) *store.Store {
	t.Helper()
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, home)
	}
	trail := filepath.Join(home, ".claude", "projects", "demo")
	if err := os.MkdirAll(trail, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "internal", "adapter", "claude", "testdata", "basic.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trail, "sess-a.jsonl"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(home, "burnmon")
	if err := os.MkdirAll(data, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "burnmon.json"), []byte(`{"wsl_scan":"off"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path, err := store.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e.Vendor, e.SessionID, e.RequestID, e.Model = "anthropic", "s", "r", "claude-x"
	e.At, e.Input, e.Output = time.Now().Add(-time.Hour), 1, 1
	if err := st.UpsertEvents([]schema.Event{e}); err != nil {
		t.Fatal(err)
	}
	return st
}

// "burnmon-dev export" writes no owner or client row without owner rules, also
// not redacted.
func TestDevExportRefusesOwnerRowsWithoutRules(t *testing.T) {
	for name, tc := range map[string]struct {
		event schema.Event
		args  []string
	}{
		"owner":    {event: schema.Event{Owner: "acme"}},
		"client":   {event: schema.Event{Client: "widgets"}},
		"redacted": {event: schema.Event{Owner: "acme"}, args: []string{"--redact"}},
	} {
		t.Run(name, func(t *testing.T) {
			sandboxExport(t, tc.event)
			out := filepath.Join(t.TempDir(), "out")
			if code := runExport(append([]string{"--out", out}, tc.args...)); code != 1 {
				t.Errorf("exit %d, want 1", code)
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Errorf("export wrote a folder: %v", err)
			}
		})
	}
}

// The Burn Report with names follows the same rule. Without names it holds
// none, so it is still written.
func TestBurnReportWithNamesNeedsRules(t *testing.T) {
	st := sandboxExport(t, schema.Event{Owner: "acme"})
	sys, err := sysmon.Open(filepath.Join(t.TempDir(), "sys.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sys.Close()
	cfg := pricing.Defaults()
	dir := t.TempDir()
	res := writeBurnReport(st, sys, &cfg, burnReportRequest{Dir: dir, ShowNames: true}, time.Now(), "salt")
	if res.Error == "" || res.Path != "" {
		t.Errorf("with names: %+v", res)
	}
	if res := writeBurnReport(st, sys, &cfg, burnReportRequest{Dir: dir}, time.Now(), "salt"); res.Error != "" {
		t.Errorf("without names: %s", res.Error)
	}
}
