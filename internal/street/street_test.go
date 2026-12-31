package street

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"burnmon/internal/history"
	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

var now = time.Date(2026, 6, 30, 18, 0, 0, 0, time.Local)

// at is a local instant daysAgo days before now's day.
func at(daysAgo, hour, min int) time.Time {
	return time.Date(2026, 6, 30-daysAgo, hour, min, 0, 0, time.Local)
}

func ev(sid string, when time.Time, tokens int64) schema.Event {
	return schema.Event{Vendor: "anthropic", Agent: "claude-code", SessionID: sid,
		RequestID: fmt.Sprintf("%s-%d", sid, when.UnixNano()), At: when,
		Model: "claude-sonnet-4-5", Input: tokens, Title: "title " + sid}
}

func build(events []schema.Event) Payload {
	cfg := pricing.Defaults()
	return Build(events, &cfg, now, Sources{})
}

// day finds the row daysAgo days before today.
func day(t *testing.T, p Payload, daysAgo int) Day {
	t.Helper()
	if len(p.Days) != DayCount {
		t.Fatalf("%d days, want %d", len(p.Days), DayCount)
	}
	return p.Days[DayCount-1-daysAgo]
}

func TestStreetDayEqualsHistory(t *testing.T) {
	codex := ev("c", at(1, 11, 0), 700)
	codex.Vendor, codex.Agent, codex.Model = "openai", "codex", "gpt-5-codex"
	events := []schema.Event{ev("a", at(1, 9, 0), 1000), codex, ev("b", at(3, 9, 0), 40)}
	cfg := pricing.Defaults()
	want := history.Build(events, &cfg, history.Filter{Period: "day"})
	got := build(events)
	for _, row := range want.Rows {
		var d Day
		for _, x := range got.Days {
			if x.Day == row.Key {
				d = x
			}
		}
		if d.Tokens != row.Tokens {
			t.Errorf("%s: tokens %d, history %d", row.Key, d.Tokens, row.Tokens)
		}
		if (d.CostUSD == nil) != (row.CostUSD == nil) || (d.CostUSD != nil && *d.CostUSD != *row.CostUSD) {
			t.Errorf("%s: price %v, history %v", row.Key, d.CostUSD, row.CostUSD)
		}
		var split int64
		for agent, v := range row.ByVendor {
			if d.Tools[history.AgentLabel[agent]].Tokens != v.Tokens {
				t.Errorf("%s: %s split differs", row.Key, agent)
			}
			split += v.Tokens
		}
		if split != d.Tokens {
			t.Errorf("%s: split %d, total %d", row.Key, split, d.Tokens)
		}
	}
}

func TestUnknownToolGoesToOther(t *testing.T) {
	e := ev("x", at(0, 9, 0), 50)
	e.Agent = "new-tool"
	if got := day(t, build([]schema.Event{e}), 0).Tools[OtherTool].Tokens; got != 50 {
		t.Errorf("Other = %d, want 50", got)
	}
}

// history28 is one turn of 100 tokens on each of n days before the day
// daysAgo.
func history28(daysAgo, n int) []schema.Event {
	var out []schema.Event
	for i := 1; i <= n; i++ {
		out = append(out, ev(fmt.Sprintf("old%d", i), at(daysAgo+i, 9, 0), 100))
	}
	return out
}

func TestWhyRules(t *testing.T) {
	three := func(when time.Time, each int64) []schema.Event {
		return []schema.Event{ev("p", when, each), ev("q", when, each), ev("r", when, each)}
	}
	cases := []struct {
		name   string
		events []schema.Event
		ago    int
		rule   int
		why    string
	}{
		{"before the store", []schema.Event{ev("a", at(2, 9, 0), 10)}, 3, 0, "Not measured. The store starts on 28 June 2026."},
		{"no turns", []schema.Event{ev("a", at(2, 9, 0), 10)}, 1, 1, "No turns are stored for this day."},
		{"one session took half", []schema.Event{ev("a", at(0, 9, 0), 50), ev("b", at(0, 12, 0), 50)}, 0, 2,
			"One session took 50 percent: title a."},
		{"under half is not rule 2", []schema.Event{ev("a", at(0, 9, 0), 49), ev("b", at(0, 12, 0), 26), ev("c", at(0, 15, 0), 25)}, 0, 5,
			"Nothing special. No session took half of it."},
		{"one session only", []schema.Event{ev("a", at(0, 9, 0), 10)}, 0, 5, "Nothing special. One session."},
		{"three at the same time", three(at(0, 14, 2), 10), 0, 3, "3 sessions worked at the same time, around 14:00."},
		{"same as the median peak", append(three(at(0, 14, 0), 10), append(three(at(1, 9, 0), 10), history28(1, 0)...)...), 0, 5,
			"Nothing special. No session took half of it."},
		{"one share wins over a busy day", append(history28(0, 7), ev("a", at(0, 9, 0), 100), ev("b", at(0, 12, 0), 100)), 0, 2,
			"One session took 50 percent: title a."},
		{"2 times the median", append(history28(0, 7), ev("a", at(0, 9, 0), 80), ev("b", at(0, 12, 0), 60), ev("c", at(0, 15, 0), 60)), 0, 4,
			"2 times a normal day."},
		{"just under 2 times", append(history28(0, 7), ev("a", at(0, 9, 0), 80), ev("b", at(0, 12, 0), 60), ev("c", at(0, 15, 0), 59)), 0, 5,
			"Nothing special. No session took half of it."},
		{"6 active days are not enough", append(history28(0, 6), ev("a", at(0, 9, 0), 400), ev("b", at(0, 12, 0), 300), ev("c", at(0, 15, 0), 300)), 0, 5,
			"Nothing special. No session took half of it."},
	}
	for _, c := range cases {
		d := day(t, build(c.events), c.ago)
		if d.Rule != c.rule || d.Why != c.why {
			t.Errorf("%s: rule %d %q, want rule %d %q", c.name, d.Rule, d.Why, c.rule, c.why)
		}
	}
}

func TestWhyCountsHelperInParent(t *testing.T) {
	parent := ev("a", at(0, 9, 0), 30)
	helper := ev("agent-1", at(0, 11, 0), 30)
	helper.ParentID, helper.Title = "a", "helper title"
	d := day(t, build([]schema.Event{parent, helper, ev("b", at(0, 13, 0), 40)}), 0)
	if d.Why != "One session took 60 percent: title a." || d.Sessions != 2 {
		t.Errorf("%d sessions, %q", d.Sessions, d.Why)
	}
}

func TestDayBeforeStoreIsNotMeasured(t *testing.T) {
	p := build([]schema.Event{ev("a", at(2, 9, 0), 10)})
	if day(t, p, 3).Measured || !day(t, p, 2).Measured || !day(t, p, 0).Measured {
		t.Error("measured must start at the first stored turn")
	}
	if !day(t, p, 0).Today || day(t, p, 1).Today {
		t.Error("only the last row is today")
	}
	empty := build(nil)
	if day(t, empty, 0).Measured || day(t, empty, 0).Why != "Not measured. The store has no turns yet." {
		t.Errorf("empty store: %q", day(t, empty, 0).Why)
	}
}

func TestStandOutHighestFirst(t *testing.T) {
	var events []schema.Event
	for i, size := range []int64{10, 40, 30, 20} {
		events = append(events, ev(fmt.Sprintf("a%d", i), at(i, 9, 0), size), ev(fmt.Sprintf("b%d", i), at(i, 12, 0), 1))
	}
	got := build(events).StandOut
	want := []string{"2026-06-29", "2026-06-28", "2026-06-27"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("stand out %v, want %v", got, want)
	}
}

// BenchmarkBuild90FullDays is the weak point of the plan: 118 days of turns.
func BenchmarkBuild90FullDays(b *testing.B) {
	events := FullDays(118, 8, 100)
	cfg := pricing.Defaults()
	b.ResetTimer()
	for range b.N {
		Build(events, &cfg, now, Sources{})
	}
}

// FullDays makes days*sessions*turns made-up turns that end on now's day.
func FullDays(days, sessions, turns int) []schema.Event {
	var out []schema.Event
	for d := days - 1; d >= 0; d-- {
		for s := range sessions {
			for i := range turns {
				out = append(out, ev(fmt.Sprintf("d%ds%d", d, s), at(d, 8+s%8, i%60), 1000))
			}
		}
	}
	return out
}

// A lane without a source is named with why, so the page shows no zero for it.
func TestBuildNamesLanesWithoutASource(t *testing.T) {
	now := time.Date(2026, 6, 30, 15, 0, 0, 0, time.Local)
	at := func(agent string, days int) schema.Event {
		return schema.Event{Vendor: "anthropic", Agent: agent, SessionID: agent, RequestID: "1",
			At: now.AddDate(0, 0, -days), Model: "claude-sonnet-4-5", Input: 10}
	}
	p := Build([]schema.Event{at("claude-code", 0), at("cowork-cloud", 3)}, &pricing.Config{}, now, Sources{})
	if p.Missing["Codex"] == "" || p.Missing["Claude Code"] != "" || p.Missing["Cowork (Cloud)"] != "" {
		t.Errorf("missing: %v", p.Missing)
	}
	today, old := p.Days[DayCount-1], p.Days[DayCount-4]
	if today.NotRead["Cowork (Cloud)"] == "" || old.NotRead != nil {
		t.Errorf("cloud pull off: today %v, the day of its newest turn %v", today.NotRead, old.NotRead)
	}
}

// A night turn whose stored title was cut before its card is still not called
// "You run alone".
func TestStreetWhyNamesANightTurn(t *testing.T) {
	night := ev("a", at(1, 9, 0), 600)
	night.Title = "You run alone. Run mode: Unattended."
	d := day(t, build([]schema.Event{night, ev("b", at(1, 11, 0), 100)}), 1)
	if d.Why != "One session took 85 percent: lane-a night turn 09:00." {
		t.Errorf("why = %q", d.Why)
	}
}

// TestStreetCloudLine: Street says how Cowork (Cloud) arrives as Settings
// does; "not read" shows only when nothing delivers.
func TestStreetCloudLine(t *testing.T) {
	cloud := ev("c", at(3, 9, 0), 50)
	cloud.Agent = "cowork-cloud"
	events := []schema.Event{ev("a", at(20, 9, 0), 10), cloud}
	cfg := pricing.Defaults()
	lane := history.AgentLabel["cowork-cloud"]

	delivered := Build(events, &cfg, now, Sources{CloudPlugin: at(3, 13, 4)})
	if !strings.Contains(delivered.CloudLine, "delivered by the plugin, last on 2026-06-27 at 13:04") {
		t.Fatalf("line = %q", delivered.CloudLine)
	}
	if why := day(t, delivered, 3).NotRead[lane]; why != "" {
		t.Fatalf("the day of the delivery: %q", why)
	}
	if why := day(t, delivered, 1).NotRead[lane]; why != "Not read since 27 June 13:04." {
		t.Fatalf("a later day: %q", why)
	}
	nothing := Build(events, &cfg, now, Sources{})
	if !strings.Contains(nothing.CloudLine, "not measured") || !strings.HasPrefix(day(t, nothing, 1).NotRead[lane], "Not read") {
		t.Fatalf("nothing delivers: %q, %q", nothing.CloudLine, day(t, nothing, 1).NotRead[lane])
	}
}

func TestStreetToolOff(t *testing.T) {
	cfg := pricing.Defaults()
	p := Build(nil, &cfg, now, Sources{Off: []string{"cowork-cloud", "hermes"}})
	if p.OffLine != "Not counted: Cowork (Cloud), Hermes" || p.CloudLine != "" || len(p.Off) != 2 {
		t.Fatalf("off %v, line %q, cloud %q", p.Off, p.OffLine, p.CloudLine)
	}
	if _, ok := p.Missing["Hermes"]; ok {
		t.Fatal("a tool that is off is not missing, it is off")
	}
}
