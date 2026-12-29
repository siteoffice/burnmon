//go:build windows

// glass_repair_test.go holds the tests of what the blind check of the new look
// found: covered buttons, silent zeros, state colours and lost words.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/live"
)

// pressable lists the controls of the glass root that a click would miss.
const pressableJS = `(function(){
  var out=[];
  ['[data-view="lanes"]','[data-view="crew"]','[data-view="station"]','#glSettings','#glTheme','#glMore','.gl-apps [data-app="90days"]'].forEach(function(s){
    var e=document.querySelector('#glass '+s), b=e.getBoundingClientRect(), x=b.left+b.width/2, y=b.top+b.height/2, top=document.elementFromPoint(x,y);
    if(!(top&&(top===e||e.contains(top)))) out.push(s+' is under '+(top?top.id||top.className||top.tagName:'nothing'));
  });
  return out.join('; ');
})()`

// windowFor is the headless window that gives a page of about w by h.
func windowFor(w, h int) (int, int) { return w + 16, h + 95 }

// S1: a warning takes its own room, it never lies over the buttons.
func TestGlassWarningCoversNothing(t *testing.T) {
	long := "Made-up mistake in burnmon.json: the value off is not known for agent_view; correct the line and restart after the repair."
	for _, size := range [][2]int{{1440, 890}, {1024, 480}} {
		for _, kind := range []string{"config", "source", "both"} {
			t.Run(fmt.Sprintf("%dx%d_%s", size[0], size[1], kind), func(t *testing.T) {
				o := glassOpts{sessions: 3, full: true, look: "glass", theme: "dark", scene: "lanes"}
				body := ""
				if kind != "source" {
					o.notes = []string{long}
				}
				if kind != "config" {
					body = `q('#secNotice').innerHTML='<div class="secnotice">Made-up source warning: the store could not be read.</div>';window.__bdevPaintFake(window.__fixtureSnap);`
				}
				body += `r.miss=` + pressableJS + `;var n=q('#glass .gl-notice');r.note=n.hidden?'':n.textContent;
var bg=getComputedStyle(n).backgroundColor.match(/[\d.]+/g);r.solid=String(bg.length<4||+bg[3]>=0.9);
var b=n.getBoundingClientRect(),top=d.elementFromPoint(b.left+20,b.top+b.height/2);r.read=String(!!top&&n.contains(top));
var c=q('#cfgNotes');r.old=String(!!c&&c.getClientRects().length>0);
r.scroll=String(d.documentElement.scrollHeight>window.innerHeight+1);`
				w, h := windowFor(size[0], size[1])
				r := glassRun(t, o, w, h, body)
				if r["miss"] != "" {
					t.Error(r["miss"])
				}
				if kind != "source" {
					has(t, r, "note", "agent_view")
				}
				if kind != "config" {
					has(t, r, "note", "Made-up source warning")
				}
				for k, want := range map[string]string{"solid": "true", "read": "true", "old": "false", "scroll": "false"} {
					if r[k] != want {
						t.Errorf("%s = %v, want %s", k, r[k], want)
					}
				}
			})
		}
	}
}

// R1: an empty window empties the lanes; a tick without them is not measured.
func TestGlassEmptyWindowClearsLanes(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	// An empty map has to reach the page, or it keeps the lanes of the tick before.
	if !regexp.MustCompile("`json:\"lanes\"`").Match(src) {
		t.Error(`main.go: Lanes must be sent also when empty (json:"lanes")`)
	}
	r := glassRun(t, glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, `
  var s=JSON.parse(JSON.stringify(window.__fixtureSnap));
  function tok(){return Array.prototype.map.call(qa('#glass .gl-row .mono'),function(e){return e.textContent}).join(',')}
  r.before=tok();
  s.lanes={};s.burn.chart=[];window.__bdevPaintFake(s);r.empty=tok();r.axis=text('#glass .gl-axis');
  delete s.lanes;window.__bdevPaintFake(s);r.gone=tok();`)
	if r["before"] == "0,0" {
		t.Fatalf("the fixture has no tokens: %v", r["before"])
	}
	for k, want := range map[string]string{"empty": "0,0", "gone": "not measured,not measured"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
	lacks(t, r, "axis", "K tokens")
}

// R2: before the first tick nothing was measured, so nothing reads 0.
func TestGlassBeforeFirstTick(t *testing.T) {
	probe := `<script>setTimeout(function(){var d=document,r={};
function all(s){return Array.prototype.map.call(d.querySelectorAll(s),function(e){return e.textContent}).join(' | ')}
r.list=all('#glass .gl-row .mono');r.card=all('#glass .gl-card');r.axis=all('#glass .gl-axis');
var p=d.createElement('pre');p.id='probe';p.textContent=JSON.stringify(r);d.body.appendChild(p)},3000)</script>`
	page := glassTestPage(t, glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"})
	page = strings.Replace(page, "window.bdevSnapshotNow=function(){return Promise.resolve(window.__fixtureSnap)}", "window.bdevSnapshotNow=function(){return new Promise(function(){})}", 1)
	page = strings.Replace(page, "</body>", probe+"</body>", 1)
	m := probeRe.FindSubmatch(headlessChrome(t, page, "--window-size=1440,890", "--virtual-time-budget=8000", "--dump-dom"))
	if m == nil {
		t.Fatal("the page gave no result")
	}
	got := string(m[1])
	for _, not := range []string{`"list":"0`, "0 tokens", "no turn in the last 30 minutes"} {
		if strings.Contains(got, not) {
			t.Errorf("before the first tick the page says %q: %s", not, got)
		}
	}
	for _, want := range []string{`"list":"not measured | not measured"`, "Tokens: not measured"} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in %s", want, got)
		}
	}
	// A live session without a stage has turns: the card must not deny them.
	r := glassRun(t, glassOpts{sessions: 1, full: true, look: "glass", theme: "dark", scene: "lanes"}, 1440, 890, `
  var s=JSON.parse(JSON.stringify(window.__fixtureSnap));delete s.burn.sessions[0].stage;window.__bdevPaintFake(s);r.card=text('#glass .gl-card');`)
	has(t, r, "card", "not measured: no stage")
	lacks(t, r, "card", "no turn in the last 30 minutes")
}

// R3 and R4: no silent 0 for the graphics, and no state colour in the load panels.
func TestGlassLoadPanels(t *testing.T) {
	body := `click('#glass [data-tab-id="now"]');
var s=JSON.parse(JSON.stringify(window.__fixtureSnap));s.sysmon.Cores=[10,60,90];s.sysmon.Disks=[{Mount:'C:',UsedPercent:91,FreeGB:5,ReadBps:1,WriteBps:1}];
window.__bdevPaintFake(s);
r.legend=text('#histLegend');
var dots=qa('#histLegend > span:not(.note) .dot');r.looks=Array.prototype.map.call(dots,function(e){var c=getComputedStyle(e);return c.borderTopStyle+' '+c.borderTopColor+' '+c.backgroundColor});
var bars=qa('#coreGrid .corebar i, #disksBody .sysbar i');r.bars=Array.prototype.map.call(bars,function(e){return getComputedStyle(e).backgroundColor});`
	for _, theme := range []string{"dark", "light"} {
		t.Run(theme, func(t *testing.T) {
			r := glassRun(t, glassOpts{sessions: 2, full: true, look: "glass", theme: theme, scene: "lanes"}, 1440, 890, body)
			has(t, r, "legend", "gpu not measured")
			lacks(t, r, "legend", "gpu 0%")
			looks, _ := r["looks"].([]any)
			seen := map[any]bool{}
			for _, l := range looks {
				seen[l] = true
			}
			if len(looks) != 5 || len(seen) != 5 {
				t.Errorf("five lines must look different: %v", looks)
			}
			bars, _ := r["bars"].([]any)
			one := map[any]bool{}
			for _, b := range bars {
				one[b] = true
			}
			if len(bars) != 4 || len(one) != 1 {
				t.Errorf("a load bar takes a state colour: %v", bars)
			}
			state := regexp.MustCompile(`rgba?\((255, 126, 120|245, 188, 85|179, 38, 30|122, 82, 0)`)
			for _, l := range append(looks, bars...) {
				if state.MatchString(fmt.Sprint(l)) {
					t.Errorf("red or amber in the load panels: %v", l)
				}
			}
		})
	}
}

// R5 and R6: the known part of a price stays, and so do the age of cloud data,
// the mark of an estimated session and the name of the tool.
func TestGlassPriceAndCloud(t *testing.T) {
	o := glassOpts{sessions: 1, full: true, look: "glass", theme: "dark", scene: "lanes", rows: func(rows []live.ListRow) {
		rows[0].NoPrice, rows[0].CostUSD = true, 2.5
		rows[0].Agent, rows[0].CloudAge, rows[0].Estimated = "cowork-cloud", "cloud data 7 min old", true
	}}
	r := glassRun(t, o, 1440, 890, `r.card=text('#glass .gl-card');r.list=text('#glass .gl-row');
r.tip=Array.prototype.map.call(qa('#glass .gl-row [title]'),function(e){return e.title}).join(' | ');`)
	has(t, r, "card", "+ no price", "2.", "cloud data 7 min old", "estimated", "Cowork cloud")
	has(t, r, "list", "cloud data 7 min old", "Cowork cloud", "estimated")
	has(t, r, "tip", "cloud data 7 min old", "does not report its process")
	lacks(t, r, "card", "cowork-cloud")
}

// R7 and R8: the total, the snapshot age, the clock, the four numbers, the open
// count and the load of the laptop show at every size, also with sections off.
func TestGlassHeaderAlways(t *testing.T) {
	probe, err := os.ReadFile(filepath.Join("..", "..", "tools", "uicheck", "glass_probe.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{1440, 890}, {1024, 480}, {840, 600}} {
		for _, off := range [][]string{nil, {"sessions_list", "system"}} {
			t.Run(fmt.Sprintf("%dx%d_off%d", size[0], size[1], len(off)), func(t *testing.T) {
				w, h := windowFor(size[0], size[1])
				r := glassRun(t, glassOpts{sessions: 5, full: true, off: off, look: "glass", theme: "dark", scene: "lanes"}, w, h, `
function seen(s){var e=q('#glass '+s);if(!e||!e.getClientRects().length)return '';var b=e.getBoundingClientRect(),top=d.elementFromPoint(b.left+Math.min(8,b.width/2),b.top+b.height/2);return top&&e.contains(top)?e.textContent:''}
r.total=seen('.gl-total');r.tok=seen('#glTok');r.work=seen('#glWork');r.foot=seen('.gl-foot');
r.faults=`+strings.TrimSpace(string(probe))+`().join('; ');`)
				has(t, r, "total", "1,234,567")
				has(t, r, "foot", "snapshot", "open", "CPU ", "RAM ", "PRESSURE")
				if r["tok"] == "" || r["work"] == "" {
					t.Errorf("the numbers are hidden: %v %v", r["tok"], r["work"])
				}
				// The list itself is off when its section is off (spec D-f).
				faults, _ := r["faults"].(string)
				if off != nil {
					faults = strings.TrimSuffix(strings.TrimSuffix(faults, "not reachable: the session list"), "; ")
				}
				if faults != "" {
					t.Error(faults)
				}
			})
		}
	}
}

// R9: every box of the crew is inside the picture, its name can be read in full
// on hover, and no box name lies over a robot's.
func TestGlassCrewFits(t *testing.T) {
	for _, c := range [][3]int{{3, 1440, 890}, {4, 1440, 890}, {12, 1440, 890}, {12, 1024, 480}, {14, 1440, 890}} {
		n := c[0]
		t.Run(fmt.Sprintf("%d_%dx%d", n, c[1], c[2]), func(t *testing.T) {
			o := glassOpts{sessions: n, full: true, assets: true, frames: true, look: "glass", theme: "dark", scene: "crew", rows: func(rows []live.ListRow) {
				for i := range rows {
					rows[i].Project = fmt.Sprintf("demo-project-with-a-long-name-%02d", i)
				}
			}}
			r := glassRun(t, o, c[1], c[2], `
setTimeout(function(){
  var st=q('#glass .gl-stage').getBoundingClientRect(),out=[],over=[],hover=[];
  function seen(e){return getComputedStyle(e).visibility==='visible'}
  var boxes=Array.prototype.slice.call(qa('#glass .gl-labels [data-at^="b"]')).filter(seen),robots=Array.prototype.slice.call(qa('#glass .gl-labels [data-at^="r"]')).filter(seen);
  // A picture too small for the names shows the flat crew instead.
  r.flat=String(!boxes.length);
  if(!boxes.length){boxes=Array.prototype.slice.call(qa('#glass .gl-box h3'));boxes.forEach(function(e){e.scrollIntoView({block:'nearest'})});
    r.count=String(boxes.length);r.hover=String(boxes.filter(function(e){return !e.title||!seen(e)}).length||'');r.out='';r.over='';r.walls='0';return}
  boxes.concat(robots).forEach(function(e){var b=e.getBoundingClientRect();if(b.left<st.left-1||b.right>st.right+1||b.top<st.top-1||b.bottom>st.bottom+1)out.push(e.getAttribute('data-at'))});
  boxes.forEach(function(e){var b=e.getBoundingClientRect(),top=d.elementFromPoint(b.left+b.width/2,b.top+b.height/2);
    if(!top||!e.contains(top)||!e.title)hover.push(e.getAttribute('data-at'));
    robots.forEach(function(x){var c=x.getBoundingClientRect();if(Math.min(b.right,c.right)-Math.max(b.left,c.left)>1&&Math.min(b.bottom,c.bottom)-Math.max(b.top,c.top)>1)over.push(e.getAttribute('data-at')+'/'+x.getAttribute('data-at'))})});
  r.count=String(boxes.length);r.out=out.join(' ');r.over=over.join(' ');r.hover=hover.join(' ');r.walls=String(window.__bdevGlassOutside());
},900);`)
			if c[2] == 890 && r["flat"] != "false" {
				t.Errorf("at 1440x890 the boxes stay in 3D, flat = %v", r["flat"])
			}
			for k, want := range map[string]string{"count": fmt.Sprint(n), "out": "", "over": "", "hover": "", "walls": "0"} {
				if r[k] != want {
					t.Errorf("%s = %v, want %q", k, r[k], want)
				}
			}
		})
	}
}

// R10: the scene draws nothing behind the full map.
func TestGlassNoFramesBehindMap(t *testing.T) {
	r := glassRun(t, glassOpts{sessions: 3, full: true, assets: true, frames: true, look: "glass", theme: "dark", scene: "crew"}, 1440, 890, `
  setTimeout(function(){click('#glMap');
    setTimeout(function(){var a=window.__bdevGlassFrames();
      setTimeout(function(){r.behind=String(window.__bdevGlassFrames()-a);click('#mapClose');var b=window.__bdevGlassFrames();
        setTimeout(function(){r.after=String(window.__bdevGlassFrames()>b)},300)},400)},150)},200);`)
	for k, want := range map[string]string{"behind": "0", "after": "true"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
}
