//go:build windows

// glass_blind_test.go: what the three apps side by side showed to be wrong in
// Glass, at 1536 and 960 wide. All data is made up.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/agentmap"
	"burnmon/internal/waitlist"
)

var blindWidths = []int{1536, 960}

// The bar: Settings and More are the app's own buttons, so they stand before
// Theme and Full screen ends the bar. The settings panel stays inside the frame.
// No line under a number is cut, and the two token figures say their minutes.
func TestGlassBarPanelAndNumbers(t *testing.T) {
	t.Parallel()
	for _, width := range blindWidths {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w, h := windowFor(width, 864)
			r := glassRun(t, glassOpts{sessions: 8, full: true, width: 80, look: "glass", theme: "dark", scene: "lanes"}, w, h, `
setTimeout(function(){
  var x=function(s){return q(s).getBoundingClientRect().left};
  r.order=String(x('#glSettings')<x('#glTheme')&&x('#glTheme')<x('#glass .zf-full'));
  var cut=[];Array.prototype.forEach.call(qa('#glass .gl-nums .s'),function(e){if(e.scrollWidth>e.clientWidth+1||e.scrollHeight>e.clientHeight+1)cut.push(e.textContent)});
  var n=q('#glass .gl-nums');if(n.scrollHeight>n.clientHeight+1)cut.push('the row of numbers, by '+(n.scrollHeight-n.clientHeight));
  r.cut=cut.join('; ');r.rate=text('#glTokSub');r.head=text('#glass .gl-head');
  q('#glSettings').click();
  setTimeout(function(){var p=q('#secSettings').getBoundingClientRect(),b=q('#glass .gl-top').getBoundingClientRect();
    r.panel=String(p.right<=b.right+1&&p.left>=b.left-1);r.where=Math.round(p.left)+'-'+Math.round(p.right)+' bar '+Math.round(b.left)+'-'+Math.round(b.right);},300);
},400);`)
			for k, v := range map[string]string{"order": "true", "cut": "", "panel": "true"} {
				if r[k] != v {
					t.Errorf("%s = %v, want %q (%v)", k, r[k], v, r["where"])
				}
			}
			has(t, r, "rate", "last ", " min")
			has(t, r, "head", "tokens, last 30 min")
		})
	}
}

// Lanes: the picture takes the room, with the names in at most two rows under
// their lanes. Crew: a robot says whose it is, not a number only.
func TestGlassLanesFillAndCrewNames(t *testing.T) {
	t.Parallel()
	for _, width := range blindWidths {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w, h := windowFor(width, 864)
			r := glassRun(t, glassOpts{sessions: 8, full: true, assets: true, frames: true, width: 80, look: "glass", theme: "dark", scene: "lanes"}, w, h, `
setTimeout(function(){
  var stage=q('#glass .gl-stage').getBoundingClientRect(),pic=q('#glass .gl-3d').getBoundingClientRect(),tops={};
  Array.prototype.forEach.call(qa('#glass .gl-labels .lb'),function(e){tops[Math.round(e.getBoundingClientRect().top)]=1});
  r.rows=String(Object.keys(tops).length<=2);r.fill=String(pic.height>=stage.height*.7);r.share=Math.round(100*pic.height/stage.height)+' percent, '+Object.keys(tops).length+' rows';
  key('c');
  var tries=0;
  setTimeout(function look(){
    var l=qa('#glass .gl-labels [data-at^="r"]'),none=[],over=[],b=[],spots={};
    // The names are placed by a screen frame, which comes late on a busy laptop.
    Array.prototype.forEach.call(l,function(e){if(e.style.transform)spots[e.style.transform]=1});
    if(Object.keys(spots).length<2&&tries++<8){setTimeout(look,100);return}
    // The titles stand under the boxes, one for each robot.
    var names=qa('#glass .gl-labels .box .nm');
    if(names.length!==l.length)none.push(names.length+' titles');
    Array.prototype.forEach.call(names,function(n){if(!n.textContent.trim()||n.getBoundingClientRect().width<20)none.push(n.textContent)});
    Array.prototype.forEach.call(l,function(e){if(getComputedStyle(e).visibility==='visible')b.push(e.getBoundingClientRect())});
    b.forEach(function(a,i){b.slice(i+1).forEach(function(c){if(a.left<c.right-1&&c.left<a.right-1&&a.top<c.bottom-1&&c.top<a.bottom-1)over.push(i)})});
    r.robots=String(l.length);r.none=none.join(',');r.over=over.join(',');
    r.seen=String(b.length);
  },200);
},400);`)
			for k, v := range map[string]string{"rows": "true", "fill": "true", "robots": "8", "seen": "8", "none": "", "over": ""} {
				if r[k] != v {
					t.Errorf("%s = %v, want %q (%v)", k, r[k], v, r["share"])
				}
			}
		})
	}
}

// The full map shows five sessions and their helpers without scrolling.
func TestGlassMapFitsFiveSessions(t *testing.T) {
	t.Parallel()
	for _, width := range blindWidths {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w, h := windowFor(width, 864)
			r := glassRun(t, glassOpts{sessions: 5, full: true, look: "glass", theme: "dark", scene: "lanes"}, w, h, openMap(fiveSessionMap(t))+`
setTimeout(function(){var s=q('#mapScroll'),n=qa('#mapStage .gl-node');
  r.nodes=String(n.length);r.over=String(s.scrollHeight-s.clientHeight);r.fits=String(s.scrollHeight<=s.clientHeight+1);},400);`)
			if r["nodes"] != "9" || r["fits"] != "true" {
				t.Errorf("%v boxes, too high by %v px", r["nodes"], r["over"])
			}
		})
	}
}

// The map counts sessions and the red number counts decisions: where the two
// differ, the map says both.
func TestGlassMapSaysWhatItCounts(t *testing.T) {
	t.Parallel()
	tree := t.TempDir()
	var rows []map[string]string
	for i := 0; i < 5; i++ {
		rows = append(rows, map[string]string{"kind": "ask", "group": "waiting", "project": "demo", "title": fmt.Sprintf("Made-up %d", i)})
	}
	b, err := json.Marshal(map[string]any{"checked_at": time.Now().Format(time.RFC3339), "rows": rows})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tree, waitlist.FileName), b, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, width := range blindWidths {
		w, h := windowFor(width, 864)
		r := glassRun(t, glassOpts{sessions: 2, full: true, tree: tree, look: "glass", theme: "dark", scene: "lanes"}, w, h, openMap(fiveSessionMap(t))+`
setTimeout(function(){r.head=text('#mapCount');r.red=text('#glNeed');},400);`)
		has(t, r, "head", "3 sessions need you", fmt.Sprintf("%v decisions in all", r["red"]))
	}
}

// Station in the scene: the deck stands below the counts, and the robots carry
// a name without a hover.
func TestGlassStationNamesAndRoom(t *testing.T) {
	t.Parallel()
	for _, width := range blindWidths {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w, h := windowFor(width, 864)
			r := glassRun(t, glassOpts{sessions: 5, full: true, assets: true, frames: true, frameMS: 100, station: true, look: "glass", theme: "dark", scene: "station"}, w, h, `
setTimeout(function(){var cv=q('#glass canvas.bms-canvas'),hud=q('#glass .bms-hud');
  if(!cv){r.names='no station';return}
  r.names=String(+cv.getAttribute('data-names')>0);
  r.room=String(+cv.getAttribute('data-deck')>=hud.getBoundingClientRect().bottom-cv.getBoundingClientRect().top);
  r.where='deck at '+cv.getAttribute('data-deck')+', counts end at '+Math.round(hud.getBoundingClientRect().bottom-cv.getBoundingClientRect().top)+', names '+cv.getAttribute('data-names');},900);`)
			if r["names"] != "true" || r["room"] != "true" {
				t.Errorf("names %v, room %v: %v", r["names"], r["room"], r["where"])
			}
		})
	}
}

// With BURNMON_SHOTS set to a folder: the map of five sessions and the station
// as pictures. A headless screenshot leaves the station's canvas black, so the
// canvas itself is read and written out.
func TestGlassBlindShots(t *testing.T) {
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("set BURNMON_SHOTS to a folder to write screenshots")
	}
	only := os.Getenv("BURNMON_SHOTS_ONLY")
	w, h := windowFor(1536, 864)
	if strings.Contains("station", only) {
		r := glassRun(t, glassOpts{sessions: 5, full: true, assets: true, frames: true, frameMS: 100, station: true, look: "glass", theme: "dark", scene: "station"}, w, h, `
setTimeout(function(){var cv=q('#glass canvas.bms-canvas');r.png=cv?cv.toDataURL('image/png'):'';},900);`)
		url, _ := r["png"].(string)
		b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(url, "data:image/png;base64,"))
		if err != nil || len(b) == 0 {
			t.Fatalf("no canvas: %v", err)
		}
		if err := os.WriteFile(filepath.Join(out, "blind_station_canvas_1536x864.png"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Contains("map", only) {
		page := glassTestPage(t, glassOpts{sessions: 5, full: true, look: "glass", theme: "dark", scene: "lanes"})
		page = strings.Replace(page, "</body>", `<script>setTimeout(function(){function key(k){document.body.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}))}
window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap);`+openMap(fiveSessionMap(t))+`},2000)</script></body>`, 1)
		headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", w, h), "--virtual-time-budget=9000",
			"--screenshot="+filepath.Join(out, "blind_map_dark_1536x864.png"))
	}
}

// fiveSessionMap is the map of the made-up set of the blind check: one tool,
// five sessions, two helpers and You.
func fiveSessionMap(t *testing.T) string {
	t.Helper()
	box := func(id, kind, title, wait string, col, row int) agentmap.Box {
		return agentmap.Box{ID: id, Kind: kind, Title: title, Wait: wait, WaitsOnYou: wait == "blocked", Pill: "needs you", Line: "11 min ago", Tool: "Read", Column: col, Row: row, Facts: []agentmap.Fact{}}
	}
	l := agentmap.Layout{Columns: []string{"Tool", "Session", "Subagents", "You"}, ColumnNotes: []string{"", "", "", ""},
		Boxes: []agentmap.Box{box("harness:a", "harness", "Claude Code", "", 0, 0), box("you", "you", "You", "", 3, 0),
			box("subagent:1", "sub", "code-reviewer", "working", 2, 0), box("subagent:2", "sub", "Explore", "working", 2, 1)},
		Lines: []agentmap.Line{}, Frames: []agentmap.Frame{}, Idle: []agentmap.Idle{}, Notes: []string{}}
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("session:v:map-%d", i)
		b := box(id, "session", fmt.Sprintf("Made-up session %d", i), "blocked", 1, i)
		b.Group = "g"
		l.Boxes = append(l.Boxes, b)
		l.Lines = append(l.Lines, agentmap.Line{From: id, To: "you", Word: "waits", Style: "solid", You: true})
	}
	l.Frames = append(l.Frames, agentmap.Frame{ID: "g", Kind: "project", Label: "a made-up project"})
	l.Counts = agentmap.Counts{Sessions: 5, Subagents: 2, Waiting: 3, YourTurn: 2}
	b, err := json.Marshal(agentMapPayload{Source: "live", Status: "ok", Layout: l})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
