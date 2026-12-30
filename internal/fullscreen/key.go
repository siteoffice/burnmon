// Package fullscreen is the borderless full screen of BurnMon and BurnMon Dev
// and the F11 key that switches it.
//
// key.go decides when a program holds the global F11 key. The key is
// system-wide while registered, so a window holds it only while it is in front.
package fullscreen

const (
	wmDestroy     = 0x0002
	wmSize        = 0x0005
	wmActivate    = 0x0006
	sizeRestored  = 0
	sizeMinimized = 1
	sizeMaximized = 2
)

// Key registers F11 and gives it back; Register reports whether the key was
// free. All calls come from the window's own thread.
type Key struct {
	Register     func() bool
	Unregister   func()
	Front        func() bool // the window is the one in front of every program
	active, held bool
	closed       bool
}

// Held reports whether the key is registered now.
func (k *Key) Held() bool { return k.held }

// Foreground takes a change of the window in front of every program. A window
// that opened behind another one gets no second "activate" when it is clicked,
// so this is what hands it the key then.
func (k *Key) Foreground(ours bool) {
	if k.closed {
		return
	}
	if ours {
		k.active = true
	}
	k.hold(ours)
}

// Message takes one message of the window.
func (k *Key) Message(message uint32, wParam uintptr) {
	switch message {
	case wmActivate:
		// The low word is the activation, the high word says minimised.
		k.active = wParam&0xFFFF != 0
		k.hold(k.active && (wParam>>16)&0xFFFF == 0)
	case wmSize:
		if wParam == sizeMinimized {
			k.hold(false)
		} else if k.active && (wParam == sizeRestored || wParam == sizeMaximized) {
			k.hold(true)
		}
	case wmDestroy:
		// The close itself. WM_CLOSE can still be held back by the close guard.
		k.active, k.closed = false, true
		k.hold(false)
	}
}

// hold takes or gives back the key. A window can be told it is active while it
// opened behind another program, so the key is only taken when Front agrees.
func (k *Key) hold(on bool) {
	switch {
	case on == k.held:
	case on && !k.Front():
	case on:
		k.held = k.Register()
	default:
		k.Unregister()
		k.held = false
	}
}
