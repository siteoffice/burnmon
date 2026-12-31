package act

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/graph"
	"burnmon/internal/snapshot"
)

// actingRows names every acting command of the table. A command in the code
// without a row here fails TestActingListEqualsTable.
var actingRows = []string{
	"answer", "git save", "git share", "git land", "git tag", "git sync",
	"run start", "run quick", "settings set", "rules disable", "rules enable",
	"skills disable", "skills enable", "meter install", "meter uninstall",
	"browser start", "browser stop", "browser preview", "browser preview-stop",
}

func TestActingListEqualsTable(t *testing.T) {
	var got []string
	for _, c := range Commands {
		got = append(got, c.Name)
		if c.Weight != Light && c.Weight != Normal && c.Weight != Hard {
			t.Errorf("%s has no weight", c.Name)
		}
	}
	want := append([]string(nil), actingRows...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("the code has\n%v\nthe table has\n%v", got, want)
	}
}

func readLines(t *testing.T, path string) []controls.AuditLine {
	t.Helper()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []controls.AuditLine
	for _, s := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var l controls.AuditLine
		if err := json.Unmarshal([]byte(s), &l); err != nil {
			t.Fatalf("not a log line: %q", s)
		}
		out = append(out, l)
	}
	return out
}

// outcome is what one case did: whether the act ran and which lines there are.
type outcome struct {
	ran   int
	lines []controls.AuditLine
	err   error
}

// shape is the lines as "phase:exit:refused?" words.
func shape(lines []controls.AuditLine) string {
	var out []string
	for _, l := range lines {
		s := "result"
		if l.Phase != "" {
			s = l.Phase
		}
		if l.ExitCode != 0 {
			s += " failed"
		}
		if l.Refused != "" {
			s += " reason"
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

// theCase is one of the five ways a command can go.
type theCase struct {
	name         string
	yes          bool
	seen         string
	noLog        bool
	fail, hang   bool
	wantRan      int
	wantLines    string
	wantErr      error
	wantReasonIn string
}

var cases = []theCase{
	{name: "no confirm", wantErr: ErrNotConfirmed},
	{name: "wrong hash", yes: true, seen: "0000", wantLines: "result failed reason", wantErr: ErrChanged, wantReasonIn: "changed"},
	{name: "no log possible", yes: true, noLog: true, wantErr: ErrNoLog},
	{name: "run fails", yes: true, fail: true, wantRan: 1, wantLines: "start failed, result failed reason", wantReasonIn: "broke"},
	{name: "run hangs", yes: true, hang: true, wantRan: 1, wantLines: "start failed, result failed reason", wantReasonIn: "timed out"},
}

func testLog(t *testing.T, c theCase) Log {
	path := filepath.Join(t.TempDir(), "controls-audit.ndjson")
	if c.noLog {
		path = t.TempDir() // a folder cannot be opened as the log
	}
	return Log{Path: path, Caller: "terminal", Now: func() time.Time { return time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC) }}
}

func viaDo(t *testing.T, name string, c theCase) (Log, outcome) {
	log := testLog(t, c)
	var o outcome
	a := Action{Name: name, Plan: Plan{Control: name, Target: "t", Command: "znd " + name, Argv: [][]string{{"x"}}},
		Yes: c.yes, Seen: c.seen, Timeout: 20 * time.Millisecond,
		Run: func(ctx context.Context) Result {
			o.ran++
			switch {
			case c.fail:
				return Result{ExitCode: 1, Refused: "it broke"}
			case c.hang:
				<-ctx.Done()
			}
			return Result{}
		}}
	// A hard command is confirmed with the hash of its plan.
	if w, _ := weightOf(name); w == Hard && c.yes && c.seen == "" {
		a.Seen = a.Plan.Hash()
	}
	_, o.err = Do(log, a)
	return log, o
}

// gateService is a real controls service over one made-up open gate.
type gateRunner struct {
	ran        *int
	fail, hang bool
}

func (g gateRunner) Run(context.Context, []string, string) (int, string, error) {
	*g.ran++
	switch {
	case g.fail:
		return 1, "it broke", nil
	case g.hang:
		return -1, "", errors.New("timed out")
	}
	return 0, "ok", nil
}
func (gateRunner) Start([]string) error { return nil }

func viaGate(t *testing.T, c theCase) (Log, outcome) {
	log := testLog(t, c)
	var o outcome
	root := t.TempDir()
	lib := filepath.Join(root, "flows", "_lib")
	dir := filepath.Join(root, "flows", "f1")
	for _, d := range []string{lib, dir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(lib, "flow_transition.py"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	wait := func(d time.Duration) { now = now.Add(d) }
	python := filepath.Join(root, "python.exe")
	svc := controls.NewService(controls.Env{
		Now: func() time.Time { return now }, PythonPath: python, ForemanRoot: root, AuditPath: log.Path, Caller: log.Caller,
		ReadForeman: func(string) ([]graph.Sprint, []graph.Flow, error) {
			return nil, []graph.Flow{{ID: "f1", Dir: dir, GatePending: true, Gate: "spec", GateToken: "tok"}}, nil
		},
		Snapshot:            func() snapshot.Reading { return snapshot.Reading{} },
		Switches:            func() map[string]bool { return map[string]bool{controls.Approve: true} },
		Self:                func() (controls.Self, error) { return controls.Self{PID: 1}, nil },
		Elevated:            func() bool { return false },
		Runner:              gateRunner{ran: &o.ran, fail: c.fail, hang: c.hang},
		GateWithoutSnapshot: controls.GateForemanRead,
	})
	r := GateRequest{Control: controls.Approve, Target: "gate:f1:spec", Wait: wait}
	// The dry run ends with the hash that the confirm needs.
	var shown bytes.Buffer
	r.Show = &shown
	if _, err := Gate(log, svc, r); !errors.Is(err, ErrNotConfirmed) {
		t.Fatalf("dry run: %v", err)
	}
	hash := planLine(shown.String())
	r.Yes, r.Seen, r.Show = c.yes, c.seen, io.Discard
	if c.yes && c.seen == "" {
		r.Seen = hash
	}
	_, o.err = Gate(log, svc, r)
	return log, o
}

// planLine is the hash of the last line "# plan <hash>", "" without one.
func planLine(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	h, ok := strings.CutPrefix(lines[len(lines)-1], "# plan ")
	if !ok {
		return ""
	}
	return h
}

func TestEveryActingCommand(t *testing.T) {
	for _, name := range actingRows {
		for _, c := range cases {
			t.Run(name+"/"+c.name, func(t *testing.T) {
				var log Log
				var o outcome
				if name == "answer" {
					log, o = viaGate(t, c)
					// The controls service words its own lines and errors.
					if c.fail {
						c.wantLines, c.wantReasonIn = "start failed, result failed", ""
					}
					if c.hang {
						c.wantLines, c.wantReasonIn = "start failed, result failed", ""
					}
					if c.noLog {
						c.wantErr = nil
						if o.err == nil {
							t.Error("no error without a log")
						}
					}
				} else {
					log, o = viaDo(t, name, c)
				}
				if c.wantErr != nil && !errors.Is(o.err, c.wantErr) {
					t.Errorf("error %v, want %v", o.err, c.wantErr)
				}
				if o.ran != c.wantRan {
					t.Errorf("ran %d times, want %d", o.ran, c.wantRan)
				}
				var lines []controls.AuditLine
				if !c.noLog {
					lines = readLines(t, log.Path)
				}
				if got := shape(lines); got != c.wantLines {
					t.Errorf("lines %q, want %q", got, c.wantLines)
				}
				for _, l := range lines {
					if l.Caller != "terminal" {
						t.Errorf("a line has caller %q", l.Caller)
					}
				}
				if c.wantReasonIn != "" && len(lines) > 0 && !strings.Contains(lines[len(lines)-1].Refused, c.wantReasonIn) {
					t.Errorf("reason %q lacks %q", lines[len(lines)-1].Refused, c.wantReasonIn)
				}
			})
		}
	}
}

func TestHashFollowsThePlan(t *testing.T) {
	p := Plan{Control: "git land", Target: "r", Command: "git push", Argv: [][]string{{"git", "push"}}, Facts: []string{"main", "abc"}}
	q := p
	q.Facts = []string{"main", "abd"}
	if p.Hash() == q.Hash() || p.Hash() != p.Hash() || len(p.Hash()) != 64 {
		t.Errorf("hashes %s and %s", p.Hash(), q.Hash())
	}
}

func TestWeights(t *testing.T) {
	ran := 0
	a := Action{Name: "git save", Plan: Plan{Control: "git_save"}, Run: func(context.Context) Result { ran++; return Result{} }}
	// Light: one press, but only with an undo.
	if err := confirm(Light, a); !errors.Is(err, ErrNotConfirmed) {
		t.Errorf("light without an undo: %v", err)
	}
	a.Undo = func() error { return nil }
	if err := confirm(Light, a); err != nil {
		t.Errorf("light with an undo: %v", err)
	}
	a.Yes = true
	if err := confirm(Hard, a); !errors.Is(err, ErrNotConfirmed) {
		t.Errorf("hard without a hash: %v", err)
	}
	a.Seen = a.Plan.Hash()
	if err := confirm(Hard, a); err != nil {
		t.Errorf("hard with the hash: %v", err)
	}
	if _, err := Do(testLog(t, theCase{}), Action{Name: "nothing", Yes: true, Run: a.Run}); !errors.Is(err, ErrUnknownCommand) || ran != 0 {
		t.Errorf("an unknown command: %v, ran %d", err, ran)
	}
}

func TestLogMakesFolderAndClosesHalfLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "controls-audit.ndjson")
	log := Log{Path: path, Caller: "terminal"}
	a := Action{Name: "git save", Plan: Plan{Control: "git_save"}, Yes: true, Run: func(context.Context) Result { return Result{} }}
	if _, err := Do(log, a); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(b, []byte(`{"time":"half`)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Do(log, a); err != nil {
		t.Fatal(err)
	}
	all, _ := os.ReadFile(path)
	rows := strings.Split(strings.TrimSpace(string(all)), "\n")
	if len(rows) != 5 || rows[2] != `{"time":"half` || !strings.HasPrefix(rows[3], `{"time":"`) {
		t.Errorf("rows %q", rows)
	}
}

func TestStartLineIsNoSuccess(t *testing.T) {
	log := testLog(t, theCase{})
	if _, err := Do(log, Action{Name: "git save", Plan: Plan{Control: "git_save"}, Yes: true,
		Run: func(context.Context) Result { return Result{} }}); err != nil {
		t.Fatal(err)
	}
	l := readLines(t, log.Path)
	if len(l) != 2 || l[0].Phase != "start" || l[0].ExitCode != -1 || l[1].ExitCode != 0 || l[1].Phase != "" {
		t.Errorf("lines %+v", l)
	}
}

func TestRunTimeoutLeavesResultLine(t *testing.T) {
	log := testLog(t, theCase{})
	res, err := Do(log, Action{Name: "run start", Plan: Plan{Control: "run.start"}, Yes: true, Timeout: 10 * time.Millisecond,
		Run: func(ctx context.Context) Result { <-ctx.Done(); return Result{ExitCode: 1} }})
	if err != nil {
		t.Fatal(err)
	}
	l := readLines(t, log.Path)
	if len(l) != 2 || res.ExitCode != -1 || l[1].ExitCode != -1 || l[1].Refused != "timed out after 10ms" {
		t.Errorf("result %+v, lines %+v", res, l)
	}
}

func TestOldLinesStayReadable(t *testing.T) {
	var l controls.AuditLine
	old := `{"time":"2026-10-26T10:00:00Z","control":"stop","target":"ab12","command":"c","exit_code":0}`
	if err := json.Unmarshal([]byte(old), &l); err != nil || l.Control != "stop" || l.Caller != "" {
		t.Errorf("%v %+v", err, l)
	}
}
