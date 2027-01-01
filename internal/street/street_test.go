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

// past is one turn of n tokens on the day daysAgo.
func past(daysAgo int, n int64) schema.Event {
	return ev(fmt.Sprintf("old%d", daysAgo), at(daysAgo, 9, 0), n)
}

// TestWhyWeekday: four same weekdays in 8 weeks give normal as their middle
// value; with three it is the middle of all active days of four weeks. now is
// a Tuesday.
func TestWhyWeekday(t *testing.T) {
	today := ev("a", at(0, 9, 0), 240)
	four := []schema.Event{today, past(7, 100), past(14, 100), past(35, 100), past(56, 100), past(1, 10), past(2, 10), past(3, 10)}
	d := day(t, build(four), 0)
	if d.Why != "2.4 times a normal Tuesday." || d.Times != 2.4 {
		t.Errorf("four Tuesdays: %q %v", d.Why, d.Times)
	}
	// 63 days back is outside the 8 weeks.
	three := []schema.Event{today, past(7, 100), past(14, 100), past(63, 100), past(1, 10), past(2, 10), past(3, 10)}
	if d = day(t, build(three), 0); d.Why != "24 times a normal day." {
		t.Errorf("three Tuesdays: %q", d.Why)
	}
	if d = day(t, build([]schema.Event{today}), 0); d.Why != "No earlier day to compare with." || d.Times != 0 {
		t.Errorf("first day: %q %v", d.Why, d.Times)
	}
	if d = day(t, build([]schema.Event{ev("a", at(0, 9, 0), 40), past(1, 100)}), 0); d.Why != "0.4 times a normal day. Few earlier days to compare with." {
		t.Errorf("low day: %q", d.Why)
	}
}

// TestWhyBiggest: the three biggest sessions with title, project and share; a
// helper counts for its parent.
func TestWhyBiggest(t *testing.T) {
	in := func(sid string, n int64, project string) schema.Event {
		e := ev(sid, at(0, 9, 0), n)
		e.Project = project
		return e
	}
	helper := in("agent-1", 20, `C:\w\other`)
	helper.ParentID, helper.Title = "a", "helper title"
	d := day(t, build([]schema.Event{in("a", 30, `C:\w\burnmon`), helper, in("b", 25, "/home/x/site"),
		in("c", 15, ""), in("d", 10, "p"), past(1, 1)}), 0)
	want := []Part{
		{ID: "a", Title: "title a", Project: "burnmon", Pct: 50},
		{ID: "b", Title: "title b", Project: "site", Pct: 25},
		{ID: "c", Title: "title c", Project: "no project", Pct: 15},
	}
	if fmt.Sprint(d.Top) != fmt.Sprint(want) || d.Sessions != 4 {
		t.Errorf("%d sessions, top %+v", d.Sessions, d.Top)
	}
	if d.Project != "burnmon" || d.ProjectPct != 50 {
		t.Errorf("biggest project %q %d", d.Project, d.ProjectPct)
	}
}

func TestWhyCause(t *testing.T) {
	model := func(sid, m string, n int64) schema.Event {
		e := ev(sid, at(0, 9, 0), n)
		e.Model = m
		return e
	}
	long := func(sid string, turns int, cached int64) []schema.Event {
		var out []schema.Event
		for i := range turns {
			e := model(sid, []string{"m1", "m2"}[i%2], 100-cached)
			e.At = e.At.Add(time.Duration(i) * time.Second)
			e.RequestID = fmt.Sprint(i)
			c := cached
			e.CacheRead = &c
			out = append(out, e)
		}
		return out
	}
	helper := model("agent-1", "m2", 40)
	helper.ParentID = "a"
	sameModel := helper
	sameModel.Model = "m1"
	cases := []struct {
		name   string
		events []schema.Event
		cause  string
	}{
		{"one model", []schema.Event{model("a", "m1", 70), model("b", "m2", 30)}, "One model took 70 percent: m1."},
		{"a long session wins over one model", append(long("a", 100, 80), model("b", "m1", 100000)), "A long session read its own text again: 100 turns, 80 percent from cache."},
		{"subagents win over one model", []schema.Event{model("a", "m1", 60), sameModel}, "Subagents took 40 percent."},
		{"long session", long("a", 100, 80), "A long session read its own text again: 100 turns, 80 percent from cache."},
		{"99 turns are not long", long("a", 99, 80), ""},
		{"79 percent is not enough", long("a", 100, 79), ""},
		{"subagents", []schema.Event{model("a", "m1", 60), helper}, "Subagents took 40 percent."},
		{"none holds", []schema.Event{model("a", "m1", 50), model("b", "m2", 50)}, ""},
	}
	for _, c := range cases {
		if d := day(t, build(c.events), 0); d.Cause != c.cause {
			t.Errorf("%s: %q, want %q", c.name, d.Cause, c.cause)
		}
	}
}

func TestQuietDay(t *testing.T) {
	two := []schema.Event{ev("a", at(0, 9, 0), 70), ev("b", at(0, 12, 0), 30)}
	for _, c := range []struct {
		before int64
		normal bool
	}{{100, true}, {149, true}, {67, true}, {66, false}, {151, false}} {
		earlier := []schema.Event{past(1, c.before), past(2, c.before), past(3, c.before), past(4, c.before)}
		d := day(t, build(append(earlier, two...)), 0)
		if got := d.Why == "A normal day."; got != c.normal {
			t.Errorf("against %d: %q", c.before, d.Why)
		}
		if c.normal && (len(d.Top) != 1 || d.Top[0].Title != "title a" || d.Cause != "") {
			t.Errorf("against %d: top %+v, cause %q", c.before, d.Top, d.Cause)
		}
	}
	for ago, want := range map[int]string{3: "Not measured. The store starts on 28 June 2026.", 1: "No turns are stored for this day."} {
		if d := day(t, build([]schema.Event{ev("a", at(2, 9, 0), 10)}), ago); d.Why != want || d.Top != nil {
			t.Errorf("%d days ago: %q", ago, d.Why)
		}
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

// TestStandOutHighestFirst: the three days highest against normal, from 1.5
// times.
func TestStandOutHighestFirst(t *testing.T) {
	events := []schema.Event{past(20, 100), past(19, 100), past(18, 100), past(17, 100), ev("a", at(3, 9, 0), 200),
		ev("b", at(2, 9, 0), 900), ev("c", at(1, 9, 0), 1000), ev("d", at(0, 9, 0), 300)}
	got := build(events).StandOut
	want := []string{"2026-06-29", "2026-06-28", "2026-06-30"}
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
	d := day(t, build([]schema.Event{night}), 1)
	if len(d.Top) != 1 || d.Top[0].Title != "lane-a night turn 09:00" {
		t.Errorf("top = %+v", d.Top)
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
	if why := day(t, delivered, 1).NotRead[lane]; why != "The plugin delivered nothing since 27 June 13:04." {
		t.Fatalf("a later day: %q", why)
	}
	nothing := Build(events, &cfg, now, Sources{})
	if !strings.Contains(nothing.CloudLine, "not measured") || !strings.HasPrefix(day(t, nothing, 1).NotRead[lane], "The plugin delivers nothing") {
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

// TestHelps: what helps names the rules that hold over the last 7 days of the
// Claude plan, with their share, and nothing from older days or other tools.
func TestHelps(t *testing.T) {
	cfg := pricing.Defaults()
	texts := func(events []schema.Event) (out string) {
		for _, h := range Helps(events, now, &cfg) {
			out += h.Title + ": " + h.Text + "\n"
		}
		return out
	}
	helper := ev("agent-1", at(1, 10, 0), 40)
	helper.ParentID = "a"
	codex := ev("c", at(1, 11, 0), 100000)
	codex.Agent, codex.Model = "codex", "gpt-5-codex"
	main := ev("a", at(1, 9, 0), 60)
	main.Model, helper.Model = "claude-opus-4-6", "claude-opus-4-6"
	got := texts([]schema.Event{main, helper, codex, ev("old", at(8, 9, 0), 100000)})
	for _, want := range []string{"Fewer subagents: Subagents took 40 percent of the last 7 days.",
		"A smaller model for simple work: claude-opus-4-6 took 100 percent of the last 7 days."} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	var long []schema.Event
	for i := range longTurns {
		e := ev("a", at(1, 9, 0).Add(time.Duration(i)*time.Second), 20)
		read := int64(80)
		e.CacheRead = &read
		long = append(long, e)
	}
	if got = texts(long); !strings.Contains(got, "A new session for a new task: 1 long session read its own text again. It took 100 percent of the last 7 days.") {
		t.Errorf("long: %q", got)
	}
	other := ev("b", at(1, 9, 0), 50)
	other.Model = "m2"
	if got = texts([]schema.Event{ev("a", at(1, 9, 0), 50), other}); got != "Nothing stands out: No rule holds for the last 7 days.\n" {
		t.Errorf("no rule: %q", got)
	}
	if got = texts([]schema.Event{ev("old", at(8, 9, 0), 10)}); got != "Not measured: No Claude turns in the last 7 days.\n" {
		t.Errorf("no turns: %q", got)
	}
}
