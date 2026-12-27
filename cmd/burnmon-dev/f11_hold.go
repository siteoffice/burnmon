// f11_hold.go decides when BurnMon Dev holds the global F11 key. The key is
// system-wide while registered, so the window holds it only while it is in
// front; windowstate.go feeds it the window's messages.
package main

const (
	wmDestroy     = 0x0002
	wmSize        = 0x0005
	wmActivate    = 0x0006
	sizeRestored  = 0
	sizeMinimized = 1
	sizeMaximized = 2
)

// f11Key registers F11 and gives it back; register reports whether the key was
// free. All calls come from the window's own thread.
type f11Key struct {
	register     func() bool
	unregister   func()
	front        func() bool // the window is the one in front of every program
	active, held bool
}

// message takes one message of the window.
func (k *f11Key) message(message uint32, wParam uintptr) {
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
		k.active = false
		k.hold(false)
	}
}

// hold takes or gives back the key. A window can be told it is active while it
// opened behind another program, so the key is only taken when front agrees.
func (k *f11Key) hold(on bool) {
	switch {
	case on == k.held:
	case on && !k.front():
	case on:
		k.held = k.register()
	default:
		k.unregister()
		k.held = false
	}
}
