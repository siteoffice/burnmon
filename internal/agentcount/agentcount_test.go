package agentcount

import (
	"errors"
	"testing"
	"time"

	"burnmon/internal/graph"
)

var now = time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

const window = 10 * time.Minute

func ago(d time.Duration) time.Time { return now.Add(-d) }

func claude(id, state string, last time.Duration) graph.Session {
	return graph.Session{Vendor: "anthropic", Agent: "claude-code", ID: id, State: state, LastActivity: ago(last)}
}

func sub(id, parent, state string, last time.Duration) graph.Session {
	s := claude(id, state, last)
	s.ParentID = parent
	return s
}

// file is the process file of a session, proc the process that wrote it.
func file(pid int32, start int64, id, status string) graph.PidFile {
	return graph.PidFile{PID: pid, ProcStart: start, SessionID: id, Status: status, UpdatedAt: now}
}

func proc(pid int32, start int64) graph.Proc {
	return graph.Proc{PID: pid, CreateTime: start, Name: "claude.exe", Harness: "claude"}
}

// decide runs the two steps every caller runs: the graph for the wait values, then Decide.
func decide(m Machine, ss ...graph.Session) Result {
	g := graph.Build(graph.Input{Now: now, Sessions: ss, Pids: m.Pids, Procs: m.Procs})
	return Decide(Input{Now: now, Window: window, Sessions: ss, Graph: g, Machine: m})
}

func TestDecide(t *testing.T) {
	other := proc(1, 1) // the walk always sees something
	unattended := func(id, state string, last time.Duration) graph.Session {
		s := claude(id, state, last)
		s.Unattended = true
		return s
	}
	ask := func(id string, last time.Duration) graph.Session {
		s := claude(id, "waiting", last)
		s.AskOpen = true
		return s
	}
	codex := func(last time.Duration) graph.Session {
		return graph.Session{Vendor: "openai", Agent: "codex", ID: "c", State: "waiting", LastActivity: ago(last)}
	}
	cases := []struct {
		name string
		m    Machine
		ss   []graph.Session
		want Counts
	}{
		{"1: the process ended one minute after its last turn",
			Machine{Procs: []graph.Proc{other}}, []graph.Session{claude("a", "waiting", time.Minute)},
			Counts{Ended30Min: 1}},
		{"2: alive, last turn 45 minutes ago",
			Machine{Pids: []graph.PidFile{file(7, 70, "a", "idle")}, Procs: []graph.Proc{proc(7, 70)}},
			[]graph.Session{claude("a", "", 45*time.Minute)}, Counts{Open: 1, YourTurn: 1}},
		{"3: the same process id, another start time",
			Machine{Pids: []graph.PidFile{file(7, 70, "a", "idle")}, Procs: []graph.Proc{proc(7, 71)}},
			[]graph.Session{claude("a", "waiting", time.Minute)}, Counts{Ended30Min: 1}},
		{"4: a leftover file with no process",
			Machine{Pids: []graph.PidFile{file(7, 70, "a", "busy")}, Procs: []graph.Proc{other}},
			[]graph.Session{claude("a", "coding", time.Minute)}, Counts{Ended30Min: 1}},
		{"5: the process files cannot be read",
			Machine{PidErr: errors.New("unknown format"), Procs: []graph.Proc{other}},
			[]graph.Session{claude("a", "coding", 3*time.Minute), claude("b", "coding", 11*time.Minute)},
			Counts{Open: 1, Working: 1, Ended30Min: 1, Estimated: 1}},
		{"5b: the process walk saw nothing",
			Machine{Pids: []graph.PidFile{file(7, 70, "a", "busy")}},
			[]graph.Session{claude("a", "coding", 3*time.Minute)}, Counts{Open: 1, Working: 1, Estimated: 1}},
		{"6: codex, a turn 3 minutes ago", Machine{Procs: []graph.Proc{other}},
			[]graph.Session{codex(3 * time.Minute)}, Counts{Open: 1, YourTurn: 1, Estimated: 1}},
		{"6b: codex, a turn 11 minutes ago", Machine{Procs: []graph.Proc{other}},
			[]graph.Session{codex(11 * time.Minute)}, Counts{Ended30Min: 1}},
		{"9: a parent with two active subagents, one that ended and one that is silent",
			Machine{Pids: []graph.PidFile{file(7, 70, "p", "busy")}, Procs: []graph.Proc{proc(7, 70)}},
			[]graph.Session{claude("p", "delegating", 20*time.Minute), sub("s1", "p", "coding", time.Second), sub("s2", "p", "reading", 4*time.Minute),
				sub("s3", "p", "waiting", time.Minute), sub("s4", "p", "coding", 11*time.Minute)},
			Counts{Open: 1, Working: 1, Subagents: 2}},
		{"the subagent of a subagent belongs to the open session",
			Machine{Pids: []graph.PidFile{file(7, 70, "p", "busy")}, Procs: []graph.Proc{proc(7, 70)}},
			[]graph.Session{claude("p", "delegating", time.Minute), sub("s1", "p", "coding", time.Minute), sub("s2", "s1", "coding", time.Minute)},
			Counts{Open: 1, Working: 1, Subagents: 2}},
		{"a subagent whose parent closed is not active and never a session",
			Machine{Procs: []graph.Proc{other}},
			[]graph.Session{claude("p", "coding", time.Minute), sub("s1", "p", "coding", time.Second), sub("s9", "gone", "coding", time.Second)},
			Counts{Ended30Min: 1}},
		{"an unattended run whose turn ended is ended while its process still lives",
			Machine{Pids: []graph.PidFile{file(7, 70, "r", "idle")}, Procs: []graph.Proc{proc(7, 70)}},
			[]graph.Session{unattended("r", "dormant", time.Second)}, Counts{Ended30Min: 1}},
		{"the same run 15 minutes later is still ended",
			Machine{Pids: []graph.PidFile{file(7, 70, "r", "idle")}, Procs: []graph.Proc{proc(7, 70)}},
			[]graph.Session{unattended("r", "", 15*time.Minute)}, Counts{Ended30Min: 1}},
		{"an unattended run that works is open, also in a long silent command",
			Machine{Pids: []graph.PidFile{file(7, 70, "r", "busy")}, Procs: []graph.Proc{proc(7, 70)}},
			[]graph.Session{unattended("r", "", 15*time.Minute)}, Counts{Open: 1, Working: 1}},
		{"one of each state",
			Machine{Pids: []graph.PidFile{file(7, 70, "w", "busy"), file(8, 80, "y", "idle"), file(9, 90, "b", "busy")},
				Procs: []graph.Proc{proc(7, 70), proc(8, 80), proc(9, 90)}},
			[]graph.Session{claude("w", "coding", time.Second), claude("y", "waiting", time.Minute), ask("b", time.Minute)},
			Counts{Open: 3, Working: 1, YourTurn: 1, Blocked: 1}},
		{"after /clear the file names the new session and the old one is ended",
			Machine{Pids: []graph.PidFile{file(7, 70, "new", "idle")}, Procs: []graph.Proc{proc(7, 70)}},
			[]graph.Session{claude("old", "waiting", time.Minute)}, Counts{Open: 1, YourTurn: 1, Ended30Min: 1}},
		{"an ended session older than 30 minutes is in no number",
			Machine{Procs: []graph.Proc{other}}, []graph.Session{claude("a", "", 31*time.Minute)}, Counts{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := decide(c.m, c.ss...).Counts
			if got != c.want {
				t.Fatalf("counts = %+v\nwant     %+v", got, c.want)
			}
			if got.Working+got.YourTurn+got.Blocked != got.Open {
				t.Fatalf("working + your turn + blocked is not open: %+v", got)
			}
		})
	}
}

// A list row holds whole seconds, so the 30 minute edge is in whole seconds too.
func TestEndedEdgeIsInWholeSeconds(t *testing.T) {
	s := claude("a", "", 30*time.Minute)
	in := Input{Now: now.Add(400 * time.Millisecond), Window: window, Sessions: []graph.Session{s}, Machine: Machine{Procs: []graph.Proc{proc(1, 1)}}}
	if c := Decide(in).Counts; c.Ended30Min != 1 {
		t.Fatalf("counts = %+v", c)
	}
}

func TestDecideNamesTheProcess(t *testing.T) {
	m := Machine{Pids: []graph.PidFile{file(7, 70, "a", "idle")}, Procs: []graph.Proc{proc(7, 70)}}
	r := decide(m, claude("a", "waiting", time.Minute))
	a := r.Of("anthropic", "a")
	if !a.Open || a.Estimated || a.PID != 7 || a.State != StateYourTurn {
		t.Fatalf("agent = %+v", a)
	}
}

// A status the process file itself carries: "shell" is a command that still runs,
// "waiting" with a reason is a prompt only the person can answer.
func TestDecideReadsTheStatusOfTheFile(t *testing.T) {
	wait := file(8, 80, "b", "waiting")
	wait.WaitingFor = "permission prompt"
	m := Machine{Pids: []graph.PidFile{file(7, 70, "a", "shell"), wait}, Procs: []graph.Proc{proc(7, 70), proc(8, 80)}}
	r := decide(m, claude("a", "waiting", time.Minute), claude("b", "coding", time.Minute))
	if r.Of("anthropic", "a").State != StateWorking || r.Of("anthropic", "b").State != StateBlocked {
		t.Fatalf("a = %+v, b = %+v", r.Of("anthropic", "a"), r.Of("anthropic", "b"))
	}
}

// Closed is only said of a session BurnMon can know about: with the process files
// gone, an item of the agent view about a silent session stays.
func TestClosed(t *testing.T) {
	known := decide(Machine{Pids: []graph.PidFile{file(7, 70, "a", "idle")}, Procs: []graph.Proc{proc(7, 70)}}, claude("a", "waiting", time.Minute), claude("x", "waiting", time.Minute))
	unknown := decide(Machine{PidErr: errors.New("no")}, claude("a", "waiting", time.Minute))
	for _, c := range []struct {
		r    Result
		id   string
		want bool
	}{
		{known, "session:anthropic:a", false}, {known, "session:anthropic:x", true}, {known, "session:anthropic:never-seen", true},
		{known, "canclose:session:anthropic:x", true}, {known, "gate:f1:G4", false}, {known, "agentview:bg1", false},
		{unknown, "session:anthropic:never-seen", false}, {unknown, "session:anthropic:a", false},
	} {
		if got := c.r.Closed(c.id); got != c.want {
			t.Errorf("Closed(%s) = %v, want %v", c.id, got, c.want)
		}
	}
}
