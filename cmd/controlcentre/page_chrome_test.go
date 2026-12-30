//go:build windows

package main

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/testexec"
)

// In a real page the two decision calls go through the Start bindings: the
// value and the error come back by key.
func TestDecisionStartInChrome(t *testing.T) {
	if os.Getenv("BURNMON_NO_BROWSER") != "" {
		t.Skip("BURNMON_NO_BROWSER is set: a test with a real browser needs a desktop computer")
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
	// Not t.TempDir: Chrome may hold a profile file for a moment after it exits.
	dir, err := os.MkdirTemp("", "controlcentre-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	stubs := `<script>window.ccPreviewStart=function(k,r){setTimeout(function(){window.__ccResolve(k,{value:{token:'t-'+r.slug}})},300);return Promise.resolve()};` +
		`window.ccRunStart=function(k,t){setTimeout(function(){window.__ccResolve(k,{value:{},error:'refused '+t})},300);return Promise.resolve()};</script>`
	probe := `<script>setTimeout(function(){var out=[];function say(){if(out.length<2)return;var p=document.createElement('pre');p.id='probe';p.textContent=out.sort().join('|');document.body.appendChild(p)}` +
		`api.preview({slug:'ab'}).then(function(v){out.push('token '+v.token);say()});` +
		`api.run('t1').catch(function(e){out.push('error '+e);say()})},1000)</script>`
	page := strings.Replace(pageHTML, "</head>", stubs+"</head>", 1)
	i := strings.LastIndex(page, "</body>")
	if i < 0 {
		t.Fatal("the page has no </body>")
	}
	page = page[:i] + probe + page[i:]
	f := filepath.Join(dir, "page.html")
	if err := os.WriteFile(f, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(f)}
	for _, size := range []string{"--window-size=1536,864", "--window-size=960,900"} {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		out, err := testexec.CommandContext(ctx, chrome, "--headless=new", "--disable-gpu", "--no-first-run", "--disable-background-networking",
			"--user-data-dir="+filepath.Join(dir, "profile"), size, "--virtual-time-budget=6000", "--dump-dom", u.String()).Output()
		cancel()
		if err != nil {
			t.Fatalf("chrome: %v", err)
		}
		if !strings.Contains(string(out), `<pre id="probe">error refused t1|token t-ab</pre>`) {
			t.Errorf("%s: the answers did not come back", size)
		}
	}
}
