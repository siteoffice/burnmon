//go:build !windows

package act

import (
	"os/exec"
	"syscall"
)

// Detach gives a worker a session of its own, so it lives on after its caller.
func Detach(c *exec.Cmd, _ bool) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// JobForbidsLeaving is a Windows matter.
func JobForbidsLeaving() bool { return false }

// TieChildren does nothing off Windows: there a child lives on after a killed
// worker.
func TieChildren() error { return nil }
