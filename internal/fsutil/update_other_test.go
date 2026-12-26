//go:build !windows

package fsutil

import (
	"os"
	"path/filepath"
	"testing"
)

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func TestUpdateFileMode(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())

	old := filepath.Join(t.TempDir(), "a.json")
	put(t, old, `{"a":1}`)
	if err := os.Chmod(old, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := UpdateFile(old, Options{}, give(`{"a":2}`)); err != nil {
		t.Fatal(err)
	}
	if m, p := mode(t, old), mode(t, old+".prev"); m != 0o640 || p != 0o640 {
		t.Errorf("modes %o and %o, want 640 and 640", m, p)
	}

	for path, want := range map[string]os.FileMode{
		filepath.Join(DataDir(), "a.json"):   0o600,
		filepath.Join(t.TempDir(), "a.json"): 0o644,
	} {
		if err := UpdateFile(path, Options{}, give(`{}`)); err != nil {
			t.Fatal(err)
		}
		if m := mode(t, path); m != want {
			t.Errorf("new file %s has mode %o, want %o", path, m, want)
		}
	}
}
