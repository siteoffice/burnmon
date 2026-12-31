package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(b)
}

// The command that replaced mod folders from a local folder is gone.
func TestUpdateModsIsUnknown(t *testing.T) {
	var out, errb bytes.Buffer
	code := run([]string{"update-mods", "--from", "a", "--to", "b", "--yes"}, &out, &errb, deps{})
	if code != exitUsage || !strings.Contains(errb.String(), `unknown command "update-mods"`) {
		t.Errorf("exit %d: %q", code, errb.String())
	}
}

func TestVersionFlag(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"--version"}, &out, &errb, deps{}); code != exitOK || !strings.HasPrefix(out.String(), "znd ") {
		t.Errorf("exit %d, out %q", code, out.String())
	}
}

type auditRig struct {
	path string
	d    deps
}

func newAuditRig(t *testing.T) *auditRig {
	r := &auditRig{path: filepath.Join(t.TempDir(), "a.ndjson")}
	r.d = deps{audit: func() auditEnv {
		return auditEnv{Path: r.path, Now: func() time.Time { return time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC) }}
	}}
	return r
}

func (r *auditRig) run(args ...string) (int, string) {
	var out, errb bytes.Buffer
	code := run(append([]string{"audit"}, args...), &out, &errb, r.d)
	return code, errb.String()
}

func TestAuditValidates(t *testing.T) {
	r := newAuditRig(t)
	bad := [][]string{
		{"--control", "Bad-Name", "--target", "t", "--exit", "0"},
		{"--control", "", "--target", "t", "--exit", "0"},
		{"--control", strings.Repeat("a", 33), "--target", "t", "--exit", "0"},
		{"--control", "quick_job", "--target", "line\nbreak", "--exit", "0"},
		{"--control", "quick_job", "--target", "t"},
		{"--control", "quick_job", "--target", "t", "--exit", "x"},
		{"--control", "quick_job", "--exit", "0"},
		{"--control", "quick_job", "--target", "t", "--exit", "0", "--bogus", "1"},
	}
	for _, args := range bad {
		if code, _ := r.run(args...); code != exitUsage {
			t.Errorf("%v: exit %d, want %d", args, code, exitUsage)
		}
	}
	if _, err := os.Stat(r.path); err == nil {
		t.Error("a bad call wrote a line")
	}
}

func TestAuditWritesOneLine(t *testing.T) {
	r := newAuditRig(t)
	long := strings.Repeat("x", 250)
	if code, errs := r.run("--control", "quick_job", "--target", long, "--exit", "7"); code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	lines := strings.Split(strings.TrimRight(readFile(t, r.path), "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("lines: %v", lines)
	}
	var l struct {
		Control, Target, Time string
		ExitCode              int `json:"exit_code"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &l); err != nil {
		t.Fatal(err)
	}
	if l.Control != "quick_job" || l.ExitCode != 7 || len(l.Target) != 200 || l.Time == "" {
		t.Errorf("line: %+v", l)
	}
}
