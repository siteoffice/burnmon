//go:build !windows

package settingstest

import (
	"os"
	"sync"
	"testing"
)

// MakeUnreadable takes every permission off the file until restore is called or
// the test ends. Root reads such a file anyway, so the test is skipped for root.
func MakeUnreadable(t *testing.T, path string) (restore func()) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads a file with mode 000")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	restore = sync.OnceFunc(func() { os.Chmod(path, info.Mode().Perm()) })
	t.Cleanup(restore)
	return restore
}
