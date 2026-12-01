package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func zndWaitsArgs(t *testing.T, extra ...string) []string {
	t.Helper()
	root := filepath.Join("..", "..", "internal", "waitscmd", "testdata")
	return append([]string{"waits"}, append(extra, "-config", filepath.Join(root, "empty_config.json"),
		"-foreman", foremanRoot(t, filepath.Join(root, "flow.json")))...)
}

// foremanRoot copies the fixture flow into a temp Foreman folder. The folder is
// built at run time because the repo ignores any folder named flows.
func foremanRoot(t *testing.T, fixture string) string {
	t.Helper()
	b, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "flows", "p", "f")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "flow.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(dir)))
}


func waitsDeps() deps {
	return deps{now: func() time.Time { return time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC) }}
}

// waits_read_only: --dry-run and --yes exit 2 (usage), print nothing on
// stdout and write no audit line.
func TestWaitsReadOnly(t *testing.T) {
	auditPath := filepath.Join(t.TempDir(), "controls-audit.ndjson")
	d := waitsDeps()
	d.audit = func() auditEnv { return auditEnv{Path: auditPath, Now: time.Now} }
	for _, flag := range []string{"--dry-run", "--yes"} {
		var out, errb bytes.Buffer
		if code := run(zndWaitsArgs(t, flag), &out, &errb, d); code != exitUsage {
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

// znd waits --json gives the golden bytes that burnmon-cli waits -json also
// gives (the alias_waits_same test in cmd\burnmon-cli reads the same file).
func TestWaitsJSONGolden(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(zndWaitsArgs(t, "--json"), &out, &errb, waitsDeps()); code != exitOK {
		t.Fatalf("exit %d, stderr %s", code, errb.String())
	}
	want, err := os.ReadFile(filepath.Join("..", "..", "internal", "waitscmd", "testdata", "waits_json.golden"))
	if err != nil {
		t.Fatalf("no golden; output was:\n%s", out.String())
	}
	if got := strings.ReplaceAll(out.String(), "\r\n", "\n"); got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Fatalf("output differs from golden:\n%s", got)
	}
}

func TestWaitsListedInUsage(t *testing.T) {
	var out, errb bytes.Buffer
	run(nil, &out, &errb, deps{})
	if !strings.Contains(errb.String(), "znd waits") {
		t.Fatalf("usage lacks znd waits:\n%s", errb.String())
	}
}
