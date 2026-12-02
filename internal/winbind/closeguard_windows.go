//go:build windows

package winbind

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	gwlpWndProc = ^uintptr(3) // -4
	wmClose     = 0x0010
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	setWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	callWindowProc   = user32.NewProc("CallWindowProcW")
	postMessage      = user32.NewProc("PostMessageW")
)

// InstallCloseGuard subclasses the window of w so a close request goes through g first. It sets
// g.Post. It returns false when w has no native window handle or Windows refuses the subclass,
// and the window then closes as before.
func InstallCloseGuard(w Window, g *CloseGuard) bool {
	hw, ok := w.(interface{ Window() unsafe.Pointer })
	if !ok {
		return false
	}
	hwnd := uintptr(hw.Window())
	if hwnd == 0 {
		return false
	}
	var old uintptr
	cb := windows.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		if msg == wmClose && g.OnClose() {
			return 0
		}
		r, _, _ := callWindowProc.Call(old, h, msg, wp, lp)
		return r
	})
	old, _, _ = setWindowLongPtr.Call(hwnd, gwlpWndProc, cb)
	if old == 0 {
		return false
	}
	g.Post = func() { _, _, _ = postMessage.Call(hwnd, wmClose, 0, 0) }
	return true
}
