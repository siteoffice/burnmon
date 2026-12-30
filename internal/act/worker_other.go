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
