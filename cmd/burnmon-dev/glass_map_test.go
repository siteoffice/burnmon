//go:build windows

// glass_map_test.go: the full map in Glass, the movement with the mouse and a
// name on every lane. All data is made up.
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

// madeUpMap is a map with three sessions of two tools. With helpers it has a
// helper under the working session, without them that column is empty.
func madeUpMap(t *testing.T, helpers bool) string {
	t.Helper()
	box := func(id, kind, title, wait string, col, row int) agentmap.Box {
		return agentmap.Box{ID: id, Kind: kind, Title: title, Wait: wait, WaitsOnYou: wait == "blocked", Pill: "pill " + id, Line: "made-up line", Column: col, Row: row, Facts: []agentmap.Fact{}}
	}
	line := func(from, to string) agentmap.Line {
		return agentmap.Line{From: from, To: to, Word: "starts", Style: "solid"}
	}
	l := agentmap.Layout{
		Columns:     []string{"Tool", "Session", "Subagents", "Programs and servers", "You"},
		ColumnNotes: []string{"", "", "", "", ""},
		Boxes: []agentmap.Box{
			box("harness:a", "harness", "Claude Code", "", 0, 0), box("harness:b", "harness", "Codex", "", 0, 1),
			box("session:v:fixture-00", "session", "Working session", "working", 1, 0),
			box("session:v:fixture-01", "session", "Asking session", "blocked", 1, 1),
			box("session:v:fixture-02", "session", "Quiet session", "done", 1, 2),
			box("tool:go", "tool", "go test", "", 3, 0),
			box("you", "you", "You", "", 4, 0),
		},
		Lines: []agentmap.Line{
			line("harness:a", "session:v:fixture-00"), line("harness:a", "session:v:fixture-01"), line("harness:b", "session:v:fixture-02"),
			line("session:v:fixture-00", "tool:go"), line("session:v:fixture-01", "you"),
		},
		Frames: []agentmap.Frame{}, Idle: []agentmap.Idle{}, Notes: []string{},
	}
	if helpers {
		l.Columns[2] = "Subagents"
		l.Boxes = append(l.Boxes, box("subagent:1", "sub", "Made-up helper", "working", 2, 0))
		l.Lines = append(l.Lines, line("session:v:fixture-00", "subagent:1"))
	} else {
		l.ColumnNotes[2] = "none in this window"
	}
	b, err := json.Marshal(agentMapPayload{Source: "live", Status: "ok", Layout: l})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func openMap(payload string) string {
	return `window.bdevAgentMap=function(){return Promise.resolve(` + payload + `)};key('m');`
}

// Glass draws the full map in columns: an empty one folds away, the others take
// the whole width and their rows the whole height.
func TestMapFoldsEmptyColumns(t *testing.T) {
	t.Parallel()
	for _, helpers := range []bool{false, true} {
		want := "Tool,Session,Programs and servers,You"
		if helpers {
			want = "Tool,Session,Subagents,Programs and servers,You"
		}
		w, h := windowFor(1440, 890)
		r := glassRun(t, glassOpts{sessions: 3, full: true, look: "glass", theme: "dark", scene: "lanes"}, w, h, openMap(madeUpMap(t, helpers))+`
setTimeout(function(){
  var plane=q('#mapStage .gl-plane').getBoundingClientRect(),area=q('#mapScroll').getBoundingClientRect();
  var cols=qa('#mapStage .gl-col');
  r.heads=Array.prototype.map.call(qa('#mapStage .gl-plane h3'),function(e){return e.textContent}).join(',');
  r.nodes=String(qa('#mapStage .gl-node').length);r.robots=String(qa('#mapStage .gl-node svg.gl-bot').length);
  r.wide=String(cols[0].getBoundingClientRect().left-plane.left<40&&plane.right-cols[cols.length-1].getBoundingClientRect().right<40&&plane.width>area.width*.95);
  var s=Array.prototype.map.call(cols[1].querySelectorAll('.gl-node'),function(e){return e.getBoundingClientRect()});
  r.tall=String((s[s.length-1].bottom-s[0].top)/area.height>.6);
  r.links=String(qa('#mapStage .gl-links path.gl-line').length);
  r.old=String(qa('#mapStage .mapbox').length);
  var card=getComputedStyle(q('#mapStage .gl-node'));
  r.look=String(card.backgroundImage.indexOf('gradient')>=0&&card.color!==getComputedStyle(q('#mapStage .gl-node span.m')).color);
  r.paint=String(getComputedStyle(q('#mapStage .gl-links path.gl-line.work')).stroke!=='none');
  r.bot=String(Array.prototype.every.call(qa('#mapStage .gl-hd'),function(h){var s=h.querySelector('svg');return !s||s.getBoundingClientRect().right<=h.querySelector('b').getBoundingClientRect().left+1&&s.getBoundingClientRect().left>=h.getBoundingClientRect().left-1}));
  var one=q('#mapStage [data-box="session:v:fixture-01"]');r.need=String(one.classList.contains('need'));one.click();
  r.panel=text('#mapPanel');
  r.names=Array.prototype.map.call(qa('#mapStage .gl-node b'),function(e){return e.textContent}).join('|');
},300);`)
		boxes := 7
		if helpers {
			boxes = 8
		}
		for k, v := range map[string]string{"heads": want, "nodes": fmt.Sprint(boxes), "robots": map[bool]string{false: "3", true: "4"}[helpers],
			"wide": "true", "tall": "true", "links": fmt.Sprint(boxes - 2), "old": "0", "need": "true", "look": "true", "paint": "true", "bot": "true"} {
			if r[k] != v {
				t.Errorf("helpers %v: %s = %v, want %s", helpers, k, r[k], v)
			}
		}
		has(t, r, "panel", "Second sample task")
		has(t, r, "names", "Sample task about a parser", "Second sample task", "Write a sample note")
		lacks(t, r, "names", "Asking session")
	}
}

// A link moves only where work goes on. The map tilts with the mouse, and the
// setting Movement off stops both. Classic keeps the old map.
func TestMapLinksMoveOnlyWithWork(t *testing.T) {
	t.Parallel()
	body := openMap(madeUpMap(t, true)) + `
setTimeout(function(){
  r.run=Array.prototype.map.call(qa('#mapStage path.gl-run'),function(e){return e.getAttribute('data-to')}).sort().join(',');
  var p=q('#mapStage path.gl-run');r.anim=getComputedStyle(p).animationName;
  var a=q('#mapScroll'),b=a.getBoundingClientRect();
  a.dispatchEvent(new PointerEvent('pointermove',{bubbles:true,clientX:b.right-1,clientY:b.bottom-1}));
  r.tilt=q('#mapStage .gl-plane').style.transform;
  a.dispatchEvent(new PointerEvent('pointerleave'));r.back=q('#mapStage .gl-plane').style.transform;
},400);`
	o := glassOpts{sessions: 3, full: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1440, 890, body)
	for k, v := range map[string]string{"run": "session:v:fixture-00,subagent:1,tool:go", "back": ""} {
		if r[k] != v {
			t.Errorf("%s = %v, want %s", k, r[k], v)
		}
	}
	if r["anim"] == "none" {
		t.Error("a working link does not move")
	}
	has(t, r, "tilt", "rotateY(2.5deg)", "rotateX(-2deg)")
	o.still = true
	r = glassRun(t, o, 1440, 890, body)
	if r["anim"] != "none" || r["tilt"] != "" {
		t.Errorf("movement off: animation %v, tilt %v", r["anim"], r["tilt"])
	}
	o.look, o.still = "classic", false
	r = glassRun(t, o, 1440, 890, openMap(madeUpMap(t, true))+
		`setTimeout(function(){r.old=String(qa('#mapStage .mapbox').length);r.neu=String(qa('#mapStage .gl-node').length);},300);`)
	if r["old"] != "8" || r["neu"] != "0" {
		t.Errorf("Classic draws %v old boxes and %v new ones", r["old"], r["neu"])
	}
}

// A moved mouse turns the camera of the lanes; with Movement off it does not.
func TestGlassMouseMovesTheScene(t *testing.T) {
	t.Parallel()
	for _, still := range []bool{false, true} {
		r := glassRun(t, glassOpts{sessions: 3, full: true, assets: true, frames: true, still: still, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, `
setTimeout(function(){
  var cv=q('#glass .gl-3d canvas'),b=cv.getBoundingClientRect(),a=window.__bdevGlassCamera();
  window.dispatchEvent(new PointerEvent('pointermove',{clientX:b.right-2,clientY:b.bottom-2}));
  setTimeout(function(){
    var c=window.__bdevGlassCamera();
    r.moved=String(Math.abs(c[0]-a[0])+Math.abs(c[1]-a[1])+Math.abs(c[2]-a[2])>.1);
  },600);
},400);`)
		if want := fmt.Sprint(!still); r["moved"] != want {
			t.Errorf("movement off %v: moved = %v, want %s", still, r["moved"], want)
		}
	}
}

// With BURNMON_SHOTS set to a folder: the map and fourteen lanes as pictures.
func TestGlassMapShots(t *testing.T) {
	t.Parallel()
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("set BURNMON_SHOTS to a folder to write screenshots")
	}
	for _, theme := range []string{"dark", "light"} {
		for _, size := range [][2]int{{960, 890}, {1440, 890}} {
			for name, body := range map[string]string{"lanes14": "", "map": openMap(madeUpMap(t, true))} {
				page := glassTestPage(t, glassOpts{sessions: 14, full: true, assets: true, look: "glass", theme: theme, scene: "lanes"})
				page = strings.Replace(page, "</body>", `<script>setTimeout(function(){function key(k){document.body.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}))}
window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap);`+body+`},2000)</script></body>`, 1)
				w, h := windowFor(size[0], size[1])
				headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", w, h), "--use-angle=swiftshader", "--enable-unsafe-swiftshader",
					"--run-all-compositor-stages-before-draw", "--virtual-time-budget=9000", "--screenshot="+filepath.Join(out, fmt.Sprintf("%s_%s_%d.png", name, theme, size[0])))
			}
		}
	}
}

// Every lane says who it is for: title, tool and project, in the strip under
// the lanes. No name is hidden, over another name or over the bars of a lane.
func TestEveryLaneHasAName(t *testing.T) {
	t.Parallel()
	probe := `
setTimeout(function(){
  var stage=q('#glass .gl-stage').getBoundingClientRect(),l=qa('#glass .gl-labels .lb'),bad=[],boxes=[];
  var pic=q('#glass .gl-3d canvas').getBoundingClientRect();
  r.scene=String(q('#glass .gl-scene').classList.contains('has3d'));
  r.room=String(pic.height>=stage.height*.5);
  Array.prototype.forEach.call(l,function(e,i){
    var b=e.getBoundingClientRect(),s=getComputedStyle(e),t=e.querySelector('b'),u=e.querySelector('span');
    if(s.visibility!=='visible'||s.display==='none'||+s.opacity<.9)bad.push(i+' hidden');
    if(!t||!u||t.getBoundingClientRect().width<1||!t.textContent.trim())bad.push(i+' no title');
    else if(u.textContent.indexOf(' · demo-')<0)bad.push(i+' no tool and project: '+u.textContent);
    else if(e.title.indexOf(t.textContent.replace(/^\d+ /,''))<0)bad.push(i+' no whole name on hover');
    if(e.offsetWidth<90)bad.push(i+' only '+e.offsetWidth+' px');
    if(b.top<pic.bottom-1)bad.push(i+' covers the lanes by '+Math.round(pic.bottom-b.top)+' px');
    if(b.left<stage.left-2||b.right>stage.right+2||b.top<stage.top-2||b.bottom>stage.bottom+2)bad.push(i+' outside '+[b.left-stage.left,b.top-stage.top,stage.right-b.right,stage.bottom-b.bottom].map(Math.round));
    boxes.push(b);
  });
  boxes.forEach(function(a,i){boxes.slice(i+1).forEach(function(c,j){
    if(a.left<c.right-1&&c.left<a.right-1&&a.top<c.bottom-1&&c.top<a.bottom-1)bad.push(i+' covers '+(i+j+1))})});
  r.n=String(l.length);r.bad=bad.join('; ');
  key('3');
  var rows=qa('#glass .gl-still .gl-lane');r.flat=String(rows.length);
  r.flatBad=String(Array.prototype.filter.call(rows,function(e){var t=e.querySelector('b'),u=e.querySelector('small');
    return !t||!u||t.getBoundingClientRect().width<1||u.textContent.indexOf(' · demo-')<0}).length);
},600);`
	for _, width := range []int{960, 1440, 1536} {
		for _, n := range []int{1, 6, 14} {
			t.Run(fmt.Sprintf("%d_%d", width, n), func(t *testing.T) {
				w, h := windowFor(width, 890)
				r := glassRun(t, glassOpts{sessions: n, full: true, assets: true, frames: true, look: "glass", theme: "dark", scene: "lanes"}, w, h, probe)
				for k, v := range map[string]string{"scene": "true", "room": "true", "n": fmt.Sprint(n), "bad": "", "flat": fmt.Sprint(n), "flatBad": "0"} {
					if r[k] != v {
						t.Errorf("%s = %v, want %q", k, r[k], v)
					}
				}
			})
		}
	}
}

// The legend of the tab Burn names a session as the list does.
func TestBurnLegendNamesSessions(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 3, full: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1440, 890, `q('#glass .gl-tabs [data-tab-id="burn"]').click();
window.__bdevPaintFake(window.__fixtureSnap);
setTimeout(function(){r.legend=text('#burnLegend');
r.squares=String(Array.prototype.filter.call(qa('#burnLegend .dot'),function(e){return e.getClientRects().length}).length);},300);`)
	// One colour for all of them says nothing: the legend has no squares.
	if r["squares"] != "0" {
		t.Errorf("%v squares in the legend of Burn", r["squares"])
	}
	has(t, r, "legend", "Second sample task", "Write a sample note")
	lacks(t, r, "legend", "claude-code demo")
}

// On a wide screen the names over the lanes use the room above them: they are
// not cut to the width of one lane, and none covers another.
func TestLaneNamesUseTheRoom(t *testing.T) {
	t.Parallel()
	probe := `
setTimeout(function(){
  var l=qa('#glass .gl-labels .lb'),bad=[],least=1e9;
  var b=Array.prototype.map.call(l,function(e){if(Array.prototype.some.call(e.children,function(c){return c.scrollWidth>c.clientWidth}))least=Math.min(least,e.offsetWidth);return e.getBoundingClientRect()});
  var stage=q('#glass .gl-stage').getBoundingClientRect();
  b.forEach(function(a,i){if(a.top<stage.top-2||a.left<stage.left-2||a.right>stage.right+2)bad.push(i+' outside');
    b.slice(i+1).forEach(function(c,j){if(a.left<c.right-1&&c.left<a.right-1&&a.top<c.bottom-1&&c.top<a.bottom-1)bad.push(i+' covers '+(i+j+1))})});
  r.n=String(l.length);r.least=String(least>=190);r.px=String(least);r.bad=bad.join('; ');
},900);`
	for _, n := range []int{5, 8} {
		w, h := windowFor(2576, 1400)
		r := glassRun(t, glassOpts{sessions: n, full: true, assets: true, frames: true, frameMS: 100, look: "glass", theme: "dark", scene: "lanes"}, w, h, probe)
		if r["n"] != fmt.Sprint(n) || r["bad"] != "" || r["least"] != "true" {
			t.Errorf("%d lanes: %v names, narrowest cut name %v px, %v", n, r["n"], r["px"], r["bad"])
		}
	}
}

// The Station shows the tokens a minute of the page around it, and its own name
// for a session whose turn ended is not the word of the red number.
func TestStationShowsThePageRate(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 2, full: true, station: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1440, 890, `var S=d.defaultView.BMStation,st=S.create();
st.update({now:Date.now(),sessions:[],words:'',rate:2400000});
r.rate=String(st.rate());r.label=S.STAGES.waiting.label;`)
	if r["rate"] != "2400000" || r["label"] != "Waiting" {
		t.Errorf("rate %v, label %v", r["rate"], r["label"])
	}
	if !strings.Contains(assemblePage("space", "dark"), "model.rate = r.minutes") {
		t.Error("the page does not give the Station its rate")
	}
}

// The full map of Glass stays inside the frame: the top bar with Back stands
// above it, it has no Close button of its own, and its buttons are round.
func TestMapLinksPassNoCard(t *testing.T) {
	t.Parallel()
	for _, helpers := range []bool{false, true} {
		w, h := windowFor(1440, 890)
		r := glassRun(t, glassOpts{sessions: 3, full: true, look: "glass", theme: "dark", scene: "lanes"}, w, h, openMap(madeUpMap(t, helpers))+`
setTimeout(function(){
  var plane=q('#mapStage .gl-plane').getBoundingClientRect();
  var cards=Array.prototype.map.call(qa('#mapStage .gl-node'),function(e){var b=e.getBoundingClientRect();return {id:e.getAttribute('data-box'),l:b.left-plane.left,r:b.right-plane.left,t:b.top-plane.top,b:b.bottom-plane.top}});
  var hits=[];
  Array.prototype.forEach.call(qa('#mapStage path.gl-line'),function(p){
    var n=p.getTotalLength(),a=p.getPointAtLength(0),z=p.getPointAtLength(n);
    var end=function(c,x){return x.x>=c.l-2&&x.x<=c.r+2&&x.y>=c.t-2&&x.y<=c.b+2};
    cards.forEach(function(c){
      if(end(c,a)||end(c,z))return;
      for(var i=0;i<=n;i+=4){var x=p.getPointAtLength(i);if(x.x>c.l+1&&x.x<c.r-1&&x.y>c.t+1&&x.y<c.b-1){hits.push(c.id);return}}
    });
  });
  r.hits=hits.join(',');
},300);`)
		if r["hits"] != "" {
			t.Errorf("helpers %v: a link passes behind %v", helpers, r["hits"])
		}
	}
}

func TestMapStaysInTheFrame(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 3, full: true, look: "glass", theme: "dark", scene: "lanes"}
	w, h := windowFor(1440, 890)
	r := glassRun(t, o, w, h, openMap(madeUpMap(t, true))+`
setTimeout(function(){
  var m=q('#mapOverlay').getBoundingClientRect(),top=q('#glass .gl-top').getBoundingClientRect(),W=d.defaultView;
  r.under=String(m.top>=top.bottom&&Math.abs(m.left-top.left)<2&&Math.abs(m.right-top.right)<2);
  r.close=String(q('#mapClose').getClientRects().length);
  r.round=String(parseFloat(W.getComputedStyle(q('#mapTabs button')).borderTopLeftRadius)>=8);
  var b=q('#glBack').getBoundingClientRect(),hit=d.elementFromPoint(b.left+b.width/2,b.top+b.height/2);
  r.back=String(!!hit&&q('#glBack').contains(hit));
  q('#glBack').click();r.gone=String(!q('#mapOverlay').classList.contains('on'));
},300);`)
	for k, v := range map[string]string{"under": "true", "close": "0", "round": "true", "back": "true", "gone": "true"} {
		if r[k] != v {
			t.Errorf("%s = %v, want %s", k, r[k], v)
		}
	}
}
