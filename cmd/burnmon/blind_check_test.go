package main

// The repair findings of the blind check of run S, R1 to R8, on the drawn page.
// All data is made up.

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/meter"
	"burnmon/internal/schema"
)

// textBoxes lists the text on Street with its place and colour.
const textBoxes = `var st=document.createElement('style');st.textContent='*{transition:none!important}';document.head.appendChild(st);void document.body.offsetHeight;
var cv=document.createElement('canvas');cv.width=cv.height=1;var cx=cv.getContext('2d',{willReadFrequently:true});
function rgb(c){cx.clearRect(0,0,1,1);cx.fillStyle='#000';cx.fillStyle=c;cx.fillRect(0,0,1,1);var d=cx.getImageData(0,0,1,1).data;return [d[0],d[1],d[2]];}
var out=[];document.querySelectorAll('#kit *').forEach(function(e){
if(e.closest('svg,#st_lbs,[disabled],script'))return;
Array.prototype.forEach.call(e.childNodes,function(n){if(n.nodeType!==3||!n.nodeValue.trim())return;
var r=document.createRange();r.selectNodeContents(n);
Array.prototype.forEach.call(r.getClientRects(),function(q){var l=q.left,t=q.top,ri=q.right,b=q.bottom;
for(var p=e;p&&p.id!=='kit';p=p.parentElement){var s=getComputedStyle(p);if(s.overflow!=='visible'){var c=p.getBoundingClientRect();l=Math.max(l,c.left);t=Math.max(t,c.top);ri=Math.min(ri,c.right);b=Math.min(b,c.bottom);}}
if(ri-l<2||b-t<2)return;out.push({t:n.nodeValue.trim().slice(0,30),x:Math.floor(l),y:Math.floor(t),w:Math.floor(ri-l),h:Math.floor(b-t),c:rgb(getComputedStyle(e).color)});});});});
return JSON.stringify(out).replace(/[<>&]/g,' ');`

func luminance(r, g, b float64) float64 {
	lin := func(v float64) float64 {
		v /= 255
		if v <= .03928 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	return .2126*lin(r) + .7152*lin(g) + .0722*lin(b)
}

// R1: text on the see-through glass with the 3D street behind it. The text is
// drawn once without ink, so each pixel in its box is its background.
func TestContrastOverTheStreet(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		for _, width := range []int{60, 80} {
			page := strings.Replace(madeUpPage(t, 90, theme), "glass:62,width:80", fmt.Sprintf("glass:20,width:%d", width), 1)
			var boxes []struct {
				T          string
				X, Y, W, H int
				C          [3]float64
			}
			got := probe(t, page, 1366, 768, textBoxes)
			got = strings.NewReplacer("&quot;", `"`, "&#34;", `"`).Replace(got)
			if err := json.Unmarshal([]byte(got), &boxes); err != nil {
				t.Fatalf("%v: %.200s", err, got)
			}
			// The screenshot takes the window as its viewport, so shoot and not
			// chrome: the picture then has the layout the boxes were read from.
			dir := t.TempDir()
			file, bare := filepath.Join(dir, "bare.png"), filepath.Join(dir, "bare.html")
			html := strings.Replace(page, "</body>", `<script>setTimeout(function(){var s=document.createElement('style');s.textContent='.bar{visibility:hidden!important}*{color:transparent!important;transition:none!important;caret-color:transparent!important}';document.head.appendChild(s);},1500);</script></body>`, 1)
			if err := os.WriteFile(bare, []byte(html), 0o600); err != nil {
				t.Fatal(err)
			}
			shoot(t, fileURL(bare, ""), 1366, 768, file)
			img := readPNG(t, file)
			var bad []string
			for _, b := range boxes {
				fg := luminance(b.C[0], b.C[1], b.C[2])
				worst := 99.0
				for y := b.Y; y < b.Y+b.H; y++ {
					for x := b.X; x < b.X+b.W; x++ {
						r, g, bl, _ := img.At(x, y).RGBA()
						bg := luminance(float64(r>>8), float64(g>>8), float64(bl>>8))
						worst = min(worst, (max(fg, bg)+.05)/(min(fg, bg)+.05))
					}
				}
				if worst < 4.5 {
					bad = append(bad, fmt.Sprintf("%q %.1f", b.T, worst))
				}
			}
			if len(boxes) < 20 {
				t.Errorf("%s %d: only %d texts", theme, width, len(boxes))
			}
			if len(bad) > 0 {
				t.Errorf("%s width %d: %d of %d texts below 4.5: %s", theme, width, len(bad), len(boxes), strings.Join(bad, "; "))
			}
		}
	}
}

func readPNG(t *testing.T, file string) image.Image {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// streetNames reads the names on the 3D street: they stand in front of the
// lanes, under the bars of the chosen day, in one row or more. rows is how many.
const streetNames = `var mid=document.getElementById('st_mid').getBoundingClientRect(),bad=[];
	var page=document.getElementById('street').getBoundingClientRect();
	var panes=[].slice.call(document.querySelectorAll('#street section'));
	var lbs=document.getElementById('st_lbs'),base=+lbs.getAttribute('data-base');
	var all=[].slice.call(lbs.querySelectorAll('.lb'));
	var l=all.filter(function(e){var s=getComputedStyle(e);return s.visibility==='visible'&&s.display!=='none';}).map(function(e){return {n:e.firstChild.textContent,v:e.lastChild.textContent,
	r:e.getBoundingClientRect(),w:e.offsetWidth,cut:e.scrollWidth>e.clientWidth,title:e.title};});
	if(l.length!==all.length)bad.push((all.length-l.length)+' hidden');
	var tops=[];
	l.forEach(function(a,i){var r=a.r;if(tops.indexOf(Math.round(r.top))<0)tops.push(Math.round(r.top));
	if(r.left<page.left-1||r.right>page.right+1||r.top<page.top-1||r.bottom>page.bottom+1)bad.push(a.n+' is outside the page');
	panes.forEach(function(p){var q=p.getBoundingClientRect();if(r.left<q.right-1&&q.left<r.right-1&&r.top<q.bottom-1&&q.top<r.bottom-1)bad.push(a.n+' covers a pane');});
	if(r.top<base-1)bad.push(a.n+' starts at '+Math.round(r.top)+', the bars end at '+base);
	if(a.cut||a.w<40||a.title.indexOf(a.n)<0)bad.push(a.n+' is '+a.w+' px, hover: '+a.title);
	l.slice(i+1).forEach(function(b){var q=b.r;
	if(r.left<q.right-1&&q.left<r.right-1&&r.top<q.bottom-1&&q.top<r.bottom-1)bad.push(a.n+' covers '+b.n);});});
	var rows=tops.length;
	var span=(lbs.getAttribute('data-span')||'').split(',').map(Number);
	if(span.length!==2||span[0]<mid.left-1||span[1]>mid.right+1)bad.push('lanes '+span.join('-')+' in middle '+Math.round(mid.left)+'-'+Math.round(mid.right));
	`

// R2: the names on the street stay off the panes and off each other, and the
// lanes stay in the open middle. Every lane has its name.
func TestStreetNamesStayApart(t *testing.T) {
	const script = streetNames + `return l.length+' names '+(bad.join('; ')||'ok');`
	for _, c := range [][3]int{{1600, 900, 80}, {1366, 768, 80}, {1366, 768, 60}, {1024, 640, 80}} {
		page := strings.Replace(madeUpPage(t, 90, "dark"), "width:80", fmt.Sprintf("width:%d", c[2]), 1)
		got := probe(t, page, c[0], c[1], script)
		if !strings.HasSuffix(got, " ok") || !strings.HasPrefix(got, "7 ") {
			t.Errorf("%dx%d width %d: %s", c[0], c[1], c[2], got)
		} else {
			t.Logf("%dx%d width %d: %s", c[0], c[1], c[2], got)
		}
	}
}

// On a day where three tools have no tokens, the street still names all seven,
// with "0" or "not measured" under the name.
func TestStreetNamesEveryTool(t *testing.T) {
	_, a, st := madeUp(t, 0, "dark")
	var events []schema.Event
	for i, agent := range []string{"claude-code", "cowork", "codex", "hermes"} {
		events = append(events, schema.Event{Vendor: "anthropic", Agent: agent, SessionID: agent,
			RequestID: "1", At: time.Now(), Model: "claude-sonnet-4-5", Input: int64(1000 * (i + 1))})
	}
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	page := pageOf(t, a, st, "dark", false, len(events))
	const script = streetNames + `return l.length+' names '+(bad.join('; ')||'ok')+' | '+l.map(function(a){return a.n+'='+a.v}).join(';');`
	for _, c := range [][3]int{{960, 900, 100}, {960, 900, 80}, {1440, 890, 80}, {1440, 890, 100}} {
		sized := strings.Replace(page, "width:80", fmt.Sprintf("width:%d", c[2]), 1)
		got := probe(t, sized, c[0], c[1], script)
		if out := os.Getenv("BURNMON_SHOTS"); out != "" {
			chrome(t, sized, c[0], c[1], filepath.Join(out, fmt.Sprintf("street_%d_%d.png", c[0], c[2])))
		}
		if !strings.HasPrefix(got, "7 names ok | ") {
			t.Errorf("%dx%d width %d: %s", c[0], c[1], c[2], got)
			continue
		}
		for _, want := range []string{"Claude Code=1K", "Cowork (Cloud)=not measured", "Copilot CLI=not measured", "Copilot (VS Code)=not measured"} {
			if !strings.Contains(got, want) {
				t.Errorf("%dx%d width %d: want %q in %q", c[0], c[1], c[2], want, got)
			}
		}
	}
}

// R3: colour means state. A tool is told apart by place and name.
func TestChartsUseNoColourPerTool(t *testing.T) {
	const bars = `function bars(id){var out=[];Object.values(Chart.instances).forEach(function(c){if(c.canvas.id!==id)return;
	c.data.datasets.forEach(function(d){if(d.sessionId!==null)out.push(String(d.backgroundColor).toUpperCase());});});
	return out.length+' '+out.filter(function(v,i){return out.indexOf(v)===i;}).join('+');}`
	page := strings.Replace(liveMadeUpPage(t, 90, "dark"), "</body>", "<script>"+bars+`
	setTimeout(function(){bmPage.go('history');},200);
	setTimeout(function(){window.__h=bars('ch_history');bmPage.go('now');},900);</script></body>`, 1)
	got := probe(t, page, 1600, 900, bars+`return window.__h+'|'+bars('ch_now');`)
	p := strings.Split(got, "|")
	state := map[string]bool{"#F5BC55": true, "#79AEFF": true, "#A3B4CB": true}
	if len(p) != 2 {
		t.Fatalf("got %q", got)
	}
	for i, part := range p {
		var n int
		var colours string
		if _, err := fmt.Sscanf(part, "%d %s", &n, &colours); err != nil || n < 2 {
			t.Fatalf("chart %d has too few series to tell: %q", i, got)
		}
		all := strings.Split(colours, "+")
		for _, c := range all {
			if !state[c] {
				t.Errorf("chart %d: %s is not a state colour: %q", i, c, got)
			}
		}
		if i == 0 && len(all) != 1 {
			t.Errorf("History has a colour per tool: %q", got)
		}
	}
}

// fewTools is a store with three tools, on today and five days ago.
func fewTools(t *testing.T) string {
	t.Helper()
	_, a, st := madeUp(t, 0, "dark")
	var events []schema.Event
	for _, d := range []int{0, 5} {
		for _, agent := range []string{"claude-code", "codex", "hermes"} {
			events = append(events, schema.Event{Vendor: "anthropic", Agent: agent, SessionID: fmt.Sprintf("%s-%d", agent, d),
				RequestID: "1", At: time.Now().AddDate(0, 0, -d), Model: "claude-sonnet-4-5", Input: 1000})
		}
	}
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	return pageOf(t, a, st, "dark", false, len(events))
}

// R4: a tool without a stored turn is not measured, never 0.
func TestStreetToolWithoutTurnsIsNotMeasured(t *testing.T) {
	got := probe(t, fewTools(t), 1600, 900, `return [].map.call(document.querySelectorAll('#st_tools .tr'),function(r){
	return r.children[0].textContent+'='+r.children[1].textContent;}).join(';')+'|'+document.getElementById('st_tools').textContent.indexOf('BurnMon has no turns');`)
	for _, want := range []string{"Claude Code=1K", "Cowork=not measured", "Cowork (Cloud)=not measured", "Copilot CLI=not measured", "Copilot (VS Code)=not measured"} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in %q", want, got)
		}
	}
	if strings.HasSuffix(got, "|-1") {
		t.Errorf("no reason on the page: %q", got)
	}
}

// R5: a day without turns shows no zeros, and the strip tells it apart from a
// day before the first turn.
func TestStreetDayWithoutTurns(t *testing.T) {
	got := probe(t, fewTools(t), 1600, 900, `var s=document.getElementById('st_days');
	s.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowLeft',bubbles:true}));
	var d=s.children;return [document.getElementById('st_total').textContent,document.getElementById('st_tools').children.length,
	d[0].classList.contains('nm'),d[88].classList.contains('nm'),getComputedStyle(d[0]).borderBottomStyle,getComputedStyle(d[88]).borderBottomStyle].join('|');`)
	if got != "No turns stored|0|true|false|dotted|none" {
		t.Errorf("got %q", got)
	}
}

// R6: a failed read or save says so.
func TestStreetStoreErrorSaysSo(t *testing.T) {
	page := madeUpPage(t, 1, "dark")
	page = strings.Replace(page, "window.bmStreet=function(id){setTimeout(function(){__bmStreetResolve(id,", "window.bmStreet=function(id){setTimeout(function(){__bmStreetResolve(id,{error:'made-up fault'}||", 1)
	got := probe(t, page, 1600, 900, `var v=function(i){return document.getElementById(i).textContent;};
	return [v('st_name'),v('st_total'),v('st_stand'),document.getElementById('st_sofar').getClientRects().length].join('|');`)
	p := strings.Split(got, "|")
	if len(p) != 4 || strings.Contains(p[0], "Loading") || p[1] != "Not measured" || !strings.Contains(p[2], "could not read") || p[3] != "0" {
		t.Errorf("got %q", got)
	}
}

func TestLimitsErrorSaysSo(t *testing.T) {
	page := strings.Replace(madeUpPage(t, 1, "dark"), "window.bmLimits=function(){return Promise.resolve(",
		"window.bmLimits=function(){return Promise.reject(new Error('made-up fault'));};window.unused=function(){return (", 1)
	got := probe(t, page, 1600, 900, `var v=function(i){return document.getElementById(i).textContent;};
	return [v('rw_sub'),v('lw_sub'),v('lf_sub'),v('lw_tools')].join('|');`)
	p := strings.Split(got, "|")
	if len(p) != 4 {
		t.Fatalf("got %q", got)
	}
	for i, s := range p {
		if !strings.Contains(s, "could not read") {
			t.Errorf("part %d: %q", i, got)
		}
	}
}

func TestLookSaveErrorSaysSo(t *testing.T) {
	page := strings.Replace(madeUpPage(t, 1, "dark"), "window.bmSaveLook=function(){return Promise.resolve();};",
		"window.bmSaveLook=function(){return Promise.reject(new Error('made-up fault'));};", 1)
	page = strings.Replace(page, "</body>", `<script>setTimeout(function(){document.getElementById('cc_settings_btn').click();
	document.getElementById('cc_tab_look').click();document.getElementById('look_save').click();document.getElementById('btn_theme').click();},500);</script></body>`, 1)
	got := probe(t, page, 1600, 900, `var m=document.getElementById('cc_settings_error');
	return (m&&m.getClientRects().length?m.textContent:'')+'|'+document.getElementById('btn_theme').textContent;`)
	p := strings.Split(got, "|")
	if len(p) != 2 || !strings.HasPrefix(p[0], "Not saved") || !strings.HasSuffix(p[1], "not saved") {
		t.Errorf("got %q", got)
	}
}

// R7: with no running session the right section of Now says why it is empty.
func TestNowRightSectionSaysWhyEmpty(t *testing.T) {
	got := probe(t, liveMadeUpPage(t, 0, "dark"), 1600, 900, `bmPage.go('now');return document.querySelector('#now .n-cards').innerText.trim();`)
	if !strings.Contains(got, "No running sessions") {
		t.Errorf("got %q", got)
	}
}

// R8: no amber dot on a past day.
func TestStreetNoWorkingDotOnAPastDay(t *testing.T) {
	got := probe(t, madeUpPage(t, 90, "dark"), 1600, 900, `var s=document.getElementById('st_days'),d=document.getElementById('st_sofar');
	var a=d.getClientRects().length;s.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowLeft',bubbles:true}));return a+','+d.getClientRects().length;`)
	if got != "1,0" {
		t.Errorf("got %q", got)
	}
}

// R9: a moment that is over is not told as one that still comes.
func TestWillItLastOldReading(t *testing.T) {
	_, a, st := madeUp(t, 0, "dark")
	now := time.Now()
	in := fmt.Sprintf(`{"session_id":"s","rate_limits":{"seven_day":{"used_percentage":90,"resets_at":%d}}}`, now.Add(48*time.Hour).Unix())
	if _, err := meter.Write(filepath.Join(a.dataFolder(), "meter"), []byte(in), now.Add(-20*time.Hour)); err != nil {
		t.Fatal(err)
	}
	got := probe(t, pageOf(t, a, st, "dark", false, 0), 1600, 900, `var v=function(i){return document.getElementById(i).textContent;};
	return v('rw_head')+'|'+v('rw_sub');`)
	if !strings.HasPrefix(got, "May be empty now|") || strings.Contains(got, "Then your limit") {
		t.Errorf("got %q", got)
	}
}
