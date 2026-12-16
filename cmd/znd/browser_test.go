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
	if len(lines) != 1 || !strings.Contains(lines[0], `"control":"browser.start"`) || !strings.Contains(lines[0], `"exit_code":0`) {
		t.Fatalf("audit %q", lines)
	}
	if strings.Contains(strings.ToLower(lines[0]), "env") || strings.Contains(lines[0], "profile") {
		t.Errorf("the audit line holds more than it should: %s", lines[0])
	}
	r2 := newBrowserRig(t)
	if code, _, _ := r2.do("stop", "--yes"); code != exitOK || len(r2.auditLines()) != 1 || !strings.Contains(r2.auditLines()[0], `"control":"browser.stop"`) {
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
	if l := r.auditLines(); len(l) != 1 || !strings.Contains(l[0], `"exit_code":5`) {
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
