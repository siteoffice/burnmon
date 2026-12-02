package live

import (
	"math"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/graph"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

func listEvent(sess, entry, model string, at time.Time, parent string) schema.Event {
	e := headlessEvent(sess, at, parent)
	e.Entrypoint, e.Model = entry, model
	return e
}

// buildList runs the steps the snapshot writer runs, with the stage set by hand
// so a test does not depend on tool calls.
func buildList(t *testing.T, events []schema.Event, stages map[string]string, now time.Time) ([]ListRow, Snapshot, *store.Store) {
	t.Helper()
	st := recentStore(t, events)
	cfg := testConfig()
	snap := BuildSnapshot(events, cfg, now)
	if err := ApplySessionTotals(snap.Sessions, st, cfg); err != nil {
		t.Fatal(err)
	}
	for _, s := range snap.Sessions {
		if v, ok := stages[s.SessionID]; ok {
			s.Stage = v
		}
	}
	rows, err := BuildSessionsList(events, snap, st, cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	return rows, snap, st
}

// D-S2: every session with a turn in the last 30 minutes, running first, then
// idle, then ended, each newest first.
func TestSessionsListOrder(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	m := "claude-sonnet-5"
	events := []schema.Event{
		listEvent("end-old", "cli", m, now.Add(-25*time.Minute), ""),
		listEvent("end-new", "cli", m, now.Add(-15*time.Minute), ""),
		listEvent("idle-old", "cli", m, now.Add(-5*time.Minute), ""),
		listEvent("idle-new", "cli", m, now.Add(-2*time.Minute), ""),
		listEvent("run-old", "cli", m, now.Add(-90*time.Second), ""),
		listEvent("run-new", "cli", m, now.Add(-10*time.Second), ""),
		listEvent("headless-done", "sdk-cli", m, now.Add(-3*time.Minute), ""),
		listEvent("too-old", "cli", m, now.Add(-45*time.Minute), ""),
	}
	stages := map[string]string{"idle-old": "waiting", "idle-new": "waiting", "run-old": "coding", "run-new": "reading", "headless-done": "dormant"}
	rows, _, _ := buildList(t, events, stages, now)
	var ids, states []string
	for _, r := range rows {
		ids = append(ids, r.SessionID)
		states = append(states, r.State)
	}
	wantIDs := []string{"run-new", "run-old", "idle-new", "idle-old", "headless-done", "end-new", "end-old"}
	wantStates := []string{"running", "running", "idle", "idle", "ended", "ended", "ended"}
	if len(ids) != len(wantIDs) {
		t.Fatalf("rows %v, want %v", ids, wantIDs)
	}
	for i := range wantIDs {
		if ids[i] != wantIDs[i] || states[i] != wantStates[i] {
			t.Fatalf("rows %v states %v, want %v %v", ids, states, wantIDs, wantStates)
		}
	}
	for _, r := range rows {
		want := "interactive"
		if r.SessionID == "headless-done" {
			want = "unattended"
		}
		if r.Kind != want {
			t.Errorf("%s kind %q, want %q", r.SessionID, r.Kind, want)
		}
		if r.Project != "burnmon" || r.Model != m || r.Turns != 1 || r.Tokens != 150 || r.NoPrice || r.CostUSD <= 0 {
			t.Errorf("row fields: %+v", r)
		}
	}
}

// D-P2: running counts sessions with a turn inside the running window, open
// counts every session that is not ended. One function feeds the header and the
// Agents map.
func TestSessionCounts(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	m := "claude-sonnet-5"
	events := []schema.Event{
		listEvent("working", "cli", m, now.Add(-20*time.Second), ""),
		listEvent("waiting", "cli", m, now.Add(-2*time.Minute), ""),
		listEvent("headless-done", "sdk-cli", m, now.Add(-3*time.Minute), ""),
		listEvent("long-ago", "cli", m, now.Add(-20*time.Minute), ""),
	}
	rows, _, _ := buildList(t, events, map[string]string{"working": "coding", "waiting": "waiting", "headless-done": "dormant"}, now)
	got := CountSessions(rows, now, testConfig().RunningWindowSeconds())
	// Inside the running window and not ended: working and waiting. The headless run that
	// just ended is not running (RP.3 Q17), so running never exceeds open (2 and 2).
	if got.Running != 2 || got.Open != 2 {
		t.Fatalf("counts %+v, want running 2 open 2", got)
	}
	if c := CountSessions(nil, now, 600); c.Running != 0 || c.Open != 0 {
		t.Fatalf("empty list counts %+v", c)
	}
}

// A3: a run with a subagent has one row, and the row includes the subagent. It
// agrees with the BurnMon Unattended runs row of the same run.
func TestSessionsListRowAgreesWithRunRow(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	m := "claude-sonnet-5"
	at := now.Add(-20 * time.Minute)
	solo := listEvent("solo", "sdk-cli", m, at.Add(time.Minute), "")
	parent := listEvent("parent", "sdk-cli", m, at, "")
	child := listEvent("agent-1", "sdk-cli", m, at.Add(-time.Minute), "parent")
	rows, _, st := buildList(t, []schema.Event{solo, parent, child}, nil, now)
	if len(rows) != 2 {
		t.Fatalf("want 2 rows (solo, parent), got %+v", rows)
	}
	var p, s ListRow
	for _, r := range rows {
		if r.SessionID == "parent" {
			p = r
		} else if r.SessionID == "solo" {
			s = r
		}
	}
	if p.Turns != 2 || p.Tokens != 300 || p.Subagents != 1 || s.Subagents != 0 || s.Tokens != 150 {
		t.Fatalf("parent row must carry its subagent: parent %+v solo %+v", p, s)
	}
	// The same run in BurnMon's list (a later "now", so the run is past the window).
	runs, err := BuildRecentUnattended(st, testConfig(), now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, r := range runs {
		if r.SessionID == "parent" {
			seen = true
			if math.Abs(r.CostUSD-p.CostUSD) > 1e-12 || r.Tokens != p.Tokens || r.Turns != p.Turns {
				t.Fatalf("run row %+v differs from list row %+v", r, p)
			}
		}
	}
	if !seen {
		t.Fatal("the run row of the parent is missing")
	}
	if p.CostUSD <= s.CostUSD {
		t.Fatalf("parent cost %v must be above the solo cost %v", p.CostUSD, s.CostUSD)
	}
}

// A2: a model with no rate reads no price: the snapshot session and the list row
// both carry the flag, with a cost of zero.
func TestUnpricedModelIsNoPrice(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	events := []schema.Event{
		listEvent("mystery", "cli", "claude-haiku-9-9", now.Add(-20*time.Second), ""),
		listEvent("known", "cli", "claude-sonnet-5", now.Add(-20*time.Second), ""),
	}
	rows, snap, _ := buildList(t, events, nil, now)
	for _, s := range snap.Sessions {
		if s.SessionID == "mystery" && !s.NoPrice {
			t.Errorf("live session of an unpriced model has no_price false: %+v", s)
		}
		if s.SessionID == "known" && s.NoPrice {
			t.Errorf("live session of a priced model has no_price true")
		}
	}
	for _, r := range rows {
		if r.SessionID == "mystery" && (!r.NoPrice || r.CostUSD != 0) {
			t.Errorf("list row of an unpriced model: %+v", r)
		}
		if r.SessionID == "known" && (r.NoPrice || r.CostUSD <= 0) {
			t.Errorf("list row of a priced model: %+v", r)
		}
	}
}

// C2: the last turn decides unattended. A session that began as `claude -p` and
// was then resumed by a person is the person's: it waits, and it is not unattended.
func TestLastTurnDecidesUnattended(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	events := []schema.Event{
		{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "mixed", RequestID: "a", Model: "claude-sonnet-5",
			At: now.Add(-200 * time.Second), Input: 100, Output: 10, Entrypoint: "sdk-cli"},
		{Vendor: "anthropic", Agent: "claude-code", Surface: "cli", SessionID: "mixed", RequestID: "b", Model: "claude-sonnet-5",
			At: now.Add(-100 * time.Second), Input: 100, Output: 10, Entrypoint: "cli"},
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()
	snap := BuildSnapshot(events, cfg, now)
	if err := ApplySessionTotals(snap.Sessions, st, cfg); err != nil {
		t.Fatal(err)
	}
	if err := ApplyStages(snap.Sessions, st, now); err != nil {
		t.Fatal(err)
	}
	s := snap.Sessions[0]
	if s.Unattended || s.Stage != "waiting" {
		t.Fatalf("mixed session: unattended %v stage %q, want false and waiting", s.Unattended, s.Stage)
	}
	last, _ := time.Parse(time.RFC3339, s.LastTurn)
	g := graph.Build(graph.Input{Now: now, Sessions: []graph.Session{{Vendor: s.Vendor, Agent: s.Agent,
		ID: s.SessionID, State: s.Stage, LastActivity: last, AskOpen: s.AskOpen, Unattended: s.Unattended}}})
	var wait string
	for _, n := range g.Nodes {
		if n.ID == "session:anthropic:mixed" {
			wait = n.Attrs["wait"]
		}
	}
	if wait != graph.WaitYourTurn {
		t.Fatalf("graph wait = %q, want %q", wait, graph.WaitYourTurn)
	}
}

// Blind check F1: an interactive session whose newest turn ended on an open ask
// tool still waits on the person after the running window. It reads idle, not
// ended, and counts as open. A session with no open ask stays ended.
func TestSessionsListKeepsOpenAskAfterWindow(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	m := "claude-sonnet-5"
	asking := listEvent("asking", "cli", m, now.Add(-15*time.Minute), "")
	quiet := listEvent("quiet", "cli", m, now.Add(-15*time.Minute), "")
	answered := listEvent("answered", "cli", m, now.Add(-15*time.Minute), "")
	headless := listEvent("headless", "sdk-cli", m, now.Add(-15*time.Minute), "")
	events := []schema.Event{asking, quiet, answered, headless}
	st := recentStore(t, events)
	done := int64(4)
	call := func(ev schema.Event, tool string, res *int64) schema.ToolCall {
		return schema.ToolCall{Vendor: ev.Vendor, Agent: ev.Agent, SessionID: ev.SessionID, CallID: "c-" + ev.SessionID,
			Turn: ev.RequestID, Tool: tool, At: ev.At, ResultBytes: res}
	}
	if err := st.UpsertToolCalls([]schema.ToolCall{
		call(asking, "AskUserQuestion", nil),
		call(answered, "AskUserQuestion", &done),
		call(headless, "AskUserQuestion", nil),
	}); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()
	snap := BuildSnapshot(events, cfg, now)
	rows, err := BuildSessionsList(events, snap, st, cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range rows {
		got[r.SessionID] = r.State
	}
	want := map[string]string{"asking": StateIdle, "quiet": StateEnded, "answered": StateEnded, "headless": StateEnded}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s state %q, want %q (all: %v)", k, got[k], w, got)
		}
	}
	if c := CountSessions(rows, now, cfg.RunningWindowSeconds()); c.Open != 1 || c.Running != 0 {
		t.Errorf("counts %+v, want open 1 running 0", c)
	}
}

// RP.3 Q17 (run U F6): the writer hands BuildSessionsList only the events of the last
// ChartWindow, but a run row counts every subagent of the run, also one whose last turn is older
// than that, so it agrees with the BurnMon run row.
func TestListRowCountsSubagentOlderThanTheWindow(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	m := "claude-sonnet-5"
	parent := listEvent("parent", "sdk-cli", m, now.Add(-20*time.Minute), "")
	child := listEvent("agent-1", "sdk-cli", m, now.Add(-40*time.Minute), "parent")
	all := []schema.Event{parent, child}
	st := recentStore(t, all)
	cfg := testConfig()
	windowed := []schema.Event{parent}
	snap := BuildSnapshot(windowed, cfg, now)
	if err := ApplySessionTotals(snap.Sessions, st, cfg); err != nil {
		t.Fatal(err)
	}
	rows, err := BuildSessionsList(windowed, snap, st, cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("want one row, got %+v", rows)
	}
	if r := rows[0]; r.Subagents != 1 || r.Turns != 2 || r.Tokens != 300 {
		t.Fatalf("the row must carry the older subagent: %+v", r)
	}
	runs, err := BuildRecentUnattended(st, cfg, now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range runs {
		if r.SessionID == "parent" && (r.Turns != rows[0].Turns || r.Tokens != rows[0].Tokens) {
			t.Fatalf("run row %+v differs from list row %+v", r, rows[0])
		}
	}
}

// RP.3 Q17 (run U F7): an ended run is not running, so running never exceeds open.
func TestRunningNeverAboveOpen(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	m := "claude-sonnet-5"
	events := []schema.Event{
		listEvent("working", "cli", m, now.Add(-20*time.Second), ""),
		listEvent("headless-done", "sdk-cli", m, now.Add(-3*time.Minute), ""),
		listEvent("headless-done-2", "sdk-cli", m, now.Add(-1*time.Minute), ""),
	}
	rows, _, _ := buildList(t, events, map[string]string{"working": "coding", "headless-done": "dormant", "headless-done-2": "dormant"}, now)
	got := CountSessions(rows, now, testConfig().RunningWindowSeconds())
	if got.Running != 1 || got.Open != 1 || got.Running > got.Open {
		t.Fatalf("counts %+v, want running 1 open 1", got)
	}
}
