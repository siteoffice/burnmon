package browser

// Run B51, turn B51.1: tests of `znd browser preview` and `preview-stop` (spec section "New tests", contract
// sections 3, 5 and 6). Fakes stand in for Chrome, the dev server, the port table and the clock.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type pfake struct {
	taken    map[int]string // port -> program that holds it
	nextFree int
	bind     []int // ports the next fake servers take, in order
	servers  [][]string
	envs     [][]string
	cwds     []string
	killed   []int
	pages    map[string]string
	closed   []string
	nextID   int
	srvPid   int
	lookup   map[string]string
}

type fakeSrv struct {
	f    *pfake
	pid  int
	port int
	done chan error
}

func (s *fakeSrv) Pid() int           { return s.pid }
func (s *fakeSrv) Done() <-chan error { return s.done }
func (s *fakeSrv) Kill() error {
	s.f.killed = append(s.f.killed, s.pid)
	delete(s.f.taken, s.port)
	return nil
}

func previewMgr(t *testing.T) (*Manager, *fake, *pfake) {
	t.Helper()
	m, f := newMgr(t)
	pf := &pfake{taken: map[int]string{}, nextFree: 50001, pages: map[string]string{}, srvPid: 900, lookup: map[string]string{}}
	m.E.Node = `C:\node\node.exe`
	m.E.LookPath = func(name string) (string, error) {
		if p, ok := pf.lookup[name]; ok {
			return p, nil
		}
		return "", errors.New("not found")
	}
	m.E.PortHolder = func(port int) (bool, string) {
		prog, ok := pf.taken[port]
		return ok, prog
	}
	m.E.FreePort = func() (int, error) { p := pf.nextFree; pf.nextFree++; return p, nil }
	m.E.StartServer = func(argv []string, cwd string, env []string) (Proc, error) {
		pf.servers = append(pf.servers, argv)
		pf.envs = append(pf.envs, env)
		pf.cwds = append(pf.cwds, cwd)
		s := &fakeSrv{f: pf, pid: pf.srvPid, done: make(chan error, 1)}
		pf.srvPid++
		if len(pf.bind) > 0 {
			s.port = pf.bind[0]
			pf.bind = pf.bind[1:]
			pf.taken[s.port] = "node.exe"
		}
		return s, nil
	}
	m.E.OpenPage = func(port int, url string) (string, error) {
		pf.nextID++
		id := fmt.Sprintf("page%d", pf.nextID)
		pf.pages[id] = url
		return id, nil
	}
	m.E.ClosePage = func(port int, id string) error {
		pf.closed = append(pf.closed, id)
		delete(pf.pages, id)
		return nil
	}
	return m, f, pf
}

func writeLaunch(t *testing.T, folder, body string) {
	t.Helper()
	writeJSON(t, filepath.Join(folder, ".claude", "launch.json"), body)
}

const allFields = `{"version":"0.0.1","configurations":[{"name":"web","runtimeExecutable":"serve","runtimeArgs":["--flag","x"],
 "port":5173,"cwd":"web","env":{"A":"1","SECRET":"s3cret"},"autoPort":false,"url":"http://127.0.0.1:5173/start","wibble":true}]}`

func TestLaunchJSONEachFieldIsRead(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder := t.TempDir()
	os.MkdirAll(filepath.Join(folder, "web"), 0o755)
	writeLaunch(t, folder, allFields)
	plan, err := m.PreviewPlan(PreviewRequest{Folder: folder})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(plan.Argv, "|"); got != `C:\bin\serve.exe|--flag|x` {
		t.Errorf("argv %s", got)
	}
	if plan.Cwd != filepath.Join(folder, "web") || plan.Port != 5173 || plan.Address != "http://127.0.0.1:5173/start" {
		t.Errorf("cwd %q port %d address %q", plan.Cwd, plan.Port, plan.Address)
	}
	if strings.Join(plan.EnvNames, ",") != "A,SECRET" || strings.Join(plan.Configs, ",") != "web" || plan.Config != "web" {
		t.Errorf("env names %v configs %v config %q", plan.EnvNames, plan.Configs, plan.Config)
	}
	if len(plan.Ignored) != 1 || plan.Ignored[0] != "web.wibble" {
		t.Errorf("an unknown field must be named: %v", plan.Ignored)
	}
	if plan.Hash == "" {
		t.Error("no hash")
	}
	b, _ := json.Marshal(plan)
	if strings.Contains(string(b), "s3cret") {
		t.Errorf("an env value is in the dry run: %s", b)
	}
}

func TestLaunchJSONProgramAndArgsRunUnderNode(t *testing.T) {
	m, _, _ := previewMgr(t)
	folder := t.TempDir()
	writeLaunch(t, folder, `{"configurations":[{"name":"p","program":"server.js","args":["--x"],"port":3000}]}`)
	plan, err := m.PreviewPlan(PreviewRequest{Folder: folder})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(plan.Argv, "|") != `C:\node\node.exe|server.js|--x` || plan.Address != "http://127.0.0.1:3000/" {
		t.Errorf("argv %q address %q", plan.Argv, plan.Address)
	}
}

func TestLaunchJSONSeveralConfigsNeedAChoice(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["a"] = `C:\bin\a.exe`
	folder := t.TempDir()
	writeLaunch(t, folder, `{"configurations":[{"name":"one","runtimeExecutable":"a","port":1111},{"name":"two","runtimeExecutable":"a","port":2222}]}`)
	plan, err := m.PreviewPlan(PreviewRequest{Folder: folder})
	if err != nil || len(plan.Configs) != 2 || plan.Hash != "" || len(plan.Argv) != 0 {
		t.Fatalf("a choice is needed: %+v %v", plan, err)
	}
	plan, err = m.PreviewPlan(PreviewRequest{Folder: folder, Config: "two"})
	if err != nil || plan.Port != 2222 {
		t.Fatalf("%+v %v", plan, err)
	}
	if _, err := m.PreviewPlan(PreviewRequest{Folder: folder, Config: "three"}); err == nil || !strings.Contains(err.Error(), "one, two") {
		t.Errorf("unknown config: %v", err)
	}
}

func TestLaunchJSONCwdMustStayInsideTheWorktree(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder := t.TempDir()
	other := t.TempDir()
	for _, cwd := range []string{`../elsewhere`, other, `web/../../x`} {
		body, _ := json.Marshal(map[string]any{"configurations": []map[string]any{{"name": "w", "runtimeExecutable": "serve", "port": 4000, "cwd": cwd}}})
		writeLaunch(t, folder, string(body))
		_, err := m.PreviewPlan(PreviewRequest{Folder: folder})
		var ref *RefusedError
		if !errors.As(err, &ref) || !strings.Contains(err.Error(), "inside") {
			t.Errorf("cwd %q: %v", cwd, err)
		}
	}
}

func TestPreviewNeverUsesAShellOrACmdProgram(t *testing.T) {
	m, _, pf := previewMgr(t)
	folder := t.TempDir()
	pf.lookup["build.cmd"] = `C:\x\build.cmd`
	pf.lookup["pnpm"] = `C:\n\pnpm.cmd`
	pf.lookup["run.bat"] = `C:\x\run.BAT`
	for _, prog := range []string{"build.cmd", "pnpm", "run.bat"} {
		writeLaunch(t, folder, fmt.Sprintf(`{"configurations":[{"name":"w","runtimeExecutable":%q,"port":4000}]}`, prog))
		_, err := m.PreviewPlan(PreviewRequest{Folder: folder})
		var ref *RefusedError
		if !errors.As(err, &ref) || !strings.Contains(strings.ToLower(err.Error()), ".cmd") && !strings.Contains(strings.ToLower(err.Error()), ".bat") {
			t.Errorf("%s: %v", prog, err)
			continue
		}
		if !strings.Contains(err.Error(), filepath.Base(pf.lookup[prog])) {
			t.Errorf("the refusal does not name the program: %v", err)
		}
	}
}

func TestPreviewNpmAndNpxRunAsNodeWithTheirCliFile(t *testing.T) {
	m, _, _ := previewMgr(t)
	// Built with this system's separator: on macOS and Linux a backslash is no folder separator.
	base := filepath.FromSlash("C:/node")
	m.E.Node = filepath.Join(base, "node.exe")
	dir := filepath.Join(base, "node_modules", "npm", "bin")
	m.E.Exists = func(p string) bool {
		return p == filepath.Join(dir, "npm-cli.js") || p == filepath.Join(dir, "npx-cli.js")
	}
	folder := t.TempDir()
	for _, c := range []struct{ prog, cli string }{{"npm", "npm-cli.js"}, {"npx", "npx-cli.js"}, {"npm.cmd", "npm-cli.js"}} {
		writeLaunch(t, folder, fmt.Sprintf(`{"configurations":[{"name":"w","runtimeExecutable":%q,"runtimeArgs":["run","dev"],"port":4000}]}`, c.prog))
		plan, err := m.PreviewPlan(PreviewRequest{Folder: folder})
		if err != nil {
			t.Fatalf("%s: %v", c.prog, err)
		}
		want := m.E.Node + "|" + filepath.Join(dir, c.cli) + "|run|dev"
		if strings.Join(plan.Argv, "|") != want {
			t.Errorf("%s: argv %q", c.prog, plan.Argv)
		}
		if !strings.Contains(plan.Note, "cmd.exe") {
			t.Errorf("the dry run must say that npm runs the script through cmd.exe: %q", plan.Note)
		}
	}
}

func TestPreviewPortTaken(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	pf.taken[4000] = "postgres.exe"
	folder := t.TempDir()
	writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4000}]}`)
	_, err := m.PreviewPlan(PreviewRequest{Folder: folder})
	var ref *RefusedError
	if !errors.As(err, &ref) || !strings.Contains(err.Error(), "postgres.exe") || !strings.Contains(err.Error(), "4000") {
		t.Fatalf("a taken port must be refused with the holder named: %v", err)
	}
	writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4000,"autoPort":true,"env":{"A":"1"}}]}`)
	p1, err := m.PreviewPlan(PreviewRequest{Folder: folder})
	if err != nil || p1.Port != 50001 || p1.Address != "http://127.0.0.1:50001/" {
		t.Fatalf("autoPort: %+v %v", p1, err)
	}
	if strings.Join(p1.EnvNames, ",") != "A,PORT" {
		t.Errorf("the free port goes to the server as PORT: %v", p1.EnvNames)
	}
	p2, _ := m.PreviewPlan(PreviewRequest{Folder: folder})
	if p2.Port == p1.Port || p2.Hash != p1.Hash {
		t.Errorf("the hash must not depend on which free port was picked: %d %d %s %s", p1.Port, p2.Port, p1.Hash, p2.Hash)
	}
}

func TestPreviewURLOnlyStartsNoServer(t *testing.T) {
	m, _, _ := previewMgr(t)
	folder := t.TempDir()
	plan, err := m.PreviewPlan(PreviewRequest{Folder: folder, URL: "https://example.org/a"})
	if err != nil || len(plan.Argv) != 0 || plan.Address != "https://example.org/a" || plan.Hash == "" {
		t.Fatalf("%+v %v", plan, err)
	}
	for _, bad := range []string{"file:///c:/x", "javascript:alert(1)", "ftp://x/y", "example.org"} {
		if _, err := m.PreviewPlan(PreviewRequest{Folder: folder, URL: bad}); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestPreviewChangedFileBetweenDryRunAndYes(t *testing.T) {
	m, f, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder := t.TempDir()
	writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4000,"env":{"A":"1"}}]}`)
	req := PreviewRequest{Folder: folder}
	plan, err := m.PreviewPlan(req)
	if err != nil {
		t.Fatal(err)
	}
	writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4000,"env":{"A":"2"}}]}`)
	_, err = m.Preview(req, plan.Hash)
	var ch *ChangedError
	if !errors.As(err, &ch) || !strings.Contains(err.Error(), "launch.json") || !strings.Contains(err.Error(), "changed, look again") {
		t.Fatalf("a changed file must ask again: %v", err)
	}
	if len(f.spawned) != 0 || len(pf.servers) != 0 {
		t.Error("something started after a changed file")
	}
	if _, err := os.Stat(m.E.paths().Requests()); err == nil {
		ents, _ := os.ReadDir(m.E.paths().Requests())
		if len(ents) != 0 {
			t.Error("a request was written after a changed file")
		}
	}
}

func TestPreviewRequestCarriesTheHashAndReturnsTheAnswer(t *testing.T) {
	m, f, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder := t.TempDir()
	writeLaunch(t, folder, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4000}]}`)
	p := m.E.paths()
	writeState(p.State(), stateFile{Status: Status{State: "live", Port: 43211}, Pid: 7, Ident: "id-7"})
	plan, _ := m.PreviewPlan(PreviewRequest{Folder: folder})
	var seen map[string]any
	f.onSleep = func(n int) {
		ents, _ := os.ReadDir(p.Requests())
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), ".reply.json") || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			readJSONFile(filepath.Join(p.Requests(), e.Name()), &seen)
			writeJSON(t, filepath.Join(p.Requests(), strings.TrimSuffix(e.Name(), ".json")+".reply.json"), `{"ok":true}`)
		}
	}
	if _, err := m.Preview(PreviewRequest{Folder: folder}, plan.Hash); err != nil {
		t.Fatal(err)
	}
	if seen["op"] != "preview" || seen["hash"] != plan.Hash || seen["folder"] == "" {
		t.Errorf("request %v", seen)
	}
	// the supervisor said the file changed
	f.onSleep = func(n int) {
		ents, _ := os.ReadDir(p.Requests())
		for _, e := range ents {
			if !strings.HasSuffix(e.Name(), ".reply.json") && strings.HasSuffix(e.Name(), ".json") {
				writeJSON(t, filepath.Join(p.Requests(), strings.TrimSuffix(e.Name(), ".json")+".reply.json"), `{"ok":false,"changed":true,"msg":"launch.json changed, look again"}`)
			}
		}
	}
	var ch *ChangedError
	if _, err := m.Preview(PreviewRequest{Folder: folder}, plan.Hash); !errors.As(err, &ch) {
		t.Errorf("a changed answer: %v", err)
	}
}

func TestPreviewTwoWorktreesTwoPages(t *testing.T) {
	m, f, pf := previewMgr(t)
	p := m.E.paths()
	f.chromePort = "43211\n/devtools/browser/abc"
	pf.lookup["serve"] = `C:\bin\serve.exe`
	a, b := t.TempDir(), t.TempDir()
	writeLaunch(t, a, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4001}]}`)
	writeLaunch(t, b, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4002}]}`)
	pf.bind = []int{4001, 4002}
	planA, _ := m.PreviewPlan(PreviewRequest{Folder: a})
	planB, _ := m.PreviewPlan(PreviewRequest{Folder: b})
	req := func(name, body string) {
		writeJSON(t, filepath.Join(p.Requests(), name+".json"), body)
	}
	readWindows := func() []Window {
		var sf stateFile
		readJSONFile(p.State(), &sf)
		return sf.Windows
	}
	f.onSleep = func(n int) {
		switch n {
		case 5:
			req("pa", fmt.Sprintf(`{"op":"preview","folder":%q,"hash":%q}`, a, planA.Hash))
			req("pb", fmt.Sprintf(`{"op":"preview","folder":%q,"hash":%q}`, b, planB.Hash))
		case 12:
			w := readWindows()
			if len(w) != 2 || w[0].Folder == w[1].Folder || w[0].WS == w[1].WS || w[0].WS == "" {
				t.Errorf("two worktrees need two pages: %+v", w)
				return
			}
			for _, x := range w {
				if x.Server.State != "live" || !strings.HasPrefix(x.WS, "ws://127.0.0.1:43211/devtools/page/") {
					t.Errorf("window %+v", x)
				}
			}
			if len(pf.pages) != 2 || len(pf.servers) != 2 {
				t.Errorf("pages %d servers %d", len(pf.pages), len(pf.servers))
			}
			req("sa", fmt.Sprintf(`{"op":"preview-stop","folder":%q}`, a))
		case 18:
			w := readWindows()
			if len(w) != 1 || !strings.EqualFold(w[0].Folder, b) {
				t.Errorf("after the stop of one: %+v", w)
			}
			if len(pf.closed) != 1 || len(pf.killed) != 1 {
				t.Errorf("closed %v killed %v", pf.closed, pf.killed)
			}
			req("stop", `{"op":"stop"}`)
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	if len(pf.killed) != 2 {
		t.Errorf("the second server must end with the browser: %v", pf.killed)
	}
	var sf stateFile
	readJSONFile(p.State(), &sf)
	if sf.State != "off" || len(sf.Windows) != 0 {
		t.Errorf("final state %+v", sf)
	}
}

func TestSupervisorChecksTheHashAgainBeforeItStartsAProgram(t *testing.T) {
	m, f, pf := previewMgr(t)
	p := m.E.paths()
	f.chromePort = "43211\n/devtools/browser/abc"
	pf.lookup["serve"] = `C:\bin\serve.exe`
	a := t.TempDir()
	writeLaunch(t, a, `{"configurations":[{"name":"w","runtimeExecutable":"serve","port":4001}]}`)
	f.onSleep = func(n int) {
		switch n {
		case 5:
			writeJSON(t, filepath.Join(p.Requests(), "pa.json"), fmt.Sprintf(`{"op":"preview","folder":%q,"hash":"stale"}`, a))
		case 9:
			var r struct {
				OK      bool   `json:"ok"`
				Changed bool   `json:"changed"`
				Msg     string `json:"msg"`
			}
			if err := readJSONFile(filepath.Join(p.Requests(), "pa.reply.json"), &r); err != nil || r.OK || !r.Changed || !strings.Contains(r.Msg, "changed") {
				t.Errorf("reply %+v %v", r, err)
			}
			writeJSON(t, filepath.Join(p.Requests(), "stop.json"), `{"op":"stop"}`)
		}
	}
	if err := m.Serve(); err != nil {
		t.Fatal(err)
	}
	if len(pf.servers) != 0 {
		t.Error("a program started with a stale hash")
	}
}

func TestRealPortHolderSeesAListenerAndFreePortIsFree(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("no loopback listener here")
	}
	port := l.Addr().(*net.TCPAddr).Port
	if taken, _ := realPortHolder(port); !taken {
		t.Errorf("port %d is held by this test but reported free", port)
	}
	l.Close()
	free, err := realFreePort()
	if err != nil {
		t.Fatal(err)
	}
	if taken, who := realPortHolder(free); taken {
		t.Errorf("a free port %d is reported held by %q", free, who)
	}
}
