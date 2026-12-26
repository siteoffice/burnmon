package fsutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDataDirFollowsLocalAppData(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	if got, want := DataDir(), filepath.Join(dir, "burnmon"); got != want {
		t.Fatalf("DataDir() = %q, want %q", got, want)
	}
}

func TestLockPath(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "a.json")
	lock := LockPath(p)
	below := func(path, folder string) bool {
		return strings.HasPrefix(path, folder+string(filepath.Separator))
	}
	if below(lock, dir) {
		t.Errorf("lock %q lies next to its settings file", lock)
	}
	if !below(lock, filepath.Clean(os.TempDir())) || below(lock, DataDir()) {
		t.Errorf("lock %q of a test binary must be in the temp folder, not in the data folder", lock)
	}
	for _, spelling := range []string{
		dir + string(filepath.Separator) + "sub" + string(filepath.Separator) + ".." + string(filepath.Separator) + "a.json",
		strings.ToUpper(p),
	} {
		if got := LockPath(spelling); got != lock {
			t.Errorf("LockPath(%q) = %q, want %q", spelling, got, lock)
		}
	}
	if other := LockPath(filepath.Join(t.TempDir(), "a.json")); other == lock {
		t.Errorf("two folders share the lock %q", lock)
	}
}
