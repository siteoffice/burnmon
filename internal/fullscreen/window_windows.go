//go:build windows

package fullscreen

import (
	"log"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGetWindowPlacement  = user32.NewProc("GetWindowPlacement")
	procSetWindowPlacement  = user32.NewProc("SetWindowPlacement")
	procMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW     = user32.NewProc("GetMonitorInfoW")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procGetWindowLongPtrW   = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW   = user32.NewProc("SetWindowLongPtrW")
	procRegisterHotKey      = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey    = user32.NewProc("UnregisterHotKey")
	procSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procSetWinEventHook     = user32.NewProc("SetWinEventHook")
	procGetCurrentThreadID  = kernel32.NewProc("GetCurrentThreadId")
)

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

// placement mirrors Win32's WINDOWPLACEMENT, 44 bytes.
type placement struct {
	Length, Flags, ShowCmd       uint32
	PtMinPosition, PtMaxPosition point
	RcNormalPosition             rect
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

// msg mirrors Win32's MSG, through the fields the hook reads.
type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

// cwp mirrors CWPSTRUCT, what a WH_CALLWNDPROC hook gets.
type cwp struct {
	lParam, wParam uintptr
	message        uint32
	hwnd           uintptr
}

const (
	gwlStyle = ^uintptr(15) // GWL_STYLE (-16), sign-extended for a 64-bit call
	// frameStyle is every style bit of a titled, resizable window with a
	// system menu: without them the window is borderless.
	frameStyle = 0x00C00000 | 0x00040000 | 0x00020000 | 0x00010000 | 0x00080000

	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpNoZOrder      = 0x0004
	swpFrameChanged  = 0x0020
	swpShowWindow    = 0x0040
	swpNoOwnerZOrder = 0x0200

	monitorDefaultToNearest = 2

	vkF11         = 0x7A
	modNoRepeat   = 0x4000
	wmHotkey      = 0x0312
	whGetMessage  = 3
	whCallWndProc = 4
	hcAction      = 0
	f11HotkeyID   = 1

	eventSystemForeground = 3
)

// Window is the full screen of one window.
type Window struct {
	hwnd uintptr
	// active is read by the window state saver on its own goroutine.
	active    atomic.Bool
	prevStyle uintptr
	prevPlace placement
}

// New is the full screen of the window hwnd. A zero hwnd does nothing.
func New(hwnd uintptr) *Window { return &Window{hwnd: hwnd} }

// Active reports whether the window is full screen.
func (w *Window) Active() bool { return w.active.Load() }

// Enter makes the window cover its monitor, without a border.
func (w *Window) Enter() {
	if w.hwnd == 0 || w.active.Load() {
		return
	}
	place := placement{Length: uint32(unsafe.Sizeof(placement{}))}
	if ret, _, _ := procGetWindowPlacement.Call(w.hwnd, uintptr(unsafe.Pointer(&place))); ret == 0 {
		return
	}
	style, _, _ := procGetWindowLongPtrW.Call(w.hwnd, gwlStyle)
	mon, _, _ := procMonitorFromWindow.Call(w.hwnd, monitorDefaultToNearest)
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ret, _, _ := procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); ret == 0 {
		return
	}
	w.prevStyle, w.prevPlace = style, place
	w.active.Store(true)
	r := mi.RcMonitor
	procSetWindowLongPtrW.Call(w.hwnd, gwlStyle, style&^uintptr(frameStyle))
	procSetWindowPos.Call(w.hwnd, 0,
		uintptr(uint32(r.Left)), uintptr(uint32(r.Top)),
		uintptr(uint32(r.Right-r.Left)), uintptr(uint32(r.Bottom-r.Top)),
		swpFrameChanged|swpNoOwnerZOrder|swpShowWindow)
}

// Exit puts the window back. It does nothing when it is not full screen, so Esc
// can always call it.
func (w *Window) Exit() {
	if !w.active.Load() {
		return
	}
	procSetWindowLongPtrW.Call(w.hwnd, gwlStyle, w.prevStyle)
	place := w.prevPlace
	procSetWindowPlacement.Call(w.hwnd, uintptr(unsafe.Pointer(&place)))
	procSetWindowPos.Call(w.hwnd, 0, 0, 0, 0, 0, swpFrameChanged|swpNoMove|swpNoSize|swpNoZOrder)
	w.active.Store(false)
}

// Toggle enters or leaves full screen.
func (w *Window) Toggle() {
	if w.active.Load() {
		w.Exit()
	} else {
		w.Enter()
	}
}

// InstallF11 makes F11 toggle the full screen while the window is in front.
// WebView2 keeps F11 as a browser key and the page never sees it, so this is a
// global hotkey with two hooks on the window's own thread: one follows the
// activation and the size, one reacts to the key. Call it on that thread,
// before its message loop runs.
func (w *Window) InstallF11() {
	hwnd := w.hwnd
	if hwnd == 0 {
		return
	}
	front := func() bool {
		fg, _, _ := procGetForegroundWindow.Call()
		return fg == hwnd
	}
	key := &Key{
		Front: front,
		Register: func() bool {
			ret, _, err := procRegisterHotKey.Call(hwnd, f11HotkeyID, modNoRepeat, vkF11)
			if ret == 0 {
				log.Println("could not register the F11 hotkey:", err)
			}
			return ret != 0
		},
		Unregister: func() { procUnregisterHotKey.Call(hwnd, f11HotkeyID) },
	}
	thread, _, _ := procGetCurrentThreadID.Call()
	// WM_ACTIVATE and WM_SIZE are sent, not posted, so WH_GETMESSAGE never sees
	// them; a WH_CALLWNDPROC hook does.
	sent := windows.NewCallback(func(nCode int32, wParam uintptr, lParam unsafe.Pointer) uintptr {
		if nCode >= 0 {
			if m := (*cwp)(lParam); m.hwnd == hwnd {
				key.Message(m.message, m.wParam)
			}
		}
		ret, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(lParam))
		return ret
	})
	if ret, _, err := procSetWindowsHookExW.Call(whCallWndProc, sent, 0, thread); ret == 0 {
		log.Println("could not install the F11 window hook:", err)
		return
	}
	// A click in the WebView of a window that opened behind another program
	// sends the window nothing new, so the change of the foreground window is
	// followed too. The event arrives on this thread, through its message loop.
	foreground := windows.NewCallback(func(hook, event, fg, object, child, tid, at uintptr) uintptr {
		key.Foreground(fg == hwnd)
		return 0
	})
	if ret, _, err := procSetWinEventHook.Call(eventSystemForeground, eventSystemForeground, 0, foreground, 0, 0, 0); ret == 0 {
		log.Println("could not follow the foreground window for F11:", err)
	}
	// A window that starts in front may have had its first activate already.
	if front() {
		key.Message(wmActivate, 1)
	}
	posted := windows.NewCallback(func(nCode int32, wParam uintptr, lParam unsafe.Pointer) uintptr {
		if nCode == hcAction {
			m := (*msg)(lParam)
			// A press queued just before the window lost the front must not
			// toggle it. No foreground window at all means no other program.
			if fg, _, _ := procGetForegroundWindow.Call(); m.Message == wmHotkey && m.WParam == f11HotkeyID && (fg == 0 || fg == hwnd) {
				w.Toggle()
			}
		}
		ret, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(lParam))
		return ret
	})
	if ret, _, err := procSetWindowsHookExW.Call(whGetMessage, posted, 0, thread); ret == 0 {
		log.Println("could not install the F11 key hook:", err)
	}
}
