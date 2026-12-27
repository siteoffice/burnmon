package main

import (
	"strings"
	"testing"
)

// BurnMon Dev holds F11 only while its window is in front: it takes the key on
// activate and gives it back on deactivate, minimise and close.
func TestF11HeldOnlyWhileActive(t *testing.T) {
	var calls []string
	front := func() bool { return true }
	k := &f11Key{
		front:      front,
		register:   func() bool { calls = append(calls, "take"); return true },
		unregister: func() { calls = append(calls, "give") },
	}
	const minimised = 1 << 16 // HIWORD of WM_ACTIVATE's wParam
	steps := []struct {
		name    string
		message uint32
		wParam  uintptr
		held    bool
	}{
		{"activate", wmActivate, 1, true},
		{"activate by click", wmActivate, 2, true},
		{"deactivate", wmActivate, 0, false},
		{"activate again", wmActivate, 1, true},
		{"minimise", wmSize, sizeMinimized, false},
		{"restore", wmSize, sizeRestored, true},
		{"activated while minimised", wmActivate, 1 | minimised, false},
		{"maximise", wmSize, sizeMaximized, true},
		{"close", wmDestroy, 0, false},
		{"resize after close", wmSize, sizeRestored, false},
		{"resize in the background", wmSize, sizeRestored, false},
	}
	for _, s := range steps {
		k.message(s.message, s.wParam)
		if k.held != s.held {
			t.Fatalf("after %s: held %v, want %v", s.name, k.held, s.held)
		}
	}
	if got := strings.Join(calls, " "); got != "take give take give take give take give" {
		t.Errorf("calls: %s", got)
	}

	// Another program may own the key: it is not held, and not given back.
	calls = nil
	k = &f11Key{front: front, register: func() bool { return false }, unregister: func() { calls = append(calls, "give") }}
	k.message(wmActivate, 1)
	k.message(wmActivate, 0)
	if k.held || len(calls) != 0 {
		t.Errorf("failed register: held %v, calls %v", k.held, calls)
	}
}

// Windows also sends "activate" to a window that opens behind another program:
// that window does not take F11 until it is the one in front.
func TestF11NotTakenBehindAnotherProgram(t *testing.T) {
	inFront := false
	k := &f11Key{
		front:      func() bool { return inFront },
		register:   func() bool { return true },
		unregister: func() {},
	}
	for _, m := range []struct {
		message uint32
		wParam  uintptr
	}{{wmActivate, 1}, {wmSize, sizeRestored}, {wmSize, sizeMaximized}} {
		k.message(m.message, m.wParam)
		if k.held {
			t.Fatalf("behind another program, message %#x: F11 taken", m.message)
		}
	}
	inFront = true
	k.message(wmActivate, 1)
	if !k.held {
		t.Fatal("in front: F11 not taken")
	}
}
