//go:build windows

package fatalbox

import "golang.org/x/sys/windows"

// Show opens a native message box with an OK button and a warning icon.
func Show(caption, text string) {
	t, err1 := windows.UTF16PtrFromString(text)
	c, err2 := windows.UTF16PtrFromString(caption)
	if err1 != nil || err2 != nil {
		return
	}
	_, _ = windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_ICONWARNING)
}
