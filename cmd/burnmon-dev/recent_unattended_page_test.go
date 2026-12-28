//go:build windows || darwin

package main

import (
	"strings"
	"testing"
)

// Lane A run E added a pane "Recent unattended runs"; run U (D-S1, D-S8) took it
// out. The rows of the night are in the one sessions list for 30 minutes and in
// BurnMon's history after that. BurnMon Dev no longer reads the run E snapshot
// fields or the setting that drove them.
func TestRecentUnattendedPaneIsGone(t *testing.T) {
	page := idlePage()
	for _, gone := range []string{"secBodyRecentUnattended", "snap.recent_unattended", "recent_unattended_hours",
		`data-sec="recent_unattended"`, "recunat", "id:'recent_unattended'"} {
		if strings.Contains(page, gone) {
			t.Errorf("page still has %q", gone)
		}
	}
}
