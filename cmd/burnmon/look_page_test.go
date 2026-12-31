package main

// The pages Street and Will it last in headless Chrome, with made-up data and
// the bound functions stood in by the page itself. No running app.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"burnmon/internal/meter"
	"burnmon/internal/report"
	"burnmon/internal/schema"
	"burnmon/internal/store"
	"burnmon/internal/testexec"
)

func chromePath(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" || os.Getenv("BURNMON_NO_BROWSER") != "" {
		t.Skip("a test with a real browser needs a Windows desktop")
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		p := filepath.Join(os.Getenv(env), "Google", "Chrome", "Application", "chrome.exe")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Skip("Chrome is not installed")
	return ""
}

// madeUpPage is the app page over days made-up days (0 is an empty store).
func madeUpPage(t *testing.T, days int, theme string) string {
	t.Helper()
	page, _, _ := madeUp(t, days, theme)
	return page
}

// madeUp is madeUpPage with the app and the store behind it. The home and data
// folders are empty temp folders: no test reads the files of this computer.
func madeUp(t *testing.T, days int, theme string) (string, *app, *store.Store) {
	t.Helper()
	home := t.TempDir()
	for _, env := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(env, home)
	}
	a, st := limitsApp(t)
	now := time.Now()
	agents := []string{"claude-code", "cowork", "codex", "copilot-cli", "copilot-vscode", "hermes"}
	var events []schema.Event
	for d := range days {
		for j, agent := range agents {
			n := int64((d*7+j*13)%29+1) * 100000 / int64(j+1)
			if d%17 == 3 && j == 0 {
				n *= 9
			}
			events = append(events, schema.Event{Vendor: "anthropic", Agent: agent, SessionID: fmt.Sprintf("s%d-%d", d, j),
				RequestID: "1", At: now.AddDate(0, 0, -d).Add(-time.Duration(j) * time.Minute),
				Model: "claude-sonnet-4-5", Input: n, Title: fmt.Sprintf("made-up session %d %d with a long title that has to be cut", d, j)})
		}
	}
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	if days > 0 {
		in := fmt.Sprintf(`{"session_id":"s","rate_limits":{"seven_day":{"used_percentage":53,"resets_at":%d},"five_hour":{"used_percentage":21,"resets_at":%d}}}`,
			now.Add(72*time.Hour).Unix(), now.Add(2*time.Hour).Unix())
		if _, err := meter.Write(filepath.Join(a.dataFolder(), "meter"), []byte(in), now); err != nil {
			t.Fatal(err)
		}
	}
	return pageOf(t, a, st, theme, days > 1, len(events)), a, st
}

// pageOf is the app page over what the store holds now.
func pageOf(t *testing.T, a *app, st *store.Store, theme string, timed bool, turns int) string {
	t.Helper()
	start := time.Now()
	p, err := a.streetPayload(st)
	if err != nil {
		t.Fatal(err)
	}
	if timed {
		t.Logf("streetPayload over %d turns: %v", turns, time.Since(start))
	}
	js := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "</", `<\/`)
	}
	page, err := report.RenderApp([]byte(`{"surface_labels":{},"agent_labels":{},"sessions":[],"months":{},"generated_at":"2026-12-29T03:00:00Z","window_from":"2026-11-01","window_to":"2026-12-29"}`))
	if err != nil {
		t.Fatal(err)
	}
	page = a.applyAppChrome(page)
	stubs := "<script>window.bmStreet=function(id){setTimeout(function(){__bmStreetResolve(id," + js(p) + ");},0);};" +
		"window.bmLimits=function(){return Promise.resolve(" + js(a.limitsPayload(st, time.Now())) + ");};" +
		"window.bmLook=function(){return Promise.resolve({theme:'" + theme + "',glass:62,width:80,movement:false});};" +
		"window.bmSaveLook=function(){return Promise.resolve();};</script>"
	return strings.Replace(page, "<head>", "<head>"+stubs, 1)
}

// chrome opens page at size w x h and returns the document, or writes a shot.
func chrome(t *testing.T, page string, w, h int, shot string, flags ...string) string {
	t.Helper()
	exe := chromePath(t)
	dir, err := os.MkdirTemp("", "burnmon-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	f := filepath.Join(dir, "page.html")
	if err := os.WriteFile(f, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--headless=new", "--no-first-run", "--disable-background-networking", "--hide-scrollbars",
		"--user-data-dir=" + filepath.Join(dir, "profile"), fmt.Sprintf("--window-size=%d,%d", w+16, h+95), // headless keeps room for a frame
		"--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--virtual-time-budget=4000"}
	args = append(args, flags...)
	if shot != "" {
		args = append(args, "--screenshot="+shot)
	} else {
		args = append(args, "--dump-dom")
	}
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(f)}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	out, err := testexec.CommandContext(ctx, exe, append(args, u.String())...).Output()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	return string(out)
}

// probe runs script in the page after it has settled and returns what it gave.
func probe(t *testing.T, page string, w, h int, script string, flags ...string) string {
	t.Helper()
	page = strings.Replace(page, "</body>", `<script>setTimeout(function(){var out;try{out=(function(){`+script+
		`})();}catch(e){out='error '+e.message;}var d=document.createElement('pre');d.id='probe';d.textContent=out;document.body.appendChild(d);},1500);</script></body>`, 1)
	dom := chrome(t, page, w, h, "", flags...)
	m := regexp.MustCompile(`<pre id="probe">([^<]*)</pre>`).FindStringSubmatch(dom)
	if m == nil {
		t.Fatal("the probe did not run")
	}
	return m[1]
}

// TestPageNeverScrolls is run S rule 5 at the four sizes, three widths and
// three states. A card that cuts its own text counts as a fault too.
func TestPageNeverScrolls(t *testing.T) {
	const script = `var bad=[];var k=document.getElementById('kit');
	['street','last'].forEach(function(id){bmPage.go(id);
	[60,80,100].forEach(function(w){k.style.setProperty('--pw',w+'vw');
	var d=document.documentElement;
	if(d.scrollHeight>innerHeight||d.scrollWidth>innerWidth)bad.push(id+' '+w+' page scrolls');
	document.querySelectorAll('#'+id+' section, #rail, header.top').forEach(function(s){
	var r=s.getBoundingClientRect();
	if(r.bottom>innerHeight+1||r.right>innerWidth+1)bad.push(id+' '+w+' outside: '+(s.id||s.textContent.trim().slice(0,20)));
	if(s.id!=='lw_fc'&&s.id!=='rail'&&s.scrollHeight>s.clientHeight+1)bad.push(id+' '+w+' cut '+(s.scrollHeight-s.clientHeight)+'px: '+(s.id||s.textContent.trim().slice(0,20)));
	});});});
	return innerWidth+'x'+innerHeight+' '+(bad.join('; ')||'ok');`
	for _, days := range []int{0, 1, 90} {
		page := madeUpPage(t, days, "dark")
		for _, size := range [][2]int{{1600, 900}, {1440, 890}, {1280, 720}, {2560, 1440}} {
			got := probe(t, page, size[0], size[1], script)
			if !strings.HasSuffix(got, " ok") {
				t.Errorf("%d days at %v: %s", days, size, got)
			} else {
				t.Logf("%d days at %v: viewport %s", days, size, got)
			}
		}
	}
}

func TestStreetClickShowsDay(t *testing.T) {
	got := probe(t, madeUpPage(t, 90, "dark"), 1600, 900, `var n=function(){return document.getElementById('st_name').textContent;};
	var first=n();var b=document.querySelector('#st_stand [data-i]');b.click();
	return first+'|'+n()+'|'+document.getElementById('st_why').textContent+'|'+document.getElementById('st_price').textContent;`)
	p := strings.Split(got, "|")
	if len(p) != 4 || !strings.HasPrefix(p[0], "Today, ") || p[1] == p[0] || p[2] == "" || !strings.Contains(p[3], "at the API list price, not your bill.") {
		t.Errorf("got %q", got)
	}
}

func TestStreetKeyboard(t *testing.T) {
	got := probe(t, madeUpPage(t, 90, "dark"), 1600, 900, `var s=document.getElementById('st_days');
	var key=function(k){s.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}));return s.getAttribute('aria-valuenow');};
	return [s.getAttribute('aria-valuenow'),key('ArrowLeft'),key('PageDown'),key('Home'),key('End')].join(',');`)
	if got != "89,88,81,0,89" {
		t.Errorf("got %q", got)
	}
}

func TestStreetWithoutWebGL(t *testing.T) {
	got := probe(t, madeUpPage(t, 90, "dark"), 1600, 900, `var f=document.getElementById('st_flat');
	var rows=f.querySelectorAll('[data-i]');rows[1].click();
	return [f.classList.contains('hidden'),rows.length,document.getElementById('st_days').getAttribute('aria-valuenow')].join(',');`,
		"--disable-3d-apis")
	if got != "false,90,88" {
		t.Errorf("got %q", got)
	}
}

// TestLookTabChangesAndDiscards: a change shows at once, Discard puts the
// saved look back.
func TestLookTabChangesAndDiscards(t *testing.T) {
	got := probe(t, madeUpPage(t, 1, "dark"), 1600, 900, `var k=document.getElementById('kit');
	var v=function(){return k.style.getPropertyValue('--pw')+' '+k.style.getPropertyValue('--ga')+' '+k.getAttribute('data-t');};
	var el=function(i){return document.getElementById(i);};
	el('cc_settings_btn').click();el('cc_tab_look').click();
	var shown=el('cc_look').style.display,before=v();
	el('look_width').value='60';el('look_glass').value='100';el('look_theme').value='light';
	el('look_width').dispatchEvent(new Event('input',{bubbles:true}));
	var changed=v();el('look_discard').click();
	return [shown,before,changed,v()].join('|');`)
	if got != "block|80vw 0.62 dark|60vw 1.06 light|80vw 0.62 dark" {
		t.Errorf("got %q", got)
	}
}

func TestOldPagesOpenInTheShell(t *testing.T) {
	page := strings.Replace(madeUpPage(t, 1, "dark"), "<head>",
		`<head><script>window.__err='';window.addEventListener('error',function(e){window.__err+=e.message+';';});</script>`, 1)
	got := probe(t, page, 1600, 900, `var bad=[];['now','history','sessions','tools','about'].forEach(function(id){
	bmPage.go(id);var s=document.getElementById(id).getBoundingClientRect();
	if(!s.width||!s.height)bad.push(id+' is not shown');
	if(document.documentElement.scrollHeight>innerHeight)bad.push(id+' scrolls the page');});
	return bad.join(';')+window.__err||'ok';`)
	if got != "ok" {
		t.Errorf("got %q", got)
	}
}
