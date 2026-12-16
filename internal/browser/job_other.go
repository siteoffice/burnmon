//go:build !windows

package browser

import (
	"os/exec"
	"syscall"
)

// MakeJob puts the calling process in its own process group; Kill of a group ends Chrome and the dev servers.
// Built, not started, on the Mac.
func MakeJob() error { return syscall.Setpgid(0, 0) }

func hide(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func detach(c *exec.Cmd, _ bool) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func canRetryWithoutBreakaway(error) bool { return false }
