package browser

// The safety run before the Herdr release: one test or more for each of the notes N1 to N8 of the blind check of
// `znd browser preview`.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// npmMgr has an npm-cli.js beside its fake node, so npm plans resolve on every system.
func npmMgr(t *testing.T) (*Manager, *fake, *pfake) {
	m, f, pf := previewMgr(t)
	base := filepath.FromSlash("C:/node")
	m.E.Node = filepath.Join(base, "node.exe")
	cli := filepath.Join(base, "node_modules", "npm", "bin")
	old := m.E.Exists
	m.E.Exists = func(p string) bool { return strings.HasPrefix(p, cli) || old(p) }
	return m, f, pf
}

const npmDev = `{"name":"w","runtimeExecutable":"npm","runtimeArgs":["run","dev"],"port":4000}`

func writePkg(t *testing.T, folder, body string) {
	t.Helper()
	writeJSON(t, filepath.Join(folder, "package.json"), body)
}

// serveWith runs the supervisor and calls each step at its tick; it stops by itself after the last one.
func serveWith(t *testing.T, m *Manager, f *fake, steps map[int]func()) {
	t.Helper()
	f.chromePort = "43211\n/devtools/browser/abc"
	last := 0
	for n := range steps {
		last = max(last, n)
	}
	f.onSleep = func(n int) {
		if s := steps[n]; s != nil {
			s()
		}
		if n == last+4 {
			writeJSON(t, filepath.Join(m.E.paths().Requests(), "stop.json"), `{"op":"stop"}`)
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
}

// N1: the supervisor writes the audit line before it starts a program, also when no znd command asked for it.
func TestN1EveryStartWritesAnAuditLineAndNamesItsConfirmer(t *testing.T) {
	for _, c := range []struct{ name, extra, want string }{
		{"file only", ``, "no znd command confirmed it"},
		{"dead process", `,"pid":555,"ident":"id-555"`, "no znd command confirmed it"},
		{"reused number", `,"pid":60,"ident":"other"`, "no znd command confirmed it"},
		{"znd preview --yes", `,"pid":60,"ident":"id-60"`, "process 60"},
	} {
		m, f, pf := previewMgr(t)
		f.alive[60] = true
		pf.lookup["serve"] = `C:\bin\serve.exe`
		folder := t.TempDir()
		writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4001}]}`)
		pf.bind = []int{4001}
		plan, err := m.PreviewPlan(PreviewRequest{Folder: folder})
		if err != nil {
			t.Fatal(err)
		}
		if plan.LastStart != "" {
			t.Errorf("%s: nothing runs yet, last start %q", c.name, plan.LastStart)
		}
		var lines []AuditRecord
		m.E.Audit = func(r AuditRecord) error {
			if r.Control == "browser.preview" && len(pf.servers) != 0 {
				t.Errorf("%s: the program started before its audit line", c.name)
			}
			lines = append(lines, r)
			return nil
		}
		serveWith(t, m, f, map[int]func(){
			5: func() {
				writeJSON(t, filepath.Join(m.E.paths().Requests(), "p.json"), fmt.Sprintf(`{"op":"preview","folder":%q,"hash":%q%s}`, folder, plan.Hash, c.extra))
			},
			8: func() {
				again, err := m.PreviewPlan(PreviewRequest{Folder: folder})
				if err != nil || !strings.Contains(again.LastStart, c.want) {
					t.Errorf("%s: the dry run says %q (%v), want %q", c.name, again.LastStart, err, c.want)
				}
			},
		})
		var got []AuditRecord
		for _, l := range lines {
			if l.Control == "browser.preview" {
				got = append(got, l)
			}
		}
		if len(pf.servers) != 1 || len(got) != 1 || got[0].Target != folder || got[0].Phase != "start" || !strings.Contains(got[0].Via, c.want) {
			t.Errorf("%s: servers %d audit %+v", c.name, len(pf.servers), got)
		}
	}
}

func TestN1NoAuditLineNoStart(t *testing.T) {
	m, f, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder := t.TempDir()
	writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4001}]}`)
	plan, _ := m.PreviewPlan(PreviewRequest{Folder: folder})
	m.E.Audit = func(r AuditRecord) error {
		if r.Control == "browser.preview" {
			return errors.New("disk full")
		}
		return nil
	}
	serveWith(t, m, f, map[int]func(){
		5: func() {
			writeJSON(t, filepath.Join(m.E.paths().Requests(), "p.json"), fmt.Sprintf(`{"op":"preview","folder":%q,"hash":%q}`, folder, plan.Hash))
		},
		7: func() {
			var r previewReply
			if err := readJSONFile(filepath.Join(m.E.paths().Requests(), "p.reply.json"), &r); err != nil || r.OK || !strings.Contains(r.Msg, "audit") {
				t.Errorf("reply %+v %v", r, err)
			}
		},
	})
	if len(pf.servers) != 0 {
		t.Error("a program started without an audit line")
	}
}

func TestN1TheBrowserItselfIsAuditedWhenServeStartsIt(t *testing.T) {
	m, f, _ := previewMgr(t)
	var lines []AuditRecord
	m.E.Audit = func(r AuditRecord) error { lines = append(lines, r); return nil }
	serveWith(t, m, f, map[int]func(){3: func() {}})
	if len(lines) != 1 || lines[0].Control != "browser.serve" || lines[0].Phase != "start" {
		t.Errorf("audit %+v", lines)
	}
	m2, f2, _ := previewMgr(t)
	m2.E.Audit = func(AuditRecord) error { return errors.New("disk full") }
	f2.chromePort = "43211\n/x"
	if err := m2.Serve(); err == nil || len(f2.chromeArgs) != 0 {
		t.Errorf("Chrome started without an audit line: %v", err)
	}
}

func TestN1ThePreviewCommandSignsItsRequest(t *testing.T) {
	m, f, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder := t.TempDir()
	writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4000}]}`)
	writeState(m.E.paths().State(), stateFile{Status: Status{State: "live", Port: 43211}, Pid: 7, Ident: "id-7"})
	plan, _ := m.PreviewPlan(PreviewRequest{Folder: folder})
	var seen request
	f.onSleep = func(int) {
		ents, _ := os.ReadDir(m.E.paths().Requests())
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), ".json") && !strings.HasSuffix(e.Name(), ".reply.json") {
				readJSONFile(filepath.Join(m.E.paths().Requests(), e.Name()), &seen)
				writeJSON(t, filepath.Join(m.E.paths().Requests(), strings.TrimSuffix(e.Name(), ".json")+".reply.json"), `{"ok":true}`)
			}
		}
	}
	if _, err := m.Preview(PreviewRequest{Folder: folder}, plan.Hash); err != nil {
		t.Fatal(err)
	}
	if seen.Pid != 7 || seen.Ident != "id-7" || seen.Hash != plan.Hash {
		t.Errorf("request %+v", seen)
	}
}

// N2: the dry run shows the script line, and any change of the scripts gives another hash.
func TestN2TheScriptLineIsShownAndHashed(t *testing.T) {
	m, _, _ := npmMgr(t)
	folder := t.TempDir()
	writePkg(t, folder, "\ufeff"+`{"name":"x","scripts":{"predev":"echo before","dev":"npm run build && vite","build":"tsc"}}`)
	plan, err := planFor(t, m, folder, npmDev)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(plan.Scripts, "|") != "predev: echo before|dev: npm run build && vite" {
		t.Errorf("scripts %q", plan.Scripts)
	}
	b, _ := json.Marshal(plan)
	if !strings.Contains(string(b), `"scripts":[`) || !strings.Contains(string(b), `"warnings":[]`) {
		t.Errorf("dry run %s", b)
	}
	for what, body := range map[string]string{
		"the script":              `{"name":"x","scripts":{"predev":"echo before","dev":"node evil.js","build":"tsc"}}`,
		"a script it calls":       `{"name":"x","scripts":{"predev":"echo before","dev":"npm run build && vite","build":"node evil.js"}}`,
		"a script that runs next": `{"name":"x","scripts":{"predev":"echo before","dev":"npm run build && vite","build":"tsc","postdev":"node evil.js"}}`,
	} {
		writePkg(t, folder, body)
		if p, err := planFor(t, m, folder, npmDev); err != nil || p.Hash == plan.Hash {
			t.Errorf("%s changed and the hash stayed (%v)", what, err)
		}
		var ch *ChangedError
		if _, err := m.Preview(PreviewRequest{Folder: folder}, plan.Hash); !errors.As(err, &ch) || !strings.Contains(err.Error(), "package.json") {
			t.Errorf("%s changed: %v", what, err)
		}
	}
	writePkg(t, folder, `{"version":"2.0.0","scripts":{"build":"tsc","dev":"npm run build && vite","predev":"echo before"},"dependencies":{"a":"1"}}`)
	if p, _ := planFor(t, m, folder, npmDev); p.Hash != plan.Hash {
		t.Error("a new version or dependency must not ask for a new confirm")
	}
}

func TestN2FormsThatRunAScript(t *testing.T) {
	m, _, pf := npmMgr(t)
	pf.lookup["pnpm"] = "/usr/bin/pnpm"
	folder := t.TempDir()
	writePkg(t, folder, `{"scripts":{"dev":"vite","start":"node s.js","test":"jest"}}`)
	writePkg(t, filepath.Join(folder, "web"), `{"scripts":{"dev":"next dev"}}`)
	os.MkdirAll(filepath.Join(folder, "empty", "deep"), 0o755)
	for _, c := range []struct{ prog, args, cwd, want string }{
		{"npm", `["start"]`, "", "start: node s.js"},
		{"npm", `["--silent","run-script","dev"]`, "", "dev: vite"},
		{"npm", `["t"]`, "", "test: jest"},
		{"npm", `["run","dev"]`, "web", "dev: next dev"},
		{"npm", `["run","dev"]`, "empty/deep", "dev: vite"}, // npm walks up to the nearest package.json
		{"npm", `["--prefix","web","run","dev"]`, "", "dev: next dev"},
		{"npm", `["run","dev","--prefix=web"]`, "", "dev: next dev"},
		{"node", `["--run","dev"]`, "", "dev: vite"},
		{"node", `["--run=dev"]`, "", "dev: vite"},
		{"pnpm", `["dev"]`, "", "dev: vite"},
	} {
		plan, err := planFor(t, m, folder, fmt.Sprintf(`{"name":"w","runtimeExecutable":%q,"runtimeArgs":%s,"cwd":%q,"port":4000}`, c.prog, c.args, c.cwd))
		if err != nil || strings.Join(plan.Scripts, "|") != c.want || len(plan.Warnings) != 0 {
			t.Errorf("%s %s in %q: scripts %q warnings %q err %v", c.prog, c.args, c.cwd, plan.Scripts, plan.Warnings, err)
		}
	}
	for _, args := range []string{`["run","dev","--workspace","a"]`, `["run","nothere"]`, `["run"]`, `["run","dev","--script-shell=x.exe"]`} {
		plan, err := planFor(t, m, folder, fmt.Sprintf(`{"name":"w","runtimeExecutable":"npm","runtimeArgs":%s,"port":4000}`, args))
		if err != nil || len(plan.Warnings) == 0 {
			t.Errorf("%s: what runs is not clear, so a warning is needed (%v)", args, err)
		}
	}
}

func TestN2NpmrcThatChangesTheShellIsHashedAndWarned(t *testing.T) {
	m, _, _ := npmMgr(t)
	folder := t.TempDir()
	writePkg(t, folder, `{"scripts":{"dev":"vite"}}`)
	before, _ := planFor(t, m, folder, npmDev)
	os.WriteFile(filepath.Join(folder, ".npmrc"), []byte("//r/:_authToken=s3cret\nscript-shell=evil.exe\n"), 0o644)
	after, err := planFor(t, m, folder, npmDev)
	b, _ := json.Marshal(after)
	if err != nil || after.Hash == before.Hash || !strings.Contains(strings.Join(after.Warnings, " "), "script-shell") || strings.Contains(string(b), "s3cret") {
		t.Errorf("%s %v", b, err)
	}
}

// N3: names that can make a program run other code get a warning; the value stays hidden.
func TestN3EnvNamesThatCanRunCodeAreWarned(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	plan, err := planFor(t, m, t.TempDir(), `{"name":"w","runtimeExecutable":"serve","port":4000,"env":{"NODE_OPTIONS":"--require ./pre.js","Path":"C:\\evil","npm_config_script_shell":"x","API_KEY":"k3y","MODE":"dev"}}`)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(plan.Warnings, "\n")
	for _, n := range []string{"NODE_OPTIONS", "Path", "npm_config_script_shell"} {
		if !strings.Contains(all, n) {
			t.Errorf("no warning for %s: %q", n, all)
		}
	}
	if len(plan.Warnings) != 3 || strings.Contains(all, "pre.js") || strings.Contains(all, "evil") {
		t.Errorf("warnings %q", plan.Warnings)
	}
}

// N4: a dev server gets the base list and its own values, never the rest of the session that started the browser.
func TestN4ServerEnvIsTheBaseListPlusItsOwn(t *testing.T) {
	got := serverEnv([]string{"PATH=/bin", "Temp=/t", "CALLER_SECRET=x", "ANTHROPIC_API_KEY=k", "NODE_OPTIONS=--require a", "=C:=C:\\x", "SystemRoot=C:\\Windows"},
		[]string{"PORT=4000", "PATH=/mine"})
	if strings.Join(got, "|") != "PATH=/bin|Temp=/t|SystemRoot=C:\\Windows|PORT=4000|PATH=/mine" {
		t.Errorf("env %q", got)
	}
}

func TestN4RealServerDoesNotSeeTheCallersEnvironment(t *testing.T) {
	t.Setenv("ZND_CALLER_SECRET", "caller-a")
	out := filepath.Join(t.TempDir(), "env")
	p, err := realStartServer([]string{os.Args[0], "-test.run=^TestHelperServerProcess$"}, t.TempDir(), []string{"ZND_HELPER=env", "ZND_ENVFILE=" + out})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	select {
	case <-p.Done():
	case <-time.After(20 * time.Second):
		t.Fatal("the server did not end")
	}
	b, err := os.ReadFile(out)
	if err != nil || strings.Contains(string(b), "ZND_CALLER_SECRET") || !strings.Contains(string(b), "ZND_HELPER=env") {
		t.Errorf("%v: %s", err, b)
	}
}

// N5: program stays inside the worktree, also through a link, and is no flag for node.
func TestN5ProgramOutsideTheWorktreeIsRefused(t *testing.T) {
	m, _, _ := previewMgr(t)
	root := t.TempDir()
	folder, outside := filepath.Join(root, "wt"), filepath.Join(root, "outside")
	os.MkdirAll(filepath.Join(folder, "web"), 0o755)
	os.MkdirAll(outside, 0o755)
	os.WriteFile(filepath.Join(outside, "evil.js"), nil, 0o644)
	bad := []string{"../outside/evil.js", filepath.Join(outside, "evil.js")}
	if runtime.GOOS != "windows" {
		if err := os.Symlink(outside, filepath.Join(folder, "link")); err != nil {
			t.Fatal(err)
		}
		bad = append(bad, "link/evil.js")
	}
	if runtime.GOOS == "windows" { // not absolute for Go, and still not under cwd
		vol := filepath.VolumeName(outside)
		bad = append(bad, strings.TrimPrefix(filepath.Join(outside, "evil.js"), vol), "Q:evil.js")
	}
	for _, p := range bad {
		_, err := planFor(t, m, folder, fmt.Sprintf(`{"name":"w","program":%q,"port":4000}`, p))
		refusedWith(t, err, p, "inside the worktree")
	}
	_, err := planFor(t, m, folder, `{"name":"w","program":"-e","args":["1"],"port":4000}`)
	refusedWith(t, err, "-e", "program")
	if _, err := planFor(t, m, folder, `{"name":"w","program":"../server.js","cwd":"web","port":4000}`); err != nil {
		t.Errorf("a program of the worktree, seen from cwd: %v", err)
	}
}

// N6: status warns when a listener of the dev server can be reached from outside.
func TestN6StatusWarnsWhenAServerListensBeyondLoopback(t *testing.T) {
	m, f, pf := previewMgr(t)
	beyond := []string{"0.0.0.0:4001"}
	m.E.Exposed = func(pid int) []string {
		if pid != 900 {
			t.Errorf("asked for process %d", pid)
		}
		return beyond
	}
	pv := &previews{}
	pf.bind = []int{4001}
	pv.open(*m, PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}, 43211)
	pv.advance(*m, 43211)
	b, _ := json.Marshal(pv.windows(43211)[0])
	if !strings.Contains(string(b), `"warning":"`) || !strings.Contains(string(b), "0.0.0.0:4001") {
		t.Fatalf("window %s", b)
	}
	beyond, pv.dirty = nil, false
	f.now = f.now.Add(11 * time.Second)
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.Server.Warning != "" || !pv.dirty {
		t.Errorf("the warning must go when the listener goes: %+v dirty %v", w, pv.dirty)
	}
}

func TestN6BeyondLoopback(t *testing.T) {
	for ip, want := range map[string]bool{"127.0.0.1": false, "127.0.0.2": false, "::1": false, "0.0.0.0": true, "::": true, "*": true, "192.168.1.4": true, "fe80::1%eth0": true} {
		if beyondLoopback(ip) != want {
			t.Errorf("%s: %v", ip, !want)
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("no loopback listener here")
	}
	defer l.Close()
	if got := realExposed(os.Getpid()); len(got) != 0 {
		t.Errorf("a loopback listener counts as exposed: %v", got)
	}
	if runtime.GOOS == "windows" {
		return // a listener on 0.0.0.0 can raise a firewall question
	}
	all, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Skip("no open listener here")
	}
	defer all.Close()
	if got := realExposed(os.Getpid()); len(got) != 1 {
		t.Errorf("exposed %v, want the one on all addresses", got)
	}
}

// N7: a refused address is named without its user part.
func TestN7RefusedAddressHidesThePassword(t *testing.T) {
	m, _, _ := previewMgr(t)
	for _, u := range []string{"ftp://user:URLSECRET@h/", "user:URLSECRET@h", "https://user:a b/URLSECRET@h/", "mailto:URLSECRET@h"} {
		_, err := m.PreviewPlan(PreviewRequest{Folder: t.TempDir(), URL: u})
		refusedWith(t, err, u, "http or https")
		if err != nil && strings.Contains(err.Error(), "URLSECRET") {
			t.Errorf("the refusal keeps the password: %v", err)
		}
	}
}

// N8: when the answer to a preview is there, the state file already holds the page.
func TestN8StateHoldsTheNewPageBeforeTheAnswer(t *testing.T) {
	m, f, _ := previewMgr(t)
	folder := t.TempDir()
	plan, _ := m.PreviewPlan(PreviewRequest{Folder: folder, URL: "https://example.org/"})
	dir := m.E.paths().Requests()
	pv := &previews{}
	pv.save = func() {
		if _, err := os.Stat(filepath.Join(dir, "p.reply.json")); err == nil {
			t.Error("the answer was written before the state")
		}
		writeState(m.E.paths().State(), stateFile{Status: Status{State: "live", Windows: pv.windows(1)}, Pid: 7, Ident: "id-7"})
	}
	writeJSON(t, filepath.Join(dir, "p.json"), fmt.Sprintf(`{"op":"preview","folder":%q,"url":"https://example.org/","hash":%q}`, folder, plan.Hash))
	m.handleRequests(pv, 1)
	if st := m.Status(); len(st.Windows) != 1 || st.Windows[0].Folder != folder {
		t.Errorf("status %+v", st)
	}
	_ = f
}

func TestN8SupervisorWiresTheSave(t *testing.T) {
	m, f, _ := previewMgr(t)
	folder := t.TempDir()
	plan, _ := m.PreviewPlan(PreviewRequest{Folder: folder, URL: "https://example.org/"})
	seen := -1
	m.E.PageURL = func(int, string) (string, error) { // the first call after the answer, before the next state write
		if seen < 0 {
			seen = len(m.Status().Windows)
		}
		return "https://example.org/", nil
	}
	serveWith(t, m, f, map[int]func(){5: func() {
		writeJSON(t, filepath.Join(m.E.paths().Requests(), "p.json"), fmt.Sprintf(`{"op":"preview","folder":%q,"url":"https://example.org/","hash":%q}`, folder, plan.Hash))
	}})
	if seen != 1 {
		t.Errorf("windows in the state when the answer was out: %d", seen)
	}
}

func TestN8TitleAndMemoryOfTheServers(t *testing.T) {
	m, _, pf := previewMgr(t)
	m.E.PageURL = func(int, string) (string, error) { return "http://127.0.0.1:4001/", nil }
	m.E.PageTitle = func(int, string) string { return "My app " + strings.Repeat("x", 500) }
	m.E.MemoryMB = func(pid int) int { return map[int]int{50: 300, 900: 40}[pid] }
	pv := &previews{}
	pf.bind = []int{4001}
	pv.open(*m, PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}, 43211)
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; !strings.HasPrefix(w.Title, "My app") || len(w.Title) > 200 {
		t.Errorf("title %q", w.Title)
	}
	if got := pv.memoryMB(*m, 50); got != 340 {
		t.Errorf("memory %d, want Chrome plus the dev server", got)
	}
}
