//go:build windows

package main

// The Glass look follows look.json, ticks every 2 s and uses one text, in
// headless Chrome with made-up data.

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

// glassProbe loads a Glass page, paints the made-up tick and returns what body
// hands to done.
func glassProbe(t *testing.T, o glassOpts, head, body string) string {
	t.Helper()
	page := strings.Replace(glassTestPage(t, o), "</head>", "<script>"+head+"</script></head>", 1)
	probe := `<script>setTimeout(function(){window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap)},1500);
setTimeout(function(){var done=function(v){var p=document.createElement('pre');p.id='probe';p.textContent=v;document.body.appendChild(p)};
var g=document.getElementById('glass');try{` + body + `}catch(e){done('error '+e.message)}},3000)</script>`
	page = strings.Replace(page, "</body>", probe+"</body>", 1)
	dom := headlessChrome(t, page, "--window-size=1456,985", "--virtual-time-budget=15000", "--dump-dom")
	m := regexp.MustCompile(`(?s)<pre id="probe">(.*?)</pre>`).FindSubmatch(dom)
	if m == nil {
		t.Fatal("the page gave no result")
	}
	return html.UnescapeString(string(m[1]))
}

const lookStub = `window.__file={theme:'light',glass:100,width:60,movement:false};window.__saved=[];
window.bdevLook=function(){return Promise.resolve(JSON.parse(JSON.stringify(window.__file)))};
window.bdevSaveLook=function(s){window.__saved.push(s.theme);window.__file=JSON.parse(JSON.stringify(s));return Promise.resolve()};`

func TestGlassFollowsLookFile(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 2, look: "glass", theme: "dark", scene: "lanes"}
	got := glassProbe(t, o, lookStub, `
var v=function(){var r=g.getBoundingClientRect();return [g.getAttribute('data-t'),g.style.getPropertyValue('--ga'),Math.round(r.width/innerWidth*100),Math.round((innerWidth-r.right)-r.left)].join(' ')};
var first=v();window.__file={theme:'dark',glass:62,width:80,movement:false};
setTimeout(function(){var second=v();document.getElementById('glTheme').click();
setTimeout(function(){done([first,second,v(),window.__saved.join(),document.getElementById('glTheme').textContent].join('|'))},300)},4000);`)
	// The button goes on from the dark of the file to system, and saves that.
	// What system gives depends on the computer, so data-t is not checked there.
	if !strings.HasPrefix(got, "light 1.06 60 0|dark 0.62 80 0|") || !strings.HasSuffix(got, "|system|Theme: system") {
		t.Errorf("got %q", got)
	}
}

// Glass ticks every 2 s at the fastest; Classic keeps its own beat.
func TestGlassBeatIsTwoSeconds(t *testing.T) {
	t.Parallel()
	for look, want := range map[string]string{"glass": "2000", "classic": "1000"} {
		o := glassOpts{sessions: 2, look: look, theme: "dark", scene: "lanes"}
		page := strings.Replace(glassTestPage(t, o), "</head>", "<script>window.__fixtureSnap.refresh_ms=1000;</script></head>", 1)
		page = strings.Replace(page, "</body>", `<script>setTimeout(function(){var p=document.createElement('pre');p.id='probe';p.textContent=String(window.__bdevRefreshMs);document.body.appendChild(p)},6000)</script></body>`, 1)
		dom := headlessChrome(t, page, "--window-size=1456,985", "--virtual-time-budget=12000", "--dump-dom")
		if m := regexp.MustCompile(`<pre id="probe">(.*?)</pre>`).FindSubmatch(dom); m == nil || string(m[1]) != want {
			t.Errorf("%s: beat %s, want %s", look, m, want)
		}
	}
}

func TestGlassFootSaysAge(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 2, look: "glass", theme: "dark", scene: "lanes"}
	got := glassProbe(t, o, "", `setTimeout(function(){done(g.querySelector('.gl-foot').textContent)},3000);`)
	if !regexp.MustCompile(`updated [1-9]\d* s ago, source: session files on this computer`).MatchString(got) {
		t.Errorf("foot %q", got)
	}
}

// Every text of every tab is IBM Plex Sans or JetBrains Mono, in one of the
// sizes of the scale.
func TestGlassTabsUseOneText(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 3, full: true, ended: 2, look: "glass", theme: "dark", scene: "lanes"}
	got := glassProbe(t, o, "", `var root=parseFloat(getComputedStyle(document.documentElement).fontSize),bad={},n=0;
var sizes=[.8,.86,1,1.12,1.75,2.1,2.2]; // 2.1 is the total of today
var check=function(where){Array.prototype.forEach.call(g.querySelectorAll('*'),function(e){
if(e.closest('svg')||/^(OPTION|SCRIPT|STYLE)$/.test(e.tagName)||!e.getClientRects().length)return;
if(!Array.prototype.some.call(e.childNodes,function(c){return c.nodeType===3&&c.textContent.trim()}))return;
n++;var s=getComputedStyle(e),f=s.fontFamily.split(',')[0].replace(/["']/g,''),r=parseFloat(s.fontSize)/root;
if(f!=='IBM Plex Sans'&&f!=='JetBrains Mono')bad[where+' '+e.tagName+'.'+e.className+' '+f]=1;
if(!sizes.some(function(x){return Math.abs(x-r)<.01}))bad[where+' '+e.tagName+'#'+e.id+'.'+e.className+' '+r.toFixed(2)]=1;});};
Array.prototype.forEach.call(g.querySelectorAll('[data-tab-id]'),function(b){var id=b.getAttribute('data-tab-id');g.querySelector('[data-tab-id="'+id+'"]').click();check(id)});
done(n>50?Object.keys(bad).slice(0,25).join('; ')||'ok':'only '+n+' texts');`)
	if got != "ok" {
		t.Errorf("got %q", got)
	}
}
