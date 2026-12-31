package main

// Run B50, turn B50.3: the command layer of `znd browser`. A fake service stands in for internal\browser.

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/browser"
)

type fakeBrowser struct {
	status  browser.Status
	startE  error
	stopE   error
	calls   []string
	descErr error
	mcpCode int
	mcpErr  error
	planErr error
	prevErr error
	plan    browser.PreviewPlan
	reqs    []browser.PreviewRequest
	seen    string
	stopped []string
}

func (f *fakeBrowser) PreviewPlan(r browser.PreviewRequest) (browser.PreviewPlan, error) {
	f.calls = append(f.calls, "plan")
	return f.plan, f.planErr
}
func (f *fakeBrowser) Preview(r browser.PreviewRequest, seen string) (browser.Status, error) {
	f.calls = append(f.calls, "preview")
	f.reqs, f.seen = append(f.reqs, r), seen
	return browser.Status{Schema: 1, State: "live", Windows: []browser.Window{}}, f.prevErr
}
func (f *fakeBrowser) PreviewStop(folder string) error {
	f.calls = append(f.calls, "preview-stop")
	f.stopped = append(f.stopped, folder)
	return f.prevErr
}

func (f *fakeBrowser) Status() browser.Status { f.calls = append(f.calls, "status"); return f.status }
func (f *fakeBrowser) Describe(op string) (string, error) {
	f.calls = append(f.calls, "describe "+op)
	return "would " + op + " on 127.0.0.1", f.descErr
}
func (f *fakeBrowser) Start() (browser.Status, error) {
	f.calls = append(f.calls, "start")
	return browser.Status{Schema: 1, State: "live", Port: 4000, Windows: []browser.Window{}}, f.startE
}
func (f *fakeBrowser) Stop() error  { f.calls = append(f.calls, "stop"); return f.stopE }
func (f *fakeBrowser) Serve() error { f.calls = append(f.calls, "serve"); return nil }
func (f *fakeBrowser) MCP(in io.Reader, out, errw io.Writer) (int, error) {
	f.calls = append(f.calls, "mcp")
	return f.mcpCode, f.mcpErr
}

type browserRig struct {
	t     *testing.T
	fake  *fakeBrowser
	audit string
}

func newBrowserRig(t *testing.T) *browserRig {
	return &browserRig{t: t, fake: &fakeBrowser{status: browser.Status{Schema: 1, State: "off", Windows: []browser.Window{}}},
		audit: filepath.Join(t.TempDir(), "controls-audit.ndjson")}
}

func (r *browserRig) do(args ...string) (int, string, string) {
	r.t.Helper()
	var out, errb bytes.Buffer
	d := deps{
		browser: func() browserSvc { return r.fake },
		audit: func() auditEnv {
			return auditEnv{Path: r.audit, Now: func() time.Time { return time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC) }}
		},
	}
	code := run(append([]string{"browser"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

func (r *browserRig) auditLines() []string {
	b, err := os.ReadFile(r.audit)
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

func TestBrowserActingCommandsRefuseWithoutDryRunOrYes(t *testing.T) {
	for _, sub := range []string{"start", "stop"} {
		r := newBrowserRig(t)
		for _, args := range [][]string{{sub}, {sub, "--dry-run", "--yes"}, {sub, "--force"}} {
			code, _, errs := r.do(args...)
			if code != exitUsage {
				t.Errorf("%v: exit %d, want 2 (%s)", args, code, errs)
			}
		}
		if len(r.fake.calls) != 0 || r.auditLines() != nil {
			t.Errorf("%s acted without a mode: %v", sub, r.fake.calls)
		}
	}
}

func TestBrowserDryRunActsOnNothingAndWritesNoAudit(t *testing.T) {
	r := newBrowserRig(t)
	code, out, _ := r.do("start", "--dry-run")
	if code != exitOK || !strings.Contains(out, "127.0.0.1") {
		t.Errorf("exit %d out %q", code, out)
	}
	if strings.Join(r.fake.calls, ",") != "describe start" || r.auditLines() != nil {
		t.Errorf("calls %v audit %v", r.fake.calls, r.auditLines())
	}
}

func TestBrowserStartYesAuditsOneLineWithoutEnvOrPaths(t *testing.T) {
	r := newBrowserRig(t)
	code, out, _ := r.do("start", "--yes")
	if code != exitOK || !strings.Contains(out, `"state":"live"`) {
		t.Fatalf("exit %d out %q", code, out)
	}
	lines := r.auditLines()
	if len(lines) != 2 || !strings.Contains(lines[0], `"phase":"start"`) || !strings.Contains(lines[1], `"control":"browser.start"`) || !strings.Contains(lines[1], `"exit_code":0`) {
		t.Fatalf("audit %q", lines)
	}
	if strings.Contains(strings.ToLower(lines[1]), "env") || strings.Contains(lines[1], "profile") {
		t.Errorf("the audit line holds more than it should: %s", lines[1])
	}
	r2 := newBrowserRig(t)
	if code, _, _ := r2.do("stop", "--yes"); code != exitOK || len(r2.auditLines()) != 2 || !strings.Contains(r2.auditLines()[1], `"control":"browser.stop"`) {
		t.Errorf("stop: %d %q", code, r2.auditLines())
	}
}

func TestBrowserRefusalIsExit5AndFailureIsExit1(t *testing.T) {
	r := newBrowserRig(t)
	r.fake.startE = &browser.RefusedError{Msg: "Chrome not found"}
	code, _, errs := r.do("start", "--yes")
	if code != exitRefused || !strings.Contains(errs, "Chrome not found") {
		t.Errorf("exit %d %q", code, errs)
	}
	if l := r.auditLines(); len(l) != 2 || !strings.Contains(l[1], `"exit_code":5`) {
		t.Errorf("audit %q", l)
	}
	r2 := newBrowserRig(t)
	r2.fake.startE = errors.New("the browser failed")
	if code, _, _ := r2.do("start", "--yes"); code != exitFailed {
		t.Errorf("exit %d", code)
	}
	r3 := newBrowserRig(t)
	r3.fake.descErr = &browser.RefusedError{Msg: "the browser profile holds an account"}
	if code, _, _ := r3.do("start", "--dry-run"); code != exitRefused {
		t.Errorf("dry run exit %d", code)
	}
}

func TestBrowserStatusIsAReadCommand(t *testing.T) {
	r := newBrowserRig(t)
	code, out, _ := r.do("status", "--json")
	if code != exitOK || !strings.Contains(out, `"state":"off"`) || !strings.Contains(out, `"windows":[]`) {
		t.Errorf("exit %d out %q", code, out)
	}
	for _, args := range [][]string{{"status"}, {"status", "--json", "--yes"}, {"status", "--dry-run"}} {
		if code, _, _ := r.do(args...); code != exitUsage {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if r.auditLines() != nil {
		t.Error("status wrote an audit line")
	}
}

func TestBrowserHasNoPreviewYesAndUnknownIsUsage(t *testing.T) {
	r := newBrowserRig(t)
	for _, sub := range []string{"preview", "preview-stop", "frobnicate", ""} {
		args := []string{sub}
		if sub == "" {
			args = nil
		}
		if code, _, _ := r.do(args...); code != exitUsage {
			t.Errorf("%q: exit %d", sub, code)
		}
	}
}

func TestBrowserServeIsHiddenAndMCPPassesItsExitCode(t *testing.T) {
	if strings.Contains(browserUsage, "serve") || strings.Contains(usage, "browser serve") {
		t.Error("the hidden command is in the usage text")
	}
	r := newBrowserRig(t)
	if code, _, _ := r.do("serve"); code != exitOK || r.fake.calls[0] != "serve" {
		t.Errorf("serve: %d %v", code, r.fake.calls)
	}
	r.fake.mcpCode = 7
	if code, _, _ := r.do("mcp"); code != 7 {
		t.Errorf("mcp exit %d", code)
	}
	r.fake.mcpErr = &browser.RefusedError{Msg: "node not found"}
	if code, _, _ := r.do("mcp"); code != exitRefused {
		t.Errorf("mcp refused exit %d", code)
	}
}

func TestBrowserWithoutServiceFails(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"browser", "status", "--json"}, &out, &errb, deps{}); code != exitFailed {
		t.Errorf("exit %d", code)
	}
}

func TestBrowserPreviewNeedsFolderAndExactlyOneMode(t *testing.T) {
	r := newBrowserRig(t)
	for _, args := range [][]string{
		{"preview"}, {"preview", "--folder", `C:\w`}, {"preview", "--dry-run"},
		{"preview", "--folder", `C:\w`, "--dry-run", "--yes"},
		{"preview", "--folder", `C:\w`, "--yes"},                                   // --yes needs --seen
		{"preview", "--folder", `C:\w`, "--dry-run", "--seen", "h"},                // --seen is for --yes
		{"preview", "--folder", `C:\w`, "--dry-run", "--config", "a", "--url", "http://x/"}, // one or the other
		{"preview", "--folder", `C:\w`, "--dry-run", "--force"},
		{"preview-stop"}, {"preview-stop", "--folder", `C:\w`}, {"preview-stop", "--folder", `C:\w`, "--dry-run", "--yes"},
	} {
		if code, _, errs := r.do(args...); code != exitUsage {
			t.Errorf("%v: exit %d, want 2 (%s)", args, code, errs)
		}
	}
	if len(r.fake.calls) != 0 || r.auditLines() != nil {
		t.Errorf("something acted: %v", r.fake.calls)
	}
}

func TestBrowserPreviewDryRunPrintsThePlanAndWritesNoAudit(t *testing.T) {
	r := newBrowserRig(t)
	r.fake.plan = browser.PreviewPlan{Folder: `C:\w`, Configs: []string{"web"}, Config: "web", Argv: []string{"node", "x.js"},
		Address: "http://127.0.0.1:4000/", Port: 4000, EnvNames: []string{"A"}, Hash: "abc123"}
	code, out, errs := r.do("preview", "--folder", `C:\w`, "--config", "web", "--dry-run")
	if code != exitOK || !strings.Contains(out, `"hash":"abc123"`) || !strings.Contains(out, `"env_names":["A"]`) || !strings.Contains(out, `"address":"http://127.0.0.1:4000/"`) {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
	if strings.Join(r.fake.calls, ",") != "plan" || r.auditLines() != nil {
		t.Errorf("calls %v audit %v", r.fake.calls, r.auditLines())
	}
	r.fake.planErr = &browser.RefusedError{Msg: "port 4000 is held by node.exe"}
	if code, _, errs := r.do("preview", "--folder", `C:\w`, "--dry-run"); code != exitRefused || !strings.Contains(errs, "node.exe") {
		t.Errorf("refused dry run: %d %q", code, errs)
	}
}

func TestBrowserPreviewYesPassesTheSeenHashAndAuditsOneLine(t *testing.T) {
	r := newBrowserRig(t)
	code, out, errs := r.do("preview", "--folder", `C:\w`, "--config", "web", "--yes", "--seen", "abc123")
	if code != exitOK || !strings.Contains(out, `"state":"live"`) {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
	if r.fake.seen != "abc123" || r.fake.reqs[0].Config != "web" || r.fake.reqs[0].Folder != `C:\w` {
		t.Errorf("request %+v seen %q", r.fake.reqs, r.fake.seen)
	}
	lines := r.auditLines()
	if len(lines) != 2 || !strings.Contains(lines[1], `"control":"browser.preview"`) || !strings.Contains(lines[1], `"exit_code":0`) {
		t.Fatalf("audit %q", lines)
	}
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), "env") || strings.Contains(line, "abc123") {
			t.Errorf("the audit line holds more than it should: %s", line)
		}
	}
	if code, _, _ := r.do("preview", "--folder", `C:\w`, "--url", "https://example.org/", "--yes", "--seen", "h"); code != exitOK || r.fake.reqs[1].URL != "https://example.org/" {
		t.Errorf("url preview: %d %+v", code, r.fake.reqs)
	}
}

func TestBrowserPreviewChangedFileIsExit3(t *testing.T) {
	r := newBrowserRig(t)
	r.fake.prevErr = &browser.ChangedError{Msg: "launch.json changed, look again"}
	code, _, errs := r.do("preview", "--folder", `C:\w`, "--yes", "--seen", "old")
	if code != exitChanged || !strings.Contains(errs, "look again") {
		t.Errorf("exit %d %q", code, errs)
	}
	if l := r.auditLines(); len(l) != 2 || !strings.Contains(l[1], `"exit_code":3`) {
		t.Errorf("audit %q", l)
	}
}

func TestBrowserPreviewStopAuditsItsOwnControl(t *testing.T) {
	r := newBrowserRig(t)
	if code, _, errs := r.do("preview-stop", "--folder", `C:\w`, "--dry-run"); code != exitOK || r.auditLines() != nil || len(r.fake.stopped) != 0 {
		t.Errorf("dry run: %d %q %v", code, errs, r.fake.stopped)
	}
	if code, _, errs := r.do("preview-stop", "--folder", `C:\w`, "--yes"); code != exitOK {
		t.Fatalf("exit %d %q", code, errs)
	}
	if len(r.fake.stopped) != 1 {
		t.Errorf("stopped %v", r.fake.stopped)
	}
	if l := r.auditLines(); len(l) != 2 || !strings.Contains(l[1], `"control":"browser.preview-stop"`) {
		t.Errorf("audit %q", l)
	}
}

func TestBrowserUsageNamesPreview(t *testing.T) {
	for _, w := range []string{"preview", "preview-stop", "--folder", "--seen"} {
		if !strings.Contains(browserUsage, w) {
			t.Errorf("the usage lacks %q", w)
		}
	}
}

// R8 of the blind check: the audit line of a preview names the worktree as its target.
func TestBrowserPreviewAuditNamesTheWorktreeAsTarget(t *testing.T) {
	r := newBrowserRig(t)
	r.do("preview", "--folder", `C:\w`, "--yes", "--seen", "h", "--config", "web")
	r.do("preview-stop", "--folder", `C:\w`, "--yes")
	l := r.auditLines()
	if len(l) != 4 {
		t.Fatalf("audit %q", l)
	}
	for _, line := range l {
		if !strings.Contains(line, `"target":"C:\\w"`) {
			t.Errorf("no target: %s", line)
		}
	}
}
