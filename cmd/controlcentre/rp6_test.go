//go:build windows || darwin

package main

import (
	"strings"
	"testing"
)

// Run RP, turn RP.6: repairs of the RP.5 findings in the Control Centre page. Source checks,
// as in settings_hold_test.go.

// F5: Discard in the close check while a Save runs must not close the window. heldDiscard says
// whether it discarded, the check button is off while the Save runs, and the window closes
// only after a real discard.
func TestRP6DiscardDuringSaveDoesNotClose(t *testing.T) {
	d := pageFunc(t, "heldDiscard")
	if !strings.Contains(d, "return false") || !strings.Contains(d, "return true") {
		t.Error("heldDiscard does not report whether it discarded")
	}
	l := pageFunc(t, "leaveAsk")
	if strings.Contains(l, "heldDiscard(); proceed();") {
		t.Error("the check closes after Discard without asking whether it discarded")
	}
	for _, need := range []string{"if (!heldDiscard()) return;", "held.busy"} {
		if !strings.Contains(l, need) {
			t.Errorf("leaveAsk lacks %q", need)
		}
	}
}

// F9 (rule 13): in the Waits list every row only selects on a click, flow or sprint; Open and
// the Open board button open. The list is one kind of list, so its rows act alike.
func TestRP6WaitsRowsSelectOnClick(t *testing.T) {
	w := pageFunc(t, "wireOpen")
	if !strings.Contains(w, "selectOnly") {
		t.Error("wireOpen has no selectOnly switch")
	}
	if !strings.Contains(pageHTML, "wireOpen(b, pick, true)") {
		t.Error("the Waits list does not wire its rows as select-only")
	}
}

// F8: the page answers the close ask by reporting the held state again, so the guard knows the
// check is on screen and keeps swallowing; a page that never answers lets the next close pass.
func TestRP6AskCloseAnswersTheGuard(t *testing.T) {
	mustContain(t, "askClose", "api.held(true)")
}
