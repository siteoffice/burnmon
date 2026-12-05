//go:build windows || (darwin && cgo)

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The lamp child start can take many seconds (CreateProcess of an unsigned exe
// under Defender, measured 2.4 to 22.8 s in B20p.1). startLampAsync must give
// the window thread back at once, so SetHtml and the ingest start are never
// held up by it (B20p.2, R1).
func TestStartLampAsyncDoesNotBlockTheCaller(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "burnmon-dev.json"), []byte(`{"lamp_enabled": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	r := newLampRig(t)
	r.child.start = func(exe string, args []string) (lampProc, error) {
		started <- struct{}{}
		<-release
		return &fakeLampProc{done: make(chan struct{})}, nil
	}

	returned := make(chan struct{})
	go func() { startLampAsync(dir, r.child); close(returned) }()
	select {
	case <-returned:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("startLampAsync waited for the lamp start")
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the lamp start never ran")
	}
	close(release)
}

// With the lamp off nothing is started, and the call still returns at once.
func TestStartLampAsyncOffStartsNothing(t *testing.T) {
	r := newLampRig(t)
	startLampAsync(t.TempDir(), r.child)
	time.Sleep(100 * time.Millisecond)
	if len(r.procs) != 0 {
		t.Fatalf("lamp off started %d processes", len(r.procs))
	}
}
