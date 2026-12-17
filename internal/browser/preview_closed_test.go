package browser

// Run B52, turn B52.4: R6 of the blind check C:\ZND\10_holding\04_assets\2026-12-16_live-browser-panel_blind_check.md.
// A page that closes after it was ready leaves its window with no socket address, so the panel can say that the page
// closed itself. The server stays, so preview-stop still ends it.

import (
	"testing"
	"time"
)

func TestR6PageThatClosesAfterReadyLeavesTheWindowWithNoSocket(t *testing.T) {
	m, f, pf := previewMgr(t)
	gone := false
	m.E.PageURL = func(port int, id string) (string, error) {
		if gone {
			return "", ErrNoPage
		}
		return pf.pages[id], nil
	}
	pv := &previews{}
	plan := PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}
	pf.bind = []int{4001}
	if err := pv.open(*m, plan, 43211); err != nil {
		t.Fatal(err)
	}
	pv.advance(*m, 43211)
	if w := pv.windows(43211)[0]; w.Server.State != "live" || w.WS == "" {
		t.Fatalf("the page must be live first: %+v", w)
	}
	gone = true
	f.now = f.now.Add(6 * time.Second)
	pv.advance(*m, 43211)
	w := pv.windows(43211)[0]
	if w.WS != "" {
		t.Errorf("a closed page must have no socket address: %+v", w)
	}
	if w.Server.State != "live" {
		t.Errorf("the server of a closed page keeps running and stays live: %+v", w)
	}
	if !pv.dirty {
		t.Error("the state file must be written again")
	}
	pv.close(*m, 0, 43211)
	if len(pv.list) != 0 {
		t.Error("preview-stop must still find the window")
	}
}

// A page that is there is looked at only every few seconds, not on each tick.
func TestR6PageIsCheckedEveryFewSeconds(t *testing.T) {
	m, f, pf := previewMgr(t)
	calls := 0
	m.E.PageURL = func(port int, id string) (string, error) {
		calls++
		return pf.pages[id], nil
	}
	pv := &previews{}
	plan := PreviewPlan{Folder: `C:\w`, Config: "w", Argv: []string{"srv"}, Cwd: `C:\w`, Port: 4001, Address: "http://127.0.0.1:4001/"}
	pf.bind = []int{4001}
	if err := pv.open(*m, plan, 43211); err != nil {
		t.Fatal(err)
	}
	pv.advance(*m, 43211)
	base := calls
	for i := 0; i < 5; i++ {
		f.now = f.now.Add(500 * time.Millisecond)
		pv.advance(*m, 43211)
	}
	if calls-base > 1 {
		t.Errorf("a ready page was looked at %d times in 2.5 s, want at most 1", calls-base)
	}
}
