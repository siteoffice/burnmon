//go:build windows

package main

// The new look on the grid of 12 columns, its lists as wide as their data, and
// the names of the sessions. Headless Chrome with made-up data.

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/live"
)

// glassValues runs body after the first paint and returns what it put in r.
func glassValues(t *testing.T, o glassOpts, w, h int, body string) map[string]any {
	t.Helper()
	probe := `<script>setTimeout(function(){window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap)},1500);
setTimeout(function(){var r={};try{` + body + `}catch(e){r.error=String(e&&e.stack||e);}
var p=document.createElement('pre');p.id='probe';p.textContent=JSON.stringify(r);document.body.appendChild(p)},3500)</script>`
	page := strings.Replace(glassTestPage(t, o), "</body>", probe+"</body>", 1)
	dom := headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", w, h), "--virtual-time-budget=9000", "--dump-dom")
	m := regexp.MustCompile(`(?s)<pre id="probe">(.*?)</pre>`).FindSubmatch(dom)
	if m == nil {
		t.Fatal("the page gave no result")
	}
	var r map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &r); err != nil {
		t.Fatal(err)
	}
	if r["error"] != nil {
		t.Fatal(r["error"])
	}
	return r
}

// TestGlassGridTwelve: the pane edges of the new look stand on column lines,
// with full and with almost empty data.
func TestGlassGridTwelve(t *testing.T) {
	t.Parallel()
	const body = `var g=document.getElementById('glass'),s=getComputedStyle(g),b=g.getBoundingClientRect();
var left=b.left+parseFloat(s.paddingLeft),wide=b.width-parseFloat(s.paddingLeft)-parseFloat(s.paddingRight),gap=parseFloat(s.columnGap),col=(wide-11*gap)/12;
var bad=[],seen=0;r.tracks=s.gridTemplateColumns.split(' ').length;
function on(x,add){var k=Math.round((x-left-add)/(col+gap));return Math.abs(left+k*(col+gap)+add-x)<1.5;}
['.gl-top','.gl-scene','.gl-nums','.gl-card','.gl-list','.gl-bench','.gl-foot'].forEach(function(n){
var e=g.querySelector(n);if(!e||!e.getClientRects().length||!g.contains(e)||e.parentNode.closest('.gl-top,.gl-bench'))return;
var p=e.getBoundingClientRect();seen++;
if(!on(p.left,0)||!on(p.right,col))bad.push(n+' '+Math.round(p.left-left)+'+'+Math.round(p.width)+' col '+col.toFixed(1));});
r.size=g.getAttribute('data-size');r.seen=seen;r.bad=bad.join('; ');`
	for _, n := range []int{1, 5} {
		for _, size := range [][2]int{{960, 900}, {1440, 890}, {1440, 1580}, {1536, 864}, {2576, 1400}, {1024, 480}} {
			r := glassValues(t, glassOpts{sessions: n, full: n > 1, look: "glass", theme: "dark", scene: "lanes"}, size[0], size[1], body)
			if r["tracks"].(float64) != 12 || r["bad"] != "" || r["seen"].(float64) < 3 {
				t.Errorf("%d sessions at %v (%v): %v tracks, %v panes, off the grid: %v", n, size, r["size"], r["tracks"], r["seen"], r["bad"])
			}
		}
	}
}

// TestGlassColumnsFitTheirData: in the list and in the flat lanes a column is
// as wide as its data, only the title may be cut.
func TestGlassColumnsFitTheirData(t *testing.T) {
	t.Parallel()
	const body = `var bad=[];
function need(e){var g=document.createRange();g.selectNodeContents(e);return g.getBoundingClientRect().width;}
var rows=document.querySelectorAll('#glass .gl-list .gl-row');r.rows=rows.length;
[0,2,4].forEach(function(i){var w=0,c=0;Array.prototype.forEach.call(rows,function(row){var e=row.children[i];
if(!e.getClientRects().length)return;if(e.scrollWidth>e.clientWidth+1)bad.push('cut '+i+' '+e.textContent);
c=e.getBoundingClientRect().width;w=Math.max(w,need(e));});
if(c>w+24)bad.push('column '+i+' is '+Math.round(c)+' for '+Math.round(w));});
if(rows.length)r.title=rows[0].children[1].getBoundingClientRect().width;
r.lanes=0;Array.prototype.forEach.call(document.querySelectorAll('#glass .gl-still .gl-lane'),function(l){r.lanes++;
var st=l.children[1];if(st.scrollWidth>st.clientWidth+1)bad.push('cut state '+st.textContent);});
r.bad=bad.join('; ');`
	for _, size := range [][2]int{{960, 900}, {1440, 890}, {1536, 864}, {2576, 1400}} {
		r := glassValues(t, glassOpts{sessions: 5, full: true, look: "glass", theme: "dark", scene: "lanes"}, size[0], size[1], body)
		if r["rows"].(float64) == 0 || r["bad"] != "" || r["title"].(float64) < 200 {
			t.Errorf("at %v: %v rows, title %v, %v", size, r["rows"], r["title"], r["bad"])
		}
	}
}

// TestGlassCardShowsWhole: the card gets the height its lines need.
func TestGlassCardShowsWhole(t *testing.T) {
	t.Parallel()
	const body = `var c=document.querySelector('#glass .gl-card'),bad=[];
if(c.scrollHeight>c.clientHeight+1)bad.push('card scrolls by '+(c.scrollHeight-c.clientHeight));
Array.prototype.forEach.call(c.querySelectorAll('p'),function(p){if(p.scrollHeight>p.clientHeight+1)bad.push('cut line: '+p.textContent);});
r.bad=bad.join('; ');`
	for _, size := range [][2]int{{960, 900}, {1440, 890}, {1440, 1580}, {1536, 864}, {2576, 1400}} {
		o := glassOpts{sessions: 5, full: true, look: "glass", theme: "dark", scene: "lanes"}
		if r := glassValues(t, o, size[0], size[1], body); r["bad"] != "" {
			t.Errorf("at %v: %v", size, r["bad"])
		}
	}
}

// TestGlassSessionNames:a cloud session without a title is called by its time,
// a session without a project says "no project".
func TestGlassSessionNames(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 2, look: "glass", theme: "dark", scene: "lanes", untitled: []string{"fixture-00"},
		rows: func(rows []live.ListRow) {
			rows[0].Agent, rows[0].Project = "cowork-cloud", ""
			// A version 7 id: its head is a clock, so the short id is its tail.
			rows[1].Agent, rows[1].SessionID = "codex", "01993abc-1111-7222-8333-444455556666"
		}}
	r := glassValues(t, o, 1440, 890, `r.list=document.querySelector('#glass .gl-list').textContent;
r.lanes=document.querySelector('#glass .gl-still').textContent;`)
	for _, part := range []string{"list", "lanes"} {
		text := r[part].(string)
		if !regexp.MustCompile(`Cloud session \d\d:\d\d`).MatchString(text) {
			t.Errorf("%s does not call the cloud session by its time: %q", part, text)
		}
	}
	if !strings.Contains(r["list"].(string), "Codex 55556666") {
		t.Errorf("the list does not name the untitled session by tool and short id: %q", r["list"])
	}
	if !strings.Contains(r["lanes"].(string), "no project") {
		t.Errorf("the lanes do not say no project: %q", r["lanes"])
	}
}

// The session list never scrolls sideways: its tokens column stays in sight,
// also with long project names.
func TestGlassListNeverSideways(t *testing.T) {
	t.Parallel()
	const body = `var l=document.querySelector('#glass .gl-list'),p=l;r.wide=[];
while(p&&p.id!=='glass'){if(p.scrollWidth>p.clientWidth+1&&getComputedStyle(p).overflowX!=='visible')r.wide.push(p.className+' '+(p.scrollWidth-p.clientWidth));p=p.parentNode;}
var row=l.querySelector('.gl-row'),last=row.lastElementChild.getBoundingClientRect(),box=l.getBoundingClientRect();
if(last.right>box.right+1)r.wide.push('tokens out of sight by '+Math.round(last.right-box.right));
r.title=row.children[1].getBoundingClientRect().width;r.wide=r.wide.join('; ');`
	o := glassOpts{sessions: 5, full: true, look: "glass", theme: "dark", scene: "lanes", rows: func(rows []live.ListRow) {
		for i := range rows {
			rows[i].Project = "a-made-up-project-with-a-long-name"
		}
		rows[0].Agent = "cowork-cloud"
	}}
	for _, size := range [][2]int{{960, 900}, {1440, 890}, {1536, 864}, {2576, 1400}} {
		r := glassValues(t, o, size[0], size[1], body)
		if r["wide"] != "" || r["title"].(float64) < 150 {
			t.Errorf("at %v: title %v, %v", size, r["title"], r["wide"])
		}
	}
}
