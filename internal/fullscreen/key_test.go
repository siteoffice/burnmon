package fullscreen

import (
	"strings"
	"testing"
)

// A program holds F11 only while its window is in front: it takes the key on
// activate and gives it back on deactivate, minimise and close.
func TestF11HeldOnlyWhileActive(t *testing.T) {
	var calls []string
	front := func() bool { return true }
	k := &Key{
		Front:      front,
		Register:   func() bool { calls = append(calls, "take"); return true },
		Unregister: func() { calls = append(calls, "give") },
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
		k.Message(s.message, s.wParam)
		if k.Held() != s.held {
			t.Fatalf("after %s: held %v, want %v", s.name, k.Held(), s.held)
		}
	}
	if got := strings.Join(calls, " "); got != "take give take give take give take give" {
		t.Errorf("calls: %s", got)
	}

	// Another program may own the key: it is not held, and not given back.
	calls = nil
	k = &Key{Front: front, Register: func() bool { return false }, Unregister: func() { calls = append(calls, "give") }}
	k.Message(wmActivate, 1)
	k.Message(wmActivate, 0)
	if k.Held() || len(calls) != 0 {
		t.Errorf("failed register: held %v, calls %v", k.Held(), calls)
	}
}

// A window that opened behind another program is not told it is active a second
// time when the user clicks it. The change of the foreground window says so.
func TestF11TakenWhenTheWindowComesToTheFrontLater(t *testing.T) {
	inFront := false
	k := &Key{
		Front:      func() bool { return inFront },
		Register:   func() bool { return true },
		Unregister: func() {},
	}
	k.Message(wmActivate, 1)
	inFront = true
	k.Foreground(true)
	if !k.Held() {
		t.Fatal("came to the front: F11 not taken")
	}
	inFront = false
	k.Foreground(false)
	if k.Held() {
		t.Fatal("another program in front: F11 kept")
	}
	k.Message(wmDestroy, 0)
	inFront = true
	k.Foreground(true)
	if k.Held() {
		t.Fatal("closed window: F11 taken")
	}
}

// Windows also sends "activate" to a window that opens behind another program:
// that window does not take F11 until it is the one in front.
func TestF11NotTakenBehindAnotherProgram(t *testing.T) {
	inFront := false
	k := &Key{
		Front:      func() bool { return inFront },
		Register:   func() bool { return true },
		Unregister: func() {},
	}
	for _, m := range []struct {
		message uint32
		wParam  uintptr
	}{{wmActivate, 1}, {wmSize, sizeRestored}, {wmSize, sizeMaximized}} {
		k.Message(m.message, m.wParam)
		if k.Held() {
			t.Fatalf("behind another program, message %#x: F11 taken", m.message)
		}
	}
	inFront = true
	k.Message(wmActivate, 1)
	if !k.Held() {
		t.Fatal("in front: F11 not taken")
	}
}
