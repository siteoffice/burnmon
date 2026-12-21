package browser

// Run B50, turn B50.3: tests of `znd browser` (spec 2026-12-15-herdr-panel-live-browser.md, section "New tests",
// and the contract live_browser_contract.md sections 1 to 4 and 6). Fakes stand in for Chrome, the clock and the
// process list. The real Chrome test is in real_test.go.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestChromeArgsLoopbackOnly(t *testing.T) {
	args := ChromeArgs(`C:\p\profile`)
	joined := strings.Join(args, " ")
	for _, want := range []string{"--headless=new", "--remote-debugging-port=0", "--remote-debugging-address=127.0.0.1",
		"--user-data-dir=C:\\p\\profile", "--no-first-run", "--disable-sync", "--disable-background-networking"} {
		if !strings.Contains(joined, want) {
			t.Errorf("chrome args lack %q: %s", want, joined)
		}
	}
	for _, a := range args {
		if strings.HasPrefix(a, "--remote-debugging-address=") && a != "--remote-debugging-address=127.0.0.1" {
			t.Errorf("a debugging address other than 127.0.0.1: %s", a)
		}
		if strings.Contains(a, "0.0.0.0") || strings.Contains(a, "--remote-debugging-pipe") {
			t.Errorf("forbidden argument %s", a)
		}
	}
}

func TestLoopbackURLRefusesOtherHosts(t *testing.T) {
	for _, u := range []string{"ws://127.0.0.1:9222/devtools/browser/x", "http://127.0.0.1:1/json/version"} {
		if err := CheckLoopbackURL(u); err != nil {
			t.Errorf("%s refused: %v", u, err)
		}
	}
	for _, u := range []string{"ws://0.0.0.0:9222/x", "ws://localhost:9222/x", "ws://192.168.1.5:9222/x", "ws://example.com/x", "ws://[::1]:9222/x", "ws://127.0.0.1.evil.com:1/x", ""} {
		if err := CheckLoopbackURL(u); err == nil {
			t.Errorf("%q was accepted", u)
		}
	}
}

func TestFindChromeNeverEdge(t *testing.T) {
	edge := `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`
	chrome := `C:\Program Files\Google\Chrome\Application\chrome.exe`
	all := func(string) bool { return true }
	if got := FindChrome([]string{edge, chrome}, all); got != chrome {
		t.Errorf("chose %q, want chrome", got)
	}
	if got := FindChrome([]string{edge}, all); got != "" {
		t.Errorf("Edge was chosen: %q", got)
	}
	if got := FindChrome([]string{chrome}, func(string) bool { return false }); got != "" {
		t.Errorf("a missing file was chosen: %q", got)
	}
	if !IsEdge(edge) || IsEdge(chrome) || !IsEdge("/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge") {
		t.Error("IsEdge is wrong")
	}
}

func writeJSON(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestProfileAccountRule(t *testing.T) {
	cases := []struct {
		name, prefs, local string
		want               bool
	}{
		{"new profile", `{"signin":{"allowed":true},"account_info":[]}`, `{"profile":{"info_cache":{"Default":{"gaia_id":"","user_name":""}}}}`, false},
		{"account_info", `{"account_info":[{"email":"a@b"}]}`, `{}`, true},
		{"gaia_id", `{}`, `{"profile":{"info_cache":{"Default":{"gaia_id":"123"}}}}`, true},
		{"user_name", `{}`, `{"profile":{"info_cache":{"Default":{"user_name":"a@b"}}}}`, true},
	}
	for _, c := range cases {
		dir := t.TempDir()
		writeJSON(t, filepath.Join(dir, "Default", "Preferences"), c.prefs)
		writeJSON(t, filepath.Join(dir, "Local State"), c.local)
		if got := ProfileHasAccount(dir); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if ProfileHasAccount(filepath.Join(t.TempDir(), "none")) {
		t.Error("a missing profile counts as an account")
	}
}

func TestMCPArgsFixedVersionAndPrivacyFlags(t *testing.T) {
	args := MCPArgs(`C:\p\profile`)
	joined := strings.Join(args, " ")
	for _, want := range []string{"--no-usage-statistics", "--no-performance-crux", "--no-category-performance",
		"--no-category-memory", "--no-category-emulation", "--autoConnect", "--userDataDir C:\\p\\profile", "--idleTimeout 5m"} {
		if !strings.Contains(joined, want) {
			t.Errorf("mcp args lack %q: %s", want, joined)
		}
	}
	if MCPVersion != "1.16.0" {
		t.Errorf("version %s", MCPVersion)
	}
	inst := InstallArgv(`C:\node\node.exe`, `C:\node\node_modules\npm\bin\npm-cli.js`, `C:\h\mcp`)
	if inst[0] != `C:\node\node.exe` || !strings.HasSuffix(inst[1], "npm-cli.js") {
		t.Errorf("install argv does not run node with npm-cli.js: %q", inst)
	}
	ij := strings.Join(inst, " ")
	if !strings.Contains(ij, "chrome-devtools-mcp@1.16.0") || !strings.Contains(ij, "--ignore-scripts") || !strings.Contains(ij, "--prefix") {
		t.Errorf("install argv: %q", inst)
	}
	for _, a := range inst {
		if strings.HasSuffix(strings.ToLower(a), ".cmd") || strings.Contains(a, "npx") {
			t.Errorf("install argv names a .cmd or npx: %q", a)
		}
	}
}

func TestResolveMCPChecksVersionAndBin(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "node_modules", "chrome-devtools-mcp")
	writeJSON(t, filepath.Join(pkg, "package.json"), `{"name":"chrome-devtools-mcp","version":"1.16.0","bin":{"chrome-devtools-mcp":"build/src/index.js"}}`)
	js, err := ResolveMCP(dir)
	if err != nil || js != filepath.Join(pkg, "build", "src", "index.js") {
		t.Fatalf("js %q err %v", js, err)
	}
	writeJSON(t, filepath.Join(pkg, "package.json"), `{"name":"chrome-devtools-mcp","version":"1.17.0","bin":"x.js"}`)
	if _, err := ResolveMCP(dir); !errors.Is(err, ErrMCPMissing) {
		t.Errorf("another version gave %v", err)
	}
	if _, err := ResolveMCP(t.TempDir()); !errors.Is(err, ErrMCPMissing) {
		t.Errorf("no package gave %v", err)
	}
	writeJSON(t, filepath.Join(pkg, "package.json"), `{"version":"1.16.0","bin":"../../evil.js"}`)
	if _, err := ResolveMCP(dir); err == nil {
		t.Error("a bin outside the package was accepted")
	}
}

func TestFindNpmCli(t *testing.T) {
	has := map[string]bool{filepath.Join(`C:\n`, "node_modules", "npm", "bin", "npm-cli.js"): true}
	if got := FindNpmCli(filepath.Join(`C:\n`, "node.exe"), func(p string) bool { return has[p] }); got == "" {
		t.Error("npm-cli.js next to node.exe not found")
	}
	if got := FindNpmCli(filepath.Join(`C:\n`, "node.exe"), func(string) bool { return false }); got != "" {
		t.Errorf("found %q", got)
	}
}

func TestIdleRules(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	idle := NewIdle(clock)
	now = now.Add(29 * time.Minute)
	if stop, _ := idle.Check(0, true); stop {
		t.Error("stopped after 29 minutes")
	}
	now = now.Add(2 * time.Minute)
	if stop, why := idle.Check(0, true); !stop || !strings.Contains(why, "30 minutes") {
		t.Errorf("30 minutes with no attached page: %v %q", stop, why)
	}
	idle = NewIdle(clock)
	now = now.Add(25 * time.Minute)
	idle.Check(1, true)
	now = now.Add(25 * time.Minute)
	if stop, _ := idle.Check(0, true); stop {
		t.Error("an attached page did not reset the timer")
	}
	idle = NewIdle(clock)
	now = now.Add(time.Minute)
	idle.Check(1, true)
	now = now.Add(121 * time.Second)
	if stop, why := idle.Check(1, false); !stop || !strings.Contains(why, "2 minutes") {
		t.Errorf("no herdr-app for 2 minutes: %v %q", stop, why)
	}
	now = now.Add(30 * time.Second)
	idle = NewIdle(clock)
	now = now.Add(time.Minute)
	idle.Check(1, false)
	now = now.Add(30 * time.Second)
	if stop, _ := idle.Check(1, true); stop {
		t.Error("herdr-app back in time still stopped")
	}
}

func newMgr(t *testing.T) (*Manager, *fake) {
	t.Helper()
	f := &fake{t: t, now: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC), alive: map[int]bool{}, chrome: `C:\chrome\chrome.exe`, nextPid: 100}
	home := t.TempDir()
	m := &Manager{E: Env{
		Home: home, Self: `C:\znd\znd.exe`,
		Now: func() time.Time { return f.now }, Sleep: f.sleep,
		Exists: f.exists, Alive: func(pid int) bool { return f.alive[pid] },
		ChromeCandidates: []string{f.chrome},
		Spawn:            f.spawn, Kill: f.kill, StartChrome: f.startChrome, Job: func() error { f.jobs++; return nil },
		HerdrRunning: func() bool { return f.herdr }, Targets: f.targets, MemoryMB: func(int) int { return 321 },
		Pid: func() int { return 7 }, Identity: f.identity,
	}}
	f.m = m
	f.herdr = true
	f.alive[7] = true
	return m, f
}

type fake struct {
	t           *testing.T
	m           *Manager
	now         time.Time
	alive       map[int]bool
	chrome      string
	nextPid     int
	spawned     [][]string
	spawnWrites func(pid int)
	killed      []int
	jobs        int
	herdr       bool
	attached    int
	chromeArgs  [][]string
	chromePort  string // content of DevToolsActivePort that fake Chrome writes
	chromeDone  chan error
	sleeps      int
	onSleep     func(n int)
	noChrome    bool
	reused      map[int]string // pid -> identity of a program that got the number after the supervisor died
	targetErr   error
	beforeKill  func()
}

// identity is the fake of "when did this process start and which program is it": a dead pid has none.
func (f *fake) identity(pid int) string {
	if id, ok := f.reused[pid]; ok {
		return id
	}
	if f.alive[pid] {
		return fmt.Sprintf("id-%d", pid)
	}
	return ""
}

func (f *fake) sleep(d time.Duration) {
	f.now = f.now.Add(d)
	f.sleeps++
	if f.onSleep != nil {
		f.onSleep(f.sleeps)
	}
}

func (f *fake) exists(p string) bool {
	if f.noChrome && p == f.chrome {
		return false
	}
	if p == f.chrome {
		return true
	}
	_, err := os.Stat(p)
	return err == nil
}

func (f *fake) spawn(argv []string) (int, error) {
	f.spawned = append(f.spawned, argv)
	f.nextPid++
	pid := f.nextPid
	f.alive[pid] = true
	if f.spawnWrites != nil {
		f.spawnWrites(pid)
	}
	return pid, nil
}

func (f *fake) kill(pid int) error {
	f.killed = append(f.killed, pid)
	f.alive[pid] = false
	return nil
}

type fakeProc struct {
	f    *fake
	done chan error
}

func (p *fakeProc) Pid() int           { return 555 }
func (p *fakeProc) Done() <-chan error { return p.done }
func (p *fakeProc) Kill() error {
	if p.f.beforeKill != nil {
		p.f.beforeKill()
	}
	p.f.killed = append(p.f.killed, 555)
	select {
	case p.done <- nil:
	default:
	}
	return nil
}

func (f *fake) startChrome(argv []string) (Proc, error) {
	f.chromeArgs = append(f.chromeArgs, argv)
	if f.chromePort != "" {
		writeJSON(f.t, filepath.Join(f.m.E.paths().Profile(), "DevToolsActivePort"), f.chromePort)
	}
	f.chromeDone = make(chan error, 1)
	return &fakeProc{f: f, done: f.chromeDone}, nil
}

func (f *fake) targets(port int) (int, int, error) {
	if f.targetErr != nil {
		return 0, 0, f.targetErr
	}
	return 1, f.attached, nil
}

func TestStatusOffWithoutState(t *testing.T) {
	m, _ := newMgr(t)
	st := m.Status()
	if st.Schema != 1 || st.State != "off" || st.Windows == nil || len(st.Windows) != 0 {
		t.Errorf("%+v", st)
	}
	b, _ := json.Marshal(st)
	for _, key := range []string{`"schema":1`, `"state":"off"`, `"reason"`, `"port"`, `"started_utc"`, `"memory_mb"`, `"sessions"`, `"windows":[]`} {
		if !strings.Contains(string(b), key) {
			t.Errorf("status JSON lacks %s: %s", key, b)
		}
	}
	if strings.Contains(string(b), "env") || strings.Contains(string(b), `"pid"`) {
		t.Errorf("status JSON holds env or pid: %s", b)
	}
}

func TestStatusDeadSupervisorIsOffAndSessionsCount(t *testing.T) {
	m, f := newMgr(t)
	writeState(m.E.paths().State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 1234}, Pid: 42, Ident: "id-42"})
	if st := m.Status(); st.State != "off" {
		t.Errorf("dead supervisor: %s", st.State)
	}
	f.alive[42] = true
	if st := m.Status(); st.State != "live" || st.Port != 1234 {
		t.Errorf("live supervisor: %+v", st)
	}
	sd := m.E.paths().Sessions()
	writeJSON(t, filepath.Join(sd, "900.json"), `{"pid":900,"ident":"id-900"}`)
	writeJSON(t, filepath.Join(sd, "901.json"), `{"pid":901,"ident":"id-901"}`)
	f.alive[900] = true
	if st := m.Status(); st.Sessions != 1 {
		t.Errorf("sessions %d, want 1 (a dead pid does not count)", st.Sessions)
	}
}

func TestStartRefusals(t *testing.T) {
	m, f := newMgr(t)
	f.noChrome = true
	_, err := m.Start()
	var ref *RefusedError
	if !errors.As(err, &ref) || !strings.Contains(err.Error(), "Chrome") {
		t.Fatalf("no chrome: %v", err)
	}
	f.noChrome = false
	writeJSON(t, filepath.Join(m.E.paths().Profile(), "Default", "Preferences"), `{"account_info":[{"email":"a@b"}]}`)
	_, err = m.Start()
	if !errors.As(err, &ref) || !strings.Contains(err.Error(), "account") {
		t.Fatalf("account: %v", err)
	}
	if len(f.spawned) != 0 {
		t.Error("a supervisor was started after a refusal")
	}
}

func TestStartSpawnsOnceAndSecondStartChangesNothing(t *testing.T) {
	m, f := newMgr(t)
	f.spawnWrites = func(pid int) {
		writeState(m.E.paths().State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 4000}, Pid: pid, Ident: fmt.Sprintf("id-%d", pid)})
	}
	st, err := m.Start()
	if err != nil || st.State != "live" || len(f.spawned) != 1 {
		t.Fatalf("%+v %v spawned %d", st, err, len(f.spawned))
	}
	if got := strings.Join(f.spawned[0], " "); got != `C:\znd\znd.exe browser serve` {
		t.Errorf("supervisor argv %q", got)
	}
	if _, err := m.Start(); err != nil || len(f.spawned) != 1 {
		t.Errorf("second start: %v spawned %d", err, len(f.spawned))
	}
}

func TestStartTimesOutAfter30SecondsAndReportsFailed(t *testing.T) {
	m, f := newMgr(t)
	start := f.now
	if _, err := m.Start(); err == nil || !strings.Contains(err.Error(), "30") {
		t.Fatalf("no state came: %v", err)
	}
	if d := f.now.Sub(start); d < 30*time.Second || d > 32*time.Second {
		t.Errorf("waited %v", d)
	}
	m2, f2 := newMgr(t)
	f2.spawnWrites = func(pid int) {
		writeState(m2.E.paths().State(), stateFile{Status: Status{Schema: 1, State: "failed", Reason: "Chrome did not start"}, Pid: pid})
	}
	if _, err := m2.Start(); err == nil || !strings.Contains(err.Error(), "Chrome did not start") {
		t.Errorf("failed state: %v", err)
	}
}

func TestServeStartsChromeAndStopRequestEndsIt(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	f.chromePort = "43211\n/devtools/browser/abc"
	// a stale port file and a lockfile that goes away after three sleeps
	writeJSON(t, filepath.Join(p.Profile(), "DevToolsActivePort"), "11111\n/devtools/browser/old")
	writeJSON(t, filepath.Join(p.Profile(), "lockfile"), "x")
	f.onSleep = func(n int) {
		if n == 3 {
			os.Remove(filepath.Join(p.Profile(), "lockfile"))
		}
		if n == 8 {
			writeJSON(t, filepath.Join(p.Requests(), "r1.json"), `{"op":"stop"}`)
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	if f.jobs != 1 {
		t.Errorf("job made %d times", f.jobs)
	}
	if len(f.chromeArgs) != 1 || !strings.Contains(strings.Join(f.chromeArgs[0], " "), "--remote-debugging-address=127.0.0.1") {
		t.Errorf("chrome args %q", f.chromeArgs)
	}
	if len(f.killed) == 0 || f.killed[0] != 555 {
		t.Errorf("chrome not ended: %v", f.killed)
	}
	var sf stateFile
	readJSONFile(p.State(), &sf)
	if sf.State != "off" || sf.Pid != 7 {
		t.Errorf("final state %+v", sf)
	}
	if _, err := os.Stat(filepath.Join(p.Requests(), "r1.json")); err == nil {
		t.Error("the request stays")
	}
	var reply struct{ OK bool }
	if err := readJSONFile(filepath.Join(p.Requests(), "r1.reply.json"), &reply); err != nil || !reply.OK {
		t.Errorf("no reply: %v", err)
	}
}

func TestServeWritesLiveWithChromePortAndMemory(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	f.chromePort = "43211\n/devtools/browser/abc"
	var seen stateFile
	f.onSleep = func(n int) {
		var sf stateFile
		if readJSONFile(p.State(), &sf) == nil && sf.State == "live" {
			seen = sf
			writeJSON(t, filepath.Join(p.Requests(), "r.json"), `{"op":"stop"}`)
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	if seen.Port != 43211 || seen.MemoryMB != 321 || seen.StartedUTC == "" || seen.Pid != 7 {
		t.Errorf("live state %+v", seen)
	}
}

func TestServeFailsWhenLockfileStays(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	writeJSON(t, filepath.Join(p.Profile(), "lockfile"), "x")
	start := f.now
	if err := m.Serve(); err == nil {
		t.Fatal("serve went on with a lockfile")
	}
	var sf stateFile
	readJSONFile(p.State(), &sf)
	if sf.State != "failed" || sf.Reason != "the last Chrome is still closing, try again in a minute" {
		t.Errorf("state %+v", sf)
	}
	if len(f.chromeArgs) != 0 {
		t.Error("chrome started over a lockfile")
	}
	if d := f.now.Sub(start); d < 30*time.Second || d > 32*time.Second {
		t.Errorf("waited %v", d)
	}
}

func TestServeFailsWhenChromeWritesNoPort(t *testing.T) {
	m, f := newMgr(t)
	if err := m.Serve(); err == nil {
		t.Fatal("no error")
	}
	var sf stateFile
	readJSONFile(m.E.paths().State(), &sf)
	if sf.State != "failed" || len(f.killed) == 0 {
		t.Errorf("%+v killed %v", sf, f.killed)
	}
}

func TestServeStopsWhenNothingIsAttachedFor30Minutes(t *testing.T) {
	m, f := newMgr(t)
	f.chromePort = "43211\n/x"
	f.attached = 0
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	var sf stateFile
	readJSONFile(m.E.paths().State(), &sf)
	if sf.State != "off" || !strings.Contains(sf.Reason, "30 minutes") {
		t.Errorf("%+v", sf)
	}
}

func TestServeStopsWhenHerdrIsGone(t *testing.T) {
	m, f := newMgr(t)
	f.chromePort = "43211\n/x"
	f.attached = 1
	f.herdr = false
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	var sf stateFile
	readJSONFile(m.E.paths().State(), &sf)
	if sf.State != "off" || !strings.Contains(sf.Reason, "2 minutes") {
		t.Errorf("%+v", sf)
	}
}

func TestServeReportsChromeEndingByItself(t *testing.T) {
	m, f := newMgr(t)
	f.chromePort = "43211\n/x"
	f.attached = 1
	f.onSleep = func(n int) {
		if n == 6 {
			f.chromeDone <- errors.New("exit 1")
		}
	}
	if err := m.Serve(); err == nil {
		t.Error("no error")
	}
	var sf stateFile
	readJSONFile(m.E.paths().State(), &sf)
	if sf.State != "failed" || !strings.Contains(sf.Reason, "Chrome ended") {
		t.Errorf("%+v", sf)
	}
}

func TestStopWritesRequestThenKillsIfNoReply(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	writeState(p.State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 1}, Pid: 42, Ident: "id-42"})
	f.alive[42] = true
	// the supervisor answers at the second sleep
	f.onSleep = func(n int) {
		if n == 2 {
			ents, _ := os.ReadDir(p.Requests())
			for _, e := range ents {
				if !strings.HasSuffix(e.Name(), ".reply.json") {
					writeJSON(t, filepath.Join(p.Requests(), strings.TrimSuffix(e.Name(), ".json")+".reply.json"), `{"ok":true}`)
					f.alive[42] = false
				}
			}
		}
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	if len(f.killed) != 0 {
		t.Errorf("killed %v although the supervisor answered", f.killed)
	}
	// no answer: kill after the wait
	m2, f2 := newMgr(t)
	writeState(m2.E.paths().State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 1}, Pid: 43, Ident: "id-43"})
	f2.alive[43] = true
	if err := m2.Stop(); err != nil {
		t.Fatal(err)
	}
	if len(f2.killed) != 1 || f2.killed[0] != 43 {
		t.Errorf("killed %v", f2.killed)
	}
	// off: nothing to do
	m3, f3 := newMgr(t)
	if err := m3.Stop(); err != nil || len(f3.killed) != 0 {
		t.Errorf("off: %v %v", err, f3.killed)
	}
}

func TestDescribeNamesProgramProfileAndAddress(t *testing.T) {
	m, _ := newMgr(t)
	s, err := m.Describe("start")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`C:\chrome\chrome.exe`, "127.0.0.1", "profile", "no window"} {
		if !strings.Contains(s, want) {
			t.Errorf("start description lacks %q: %s", want, s)
		}
	}
	if _, err := m.Describe("stop"); err != nil {
		t.Error(err)
	}
}

// The two calls to www.google.com at the start are off: the question if the address bar may use its AI mode, and the
// connection to the search engine that Chrome opens before anyone searches.
func TestChromeArgsLeaveGoogleSearchAlone(t *testing.T) {
	n := 0
	for _, a := range ChromeArgs("p") {
		if v, ok := strings.CutPrefix(a, "--disable-features="); ok {
			n++
			for _, f := range []string{"AimEnabled", "AimServerRequestOnStartupEnabled", "PreconnectToSearch", "PreconnectFromKeyedService"} {
				if !strings.Contains(","+v+",", ","+f+",") {
					t.Errorf("%s stays on: %s", f, v)
				}
			}
		}
	}
	if n != 1 {
		t.Errorf("%d lists of features: Chrome reads only the last", n)
	}
}

// P-R6: the browser does not look up the hosts of its own background services. Only those hosts are named, so any page
// still opens, a sign-in with Google on a page works, and the check for dangerous sites stays.
func TestChromeArgsBlockOnlyItsOwnBackgroundHosts(t *testing.T) {
	var rules string
	n := 0
	for _, a := range ChromeArgs("p") {
		if v, ok := strings.CutPrefix(a, "--host-resolver-rules="); ok {
			rules, n = v, n+1
		}
	}
	if n != 1 {
		t.Fatalf("%d host rules", n)
	}
	for _, h := range []string{"clientservices.googleapis.com", "update.googleapis.com", "optimizationguide-pa.googleapis.com", "android.clients.google.com", "mtalk.google.com", "clients2.google.com"} {
		if !strings.Contains(rules, "MAP "+h+" ~NOTFOUND") {
			t.Errorf("no rule for %s: %s", h, rules)
		}
	}
	for _, h := range []string{"*", "accounts.google.com", "www.google.com", "safebrowsing", "fonts."} {
		if strings.Contains(rules, h) {
			t.Errorf("the rules touch %s: %s", h, rules)
		}
	}
}
