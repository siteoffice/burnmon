package snapshot

import (
	"sort"
	"strings"
	"time"

	"burnmon/internal/live"
)

// unknownUnit is the unit name of a session whose folder is not known.
const unknownUnit = "unknown"

// BurnUnit is the roll-up of every session in one project folder (the last
// folder name BurnMon writes). It is the one sum behind the Burn panel of
// Herdr, so no screen adds up sessions[] itself and none can drift.
type BurnUnit struct {
	Project      string `json:"project"`
	SessionCount int    `json:"session_count"`
	Tokens       int64  `json:"tokens"`
	Cost         Cost   `json:"cost"`
	LastActivity string `json:"last_activity"` // RFC3339 UTC, the newest of the unit
	State        string `json:"state"`
	Source       string `json:"source"`
	AgeSeconds   int64  `json:"age_seconds"` // seconds since last_activity
	// NoPrice is true when one session of the unit has a model with no rate in
	// the price book: the cost is then not complete and no screen may show 0.00.
	NoPrice bool `json:"no_price,omitempty"`
	// Sessions is the list behind the row, written in the same pass as the row (run B29): the foot strip of
	// the Burn panel draws it and adds nothing up. Never nil. Additive: schema_version stays 1.
	Sessions []BurnSession `json:"sessions"`
}

// BurnSession is one session of a burn unit. Tokens and Cost are the last BurnUnitWindow, from the same
// chart buckets as the unit row, so the items add up to the row. The since-start fields hold the lifetime
// figures of the live session or list row, and are absent for a session only the chart knows.
type BurnSession struct {
	ID               string `json:"id"`
	Vendor           string `json:"vendor,omitempty"`
	Agent            string `json:"agent,omitempty"`
	Model            string `json:"model,omitempty"`
	State            string `json:"state,omitempty"`
	Tokens           int64  `json:"tokens"`
	Cost             Cost   `json:"cost"`
	TokensSinceStart int64  `json:"tokens_since_start,omitempty"`
	CostSinceStart   *Cost  `json:"cost_since_start,omitempty"`
	NoPrice          bool   `json:"no_price,omitempty"`
	// Live is true for a session of the live list, also one silent for a while (state "dormant"). A list row or a
	// session only the chart knows has no mark, so the foot strip can tell live idle from ended. Additive.
	Live bool `json:"live,omitempty"`
}

// attentionRank orders the Station stages for a unit's state: a waiting
// session first (the person is up), then the stages in the order of
// docs\snapshot_schema.md, dormant last. A state the code does not know
// ranks after dormant.
var attentionRank = map[string]int{
	"waiting": 0, "arriving": 1, "reading": 2, "fetching": 3, "planning": 4,
	"coding": 5, "running": 6, "thinking": 7, "delegating": 8, "compacting": 9,
	"dormant": 10,
}

// lastFolder is the last folder name of a Windows or POSIX path. sessions[]
// can hold the full folder (measured in snapshot.json), the unit key is only
// its last name (Wilco, 2026-11-30, call C7).
func lastFolder(p string) string {
	p = strings.TrimRight(strings.ReplaceAll(p, `\`, "/"), "/")
	return p[strings.LastIndex(p, "/")+1:]
}

func rank(state string) int {
	if r, ok := attentionRank[state]; ok {
		return r
	}
	return len(attentionRank)
}

// BurnUnits groups the flat sessions (subagents included) by the last folder
// name of the project. A session with no project goes to the unit "unknown". Units sort by tokens
// descending, then by project. The list is never nil.
func BurnUnits(sessions []Session, now time.Time) []BurnUnit {
	byProject := map[string]*BurnUnit{}
	newest := map[string]time.Time{}
	for _, s := range sessions {
		p := lastFolder(s.Project)
		if p == "" {
			p = unknownUnit
		}
		u, ok := byProject[p]
		if !ok {
			u = &BurnUnit{Project: p, State: s.State, Source: sourceStore, Cost: Cost{Label: CostLabel}}
			byProject[p] = u
		}
		u.SessionCount++
		u.Tokens += s.Tokens
		u.Cost.USD += s.Cost.USD
		u.Cost.EUR += s.Cost.EUR
		u.NoPrice = u.NoPrice || s.NoPrice
		if rank(s.State) < rank(u.State) {
			u.State = s.State
		}
		if at, err := time.Parse(time.RFC3339, s.LastActivity); err == nil && at.After(newest[p]) {
			newest[p] = at
			u.LastActivity = s.LastActivity
		}
	}
	units := make([]BurnUnit, 0, len(byProject))
	for p, u := range byProject {
		u.AgeSeconds = ageSeconds(now, newest[p])
		units = append(units, *u)
	}
	sort.Slice(units, func(i, j int) bool {
		if units[i].Tokens != units[j].Tokens {
			return units[i].Tokens > units[j].Tokens
		}
		return units[i].Project < units[j].Project
	})
	return units
}

// BurnUnitsWindow is BurnUnits over every session with a turn in the last BurnUnitWindow: the live
// sessions, and the rows of the sessions list that are no longer live (state "dormant", their tokens and
// cost as the list row shows them, subagents counted into the parent). A session that is live is counted
// once. fx turns the USD of a row into EUR.
func BurnUnitsWindow(sessions []Session, rows []live.ListRow, now time.Time, fx float64) []BurnUnit {
	all := append([]Session{}, sessions...)
	seen := map[string]bool{}
	for _, s := range sessions {
		seen[s.Vendor+"|"+s.ID] = true
		if s.ParentID != "" {
			seen[s.Vendor+"|"+s.ParentID] = true
		}
	}
	for _, r := range rows {
		at, err := time.Parse(time.RFC3339, r.LastTurn)
		if err != nil || seen[r.Vendor+"|"+r.SessionID] || now.Sub(at) > BurnUnitWindow {
			continue
		}
		all = append(all, Session{
			Vendor: r.Vendor, Agent: r.Agent, ID: r.SessionID, Project: r.Project, Model: r.Model, State: "dormant",
			Tokens: r.Tokens, Cost: Cost{USD: r.CostUSD, EUR: r.CostUSD * fx, Label: CostLabel},
			LastActivity: r.LastTurn, Source: sourceStore, NoPrice: r.NoPrice,
		})
	}
	return BurnUnits(all, now)
}

// BurnUnitsFromChart sets tokens, cost and session_count of each unit from the chart buckets of the last
// BurnUnitWindow, the same source as Burn.TokensLast30Min and Burn.Cost30, so the rows add up to the header
// and the rate. A session that ran four hours counts only its last 30 minutes. A session names its unit
// through the live sessions, the list rows, then chart_projects; one that none of them knows goes to
// "unknown". State, last activity and no_price stay as BurnUnitsWindow set them. Each unit also gets its
// sessions[]: every live session (also one with no turn in the window, 0 tokens) and every session with a
// chart turn in the window, so session_count is len(sessions) and the items add up to the row.
func BurnUnitsFromChart(units []BurnUnit, sessions []Session, rows []live.ListRow, snap live.Snapshot, now time.Time, fx float64) []BurnUnit {
	project := map[string]string{}
	for sid, p := range snap.ChartProjects {
		project[sid] = lastFolder(p)
	}
	for _, r := range rows {
		project[r.SessionID] = lastFolder(r.Project)
	}
	for _, s := range sessions {
		project[s.ID] = lastFolder(s.Project)
	}
	byProject := map[string]*BurnUnit{}
	out := make([]BurnUnit, len(units))
	for i, u := range units {
		u.Tokens, u.SessionCount, u.Cost = 0, 0, Cost{Label: CostLabel}
		out[i] = u
		byProject[u.Project] = &out[i]
	}
	usd := map[string]float64{}
	// items[p][sid] is the strip row of one session; usdBySession keeps its window cost in USD.
	items := map[string]map[string]*BurnSession{}
	usdBySession := map[string]float64{}
	unitOf := func(p string) *BurnUnit {
		u, ok := byProject[p]
		if !ok {
			out = append(out, BurnUnit{Project: p, State: "dormant", Source: sourceStore, Cost: Cost{Label: CostLabel}})
			// append may move the slice: point the map at the new elements.
			for i := range out {
				byProject[out[i].Project] = &out[i]
			}
			u = byProject[p]
		}
		return u
	}
	itemOf := func(p, sid string) *BurnSession {
		if items[p] == nil {
			items[p] = map[string]*BurnSession{}
		}
		it, ok := items[p][sid]
		if !ok {
			it = &BurnSession{ID: sid}
			items[p][sid] = it
		}
		return it
	}
	// A live session counts in its unit also with no turn in the window: 0 tokens, 0 cost, so the row
	// and its strip agree (run B29, scope step 2). Its lifetime figures go to the since-start fields.
	for _, s := range sessions {
		p := lastFolder(s.Project)
		if p == "" {
			p = unknownUnit
		}
		unitOf(p)
		it := itemOf(p, s.ID)
		it.Vendor, it.Agent, it.Model, it.State, it.NoPrice = s.Vendor, s.Agent, s.Model, s.State, s.NoPrice
		it.Live = true
		c := s.Cost
		it.TokensSinceStart, it.CostSinceStart = s.Tokens, &c
	}
	cutoff := now.Add(-BurnUnitWindow)
	for _, b := range snap.Chart {
		at, err := time.Parse(time.RFC3339, b.At)
		if err != nil || !at.After(cutoff) {
			continue
		}
		for sid, c := range b.BySession {
			p := project[sid]
			if p == "" {
				p = unknownUnit
			}
			u := unitOf(p)
			n := c.Fresh + c.CacheWrite + c.CacheRead + c.Output
			u.Tokens += n
			usd[p] += b.CostBySession[sid]
			it := itemOf(p, sid)
			it.Tokens += n
			usdBySession[sid] += b.CostBySession[sid]
		}
	}
	// The lifetime figures of a session that is only a list row (not live): its row is the source.
	for _, r := range rows {
		p := lastFolder(r.Project)
		if p == "" {
			p = unknownUnit
		}
		it, ok := items[p][r.SessionID]
		if !ok || it.CostSinceStart != nil {
			continue
		}
		c := cost(r.CostUSD, fx)
		it.Vendor, it.Agent, it.Model, it.State, it.NoPrice = r.Vendor, r.Agent, r.Model, "dormant", r.NoPrice
		it.TokensSinceStart, it.CostSinceStart = r.Tokens, &c
	}
	for i := range out {
		p := out[i].Project
		out[i].Cost = cost(usd[p], fx)
		list := make([]BurnSession, 0, len(items[p]))
		for sid, it := range items[p] {
			it.Cost = cost(usdBySession[sid], fx)
			// Neither live nor a list row: only the chart knows it, so it is not running.
			if it.State == "" {
				it.State = "dormant"
			}
			list = append(list, *it)
		}
		sort.Slice(list, func(a, b int) bool {
			if list[a].Tokens != list[b].Tokens {
				return list[a].Tokens > list[b].Tokens
			}
			return list[a].ID < list[b].ID
		})
		out[i].Sessions = list
		out[i].SessionCount = len(list)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tokens != out[j].Tokens {
			return out[i].Tokens > out[j].Tokens
		}
		return out[i].Project < out[j].Project
	})
	return out
}

// BurnTotal is the sum of every burn unit, written by BurnMon so a screen adds
// nothing up itself (Q9, rule 16). The label is kept also with no units.
type BurnTotal struct {
	Tokens  int64 `json:"tokens"`
	Cost    Cost  `json:"cost"`
	NoPrice bool  `json:"no_price,omitempty"`
}

// BurnUnitsTotal adds up the units once. With no units it is zero tokens and
// zero cost with the label, never an empty label.
func BurnUnitsTotal(units []BurnUnit) BurnTotal {
	t := BurnTotal{Cost: Cost{Label: CostLabel}}
	for _, u := range units {
		t.Tokens += u.Tokens
		t.Cost.USD += u.Cost.USD
		t.Cost.EUR += u.Cost.EUR
		t.NoPrice = t.NoPrice || u.NoPrice
	}
	return t
}

// LastFolder is the last folder name of a Windows or POSIX path. Every file
// and document BurnMon writes holds this, never the full working folder.
func LastFolder(p string) string { return lastFolder(p) }
