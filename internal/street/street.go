// Package street builds the Street page: the last 90 local days, each with its
// total, split per tool and price as the History tab counts them, and what the
// day was spent on, made by fixed rules from stored turns: against normal, the
// biggest sessions and one cause. No model call. All numbers of the rules are chosen by lane A, for the
// gate.
package street

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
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

	lookBack     = 28 // days of all active days a day is compared with
	weekdays     = 8  // same weekdays a day is compared with
	minWeekdays  = 4  // active same weekdays that are enough for that
	quietFrom    = .67
	standOutFrom = 1.5 // times normal; a normal day is under it
	standOutDays = 3
	recentDays   = 30 // a day that stands out is one of these, today included
	topSessions  = 3

	modelShare  = 70  // percent: one model took most of a day
	longTurns   = 100 // turns of a session that is long
	cachedShare = 80  // percent of its tokens read from cache
	helperShare = 40  // percent taken by subagents
)

const (
	noTurnsText = "BurnMon has no turns of it."
	noCloudText = "The plugin delivers nothing and the copy is off."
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
	// Rule is 0 for a day that is not measured, 1 for a day without turns and
	// 2 for a day with turns.
	Rule int `json:"rule"`
	// Why says how the day stands against normal, or why it has no number.
	Why string `json:"why"`
	// Times is the day against normal, 0 when there is nothing to compare with.
	Times float64 `json:"times,omitempty"`
	// Top are the biggest sessions, only the first one on a normal day.
	Top []Part `json:"top,omitempty"`
	// Cause says what made the day big, "" when no rule holds.
	Cause string `json:"cause,omitempty"`
	// Project took the most of the day, ProjectPct percent of it.
	Project    string `json:"project,omitempty"`
	ProjectPct int    `json:"project_pct,omitempty"`
	// NotRead names the lanes BurnMon did not read on this day, with why.
	NotRead map[string]string `json:"not_read,omitempty"`
}

// Part is one session's share of a day.
type Part struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Project string `json:"project"`
	Pct     int    `json:"pct"`
}

// Payload is bmStreet's return value. Days is oldest first.
type Payload struct {
	Days []Day `json:"days"`
	// StandOut names the days highest against normal.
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
	total   int64
	tokens  map[string]int64 // per session
	models  map[string]int64
	helpers int64
	own     map[string]*ownTurns // per session, its subagents left out
}

type ownTurns struct {
	turns          int
	tokens, cached int64
}

// rereads holds for a long session that reads its own text again.
func (o *ownTurns) rereads() bool {
	return o.turns >= longTurns && o.cached*100 >= o.tokens*cachedShare
}

func newFacts() *facts {
	return &facts{tokens: map[string]int64{}, models: map[string]int64{}, own: map[string]*ownTurns{}}
}

// add counts one turn.
func (f *facts) add(e schema.Event) {
	sk, n := sessionKey(e), tokensOf(e)
	f.total += n
	f.tokens[sk] += n
	f.models[e.Model] += n
	if e.ParentID != "" {
		f.helpers += n
		return
	}
	o := f.own[sk]
	if o == nil {
		o = &ownTurns{}
		f.own[sk] = o
	}
	o.turns++
	o.tokens += n
	if e.CacheRead != nil {
		o.cached += *e.CacheRead
	}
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

// projectOf is the last folder of the path a trail gives, of either system.
func projectOf(path string) string {
	path = strings.TrimRight(path, `/\`)
	return sessionname.Project(path[strings.LastIndexAny(path, `/\`)+1:])
}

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
	lastCloud := ""             // day of the newest cloud turn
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
		if e.ParentID == "" && e.Title != "" && titles[sessionKey(e)] == "" && !sessionname.IsSkillText(e.Title) {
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
			f = newFacts()
			byDay[key] = f
		}
		f.add(e)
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
	against := map[string]float64{} // times normal, not rounded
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
					why = "The plugin delivered nothing since " + src.CloudPlugin.In(time.Local).Format("2 January 15:04") + "."
				}
			case lastCloud != "" && key > lastCloud:
				why = noCloudText
			}
			if why != "" {
				day.NotRead = map[string]string{history.AgentLabel[cloudAgent]: why}
			}
		}
		switch f := byDay[key]; {
		case first.IsZero():
			day.Why = "Not measured. The store has no turns yet."
		case key < dayKey(first):
			day.Why = "Not measured. The store starts on " + first.In(time.Local).Format("2 January 2006") + "."
		case f == nil:
			day.Rule, day.Why = 1, "No turns are stored for this day."
		default:
			day.Rule, day.Sessions = 2, len(f.tokens)
			ratio, name, earlier, ok := normal(d, f, byDay)
			if ok {
				against[key] = ratio
				day.Times = math.Floor(ratio*10) / 10
			}
			quiet := ok && ratio >= quietFrom && ratio < standOutFrom
			switch {
			case !ok:
				day.Why = "No earlier day to compare with."
			case quiet:
				day.Why = "A normal day."
			case day.Times == 0:
				day.Why = "Far below a normal " + name + "."
			default:
				day.Why = strconv.FormatFloat(day.Times, 'f', -1, 64) + " times a normal " + name + "."
			}
			few := earlier < minWeekdays
			if ok && few {
				day.Why += " Few earlier days to compare with."
			}
			day.Top = biggest(f, titles, heads)
			day.Project, day.ProjectPct = biggestProject(f, heads)
			if quiet {
				day.Top = day.Top[:min(1, len(day.Top))]
			}
			// Only a day that is big, or cannot be told, has a cause.
			if !ok || ratio >= standOutFrom {
				day.Cause = cause(f)
			}
			if ok && !few && ratio >= standOutFrom && d.After(today.AddDate(0, 0, -recentDays)) {
				p.StandOut = append(p.StandOut, key)
			}
		}
		p.Days = append(p.Days, day)
	}
	sort.SliceStable(p.StandOut, func(i, j int) bool { return against[p.StandOut[i]] > against[p.StandOut[j]] })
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

// normal compares the day d with its normal: the middle value of the same
// weekday in the last 8 weeks, or of all active days of the last 4 weeks when
// there are under 4 such days. name is the word for what it was compared with,
// earlier how many days the middle value rests on.
func normal(d time.Time, f *facts, byDay map[string]*facts) (ratio float64, name string, earlier int, ok bool) {
	totals := func(step, count int) (out []float64) {
		for i := 1; i <= count; i++ {
			if old := byDay[dayKey(d.AddDate(0, 0, -i*step))]; old != nil && old.total > 0 {
				out = append(out, float64(old.total))
			}
		}
		return out
	}
	v, name := totals(7, weekdays), d.Weekday().String()
	if len(v) < minWeekdays {
		v, name = totals(1, lookBack), "day"
	}
	m := median(v)
	if m <= 0 {
		return 0, "", len(v), false
	}
	return float64(f.total) / m, name, len(v), true
}

// ranked are the keys of m, the biggest first.
func ranked(m map[string]int64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if m[keys[i]] != m[keys[j]] {
			return m[keys[i]] > m[keys[j]]
		}
		return keys[i] < keys[j]
	})
	return keys
}

func (f *facts) pct(n int64) int {
	if f.total <= 0 {
		return 0
	}
	return int(n * 100 / f.total)
}

// biggest are the three sessions that took the most of the day.
func biggest(f *facts, titles map[string]string, heads map[string]schema.Event) []Part {
	out := []Part{}
	for _, k := range ranked(f.tokens) {
		if len(out) == topSessions {
			break
		}
		s := heads[k]
		out = append(out, Part{ID: s.SessionID, Title: sessionname.Name(titles[k], s.Agent, s.Surface, s.SessionID, s.At),
			Project: projectOf(s.Project), Pct: f.pct(f.tokens[k])})
	}
	return out
}

func biggestProject(f *facts, heads map[string]schema.Event) (string, int) {
	by := map[string]int64{}
	for k, n := range f.tokens {
		by[projectOf(heads[k].Project)] += n
	}
	name := ranked(by)[0]
	return name, f.pct(by[name])
}

// cause is the first of three rules that holds: a long session that reads its
// own text again, subagents, or one model. One model comes last: for a user of
// one model it always holds, and would hide the other two. "" when none does.
func cause(f *facts) string {
	if f.total <= 0 {
		return ""
	}
	for _, k := range ranked(f.tokens) {
		if o := f.own[k]; o != nil && o.rereads() {
			return fmt.Sprintf("A long session read its own text again: %d turns, %d percent from cache.", o.turns, o.cached*100/o.tokens)
		}
	}
	if f.helpers*100 >= f.total*helperShare {
		return fmt.Sprintf("Subagents took %d percent.", f.pct(f.helpers))
	}
	if m := ranked(f.models)[0]; m != "" && f.models[m]*100 >= f.total*modelShare {
		return fmt.Sprintf("One model took %d percent: %s.", f.pct(f.models[m]), m)
	}
	return ""
}

// Help is one thing that would save on the plan limit, with its number.
type Help struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// claudePlan are the tools that use the Claude plan limit.
var claudePlan = []string{"claude-code", "cowork", cloudAgent}

// Helps names every rule of cause that holds over the last 7 days of the Claude
// plan. It gives no figure for what a change saves: BurnMon cannot measure it.
func Helps(events []schema.Event, now time.Time, cfg *pricing.Config) []Help {
	f, from := newFacts(), now.AddDate(0, 0, -7)
	for _, e := range events {
		if slices.Contains(claudePlan, e.Agent) && e.At.After(from) {
			f.add(e)
		}
	}
	if f.total <= 0 {
		return []Help{{"Not measured", "No Claude turns in the last 7 days."}}
	}
	var out []Help
	long, read := 0, int64(0)
	for k, o := range f.own {
		if o.rereads() {
			long++
			read += f.tokens[k]
		}
	}
	if long > 0 {
		what := "1 long session read its own text again. It took"
		if long > 1 {
			what = fmt.Sprintf("%d long sessions read their own text again. They took", long)
		}
		out = append(out, Help{"A new session for a new task", fmt.Sprintf("%s %d percent of the last 7 days.", what, f.pct(read))})
	}
	if f.helpers*100 >= f.total*helperShare {
		out = append(out, Help{"Fewer subagents", fmt.Sprintf("Subagents took %d percent of the last 7 days.", f.pct(f.helpers))})
	}
	if m := ranked(f.models)[0]; m != "" && f.models[m]*100 >= f.total*modelShare && worthSmaller(m, cfg) {
		out = append(out, Help{"A smaller model for simple work", fmt.Sprintf("%s took %d percent of the last 7 days.", m, f.pct(f.models[m]))})
	}
	if out == nil {
		out = []Help{{"Nothing stands out", "No rule holds for the last 7 days."}}
	}
	return out
}

// worthSmaller is true when the maker of model sells a smaller one. Sonnet and
// Haiku are already the models for simple work.
func worthSmaller(model string, cfg *pricing.Config) bool {
	name := strings.ToLower(model)
	return !strings.Contains(name, "sonnet") && !strings.Contains(name, "haiku") && cfg.HasSmallerModel(model)
}
