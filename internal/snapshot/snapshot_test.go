package snapshot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/graph"
	"burnmon/internal/live"
	"burnmon/internal/meter"
	"burnmon/internal/sysmon"
	"burnmon/internal/waits"
)

var t0 = time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC)

func liveFixture() live.Snapshot {
	return live.Snapshot{
		Sessions: []*live.Session{
			{
				Vendor: "anthropic", SessionID: "s-parent", Agent: "claude-code", Model: "claude-opus",
				Project: `C:\ZND\50_projects\burnmon`, Tokens: 1200, Cost: 2.5,
				LastTurn: t0.Add(-20 * time.Second).Format(time.RFC3339),
				Stage:    "coding", StageSince: t0.Add(-30 * time.Second).Format(time.RFC3339),
				Subagents: []*live.Session{
					{
						Vendor: "anthropic", SessionID: "s-sub", Agent: "claude-code", Tokens: 300, Cost: 0.5,
						LastTurn: t0.Add(-5 * time.Second).Format(time.RFC3339),
						Stage:    "waiting", StageSince: t0.Add(-90 * time.Second).Format(time.RFC3339),
					},
				},
			},
		},
		Chart: []live.Bucket{
			{At: t0.Add(-10 * time.Minute).Format(time.RFC3339), Cost: 0.5, CostBySession: map[string]float64{"s-sub": 0.5}, BySession: map[string]live.ClassCounts{"s-sub": {Fresh: 300}}},
			{At: t0.Add(-2 * time.Minute).Format(time.RFC3339), Cost: 1,
				BySession: map[string]live.ClassCounts{"s-parent": {Fresh: 100, Output: 50, CacheRead: 400, CacheWrite: 50}}, CostBySession: map[string]float64{"s-parent": 1}},
		},
	}
}

func itemsFixture() []waits.Item {
	return []waits.Item{
		{Kind: waits.KindSprint, ID: "sprint:example__s__1", Title: "sprint-example", Project: "example", Detail: "2 tasks parked",
			Since: t0.Add(-10 * time.Minute).Format(time.RFC3339), AgeSeconds: 600, SpecPath: `C:\example\specs\a.md`, Source: "foreman",
			Parked: []waits.Parked{{N: 1, Title: "one", Reason: "needs a decision"}, {N: 3, Title: "three"}}},
		{Kind: waits.KindFinished, ID: "sprint:example__d__1", Title: "done-example", Detail: "test pass, verify pass",
			Since: t0.Add(-5 * time.Hour).Format(time.RFC3339), AgeSeconds: 18000, Source: "foreman"},
	}
}

func buildFixture() Snapshot {
	return Build(Input{
		Now:          t0,
		TickSeconds:  5,
		FXUSDEUR:     0.5,
		Live:         liveFixture(),
		Sources:      []Source{{Name: "store", OK: true, ReadAt: t0.Format(time.RFC3339)}, {Name: "sysmon", OK: false, ReadAt: t0.Format(time.RFC3339), Error: "boom"}},
		Processes:    []sysmon.ProcessGroupSample{{Ts: t0.Add(-2 * time.Second), Harness: sysmon.HarnessClaude, CPUPct: 12.5, MemMB: 300, IOBps: 10}},
		WaitItems:    itemsFixture()[:1],
		OutcomeItems: itemsFixture()[1:],
	})
}

func TestBuildHeader(t *testing.T) {
	s := buildFixture()
	if s.SchemaVersion != SchemaVersion || s.TickSeconds != 5 || s.WrittenAt != t0.Format(time.RFC3339) {
		t.Fatalf("header wrong: %+v", s)
	}
	if len(s.Sources) != 2 || s.Sources[1].Error != "boom" || s.Sources[1].OK {
		t.Fatalf("sources not carried through: %+v", s.Sources)
	}
}

func TestBuildFlattensSessionsWithParentAndAge(t *testing.T) {
	s := buildFixture()
	if len(s.Sessions) != 2 {
		t.Fatalf("want parent and subagent, got %d", len(s.Sessions))
	}
	p, sub := s.Sessions[0], s.Sessions[1]
	if p.ID != "s-parent" || p.ParentID != "" || p.State != "coding" || p.Tokens != 1200 {
		t.Fatalf("parent wrong: %+v", p)
	}
	if sub.ParentID != "s-parent" {
		t.Fatalf("subagent should name its parent: %+v", sub)
	}
	if p.LastActivity != t0.Add(-20*time.Second).Format(time.RFC3339) || p.AgeSeconds != 20 || p.Source != "store" {
		t.Fatalf("activity, age or source wrong: %+v", p)
	}
}

func TestBuildCostCarriesPlainLabel(t *testing.T) {
	p := buildFixture().Sessions[0]
	if p.Cost.Label != CostLabel || CostLabel != "API price equivalent" {
		t.Fatalf("label wrong: %q", p.Cost.Label)
	}
	if p.Cost.USD != 2.5 || p.Cost.EUR != 1.25 {
		t.Fatalf("cost wrong: %+v", p.Cost)
	}
}

func TestBuildWaitsOnYouOnlyForWaitingSessions(t *testing.T) {
	s := buildFixture()
	if len(s.WaitsOnYou) != 1 {
		t.Fatalf("want one wait, got %+v", s.WaitsOnYou)
	}
	w := s.WaitsOnYou[0]
	if w.SessionID != "s-sub" || w.WaitingSeconds != 90 || w.Source != "store" {
		t.Fatalf("wait wrong: %+v", w)
	}
}

func TestBuildBurnCountsOnlyLastFiveMinutes(t *testing.T) {
	b := buildFixture().Burn
	if b.TokensLast5Min != 600 || b.TokensPerMinute != 120 {
		t.Fatalf("burn tokens wrong: %+v", b)
	}
	if b.Cost.Label != CostLabel || b.Cost.USD != 1 || b.Source != "store" {
		t.Fatalf("burn cost wrong: %+v", b)
	}
}

func TestBuildProcessesCarryAge(t *testing.T) {
	ps := buildFixture().Processes
	if len(ps) != 1 || ps[0].Harness != "claude" || ps[0].CPUPct != 12.5 || ps[0].AgeSeconds != 2 || ps[0].Source != "sysmon" {
		t.Fatalf("processes wrong: %+v", ps)
	}
}

func TestEmptyListsEncodeAsArraysNotNull(t *testing.T) {
	s := Build(Input{Now: t0, TickSeconds: 5})
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"sources", "sessions", "processes", "waits_on_you", "nodes", "edges", "wait_items", "outcome_items", "agent_sessions"} {
		if string(m[k]) != "[]" {
			t.Fatalf("%s should be [], got %s", k, m[k])
		}
	}
}

// Run U: the one sessions list and the two session counts are always written
// (arrays and objects, never null). The Recent unattended runs list and its
// look-back are gone from the file: BurnMon reads old runs from the store.
func TestSessionsListAlwaysPresent(t *testing.T) {
	b, err := json.Marshal(Build(Input{Now: t0, TickSeconds: 5}))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if got := string(m["sessions_list"]); got != "[]" {
		t.Fatalf("sessions_list = %s, want []", got)
	}
	if _, ok := m["session_counts"]; !ok {
		t.Fatal("session_counts missing")
	}
	for _, gone := range []string{"recent_unattended", "recent_unattended_hours"} {
		if _, ok := m[gone]; ok {
			t.Errorf("%s is still written", gone)
		}
	}
	s := Build(Input{Now: t0, TickSeconds: 5,
		SessionsList: []live.ListRow{{Vendor: "anthropic", SessionID: "x", Project: "p", Model: "m", Kind: "unattended",
			State: "ended", LastTurn: "e", Turns: 2, Tokens: 3, CostUSD: 0.5, Subagents: 1}},
		SessionCounts: live.Counts{Running: 2, Open: 1}})
	b, _ = json.Marshal(s)
	var l struct {
		R []map[string]any `json:"sessions_list"`
		C map[string]int   `json:"session_counts"`
	}
	if err := json.Unmarshal(b, &l); err != nil || len(l.R) != 1 {
		t.Fatalf("list not written: %s", b)
	}
	for _, k := range []string{"vendor", "session_id", "project", "model", "kind", "state", "last_turn", "turns", "tokens", "cost_usd", "no_price", "subagents"} {
		if _, ok := l.R[0][k]; !ok {
			t.Fatalf("key %s missing in %s", k, b)
		}
	}
	if l.C["running"] != 2 || l.C["open"] != 1 {
		t.Fatalf("counts = %v", l.C)
	}
}

// A2: an unpriced model's session carries no_price in the file.
func TestSessionNoPriceIsWritten(t *testing.T) {
	ls := liveFixture()
	ls.Sessions[0].NoPrice = true
	b, _ := json.Marshal(Build(Input{Now: t0, TickSeconds: 5, Live: ls}))
	var o struct {
		S []struct {
			ID      string `json:"id"`
			NoPrice bool   `json:"no_price"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
	var parent, sub bool
	for _, s := range o.S {
		if s.ID == "s-parent" {
			parent = s.NoPrice
		}
		if s.ID == "s-sub" {
			sub = s.NoPrice
		}
	}
	if !parent || sub {
		t.Fatalf("no_price parent %v sub %v, want true false", parent, sub)
	}
}

func TestWriteThenReadBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "snapshot.json")
	want := buildFixture()
	if err := Write(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(want)
	b, _ := json.Marshal(got)
	if string(a) != string(b) {
		t.Fatalf("read back differs:\n%s\n%s", a, b)
	}
}

func TestWriteLeavesNoTempFileAndReplacesAtomically(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snapshot.json")
	for i := 0; i < 3; i++ {
		if err := Write(path, buildFixture()); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "snapshot.json" {
		t.Fatalf("expected only snapshot.json, got %v", entries)
	}
}

func TestStaleAfterThreeTicks(t *testing.T) {
	s := Build(Input{Now: t0, TickSeconds: 5})
	if s.IsStale(t0.Add(15 * time.Second)) {
		t.Fatal("exactly three ticks old is still fresh")
	}
	if !s.IsStale(t0.Add(16 * time.Second)) {
		t.Fatal("older than three ticks must be stale")
	}
}

func TestReadMissingFileIsNotExist(t *testing.T) {
	_, err := Read(filepath.Join(t.TempDir(), "nope.json"))
	if !os.IsNotExist(err) {
		t.Fatalf("want not-exist error, got %v", err)
	}
}

func TestFixtureMatchesSchema(t *testing.T) {
	got, err := Read(filepath.Join("..", "..", "testdata", "snapshot_example.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemaVersion != SchemaVersion {
		t.Fatalf("fixture schema_version %d, code %d", got.SchemaVersion, SchemaVersion)
	}
	if len(got.Sessions) == 0 || len(got.Processes) == 0 || len(got.WaitsOnYou) == 0 || len(got.Sources) == 0 {
		t.Fatalf("fixture should exercise every list: %+v", got)
	}
	if len(got.Nodes) == 0 || len(got.Edges) == 0 {
		t.Fatalf("fixture should carry the R6 graph: %d nodes, %d edges", len(got.Nodes), len(got.Edges))
	}
	ids := map[string]bool{}
	for _, n := range got.Nodes {
		ids[n.ID] = true
	}
	for _, e := range got.Edges {
		if !ids[e.From] || !ids[e.To] || e.Basis == "" || e.Source == "" {
			t.Fatalf("fixture edge %+v points outside the graph or lacks basis or source", e)
		}
	}
	if got.Sessions[0].Cost.Label != CostLabel {
		t.Fatalf("fixture cost label wrong: %q", got.Sessions[0].Cost.Label)
	}
}

// R6: the graph goes into the snapshot as nodes[] and edges[], unchanged.
func TestBuildCarriesGraph(t *testing.T) {
	g := graph.Graph{
		Nodes: []graph.Node{{ID: "device:local", Kind: "device", Label: "This PC", Source: "sysmon"}, {ID: "harness:claude", Kind: "harness", Label: "Claude Code", Source: "sysmon"}},
		Edges: []graph.Edge{{From: "harness:claude", To: "device:local", Kind: "runs_on", Basis: "vendor", Source: "store", FirstSeen: "x", LastSeen: "y"}},
	}
	s := Build(Input{Now: t0, TickSeconds: 5, Graph: g})
	if len(s.Nodes) != 2 || len(s.Edges) != 1 || s.Edges[0].Kind != "runs_on" {
		t.Fatalf("graph not carried: %+v %+v", s.Nodes, s.Edges)
	}
	if s.SchemaVersion != 1 {
		t.Fatalf("the graph is additive; schema_version must stay 1, got %d", s.SchemaVersion)
	}
}

func TestBuildCarriesItems(t *testing.T) {
	it := itemsFixture()
	s := Build(Input{Now: t0, TickSeconds: 5, WaitItems: it[:1], OutcomeItems: it[1:]})
	if len(s.WaitItems) != 1 || len(s.OutcomeItems) != 1 {
		t.Fatalf("items not carried: %+v %+v", s.WaitItems, s.OutcomeItems)
	}
	a, _ := json.Marshal(it[0])
	b, _ := json.Marshal(s.WaitItems[0])
	if string(a) != string(b) || len(s.WaitItems[0].Parked) != 2 {
		t.Fatalf("wait item changed:\n%s\n%s", a, b)
	}
	if s.OutcomeItems[0].ID != "sprint:example__d__1" {
		t.Fatalf("outcome wrong: %+v", s.OutcomeItems[0])
	}
	if s.SchemaVersion != 1 {
		t.Fatalf("items are additive; schema_version must stay 1, got %d", s.SchemaVersion)
	}
}

func TestFixtureHasItemsOfEveryKind(t *testing.T) {
	got, err := Read(filepath.Join("..", "..", "testdata", "snapshot_example.json"))
	if err != nil {
		t.Fatal(err)
	}
	written, _ := time.Parse(time.RFC3339, got.WrittenAt)
	check := func(name string, items []waits.Item, kinds []string, newestFirst bool) {
		seen := map[string]bool{}
		var prevAge int64 = -1
		prevID := ""
		for _, it := range items {
			seen[it.Kind] = true
			if it.Kind == "" || it.ID == "" || it.Title == "" || it.Since == "" || it.Source == "" {
				t.Fatalf("%s item lacks a required field: %+v", name, it)
			}
			since, err := time.Parse(time.RFC3339, it.Since)
			if err != nil {
				t.Fatalf("%s item since: %v", name, err)
			}
			if it.AgeSeconds != int64(written.Sub(since)/time.Second) {
				t.Fatalf("%s item %s age %d does not match written_at minus since", name, it.ID, it.AgeSeconds)
			}
			if newestFirst && (it.AgeSeconds < prevAge || (it.AgeSeconds == prevAge && it.ID < prevID)) {
				t.Fatalf("%s not sorted newest first at %s", name, it.ID)
			}
			prevAge, prevID = it.AgeSeconds, it.ID
			for _, s := range []string{it.Title, it.Detail, it.SpecPath, it.ResultPath, it.ID} {
				for _, bad := range []string{"ZND", "10_holding", "Valona"} {
					if strings.Contains(s, bad) {
						t.Fatalf("%s item %s holds %q", name, it.ID, bad)
					}
				}
			}
		}
		for _, k := range kinds {
			if !seen[k] {
				t.Fatalf("%s lacks kind %s", name, k)
			}
		}
	}
	check("wait_items", got.WaitItems, []string{"gate", "sprint", "failed_check", "question", "prompt", "session", "your_turn", "close_out", "can_close"}, false)
	check("outcome_items", got.OutcomeItems, []string{"finished", "failed_check"}, true)
}

// B6: every wait item has a group and holds, wait_counts is the one count of
// the list, and the list is in ranking order (Blocked, Your turn, Done; inside
// Blocked the item that holds most first, then the oldest; ties by id).
func TestFixtureWaitItemsGroupedCountedAndRanked(t *testing.T) {
	got, err := Read(filepath.Join("..", "..", "testdata", "snapshot_example.json"))
	if err != nil {
		t.Fatal(err)
	}
	tier := map[string]int{waits.GroupBlocked: 0, waits.GroupYourTurn: 1, waits.GroupDone: 2}
	for i, it := range got.WaitItems {
		if _, ok := tier[it.Group]; !ok {
			t.Fatalf("item %s has group %q", it.ID, it.Group)
		}
		if it.Holds < 1 {
			t.Fatalf("item %s holds %d", it.ID, it.Holds)
		}
		if i == 0 {
			continue
		}
		p := got.WaitItems[i-1]
		switch {
		case tier[p.Group] != tier[it.Group]:
			if tier[p.Group] > tier[it.Group] {
				t.Fatalf("%s (%s) is listed before %s (%s)", p.ID, p.Group, it.ID, it.Group)
			}
		case it.Group == waits.GroupBlocked && p.Holds != it.Holds:
			if p.Holds < it.Holds {
				t.Fatalf("%s holds %d, listed before %s which holds %d", p.ID, p.Holds, it.ID, it.Holds)
			}
		case p.AgeSeconds != it.AgeSeconds:
			if p.AgeSeconds < it.AgeSeconds {
				t.Fatalf("%s is older-first violated against %s", p.ID, it.ID)
			}
		case p.ID > it.ID:
			t.Fatalf("tie not by id: %s before %s", p.ID, it.ID)
		}
	}
	if got.WaitCounts != waits.CountOf(got.WaitItems) {
		t.Fatalf("wait_counts %+v, list counts %+v", got.WaitCounts, waits.CountOf(got.WaitItems))
	}
	if got.WaitCounts.Blocked == 0 || got.WaitCounts.YourTurn == 0 || got.WaitCounts.Done == 0 {
		t.Fatalf("fixture should exercise all three groups: %+v", got.WaitCounts)
	}
}

func TestWaitCountsAlwaysPresent(t *testing.T) {
	b, err := json.Marshal(Build(Input{Now: t0, TickSeconds: 5}))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if string(m["wait_counts"]) != `{"blocked":0,"your_turn":0,"done":0}` {
		t.Fatalf("wait_counts = %s", m["wait_counts"])
	}
	items := []waits.Item{{ID: "a", Group: waits.GroupBlocked}, {ID: "b", Group: waits.GroupBlocked}, {ID: "c", Group: waits.GroupYourTurn}, {ID: "d", Group: waits.GroupDone}}
	if got := Build(Input{Now: t0, TickSeconds: 5, WaitItems: items}).WaitCounts; got != (waits.Counts{Blocked: 2, YourTurn: 1, Done: 1}) {
		t.Fatalf("wait_counts = %+v", got)
	}
}

func TestBuildCarriesAgentSessions(t *testing.T) {
	in := []AgentSession{{Kind: "background", ID: "ab12", PID: 1, StartedAt: 5}, {Kind: "interactive", SessionID: "example-parent", StartedAt: 6}}
	s := Build(Input{Now: t0, TickSeconds: 5, AgentSessions: in})
	if len(s.AgentSessions) != 2 || s.AgentSessions[0].ID != "ab12" || s.AgentSessions[1].SessionID != "example-parent" {
		t.Fatalf("agent sessions not carried: %+v", s.AgentSessions)
	}
	if s.SchemaVersion != 1 {
		t.Fatalf("agent_sessions is additive; schema_version must stay 1, got %d", s.SchemaVersion)
	}
}

func TestFixtureHasAgentSessions(t *testing.T) {
	got, err := Read(filepath.Join("..", "..", "testdata", "snapshot_example.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.AgentSessions) != 3 {
		t.Fatalf("agent_sessions = %+v", got.AgentSessions)
	}
	a, b, c := got.AgentSessions[0], got.AgentSessions[1], got.AgentSessions[2]
	if a.Kind != "background" || a.ID != "ab12" || a.SessionID != "" {
		t.Errorf("first entry: %+v", a)
	}
	if b.Kind != "background" || b.ID != "cd34" || b.SessionID != "example-sub" {
		t.Errorf("second entry: %+v", b)
	}
	if c.Kind != "interactive" || c.ID != "" || c.SessionID != "example-parent" {
		t.Errorf("third entry: %+v", c)
	}
	waitIDs := map[string]bool{}
	for _, it := range got.WaitItems {
		waitIDs[it.ID] = true
	}
	for _, e := range got.AgentSessions {
		if e.Kind == "background" && e.Status == "waiting" {
			id := "agentview:" + e.ID
			if e.SessionID != "" {
				id = "session:anthropic:" + e.SessionID
			}
			if !waitIDs[id] {
				t.Errorf("waiting agent session %s has no wait item %s", e.ID, id)
			}
		}
	}
	for _, g := range []string{"gate:example__flow__1:G4", "gate:example__flow__2:G2"} {
		if !waitIDs[g] {
			t.Errorf("wait_items lacks %s", g)
		}
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "snapshot_example.json"))
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatal(err)
	}
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(top["agent_sessions"], &entries); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, bad := e["cwd"]; bad {
			t.Errorf("agent_sessions entry carries cwd: %v", e)
		}
		if _, bad := e["name"]; bad {
			t.Errorf("agent_sessions entry carries name: %v", e)
		}
		for k, v := range e {
			for _, bad := range []string{"ZND", "10_holding", "Valona"} {
				if strings.Contains(string(v), bad) {
					t.Errorf("agent_sessions %s holds %q", k, bad)
				}
			}
		}
	}
}

// config_path is additive on agent_view: it survives a round trip and is left
// out when empty.
func TestAgentViewConfigPathRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.json")
	want := AgentViewStatus{State: AgentViewOff, ConfigPath: `C:\cfg\burnmon.json`}
	if err := Write(path, Build(Input{Now: t0, TickSeconds: 5, AgentView: &want})); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"config_path": "C:\\cfg\\burnmon.json"`) && !strings.Contains(string(b), `"config_path":"C:\\cfg\\burnmon.json"`) {
		t.Errorf("file has no config_path: %s", b)
	}
	var got Snapshot
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.AgentView == nil || *got.AgentView != want {
		t.Errorf("round trip: %+v, want %+v", got.AgentView, want)
	}
	empty, _ := json.Marshal(AgentViewStatus{State: AgentViewOn})
	if strings.Contains(string(empty), "config_path") {
		t.Errorf("empty config_path written: %s", empty)
	}
}

// B8: agent_view is additive. It survives a write and read when set, is left
// out when not, and a snapshot written before it existed still reads.
func TestAgentViewStatusRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.json")
	want := AgentViewStatus{State: AgentViewRefused, Reason: "claude is a .ps1 shim; agent_view needs claude.exe"}
	if err := Write(path, Build(Input{Now: t0, TickSeconds: 5, AgentView: &want})); err != nil {
		t.Fatal(err)
	}
	// The file's own keys, not the Go struct: agent_view.state and .reason.
	raw := func() (map[string]string, bool) {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		v, ok := m["agent_view"]
		var av map[string]string
		if ok {
			if err := json.Unmarshal(v, &av); err != nil {
				t.Fatal(err)
			}
		}
		return av, ok
	}
	if av, ok := raw(); !ok || len(av) != 2 || av["state"] != "refused" || av["reason"] != want.Reason {
		t.Fatalf("agent_view written as %v (present %v)", av, ok)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.AgentView == nil || *got.AgentView != want || got.SchemaVersion != 1 {
		t.Fatalf("read back agent_view %+v, schema_version %d", got.AgentView, got.SchemaVersion)
	}

	if err := Write(path, Build(Input{Now: t0, TickSeconds: 5})); err != nil {
		t.Fatal(err)
	}
	if av, ok := raw(); ok {
		t.Fatalf("agent_view written without a status: %v", av)
	}
	if got, err = Read(path); err != nil || got.AgentView != nil {
		t.Fatalf("read back without a status: %+v, %v", got.AgentView, err)
	}

	old, err := Read(filepath.Join("..", "..", "testdata", "snapshot_example.json"))
	if err != nil || old.AgentView != nil {
		t.Fatalf("older fixture: agent_view %+v, %v", old.AgentView, err)
	}
	if r := Load(filepath.Join("..", "..", "testdata", "snapshot_example.json"), time.Now()); r.Status == StatusUnreadable || r.Status == StatusUnsupported {
		t.Fatalf("older fixture no longer loads: %+v", r)
	}
}

// snapshot_has_next_move: a written snapshot holds next_move equal to the
// function result, and null when nothing waits.
func TestSnapshotHasNextMove(t *testing.T) {
	items := []waits.Item{
		{Kind: waits.KindYourTurn, ID: "session:example:y", Group: waits.GroupYourTurn, AgeSeconds: 900},
		{Kind: waits.KindGate, ID: "gate:example:spec", Group: waits.GroupBlocked, AgeSeconds: 10},
	}
	s := Build(Input{Now: t0, TickSeconds: 5, WaitItems: items})
	want := waits.NextMove(items)
	if s.NextMove == nil || want == nil || *s.NextMove != *want || *s.NextMove != "gate:example:spec" {
		t.Fatalf("next_move = %v, want %v", s.NextMove, want)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if string(out["next_move"]) != `"gate:example:spec"` {
		t.Fatalf("next_move in file = %s", out["next_move"])
	}
	empty, _ := json.Marshal(Build(Input{Now: t0, TickSeconds: 5}))
	var eo map[string]json.RawMessage
	_ = json.Unmarshal(empty, &eo)
	if v, ok := eo["next_move"]; !ok || string(v) != "null" {
		t.Fatalf("empty next_move = %s (present %v), want null", v, ok)
	}
}

// meter: Build carries the meter block into the file when the caller read one,
// and leaves the key out when it did not, so a file of a user without the
// meter is byte for byte what it was.
func TestBuildMeterBlockOptional(t *testing.T) {
	blk := &meter.Block{Files: 1, FiveHour: &meter.Limit{Pct: 49, ResetsAt: 1796900000, WrittenAt: "2026-10-23T09:55:00Z"},
		Sessions: []meter.SessionFill{{SessionID: "s", Project: "p", ContextPct: 42, WrittenAt: "2026-10-23T09:55:00Z"}}}
	with := Build(Input{Now: t0, TickSeconds: 5, Live: liveFixture(), Meter: blk})
	if with.Meter == nil || with.Meter.FiveHour.Pct != 49 {
		t.Fatalf("meter = %+v", with.Meter)
	}
	b, _ := json.Marshal(with)
	if !strings.Contains(string(b), `"meter":{"files":1`) {
		t.Fatalf("file has no meter key: %s", b)
	}
	without, _ := json.Marshal(Build(Input{Now: t0, TickSeconds: 5, Live: liveFixture()}))
	if strings.Contains(string(without), `"meter"`) {
		t.Fatal("a file with no meter block has a meter key")
	}
}
