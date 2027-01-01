package main

// Street and Will it last after the second look: names on one row, the chosen
// day free to see, Why this day and the room of Will it last. Made-up data.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNamesOneRow: from 1440 wide all seven names stand in one row, narrower in
// two at most. None is cut, hidden, over another or over the bars.
func TestNamesOneRow(t *testing.T) {
	const script = streetNames + `return [l.length,rows,bad.join('; ')||'ok',Math.round(mid.width)+' '+l.map(function(a){return a.w}).join('+')].join('|');`
	page := madeUpPage(t, 90, "dark")
	for _, c := range []struct{ w, h, rows int }{{1440, 890, 1}, {1536, 864, 1}, {2560, 1440, 1}, {1280, 720, 2}, {960, 1000, 2}} {
		streetShot(t, page, "street", c.w, c.h)
		p := strings.Split(probe(t, page, c.w, c.h, script), "|")
		if len(p) != 4 || p[0] != "7" || p[2] != "ok" {
			t.Errorf("%dx%d: %v", c.w, c.h, p)
			continue
		}
		if rows, _ := strconv.Atoi(p[1]); rows > c.rows {
			t.Errorf("%dx%d: %d rows, want at most %d: %s", c.w, c.h, rows, c.rows, p[3])
		}
	}
}

// streetShot writes a picture of a page when BURNMON_SHOTS names a folder.
func streetShot(t *testing.T, page, id string, w, h int) {
	t.Helper()
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" || (w != 1536 && w != 960) {
		return
	}
	page = strings.Replace(page, "</body>", `<script>setTimeout(function(){bmPage.go('`+id+`');},300);</script></body>`, 1)
	chrome(t, page, w, h, filepath.Join(out, fmt.Sprintf("m6_%s_%d.png", id, w)))
}

// TestFreeDay: the days newer than the chosen one are low and see-through.
// With today chosen there are none.
func TestFreeDay(t *testing.T) {
	got := probe(t, madeUpPage(t, 90, "dark"), 1536, 864, `var c=document.getElementById('st_cv'),s=document.getElementById('st_days');
	var key=function(k){s.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}));};
	var today=c.getAttribute('data-front');key('PageDown');key('PageDown');
	var old=c.getAttribute('data-front');key('End');
	return [today,old,c.getAttribute('data-front')].join('|');`)
	p := strings.Split(got, "|")
	if len(p) != 3 || p[0] != "0,0.00,0.25" || p[2] != p[0] {
		t.Fatalf("got %q", got)
	}
	var n int
	var high, opacity float64
	if _, err := fmt.Sscanf(p[1], "%d,%f,%f", &n, &high, &opacity); err != nil || n < 14 || high > .35 || opacity != .25 {
		t.Errorf("14 days back: %q", p[1])
	}
}

// TestWhyClick: a session of "Why this day" opens Sessions on that day with
// that session marked, and the day filter can be taken off.
func TestWhyClick(t *testing.T) {
	got := probe(t, madeUpPage(t, 90, "dark"), 1536, 864, `var el=function(i){return document.getElementById(i);};
	var b=document.querySelector('#st_top [data-sid]'),id=b.getAttribute('data-sid');
	window.__bmSetSessions([{session_id:id,title:'picked one',agent:'claude-code',surface:'cli',start:new Date().toISOString(),end:new Date().toISOString(),calls:1,tokens:1,models:{}},
	{session_id:'old',title:'other day',agent:'claude-code',surface:'cli',start:'2020-01-01T10:00:00Z',end:'2020-01-01T10:00:00Z',calls:1,tokens:1,models:{}}],{});
	b.click();
	var rows=function(){return [].map.call(document.querySelectorAll('#t_sessions tbody tr[data-sid]'),function(r){return (r.getAttribute('data-sid')===id?'top':r.getAttribute('data-sid'))+(r.classList.contains('picked')?'*':'');}).join(' ');};
	var first=[el('sessions').classList.contains('hidden'),rows(),el('f_day_chip').classList.contains('hidden')];
	el('f_day_chip').click();
	return first.concat([rows()]).join('|');`)
	if got != "false|top*|false|top old" {
		t.Errorf("got %q", got)
	}
}

// TestWhyFits: a big day shows its three sessions whole at 1536 x 864.
func TestWhyFits(t *testing.T) {
	page := madeUpPage(t, 90, "dark")
	const pick = `document.querySelector('#st_stand [data-i]').click();`
	if out := os.Getenv("BURNMON_SHOTS"); out != "" {
		chrome(t, strings.Replace(page, "</body>", "<script>setTimeout(function(){"+pick+"},600);</script></body>", 1),
			1536, 864, filepath.Join(out, "m6_bigday_1536.png"))
	}
	got := probe(t, page, 1536, 864, pick+`var b=document.getElementById('st_whybody');
	return [b.querySelectorAll('[data-sid]').length,b.scrollHeight-b.clientHeight].join(',');`)
	if got != "3,0" && got != "3,-0" {
		t.Errorf("sessions, hidden px: %q", got)
	}
}

// TestLastUsesRoom: the forecast stands under the line, the limits right of it,
// and nothing on the page needs a scroll.
func TestLastUsesRoom(t *testing.T) {
	page := madeUpPage(t, 90, "dark")
	streetShot(t, page, "last", 1536, 864)
	streetShot(t, page, "last", 960, 1000)
	got := probe(t, page, 1536, 864, `bmPage.go('last');var bad=[];
	var el=function(i){return document.getElementById(i);};
	var line=el('lw_graph').closest('section').getBoundingClientRect();
	['lw_fc','lf_head','lw_tools'].forEach(function(id){var s=el(id).closest('section'),r=s.getBoundingClientRect();
	if(id==='lw_fc'){if(r.top<line.bottom)bad.push(id+' is not under the line');}
	else if(r.left<line.right)bad.push(id+' is not right of the line');
	[s].concat([].slice.call(s.querySelectorAll('.scr'))).forEach(function(e){if(e.scrollHeight>e.clientHeight+1)bad.push(id+' scrolls '+(e.scrollHeight-e.clientHeight));});});
	return bad.join('; ')||'ok';`)
	if got != "ok" {
		t.Errorf("got %q", got)
	}
}
