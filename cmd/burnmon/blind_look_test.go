package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A model name and a short finding stand in full where the title column has
// room to spare.
func TestSessionsShowModelAndFindingWhereThereIsRoom(t *testing.T) {
	const script = `var bad=[];bmPage.go('sessions');var found={};
window.__shotSessions.forEach(function(s){s.models={'claude-haiku-made-up':1};found[s.session_id]=[{Kind:'expensive-turns'},{Kind:'expensive-turns'},{Kind:'expensive-turns'},{Kind:'expensive-turns'}];});
window.__bmSetSessions(__shotSessions,found);
var t=document.getElementById('t_sessions'),box=t.parentNode;
Array.prototype.forEach.call(t.querySelectorAll('tbody td .pill, tbody td .cut-cell'),function(c){if(c.scrollWidth>c.clientWidth+1&&!bad.length)bad.push('cut: '+c.textContent+' at '+c.clientWidth+' of '+c.scrollWidth);});
if(box.scrollWidth>box.clientWidth+1)bad.push('sideways by '+(box.scrollWidth-box.clientWidth));
return bad.join('; ')||'ok';`
	page := liveMadeUpPage(t, 90, "dark")
	for _, size := range [][2]int{{1536, 864}, {2576, 1400}} {
		if got := probe(t, page, size[0], size[1], script); got != "ok" {
			t.Errorf("%v: %s", size, got)
		}
	}
}

// The chosen day with a tall bar does not hide the lane behind it: such a bar
// is drawn see-through.
func TestStreetTallBarDoesNotHideItsLane(t *testing.T) {
	// Each day is chosen in turn, so the day with the tallest bar is among them.
	const script = `var c=document.getElementById('st_cv'),s=document.getElementById('st_days'),most=c.getAttribute('data-see'),n=+s.getAttribute('aria-valuemax');
if(most===null)return 'none';most=+most;
var key=function(k){s.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}));most=Math.max(most,+c.getAttribute('data-see'));};
key('Home');for(var i=0;i<n;i++)key('ArrowRight');return String(most);`
	page := madeUpPage(t, 90, "dark")
	for _, size := range [][2]int{{960, 900}, {1536, 864}} {
		got := probe(t, page, size[0], size[1], script)
		if got == "none" || got == "0" || strings.HasPrefix(got, "error") {
			t.Errorf("%v: %s see-through bars on a day with the most tokens", size, got)
		}
	}
}

// With BURNMON_SHOTS set to a folder: the sessions table and the street.
func TestBlindLookShots(t *testing.T) {
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("BURNMON_SHOTS names no folder")
	}
	page := liveMadeUpPage(t, 90, "dark")
	for name, open := range map[string]string{
		"street":   "bmPage.go('street')",
		"sessions": "bmPage.go('sessions');__shotSessions.forEach(function(s){s.models={'claude-haiku-made-up':1}});window.__bmSetSessions(__shotSessions,{})",
	} {
		p := strings.Replace(page, "</body>", "<script>setTimeout(function(){"+open+"},500);</script></body>", 1)
		chrome(t, p, 1536, 864, filepath.Join(out, "report_"+name+"_dark_1536x864.png"))
	}
}

// The top bar of BurnMon has the gap of the shared frame, as the other apps.
func TestBarHasTheGapOfTheFrame(t *testing.T) {
	page := liveMadeUpPage(t, 0, "dark")
	for _, size := range [][2]int{{960, 800}, {1536, 864}} {
		if got := probe(t, page, size[0], size[1], `return getComputedStyle(document.querySelector('.zf-top')).columnGap;`); got != "8px" {
			t.Errorf("%v: the gap in the bar is %s, the frame has 8px", size, got)
		}
	}
}
