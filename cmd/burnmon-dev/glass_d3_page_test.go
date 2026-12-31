//go:build windows

// glass_d3_page_test.go holds the headless Chrome tests of Crew, the Station in
// the scene, the laptop panels, the ended list and the size matrix.
package main

import (
	"burnmon/internal/meter"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var probeRe = regexp.MustCompile(`(?s)<pre id="probe">(.*?)</pre>`)

// glassRun paints the made-up tick, runs body after the first second and returns
// what body put in r. body may call done() itself by setting window.__later.
func glassRun(t *testing.T, o glassOpts, w, h int, body string) map[string]any {
	t.Helper()
	script := `<script>window.__errs=[];window.onerror=function(m){window.__errs.push(String(m))};
setTimeout(function(){var r={},d=document;
  function q(s){return d.querySelector(s)}
  function qa(s){return d.querySelectorAll(s)}
  function text(s){var e=q(s);return e?e.textContent:'missing'}
  function key(k){d.body.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}))}
  function click(s){var e=q(s);if(e)e.click();else window.__errs.push('no element '+s)}
  try{window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap);` + body + `}catch(e){window.__errs.push(String(e&&e.stack||e))}
  setTimeout(function(){r.errors=window.__errs.join(' | ');var p=d.createElement('pre');p.id='probe';p.textContent=JSON.stringify(r);d.body.appendChild(p)},1500);
},2500)</script>`
	page := strings.Replace(glassTestPage(t, o), "</body>", script+"</body>", 1)
	flags := []string{fmt.Sprintf("--window-size=%d,%d", w, h), "--virtual-time-budget=12000", "--dump-dom"}
	if o.assets {
		flags = append(flags, "--use-angle=swiftshader", "--enable-unsafe-swiftshader")
	}
	m := probeRe.FindSubmatch(headlessChrome(t, page, flags...))
	if m == nil {
		t.Fatal("the page gave no result")
	}
	var r map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &r); err != nil {
		t.Fatal(err)
	}
	if r["errors"] != "" {
		t.Errorf("page errors: %v", r["errors"])
	}
	return r
}

func has(t *testing.T, r map[string]any, key string, want ...string) {
	t.Helper()
	got, _ := r[key].(string)
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%s reads %q, want %q", key, got, w)
		}
	}
}

func lacks(t *testing.T, r map[string]any, key string, not ...string) {
	t.Helper()
	got, _ := r[key].(string)
	for _, w := range not {
		if strings.Contains(got, w) {
			t.Errorf("%s reads %q, want no %q", key, got, w)
		}
	}
}

func TestCrewHelpersPerTool(t *testing.T) {
	t.Parallel()
	r := glassRun(t, glassOpts{sessions: 5, full: true, helpers: 8, look: "glass", theme: "dark", scene: "crew"}, 1440, 890,
		`r.crew=text('#glass .gl-still');r.note=text('#glass .gl-more');`)
	has(t, r, "note", "Codex does not show its subagents", "Copilot CLI does not show its subagents")
	lacks(t, r, "note", "Claude Code does not show", "Cowork does not show")
	has(t, r, "crew", "8 subagents, 4 working")
}

func TestCrewScene(t *testing.T) {
	t.Parallel()
	r := glassRun(t, glassOpts{sessions: 5, full: true, assets: true, helpers: 8, look: "glass", theme: "dark", scene: "crew"}, 1440, 890,
		`r.canvas=String(qa('#glass>canvas').length);r.boxes=String(qa('#glass .gl-labels [data-at^="b"]').length);
r.robots=String(qa('#glass .gl-labels [data-at^="r"]').length);r.labels=text('#glass .gl-labels');`)
	for k, want := range map[string]string{"canvas": "1", "boxes": "4", "robots": "5"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
	has(t, r, "labels", "demo-0", "+2 subagents")
}

func TestScenePoolAndDispose(t *testing.T) {
	t.Parallel()
	r := glassRun(t, glassOpts{sessions: 2, full: true, assets: true, look: "glass", theme: "dark", scene: "station"}, 1440, 890, `
  [['lanes',window.ZGlassLanes,function(n){var a=[];for(var i=0;i<n;i++)a.push({st:['need','work','done','idle'][i%4],m:new Array(30).fill(1+i)});return a}],
   ['crew',window.ZGlassCrew,function(n){var a=[];for(var i=0;i<n;i++)a.push({robots:[{st:['need','work','done','idle'][i%4],h:['work','idle']}]});return a}]].forEach(function(c){
    var cv=d.createElement('canvas');cv.style.cssText='width:400px;height:300px';d.body.appendChild(cv);
    var o=c[1](cv);if(!o.ok){r[c[0]]='no WebGL';return}
    o.theme('dark');
    function count(){var n=0;o.S.traverse(function(){n++});o.R.render(o.S,o.C);return n+'/'+o.R.info.memory.geometries}
    // A shape is uploaded when it is first in view, so both pictures come once first.
    o.set(c[2](14));count();o.set(c[2](0));count();
    o.set(c[2](14));var a=count();o.set(c[2](0));var none=count();o.set(c[2](14));var b=count();o.set(c[2](0));o.set(c[2](14));
    r[c[0]]=a===b&&b===count()&&none!==a?'same':a+' then '+none+' then '+b;
    o.dispose();
  });`)
	for _, k := range []string{"lanes", "crew"} {
		if r[k] != "same" {
			t.Errorf("%s: %v", k, r[k])
		}
	}
}

func TestNoFramesInClassicOrHidden(t *testing.T) {
	t.Parallel()
	r := glassRun(t, glassOpts{sessions: 3, full: true, assets: true, frames: true, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, `
  var first=window.__bdevGlassFrames();
  setTimeout(function(){
    r.runs=String(window.__bdevGlassFrames()>first);
    Object.defineProperty(d,'hidden',{configurable:true,get:function(){return true}});
    var a=window.__bdevGlassFrames();
    setTimeout(function(){
      r.hidden=String(window.__bdevGlassFrames()-a);
      delete d.hidden; click('[data-look="classic"]');
      r.classic=String(window.__bdevGlassFrames())+' '+qa('#glass canvas').length;
    },400);
  },400);`)
	for k, want := range map[string]string{"runs": "true", "hidden": "0", "classic": "null 0"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
}

func TestGlassLaptopAxis(t *testing.T) {
	t.Parallel()
	probe := `click('#glass [data-tab-id="now"]');r.lap=text('#glass .gl-laptop');r.slots=String(qa('#glass .gl-axis .slot').length);
r.gap=text('#glass .gl-strip[data-m="processor"] .slot:first-of-type');r.line=String(qa('#glass .gl-axis path').length);r.bars=String(qa('#glass .gl-strip[data-m="tokens"] rect.gl-v').length>0);`
	r := glassRun(t, glassOpts{sessions: 3, full: true, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, probe)
	has(t, r, "lap", "Laptop", "Memory", "25%", "Disks", "not measured", "Network", "16 threads", "Who uses it", "Claude Code", "Processor")
	has(t, r, "gap", "processor not measured")
	// Five strips of 30 minutes each, and no line over another.
	for k, want := range map[string]string{"slots": "150", "line": "0", "bars": "true"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
	// A part that is off leaves every place.
	r = glassRun(t, glassOpts{sessions: 3, full: true, off: []string{"process_groups", "burn_30min"}, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, probe)
	has(t, r, "lap", "Laptop", "Processor")
	lacks(t, r, "lap", "Memory", "Who uses it", "Disks")
	if r["bars"] != "false" {
		t.Errorf("token bars with burn_30min off")
	}
	r = glassRun(t, glassOpts{sessions: 3, full: true, off: []string{"system"}, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890,
		`r.tab=String(!!q('#glass [data-tab-id="now"]'));r.lap=text('#glass .gl-laptop');`)
	lacks(t, r, "lap", "Laptop", "Processor", "threads")
	if r["tab"] != "false" {
		t.Errorf("a Now tab with system off: %v", r["tab"])
	}
}

func TestGlassEnded(t *testing.T) {
	t.Parallel()
	r := glassRun(t, glassOpts{sessions: 2, ended: 2, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, `r.list=text('#glass .gl-list');`)
	has(t, r, "list", "Ended in the last 24 hours: sprints and unattended runs", "Made-up finished job 2", "show for 30 minutes")
	r = glassRun(t, glassOpts{sessions: 2, ended: 0, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, `r.list=text('#glass .gl-list');`)
	has(t, r, "list", "Nothing ended in the last 24 hours")
	r = glassRun(t, glassOpts{sessions: 2, runs: 11, offLine: "Not counted: Codex", look: "glass", theme: "dark", scene: "lanes"}, 1440, 890,
		`r.list=text('#glass .gl-list');r.off=text('#glass .gl-foot');`)
	has(t, r, "list", "night-1", "night-8", "and 3 more")
	lacks(t, r, "list", "night-9", "Nothing ended")
	has(t, r, "off", "Not counted: Codex")
}

// One answer on the plan limit: with only the week known, the week is shown
// with its age, and the 5 hours are said to have reset.
func TestGlassLimitWeek(t *testing.T) {
	t.Parallel()
	week := &meter.Block{Files: 1, FiveHourPassed: true, Sessions: []meter.SessionFill{},
		SevenDay: &meter.Limit{Pct: 13, WrittenAt: time.Now().Add(-5 * time.Hour).UTC().Format(time.RFC3339)}}
	r := glassText(t, glassOpts{sessions: 2, meter: week, look: "glass", theme: "dark", scene: "lanes"})
	if r["#glLimit"] != "13%" {
		t.Errorf("limit = %q", r["#glLimit"])
	}
	for _, want := range []string{"of your week used", "5 h", "old", "the 5 hours have reset"} {
		if !strings.Contains(r["#glLimitSub"], want) {
			t.Errorf("sub = %q, want %q", r["#glLimitSub"], want)
		}
	}
}

func TestGlassStationInScene(t *testing.T) {
	t.Parallel()
	r := glassRun(t, glassOpts{sessions: 3, full: true, station: true, look: "glass", theme: "dark", scene: "station"}, 1440, 890, `
  function at(){return String(qa('#glass .gl-station canvas').length)+' '+window.__bdevStationView()}
  r.start=at(); key('3'); r.flat=at(); key('3'); r.iso=at();
  key('p'); r.full=String(qa('#stationOverlay canvas').length);
  key('Escape'); r.stays=at();
  click('#glass #glBack'); r.left=d.documentElement.getAttribute('data-scene')+' '+qa('#glass .gl-station canvas').length;`)
	// Esc does not leave the Station in the scene, Back does.
	for k, want := range map[string]string{"start": "1 iso", "flat": "1 top", "iso": "1 iso", "full": "0", "stays": "1 iso", "left": "lanes 0"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
}

// TestGlassSizes runs the four sizes of the spec with 0, 1, 5 and 14 sessions and
// long names, with the same page check the uicheck group glass uses.
func TestGlassSizes(t *testing.T) {
	t.Parallel()
	probe, err := os.ReadFile(filepath.Join("..", "..", "tools", "uicheck", "glass_probe.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{1080, 1920}, {1440, 1580}, {1440, 890}, {1024, 480}} {
		for _, n := range []int{0, 1, 5, 14} {
			t.Run(fmt.Sprintf("%dx%d_%d", size[0], size[1], n), func(t *testing.T) {
				r := glassRun(t, glassOpts{sessions: n, full: true, station: true, ended: 3, look: "glass", theme: "dark", scene: "lanes"}, size[0], size[1],
					`r.faults=`+strings.TrimSpace(string(probe))+`().join('; ');`)
				if r["faults"] != "" {
					t.Error(r["faults"])
				}
			})
		}
	}
}
