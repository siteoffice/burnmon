package browser

import (
	"errors"
	"io"
	"os"
	"os/exec"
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
	node, _ := exec.LookPath("node")
	if node != "" {
		if abs, err := filepath.Abs(node); err == nil {
			node = abs
		}
	}
	e := Env{
		Home: home, Self: self, Node: node, Now: time.Now, Sleep: time.Sleep,
		Exists: func(p string) bool { _, err := os.Stat(p); return err == nil },
		Alive:  pidAlive, Pid: os.Getpid,
		ChromeCandidates: DefaultChromeCandidates(runtime.GOOS, os.Getenv),
		Kill: func(pid int) error {
			p, err := os.FindProcess(pid)
			if err != nil {
				return err
			}
			return p.Kill()
		},
		HerdrRunning: herdrRunning,
		Targets:      QueryTargets,
		MemoryMB:     treeMemoryMB,
		Spawn: func(argv []string) (int, error) {
			for _, breakaway := range []bool{true, false} {
				c := exec.Command(argv[0], argv[1:]...)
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
		Run: func(argv []string, in io.Reader, out, errw io.Writer) (int, error) {
			c := exec.Command(argv[0], argv[1:]...)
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
	if !noJob {
		e.Job = MakeJob
	}
	return e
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
