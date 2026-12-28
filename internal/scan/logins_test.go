package scan

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The login folders are the default, CLAUDE_CONFIG_DIR and the listed ones,
// each once, and each gives its projects folder as a source.
func TestLoginFolders(t *testing.T) {
	home := t.TempDir()
	env, second := filepath.Join(t.TempDir(), "env"), filepath.Join(t.TempDir(), "second")
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(k, home)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", env)
	def := filepath.Join(home, ".claude")
	got := LoginDirs(home, []string{second, env + string(os.PathSeparator), "", def, second})
	if want := []string{def, env, second}; !reflect.DeepEqual(got, want) {
		t.Fatalf("LoginDirs = %q, want %q", got, want)
	}
	for _, d := range []string{def, second} {
		if err := os.MkdirAll(filepath.Join(d, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	n := map[string]int{}
	for _, s := range DefaultSourcesWithOptions(false, second, def) {
		n[s]++
	}
	for _, d := range []string{def, second} {
		if p := filepath.Join(d, "projects"); n[p] != 1 {
			t.Errorf("%s listed %d time(s), want 1", p, n[p])
		}
	}
}
