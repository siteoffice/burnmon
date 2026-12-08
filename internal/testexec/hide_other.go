//go:build !windows

package testexec

import "os/exec"

// Hide does nothing off Windows: no console window appears there.
func Hide(cmd *exec.Cmd) {}
