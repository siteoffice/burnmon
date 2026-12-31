//go:build windows

// second_repair_test.go: the repairs of the new look after the blind check of
// the second look. Headless Chrome with made-up data.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/meter"
)

// An upright screen keeps the upright layout at the default width, so Totals
// stands open as its own pane.
func TestUprightAtDefaultWidth(t *testing.T) {
	w, h := windowFor(1080, 1920)
	o := glassOpts{sessions: 2, full: true, frames: true, width: 80, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, w, h, withStrip+`setTimeout(function(){
r.size=q('#glass').getAttribute('data-size');r.frame=String(q('#glass').clientWidth<900);
r.pane=shown('#glass>.gl-totals');r.tab=String(!!q('#glass [data-tab-id="totals"]'));},900);`)
	wantAll(t, r, map[string]string{"size": "tall", "frame": "true", "pane": "true", "tab": "false"})
	if out := os.Getenv("BURNMON_SHOTS"); out != "" {
		page := strings.Replace(glassTestPage(t, o), "</body>", "<script>setTimeout(function(){var d=document,qa=function(s){return d.querySelectorAll(s)},q=function(s){return d.querySelector(s)};"+
			"window.__bdevEnterFakeMode();"+withStrip+"},2000)</script></body>", 1)
		headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", w, h), "--virtual-time-budget=9000",
			"--screenshot="+filepath.Join(out, "m9_upright_w80.png"))
	}
}

// The plan limit and its long line stay inside the pane of the numbers.
func TestPlanLimitInItsPane(t *testing.T) {
	week := &meter.Block{Files: 1, FiveHourPassed: true, Sessions: []meter.SessionFill{},
		SevenDay: &meter.Limit{Pct: 13, WrittenAt: time.Now().Add(-5 * time.Hour).UTC().Format(time.RFC3339)}}
	for _, width := range blindWidths {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w, h := windowFor(width, 864)
			o := glassOpts{sessions: 2, full: true, width: 80, meter: week, look: "glass", theme: "dark", scene: "lanes"}
			r := glassRun(t, o, w, h, `setTimeout(function(){
var p=q('#glass .gl-nums').getBoundingClientRect(),bad=[];
['glLimit','glLimitSub'].forEach(function(id){var b=q('#glass #'+id).getBoundingClientRect();
if(b.top<p.top||b.bottom>p.bottom)bad.push(id+' '+Math.round(b.top)+'-'+Math.round(b.bottom)+' in '+Math.round(p.top)+'-'+Math.round(p.bottom));});
r.bad=bad.join('; ');r.sub=text('#glass #glLimitSub');},900);`)
			wantAll(t, r, map[string]string{"bad": ""})
			has(t, r, "sub", "of your week used")
		})
	}
}

// The headers of Totals stand above their numbers.
func TestTotalsHeadersAboveNumbers(t *testing.T) {
	for _, width := range blindWidths {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w, h := windowFor(width, 864)
			o := glassOpts{sessions: 2, full: true, width: 80, look: "glass", theme: "dark", scene: "lanes"}
			r := glassRun(t, o, w, h, withStrip+`setTimeout(function(){click('#glass [data-tab-id="totals"]');
var right=function(e){var g=document.createRange();g.selectNodeContents(e);return g.getBoundingClientRect().right;};
var head=q('#vendorStripPanel thead tr').cells,row=q('#vendorStrip tr').cells,bad=[];
[1,2,3].forEach(function(i){var d=Math.round(right(head[i])-right(row[i]));if(Math.abs(d)>2)bad.push(head[i].textContent+' '+d);});
r.bad=bad.join('; ');},900);`)
			wantAll(t, r, map[string]string{"bad": ""})
		})
	}
}

// The tab Burn gives the same answer on the plan limit as the numbers do.
func TestBurnTabPlanLimit(t *testing.T) {
	now := time.Now().UTC()
	both := &meter.Block{Files: 1, Sessions: []meter.SessionFill{},
		FiveHour: &meter.Limit{Pct: 38, WrittenAt: now.Add(-2 * time.Minute).Format(time.RFC3339)},
		SevenDay: &meter.Limit{Pct: 13, WrittenAt: now.Add(-5 * time.Hour).Format(time.RFC3339)}}
	none := &meter.Block{Sessions: []meter.SessionFill{}}
	for _, c := range []struct {
		block *meter.Block
		want  []string
	}{
		{both, []string{"Plan limits: 5 hours 38% used", "week 13% used", "5 h old"}},
		{none, []string{"Plan limits: not measured, no meter file of the last 24 hours"}},
	} {
		o := glassOpts{sessions: 2, full: true, meter: c.block, on: []string{"burn"}, look: "glass", theme: "dark", scene: "lanes"}
		r := glassRun(t, o, 1552, 959, `setTimeout(function(){click('#glass [data-tab-id="burn"]');r.burn=text('#pageScroll');},900);`)
		has(t, r, "burn", c.want...)
		lacks(t, r, "burn", "not in the snapshot")
	}
}
