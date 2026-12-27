//go:build windows || darwin

package main

import (
	"os"
	"strings"
	"testing"
)

// RP.3 Q12 (run U F5): closing the window of BurnMon Dev with a change held in a gear tab asks
// Save, Discard or Keep editing. The page reports the held state; the window swallows the close
// and asks the page; Save or Discard ends in the real close.
func TestGearReportsHeldToTheWindow(t *testing.T) {
	r := between(t, pageHTML, "function gearRender(tab){", "\n  }\n")
	if !strings.Contains(r, "gearReportHeld()") {
		t.Error("gearRender does not report the held state to the window")
	}
	rep := between(t, pageHTML, "function gearReportHeld(){", "\n  }\n")
	for _, want := range []string{"gearFirstDirty()", "bdevSetHeld"} {
		if !strings.Contains(rep, want) {
			t.Errorf("gearReportHeld lacks %s", want)
		}
	}
}

func TestWindowCloseAsksThroughTheGearCheck(t *testing.T) {
	ask := between(t, pageHTML, "window.bdevAskClose = function(){", "\n  };\n")
	for _, want := range []string{"gearFirstDirty()", "bdevCloseNow", "secSettingsOpen(true)", "gearRequestClose()", "gearWindowClose = true"} {
		if !strings.Contains(ask, want) {
			t.Errorf("bdevAskClose lacks %s", want)
		}
	}
	req := between(t, pageHTML, "function gearRequestClose(){", "\n  }\n")
	if !strings.Contains(req, "gearWindowClose") || !strings.Contains(req, "bdevCloseNow") {
		t.Error("gearRequestClose does not finish a window close once nothing is held")
	}
	keep := between(t, pageHTML, "document.getElementById('gearCloseKeep').addEventListener('click', function(){", "});")
	if !strings.Contains(keep, "gearWindowClose = false") {
		t.Error("Keep editing does not cancel the window close")
	}
}

func TestMainInstallsTheCloseGuard(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, want := range []string{"winbind.CloseGuard", "winbind.InstallCloseGuard", "bdevAskClose", `w.Bind("bdevSetHeld"`, `w.Bind("bdevCloseNow"`, "guard.SetHeld", "guard.CloseNow"} {
		if !strings.Contains(src, want) {
			t.Errorf("main.go lacks %s", want)
		}
	}
}

// RP.5 F8: bdevAskClose answers the guard by reporting the held state again, so the guard
// knows the check is on screen (a page that never answers lets the next close pass).
func TestRP6BdevAskCloseAnswersTheGuard(t *testing.T) {
	i := strings.Index(pageHTML, "window.bdevAskClose = function(){")
	if i < 0 {
		t.Fatal("page.html lacks bdevAskClose")
	}
	body := pageHTML[i : i+400]
	if !strings.Contains(body, "window.bdevSetHeld(true)") {
		t.Error("bdevAskClose does not answer the guard with bdevSetHeld(true)")
	}
}
