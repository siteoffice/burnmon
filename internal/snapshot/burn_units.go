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
