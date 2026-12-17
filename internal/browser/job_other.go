//go:build !windows

package browser

import (
	"os"
	"os/exec"
	"syscall"

	"github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/unix"
)

// MakeJob makes the calling process the leader of a process group. The supervisor started by detach is a session
// leader already, and the system refuses Setpgid for a session leader, so then the group exists and nothing is
// done (blind check R8). Getsid comes from x/sys: the syscall package has it on macOS only, not on Linux. Chrome stays in this group; each dev server gets a group of its own (prepareServer), and
// killSupervisor ends the groups of its children too.
// Built, not started, on the Mac.
func MakeJob() error {
	if sid, err := unix.Getsid(0); err == nil && sid == os.Getpid() {
		return nil
	}
	return syscall.Setpgid(0, 0)
}

// hide leaves the child in the group of its parent, so a kill of the group ends it too.
func hide(c *exec.Cmd) {}

// killSupervisor ends the group of the supervisor (the supervisor and Chrome) and, first, the group of each child,
// which holds a dev server and what it started. A dev server whose own first process has ended is no child of the
// supervisor any more, so a SIGKILL of the supervisor can leave it; its Kill (attachServer) does not.
func killSupervisor(pid int) error {
	if p, err := process.NewProcess(int32(pid)); err == nil {
		kids, _ := p.Children()
		for _, k := range kids {
			if g, err := syscall.Getpgid(int(k.Pid)); err == nil && g == int(k.Pid) {
				syscall.Kill(-g, syscall.SIGKILL)
			}
		}
	}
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

// prepareServer makes the dev server the leader of a group of its own. Its children stay in that group also after
// the server itself has ended and they belong to init, so one signal to the group ends them all, as the job does on
// Windows (blind check R7). Built, not started, on the Mac.
func prepareServer(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// attachServer returns the kill of the group of the server. The system does not give the number of a group to a new
// process while that group has a member, so the signal cannot reach another program while any of the server's
// processes lives; once all have ended it finds no group and does nothing.
func attachServer(c *exec.Cmd) func() {
	pgid := c.Process.Pid
	return func() { syscall.Kill(-pgid, syscall.SIGKILL) }
}
