//go:build windows || (darwin && cgo)

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/lamp"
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

// B20p.3 F2: switching the lamp on in the gear ran CreateProcess on the window
// thread. setLampKey must save the key, start the follow-up in the background
// and return at once, however long the lamp start takes.
func TestSetLampKeyDoesNotBlockOnTheLampStart(t *testing.T) {
	dir := t.TempDir()
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	r := newLampRig(t)
	r.child.start = func(exe string, args []string) (lampProc, error) {
		started <- struct{}{}
		<-release
		return &fakeLampProc{done: make(chan struct{})}, nil
	}

	returned := make(chan error, 1)
	go func() { returned <- setLampKey(dir, "lamp_enabled", true, r.child) }()
	select {
	case err := <-returned:
		if err != nil {
			close(release)
			t.Fatalf("setLampKey: %v", err)
		}
	case <-time.After(time.Second):
		close(release)
		t.Fatal("setLampKey waited for the lamp start on the caller's thread")
	}
	b, err := os.ReadFile(filepath.Join(dir, "burnmon-dev.json"))
	if err != nil || !lamp.ParseSettings(b).Enabled {
		close(release)
		t.Fatalf("the key was not saved before the return: %v", err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("the lamp start never ran")
	}
	close(release)
	r.child.pending.Wait()
}

// Two quick saves (on, then off) while the first start is still running end
// with the lamp off: the later read of the file wins.
func TestSetLampKeyOnThenOffEndsOff(t *testing.T) {
	dir := t.TempDir()
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	var proc *fakeLampProc
	r := newLampRig(t)
	r.child.start = func(exe string, args []string) (lampProc, error) {
		started <- struct{}{}
		<-release
		proc = &fakeLampProc{done: make(chan struct{})}
		return proc, nil
	}
	if err := setLampKey(dir, "lamp_enabled", true, r.child); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := setLampKey(dir, "lamp_enabled", false, r.child); err != nil {
		t.Fatal(err)
	}
	close(release)
	r.child.pending.Wait()
	if proc == nil || !proc.stopped {
		t.Fatal("on then off left the lamp running")
	}
}
