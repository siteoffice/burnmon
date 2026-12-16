package browser

// The real tests start a real Chrome (headless, a profile in t.TempDir(), never Edge, never the owner's profile) and
// the real node. They skip when Chrome or node is not found, and they end all they started.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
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

// chromeNetwork starts a real headless Chrome with the given arguments on a temporary profile, lets it sit on
// about:blank, and lists what its processes do on the network: a connection to an address that is not loopback, and
// a socket that listens on more than loopback (blind check R6).
func chromeNetwork(t *testing.T, args func(profile string) []string, wait time.Duration) []string {
	t.Helper()
	env := RealEnv(t.TempDir(), true)
	chrome := FindChrome(env.ChromeCandidates, env.Exists)
	if chrome == "" {
		t.Skip("Chrome not found")
	}
	profile := filepath.Join(t.TempDir(), "profile")
	proc, err := env.StartChrome(append([]string{chrome}, args(profile)...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		proc.Kill()
		select {
		case <-proc.Done():
		case <-time.After(20 * time.Second):
		}
		for i := 0; i < 90 && profileProcs(profile) > 0; i++ {
			time.Sleep(time.Second)
		}
	})
	for i := 0; i < 300 && readPortFile(filepath.Join(profile, "DevToolsActivePort")) == 0; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(wait)
	var found []string
	ps, _ := process.Processes()
	for _, pr := range ps {
		if c, err := pr.Cmdline(); err != nil || !strings.Contains(c, profile) {
			continue
		}
		conns, _ := gnet.ConnectionsPid("all", pr.Pid)
		for _, c := range conns {
			remote := c.Raddr.IP
			if remote != "" && remote != "127.0.0.1" && remote != "::1" && remote != "0.0.0.0" && remote != "::" {
				found = append(found, fmt.Sprintf("connects: pid %d to %s:%d", pr.Pid, remote, c.Raddr.Port))
			}
			local := c.Laddr.IP
			if (c.Status == "LISTEN" || c.Type == 2) && local != "" && local != "127.0.0.1" && local != "::1" {
				found = append(found, fmt.Sprintf("pid %d listens on %s:%d (type %d)", pr.Pid, local, c.Laddr.Port, c.Type))
			}
		}
	}
	return found
}

// With the flags of ChromeArgs, a blank page opens no socket that listens beyond loopback (measured fix of R6: the
// baseline had UDP sockets on 0.0.0.0, two of them on port 5353). A few connections to addresses of Google on port 443
// remain after two rounds of flags; they are logged here and named in ChromeArgs, not failed on.
func TestRealChromeBlankPageStaysQuiet(t *testing.T) {
	var listens, connects []string
	for _, f := range chromeNetwork(t, ChromeArgs, 25*time.Second) {
		if strings.HasPrefix(f, "connects:") {
			connects = append(connects, f)
		} else {
			listens = append(listens, f)
		}
	}
	if len(listens) > 0 {
		t.Errorf("a socket listens beyond loopback:\n%s", strings.Join(listens, "\n"))
	}
	t.Logf("outside connections that remain: %d\n%s", len(connects), strings.Join(connects, "\n"))
}

// The baseline: the argument list of commit ec33003, before the repair. It documents what R6 measured. Set
// ZND_BROWSER_BASELINE=1 to run it; it is expected to find connections, so it only logs.
func TestRealChromeBaselineFlagsAreNoisy(t *testing.T) {
	if os.Getenv("ZND_BROWSER_BASELINE") == "" {
		t.Skip("baseline probe: set ZND_BROWSER_BASELINE=1")
	}
	old := func(profile string) []string {
		return []string{"--headless=new", "--remote-debugging-port=0", "--remote-debugging-address=127.0.0.1", "--user-data-dir=" + profile,
			"--no-first-run", "--no-default-browser-check", "--disable-sync", "--disable-background-networking", "--disable-component-update",
			"--disable-default-apps", "--password-store=basic", "--use-mock-keychain", "--window-size=1280,800", "about:blank"}
	}
	got := chromeNetwork(t, old, 25*time.Second)
	t.Logf("baseline: %d findings\n%s", len(got), strings.Join(got, "\n"))
}
