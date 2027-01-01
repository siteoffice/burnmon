//go:build windows

// glass_totals_test.go holds the tests of the Totals table, the tabs that stay
// in the bar and the full map with seven sessions.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/agentmap"
)

// withStrip paints the made-up tick again with a vendor strip in it.
const withStrip = `var s=JSON.parse(JSON.stringify(window.__fixtureSnap));
var row=function(a,l,t){return {agent:a,agent_label:l,today:t,week:t*3,month:t*9}};
var tools=[['claude-code','Claude Code'],['cowork','Cowork'],['cowork-cloud','Cowork (Cloud)'],['codex','Codex'],['copilot-cli','Copilot CLI'],['copilot-vscode','Copilot in VS Code'],['hermes','Hermes']];
s.vendor_strip={rows:tools.map(function(x,i){return row(x[0],x[1],(i+1)*1000)}),total:row('','',28000),cloud_pull:'ok',cloud_mod:'cloud mod: newest delivery 2030-01-02 03:04',cloud_mod_delivered:true};
window.__fixtureSnap=s;window.__bdevPaintFake(s);
var cells=function(){return Array.prototype.map.call(qa('#vendorStrip tr'),function(e){return Array.prototype.map.call(e.cells,function(c){return c.textContent}).join('/')}).join(';')};
var shown=function(s){var e=q(s);return String(!!e&&e.getClientRects().length>0)};
`

// The tab Totals is the first one. It shows the table of the Classic strip with
// the newest cloud delivery, also when the Classic switch of the strip is off.
func TestTotalsSameAsStrip(t *testing.T) {
	o := glassOpts{sessions: 2, full: true, frames: true, off: []string{"vendor_strip", "burn_30min", "activity", "heatmap", "turn_ticker", "sessions_list"}, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1456, 985, withStrip+`setTimeout(function(){
r.first=q('#glass .gl-tabs [data-tab-id]').textContent;
click('#glass [data-tab-id="totals"]');
r.open=shown('#vendorStripPanel');r.head=text('#glass .gl-totals h3');r.cells=cells();r.note=shown('#vendorStripNote')+' '+text('#vendorStripNote');
r.tools=String(!!q('#glass [data-tab-id="tools"]'));
click('[data-look="classic"]');r.back=String(!!q('#glass #vendorStripPanel'))+' '+String(!!q('#pageScroll #vendorStripPanel'));r.classic=cells();
},900);`)
	wantAll(t, r, map[string]string{"first": "Totals", "open": "true", "head": "Totals", "tools": "false", "back": "false true"})
	has(t, r, "cells", "Total/28K/84K/252K", "Hermes/")
	has(t, r, "note", "true", "newest delivery 2030-01-02 03:04")
	if r["cells"] != r["classic"] {
		t.Errorf("Glass reads %v, Classic %v", r["cells"], r["classic"])
	}
}

// With room, on an upright or a large window, the table stands open as its own
// pane, whole, and the bar has no tab for it.
func TestTotalsOwnPane(t *testing.T) {
	for _, size := range [][2]int{{1080, 1920}, {1440, 1580}, {2576, 1400}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			w, h := windowFor(size[0], size[1])
			r := glassRun(t, glassOpts{sessions: 2, full: true, frames: true, look: "glass", theme: "dark", scene: "lanes"}, w, h, withStrip+`setTimeout(function(){
var p=q('#glass>.gl-totals');r.pane=shown('#glass>.gl-totals');r.tab=String(!!q('#glass [data-tab-id="totals"]'));
r.whole=String(!!p&&p.scrollHeight<=p.clientHeight+1);r.rows=String(qa('#glass>.gl-totals tbody tr').length);},900);`)
			wantAll(t, r, map[string]string{"pane": "true", "tab": "false", "whole": "true", "rows": "8"})
		})
	}
}

// A tab that is ticked stays in the bar: grey, with the reason, when the Classic
// layout has its parts off.
func TestTabsStayGrey(t *testing.T) {
	off := []string{"activity", "heatmap", "turn_ticker", "process_groups", "processes"}
	r := glassRun(t, glassOpts{sessions: 0, full: true, off: off, look: "glass", theme: "dark", scene: "lanes"}, 1456, 985, `
['activity','turns','programs'].forEach(function(id){var b=q('#glass [data-tab-id="'+id+'"]');r[id]=b?b.disabled+' '+b.title:'missing';
if(b)b.click();});r.tab=q('#glass').getAttribute('data-tab');r.laptop=String(q('#glass [data-tab-id="now"]').disabled);`)
	has(t, r, "activity", "true", "Activity", "Heatmap", "Classic")
	has(t, r, "turns", "true", "Turn ticker", "Classic")
	has(t, r, "programs", "true", "Process groups", "Processes")
	wantAll(t, r, map[string]string{"laptop": "false"})
	if r["tab"] == "activity" || r["tab"] == "turns" || r["tab"] == "programs" {
		t.Errorf("a grey tab opened: %v", r["tab"])
	}
}

// A saved list from before Totals keeps its order and its choices.
func TestTabsSavedWithTools(t *testing.T) {
	dir := t.TempDir()
	if err := saveTabs(dir, "waits,now,-burn"); err != nil {
		t.Fatal(err)
	}
	for saved, want := range map[string]string{"waits,tools,-now": "waits,-now", "-tools,burn": "burn", "tools": ""} {
		if err := os.WriteFile(viewStatePath(dir), []byte(`{"tabs":"`+saved+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := loadTabs(dir); got != want {
			t.Errorf("%q loads as %q, want %q", saved, got, want)
		}
	}
}

// With BURNMON_SHOTS set to a folder: the totals, the laptop and the grey tabs.
func TestTotalsShots(t *testing.T) {
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("set BURNMON_SHOTS to a folder to write screenshots")
	}
	off := []string{"activity", "heatmap", "turn_ticker", "process_groups", "processes"}
	for _, size := range [][2]int{{1536, 864}, {960, 900}, {1080, 1920}} {
		for _, tab := range []string{"totals", "now"} {
			page := glassTestPage(t, glassOpts{sessions: 3, full: true, frames: true, frameMS: 100, off: off, look: "glass", theme: "dark", scene: "lanes"})
			page = strings.Replace(page, "</body>", "<script>setTimeout(function(){var d=document,qa=function(s){return d.querySelectorAll(s)},q=function(s){return d.querySelector(s)};"+
				"window.__bdevEnterFakeMode();"+withStrip+"setTimeout(function(){var b=q('#glass [data-tab-id=\""+tab+"\"]');if(b)b.click()},600)},2000)</script></body>", 1)
			headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", size[0], size[1]), "--virtual-time-budget=9000",
				"--screenshot="+filepath.Join(out, fmt.Sprintf("m5_%s_%dx%d.png", tab, size[0], size[1])))
		}
	}
}

// Seven sessions with their context bars stand in the full map without a scroll.
func TestMapSeven(t *testing.T) {
	l := agentmap.Layout{Columns: []string{"Tool", "Session", "Subagents", "You"}, ColumnNotes: []string{"", "", "", ""},
		Lines: []agentmap.Line{}, Frames: []agentmap.Frame{{ID: "g", Kind: "project", Label: "a made-up project"}}, Idle: []agentmap.Idle{}, Notes: []string{}}
	l.Boxes = []agentmap.Box{{ID: "harness:a", Kind: "harness", Title: "Claude Code", Column: 0, Facts: []agentmap.Fact{}},
		{ID: "you", Kind: "you", Title: "You", Column: 3, Facts: []agentmap.Fact{}}}
	for i := 0; i < 7; i++ {
		id := fmt.Sprintf("session:v:fixture-%02d", i)
		l.Boxes = append(l.Boxes, agentmap.Box{ID: id, Kind: "session", Title: "Made-up session", Wait: "blocked", WaitsOnYou: true, Pill: "needs you",
			Line: "11 min ago", Tool: "Read", Group: "g", Column: 1, Row: i, Facts: []agentmap.Fact{}})
		l.Lines = append(l.Lines, agentmap.Line{From: id, To: "you", Word: "waits", Style: "solid", You: true})
	}
	l.Counts = agentmap.Counts{Sessions: 7, Waiting: 7}
	b, err := json.Marshal(agentMapPayload{Source: "live", Status: "ok", Layout: l})
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range blindWidths {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w, h := windowFor(width, 864)
			r := glassRun(t, glassOpts{sessions: 7, full: true, look: "glass", theme: "dark", scene: "lanes"}, w, h, openMap(string(b))+`
setTimeout(function(){var s=q('#mapScroll');
r.nodes=String(qa('#mapStage .gl-node').length);r.bars=String(qa('#mapStage .gl-node .bar').length);
r.over=String(s.scrollHeight-s.clientHeight);r.wide=String(s.scrollWidth-s.clientWidth);
var cut=[];Array.prototype.forEach.call(qa('#mapStage .gl-node'),function(e){if(e.scrollHeight>e.clientHeight+1)cut.push(e.getAttribute('data-box'))});r.cut=cut.join(' ');},400);`)
			wantAll(t, r, map[string]string{"nodes": "9", "bars": "7", "cut": ""})
			if out := os.Getenv("BURNMON_SHOTS"); out != "" {
				page := glassTestPage(t, glassOpts{sessions: 7, full: true, look: "glass", theme: "dark", scene: "lanes"})
				page = strings.Replace(page, "</body>", "<script>setTimeout(function(){var d=document,key=function(k){d.body.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}))};"+
					"window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap);"+openMap(string(b))+"},2000)</script></body>", 1)
				headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", w, h), "--virtual-time-budget=9000",
					"--screenshot="+filepath.Join(out, fmt.Sprintf("m5_map7_%d.png", width)))
			}
			for _, k := range []string{"over", "wide"} {
				if v := fmt.Sprint(r[k]); v != "0" && v != "1" {
					t.Errorf("the map scrolls, %s by %v px", k, v)
				}
			}
		})
	}
}
