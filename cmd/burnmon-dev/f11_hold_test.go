package main

import (
	"strings"
	"testing"
)

// BurnMon Dev holds F11 only while its window is in front: it takes the key on
// activate and gives it back on deactivate, minimise and close.
func TestF11HeldOnlyWhileActive(t *testing.T) {
	var calls []string
	k := &f11Key{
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
	k = &f11Key{register: func() bool { return false }, unregister: func() { calls = append(calls, "give") }}
	k.message(wmActivate, 1)
	k.message(wmActivate, 0)
	if k.held || len(calls) != 0 {
		t.Errorf("failed register: held %v, calls %v", k.held, calls)
	}
}
