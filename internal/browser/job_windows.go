//go:build windows

package browser

import (
	"os"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// MakeJob puts the calling process in a new job with kill-on-close. Chrome and every dev server it starts later
// are in the job from their first moment, so they end with it, also after a crash. The handle stays open for the
// life of the process.
func MakeJob() error {
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return err
	}
	return windows.AssignProcessToJobObject(h, windows.CurrentProcess())
}

// killSupervisor ends the supervisor; its job ends Chrome and the dev servers with it.
func killSupervisor(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

const (
	createBreakawayFromJob = 0x01000000
	createNoWindow         = 0x08000000
	createNewProcessGroup  = 0x00000200
)

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

// detach lets the supervisor outlive its caller. It asks first to break away from the job of the caller; if
// Windows says "Access is denied", it starts without that flag (contract section 1).
func detach(c *exec.Cmd, breakaway bool) {
	flags := uint32(createNoWindow | createNewProcessGroup)
	if breakaway {
		flags |= createBreakawayFromJob
	}
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: flags}
}

func canRetryWithoutBreakaway(err error) bool { return err != nil }

func prepareServer(c *exec.Cmd) { hide(c) }

// attachServer puts a started dev server in a job of its own with kill-on-close, so Kill ends it and every child it
// started, also a child whose parent has ended (blind check R7). It nests in the job of the supervisor. It returns nil
// when Windows refuses; Kill then walks the children.
func attachServer(c *exec.Cmd) func() {
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		windows.CloseHandle(h)
		return nil
	}
	ph, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(c.Process.Pid))
	if err != nil {
		windows.CloseHandle(h)
		return nil
	}
	defer windows.CloseHandle(ph)
	if err := windows.AssignProcessToJobObject(h, ph); err != nil {
		windows.CloseHandle(h)
		return nil
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			windows.TerminateJobObject(h, 1)
			windows.CloseHandle(h)
		})
	}
}
