package snapshotwriter_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/graph"
	"burnmon/internal/live"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/store"
	"burnmon/internal/sysmon"
)

// agentWorld is a store and the process files of a computer with these sessions:
//
//	work    open, working, started in C:\ZND and now in ai-news-radar, two active subagents
//	quiet   open, your turn, last turn 45 minutes ago
//	gone    its process ended one minute after its last turn
//	fresh   open, no turn yet
//	codex   a turn 3 minutes ago, no process file
//	old     ended 20 minutes ago
type agentWorld struct {
	st  *store.Store
	gr  *snapshotwriter.GraphReaders
	now time.Time
}

func newAgentWorld(t *testing.T) agentWorld {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	n := 0
	ev := func(vendor, agent, id, parent, project string, ago time.Duration) schema.Event {
		n++
		return schema.Event{Vendor: vendor, Agent: agent, Surface: "cli", SessionID: id, ParentID: parent, RequestID: "r" + strconv.Itoa(n),
			At: now.Add(-ago), Model: "claude-sonnet-5", Project: project, Input: 1000, Output: 100}
	}
	cl := func(id, parent, project string, ago time.Duration) schema.Event {
		return ev("anthropic", "claude-code", id, parent, project, ago)
	}
	radar := `C:\ZND\50_projects\ai-news-radar`
	codex := ev("openai", "codex", "codex", "", `C:\work\lib`, 3*time.Minute)
	codex.Model = "gpt-5.6-terra"
	if err := st.UpsertEvents([]schema.Event{
		cl("work", "", `C:\ZND`, 50*time.Minute), cl("work", "", radar, 12*time.Minute), cl("work", "", radar, 20*time.Second),
		cl("agent-1", "work", radar, 10*time.Second), cl("agent-2", "work", radar, 2*time.Minute),
		cl("quiet", "", `C:\work\quiet`, 45*time.Minute),
		cl("gone", "", `C:\work\gone`, 2*time.Minute),
		cl("old", "", `C:\work\gone`, 20*time.Minute),
		codex,
	}); err != nil {
		t.Fatal(err)
	}
	// work runs a tool now, so it is not waiting; every other last turn has no tool.
	var calls []schema.ToolCall
	events, err := st.EventsSince(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if (e.SessionID == "work" || e.ParentID == "work") && now.Sub(e.At) < 5*time.Minute {
			calls = append(calls, schema.ToolCall{Vendor: e.Vendor, SessionID: e.SessionID, Turn: e.RequestID, Tool: "Edit", At: e.At})
		}
	}
	if err := st.UpsertToolCalls(calls); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	dir := filepath.Join(home, ".claude", "sessions")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rows := []sysmon.ProcRow{{PID: 1, CreateTime: 1, Name: "explorer.exe"}}
	for i, f := range []struct{ id, status string }{{"work", "busy"}, {"quiet", "idle"}, {"fresh", "idle"}, {"leftover", "busy"}} {
		pid := int32(100 + i)
		b, _ := json.Marshal(map[string]any{"pid": pid, "sessionId": f.id, "procStart": strconv.Itoa(int(pid) * 10), "cwd": `C:\work\` + f.id, "status": f.status, "updatedAt": now.UnixMilli()})
		if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(int(pid))+".json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
		if f.id != "leftover" {
			rows = append(rows, sysmon.ProcRow{PID: pid, PPID: 1, CreateTime: int64(pid) * 10, Name: "claude.exe", Harness: sysmon.HarnessClaude})
		}
	}
	gr := snapshotwriter.NewGraphReaders(home, "")
	gr.Rows = func() ([]sysmon.ProcRow, time.Time) { return rows, now }
	gr.Listen = func() ([]graph.Listen, error) { return nil, nil }
	return agentWorld{st: st, gr: gr, now: now}
}

func (w agentWorld) snapshot(t *testing.T, change ...func(*snapshotwriter.Writer)) snapshot.Snapshot {
	t.Helper()
	wr := newWriter(w.st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, w.gr)
	wr.Now = func() time.Time { return w.now }
	for _, c := range change {
		c(wr)
	}
	return onceRead(t, wr)
}

func TestOneAgentCount(t *testing.T) {
	s := newAgentWorld(t).snapshot(t)
	c := *s.AgentCounts
	if c.Open != 4 || c.Working != 1 || c.YourTurn != 3 || c.Blocked != 0 || c.Ended30Min != 2 || c.Subagents != 2 || c.Estimated != 1 {
		t.Fatalf("agent_counts = %+v", c)
	}
	open := map[string]live.ListRow{}
	for _, r := range s.OpenSessions {
		open[r.SessionID] = r
	}
	if len(s.OpenSessions) != c.Open || len(open) != c.Open {
		t.Fatalf("open_sessions = %+v", s.OpenSessions)
	}
	if r := open["quiet"]; r.AgentState != "your_turn" || r.PID != 101 || r.Estimated || r.Project != "quiet" || r.Turns != 1 {
		t.Errorf("quiet = %+v", r)
	}
	if r := open["fresh"]; r.AgentState != "your_turn" || r.LastTurn != "" || r.Project != "fresh" {
		t.Errorf("fresh = %+v", r)
	}
	if !open["codex"].Estimated || open["work"].Project != "ZND" || open["work"].AgentState != "working" {
		t.Errorf("codex = %+v, work = %+v", open["codex"], open["work"])
	}
	// The sessions list keeps its meaning: a turn in the last 30 minutes.
	states := map[string]string{}
	for _, r := range s.SessionsList {
		states[r.SessionID] = r.AgentState
	}
	if len(states) != 4 || states["gone"] != "ended" || states["old"] != "ended" || states["work"] != "working" || states["codex"] != "your_turn" {
		t.Errorf("sessions_list = %v", states)
	}
	for _, x := range s.Sessions {
		if x.Open != (x.ID == "work" || x.ID == "codex") || x.Active != (x.ParentID == "work") {
			t.Errorf("sessions[] %s: open %v, active %v", x.ID, x.Open, x.Active)
		}
	}
}

// Acceptance 1: a closed session waits for nobody.
func TestClosedSessionIsNoWait(t *testing.T) {
	s := newAgentWorld(t).snapshot(t)
	ids := []string{}
	for _, it := range s.WaitItems {
		ids = append(ids, it.ID)
		if it.ID == "session:anthropic:gone" {
			t.Errorf("wait_items holds the closed session: %+v", it)
		}
	}
	for _, w := range s.WaitsOnYou {
		if w.SessionID == "gone" {
			t.Errorf("waits_on_you holds the closed session: %+v", w)
		}
	}
	if s.NextMove == nil || *s.NextMove == "session:anthropic:gone" || s.WaitCounts.YourTurn != 3 || len(ids) != 3 {
		t.Errorf("next_move %v, wait_counts %+v, items %v", s.NextMove, s.WaitCounts, ids)
	}
	for _, n := range s.Nodes {
		if n.ID == "session:anthropic:gone" && n.Attrs["open"] != "false" || n.ID == "session:anthropic:quiet" && n.Attrs["open"] != "true" {
			t.Errorf("node %s: open %q", n.ID, n.Attrs["open"])
		}
	}
}

// Acceptance 9 and 10, and the ended number, over the units.
func TestUnitsAddUpToTheCount(t *testing.T) {
	s := newAgentWorld(t).snapshot(t)
	open, ended, subs := 0, 0, 0
	for _, u := range s.BurnUnits {
		open, ended, subs = open+u.OpenCount, ended+u.EndedCount, subs+u.SubagentCount
		if u.SessionCount != len(u.Sessions) {
			t.Errorf("%s: session_count %d, %d sessions", u.Project, u.SessionCount, len(u.Sessions))
		}
		for _, x := range u.Sessions {
			if (x.ID == "agent-1" || x.ID == "agent-2") && (x.ParentID != "work" || u.Project != "ZND" || x.Open || !x.Active) {
				t.Errorf("subagent %+v in %s", x, u.Project)
			}
		}
		want := map[string]string{"gone": "dormant", "quiet": "waiting", "fresh": "waiting"}[u.Project]
		if want != "" && u.State != want {
			t.Errorf("unit %s reads %q, want %q", u.Project, u.State, want)
		}
		if u.Project == "ai-news-radar" {
			t.Errorf("the unit of the later folder still exists: %+v", u)
		}
	}
	if open != s.AgentCounts.Open || ended != s.AgentCounts.Ended30Min || subs != s.AgentCounts.Subagents {
		t.Fatalf("units: %d open, %d ended, %d subagents; count %+v", open, ended, subs, *s.AgentCounts)
	}
}

// The state in burn_units follows the count: a session with a background command is
// working although its turn ended, and nothing of a closed session looks active.
func TestUnitStateFollowsTheCount(t *testing.T) {
	w := newAgentWorld(t)
	ev := func(id, parent, req string, ago time.Duration) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: id, ParentID: parent, RequestID: req,
			At: w.now.Add(-ago), Model: "claude-sonnet-5", Project: `C:\work\` + id, Input: 10, Output: 1}
	}
	if err := w.st.UpsertEvents([]schema.Event{ev("fresh", "", "f1", 3*time.Minute), ev("agent-9", "gone", "g1", 5*time.Second)}); err != nil {
		t.Fatal(err)
	}
	if err := w.st.UpsertToolCalls([]schema.ToolCall{{Vendor: "anthropic", SessionID: "agent-9", Turn: "g1", Tool: "Edit", At: w.now.Add(-5 * time.Second)}}); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(w.gr.PidDir, "102.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), `"idle"`, `"shell"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	s := w.snapshot(t)
	for _, u := range s.BurnUnits {
		if want := map[string]string{"fresh": "running", "gone": "dormant"}[u.Project]; want != "" && u.State != want {
			t.Errorf("unit %s reads %q, want %q: %+v", u.Project, u.State, want, u.Sessions)
		}
	}
	for _, x := range s.WaitsOnYou {
		if x.SessionID == "fresh" {
			t.Errorf("a working session waits on you: %+v", x)
		}
	}
	for i := 1; i < len(s.BurnUnits); i++ {
		a, b := s.BurnUnits[i-1], s.BurnUnits[i]
		if a.Tokens < b.Tokens || a.Tokens == b.Tokens && a.Project > b.Project {
			t.Errorf("units are not sorted: %s before %s", a.Project, b.Project)
		}
	}
	for _, n := range s.Nodes {
		if want := map[string]string{"session:anthropic:agent-1": "true", "session:anthropic:agent-9": "false"}[n.ID]; want != "" && n.Attrs["active"] != want {
			t.Errorf("%s: active %q, want %q", n.ID, n.Attrs["active"], want)
		}
	}
}

// A store that cannot be read does not turn the count into 0: the sessions of the last
// good tick are asked again.
func TestStoreFailureKeepsTheCount(t *testing.T) {
	w := newAgentWorld(t)
	wr := newWriter(w.st, filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, w.gr)
	wr.Now = func() time.Time { return w.now }
	before := *onceRead(t, wr).AgentCounts
	w.st.Close()
	after := onceRead(t, wr)
	if after.AgentCounts == nil || *after.AgentCounts != before {
		t.Fatalf("before %+v, after %+v", before, after.AgentCounts)
	}
}

// Acceptance 11: the project rule moves tokens between units and changes no sum.
func TestProjectRuleKeepsTheSums(t *testing.T) {
	w := newAgentWorld(t)
	s := w.snapshot(t)
	cfg := pricing.Defaults()
	events, err := w.st.EventsSince(w.now.Add(-live.ChartWindow))
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot.Build(snapshot.Input{Now: w.now, TickSeconds: 5, FXUSDEUR: cfg.FXUSDEUR, Live: live.BuildSnapshot(events, &cfg, w.now)})
	if len(before.BurnUnits) == 0 || before.BurnUnits[0].Project != "ai-news-radar" {
		t.Fatalf("the fixture does not move between projects: %+v", before.BurnUnits)
	}
	a, b := before.BurnUnitsTotal, s.BurnUnitsTotal
	if d := a.Cost.USD - b.Cost.USD; a.Tokens == 0 || a.Tokens != b.Tokens || d > 1e-9 || d < -1e-9 {
		t.Fatalf("total before %+v, after %+v", a, b)
	}
}

// Acceptance 5: an unknown file format, or a failed process walk, gives the 10 minute rule.
func TestSourceFailedFallsBack(t *testing.T) {
	w := newAgentWorld(t)
	failed := func(t *testing.T, s snapshot.Snapshot) {
		t.Helper()
		// work, gone and codex had a turn within 10 minutes.
		if c := *s.AgentCounts; c.Open != 3 || c.Estimated != 3 {
			t.Fatalf("agent_counts = %+v", c)
		}
	}
	failed(t, w.snapshot(t, func(wr *snapshotwriter.Writer) {
		wr.Procs = func() ([]sysmon.ProcessGroupSample, error) { return nil, os.ErrPermission }
	}))
	if err := os.WriteFile(filepath.Join(w.gr.PidDir, "999.json"), []byte(`{"pid":999}`), 0o644); err != nil {
		t.Fatal(err)
	}
	failed(t, w.snapshot(t))
	w.gr.PidDir = filepath.Join(w.gr.PidDir, "missing")
	failed(t, w.snapshot(t))
}
