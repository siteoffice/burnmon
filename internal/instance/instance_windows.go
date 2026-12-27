//go:build windows

package instance

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procFindWindowW         = user32.NewProc("FindWindowW")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procIsIconic            = user32.NewProc("IsIconic")
	procShowWindow          = user32.NewProc("ShowWindow")
)

const swRestore = 9 // SW_RESTORE

// The window calls of BringToFront; a test replaces them.
var (
	findWindow = func(title *uint16) uintptr {
		hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(title)))
		return hwnd
	}
	isIconic      = func(hwnd uintptr) bool { r, _, _ := procIsIconic.Call(hwnd); return r != 0 }
	restoreWindow = func(hwnd uintptr) { procShowWindow.Call(hwnd, swRestore) }
	setForeground = func(hwnd uintptr) { procSetForegroundWindow.Call(hwnd) }
)

// AlreadyRunning claims a named mutex for the life of the process. Windows
// reports ERROR_ALREADY_EXISTS when another instance already holds it, even
// though the returned handle is otherwise valid; that is the documented way
// to detect this without a helper class.
func AlreadyRunning(mutexName string) bool {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return false
	}
	_, err = windows.CreateMutex(nil, false, name)
	return errors.Is(err, windows.ERROR_ALREADY_EXISTS)
}

// BringToFront raises the top-level window with this exact title and restores
// it when it is minimised. It does nothing when no such window exists.
func BringToFront(windowTitle string) {
	title, err := windows.UTF16PtrFromString(windowTitle)
	if err != nil {
		return
	}
	hwnd := findWindow(title)
	if hwnd == 0 {
		return
	}
	if isIconic(hwnd) {
		restoreWindow(hwnd)
	}
	setForeground(hwnd)
}
