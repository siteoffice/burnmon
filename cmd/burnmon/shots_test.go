package main

// Shots of every page, at every size of run S, dark and light. With the folder
// of the design in BURNMON_MOCKUP, a page that the design draws gets one
// picture with the design left and the build right.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/history"
	"burnmon/internal/testexec"
)

// mockupRuntime draws a design screen: it fills the holes, the lists and the
// conditions of the <x-dc> template. The address gives the page and the theme.
const mockupRuntime = `(function(){
window.DCLogic=class{constructor(p){this.props=p;}setState(s){Object.assign(this.state,s);}forceUpdate(){}};
document.addEventListener('DOMContentLoaded',function(){
var root=document.querySelector('x-dc');
var src=root.innerHTML.replace(/<(\/?)sc-(for|if)\b/g,'<$1template data-$2');
var C=eval('('+document.querySelector('script[data-dc-script]').textContent+')');
var c=new C({});var q=location.hash.slice(1).split(',');if(q[0])c.state.v=q[0];if(q[1])c.state.t=q[1];
var vals=c.renderVals();
function get(s,k){return k.replace(/[{}\s]/g,'').split('.').reduce(function(o,p){return o==null?o:o[p];},s);}
function fill(node,s){
if(node.nodeType===3){node.nodeValue=node.nodeValue.replace(/\{\{[^}]*\}\}/g,function(m){var v=get(s,m);return v==null?'':v;});return;}
if(node.nodeType!==1&&node.nodeType!==11)return;
if(node.nodeName==='TEMPLATE'){var out=document.createDocumentFragment();
if(node.hasAttribute('data-if')){if(get(s,node.getAttribute('value'))){var f=node.content.cloneNode(true);fill(f,s);out.appendChild(f);}}
else{(get(s,node.getAttribute('list'))||[]).forEach(function(it){var f=node.content.cloneNode(true),x=Object.assign({},s);x[node.getAttribute('as')]=it;fill(f,x);out.appendChild(f);});}
node.replaceWith(out);return;}
if(node.attributes)Array.prototype.slice.call(node.attributes).forEach(function(a){
if(a.value.indexOf('{{')<0)return;var whole=/^\{\{[^}]*\}\}$/.test(a.value);var v=whole?get(s,a.value):null;
if(typeof v==='function'){node.removeAttribute(a.name);if(a.name==='ref')v(node);return;}
node.setAttribute(a.name,a.value.replace(/\{\{[^}]*\}\}/g,function(m){var w=get(s,m);return w==null?'':w;}));});
Array.prototype.slice.call(node.childNodes).forEach(function(n){fill(n,s);});}
var box=document.createElement('template');box.innerHTML=src;fill(box.content,vals);
var head=box.content.querySelector('helmet');if(head){while(head.firstChild)document.head.appendChild(head.firstChild);head.remove();}
root.replaceWith(box.content);
if(c.componentDidMount)c.componentDidMount();
});})();`

// mockupCopy puts the design screen and its kit in a new folder, with the
// small runtime above as support.js. Nothing of the design goes in the repo.
func mockupCopy(t *testing.T, from string) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range []string{"Main.dc.html", "kit/kit.css", "kit/kit.js", "kit/three.js", "kit/street.jpg"} {
		b, err := os.ReadFile(filepath.Join(from, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		if f == "Main.dc.html" {
			// A browser moves an unknown tag out of a table, a template stays.
			b = []byte(strings.NewReplacer("<sc-for ", "<template data-for ", "</sc-for>", "</template>",
				"<sc-if ", "<template data-if ", "</sc-if>", "</template>").Replace(string(b)))
		}
		to := filepath.Join(dir, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "support.js"), []byte(mockupRuntime), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func fileURL(path, hash string) string {
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(path), Fragment: hash}
	return u.String()
}

// liveMadeUpPage is madeUpPage with the pages of today fed from the same store.
func liveMadeUpPage(t *testing.T, days int, theme string) string {
	t.Helper()
	page, a, st := madeUp(t, days, theme)
	live, err := a.liveSnapshot(st)
	if err != nil {
		t.Fatal(err)
	}
	hist, err := a.historyPayload(st, history.Filter{Period: "week"})
	if err != nil {
		t.Fatal(err)
	}
	strip, err := a.vendorStrip(st)
	if err != nil {
		t.Fatal(err)
	}
	fc, err := a.forecastPayload(st)
	if err != nil {
		t.Fatal(err)
	}
	js := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "</", `<\/`)
	}
	var sessions []map[string]any
	for i := range 40 {
		at := time.Now().Add(-time.Duration(i*7) * time.Hour).UTC().Format(time.RFC3339)
		sessions = append(sessions, map[string]any{"session_id": fmt.Sprintf("m%d", i), "title": fmt.Sprintf("made-up session %d with a title that is long enough to be cut at a narrow width", i),
			"project": fmt.Sprintf("demo-%d", i%4), "agent": []string{"claude-code", "codex", "hermes"}[i%3], "surface": "cli", "start": at, "end": at,
			"calls": 10 + i, "tokens": 100000 * (i + 1), "cost": float64(i) / 3, "cost_per_call": 0.02, "models": map[string]any{"made-up model": 1}})
	}
	if days == 0 {
		sessions = nil
	}
	stubs := "<script>window.bmLive=function(){return Promise.resolve(" + js(live) + ");};" +
		"window.bmHistory=function(id){setTimeout(function(){__bmHistoryResolve(id," + js(hist) + ");},0);};" +
		"window.bmVendorStrip=function(){return Promise.resolve(" + js(strip) + ");};" +
		"window.bmForecast=function(){return Promise.resolve(" + js(fc) + ");};" +
		"window.bmSessionInsight=function(id){setTimeout(function(){__bmSessionInsightResolve(id,[]);},0);};" +
		"window.__shotSessions=" + js(sessions) + ";</script>"
	if days > 0 {
		page = strings.Replace(page, `"months":{}`, `"months":{"2026-12":{"by_tool":{"demo-connector":{"calls":120,"sessions":14},"demo-skill":{"calls":60,"sessions":9},"demo-plugin":{"calls":25,"sessions":4}}}}`, 1)
	}
	return strings.Replace(page, "<head>", "<head>"+stubs, 1)
}

func TestLookShots(t *testing.T) {
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("BURNMON_SHOTS names no folder")
	}
	design := ""
	if from := os.Getenv("BURNMON_MOCKUP"); from != "" {
		design = mockupCopy(t, from)
	}
	drawn := map[string]string{"street": "hist", "last": "last", "sessions": "ses", "look": "set"}
	offline := "--host-resolver-rules=MAP * ~NOTFOUND"
	for _, theme := range []string{"dark", "light"} {
		page := liveMadeUpPage(t, 90, theme)
		// The almost empty example: a store without turns.
		empty := liveMadeUpPage(t, 0, theme)
		for _, size := range [][2]int{{960, 800}, {1440, 890}, {1536, 864}, {2576, 1400}} {
			w, h := size[0], size[1]
			for _, name := range []string{"street", "last", "sessions", "history", "now", "tools"} {
				p := strings.Replace(empty, "</body>", `<script>setTimeout(function(){bmPage.go('`+name+`');},500);</script></body>`, 1)
				chrome(t, p, w, h, filepath.Join(out, fmt.Sprintf("s3_%s_%s_%dx%d_empty.png", name, theme, w, h)), offline)
			}
			for _, name := range []string{"street", "last", "sessions", "history", "now", "tools", "about", "look"} {
				open := "bmPage.go('" + name + "');window.__bmSetSessions(__shotSessions,{});"
				if name == "look" {
					open = "document.getElementById('cc_settings_btn').click();document.getElementById('cc_tab_look').click();"
				}
				p := strings.Replace(page, "</body>", `<script>setTimeout(function(){`+open+`},500);</script></body>`, 1)
				file := filepath.Join(out, fmt.Sprintf("s3_%s_%s_%dx%d.png", name, theme, w, h))
				screen, ok := drawn[name]
				if !ok || design == "" {
					chrome(t, p, w, h, file, offline)
					continue
				}
				tmp := t.TempDir()
				build, left := filepath.Join(tmp, "build.png"), filepath.Join(tmp, "design.png")
				chrome(t, p, w, h, build, offline)
				shoot(t, fileURL(filepath.Join(design, "Main.dc.html"), screen+","+theme), w, h, left, offline)
				pair := fmt.Sprintf(`<body style="margin:0;background:#888;display:flex;gap:8px;font:16px sans-serif">`+
					`<div>design<br><img src="%s" width="%d"></div><div>build<br><img src="%s" width="%d"></div>`,
					fileURL(left, ""), w/2, fileURL(build, ""), w/2)
				chrome(t, pair, w+8, (h+95)/2+24, file, offline, "--allow-file-access-from-files")
			}
		}
	}
}

// shoot takes a shot of the page at address u.
func shoot(t *testing.T, u string, w, h int, file string, flags ...string) {
	t.Helper()
	exe := chromePath(t)
	args := []string{"--headless=new", "--no-first-run", "--disable-background-networking", "--hide-scrollbars",
		"--user-data-dir=" + filepath.Join(t.TempDir(), "profile"), fmt.Sprintf("--window-size=%d,%d", w, h),
		"--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--virtual-time-budget=6000", "--screenshot=" + file}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if _, err := testexec.CommandContext(ctx, exe, append(append(args, flags...), u)...).Output(); err != nil {
		t.Fatalf("chrome: %v", err)
	}
}
