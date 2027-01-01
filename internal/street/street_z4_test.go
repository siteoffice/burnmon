package street

// "What stands out", skill texts as titles, the word for a number without a
// source, and the advice of a smaller model. Made-up data.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
)

const skillText = `Base directory for this skill: C:\made-up\skills\one # One`

// Only a day of the last 30 days stands out, and only against a normal that
// rests on at least 4 earlier days.
func TestStandOutRecentAndMeasured(t *testing.T) {
	var events []schema.Event
	for d := 80; d >= 0; d-- {
		events = append(events, past(d, 100))
	}
	events = append(events, ev("old", at(30, 10, 0), 5000), ev("edge", at(29, 10, 0), 900), ev("new", at(5, 10, 0), 500))
	got := build(events).StandOut
	if want := []string{"2026-06-01", "2026-06-25"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("stand out %v, want %v", got, want)
	}

	young := []schema.Event{past(3, 100), past(2, 100), past(1, 100), ev("a", at(0, 9, 0), 2000)}
	p := build(young)
	if len(p.StandOut) != 0 {
		t.Errorf("three earlier days: %v stands out", p.StandOut)
	}
	if why := day(t, p, 0).Why; why != "20 times a normal day. Few earlier days to compare with." {
		t.Errorf("why: %q", why)
	}
	four := append(young, past(4, 100))
	p = build(four)
	if len(p.StandOut) != 1 || strings.Contains(day(t, p, 0).Why, "Few earlier") {
		t.Errorf("four earlier days: %v, %q", p.StandOut, day(t, p, 0).Why)
	}
}

// A text a skill puts in the chat is never a title: the next stored one counts,
// and else the fixed name.
func TestSkillTextIsNoTitle(t *testing.T) {
	first, second := ev("a", at(0, 9, 0), 100), ev("a", at(0, 9, 5), 100)
	first.Title, second.Title = skillText, "fix the parser"
	if got := day(t, build([]schema.Event{first, second}), 0).Top[0].Title; got != "fix the parser" {
		t.Errorf("title %q", got)
	}
	only := day(t, build([]schema.Event{first}), 0).Top[0].Title
	if only == "" || strings.Contains(only, "skill") {
		t.Errorf("only a skill text: %q", only)
	}
}

// A lane without a number is "not measured"; the reason does not use another
// word for it.
func TestReasonsDoNotSayNotRead(t *testing.T) {
	cloud := ev("c", at(3, 9, 0), 50)
	cloud.Agent = "cowork-cloud"
	cfg := pricing.Defaults()
	for _, src := range []Sources{{}, {CloudPlugin: at(3, 13, 4)}} {
		p := Build([]schema.Event{ev("a", at(20, 9, 0), 10), cloud}, &cfg, now, src)
		for _, why := range day(t, p, 1).NotRead {
			if strings.Contains(strings.ToLower(why), "not read") {
				t.Errorf("reason %q", why)
			}
		}
	}
}

// "A smaller model for simple work" is said only of a model that has a smaller
// one in the price list of its maker, and never of Sonnet or Haiku.
func TestSmallerModelOnlyWhenThereIsOne(t *testing.T) {
	cfg := pricing.Defaults()
	for model, want := range map[string]bool{
		"claude-opus-5-6": true, "claude-fable-5-2": true,
		"claude-sonnet-5-6": false, "claude-sonnet-4-5": false, "claude-haiku-5-5": false, "claude-haiku-4-5-20251001": false,
		"m2": false,
	} {
		e := ev("a", at(1, 9, 0), 100)
		e.Model = model
		said := false
		for _, h := range Helps([]schema.Event{e}, now.Add(time.Minute), &cfg) {
			said = said || h.Title == "A smaller model for simple work"
		}
		if said != want {
			t.Errorf("%s: said %v, want %v", model, said, want)
		}
	}
}
