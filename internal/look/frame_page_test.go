package look

import (
	"context"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"burnmon/internal/testexec"
)

// frame_page_test.go runs the shared frame in headless Chrome with a temp
// profile, at the four widths of the spec.

var frameWidths = []string{"960", "1440", "1536", "2576"}

// framePage runs script on an empty kit page of width w and returns its result.
func framePage(t *testing.T, w, script string) string {
	t.Helper()
	if runtime.GOOS != "windows" || os.Getenv("BURNMON_NO_BROWSER") != "" {
		t.Skip("a test with a real browser needs a Windows desktop")
	}
	chrome := ""
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		p := filepath.Join(os.Getenv(env), "Google", "Chrome", "Application", "chrome.exe")
		if _, err := os.Stat(p); err == nil {
			chrome = p
			break
		}
	}
	if chrome == "" {
		t.Skip("Chrome is not installed")
	}
	page := `<!doctype html><meta charset="utf-8"><style>body{margin:0}.kit{height:800px}` + CSS + FrameCSS + `</style>` +
		`<div class="kit" id="k" data-t="dark"></div><pre id="out"></pre><script>` + FrameJS + `</script><script>
var k=document.getElementById('k');
function box(s){var r=k.querySelector(s).getBoundingClientRect();return [r.left,r.top,r.width,r.height].map(Math.round).join(',');}
function $(i){return document.getElementById(i);}
var out;try{out=(function(){` + script + `})();}catch(e){out='error '+e.message;}
document.getElementById('out').textContent=out;</script>`
	dir, err := os.MkdirTemp("", "burnmon-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	f := filepath.Join(dir, "page.html")
	if err := os.WriteFile(f, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(f)}
	out, err := testexec.CommandContext(ctx, chrome, "--headless=new", "--no-first-run", "--disable-background-networking",
		"--hide-scrollbars", "--window-size="+w+",900", "--user-data-dir="+filepath.Join(dir, "profile"), "--dump-dom", u.String()).Output()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindSubmatch(out)
	if m == nil {
		t.Fatal("no result in the page")
	}
	return html.UnescapeString(string(m[1]))
}

const frameMenu = `menu:[{id:'a',label:'One',icon:'1'},{id:'b',label:'Two',icon:'2'}]`

// The shared parts stand at the same pixel with and without a side menu.
func TestFrameSamePlace(t *testing.T) {
	const parts = `return ['.zf-top','.zf-back','.zf-name','.zf-theme','.zf-full','.zf-foot'].map(box).join(' ');`
	for _, w := range frameWidths {
		with := framePage(t, w, `ZFrame(k,{name:'App',`+frameMenu+`});`+parts)
		without := framePage(t, w, `ZFrame(k,{name:'App',menu:null});`+parts)
		if with != without || strings.HasPrefix(with, "error") {
			t.Errorf("%s wide: with a menu %s, without %s", w, with, without)
		}
	}
}

func TestFrameOrder(t *testing.T) {
	got := framePage(t, "1440", `var f=ZFrame(k,{name:'App',`+frameMenu+`});f.setTabs([{id:'look',label:'Look',el:document.createElement('div')}]);
var x=function(s){return k.querySelector(s).getBoundingClientRect().left;};
var y=function(s){return k.querySelector(s).getBoundingClientRect().top;};
var order=x('.zf-back')<x('.zf-name')&&x('.zf-name')<x('.zf-theme')&&x('.zf-theme')<x('.zf-full');
var menu=y('.zf-item')<y('.zf-icons')&&y('.zf-icons')<y('.zf-settings');
var wide=k.querySelector('.zf-menu').offsetWidth;k.querySelector('.zf-icons').click();
return [order,menu,wide>100,k.querySelector('.zf-menu').offsetWidth<80].join(',');`)
	if got != "true,true,true,true" {
		t.Errorf("order, menu order, wide menu, icons only: %s", got)
	}
}

// The width setting moves the whole frame, centred, with no gap beside the menu.
func TestFrameWidthMovesAll(t *testing.T) {
	got := framePage(t, "1440", `ZFrame(k,{name:'App',`+frameMenu+`});
return [60,80,100].map(function(w){k.style.setProperty('--pw',w+'%');
var r=function(s){return k.querySelector(s).getBoundingClientRect();};
var all=k.clientWidth,top=r('.zf-top'),menu=r('.zf-menu'),main=r('.zf-main'),foot=r('.zf-foot');
return [Math.round((top.width+32)/all*100),Math.round(menu.left-top.left),Math.round(main.left-menu.right),Math.round(top.right-main.right),Math.round(foot.left-top.left)].join(',');}).join(' ');`)
	if got != "60,0,16,0,0 80,0,16,0,0 100,0,16,0,0" {
		t.Errorf("got %q", got)
	}
}

// One size for all tabs, Save off until a change, a second click closes, and
// an unsaved change is asked about once.
func TestSettingsPanelSecondClick(t *testing.T) {
	got := framePage(t, "1440", `var f=ZFrame(k,{name:'App',`+frameMenu+`,ids:{settings:'set',panel:'pan'}});
var dirty=false,saved=0,dropped=0,short=document.createElement('div'),long=document.createElement('div');
long.style.height='3000px';
f.setTabs([{id:'a',label:'Look',el:short,tabId:'ta',foot:{saveId:'sv',discardId:'dc'},draft:function(){return dirty;},
save:function(){saved++;dirty=false;},discard:function(){dropped++;dirty=false;}},{id:'b',label:'More',el:long,tabId:'tb'}]);
var p=$('pan'),r=[],size=function(){return p.offsetWidth+'x'+p.offsetHeight;};
r.push(p.style.display);$('set').click();r.push(p.style.display);
var one=size();$('tb').click();r.push(one===size());
var body=p.querySelector('.zf-body');r.push(body.scrollHeight>body.clientHeight);
$('ta').click();r.push($('sv').textContent,$('sv').getAttribute('aria-disabled'));
$('sv').click();r.push(saved);
dirty=true;short.dispatchEvent(new Event('input',{bubbles:true}));r.push($('sv').getAttribute('aria-disabled'));
$('set').click();r.push(p.style.display,p.querySelector('.zf-state').textContent!=='');
$('set').click();r.push(p.style.display,dropped);
$('set').click();$('set').click();r.push(p.style.display);
$('set').click();document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}));r.push(p.style.display);
return r.join('|');`)
	want := "none|flex|true|true|Save Look|true|0|false|flex|true|none|1|none|none"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The button asks the app; without an app, or when it says no, the browser's own
// full screen is used.
func TestFrameFullScreenButton(t *testing.T) {
	got := framePage(t, "1440", `var app=0,browser=0,left=0;
document.documentElement.requestFullscreen=function(){browser++;return Promise.resolve();};
ZFrame(k,{name:'App',menu:null,fullscreen:function(){app++;return true;},exitFullscreen:function(){left++;}});
k.querySelector('.zf-full').click();
document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}));
return [app,left,k.querySelector('.zf-full').title].join('|');`)
	if got != "1|1|Full screen (F11)" {
		t.Errorf("got %q", got)
	}
}

// Rule 19: the line beside Save says whether there is something to save, also
// after a save and in the words of a failed one.
func TestSettingsStateBesideSave(t *testing.T) {
	got := framePage(t, "1440", `var f=ZFrame(k,{name:'App',`+frameMenu+`,ids:{settings:'set',panel:'pan',state:'st'}});
var dirty=false,fail=false,el=document.createElement('div');
f.setTabs([{id:'a',label:'Look',el:el,foot:{saveId:'sv',discardId:'dc'},draft:function(){return dirty;},
save:function(){if(fail){f.say('Not saved: made up',true);return;}dirty=false;},discard:function(){dirty=false;}}]);
var r=[],say=function(){r.push($('st').textContent);},change=function(){dirty=true;el.dispatchEvent(new Event('input',{bubbles:true}));};
$('set').click();say();change();say();$('sv').click();say();change();$('dc').click();say();
fail=true;change();$('sv').click();say();
return r.join('|');`)
	want := "No changes|Unsaved changes|Saved|No changes|Not saved: made up"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
