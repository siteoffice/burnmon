//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// hideChainWindow keeps a console window from appearing for the chained
// status line command (CREATE_NO_WINDOW).
func hideChainWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
