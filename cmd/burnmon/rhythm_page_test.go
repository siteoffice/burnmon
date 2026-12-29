package main

// One look file, one text and a refresh that never loads the page again, in
// headless Chrome with made-up data.

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// probeLate is probe for a script that needs the page's own timers: it runs
// body after 1.5 s, and body calls done(value) when it is ready.
func probeLate(t *testing.T, page string, body string) string {
	t.Helper()
	page = strings.Replace(page, "</body>", `<script>setTimeout(function(){
var done=function(out){if(document.getElementById('probe'))return;var d=document.createElement('pre');d.id='probe';d.textContent=out;document.body.appendChild(d);};
var $=function(i){return document.getElementById(i);};
try{`+body+`}catch(e){done('error '+e.message);}},1500);</script></body>`, 1)
	dom := chrome(t, page, 1600, 900, "", "--virtual-time-budget=20000")
	at := strings.LastIndex(dom, `<pre id="probe">`)
	if at < 0 {
		t.Fatal("the probe did not run")
	}
	out, _, _ := strings.Cut(dom[at+len(`<pre id="probe">`):], "</pre>")
	return out
}

func TestLookScriptHasTheGoFormula(t *testing.T) {
	got := probe(t, madeUpPage(t, 1, "dark"), 1600, 900,
		`return [52,62,81,100].map(function(g){return ZLook.alpha(g).toFixed(2);}).join(' ')+'|'+ZLook.age(2)+'|'+ZLook.age(125);`)
	if got != "0.52 0.62 0.84 1.06|2 s|2 min" {
		t.Errorf("got %q", got)
	}
}

// A change another app wrote shows within 5 s. An open draft stays.
func TestLookTakesOutsideChange(t *testing.T) {
	page := strings.Replace(madeUpPage(t, 1, "dark"), "</head>",
		`<script>window.__file={theme:'dark',glass:62,width:80,movement:false};
window.bmLook=function(){return Promise.resolve(JSON.parse(JSON.stringify(window.__file)));};</script></head>`, 1)
	got := probeLate(t, page, `var k=$('kit');
var v=function(){return k.style.getPropertyValue('--pw')+' '+k.style.getPropertyValue('--ga')+' '+k.getAttribute('data-t');};
window.__file={theme:'light',glass:100,width:60,movement:false};
setTimeout(function(){var first=v();
$('cc_settings_btn').click();$('cc_tab_look').click();
$('look_width').value='100';$('look_width').dispatchEvent(new Event('input',{bubbles:true}));
window.__file={theme:'dark',glass:62,width:80,movement:false};
setTimeout(function(){done(first+'|'+v());},5000);},5000);`)
	if got != "60vw 1.06 light|100vw 1.06 light" {
		t.Errorf("got %q", got)
	}
}

// The width setting moves the top bar and the menu too: no gap beside the menu.
func TestWidthMovesTheWholeFrame(t *testing.T) {
	got := probe(t, madeUpPage(t, 1, "dark"), 1600, 900, `var k=document.getElementById('kit');
return [60,80,100].map(function(w){k.style.setProperty('--pw',w+'vw');
var box=function(s){return k.querySelector(s).getBoundingClientRect();};
var top=box('header.top'),rail=box('#rail'),page=box('#pages'),wrap=box('#street');
return [Math.round(top.width/innerWidth*100),Math.round(rail.left-top.left),Math.round(wrap.left-rail.right),Math.round(top.right-page.right)].join(',');}).join(' ');`)
	// Each frame: its share of the window (less the 16 px padding), the menu at
	// its left edge, 16 px to the page, the page to its right edge.
	if got != "58,0,16,0 78,0,16,0 98,0,16,0" {
		t.Errorf("got %q", got)
	}
}

// Refresh and the timed collection swap the data in place.
func TestRefreshKeepsThePlace(t *testing.T) {
	page, a, _ := madeUp(t, 90, "dark")
	now := time.Now()
	if a.pageDataNow() != nil {
		t.Fatal("there is page data before a collection")
	}
	sessions := make([]map[string]any, 60)
	for i := range sessions {
		sessions[i] = map[string]any{"session_id": "s" + string(rune('A'+i%26)) + string(rune('A'+i/26)), "title": "invoice made up", "agent": "codex",
			"surface": "cli", "start": now.Format(time.RFC3339), "end": now.Format(time.RFC3339), "calls": 1, "tokens": 10}
	}
	blob := func(n int) []byte {
		b, err := json.Marshal(map[string]any{"surface_labels": map[string]string{}, "agent_labels": map[string]string{},
			"months": map[string]any{}, "sessions": sessions[:n], "generated_at": now.Format(time.RFC3339),
			"window_from": "2026-11-01", "window_to": "2026-12-29"})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	a.setPageBlob(blob(60))
	data, err := json.Marshal(a.pageDataNow())
	if err != nil {
		t.Fatal(err)
	}
	a.setPageBlob(blob(50))
	next, err := json.Marshal(a.pageDataNow())
	if err != nil {
		t.Fatal(err)
	}
	page = strings.Replace(page, "</head>", "<script>window.__next="+strings.ReplaceAll(string(data), "</", `<\/`)+
		";window.__after="+strings.ReplaceAll(string(next), "</", `<\/`)+
		";window.bmPageData=function(){return Promise.resolve(window.__next);};window.bmSessionInsight=function(id){setTimeout(function(){__bmSessionInsightResolve(id,[]);},0);};</script></head>", 1)
	got := probeLate(t, page, `window.__same=1;bmPage.go('sessions');
window.ccUpdate().then(function(){
var q=$('f_q');q.value='invoice';q.dispatchEvent(new Event('input'));
document.querySelector('#t_sessions .col-findings').click();
var box=document.querySelector('#t_sessions').closest('.scroll');box.scrollTop=120;
$('cc_settings_btn').click();$('cc_s_priceStd').value='31.5';
window.__next=window.__after;
setTimeout(function(){window.ccUpdate().then(function(){
done([window.__same,box.scrollTop,q.value,document.querySelectorAll('#t_sessions .finding-row:not(.hidden)').length,
$('cc_s_priceStd').value,$('cc_settings_overlay').style.display,$('s_count').textContent,bmPage.current()].join('|'));});},500);
});`)
	if got != "1|120|invoice|1|31.5|flex|50 of 50 sessions shown|sessions" {
		t.Errorf("got %q", got)
	}
}

// The foot line counts the age of the live numbers and names their source.
func TestFootSaysAge(t *testing.T) {
	page := strings.Replace(madeUpPage(t, 1, "dark"), "</head>",
		`<script>var n=0;window.bmLive=function(){return n++?new Promise(function(){}):Promise.resolve({sessions:[],chart:[]});};</script></head>`, 1)
	got := probeLate(t, page, `setTimeout(function(){done($('bm_updated').textContent);},3000);`)
	if !strings.HasPrefix(got, "updated ") || !strings.HasSuffix(got, " s ago, source: session files on this computer") || strings.HasPrefix(got, "updated 0 ") {
		t.Errorf("got %q", got)
	}
}

// Every text of every page is IBM Plex Sans or JetBrains Mono, in one of the
// sizes of the scale.
func TestPagesUseOneText(t *testing.T) {
	const script = `var root=parseFloat(getComputedStyle(document.documentElement).fontSize),bad={};
var want=Math.min(24,Math.max(13,13+(innerWidth-1280)*.0036));
if(Math.abs(root-want)>0.1)bad['root size '+root]=1;
var sizes=[.8,.86,1,1.12,1.75,2.2];
var check=function(where){Array.prototype.forEach.call(document.querySelectorAll('#kit *'),function(e){
if(e.closest('svg')||e.tagName==='OPTION'||e.tagName==='SCRIPT'||e.tagName==='STYLE'||!e.getClientRects().length)return;
var text=Array.prototype.some.call(e.childNodes,function(n){return n.nodeType===3&&n.textContent.trim();})||/^(INPUT|SELECT)$/.test(e.tagName)&&e.type!=='range'&&e.type!=='checkbox';
if(!text)return;var s=getComputedStyle(e);
var f=s.fontFamily.split(',')[0].replace(/["']/g,'');var r=parseFloat(s.fontSize)/root;
if(f!=='IBM Plex Sans'&&f!=='JetBrains Mono')bad[where+' '+e.tagName+'.'+e.className+' '+f]=1;
if(!sizes.some(function(x){return Math.abs(x-r)<.01;}))bad[where+' '+e.tagName+'#'+e.id+'.'+e.className+' '+r.toFixed(2)]=1;});};
['street','last','now','history','sessions','tools','about'].forEach(function(id){bmPage.go(id);check(id);});
document.getElementById('cc_settings_btn').click();
['sub','src','hist','look'].forEach(function(t){document.getElementById('cc_tab_'+t).click();check('settings-'+t);});
return Object.keys(bad).slice(0,25).join('; ')||'ok';`
	for _, days := range []int{0, 90} {
		if got := probe(t, madeUpPage(t, days, "dark"), 1600, 900, script); got != "ok" {
			t.Errorf("%d days: %s", days, got)
		}
	}
}

// The panes of the old pages have the fill of every other pane.
func TestPaneFillEqual(t *testing.T) {
	got := probe(t, madeUpPage(t, 1, "dark"), 1600, 900, `var fill=function(s){var c=getComputedStyle(document.querySelector(s));return c.backgroundImage+' '+c.backgroundColor;};
var a=fill('#rail');bmPage.go('now');var b=fill('#now .pane');return a===b?'ok':a+' / '+b;`)
	if got != "ok" {
		t.Errorf("got %q", got)
	}
}
