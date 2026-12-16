//go:build !windows

package browser

import (
	"os"
	"os/exec"
	"syscall"
)

// MakeJob makes the calling process the leader of a process group. The supervisor started by detach is a session
// leader already, and the system refuses Setpgid for a session leader, so then the group exists and nothing is
// done (blind check R8). Chrome and the dev servers stay in this group, and killSupervisor ends the group.
// Built, not started, on the Mac.
func MakeJob() error {
	if sid, err := syscall.Getsid(0); err == nil && sid == os.Getpid() {
		return nil
	}
	return syscall.Setpgid(0, 0)
}

// hide leaves the child in the group of its parent, so a kill of the group ends it too.
func hide(c *exec.Cmd) {}

// killSupervisor ends the group of the supervisor: the supervisor, Chrome and the dev servers.
func killSupervisor(pid int) error {
	if err := syscall.Kill(-pid, syscall.SIGKILL); err == nil {
		return nil
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

func detach(c *exec.Cmd, _ bool) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func canRetryWithoutBreakaway(error) bool { return false }

// A dev server stays in the group of the supervisor, so a kill of that group still ends it. Kill walks its children.
// Built, not started, on the Mac.
func prepareServer(c *exec.Cmd) {}

func attachServer(c *exec.Cmd) func() { return nil }
