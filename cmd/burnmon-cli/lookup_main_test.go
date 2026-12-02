package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestMain points LOCALAPPDATA at an empty folder, so no test finds this
// laptop's own burnmon.json or store through the shared config lookup (Q20,
// run RP). A test that needs a config sets LOCALAPPDATA itself.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "burnmon-cli-test-localappdata-")
	if err != nil {
		panic(err)
	}
	os.Setenv("LOCALAPPDATA", dir)
	os.Exit(m.Run())
}

// config_lookup (Q20): the alias finds burnmon.json in %LOCALAPPDATA%\burnmon
// like znd waits does, and names it on its stderr.
func TestRunWaitsFindsConfigInLocalAppData(t *testing.T) {
	lad := t.TempDir()
	t.Setenv("LOCALAPPDATA", lad)
	dir := filepath.Join(lad, "burnmon")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "burnmon.json")
	body := `{"foreman_root": ` + strconv.Quote(waitsForemanRoot(t)) + `}`
	if err := os.WriteFile(cfg, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	old := waitsStderr
	waitsStderr = &errb
	defer func() { waitsStderr = old }()
	if code := runWaitsTo(&out, nil); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "open gates: 1") {
		t.Fatalf("foreman_root of the config in LOCALAPPDATA not used:\n%s", out.String())
	}
	if !strings.Contains(errb.String(), "config: "+cfg) {
		t.Fatalf("stderr %q does not name %s", errb.String(), cfg)
	}
}
