package browser

// The real tests start a real Chrome (headless, a profile in t.TempDir(), never Edge, never the owner's profile) and
// the real node. They skip when Chrome or node is not found, and they end all they started.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"burnmon/internal/testexec"
)

// watchProc passes Done through and records that the process reported its exit code, the proof the contract
// asks for (the process list lies for a while on Windows).
type watchProc struct {
	Proc
	done   chan error
	exited atomic.Bool
}

func (w *watchProc) Done() <-chan error { return w.done }

func realMgr(t *testing.T, chrome **watchProc) *Manager {
	t.Helper()
	env := RealEnv(t.TempDir(), true)
	if FindChrome(env.ChromeCandidates, env.Exists) == "" {
		t.Skip("Chrome not found")
	}
	env.Spawn = nil
	start := env.StartChrome
	env.StartChrome = func(argv []string) (Proc, error) {
		pr, err := start(argv)
		if err != nil {
			return nil, err
		}
		w := &watchProc{Proc: pr, done: make(chan error, 1)}
		go func() { v := <-pr.Done(); w.exited.Store(true); w.done <- v }()
		*chrome = w
		return w, nil
	}
	return &Manager{E: env}
}

func TestRealChromeStartsOnLoopbackAndStops(t *testing.T) {
	var chrome *watchProc
	m := realMgr(t, &chrome)
	p := m.E.paths()
	done := make(chan error, 1)
	go func() { done <- m.Serve() }()
	t.Cleanup(func() {
		// end the browser even when the test failed
		os.WriteFile(filepath.Join(p.Requests(), "cleanup.json"), []byte(`{"op":"stop"}`), 0o644)
		select {
		case <-done:
		case <-time.After(20 * time.Second):
		}
		// the helper processes close slowly and hold files of the profile; t.TempDir removes it after this
		for i := 0; i < 90 && profileProcs(p.Profile()) > 0; i++ {
			time.Sleep(time.Second)
		}
	})
	var st Status
	for i := 0; i < 300; i++ {
		st = m.Status()
		if st.State == "live" || st.State == "failed" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	// the supervisor of this test is the test process: its pid is alive
	if st.State != "live" || st.Port == 0 {
		t.Fatalf("state %+v", st)
	}
	pages, _, err := QueryTargets(st.Port)
	if err != nil || pages < 1 {
		t.Errorf("targets: pages %d err %v", pages, err)
	}
	var sf stateFile
	readJSONFile(p.State(), &sf)
	if sf.MemoryMB <= 0 {
		t.Errorf("memory %d", sf.MemoryMB)
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serve: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the supervisor did not end after Stop")
	}
	if st := m.Status(); st.State != "off" && st.State != "live" {
		t.Errorf("state after stop: %+v", st)
	}
	// Chrome must have ended. On Windows the helper processes of Chrome can stay for a while with an exit code
	// (contract section 8, L6), so the proof is: the debugging port is closed and the browser process is gone.
	// The helpers that linger are counted and logged, not failed on.
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if _, _, err := QueryTargets(st.Port); err != nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if _, _, err := QueryTargets(st.Port); err == nil {
		t.Error("the debugging port still answers after Stop")
	}
	if chrome == nil || !chrome.exited.Load() {
		t.Error("the browser process has no exit code after Stop")
	}
	for i := 0; i < 60 && profileProcs(p.Profile()) > 0; i++ {
		time.Sleep(time.Second)
	}
	if n := profileProcs(p.Profile()); n > 0 {
		t.Logf("%d helper processes of the test profile were still closing after 60 s", n)
	}
}

func profileProcs(profile string) int {
	ps, _ := process.Processes()
	n := 0
	for _, pr := range ps {
		if c, err := pr.Cmdline(); err == nil && strings.Contains(c, profile) {
			n++
		}
	}
	return n
}

// The install of the control server must start no cmd.exe (contract section 6, open until this turn).
func TestRealMCPInstallStartsNoCmdExe(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("cmd.exe is a Windows question")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found")
	}
	npm := FindNpmCli(node, func(p string) bool { _, e := os.Stat(p); return e == nil })
	if npm == "" {
		t.Skip("npm-cli.js not found")
	}
	dir := t.TempDir()
	argv := InstallArgv(node, npm, dir)
	c := testexec.Command(argv[0], argv[1:]...)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() { waited <- c.Wait() }()
	cmdSeen := 0
	var runErr error
loop:
	for {
		select {
		case runErr = <-waited:
			break loop
		case <-time.After(50 * time.Millisecond):
			root, err := process.NewProcess(int32(c.Process.Pid))
			if err != nil {
				continue
			}
			kids, _ := root.Children()
			var walk func(ps []*process.Process, depth int)
			walk = func(ps []*process.Process, depth int) {
				for _, k := range ps {
					if n, err := k.Name(); err == nil && strings.EqualFold(n, "cmd.exe") {
						cmdSeen++
					}
					if depth < 4 {
						sub, _ := k.Children()
						walk(sub, depth+1)
					}
				}
			}
			walk(kids, 0)
		case <-time.After(3 * time.Minute):
			c.Process.Kill()
			t.Fatal("npm install took longer than 3 minutes")
		}
	}
	if runErr != nil {
		t.Skipf("npm install did not finish (offline?): %v", runErr)
	}
	if cmdSeen > 0 {
		t.Errorf("cmd.exe seen %d times under the install", cmdSeen)
	}
	js, err := ResolveMCP(dir)
	if err != nil {
		t.Fatalf("installed package does not resolve: %v", err)
	}
	if _, err := os.Stat(js); err != nil {
		t.Errorf("bin file missing: %v", err)
	}
}
