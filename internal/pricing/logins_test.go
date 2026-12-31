package pricing

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// claude_config_dirs loads, is empty by default, and a save of another key by
// either app keeps it.
func TestClaudeConfigDirsKey(t *testing.T) {
	if d := Defaults().ClaudeConfigDirs; len(d) != 0 {
		t.Fatalf("default = %q, want empty", d)
	}
	p := filepath.Join(t.TempDir(), "burnmon.json")
	second := filepath.Join(t.TempDir(), "second")
	if err := WriteConfigKey(p, "claude_config_dirs", []string{second}); err != nil {
		t.Fatal(err)
	}
	if err := WriteConfigKey(p, "cloud_pull", true); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err != nil || !reflect.DeepEqual(cfg.ClaudeConfigDirs, []string{second}) {
		t.Fatalf("loaded %q, %v; want %q", cfg.ClaudeConfigDirs, err, second)
	}
}

// Settings adds and removes one folder. A relative path is refused, a folder
// that is already listed is not listed twice, and a missing folder says so.
func TestEditClaudeLogins(t *testing.T) {
	p := filepath.Join(t.TempDir(), "burnmon.json")
	there, gone := t.TempDir(), filepath.Join(t.TempDir(), "gone")
	got, err := EditClaudeLogins(p, "list", "")
	if err != nil || len(got) != 0 {
		t.Fatalf("list of no file = %+v, %v", got, err)
	}
	if err := os.Mkdir(filepath.Join(there, "projects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("list made the file")
	}
	if _, err := EditClaudeLogins(p, "add", "not/absolute"); err == nil {
		t.Fatal("a relative folder was accepted")
	}
	// Windows "Copy as path" puts quotes around a path.
	for _, add := range []string{`"` + there + `"`, gone, there + string(os.PathSeparator)} {
		if got, err = EditClaudeLogins(p, "add", add); err != nil {
			t.Fatal(err)
		}
	}
	want := []ClaudeLogin{{Path: there, Found: true}, {Path: gone, Note: "not found now; its history stays"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("after add = %+v, want %+v", got, want)
	}
	if got, err = EditClaudeLogins(p, "remove", there); err != nil || !reflect.DeepEqual(got, want[1:]) {
		t.Fatalf("after remove = %+v, %v", got, err)
	}
	cfg, err := Load(p)
	if err != nil || !reflect.DeepEqual(LoginPaths(got), cfg.ClaudeConfigDirs) {
		t.Fatalf("file holds %q, %v", cfg.ClaudeConfigDirs, err)
	}
	if _, err := EditClaudeLogins(p, "drop", there); err == nil {
		t.Fatal("an unknown action was accepted")
	}
}
