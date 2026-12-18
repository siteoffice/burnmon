package live

import (
	"sort"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// List row states and kinds. "idle" is a session inside the running window that
// waits on a person; "ended" is silent past the window, or an unattended run
// whose last turn has ended.
const (
	StateRunning = "running"
	StateIdle    = "idle"
	StateEnded   = "ended"

	KindInteractive = "interactive"
	KindUnattended  = "unattended"
)

// ListRow is one row of the one sessions list of BurnMon Dev (the pane "Sessions
// list", snapshot field sessions_list). A subagent never has a row: its turns,
// tokens and cost are counted into its parent's row, as the BurnMon list of
// unattended runs counts them (store.UnattendedSessions).
type ListRow struct {
	Vendor    string  `json:"vendor"`
	SessionID string  `json:"session_id"`
	Agent     string  `json:"agent"`
	Project   string  `json:"project"` // last folder name of the cwd
	Model     string  `json:"model"`   // model of the last turn
	Kind      string  `json:"kind"`    // interactive or unattended
	State     string  `json:"state"`   // running, idle or ended
	LastTurn  string  `json:"last_turn"`
	Turns     int     `json:"turns"`
	Tokens    int64   `json:"tokens"`
	CostUSD   float64 `json:"cost_usd"` // the figure the run row of BurnMon shows
	NoPrice   bool    `json:"no_price"` // a model of the session has no rate
	Subagents int     `json:"subagents"`
	// CloudAge is OF28's age label of a Cowork (Cloud) session's data, empty for every other agent.
	CloudAge string `json:"cloud_age,omitempty"`
	// ParentID is set on the row of a subagent whose session has no row of its own.
	// Such a row is never part of a session count.
	ParentID string `json:"parent_id,omitempty"`
	// AgentState, Open, Estimated and PID are internal/agentcount's verdict:
	// working, your_turn, blocked or ended. State above keeps its old meaning.
	AgentState string `json:"agent_state,omitempty"`
	Open       bool   `json:"open,omitempty"`
	Estimated  bool   `json:"estimated,omitempty"`
	PID        int32  `json:"pid,omitempty"`
}

// Counts are the two session numbers every part of the page reads: Running is
// the sessions with a turn inside the running window, Open the sessions not
// ended. The header and the Agents map take both from CountSessions.
type Counts struct {
	Running int `json:"running"`
	Open    int `json:"open"`
}

// CountSessions counts rows by the two rules above.
func CountSessions(rows []ListRow, now time.Time, runningWindowSeconds float64) Counts {
	var c Counts
	window := time.Duration(runningWindowSeconds * float64(time.Second))
	for _, r := range rows {
		if at, err := time.Parse(time.RFC3339, r.LastTurn); err == nil && now.Sub(at) <= window && r.State != StateEnded {
			c.Running++
		}
		if r.State != StateEnded {
			c.Open++
		}
	}
	return c
}

// BuildSessionsList lists every top-level session with a turn in the last
// ChartWindow: running first, then idle, then ended, each newest first. events
// are the windowed events BuildSnapshot read; snap is that snapshot after
// ApplySessionTotals and ApplyStages, whose stages say idle or ended inside the
// running window. Lifetime totals come from the store, as the Sessions list
// always had them. silent holds the last turn of sessions that are open although
// that turn is older than the window; each gets a row too.
func BuildSessionsList(events []schema.Event, snap Snapshot, st *store.Store, cfg *pricing.Config, now time.Time, silent ...schema.Event) ([]ListRow, error) {
	windowStart := now.Add(-ChartWindow)
	groups := map[store.SessionKey][]schema.Event{}
	var keys []store.SessionKey
	for _, e := range events {
		if !isTurn(e) || e.At.IsZero() {
			continue
		}
		k := store.SessionKey{Vendor: e.Vendor, SessionID: e.SessionID}
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], e)
	}
	keep := map[store.SessionKey]bool{}
	for _, e := range silent {
		k := store.SessionKey{Vendor: e.Vendor, SessionID: e.SessionID}
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
			groups[k] = []schema.Event{e}
			keep[k] = true
		}
	}
	last := map[store.SessionKey]schema.Event{}
	for _, k := range keys {
		g := groups[k]
		sort.SliceStable(g, func(i, j int) bool { return g[i].At.Before(g[j].At) })
		last[k] = g[len(g)-1]
	}
	// root follows ParentID up through the groups that have turns in the window.
	root := func(k store.SessionKey) store.SessionKey {
		for i := 0; i < 8; i++ {
			p := groups[k][0].ParentID
			pk := store.SessionKey{Vendor: k.Vendor, SessionID: p}
			if p == "" || p == k.SessionID || groups[pk] == nil {
				return k
			}
			k = pk
		}
		return k
	}
	members := map[store.SessionKey][]store.SessionKey{}
	var roots []store.SessionKey
	for _, k := range keys {
		if last[k].At.Before(windowStart) && !keep[k] {
			continue
		}
		r := root(k)
		if r == k {
			roots = append(roots, k)
		}
		members[r] = append(members[r], k)
	}
	// A run row counts every subagent of the run, also one whose last turn is older than the window,
	// so it agrees with BurnMon's run row (RP.3, Q17).
	subs, err := st.SubagentSessions(roots)
	if err != nil {
		return nil, err
	}
	for _, sr := range subs {
		sk := store.SessionKey{Vendor: sr.Vendor, SessionID: sr.SessionID}
		rk := store.SessionKey{Vendor: sr.Vendor, SessionID: sr.ParentID}
		if !containsKey(members[rk], sk) {
			members[rk] = append(members[rk], sk)
		}
	}
	var all []store.SessionKey
	for _, k := range roots {
		all = append(all, members[k]...)
	}
	totals, err := st.SessionTotals(all)
	if err != nil {
		return nil, err
	}
	byKey := map[store.SessionKey][]store.SessionModelTotal{}
	for _, r := range totals {
		k := store.SessionKey{Vendor: r.Vendor, SessionID: r.SessionID}
		byKey[k] = append(byKey[k], r)
	}
	stage := map[store.SessionKey]string{}
	var walk func(s *Session)
	walk = func(s *Session) {
		stage[store.SessionKey{Vendor: s.Vendor, SessionID: s.SessionID}] = s.Stage
		for _, sub := range s.Subagents {
			walk(sub)
		}
	}
	for _, s := range snap.Sessions {
		walk(s)
	}
	runWin := time.Duration(cfg.RunningWindowSeconds() * float64(time.Second))
	// A session past the running window has no stage, but one that ended on an
	// open ask tool still waits on the person (blind check F1).
	asks, err := st.LatestToolCalls(roots)
	if err != nil {
		return nil, err
	}

	rows := make([]ListRow, 0, len(roots))
	for _, k := range roots {
		l := last[k]
		row := ListRow{Vendor: k.Vendor, SessionID: k.SessionID, Agent: l.Agent, Model: l.Model,
			Project: lastFolder(firstNonEmptyProject(groups[k])), Kind: KindInteractive,
			LastTurn: l.At.UTC().Format(time.RFC3339), Subagents: len(members[k]) - 1}
		if p := groups[k][0].ParentID; p != k.SessionID {
			row.ParentID = p
		}
		if l.Entrypoint == "sdk-cli" && l.Agent != coworkCloudAgent {
			row.Kind = KindUnattended
		}
		var synth []schema.Event
		for _, m := range members[k] {
			for _, r := range byKey[m] {
				row.Turns += int(r.Count)
				row.Tokens += r.Input + r.CacheWrite + r.CacheRead + r.Output
				cw, cw1, cr, long := r.CacheWrite, r.CacheWrite1h, r.CacheRead, r.LongPrompt
				ev := schema.Event{Vendor: r.Vendor, Model: r.Model,
					Input: r.Input, CacheWrite: &cw, CacheWrite1h: &cw1, CacheRead: &cr, Output: r.Output, LongPrompt: &long}
				if _, _, _, unpriced := cfg.EventCost(ev); unpriced {
					row.NoPrice = true
				}
				synth = append(synth, ev)
			}
		}
		if h := headlineForEvents(synth, cfg); h != nil {
			row.CostUSD = h.USD
		} else {
			row.NoPrice = true
		}
		if row.NoPrice {
			row.CostUSD = 0
		}
		if l.Agent == coworkCloudAgent {
			row.CloudAge = CloudAgeLabel(now.Sub(l.At))
		}
		row.State = StateEnded
		if now.Sub(l.At) <= runWin {
			switch stage[k] {
			case "waiting":
				row.State = StateIdle
			case "dormant":
			default:
				row.State = StateRunning
			}
		} else if c, ok := asks[k]; ok && row.Kind == KindInteractive && AskOpen(c, l) {
			row.State = StateIdle
		}
		rows = append(rows, row)
	}
	rank := map[string]int{StateRunning: 0, StateIdle: 1, StateEnded: 2}
	sort.SliceStable(rows, func(i, j int) bool {
		if rank[rows[i].State] != rank[rows[j].State] {
			return rank[rows[i].State] < rank[rows[j].State]
		}
		if rows[i].LastTurn != rows[j].LastTurn {
			return rows[i].LastTurn > rows[j].LastTurn
		}
		return rows[i].SessionID < rows[j].SessionID
	})
	return rows, nil
}

func containsKey(keys []store.SessionKey, k store.SessionKey) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}
