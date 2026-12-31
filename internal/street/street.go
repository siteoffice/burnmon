// Package street builds the Street page: the last 90 local days, each with its
// total, split per tool and price as the History tab counts them, and one
// sentence on why the day looks like it does, made by fixed rules from stored
// turns. No model call. All numbers of the rules are chosen by lane A, for the
// gate.
package street

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"time"

	"burnmon/internal/cloudpull"
	"burnmon/internal/history"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/sessionname"
	"burnmon/internal/toolswitch"
)

const (
	// DayCount is how many days the street shows.
	DayCount = 90
	// OtherTool is the lane of a tool that history.AgentLabel does not name.
	OtherTool = "Other"

	lookBack     = 28              // days a day is compared with
	minActive    = 7               // active days rule 4 needs
	busyTimes    = 2.0             // rule 4: this many times the median
	slot         = 5 * time.Minute // rule 3
	minSame      = 3               // rule 3
	standOutDays = 3
)

const (
	noTurnsText = "BurnMon has no turns of it."
	noCloudText = "Not read: the plugin delivers nothing and the copy is off."
	cloudAgent  = "cowork-cloud"
)

// Lanes are the fixed tool lanes, in order.
var Lanes = []string{"Claude Code", "Cowork", "Cowork (Cloud)", "Codex", "Copilot CLI", "Copilot (VS Code)", "Hermes"}

// Day is one row of the street.
type Day struct {
	Day string `json:"day"` // YYYY-MM-DD, local
	// Measured is false for a day before the first stored turn.
	Measured       bool                         `json:"measured"`
	Today          bool                         `json:"today"`
	Tokens         int64                        `json:"tokens"`
	CostUSD        *float64                     `json:"cost_usd,omitempty"`
	UnpricedTokens int64                        `json:"unpriced_tokens,omitempty"`
	Tools          map[string]history.VendorAgg `json:"tools,omitempty"`
	Sessions       int                          `json:"sessions"`
	Rule           int                          `json:"rule"`
	Why            string                       `json:"why"`
	// NotRead names the lanes BurnMon did not read on this day, with why.
	NotRead map[string]string `json:"not_read,omitempty"`
}

// Payload is bmStreet's return value. Days is oldest first.
type Payload struct {
	Days []Day `json:"days"`
	// StandOut names the days where rule 2, 3 or 4 fits, highest total first.
	StandOut []string `json:"stand_out"`
	// Missing names the lanes without any stored turn, with why: their zeros
	// have no source.
	Missing map[string]string `json:"missing,omitempty"`
	// Off names the lanes of the tools that are switched off, OffLine is the
	// line that says so.
	Off     []string `json:"off,omitempty"`
	OffLine string   `json:"off_line,omitempty"`
	// CloudLine says how Cowork (Cloud) arrives, the same line as in Settings.
	CloudLine string `json:"cloud_line,omitempty"`
}

// Sources is what Build knows beside the stored turns.
type Sources struct {
	// CloudPlugin is the newest request the burnmon-cloud plugin delivered,
	// zero when it delivered none.
	CloudPlugin time.Time
	// CloudCopy is the state of the copy of cloud sessions.
	CloudCopy cloudpull.Status
	// Off are the tools that are switched off.
	Off []string
}

// facts is what the rules read about one day. A helper counts in the session
// it works for.
type facts struct {
	tokens    map[string]int64
	titles    map[string]string
	heads     map[string]schema.Event // the first turn of each session
	slots    map[int64]map[string]bool
	peak      int
	peakStart time.Time
}

func sessionKey(e schema.Event) string {
	id := e.SessionID
	if e.ParentID != "" {
		id = e.ParentID
	}
	return e.Vendor + "|" + id
}

func tokensOf(e schema.Event) int64 {
	n := e.Input + e.Output
	if e.CacheWrite != nil {
		n += *e.CacheWrite
	}
	if e.CacheRead != nil {
		n += *e.CacheRead
	}
	return n
}

func dayKey(t time.Time) string { return t.In(time.Local).Format("2006-01-02") }

// Build makes the street of the DayCount days that end on now's local day.
// events is the store's whole history, oldest first or not.
func Build(events []schema.Event, cfg *pricing.Config, now time.Time, src Sources) Payload {
	n := now.In(time.Local)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.Local)
	from := today.AddDate(0, 0, -(DayCount - 1))

	var first time.Time
	byDay := map[string]*facts{}
	titles := map[string]string{} // by the session's own id, over all days
	heads := map[string]schema.Event{}
	stored := map[string]bool{} // lanes with a turn
	lastCloud := ""               // day of the newest cloud turn
	for _, e := range events {
		if e.Model == "" && e.Input == 0 && e.Output == 0 {
			continue // a tool-only event is not a turn
		}
		if first.IsZero() || e.At.Before(first) {
			first = e.At
		}
		stored[history.AgentLabel[e.Agent]] = true
		if e.Agent == cloudAgent {
			lastCloud = max(lastCloud, dayKey(e.At))
		}
		if e.ParentID == "" && e.Title != "" && titles[sessionKey(e)] == "" {
			titles[sessionKey(e)] = e.Title
		}
		if h, ok := heads[sessionKey(e)]; !ok || e.At.Before(h.At) {
			head := e
			if e.ParentID != "" {
				head.SessionID = e.ParentID
			}
			heads[sessionKey(e)] = head
		}
		key := dayKey(e.At)
		f := byDay[key]
		if f == nil {
			f = &facts{tokens: map[string]int64{}, slots: map[int64]map[string]bool{}}
			byDay[key] = f
		}
		sk := sessionKey(e)
		f.tokens[sk] += tokensOf(e)
		s := e.At.Truncate(slot).Unix()
		if f.slots[s] == nil {
			f.slots[s] = map[string]bool{}
		}
		f.slots[s][sk] = true
	}
	for _, f := range byDay {
		f.titles, f.heads = titles, heads
		starts := make([]int64, 0, len(f.slots))
		for s := range f.slots {
			starts = append(starts, s)
		}
		slices.Sort(starts)
		for _, s := range starts {
			if len(f.slots[s]) > f.peak {
				f.peak, f.peakStart = len(f.slots[s]), time.Unix(s, 0).In(time.Local)
			}
		}
	}

	rows := map[string]history.Row{}
	for _, r := range history.Build(events, cfg, history.Filter{Period: "day", From: dayKey(from), To: dayKey(today)}).Rows {
		rows[r.Key] = r
	}

	p := Payload{Days: make([]Day, 0, DayCount), StandOut: []string{}, Missing: map[string]string{},
		Off: toolswitch.Labels(src.Off), OffLine: toolswitch.OffLine(src.Off)}
	cloudOff := slices.Contains(src.Off, cloudAgent)
	copyOn := cfg != nil && cfg.CloudPull
	if !cloudOff {
		p.CloudLine = cloudpull.Line(now, src.CloudPlugin, copyOn, src.CloudCopy)
	}
	for _, l := range Lanes {
		if !stored[l] && !slices.Contains(p.Off, l) {
			p.Missing[l] = noTurnsText
		}
	}
	for d := from; !d.After(today); d = d.AddDate(0, 0, 1) {
		key := dayKey(d)
		day := Day{Day: key, Today: d.Equal(today), Measured: !first.IsZero() && key >= dayKey(first)}
		if r, ok := rows[key]; ok {
			day.Tokens, day.CostUSD, day.UnpricedTokens = r.Tokens, r.CostUSD, r.UnpricedTokens
			day.Tools = lanes(r)
		}
		// With the copy off, a day after the plugin's newest delivery is not
		// read. Without any delivery, so is a day after the newest cloud turn.
		if !copyOn && !cloudOff {
			why := ""
			switch {
			case !src.CloudPlugin.IsZero():
				if key > dayKey(src.CloudPlugin) {
					why = "Not read since " + src.CloudPlugin.In(time.Local).Format("2 January 15:04") + "."
				}
			case lastCloud != "" && key > lastCloud:
				why = noCloudText
			}
			if why != "" {
				day.NotRead = map[string]string{history.AgentLabel[cloudAgent]: why}
			}
		}
		f := byDay[key]
		if f != nil {
			day.Sessions = len(f.tokens)
		}
		day.Rule, day.Why = why(d, f, first, byDay, rows)
		if day.Rule >= 2 && day.Rule <= 4 {
			p.StandOut = append(p.StandOut, key)
		}
		p.Days = append(p.Days, day)
	}
	sort.SliceStable(p.StandOut, func(i, j int) bool { return rows[p.StandOut[i]].Tokens > rows[p.StandOut[j]].Tokens })
	p.StandOut = p.StandOut[:min(len(p.StandOut), standOutDays)]
	return p
}

// lanes splits a history row over the fixed lanes; what no lane names, also a
// turn without a tool, goes to OtherTool.
func lanes(r history.Row) map[string]history.VendorAgg {
	out := map[string]history.VendorAgg{}
	rest := r.Tokens
	for agent, v := range r.ByVendor {
		if label := history.AgentLabel[agent]; label != "" {
			out[label] = *v
			rest -= v.Tokens
		}
	}
	if rest > 0 {
		out[OtherTool] = history.VendorAgg{Tokens: rest}
	}
	return out
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	slices.Sort(v)
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}

// why returns the first rule that fits the day d and its sentence.
func why(d time.Time, f *facts, first time.Time, byDay map[string]*facts, rows map[string]history.Row) (int, string) {
	if first.IsZero() {
		return 0, "Not measured. The store has no turns yet."
	}
	if dayKey(d) < dayKey(first) {
		return 0, "Not measured. The store starts on " + first.In(time.Local).Format("2 January 2006") + "."
	}
	if f == nil {
		return 1, "No turns are stored for this day."
	}

	var total, top int64
	topKey := ""
	for k, n := range f.tokens {
		total += n
		if n > top || (n == top && (topKey == "" || k < topKey)) {
			top, topKey = n, k
		}
	}
	if len(f.tokens) >= 2 && total > 0 && top*2 >= total {
		s := f.heads[topKey]
		title := sessionname.Name(f.titles[topKey], s.Agent, s.Surface, s.SessionID, s.At)
		return 2, fmt.Sprintf("One session took %d percent: %s.", top*100/total, title)
	}

	var peaks, totals []float64
	for i := 1; i <= lookBack; i++ {
		key := dayKey(d.AddDate(0, 0, -i))
		old := byDay[key]
		if old == nil {
			continue
		}
		peaks = append(peaks, float64(old.peak))
		var sum int64
		for _, n := range old.tokens {
			sum += n
		}
		totals = append(totals, float64(sum))
	}
	if f.peak >= minSame && float64(f.peak) > median(peaks) {
		return 3, fmt.Sprintf("%d sessions worked at the same time, around %02d:00.", f.peak, f.peakStart.Hour())
	}
	if m := median(totals); len(totals) >= minActive && m > 0 && float64(total) >= busyTimes*m {
		times := math.Floor(float64(total)/m*10) / 10
		return 4, strconv.FormatFloat(times, 'f', -1, 64) + " times a normal day."
	}
	if len(f.tokens) == 1 {
		return 5, "Nothing special. One session."
	}
	return 5, "Nothing special. No session took half of it."
}
