//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procFindWindow = user32.NewProc("FindWindowW")

const herdrExe = "herdr-app.exe"

func newAppEnv() appEnv {
	return appEnv{window: appWindow, find: appProgram, start: startProgram, raise: bringToFront}
}

func appWindow(id string) uintptr {
	if id == "90days" {
		title, err := windows.UTF16PtrFromString("BurnMon")
		if err != nil {
			return 0
		}
		h, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(title)))
		return h
	}
	return windowOfProgram(herdrExe)
}

// windowOfProgram returns a visible top window of a running program.
func windowOfProgram(exe string) uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
		if !windows.IsWindowVisible(hwnd) {
			return 1
		}
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil {
			return 1
		}
		p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			return 1
		}
		defer windows.CloseHandle(p)
		buf := make([]uint16, windows.MAX_PATH)
		n := uint32(len(buf))
		if windows.QueryFullProcessImageName(p, 0, &buf[0], &n) != nil {
			return 1
		}
		if strings.EqualFold(filepath.Base(windows.UTF16ToString(buf[:n])), exe) {
			found = uintptr(hwnd)
			return 0
		}
		return 1
	})
	_ = windows.EnumWindows(cb, nil) // it reports an error when the callback stops it
	return found
}

func appProgram(id string) string {
	name := herdrExe
	if id == "90days" {
		name = "burnmon.exe"
		if self, err := os.Executable(); err == nil {
			beside := filepath.Join(filepath.Dir(self), name)
			if fi, err := os.Stat(beside); err == nil && !fi.IsDir() {
				return beside
			}
		}
	}
	p, err := exec.LookPath(name)
	if err != nil || !filepath.IsAbs(p) {
		return ""
	}
	return p
}

func startProgram(path string) error {
	cmd := exec.Command(path)
	cmd.Dir = filepath.Dir(path)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
