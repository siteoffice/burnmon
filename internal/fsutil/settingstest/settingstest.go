// Package settingstest holds the tests every writer of a settings file runs.
package settingstest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/filelock"
	"burnmon/internal/fsutil"
)

// RefusesBadFiles runs the subtests broken, cut off, unreadable and locked. For
// each it writes the file, calls save, and fails unless save gives an error and
// the bytes are equal afterwards. valid is a body that save accepts when nothing
// is wrong; the bad bodies are made from it. A caller has its own test that save
// works on valid, so that a refusal here has the right cause.
func RefusesBadFiles(t *testing.T, path, valid string, save func() error) {
	t.Helper()
	trimmed := strings.TrimRight(valid, " \t\r\n")
	for _, c := range []struct {
		name, body, errHas string
		spoil              func(t *testing.T) (restore func())
	}{
		{name: "broken", body: valid + ` "x"`},
		{name: "cut off", body: trimmed[:max(len(trimmed)-1, 0)]},
		{name: "unreadable", body: valid, spoil: func(t *testing.T) func() {
			return MakeUnreadable(t, path)
		}},
		{name: "locked", body: valid, errHas: fsutil.ErrBusy.Error(), spoil: func(t *testing.T) func() {
			HoldLock(t, path)
			return func() {}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			makeFolder(t, path)
			if err := os.Remove(path + ".prev"); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(c.body), 0o644); err != nil {
				t.Fatal(err)
			}
			restore := func() {}
			if c.spoil != nil {
				restore = c.spoil(t)
			}
			err := save()
			restore()
			if err == nil {
				t.Error("save gave no error")
			} else if !strings.Contains(err.Error(), c.errHas) {
				t.Errorf("err = %v, want %q in it", err, c.errHas)
			}
			got, rerr := os.ReadFile(path)
			if rerr != nil || !bytes.Equal(got, []byte(c.body)) {
				t.Errorf("file holds %q (%v), want %q", got, rerr, c.body)
			}
			entries, rerr := os.ReadDir(filepath.Dir(path))
			if rerr != nil {
				t.Fatal(rerr)
			}
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".tmp") || e.Name() == filepath.Base(path)+".prev" {
					t.Errorf("%s is left behind", e.Name())
				}
			}
		})
	}
}

// HoldLock holds the lock of one settings file until the test ends. It makes the
// folder of the file first, as the writer does: the name of the lock depends on
// the links in the path, which can only be resolved in a folder that exists.
func HoldLock(t *testing.T, path string) {
	t.Helper()
	makeFolder(t, path)
	lock := filelock.NewLock(fsutil.LockPath(path))
	ok, err := lock.TryAcquire("settingstest")
	if err != nil || !ok {
		t.Fatalf("hold the lock of %s: %v, %v", path, ok, err)
	}
	t.Cleanup(func() { lock.Release() })
}

func makeFolder(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
}
