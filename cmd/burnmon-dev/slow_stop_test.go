//go:build windows

package main

import (
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
)

// A Stop that takes 3 seconds leaves the window free the whole time.
func TestSlowStopKeepsWindowFree(t *testing.T) {
	js := make(chan string, 64)
	dispatch := func(f func()) { f() }
	eval := func(s string) { js <- s }
	quick := func(key string, call func() (any, error)) {
		t.Helper()
		start := time.Now()
		bdevControlStart(dispatch, eval, key, call)
		if d := time.Since(start); d > 100*time.Millisecond {
			t.Errorf("call %s held the window for %v", key, d)
		}
	}

	quick("1", func() (any, error) {
		time.Sleep(3 * time.Second)
		return controls.RunResult{ExitCode: 0}, nil
	})
	done := time.After(10 * time.Second)
	for {
		select {
		case s := <-js:
			if strings.HasPrefix(s, `window.__bdevControlResolve && window.__bdevControlResolve("1", `) {
				return
			}
		case <-done:
			t.Fatal("no answer of the run")
		case <-time.After(200 * time.Millisecond):
			quick("2", func() (any, error) { return nil, nil })
		}
	}
}

// The page wraps the Start bindings, so ctlPreview and ctlRun keep their promises.
func TestPageWrapsControlStart(t *testing.T) {
	page := idlePage()
	for _, want := range []string{
		"window.__bdevControlResolve = function(key, r){",
		"window.bdevControlPreview = function(req){",
		"window.bdevControlRun = function(token){",
		"window.bdevControlPreviewStart(k, a)",
		"window.bdevControlRunStart(k, a)",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

// In a real page the two control calls go through the Start bindings: the value
// and the error come back by key.
func TestControlStartInChrome(t *testing.T) {
	stubs := `<script>window.bdevControlPreviewStart=function(k,r){setTimeout(function(){window.__bdevControlResolve(k,{value:{token:'t-'+r.target}})},300);return Promise.resolve()};` +
		`window.bdevControlRunStart=function(k,t){setTimeout(function(){window.__bdevControlResolve(k,{value:{},error:'refused '+t})},300);return Promise.resolve()};</script>`
	probe := `<script>setTimeout(function(){var out=[],t0=Date.now();function say(){if(out.length<2)return;var p=document.createElement('pre');p.id='probe';p.textContent=out.sort().join('|');document.body.appendChild(p)}` +
		`window.bdevControlPreview({control:'stop',target:'ab12'}).then(function(v){out.push('token '+v.token);say()});` +
		`window.bdevControlRun('t1').catch(function(e){out.push('error '+e);say()})},1000)</script>`
	page := glassTestPage(t, glassOpts{})
	page = strings.Replace(page, "</head>", stubs+"</head>", 1)
	page = strings.Replace(page, "</body>", probe+"</body>", 1)
	for _, size := range []string{"--window-size=1536,864", "--window-size=960,900"} {
		dom := string(headlessChrome(t, page, size, "--virtual-time-budget=6000", "--dump-dom"))
		if !strings.Contains(dom, `<pre id="probe">error refused t1|token t-ab12</pre>`) {
			i := strings.Index(dom, `<pre id="probe">`)
			t.Errorf("%s: probe not as wanted (at %d)", size, i)
		}
	}
}
