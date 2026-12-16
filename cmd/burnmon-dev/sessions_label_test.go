package main

import (
	"strings"
	"testing"
)

// The header prints the open sessions of the snapshot file, with their states on
// hover. The old label "N sessions", counted from the page's own one-second read, is gone.
func TestHeaderPrintsTheOpenSessions(t *testing.T) {
	if strings.Contains(pageHTML, "function sessionsLabel(") {
		t.Error("the page still has sessionsLabel")
	}
	body := pageFuncBody(t, "renderHeaderOpen")
	for _, want := range []string{"getElementById('hdrSessions')", "secReading.snapshot", "el.textContent = w.open", "w.tip"} {
		if !strings.Contains(body, want) {
			t.Errorf("renderHeaderOpen lacks %q", want)
		}
	}
	if !strings.Contains(pageFuncBody(t, "secRender"), "renderHeaderOpen();") {
		t.Error("a new snapshot does not redraw the header number")
	}
}
