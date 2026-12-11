//go:build windows || (darwin && cgo)

package main

import (
	"testing"
	"time"

	"burnmon/internal/lamp"
)

// Morning repair B34.1 (d), Wilco's call of 2026-12-11 (blind check B30, finding F3): a lamp save renames a new
// burnmon-dev.json over the old one. On Windows that fails with "Access is denied" while the follow-up of the
// save before still holds the file open for its read. The save now waits for that read, and only for the read:
// the start of the child (many seconds under Defender) is not in the wait, so the window thread is not held.

// The save waits while a follow-up read of the file runs, and goes on at once when the read is over.
func TestSetLampKeyWaitsOnTheFollowUpReadOfTheFile(t *testing.T) {
	dir := t.TempDir()
	r := newLampRig(t)
	r.child.fileMu.Lock() // a follow-up is reading burnmon-dev.json
	done := make(chan error, 1)
	go func() { done <- setLampKey(dir, "lamp_position", "top-left", r.child) }()
	select {
	case err := <-done:
		t.Fatalf("the save went on while the follow-up read held the file (err %v)", err)
	case <-time.After(150 * time.Millisecond):
	}
	r.child.fileMu.Unlock() // the read is over
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the save after the read: %v", err)
		}
	case <-time.After(pendingWaitLimit):
		t.Fatal("the save did not go on after the read ended")
	}
	waitPending(t, &r.child.pending)
	if got := lampGear(dir).Position; got != "top-left" {
		t.Errorf("saved position %q, want top-left", got)
	}
}

// The read of the follow-up lets go of the file before the child starts, so a slow start never holds a save.
func TestFollowUpReleasesTheFileBeforeTheChildStarts(t *testing.T) {
	dir := t.TempDir()
	r := newLampRig(t)
	if err := setLampKey(dir, "lamp_enabled", true, r.child); err != nil {
		t.Fatal(err)
	}
	waitPending(t, &r.child.pending)
	// Hold the start of the next child: the starter blocks until the test lets it go.
	release := make(chan struct{})
	started := make(chan struct{})
	r.child.start = func(exe string, args []string) (lampProc, error) {
		close(started)
		<-release
		return &fakeLampProc{done: make(chan struct{})}, nil
	}
	r.child.Sync(false)
	if err := setLampKey(dir, "lamp_enabled", true, r.child); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(pendingWaitLimit):
		t.Fatal("the follow-up never started the child")
	}
	saved := make(chan error, 1)
	go func() { saved <- setLampKey(dir, "lamp_size", 150.0, r.child) }()
	select {
	case err := <-saved:
		if err != nil {
			t.Fatalf("save during a slow start: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a save waited for the start of the child, not only for the read")
	}
	close(release)
	waitPending(t, &r.child.pending)
}

// Two lamp saves in a row, with no wait in between, never fail (on Windows: never "Access is denied").
func TestTwoLampSavesInARowNeverFail(t *testing.T) {
	dir := t.TempDir()
	r := newLampRig(t)
	for i := 0; i < 60; i++ {
		pos, lang := "top-left", "nl"
		if i%2 == 1 {
			pos, lang = "top-right", "en"
		}
		if err := setLampKey(dir, "lamp_position", pos, r.child); err != nil {
			t.Fatalf("round %d, first save: %v", i, err)
		}
		if err := setLampKey(dir, "lamp_language", lang, r.child); err != nil {
			t.Fatalf("round %d, second save right after the first: %v", i, err)
		}
	}
	waitPending(t, &r.child.pending)
	g := lampGear(dir)
	if g.Position != "top-right" || g.Language != "en" {
		t.Errorf("the last two saves must stand: %+v", g)
	}
}

// Blind check B34.2, finding F3: the follow-up holds fileMu while it reads the file. The read is held open here
// and the lock must be taken; with the Lock taken out of syncLampFromFile this test fails.
func TestFollowUpHoldsTheFileLockWhileItReads(t *testing.T) {
	dir := t.TempDir()
	r := newLampRig(t)
	inRead := make(chan struct{})
	letGo := make(chan struct{})
	r.child.readSettings = func(string) lamp.Settings {
		close(inRead)
		<-letGo
		return lamp.DefaultSettings()
	}
	go syncLampFromFile(dir, r.child)
	select {
	case <-inRead:
	case <-time.After(pendingWaitLimit):
		t.Fatal("the follow-up never read the file")
	}
	if r.child.fileMu.TryLock() {
		r.child.fileMu.Unlock()
		t.Error("the follow-up read the file without holding fileMu")
	}
	close(letGo)
	// The lock is free again once the read is over.
	deadline := time.Now().Add(pendingWaitLimit)
	for !r.child.fileMu.TryLock() {
		if time.Now().After(deadline) {
			t.Fatal("fileMu was never released after the read")
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.child.fileMu.Unlock()
}
