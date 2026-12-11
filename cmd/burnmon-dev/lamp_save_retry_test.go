//go:build windows

package main

import (
	"errors"
	"io/fs"
	"os"
	"testing"
	"time"
)

// Blind check B34.2, finding F2: a reader outside the file lock (the 2 s tick, the toast poll, the lamp child
// process) can hold burnmon-dev.json open while a save renames over it, and on Windows that fails with
// "Access is denied". saveDevConfigKey tries the rename again a few times, 20 ms apart, and only for that error.

func fastRetry(t *testing.T) {
	t.Helper()
	old := renameRetryPause
	renameRetryPause = time.Millisecond
	t.Cleanup(func() { renameRetryPause = old })
}

func TestSaveDevConfigKeyRetriesARenameThatIsAccessDenied(t *testing.T) {
	fastRetry(t)
	dir := writeDevJSON(t, `{"retention_days": 3}`)
	oldRename := renameFile
	calls := 0
	renameFile = func(a, b string) error {
		calls++
		if calls < 3 {
			return &os.LinkError{Op: "rename", Old: a, New: b, Err: fs.ErrPermission}
		}
		return oldRename(a, b)
	}
	defer func() { renameFile = oldRename }()
	if err := saveStationTheme(dir, "site"); err != nil {
		t.Fatalf("save after two denied renames: %v", err)
	}
	if calls != 3 {
		t.Errorf("rename tried %d times, want 3", calls)
	}
	noTempLeft(t, dir)
}

func TestSaveDevConfigKeyGivesUpAfterTheRetriesAndKeepsTheFile(t *testing.T) {
	fastRetry(t)
	const body = `{"retention_days": 3}`
	dir := writeDevJSON(t, body)
	oldRename := renameFile
	calls := 0
	renameFile = func(a, b string) error {
		calls++
		return &os.LinkError{Op: "rename", Old: a, New: b, Err: fs.ErrPermission}
	}
	defer func() { renameFile = oldRename }()
	if err := saveStationTheme(dir, "site"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("err = %v, want the access error", err)
	}
	if calls != renameRetryMax {
		t.Errorf("rename tried %d times, want %d", calls, renameRetryMax)
	}
	if b, _ := os.ReadFile(devJSONPath(dir)); string(b) != body {
		t.Errorf("file changed: %s", b)
	}
	noTempLeft(t, dir)
}

func TestSaveDevConfigKeyDoesNotRetryOtherErrors(t *testing.T) {
	fastRetry(t)
	dir := writeDevJSON(t, `{"retention_days": 3}`)
	oldRename := renameFile
	calls := 0
	boom := errors.New("disk full")
	renameFile = func(string, string) error { calls++; return boom }
	defer func() { renameFile = oldRename }()
	if err := saveStationTheme(dir, "site"); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the disk error", err)
	}
	if calls != 1 {
		t.Errorf("rename tried %d times, want 1", calls)
	}
}
