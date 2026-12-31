package browser

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// DefaultHome is the folder of contract section 2.
func DefaultHome() string {
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "ZND", "browser")
		}
	case "darwin":
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, "Library", "Application Support", "ZND", "browser")
		}
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "share", "ZND", "browser")
}

type realProc struct {
	cmd  *exec.Cmd
	done chan error
}

func (p *realProc) Pid() int           { return p.cmd.Process.Pid }
func (p *realProc) Done() <-chan error { return p.done }
func (p *realProc) Kill() error        { return p.cmd.Process.Kill() }

// RealEnv is the environment of this laptop. noJob leaves the calling process out of the job (tests).
func RealEnv(home string, noJob bool) Env {
	self, _ := os.Executable()
	node := findNode(exec.LookPath, runtime.GOOS)
	e := Env{
		Home: home, Self: self, Node: node, Now: time.Now, Sleep: time.Sleep,
		Exists: func(p string) bool { _, err := os.Stat(p); return err == nil },
		Alive:  pidAlive, Pid: os.Getpid, Identity: processIdentity,
		ChromeCandidates: DefaultChromeCandidates(runtime.GOOS, os.Getenv),
		Kill:             killSupervisor,
		HerdrRunning:     herdrRunning,
		Targets:          QueryTargets,
		MemoryMB:         treeMemoryMB,
		Spawn: func(argv []string) (int, error) {
			os.MkdirAll(home, 0o755)
			for _, breakaway := range []bool{true, false} {
				c := exec.Command(argv[0], argv[1:]...)
				c.Dir = home // not the folder of the caller: that folder could not be renamed or removed while the browser runs
				detach(c, breakaway)
				if err := c.Start(); err != nil {
					if breakaway && canRetryWithoutBreakaway(err) {
						continue
					}
					return 0, err
				}
				pid := c.Process.Pid
				c.Process.Release()
				return pid, nil
			}
			return 0, errors.New("the supervisor could not start")
		},
		StartChrome: func(argv []string) (Proc, error) {
			c := exec.Command(argv[0], argv[1:]...)
			hide(c)
			if err := c.Start(); err != nil {
				return nil, err
			}
			p := &realProc{cmd: c, done: make(chan error, 1)}
			go func() { p.done <- c.Wait() }()
			return p, nil
		},
		Run: func(argv, env []string, in io.Reader, out, errw io.Writer) (int, error) {
			c := exec.Command(argv[0], argv[1:]...)
			c.Env = append(os.Environ(), env...)
			c.Stdin, c.Stdout, c.Stderr = in, out, errw
			err := c.Run()
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return ee.ExitCode(), nil
			}
			if err != nil {
				return -1, err
			}
			return 0, nil
		},
	}
	e.LookPath, e.PortHolder, e.FreePort = exec.LookPath, realPortHolder, realFreePort
	e.StartServer, e.OpenPage, e.ClosePage = realStartServer, realOpenPage, realClosePage
	e.ServerPort, e.PageURL, e.PageTitle, e.Exposed = realServerPort, realPageURL, realPageTitle, realExposed
	e.GuardDownloads = guardDownloads
	if !noJob {
		e.Job = MakeJob
	}
	return e
}

// findNode returns the absolute path of node, or "" when it cannot be trusted. Go looks in the current folder first
// and then returns the error ErrDot with the path: that is a program of the folder, not of the machine, so any
// error means "not found". On Windows only a file called node.exe counts, never node.cmd (blind check S1).
func findNode(look func(string) (string, error), goos string) string {
	p, err := look("node")
	if err != nil || p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return ""
	}
	if goos == "windows" && !strings.EqualFold(path.Base(filepath.ToSlash(abs)), "node.exe") {
		return ""
	}
	return abs
}

// processIdentity is the start time and the program of a process, "" when it does not run or cannot be read.
func processIdentity(pid int) string {
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return ""
	}
	ct, err := p.CreateTime()
	if err != nil {
		return ""
	}
	exe, _ := p.Exe()
	return fmt.Sprintf("%d|%s", ct, strings.ToLower(exe))
}

func pidAlive(pid int) bool {
	ok, err := process.PidExists(int32(pid))
	if err != nil || !ok {
		return false
	}
	if runtime.GOOS != "windows" {
		p, err := os.FindProcess(pid)
		return err == nil && p.Signal(syscall.Signal(0)) == nil
	}
	return true
}

func herdrRunning() bool {
	ps, err := process.Processes()
	if err != nil {
		return true // cannot tell: do not stop the browser for it
	}
	for _, p := range ps {
		if n, err := p.Name(); err == nil && strings.HasPrefix(strings.ToLower(n), "herdr-app") {
			return true
		}
	}
	return false
}

// treeMemoryMB is the working set of a process and its children, in MB.
func treeMemoryMB(pid int) int {
	root, err := process.NewProcess(int32(pid))
	if err != nil {
		return 0
	}
	var sum uint64
	var walk func(p *process.Process, depth int)
	walk = func(p *process.Process, depth int) {
		if mi, err := p.MemoryInfo(); err == nil {
			sum += mi.RSS
		}
		if depth > 4 {
			return
		}
		kids, _ := p.Children()
		for _, k := range kids {
			walk(k, depth+1)
		}
	}
	walk(root, 0)
	return int(sum >> 20)
}
