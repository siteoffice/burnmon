package main

// Run B9, turn B9.7: the tests of `znd run` (spec 2026-12-06-herdr-panel-run.md scope step 5 and the addendum
// 2026-12-10-herdr-b9-run-build.md). Every fixture is a temp folder and a fake runner. No test starts Python,
// reads the real hub or writes the real audit file.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeRunExec struct {
	calls  [][]string
	code   int
	stdout string
	stderr string
	err    error
}

func (f *fakeRunExec) exec(_ context.Context, argv []string) (int, string, string, error) {
	f.calls = append(f.calls, append([]string(nil), argv...))
	return f.code, f.stdout, f.stderr, f.err
}

type runRig struct {
	t     *testing.T
	root  string
	audit string
	fake  *fakeRunExec
	env   runEnv
}

const rigPython = `C:\py\python.exe`

func newRunRig(t *testing.T) *runRig {
	t.Helper()
	r := &runRig{t: t, root: `C:\hub`, audit: filepath.Join(t.TempDir(), "controls-audit.ndjson"), fake: &fakeRunExec{stdout: "{}\n"}}
	r.env = runEnv{ForemanRoot: r.root, Python: rigPython, HasScript: func(string) bool { return true },
		Exec: r.fake.exec, Now: func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC) }}
	return r
}

func (r *runRig) deps() deps {
	return deps{
		run: func() runEnv { return r.env },
		audit: func() auditEnv {
			return auditEnv{Path: r.audit, Now: func() time.Time { return time.Date(2026, 12, 11, 9, 0, 1, 0, time.UTC) }}
		},
	}
}

func (r *runRig) do(args ...string) (int, string, string) {
	r.t.Helper()
	var out, errb bytes.Buffer
	code := run(append([]string{"run"}, args...), &out, &errb, r.deps())
	return code, out.String(), errb.String()
}

func (r *runRig) auditLines() []string {
	b, err := os.ReadFile(r.audit)
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

func wantArgv(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("argv %q, want %q", got, want)
	}
}

// quickScript is built with filepath.Join like runScript, so the separator matches the platform the test runs on
// (on macOS the rig root `C:\hub` is joined with a slash).
var quickScript = filepath.Join(`C:\hub`, "flows", "_lib", "quick_job.py")

func TestRunListPassesForemanJSONWithSource(t *testing.T) {
	r := newRunRig(t)
	r.fake.stdout = `{"flows":[{"slug":"a"}],"ready":[],"runner":"paused","source":"C:\\hub"}`
	code, out, errs := r.do("list", "--json")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	wantArgv(t, r.fake.calls[0], rigPython, "-E", "-s", quickScript, "list", "--hub-root", r.root, "--json")
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("output is not JSON: %v: %q", err, out)
	}
	if doc["runner"] != "paused" || doc["flows"] == nil {
		t.Errorf("Foreman fields lost: %v", doc)
	}
	if doc["source"] != "Foreman at C:\\hub" {
		t.Errorf("source %q, want the plain words with the folder", doc["source"])
	}
	if doc["read_at"] != "2026-12-11T09:00:00Z" {
		t.Errorf("read_at %q", doc["read_at"])
	}
	if lines := r.auditLines(); lines != nil {
		t.Errorf("a read command wrote an audit line: %v", lines)
	}
}

func TestRunListIsAReadCommand(t *testing.T) {
	r := newRunRig(t)
	for _, flag := range []string{"--dry-run", "--yes"} {
		if code, _, _ := r.do("list", "--json", flag); code != exitUsage {
			t.Errorf("list %s: exit %d, want 2", flag, code)
		}
	}
	if code, _, _ := r.do("list"); code != exitUsage {
		t.Errorf("list without --json: exit %d, want 2", code)
	}
	if code, _, _ := r.do(); code != exitUsage {
		t.Errorf("run alone: exit %d, want 2", code)
	}
	if code, _, _ := r.do("stop"); code != exitUsage {
		t.Errorf("run stop: exit %d, want 2", code)
	}
	if len(r.fake.calls) != 0 {
		t.Errorf("a refused call still ran Foreman: %v", r.fake.calls)
	}
}

func TestRunListRefusesBrokenForemanOutput(t *testing.T) {
	r := newRunRig(t)
	r.fake.stdout = "not json"
	if code, _, errs := r.do("list", "--json"); code != exitFailed || !strings.Contains(errs, "not JSON") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestRunActingNeedsExactlyOneFlag(t *testing.T) {
	r := newRunRig(t)
	for _, args := range [][]string{
		{"start", "--spec", `C:\hub\05_docs\superpowers\specs\a.md`},
		{"start", "--spec", `C:\hub\05_docs\superpowers\specs\a.md`, "--dry-run", "--yes"},
		{"quick", "--project", "burnmon", "--text", "fix the label"},
		{"quick", "--project", "burnmon", "--text", "fix the label", "--dry-run", "--yes"},
	} {
		if code, _, _ := r.do(args...); code != exitUsage {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if len(r.fake.calls) != 0 || r.auditLines() != nil {
		t.Errorf("a refused call ran Foreman or wrote audit: %v", r.fake.calls)
	}
}

func TestRunArgvIsAListWithEminusSAndNoShell(t *testing.T) {
	r := newRunRig(t)
	spec := `C:\hub\05_docs\superpowers\specs\a.md`
	if code, _, errs := r.do("start", "--spec", spec, "--dry-run"); code != exitOK {
		t.Fatalf("start dry-run exit %d: %s", code, errs)
	}
	wantArgv(t, r.fake.calls[0], rigPython, "-E", "-s", quickScript, "start", "--hub-root", r.root, "--json", "--dry-run", "--spec="+spec)
	if code, _, errs := r.do("quick", "--project", "burnmon", "--text", "-fix the label", "--dry-run"); code != exitOK {
		t.Fatalf("quick dry-run exit %d: %s", code, errs)
	}
	// The text rides in one argv element after an equals sign, so a text that starts with a dash is not a flag.
	wantArgv(t, r.fake.calls[1], rigPython, "-E", "-s", quickScript, "quick", "--hub-root", r.root, "--json", "--dry-run", "--project=burnmon", "--text=-fix the label")
	for _, c := range r.fake.calls {
		base := strings.ToLower(filepath.Base(strings.ReplaceAll(c[0], `\`, "/")))
		if base != "python.exe" {
			t.Errorf("argv[0] %q is not the interpreter", c[0])
		}
		for _, a := range c {
			if a == "cmd" || a == "/c" || a == "sh" || a == "-c" || a == "powershell" {
				t.Errorf("argv holds a shell word %q: %q", a, c)
			}
		}
	}
}

func TestRunDryRunPrintsForemanTextAndWritesNoAudit(t *testing.T) {
	r := newRunRig(t)
	r.fake.stdout = `{"spec":"C:\\hub\\05_docs\\superpowers\\specs\\2026-12-11-quick-fix.md","spec_text":"# Quick job","steps":["write the spec"]}` + "\n"
	code, out, errs := r.do("quick", "--project", "burnmon", "--text", "fix the label", "--dry-run")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if !strings.Contains(out, "spec_text") || !strings.Contains(out, "write the spec") {
		t.Errorf("the dry run text did not pass through: %q", out)
	}
	if lines := r.auditLines(); lines != nil {
		t.Errorf("a dry run wrote audit lines: %v", lines)
	}
}

func TestRunYesWritesOneAuditLineWithoutTheText(t *testing.T) {
	r := newRunRig(t)
	jobText := "fix the zorbflux label"
	r.fake.stdout = `{"flow":"f","gate":"g","line":"/sprint burnmon x","project":"burnmon","spec":"C:\\hub\\05_docs\\superpowers\\specs\\2026-12-11-quick-fix.md"}` + "\n"
	code, out, errs := r.do("quick", "--project", "burnmon", "--text", jobText, "--yes")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if !strings.Contains(out, `"gate"`) {
		t.Errorf("the result did not pass through: %q", out)
	}
	lines := r.auditLines()
	if len(lines) != 2 {
		t.Fatalf("%d audit lines, want 2: %v", len(lines), lines)
	}
	for _, line := range lines {
		if strings.Contains(line, "zorbflux") || strings.Contains(line, jobText) {
			t.Errorf("the audit line holds the text: %s", line)
		}
	}
	var l struct {
		Control  string `json:"control"`
		Target   string `json:"target"`
		Command  string `json:"command"`
		ExitCode int    `json:"exit_code"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &l); err != nil {
		t.Fatal(err)
	}
	if l.Control != "run.quick" || l.ExitCode != 0 || !strings.HasSuffix(l.Target, "2026-12-11-quick-fix.md") {
		t.Errorf("audit line %+v", l)
	}
	if !strings.Contains(l.Command, "text length 22") {
		t.Errorf("the command field %q does not name the text length", l.Command)
	}
}

func TestRunStartYesAuditTargetIsTheSpecPath(t *testing.T) {
	r := newRunRig(t)
	spec := `C:\hub\05_docs\superpowers\specs\a.md`
	if code, _, errs := r.do("start", "--spec", spec, "--yes"); code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	lines := r.auditLines()
	if len(lines) != 2 || !strings.Contains(lines[1], `"control":"run.start"`) || !strings.Contains(lines[1], `"target":"C:\\hub\\05_docs\\superpowers\\specs\\a.md"`) {
		t.Errorf("audit %v", lines)
	}
}

func TestRunPassesRefusedAndStoppedThrough(t *testing.T) {
	r := newRunRig(t)
	r.fake.code, r.fake.stderr = 1, "refused: the project x has an active sprint (s)\nsecond line\n"
	code, _, errs := r.do("quick", "--project", "burnmon", "--text", "fix", "--yes")
	if code != 1 || !strings.Contains(errs, "refused: the project x has an active sprint (s)") || strings.Contains(errs, "second line") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	r.fake.code, r.fake.stderr = 4, "stopped: the chain stopped at gate\n"
	code, _, errs = r.do("start", "--spec", `C:\hub\a.md`, "--yes")
	if code != 4 || !strings.Contains(errs, "stopped: the chain stopped at gate") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	lines := r.auditLines()
	if len(lines) != 4 || !strings.Contains(lines[1], `"exit_code":1`) || !strings.Contains(lines[3], `"exit_code":4`) {
		t.Errorf("each confirmed act needs its line, with the exit code: %v", lines)
	}
	r.fake.code, r.fake.stderr = 9, "boom\n"
	if code, _, errs = r.do("start", "--spec", `C:\hub\a.md`, "--dry-run"); code != exitFailed || !strings.Contains(errs, "boom") {
		t.Errorf("an unknown exit: %d %q", code, errs)
	}
}

func TestRunExit5WithTheSpecWords(t *testing.T) {
	r := newRunRig(t)
	r.env.ForemanRoot = ""
	code, _, errs := r.do("list", "--json")
	if code != exitRefused || !strings.Contains(errs, "foreman_root is not set in burnmon.json") {
		t.Errorf("no foreman_root: exit %d, %q", code, errs)
	}
	r.env.ForemanRoot = r.root
	r.env.Python, r.env.PythonErr = "", errors.New("python not found")
	code, _, errs = r.do("list", "--json")
	if code != exitRefused || !strings.Contains(errs, "python not found; Foreman needs Python 3.8 or later") {
		t.Errorf("no python: exit %d, %q", code, errs)
	}
	r.env.Python, r.env.PythonErr = rigPython, nil
	r.env.HasScript = func(string) bool { return false }
	code, _, errs = r.do("list", "--json")
	if code != exitRefused || !strings.Contains(errs, "Foreman has no quick_job.py yet: land the Foreman pull request first") {
		t.Errorf("no script: exit %d, %q", code, errs)
	}
	if len(r.fake.calls) != 0 {
		t.Errorf("Foreman ran although a precondition failed: %v", r.fake.calls)
	}
	if r.auditLines() != nil {
		t.Errorf("an exit 5 wrote audit lines")
	}
}

func TestRunNothingToReadWithoutEnv(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"run", "list", "--json"}, &out, &errb, deps{}); code != exitFailed {
		t.Errorf("exit %d, want 1", code)
	}
}

// runTextCases is the one table of text cases here. Foreman's quick_job.py holds the same rules (check_text,
// check_project's name rule), matched by reading the code, not by a shared test. Foreman's own test file
// (flows\_lib\test_quick_job.py) holds only these text rows: 201 chars, 200 chars, newline, backtick, non ascii,
// empty and tab. The carriage return, delete char and space and symbols rows are tested on this side only.
// A change to a rule here is a change in quick_job.py.
var runTextCases = []struct {
	name string
	text string
	ok   bool
}{
	{"one char", "a", true},
	{"plain line", "fix the label on the Burn header", true},
	{"200 chars", strings.Repeat("x", 200), true},
	{"201 chars", strings.Repeat("x", 201), false},
	{"empty", "", false},
	{"newline", "two\nlines", false},
	{"carriage return", "two\rlines", false},
	{"tab", "a\tb", false},
	{"backtick", "run `x`", false},
	{"non ascii", "caf\u00e9", false},
	{"delete char", "a\x7fb", false},
	{"space and symbols", "fix: a/b (c) 'd' \"e\" $f", true},
}

var runProjectCases = []struct {
	name string
	ok   bool
}{
	{"burnmon", true},
	{"a.b_c-d", true},
	{"X9", true},
	{"", false},
	{".", false},
	{"..", false},
	{"...", false},
	{"a b", false},
	{"a/b", false},
	{`a\b`, false},
	{"a;b", false},
	{"caf\u00e9", false},
	{"a\nb", false},
}

func TestRunTextAndProjectChecksFromOneTable(t *testing.T) {
	for _, c := range runTextCases {
		if err := checkRunText(c.text); (err == nil) != c.ok {
			t.Errorf("text %q: err %v, want ok=%v", c.name, err, c.ok)
		}
	}
	for _, c := range runProjectCases {
		if err := checkRunProject(c.name); (err == nil) != c.ok {
			t.Errorf("project %q: err %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestRunBadTextOrProjectRunsNothing(t *testing.T) {
	r := newRunRig(t)
	for _, c := range runTextCases {
		if c.ok {
			continue
		}
		code, _, errs := r.do("quick", "--project", "burnmon", "--text", c.text, "--yes")
		if code != exitRefused || !strings.HasPrefix(errs, "refused: ") {
			t.Errorf("text %q: exit %d, %q", c.name, code, errs)
		}
	}
	for _, c := range runProjectCases {
		if c.ok {
			continue
		}
		if code, _, _ := r.do("quick", "--project", c.name, "--text", "fix", "--yes"); code == exitOK {
			t.Errorf("project %q was accepted", c.name)
		}
	}
	if len(r.fake.calls) != 0 || r.auditLines() != nil {
		t.Errorf("a refused text ran Foreman or wrote audit: %v", r.fake.calls)
	}
}

func TestRunStartRefusesAnOddSpecPath(t *testing.T) {
	r := newRunRig(t)
	for _, p := range []string{"", "-x", "a\nb", "a\x00b"} {
		if code, _, _ := r.do("start", "--spec", p, "--yes"); code != exitRefused && code != exitUsage {
			t.Errorf("spec %q: exit %d", p, code)
		}
	}
	if len(r.fake.calls) != 0 {
		t.Errorf("an odd path ran Foreman: %v", r.fake.calls)
	}
}

func TestRunUnknownFlagIsUsage(t *testing.T) {
	r := newRunRig(t)
	if code, _, _ := r.do("quick", "--project", "burnmon", "--text", "x", "--dry-run", "--bogus"); code != exitUsage {
		t.Errorf("exit %d, want 2", code)
	}
	if code, _, _ := r.do("quick", "--project", "burnmon", "--dry-run"); code != exitUsage {
		t.Errorf("missing --text: exit %d, want 2", code)
	}
}
