//go:build windows || darwin

package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Rule 20 of the UI standards (B20.2, inventory rows CC1 to CC15 of
// C:\ZND\10_holding\04_assets\2026-12-03_rule20_inventory.md): every screen
// names what it depends on and its data source, and a missing one shows plain
// words and what to do. The page tests read the page source for the words.

func TestRule20PageWords(t *testing.T) {
	rows := []struct{ id, needle string }{
		{"T-CC1", "Choose a folder to start."},
		{"T-CC2", "function rootGoneNote("},
		{"T-CC2", "The saved folder was not found"},
		{"T-CC3", "No units were found under the root folder"},
		{"T-CC3", "Source: the siteoffice.json of each unit"},
		{"T-CC4", "_board\\flows\\index.json"},
		{"T-CC4", "_board\\sprints\\index.json"},
		{"T-CC5", "'Could not read ' + p"},
		{"T-CC6", "has no board link"},
		{"T-CC7", "No Foreman boards were found"},
		{"T-CC8", "It needs BurnMon Dev running and python on PATH."},
		{"T-CC9", "Create it, or pick a root folder that has one in Settings."},
		{"T-CC12", "Sessions come from the snapshot of BurnMon Dev"},
		{"T-CC13", "stored in burnmon-dev-view.json"},
		{"T-CC15", "Select a part or a file to comment on."},
	}
	for _, r := range rows {
		if !strings.Contains(pageHTML, r.needle) {
			t.Errorf("%s: page.html lacks %q", r.id, r.needle)
		}
	}
}

// T-CC10: a missing and a stale snapshot read differently and both say what to do.
func TestRule20AgentsWords(t *testing.T) {
	miss := agentsView(agentsEnv(filepath.Join(t.TempDir(), "snapshot.json"), rigT0), 10)
	if !strings.Contains(miss.Line, "no BurnMon Dev snapshot") || !strings.Contains(miss.Line, "Start BurnMon Dev") {
		t.Errorf("missing snapshot line = %q", miss.Line)
	}
	stale := agentsView(agentsEnv(exampleSnap, time.Date(2026, 10, 23, 11, 0, 0, 0, time.UTC)), 10)
	if !strings.Contains(stale.Line, "out of date") || !strings.Contains(stale.Line, "Start BurnMon Dev") {
		t.Errorf("stale snapshot line = %q", stale.Line)
	}
	if strings.Contains(miss.Line, "is not running") || strings.Contains(stale.Line, "is not running") {
		t.Errorf("a stale file does not prove the app is off: %q / %q", miss.Line, stale.Line)
	}
}

// T-CC14: a picker fault is plain words with what to do, never an HRESULT.
func TestRule20PickerFaultIsPlain(t *testing.T) {
	e := bindEnv{}
	e.pickFolder = func(string) (string, bool, error) { return "", false, errors.New("Show: 0x80004005") }
	r := rootBrowse(e, "")
	if strings.Contains(r.Line, "0x") || !strings.Contains(r.Line, "Type the folder path") {
		t.Errorf("picker line = %q", r.Line)
	}
}
