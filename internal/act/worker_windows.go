//go:build windows

package act

import (
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Detach lets a worker live on after its caller. breakaway asks to leave the
// job of the caller, which a job can forbid; then the start fails.
func Detach(c *exec.Cmd, breakaway bool) {
	flags := uint32(windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP)
	if breakaway {
		flags |= windows.CREATE_BREAKAWAY_FROM_JOB
	}
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: flags}
}

// JobForbidsLeaving reports whether this process is in a job that ends its
// processes with itself and lets none leave. A worker would then end with the
// caller.
func JobForbidsLeaving() bool {
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	// The handle 0 asks about the job of this process; it fails without one.
	err := windows.QueryInformationJobObject(0, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), nil)
	if err != nil {
		return false
	}
	f := info.BasicLimitInformation.LimitFlags
	return f&windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE != 0 &&
		f&(windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK|windows.JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK) == 0
}

// TieChildren puts this process in a job of its own that ends with it, so a
// killed worker takes its engine with it. The handle is left open on purpose:
// Windows closes it when the process ends.
func TieChildren() error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err == nil {
		err = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
	}
	if err != nil {
		_ = windows.CloseHandle(job)
	}
	return err
}
