package live

import (
	"sort"
	"strings"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/store"
)

// recentUnattendedCap is the most rows the list carries, newest first.
const recentUnattendedCap = 50

// RecentUnattended is one finished `claude -p` run (transcript entrypoint
// sdk-cli) for the Now page's "Recent unattended runs" list. The json tags are
// the snapshot file's keys.
type RecentUnattended struct {
	Vendor    string  `json:"vendor"`
	SessionID string  `json:"session_id"`
	Ended     string  `json:"ended"`   // RFC3339 UTC, time of the last turn
	Project   string  `json:"project"` // last folder name of the cwd
	Model     string  `json:"model"`   // model of the last turn
	Turns     int     `json:"turns"`
	Tokens    int64   `json:"tokens"`
	CostUSD   float64 `json:"cost_usd"` // the figure the Sessions list shows: Session.BusinessCost
	// NoPrice is true when a model of the run has no rate in the price book (or
	// the vendor has no book). The page then shows "no price", never 0.00.
	NoPrice bool `json:"no_price"`
}

// BuildRecentUnattended lists the unattended runs whose last turn is past the
// running window and at most cfg.UnattendedHours() old, newest first, at most
// 50. A run still inside the running window is on the Sessions list instead.
func BuildRecentUnattended(st *store.Store, cfg *pricing.Config, now time.Time) ([]RecentUnattended, error) {
	to := now.Add(-time.Duration(cfg.RunningWindowSeconds()) * time.Second)
	from := now.Add(-time.Duration(cfg.UnattendedHours() * float64(time.Hour)))
	out, err := UnattendedRuns(st, cfg, from, to)
	if err != nil {
		return nil, err
	}
	if len(out) > recentUnattendedCap {
		out = out[:recentUnattendedCap]
	}
	return out, nil
}

// UnattendedRuns lists every unattended run whose last turn lies in [from, to],
// newest first, uncapped. It is the one place that reads store.UnattendedSessions
// and prices the rows: the History page of BurnMon and BuildRecentUnattended
// both call it, so both show the same run with the same figures.
func UnattendedRuns(st *store.Store, cfg *pricing.Config, from, to time.Time) ([]RecentUnattended, error) {
	rows, err := st.UnattendedSessions(from, to)
	if err != nil {
		return nil, err
	}
	byID := map[string]*RecentUnattended{}
	last := map[string]time.Time{}
	synth := map[string][]schema.Event{}
	var order []string
	for _, r := range rows {
		k := r.Vendor + "|" + r.SessionID
		u := byID[k]
		if u == nil {
			u = &RecentUnattended{Vendor: r.Vendor, SessionID: r.SessionID}
			byID[k] = u
			order = append(order, k)
		}
		u.Turns += int(r.Count)
		u.Tokens += r.Input + r.CacheWrite + r.CacheRead + r.Output
		cw, cw1, cr, long := r.CacheWrite, r.CacheWrite1h, r.CacheRead, r.LongPrompt
		ev := schema.Event{Vendor: r.Vendor, Model: r.Model,
			Input: r.Input, CacheWrite: &cw, CacheWrite1h: &cw1, CacheRead: &cr, Output: r.Output, LongPrompt: &long}
		if _, _, _, unpriced := cfg.EventCost(ev); unpriced {
			u.NoPrice = true
		}
		synth[k] = append(synth[k], ev)
		if r.MaxAt.After(last[k]) {
			last[k] = r.MaxAt
			u.Model = r.Model
			u.Ended = r.MaxAt.UTC().Format(time.RFC3339)
			u.Project = lastFolder(r.Project)
		}
	}
	out := make([]RecentUnattended, 0, len(order))
	for _, k := range order {
		u := byID[k]
		// The headline basis of the run's events, the same call
		// ApplySessionTotals makes for the Sessions list, so both agree.
		if h := headlineForEvents(synth[k], cfg); h != nil {
			u.CostUSD = h.USD
		} else {
			u.NoPrice = true
		}
		if u.NoPrice {
			u.CostUSD = 0
		}
		out = append(out, *u)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Ended > out[j].Ended })
	return out, nil
}

// lastFolder is the last folder name of a Windows or POSIX path; the full cwd
// is never written to the snapshot file.
func lastFolder(p string) string {
	p = strings.TrimRight(strings.ReplaceAll(p, `\`, "/"), "/")
	return p[strings.LastIndex(p, "/")+1:]
}
