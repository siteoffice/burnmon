package settingstest

import (
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

// MakeUnreadable opens the file with no sharing, so every other read fails until
// restore is called or the test ends.
func MakeUnreadable(t *testing.T, path string) (restore func()) {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	restore = sync.OnceFunc(func() { windows.CloseHandle(h) })
	t.Cleanup(restore)
	return restore
}
