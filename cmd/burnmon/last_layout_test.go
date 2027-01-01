package main

// Will it last in two columns, and the words of "What stands out". Made-up data.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lastPage is the app page on "Will it last" with a forecast of one week.
func lastPage(t *testing.T, theme string) string {
	t.Helper()
	const stub = `<script>window.bmForecast=function(){var p=[],q=[];['2026-12-28','2026-12-29','2026-12-30','2026-12-31','2027-01-01','2027-01-02','2027-01-03'].forEach(function(d,i){p.push({date:d,tokens:1000000+i*90000});q.push({date:d,tokens:800000+i*150000});});
return Promise.resolve({locked:false,plan:p,live:q,end_of_day_tokens:1200000,end_of_month_tokens:34000000,error_band_pct:0.12,scored_weeks:3});};</script>`
	page := strings.Replace(madeUpPage(t, 90, theme), "<head>", "<head>"+stub, 1)
	return strings.Replace(page, "</body>", `<script>setTimeout(function(){bmPage.go('last');},300);</script></body>`, 1)
}

const lastBoxes = `var el=function(i){return document.getElementById(i);};
var box=function(i){return el(i).closest('section').getBoundingClientRect();};
var week=box('lw_graph'),fc=box('lw_fc'),five=box('lf_head'),helps=box('lw_helps'),other=box('lw_tools'),bad=[];
var must=function(ok,what){if(!ok)bad.push(what);};`

// A wide column with the week line and the forecast under it, each half the
// height, and a small column with the 5 hours, what helps and the other tools.
// The two gaps stand on one line and both graphs fill their pane.
func TestLastTwoColumns(t *testing.T) {
	const script = lastBoxes + `
must(Math.abs(week.left-fc.left)<2&&Math.abs(week.width-fc.width)<2&&fc.top>week.bottom,'forecast not under the line');
must(Math.abs(week.height-fc.height)<4,'heights '+week.height+' '+fc.height);
[five,helps,other].forEach(function(r){must(r.left>week.right&&Math.abs(r.left-five.left)<2,'not in the small column');});
must(five.width<week.width/2.5,'small column is '+five.width);
must(helps.top>five.bottom&&other.top>helps.bottom,'order of the small column');
must(Math.abs(five.top-week.top)<2&&Math.abs(other.bottom-fc.bottom)<2,'columns do not end together');
must(Math.abs(helps.bottom-week.bottom)<2&&Math.abs(other.top-fc.top)<2,'gaps not on one line: '+helps.bottom+' '+week.bottom);
// Chart.js holds a resize back until the next frame, and headless Chrome may
// draw none: finish it here.
var ch=Chart.getChart(el('ch_forecast'));ch.stop();ch.resize();
var g=el('lw_graph').getBoundingClientRect(),c=el('now_forecast_chartbox').getBoundingClientRect(),cv=el('ch_forecast').getBoundingClientRect(),w=el('now_forecast').getBoundingClientRect();
must(week.bottom-g.bottom<22,'empty under the line '+(week.bottom-g.bottom));
must(c.height>fc.height*0.55&&c.height-cv.height<28&&c.height>=cv.height,'forecast chart '+c.height+' of '+fc.height+', canvas '+cv.height);
must(w.height>0&&w.bottom<=fc.bottom&&fc.bottom-w.bottom<22,'the two lines '+(fc.bottom-w.bottom));
must(document.documentElement.scrollHeight<=innerHeight,'page scrolls');
[].forEach.call(document.querySelectorAll('#last section'),function(s){must(s.scrollHeight<=s.clientHeight+1,(s.id||s.querySelector('h1,h2').textContent)+' scrolls '+(s.scrollHeight-s.clientHeight));});
var first=Chart.getChart(el('ch_forecast')).data.labels[0];
must(first==='Mon 28 Dec','first date '+first);
return bad.join('; ')||'ok';`
	page := lastPage(t, "dark")
	for _, c := range [][2]int{{1536, 864}, {1600, 900}, {2560, 1440}} {
		if got := probe(t, page, c[0], c[1], script); got != "ok" {
			t.Errorf("%v: %s", c, got)
		}
	}
}

func TestLastStacksWhenNarrow(t *testing.T) {
	const script = lastBoxes + `var all=[week,fc,five,helps,other];
all.forEach(function(r,i){must(Math.abs(r.left-week.left)<2,'pane '+i+' stands beside');if(i)must(r.top>=all[i-1].bottom,'pane '+i+' overlaps');must(r.height>60,'pane '+i+' is '+r.height);});
return bad.join('; ')||'ok';`
	if got := probe(t, lastPage(t, "dark"), 960, 1000, script); got != "ok" {
		t.Errorf("got %s", got)
	}
}

// The forecast is drawn in the colours of the theme on screen, also when the
// theme changed after its first drawing.
func TestForecastGridFollowsTheTheme(t *testing.T) {
	got := probe(t, lastPage(t, "light"), 1536, 864,
		`return Chart.getChart(document.getElementById('ch_forecast')).options.scales.y.grid.color;`)
	if got != "#D6DEE7" {
		t.Errorf("grid of the light theme is %q", got)
	}
}

// The week line is drawn again when its pane changes size. Headless Chrome sends
// no resize notices in this mode, so the test keeps the watchers and calls them.
func TestWeekLineFollowsItsPane(t *testing.T) {
	const stub = `<script>window.__ro=[];window.ResizeObserver=function(cb){this.observe=function(el){__ro.push([cb,el]);};this.unobserve=this.disconnect=function(){};};</script>`
	page := strings.Replace(lastPage(t, "dark"), "<head>", "<head>"+stub, 1)
	got := probe(t, page, 1536, 864, `var s=document.getElementById('lw_graph');document.getElementById('last').style.height='560px';
	__ro.forEach(function(w){if(w[1]===s.parentNode)w[0]([]);});
	var y=Math.max.apply(null,[].map.call(s.querySelectorAll('text'),function(t){return +t.getAttribute('y');}));
	return Math.round(s.getBoundingClientRect().height-y);`)
	if got != "6" {
		t.Errorf("the lowest label stands %s px above the bottom, want 6", got)
	}
}

// TestLastShots writes pictures of Will it last and Street when BURNMON_SHOTS
// names a folder.
func TestLastShots(t *testing.T) {
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("BURNMON_SHOTS is not set")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []string{"dark", "light"} {
		last := lastPage(t, theme)
		const show = `setTimeout(function(){bmPage.go('last');},300);`
		pages := map[string]string{"last": last, "street": strings.Replace(last, show, strings.Replace(show, "'last'", "'street'", 1), 1)}
		for id, page := range pages {
			for _, c := range [][2]int{{1536, 864}, {2560, 1440}} {
				chrome(t, page, c[0], c[1], filepath.Join(out, fmt.Sprintf("%s_%s_%d.png", id, theme, c[0])), "--virtual-time-budget=12000")
			}
		}
	}
}

// With no day to name, "What stands out" says so for its 30 days.
func TestNothingStandsOutLine(t *testing.T) {
	got := probe(t, madeUpPage(t, 2, "dark"), 1536, 864, `return document.getElementById('st_stand').textContent;`)
	if got != "No day of the last 30 days stands out." {
		t.Errorf("got %q", got)
	}
}
