//go:build windows || (darwin && cgo)

package main

// The start of the window: the saved page is shown only when the page functions
// are there, and a page without them is never left as it is.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"burnmon/internal/winbind"
)

// startWindow records, in order, what the start asks of the window.
type startWindow struct {
	winbind.Recorder
	steps []string
	funcs map[string]any
}

func (w *startWindow) Bind(name string, f interface{}) error {
	if w.funcs == nil {
		w.funcs = map[string]any{}
	}
	w.funcs[name] = f
	w.steps = append(w.steps, "bind "+name)
	return w.Recorder.Bind(name, f)
}
func (w *startWindow) SetHtml(h string)  { w.steps = append(w.steps, "html "+h) }
func (w *startWindow) Navigate(u string) { w.steps = append(w.steps, "go "+u) }
func (w *startWindow) Dispatch(f func()) { f() }

func (w *startWindow) navigations() (n int) {
	for _, s := range w.steps {
		if strings.HasPrefix(s, "go ") {
			n++
		}
	}
	return n
}

// Every function is bound before the first page, with and without a saved one.
func TestBindBeforeFirstPage(t *testing.T) {
	for _, had := range []bool{false, true} {
		w := &startWindow{}
		openFirstPage(w, &app{htmlPath: "x.html"}, nil, func() {}, had)
		bound := 0
		for _, s := range w.steps {
			if strings.HasPrefix(s, "bind ") {
				bound++
				continue
			}
			break
		}
		if bound < len(appBindingNames)-2 { // bindFullscreen binds two by map order
			t.Errorf("saved page %v: only %d functions bound before the first page", had, bound)
		}
		if last := appBindingNames[len(appBindingNames)-1]; last != "bmPageReady" {
			t.Errorf("the ready report must be bound last, is %q", last)
		}
	}
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	main := string(src)[strings.Index(string(src), "func main()"):strings.Index(string(src), "func bindApp(")]
	if strings.Contains(main, "w.Navigate(toFileURL(a.htmlPath))") {
		t.Error("main shows the saved page itself, before the functions are proven there")
	}
}

// The saved page is shown when the first small page reports the functions, once.
func TestSavedPageWaitsForReady(t *testing.T) {
	w := &startWindow{}
	saved := openFirstPage(w, &app{htmlPath: "x.html"}, nil, func() {}, true)
	if w.navigations() != 0 || w.steps[len(w.steps)-1] != "html "+startPageHTML {
		t.Fatalf("before the report: %v", w.steps[len(w.steps)-1])
	}
	ready, ok := w.funcs["bmPageReady"].(func())
	if !ok {
		t.Fatal("no bmPageReady")
	}
	ready()
	ready()
	if saved.show() {
		t.Error("the saved page was shown a second time")
	}
	if w.navigations() != 1 {
		t.Errorf("%d navigations, want 1", w.navigations())
	}
}

// The first small page reports when the function is there, and loads again once
// when it is not.
func TestStartPageInBrowser(t *testing.T) {
	const marker = `<script>window.__seen=[];</script>`
	have := strings.Replace(startPageHTML, "<head>", "<head>"+marker+`<script>window.bmPageReady=function(){window.name+=' ready';};</script>`, 1)
	if got := probe(t, have, 800, 600, `return window.name;`); strings.TrimSpace(got) != "ready" {
		t.Errorf("with the function: %q", got)
	}
	none := strings.Replace(startPageHTML, "<head>", `<head><script>window.name+=' load';</script>`, 1)
	got := probe(t, none, 800, 600, `return window.name.split(' load').length-1;`)
	if got != "2" {
		t.Errorf("without the function: %s loads, want 2", got)
	}
}

// appPageWithout is the app page as the window has it when the functions were
// not registered in time: no bmPageData, no ccRefresh.
func appPageWithout(t *testing.T) string {
	t.Helper()
	return madeUpPage(t, 5, "dark")
}

// actThenSee runs action on the first load. A page that loaded again says
// "again".
func actThenSee(action string) string {
	return `if(window.name==='acted') return 'again|'+document.getElementById('cc_btn').textContent;
window.name='acted';` + action + `;return 'stayed|'+document.getElementById('cc_btn').textContent;`
}

func TestRefreshWithoutFunctionsLoadsAgain(t *testing.T) {
	got := probe(t, appPageWithout(t), 1536, 864, actThenSee(`document.getElementById('cc_btn').click()`))
	if got != "again|Refresh now" {
		t.Errorf("got %q", got)
	}
}

func TestUpdateWithoutFunctionsLoadsAgain(t *testing.T) {
	got := probe(t, appPageWithout(t), 1536, 864, actThenSee(`eval(`+jsQuote(updatePageJS)+`)`))
	if got != "again|Refresh now" {
		t.Errorf("got %q", got)
	}
}

// jsQuote is s as a JavaScript string literal.
func jsQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// The update does nothing on the first small page: a reload there would cancel
// the saved page on its way.
func TestUpdateLeavesStartPage(t *testing.T) {
	page := strings.Replace(startPageHTML, "<head>", `<head><script>window.bmPageReady=function(){};window.name+=' load';</script>`, 1)
	got := probe(t, page, 800, 600, `if(window.name.split(' load').length<3) eval(`+jsQuote(updatePageJS)+`);return window.name.split(' load').length-1;`)
	if got != "1" {
		t.Errorf("%s loads, want 1", got)
	}
}

// A page of an older build, with the same version number, does not pass for the
// page of this one: ccUpdate loads it again, and the window replaces it after
// the first collection.
func TestOlderBuildPageIsReplaced(t *testing.T) {
	a, _ := limitsApp(t)
	a.setPageBlob([]byte(`{}`))
	now := a.pageDataNow()
	if now.Version == version {
		t.Fatal("the page data names only the version number")
	}
	page := a.applyAppChrome("<body>" + stampAnchor + cliRebuildNotice + "</body>")
	if !strings.Contains(page, `p.version !== "`+now.Version+`"`) || !strings.Contains(page, buildMark()) {
		t.Error("the page does not carry the build of the page data")
	}
	f := t.TempDir() + "/dashboard.html"
	for body, want := range map[string]bool{page: false, strings.ReplaceAll(page, now.Version, version): true} {
		if err := os.WriteFile(f, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := olderPage(f); got != want {
			t.Errorf("older = %v, want %v", got, want)
		}
	}
}

// After the first collection a saved page of another build gives way to the new
// file; one of this build is updated in place.
func TestAfterCollection(t *testing.T) {
	for _, stale := range []bool{false, true} {
		w := &startWindow{}
		s := &savedPage{w: w, url: "file:///x", stale: stale}
		s.show()
		s.afterCollection()
		if want := 1 + map[bool]int{true: 1}[stale]; w.navigations() != want {
			t.Errorf("stale %v: %d navigations, want %d", stale, w.navigations(), want)
		}
	}
}
