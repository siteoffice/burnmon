package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// alias_waits_same: burnmon-cli waits -json gives the same bytes as znd waits
// --json. Both tests read the one golden file in internal\waitscmd\testdata.
func TestAliasWaitsSame(t *testing.T) {
	old := waitsNow
	waitsNow = func() time.Time { return time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { waitsNow = old })
	root := filepath.Join("..", "..", "internal", "waitscmd", "testdata")
	var buf bytes.Buffer
	args := []string{"-json", "-config", filepath.Join(root, "empty_config.json"), "-foreman", foremanRoot(t, filepath.Join(root, "flow.json"))}
	if code := runWaitsTo(&buf, args); code != 0 {
		t.Fatalf("exit %d", code)
	}
	want, err := os.ReadFile(filepath.Join(root, "waits_json.golden"))
	if err != nil {
		t.Fatalf("no golden; output was:\n%s", buf.String())
	}
	if got := strings.ReplaceAll(buf.String(), "\r\n", "\n"); got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Fatalf("output differs from golden:\n%s", got)
	}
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
