package agentcount

import (
	"sort"
	"time"

	"burnmon/internal/graph"
	"burnmon/internal/live"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// Tick is one read of the sessions: the snapshot writer and "znd live" both run
// Gather, build a graph from Sessions, then run Decide. So they cannot differ.
type Tick struct {
	// Sessions is for the graph: sessions and subagents inside the running window,
	// and the sessions that were silent longer while their process still runs.
	Sessions []graph.Session
	// Rows is the sessions list: every session with a turn in the last 30 minutes.
	Rows []live.ListRow
	// Open is one row per open session, filled by Decide. Blocked first, then your
	// turn, then working, each newest first.
	Open []live.ListRow

	ended  []graph.Session // rows the graph does not draw, for the ended number
	silent []live.ListRow  // rows of open sessions without a turn in the last 30 minutes
}

// FlatSessions lists live sessions and their subagents for the graph.
func FlatSessions(ss []*live.Session) []graph.Session {
	var out []graph.Session
	var walk func(ls *live.Session, parent string)
	walk = func(ls *live.Session, parent string) {
		if parent == "" {
			parent = ls.ParentID
		}
		last, _ := time.Parse(time.RFC3339, ls.LastTurn)
		first, _ := time.Parse(time.RFC3339, ls.Start)
		out = append(out, graph.Session{Vendor: ls.Vendor, Agent: ls.Agent, ID: ls.SessionID, ParentID: parent,
			Project: ls.Project, State: ls.Stage, Tool: ls.StageTool, FirstActivity: first, LastActivity: last, AskOpen: ls.AskOpen, Unattended: ls.Unattended})
		for _, sub := range ls.Subagents {
			walk(sub, ls.SessionID)
		}
	}
	for _, ls := range ss {
		walk(ls, "")
	}
	return out
}

// Gather reads the sessions of one tick. snap was built from events and has its
// totals and stages. It gives every session its starting folder as project, in
// snap too. A failed read returns what it has with the error.
func Gather(st *store.Store, cfg *pricing.Config, now time.Time, events []schema.Event, snap *live.Snapshot, m Machine, folders *live.StartFolders) (Tick, error) {
	t := Tick{Sessions: FlatSessions(snap.Sessions)}
	inGraph := map[string]bool{}
	for _, s := range t.Sessions {
		inGraph[graph.SessionID(s.Vendor, s.ID)] = true
	}
	cwd := map[store.SessionKey]string{}
	var quiet []store.SessionKey
	for _, pf := range m.Alive() {
		k := store.SessionKey{Vendor: "anthropic", SessionID: pf.SessionID}
		if _, dup := cwd[k]; !dup && !inGraph[graph.SessionID(k.Vendor, k.SessionID)] {
			cwd[k] = pf.Cwd
			quiet = append(quiet, k)
		}
	}
	turns, err := st.LastTurns(quiet)
	if err != nil {
		return t, err
	}
	asks, err := st.LatestToolCalls(quiet)
	if err != nil {
		return t, err
	}
	for _, e := range turns {
		k := store.SessionKey{Vendor: e.Vendor, SessionID: e.SessionID}
		call, ok := asks[k]
		t.Sessions = append(t.Sessions, graph.Session{Vendor: e.Vendor, Agent: e.Agent, ID: e.SessionID, ParentID: e.ParentID,
			Project: cwd[k], LastActivity: e.At, AskOpen: ok && live.AskOpen(call, e), Unattended: e.Entrypoint == "sdk-cli"})
		inGraph[graph.SessionID(e.Vendor, e.SessionID)] = true
	}
	rows, err := live.BuildSessionsList(events, *snap, st, cfg, now, turns...)
	if err != nil {
		return t, err
	}
	err = folders.Apply(st, snap, rows, events)

	start := map[string]string{}
	var walk func(ss []*live.Session)
	walk = func(ss []*live.Session) {
		for _, s := range ss {
			start[graph.SessionID(s.Vendor, s.SessionID)] = s.Project
			walk(s.Subagents)
		}
	}
	walk(snap.Sessions)
	cutoff := now.Add(-live.ChartWindow)
	for _, r := range rows {
		id := graph.SessionID(r.Vendor, r.SessionID)
		at, _ := time.Parse(time.RFC3339, r.LastTurn)
		if start[id] == "" {
			start[id] = r.Project
		}
		if !inGraph[id] {
			t.ended = append(t.ended, graph.Session{Vendor: r.Vendor, Agent: r.Agent, ID: r.SessionID, ParentID: r.ParentID, LastActivity: at})
		}
		// The row holds whole seconds, so compare with the cut-off in whole seconds.
		if at.Before(cutoff.Truncate(time.Second)) {
			t.silent = append(t.silent, r)
		} else {
			t.Rows = append(t.Rows, r)
		}
	}
	for i := range t.Sessions {
		t.Sessions[i].StartProject = start[graph.SessionID(t.Sessions[i].Vendor, t.Sessions[i].ID)]
	}
	return t, err
}

var openOrder = map[string]int{StateBlocked: 0, StateYourTurn: 1, StateWorking: 2}

// Decide runs the count over the tick. g is the graph built from t.Sessions. It
// writes each verdict into snap and the rows, and fills t.Open.
func (t *Tick) Decide(now time.Time, window time.Duration, g graph.Graph, m Machine, snap *live.Snapshot) Result {
	r := Decide(Input{Now: now, Window: window, Sessions: append(append([]graph.Session{}, t.Sessions...), t.ended...), Graph: g, Machine: m})
	var walk func(ss []*live.Session)
	walk = func(ss []*live.Session) {
		for _, s := range ss {
			a := r.Of(s.Vendor, s.SessionID)
			s.Open, s.Active, s.Estimated, s.PID = a.Open, a.Active, a.Estimated, a.PID
			walk(s.Subagents)
		}
	}
	walk(snap.Sessions)

	t.Open = []live.ListRow{}
	listed := map[string]bool{}
	mark := func(row *live.ListRow) {
		a := r.Of(row.Vendor, row.SessionID)
		row.AgentState, row.Open, row.Estimated, row.PID = a.State, a.Open, a.Estimated, a.PID
		if row.AgentState == "" { // a subagent without a session row
			row.AgentState = StateEnded
			if a.Active {
				row.AgentState = StateWorking
			}
		}
		if a.Open {
			listed[graph.SessionID(row.Vendor, row.SessionID)] = true
			t.Open = append(t.Open, openRow(*row))
		}
	}
	for i := range t.Rows {
		mark(&t.Rows[i])
	}
	for i := range t.silent {
		mark(&t.silent[i])
	}
	// A session that was opened and has no turn yet is in no list of the store.
	for _, pf := range m.Alive() {
		id := graph.SessionID("anthropic", pf.SessionID)
		a := r.agents[id]
		if !a.Open || listed[id] {
			continue
		}
		listed[id] = true
		t.Open = append(t.Open, openRow(live.ListRow{Vendor: "anthropic", SessionID: pf.SessionID, Agent: "claude-code",
			Project: live.LastFolder(pf.Cwd), Kind: live.KindInteractive, AgentState: a.State, Open: true, PID: a.PID}))
	}
	sort.SliceStable(t.Open, func(i, j int) bool {
		a, b := t.Open[i], t.Open[j]
		if openOrder[a.AgentState] != openOrder[b.AgentState] {
			return openOrder[a.AgentState] < openOrder[b.AgentState]
		}
		if a.LastTurn != b.LastTurn {
			return a.LastTurn > b.LastTurn
		}
		return a.SessionID < b.SessionID
	})
	return r
}

// openRow gives the old state field a value that fits an open session: a row older
// than the running window reads "ended" there.
func openRow(r live.ListRow) live.ListRow {
	r.State = live.StateIdle
	if r.AgentState == StateWorking {
		r.State = live.StateRunning
	}
	return r
}
