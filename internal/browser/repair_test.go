package browser

// Run B50, turn B50.5: a test for each stop and repair finding of the blind check
// (C:\ZND\10_holding\04_assets\2026-12-16_live-browser-program_blind_check.md). Each one failed before the repair.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func lockPath(m *Manager) string { return filepath.Join(m.E.Home, "supervisor.lock") }

// S1: a node.exe or node.cmd in the start folder must never be taken for node.
func TestFindNodeRefusesDotAndShellFiles(t *testing.T) {
	look := func(p string, err error) func(string) (string, error) {
		return func(string) (string, error) { return p, err }
	}
	if got := findNode(look(`.\node.exe`, errors.New("dot")), "windows"); got != "" {
		t.Errorf("a LookPath warning was dropped: %q", got)
	}
	if got := findNode(look(`C:\p\node.cmd`, nil), "windows"); got != "" {
		t.Errorf("a .cmd was taken: %q", got)
	}
	if got := findNode(look("", errors.New("none")), "windows"); got != "" {
		t.Errorf("%q", got)
	}
	if got := findNode(look(`C:\Program Files\nodejs\node.exe`, nil), "windows"); got != `C:\Program Files\nodejs\node.exe` && runtime.GOOS == "windows" {
		t.Errorf("the real node was refused: %q", got)
	}
}

func TestRealEnvIgnoresPlantedNodeInStartFolder(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the current folder is searched first on Windows only")
	}
	dir := t.TempDir()
	for _, n := range []string{"node.exe", "node.cmd"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	t.Setenv("PATH", t.TempDir())
	if v, ok := os.LookupEnv("NoDefaultCurrentDirectoryInExePath"); ok {
		os.Unsetenv("NoDefaultCurrentDirectoryInExePath")
		t.Cleanup(func() { os.Setenv("NoDefaultCurrentDirectoryInExePath", v) })
	}
	if env := RealEnv(t.TempDir(), true); env.Node != "" {
		t.Errorf("planted node taken: %q", env.Node)
	}
}

// S2: only one supervisor. A second serve leaves at once and writes nothing.
func TestSecondServeLeavesWithoutWriting(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	f.alive[42] = true
	writeJSON(t, lockPath(m), "42\nid-42")
	writeState(p.State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 9}, Pid: 42, Ident: "id-42"})
	writeJSON(t, filepath.Join(p.Profile(), "DevToolsActivePort"), "9\n/x")
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	var sf stateFile
	readJSONFile(p.State(), &sf)
	if sf.Pid != 42 || sf.State != "live" {
		t.Errorf("the second supervisor wrote state %+v", sf)
	}
	if _, err := os.Stat(filepath.Join(p.Profile(), "DevToolsActivePort")); err != nil {
		t.Error("the port file of the live Chrome was deleted")
	}
	if len(f.chromeArgs) != 0 || f.jobs != 0 {
		t.Errorf("a second Chrome or job: %d %d", len(f.chromeArgs), f.jobs)
	}
}

func TestServeTakesOverStaleLockAndReleasesIt(t *testing.T) {
	m, f := newMgr(t)
	f.chromePort = "4321\n/x"
	writeJSON(t, lockPath(m), "42\nid-42") // 42 is not alive
	f.onSleep = func(n int) {
		if n == 3 {
			writeJSON(t, filepath.Join(m.E.paths().Requests(), "r.json"), `{"op":"stop"}`)
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	if len(f.chromeArgs) != 1 {
		t.Errorf("the stale lock stopped the start")
	}
	if _, err := os.Stat(lockPath(m)); err == nil {
		t.Error("the lock stays after the supervisor ended")
	}
}

func TestStartWithTwoSupervisorsReportsTheLiveOne(t *testing.T) {
	m, f := newMgr(t)
	f.spawnWrites = func(pid int) {
		f.alive[pid] = false // the second serve left at once
		f.alive[42] = true
		writeJSON(t, lockPath(m), "42\nid-42")
		writeState(m.E.paths().State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 4000}, Pid: 42, Ident: "id-42"})
	}
	st, err := m.Start()
	if err != nil || st.State != "live" {
		t.Errorf("%+v %v", st, err)
	}
}

func TestStopFindsLivingSupervisorWhenStateSaysFailed(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	f.alive[42] = true
	writeJSON(t, lockPath(m), "42\nid-42")
	writeState(p.State(), stateFile{Status: Status{Schema: 1, State: "failed", Reason: "Chrome ended by itself"}, Pid: 99, Ident: "id-99"})
	answered := false
	f.onSleep = func(n int) {
		ents, _ := os.ReadDir(p.Requests())
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), ".json") && !strings.HasSuffix(e.Name(), ".reply.json") {
				writeJSON(t, filepath.Join(p.Requests(), strings.TrimSuffix(e.Name(), ".json")+".reply.json"), `{"ok":true}`)
				f.alive[42] = false
				answered = true
			}
		}
	}
	if err := m.Stop(); err != nil || !answered {
		t.Errorf("err %v answered %v", err, answered)
	}
}

// S3: a program that got the number of a dead supervisor is not ours.
func TestReusedPidIsNotLiveAndIsNeverKilled(t *testing.T) {
	m, f := newMgr(t)
	writeState(m.E.paths().State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 1}, Pid: 42, Ident: "id-42-old"})
	f.alive[42] = true // a node server of Wilco now has number 42
	if st := m.Status(); st.State != "off" {
		t.Errorf("a foreign program counted as the browser: %+v", st)
	}
	if err := m.Stop(); err != nil || len(f.killed) != 0 {
		t.Errorf("stop: %v killed %v", err, f.killed)
	}
	writeJSON(t, filepath.Join(m.E.paths().Sessions(), "42.json"), `{"pid":42,"ident":"id-42-old"}`)
	writeJSON(t, filepath.Join(m.E.paths().Sessions(), "43.json"), `{"pid":43,"ident":"id-43"}`)
	f.alive[43] = true
	if st := m.Status(); st.Sessions != 1 {
		t.Errorf("sessions %d, a reused number counts", st.Sessions)
	}
}

func TestKillIsRecheckedAgainstIdentity(t *testing.T) {
	m, f := newMgr(t)
	writeState(m.E.paths().State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 1}, Pid: 42, Ident: "id-42"})
	f.alive[42] = true
	f.onSleep = func(n int) {
		if n == 20 { // the supervisor dies and its number goes to another program, the answer never comes
			f.reused = map[int]string{42: "id-42-other"}
		}
	}
	if err := m.Stop(); err != nil || len(f.killed) != 0 {
		t.Errorf("killed %v err %v", f.killed, err)
	}
}

// R1: the reply comes after the browser is off; Stop returns after the supervisor is gone.
func TestStopWaitsUntilSupervisorIsGone(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	writeState(p.State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 1}, Pid: 42, Ident: "id-42"})
	f.alive[42] = true
	f.onSleep = func(n int) {
		if n == 2 {
			ents, _ := os.ReadDir(p.Requests())
			for _, e := range ents {
				if !strings.HasSuffix(e.Name(), ".reply.json") && strings.HasSuffix(e.Name(), ".json") {
					writeJSON(t, filepath.Join(p.Requests(), strings.TrimSuffix(e.Name(), ".json")+".reply.json"), `{"ok":true}`)
				}
			}
		}
		if n == 6 {
			f.alive[42] = false
		}
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	if f.sleeps < 6 || f.alive[42] {
		t.Errorf("Stop returned after %d sleeps with the supervisor alive=%v", f.sleeps, f.alive[42])
	}
}

func TestServeAnswersStopAfterChromeEnded(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	f.chromePort = "4321\n/x"
	f.onSleep = func(n int) {
		if n == 3 {
			writeJSON(t, filepath.Join(p.Requests(), "r.json"), `{"op":"stop"}`)
		}
	}
	f.beforeKill = func() {
		if _, err := os.Stat(filepath.Join(p.Requests(), "r.reply.json")); err == nil {
			t.Error("the reply came before Chrome ended")
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	var sf stateFile
	readJSONFile(p.State(), &sf)
	if sf.State != "off" {
		t.Errorf("%+v", sf)
	}
	if _, err := os.Stat(filepath.Join(p.Requests(), "r.reply.json")); err != nil {
		t.Error("no reply after the stop")
	}
}

// R2: a stop request from before does not end a fresh browser.
func TestOldStopRequestDoesNotEndFreshBrowser(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	f.chromePort = "4321\n/x"
	f.attached = 1
	writeJSON(t, filepath.Join(p.Requests(), "stop-old.json"), `{"op":"stop"}`)
	writeJSON(t, filepath.Join(p.Requests(), "stop-old2.reply.json"), `{"ok":true}`)
	f.onSleep = func(n int) {
		if n == 12 {
			writeJSON(t, filepath.Join(p.Requests(), "fresh.json"), `{"op":"stop"}`)
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	if f.sleeps < 12 {
		t.Errorf("an old request ended the browser after %d sleeps", f.sleeps)
	}
}

// R3: a refusal is not a yes; the request is written through a rename.
func TestStopTakesRefusalAsError(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	writeState(p.State(), stateFile{Status: Status{Schema: 1, State: "live", Port: 1}, Pid: 42, Ident: "id-42"})
	f.alive[42] = true
	f.onSleep = func(n int) {
		if n == 1 {
			ents, _ := os.ReadDir(p.Requests())
			for _, e := range ents {
				if strings.HasSuffix(e.Name(), ".tmp") {
					t.Errorf("a temp file stays: %s", e.Name())
				}
				if strings.HasSuffix(e.Name(), ".json") {
					var r request
					if err := readJSONFile(filepath.Join(p.Requests(), e.Name()), &r); err != nil || r.Op != "stop" {
						t.Errorf("request not whole: %v %+v", err, r)
					}
					writeJSON(t, filepath.Join(p.Requests(), strings.TrimSuffix(e.Name(), ".json")+".reply.json"), `{"ok":false}`)
				}
			}
		}
	}
	if err := m.Stop(); err == nil {
		t.Error("a refusal counted as a stop")
	}
	if len(f.killed) != 0 {
		t.Errorf("killed %v after a refusal", f.killed)
	}
}

// R4: no herdr-app ends the browser also when Chrome does not answer.
func TestHerdrGoneStopsEvenWhenTargetsFail(t *testing.T) {
	for _, c := range []struct {
		herdr bool
		want  string
	}{{false, "2 minutes"}, {true, "30 minutes"}} {
		m, f := newMgr(t)
		f.chromePort = "4321\n/x"
		f.targetErr = errors.New("connection refused")
		f.herdr = c.herdr
		f.onSleep = func(n int) {
			if n > 5000 {
				f.chromeDone <- errors.New("test guard")
			}
		}
		if err := m.Serve(); err != nil {
			t.Fatalf("%v: %v", c.want, err)
		}
		var sf stateFile
		readJSONFile(m.E.paths().State(), &sf)
		if sf.State != "off" || !strings.Contains(sf.Reason, c.want) {
			t.Errorf("herdr %v: %+v", c.herdr, sf)
		}
	}
}

// R5: the control server never asks the npm registry for news.
func TestMCPRunsWithUpdateChecksOff(t *testing.T) {
	m, _ := newMgr(t)
	p := m.E.paths()
	m.E.Node = filepath.Join(t.TempDir(), "node.exe")
	writeJSON(t, filepath.Join(p.MCPDir(), "node_modules", "chrome-devtools-mcp", "package.json"),
		`{"version":"1.16.0","bin":{"chrome-devtools-mcp":"build/index.js"}}`)
	var env []string
	m.E.Run = func(argv, e []string, in io.Reader, out, errw io.Writer) (int, error) { env = e; return 0, nil }
	if _, err := m.MCP(nil, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(env, "\n"), "CHROME_DEVTOOLS_MCP_NO_UPDATE_CHECKS=1") {
		t.Errorf("env %q", env)
	}
}

// R7: an unreadable file, a second profile folder and the supervisor itself.
func TestAccountRuleRefusesBrokenFileAndOtherProfiles(t *testing.T) {
	dir := t.TempDir()
	writeJSON(t, filepath.Join(dir, "Default", "Preferences"), `{"account_info":[{"em`)
	if !ProfileHasAccount(dir) {
		t.Error("a broken Preferences passed")
	}
	dir = t.TempDir()
	writeJSON(t, filepath.Join(dir, "Default", "Preferences"), `{"signin":{}}`)
	writeJSON(t, filepath.Join(dir, "Profile 1", "Preferences"), `{"account_info":[{"email":"a@b"}]}`)
	if !ProfileHasAccount(dir) {
		t.Error("an account in Profile 1 passed")
	}
	dir = t.TempDir()
	writeJSON(t, filepath.Join(dir, "Default", "Preferences"), `{"signin":{}}`)
	writeJSON(t, filepath.Join(dir, "Local State"), `{"profile":{}}`)
	if ProfileHasAccount(dir) {
		t.Error("a clean profile was refused")
	}
}

func TestServeRefusesProfileWithAccount(t *testing.T) {
	m, f := newMgr(t)
	writeJSON(t, filepath.Join(m.E.paths().Profile(), "Profile 1", "Preferences"), `{"account_info":[{"email":"a@b"}]}`)
	if err := m.Serve(); err == nil {
		t.Fatal("serve went on with an account")
	}
	var sf stateFile
	readJSONFile(m.E.paths().State(), &sf)
	if sf.State != "failed" || !strings.Contains(sf.Reason, "account") || len(f.chromeArgs) != 0 {
		t.Errorf("%+v chrome %d", sf, len(f.chromeArgs))
	}
}

// R6: the flags that keep a blank page quiet. The measured test is in real_test.go.
func TestChromeArgsKeepQuiet(t *testing.T) {
	joined := strings.Join(ChromeArgs(`C:\p`), " ")
	for _, want := range []string{"--disable-features=", "MediaRouter", "OptimizationGuideModelDownloading", "--disable-client-side-phishing-detection", "--no-pings", "--disable-domain-reliability"} {
		if !strings.Contains(joined, want) {
			t.Errorf("chrome args lack %q", want)
		}
	}
}

var _ = fmt.Sprintf
var _ = time.Second
