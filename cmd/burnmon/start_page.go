//go:build windows || (darwin && cgo)

package main

// The first page of the window. WebView2 registers the bound functions
// asynchronously, so a page that loads right after Bind can be without them. A
// saved dashboard is therefore shown only after a small first page has found
// the functions there.

import (
	"sync"
	"sync/atomic"
	"time"

	"burnmon/internal/store"
	"burnmon/internal/winbind"
)

// startPageHTML reports through bmPageReady, the function bound last. A page
// without it never gets it, so it loads again, once: window.name stays.
const startPageHTML = `<!doctype html><html><head><meta charset="utf-8"></head><body style="background:#0b1417"><script>
window.bmStartPage = true;
if(typeof window.bmPageReady === 'function') window.bmPageReady();
else if(window.name.indexOf('bm-again') < 0){ window.name += ' bm-again'; setTimeout(function(){ location.reload(); }, 300); }
</script></body></html>`

// startPageWait is how long the window waits for the report before it shows the
// saved page anyway; that page is replaced after the first collection.
const startPageWait = 3 * time.Second

// savedPage is the dashboard of an earlier run, shown once.
type savedPage struct {
	w     winbind.Window
	url   string
	once  sync.Once
	stale bool // written by another build: replaced after the first collection
}

// show puts the saved page in the window; false when it is there already.
func (s *savedPage) show() (first bool) {
	s.once.Do(func() {
		first = true
		s.w.Dispatch(func() { s.w.Navigate(s.url) })
	})
	return first
}

// afterCollection brings the first collection to the screen. A saved page that
// is not shown yet, or is of another build, gives way to the file just written.
func (s *savedPage) afterCollection() {
	if s.show() {
		return
	}
	if s.stale {
		s.w.Dispatch(func() { s.w.Navigate(s.url) })
		return
	}
	s.w.Dispatch(func() { s.w.Eval(updatePageJS) })
}

// openFirstPage binds the page functions and then puts the first page in the
// window: the warming page on a first run, and else the small page that leads
// to the saved dashboard, which is returned.
func openFirstPage(w winbind.Window, a *app, st *store.Store, resetWSLTicker func(), hadDashboard bool) *savedPage {
	var saved *savedPage
	var ready atomic.Pointer[savedPage]
	a.pageReady = func() {
		if s := ready.Load(); s != nil {
			s.show()
		}
	}
	if hadDashboard {
		saved = &savedPage{w: w, url: toFileURL(a.htmlPath), stale: olderPage(a.htmlPath)}
		ready.Store(saved)
	}
	bindApp(w, a, st, resetWSLTicker)
	startUICheckServer(w)
	if saved == nil {
		w.SetHtml(warmingPageHTML())
		return nil
	}
	w.SetHtml(startPageHTML)
	time.AfterFunc(startPageWait, func() { saved.show() })
	return saved
}
