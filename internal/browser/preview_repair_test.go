package browser

// Run B51, turn B51.3: one test for each repair of the blind check
// C:\ZND\10_holding\04_assets\2026-12-16_live-browser-preview_blind_check.md (S1, S2 in a windows file, R1 to R10).

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func refusedWith(t *testing.T, err error, what string, words ...string) {
	t.Helper()
	var ref *RefusedError
	if !errors.As(err, &ref) {
		t.Errorf("%s: want a refusal, got %v", what, err)
		return
	}
	for _, w := range words {
		if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(w)) {
			t.Errorf("%s: the refusal %q lacks %q", what, err, w)
		}
	}
}

func planFor(t *testing.T, m *Manager, folder, cfg string) (PreviewPlan, error) {
	t.Helper()
	writeLaunch(t, folder, `{"configurations":[`+cfg+`]}`)
	return m.PreviewPlan(PreviewRequest{Folder: folder})
}

// S1: a shell is never a dev server, and a .bat file is found even when the name hides the extension.
func TestS1ShellsAreRefusedByName(t *testing.T) {
	m, _, pf := previewMgr(t)
	folder := t.TempDir()
	pf.lookup["cmd.exe"] = `C:\Windows\System32\cmd.exe`
	pf.lookup["powershell.exe"] = `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`
	pf.lookup["pwsh"] = `C:\Program Files\PowerShell\7\pwsh.exe`
	pf.lookup["bash"] = `/usr/bin/bash`
	for _, prog := range []string{"cmd.exe", "cmd", "powershell.exe", "pwsh", "bash"} {
		_, err := planFor(t, m, folder, fmt.Sprintf(`{"name":"w","runtimeExecutable":%q,"runtimeArgs":["/c","echo hi"],"port":4000}`, prog))
		refusedWith(t, err, prog, "shell")
	}
}

func TestS1BatFileBehindAnExtensionlessOrDottedName(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows adds the extension and drops spaces and dots at the end")
	}
	m, _, _ := previewMgr(t)
	folder := t.TempDir()
	os.WriteFile(filepath.Join(folder, "x.bat"), []byte("@echo hi\r\n"), 0o644)
	for _, prog := range []string{"./x", "./x.bat ", "./x.bat.", "./x.bat. .", `.\x`} {
		_, err := planFor(t, m, folder, fmt.Sprintf(`{"name":"w","runtimeExecutable":%q,"port":4000}`, prog))
		refusedWith(t, err, prog, "x.bat")
	}
}

func TestS1ArgvShowsTheRealFile(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows adds the extension")
	}
	m, _, _ := previewMgr(t)
	folder := t.TempDir()
	os.WriteFile(filepath.Join(folder, "x.exe"), []byte("MZ"), 0o644)
	plan, err := planFor(t, m, folder, `{"name":"w","runtimeExecutable":"./x","port":4000}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Argv) != 1 || !strings.HasSuffix(strings.ToLower(plan.Argv[0]), `x.exe`) {
		t.Errorf("argv must show the file that runs: %q", plan.Argv)
	}
}

// R1: a page that is still blank is not live, and a blank page is opened again.
func TestR1BlankPageIsNotLiveAndIsOpenedAgain(t *testing.T) {
	m, f, pf := previewMgr(t)
	blank := true
	m.E.PageURL = func(port int, id string) (string, error) {
		if blank {
			return "about:blank", nil
		}
		return pf.pages[id], nil
	}
	pv := &previews{}
	plan := PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}
	pf.bind = []int{4001}
	if err := pv.open(*m, plan, 43211); err != nil {
		t.Fatal(err)
	}
	pv.advance(*m, 43211)
	w := pv.windows(43211)[0]
	if w.Server.State == "live" || w.WS != "" {
		t.Errorf("a blank page counted as live: %+v", w)
	}
	f.now = f.now.Add(16 * time.Second)
	pv.advance(*m, 43211)
	if len(pf.pages) != 1 || len(pf.closed) != 1 || pf.nextID != 2 {
		t.Errorf("the blank page must be closed and opened again: pages %v closed %v opened %d", pf.pages, pf.closed, pf.nextID)
	}
	blank = false
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.Server.State != "live" || w.WS == "" {
		t.Errorf("a loaded page must be live: %+v", w)
	}
}

func TestR1PageThatStaysBlankFails(t *testing.T) {
	m, f, pf := previewMgr(t)
	m.E.PageURL = func(int, string) (string, error) { return "about:blank", nil }
	pv := &previews{}
	pf.bind = []int{4001}
	plan := PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}
	pv.open(*m, plan, 43211)
	for i := 0; i < 8; i++ {
		pv.advance(*m, 43211)
		f.now = f.now.Add(16 * time.Second)
	}
	w := pv.windows(43211)[0]
	if w.Server.State != "failed" || !strings.Contains(w.Server.Error, "blank") {
		t.Errorf("window %+v", w)
	}
}

func TestR1UrlOnlyWindowWaitsForItsPageToo(t *testing.T) {
	m, _, pf := previewMgr(t)
	m.E.PageURL = func(int, string) (string, error) { return "about:blank", nil }
	pv := &previews{}
	pv.open(*m, PreviewPlan{Folder: `C:\w`, Address: "https://example.org/", Cwd: `C:\w`}, 43211)
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.WS != "" {
		t.Errorf("a blank page has no ws address yet: %+v (pages %v)", w, pf.pages)
	}
}

// R2 and R4: the listener must be the server, and it must answer on 127.0.0.1.
func TestR2ServerOnIPv6OnlyIsNotLive(t *testing.T) {
	m, f, pf := previewMgr(t)
	m.E.ServerPort = func(int, int) PortState { return PortNotLoopback }
	pv := &previews{}
	pf.bind = []int{4001}
	pv.open(*m, PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}, 43211)
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.Server.State == "live" || len(pf.pages) != 0 {
		t.Errorf("a server that 127.0.0.1 does not reach counted as live: %+v", w)
	}
	f.now = f.now.Add(61 * time.Second)
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.Server.State != "failed" || !strings.Contains(w.Server.Error, "127.0.0.1") {
		t.Errorf("window %+v", w)
	}
}

func TestR4AnotherProgramOnThePortIsNotTheServer(t *testing.T) {
	m, f, pf := previewMgr(t)
	m.E.ServerPort = func(int, int) PortState { return PortForeign }
	pv := &previews{}
	pv.open(*m, PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}, 43211)
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.Server.State == "live" || len(pf.pages) != 0 {
		t.Errorf("a foreign listener made the server live: %+v", w)
	}
	f.now = f.now.Add(61 * time.Second)
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.Server.State != "failed" || !strings.Contains(w.Server.Error, "another program") {
		t.Errorf("window %+v", w)
	}
}

// R3: with autoPort the page opens on the port that the server got.
func TestR3AutoPortMovesTheAddressOfTheUrl(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	pf.taken[43125] = "other.exe"
	plan, err := planFor(t, m, t.TempDir(), `{"name":"w","runtimeExecutable":"serve","port":43125,"autoPort":true,"url":"http://127.0.0.1:43125/app"}`)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Port == 43125 || plan.Address != fmt.Sprintf("http://127.0.0.1:%d/app", plan.Port) {
		t.Errorf("port %d address %s", plan.Port, plan.Address)
	}
}

// R5: a second preview in the same worktree may keep its port, the first one goes first.
func TestR5SecondPreviewKeepsItsOwnPort(t *testing.T) {
	m, f, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder := t.TempDir()
	f.alive[7] = true
	writeState(m.E.paths().State(), stateFile{Status: Status{State: "live", Port: 43211, Windows: []Window{{Folder: folder, Server: Server{Port: 4001, State: "live"}}}}, Pid: 7, Ident: "id-7"})
	pf.taken[4001] = "node.exe"
	if _, err := planFor(t, m, folder, `{"name":"w","runtimeExecutable":"serve","port":4001}`); err != nil {
		t.Errorf("its own server must not block it: %v", err)
	}
	other := t.TempDir()
	_, err := planFor(t, m, other, `{"name":"w","runtimeExecutable":"serve","port":4001}`)
	refusedWith(t, err, "another worktree", "4001", "held")
}

func TestR5OpenAgainFreesThePortBeforeTheNewServer(t *testing.T) {
	m, _, pf := previewMgr(t)
	pv := &previews{}
	plan := PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}
	pf.bind = []int{4001, 4001}
	pv.open(*m, plan, 43211)
	if err := pv.open(*m, plan, 43211); err != nil {
		t.Fatal(err)
	}
	if len(pf.killed) != 1 || len(pv.list) != 1 {
		t.Errorf("killed %v windows %d", pf.killed, len(pv.list))
	}
}

// R6: a server that ends after it was live is not live any more.
func TestR6ServerThatEndsAfterLiveFails(t *testing.T) {
	m, _, pf := previewMgr(t)
	var srv *fakeSrv
	start := m.E.StartServer
	m.E.StartServer = func(argv []string, cwd string, env []string) (Proc, error) {
		p, err := start(argv, cwd, env)
		srv = p.(*fakeSrv)
		return p, err
	}
	pv := &previews{}
	pf.bind = []int{4001}
	pv.open(*m, PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}, 43211)
	pv.advance(*m, 43211)
	if pv.windows(43211)[0].Server.State != "live" {
		t.Fatal("not live")
	}
	srv.done <- errors.New("exit status 3")
	pv.advance(*m, 43211)
	w := pv.windows(43211)[0]
	if w.Server.State != "failed" || !strings.Contains(w.Server.Error, "exit status 3") || !pv.dirty {
		t.Errorf("window %+v dirty %v", w, pv.dirty)
	}
}

// R9: the error of the server is its first error line, with no env value in it.
type errSrv struct {
	*fakeSrv
	line string
}

func (s errSrv) ErrLine() string { return s.line }

func TestR9ErrorHoldsTheFirstErrorLineWithoutEnvValues(t *testing.T) {
	m, _, pf := previewMgr(t)
	var srv *fakeSrv
	start := m.E.StartServer
	m.E.StartServer = func(argv []string, cwd string, env []string) (Proc, error) {
		p, err := start(argv, cwd, env)
		srv = p.(*fakeSrv)
		return errSrv{srv, "Error: config missing, token s3cretvalue rejected"}, err
	}
	pv := &previews{}
	pf.bind = nil
	pv.open(*m, PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/",
		env: []string{"TOKEN=s3cretvalue"}, secrets: []string{"s3cretvalue"}}, 43211)
	srv.done <- errors.New("exit status 2")
	pv.advance(*m, 43211)
	w := pv.windows(43211)[0]
	if w.Server.State != "failed" || !strings.Contains(w.Server.Error, "Error: config missing") {
		t.Errorf("window %+v", w)
	}
	if strings.Contains(w.Server.Error, "s3cretvalue") {
		t.Errorf("an env value is in the error: %q", w.Server.Error)
	}
}

func TestR9PlanKeepsEnvValuesForRedactionOnly(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	plan, err := planFor(t, m, t.TempDir(), `{"name":"w","runtimeExecutable":"serve","port":4000,"env":{"TOKEN":"s3cretvalue"}}`)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(plan)
	if strings.Contains(string(b), "s3cretvalue") || len(plan.secrets) != 1 {
		t.Errorf("secrets %v json %s", plan.secrets, b)
	}
}

func TestR9RealErrorCatcherKeepsTheFirstErrorLine(t *testing.T) {
	c := &errCatch{}
	out, errw := c.sink(false), c.sink(true)
	out.Write([]byte("starting up\nlisten"))
	out.Write([]byte("ing soon\n"))
	errw.Write([]byte("warning: slow\nError: config missing\nError: second\n"))
	if got := c.line(); got != "Error: config missing" {
		t.Errorf("line %q", got)
	}
	c2 := &errCatch{}
	c2.sink(true).Write([]byte("\n  boom happened  \nnext\n"))
	if got := c2.line(); got != "boom happened" {
		t.Errorf("fallback line %q", got)
	}
}

// R10: a url that names the port is enough, and a bad port gets a true reason.
func TestR10UrlWithoutPortNameIsEnoughWhenItHasAPort(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	plan, err := planFor(t, m, t.TempDir(), `{"name":"w","runtimeExecutable":"serve","url":"http://127.0.0.1:4173/"}`)
	if err != nil || plan.Port != 4173 {
		t.Fatalf("port %d err %v", plan.Port, err)
	}
	_, err = planFor(t, m, t.TempDir(), `{"name":"w","runtimeExecutable":"serve","url":"http://127.0.0.1/"}`)
	refusedWith(t, err, "url without port", "port")
	if err != nil && strings.Contains(err.Error(), "held") {
		t.Errorf("wrong reason: %v", err)
	}
}

func TestR10PortOutOfRangeIsNamed(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	for _, p := range []string{"70000", "-5"} {
		_, err := planFor(t, m, t.TempDir(), `{"name":"w","runtimeExecutable":"serve","port":`+p+`}`)
		refusedWith(t, err, p, "valid port")
		if err != nil && strings.Contains(err.Error(), "held") {
			t.Errorf("wrong reason: %v", err)
		}
	}
}
