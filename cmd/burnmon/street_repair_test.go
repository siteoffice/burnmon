package main

// Street and Will it last after the blind check of the second look. Made-up
// data.

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/schema"
)

// On an upright screen the names stand right under the street.
func TestNamesStayNearTheStreet(t *testing.T) {
	const script = `var lbs=document.getElementById('st_lbs');
var top=Math.min.apply(null,[].map.call(lbs.querySelectorAll('.lb'),function(e){return e.getBoundingClientRect().top;}));
return String(Math.round(top-lbs.getAttribute('data-base')));`
	page := madeUpPage(t, 90, "dark")
	for _, c := range [][2]int{{960, 1700}, {1080, 1920}, {1536, 864}} {
		streetShot(t, page, "street", c[0], c[1])
		got := probe(t, page, c[0], c[1], script)
		if gap, err := strconv.Atoi(got); err != nil || gap < -1 || gap > 40 {
			t.Errorf("%v: the names start %s px under the row of the chosen day", c, got)
		}
	}
}

// The tool that made a day big stands first on the day card, in view, and the
// three sessions of "Why this day" stay.
func TestDayCardShowsItsBigTool(t *testing.T) {
	const script = `var tools=document.getElementById('st_tools'),first=tools.querySelector('.tr');
var box=tools.getBoundingClientRect(),r=first.getBoundingClientRect(),why=document.getElementById('st_whybody');
return [first.firstChild.textContent,r.bottom<=box.bottom+1,why.querySelectorAll('[data-sid]').length].join(',');`
	_, a, st := madeUp(t, 90, "dark")
	if err := st.UpsertEvents([]schema.Event{{Vendor: "openai", Agent: "codex", SessionID: "big", RequestID: "1",
		At: time.Now(), Model: "gpt-5-codex", Input: 90_000_000}}); err != nil {
		t.Fatal(err)
	}
	if got := probe(t, pageOf(t, a, st, "dark", false, 0), 1536, 864, script); got != "Codex,true,3" {
		t.Errorf("first tool, in view, sessions: %q", got)
	}
}

// Will it last says what helps, right of the line (under it when narrow),
// without a cut.
func TestLastSaysWhatHelps(t *testing.T) {
	const script = `bmPage.go('last');var el=function(i){return document.getElementById(i);};
var s=el('lw_helps').closest('section'),r=s.getBoundingClientRect(),line=el('lw_graph').closest('section').getBoundingClientRect();
var wide=innerWidth>1000;
return [s.querySelector('h2').textContent,wide?r.left>=line.right:r.top>=line.bottom,s.scrollHeight<=s.clientHeight+1&&(!wide||r.bottom<=innerHeight),el('lw_helps').textContent].join('|');`
	_, a, st := madeUp(t, 90, "dark")
	// One model with a smaller one beside it took most of the week.
	if err := st.UpsertEvents([]schema.Event{{Vendor: "anthropic", Agent: "claude-code", SessionID: "big", RequestID: "1",
		At: time.Now(), Model: "claude-opus-4-6", Input: 900_000_000}}); err != nil {
		t.Fatal(err)
	}
	page := pageOf(t, a, st, "dark", false, 0)
	for _, c := range [][2]int{{960, 1000}, {1536, 864}, {1280, 720}} {
		streetShot(t, page, "last", c[0], c[1])
		p := strings.SplitN(probe(t, page, c[0], c[1], script), "|", 4)
		if len(p) != 4 || p[0] != "What helps" || p[1] != "true" || p[2] != "true" || !strings.Contains(p[3], "percent of the last 7 days") {
			t.Errorf("%v: %q", c, p)
		}
	}
}
