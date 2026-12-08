//go:build windows

package main

import "fmt"

// pressHold moves the real cursor to the CSS point (cssX, cssY) of the window and holds the left button
// down; pressRelease lets it go. Between the two the page can be read through the eval channel (:active).
func pressHold(hwnd uintptr, cssX, cssY float64) error {
	x, y, err := screenCoords(hwnd, cssX, cssY)
	if err != nil {
		return err
	}
	if ret, _, e := procSetCursorPos.Call(uintptr(x), uintptr(y)); ret == 0 {
		return fmt.Errorf("SetCursorPos: %w", e)
	}
	return sendInputs([]input{mouseInputRecord(mouseeventfLeftDown)})
}

func pressRelease() error {
	return sendInputs([]input{mouseInputRecord(mouseeventfLeftUp)})
}
