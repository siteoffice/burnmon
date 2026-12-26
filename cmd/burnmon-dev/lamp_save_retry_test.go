//go:build windows

package main

import (
	"os"
	"testing"
	"time"
)

// A reader outside the file lock (the 2 s tick, the toast poll, the lamp child process) can hold
// burnmon-dev.json open while a save renames over it, and on Windows that fails with "Access is denied".
// The save waits for a reader that lets go and refuses when it does not.

func holdOpen(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestSaveDevConfigKeyWaitsForAReaderThatLetsGo(t *testing.T) {
	dir := writeDevJSON(t, `{"retention_days": 3}`)
	held := holdOpen(t, devJSONPath(dir))
	time.AfterFunc(300*time.Millisecond, func() { held.Close() })
	if err := saveStationTheme(dir, "site"); err != nil {
		t.Fatalf("save while a reader held the file for 300 ms: %v", err)
	}
	if got := loadDevConfig(dir).StationTheme; got != "site" {
		t.Errorf("theme = %q, want site", got)
	}
	noTempLeft(t, dir)
}

func TestSaveDevConfigKeyGivesUpOnAHeldFileAndKeepsIt(t *testing.T) {
	const body = `{"retention_days": 3}`
	dir := writeDevJSON(t, body)
	holdOpen(t, devJSONPath(dir))
	if err := saveStationTheme(dir, "site"); err == nil {
		t.Fatal("want an error while the file is held open")
	}
	if b, _ := os.ReadFile(devJSONPath(dir)); string(b) != body {
		t.Errorf("file changed: %s", b)
	}
	noTempLeft(t, dir)
}
