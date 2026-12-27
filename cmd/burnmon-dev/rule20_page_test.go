//go:build windows || darwin

package main

import (
	"os"
	"strings"
	"testing"
)

// Rule 20 of the UI standards (B20.2, inventory rows BD1 to BD27 of
// C:\ZND\10_holding\04_assets\2026-12-03_rule20_inventory.md): every screen
// names what it depends on and its data source, and a missing one shows plain
// words and what to do. The page tests read the page source for the words.
func TestRule20PageWords(t *testing.T) {
	page := idlePage()
	rows := []struct{ id, needle string }{
		{"T-BD2", "head.text + ' (snapshot.json)'"},
		{"T-BD3", "No current numbers are shown."},
		{"T-BD4", "Foreman gates are not read: set \"foreman_root\" in burnmon.json"},
		{"T-BD4", "secSourceFaults(snap)"},
		{"T-BD5", "var SEC_SOURCE = {"},
		{"T-BD5", "outcomes:'from the snapshot, last 24 hours'"},
		{"T-BD6", "No session burned tokens in the last 5 minutes."},
		{"T-BD7", "Not built yet"},
		{"T-BD8", "function secNoSnap("},
		{"T-BD8", "agents_map:'from the snapshot agent sessions'"},
		{"T-BD9", "No tokens burned in the last 30 minutes. Source: the live session trails."},
		{"T-BD10", "Source: the live trails of Claude Code, Codex, Copilot and Hermes on this computer."},
		{"T-BD11", "No vendor activity recorded yet. Source: the store"},
		{"T-BD12", "no usage in the store yet"},
		{"T-BD11", "renderSlowFaults(snap.faults || {})"},
		{"T-BD11", "faults.vendor_strip"},
		{"T-BD12", "faults.activity"},
		{"T-BD18", "faults.cloud_pull"},
		{"T-BD13", "No process samples yet."},
		{"T-BD14", "No turns in the last 30 minutes. Source: the live session trails."},
		{"T-BD15", "No per-core figures yet. Source: the process monitor of this window."},
		{"T-BD16", "Microsoft To Do is off. Turn it on with microsoft_todo_enabled in burnmon-dev.json."},
		{"T-BD16", "Sign in to read your Microsoft To Do tasks."},
		{"T-BD17", "Saved in burnmon-dev-view.json, next to burnmon.json."},
		{"T-BD18", "Close chips are hidden: set \"foreman_root\" in burnmon.json to the Foreman folder."},
		{"T-BD19", "The lamp settings are saved in burnmon-dev-view.json."},
		{"T-BD20", "Keep history is not known: the history could not be read. Reopen this tab."},
		{"T-BD21", "Source: the store."},
		{"T-BD22", "Foreman gates are not read: set \"foreman_root\" in burnmon.json."},
		{"T-BD27", "function paneFault("},
		{"T-BD27", "The last refresh failed"},
	}
	for _, r := range rows {
		if !strings.Contains(page, r.needle) {
			t.Errorf("%s: page.html lacks %q", r.id, r.needle)
		}
	}
}

// T-X1: BurnMon Dev shows a message when the store does not open.
func TestRule20StoreOpenMessage(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "fatalbox.Show(windowTitle, fatalbox.StoreOpenMessage(windowTitle, storePath, err))") {
		t.Error("T-X1: main.go shows no message when the store does not open")
	}
}

// T-BD23: the Station draws words when no session is open, and names its source.
func TestRule20StationWords(t *testing.T) {
	b, err := os.ReadFile("station/station.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "No open sessions. Source: the live session trails.") {
		t.Error("T-BD23: station.js draws no words for an empty Station")
	}
}

// T-X1, finding F8 (run B20): a store or sample store path that cannot be
// resolved or opened shows a message, never a silent exit.
func TestRule20StartupExitsShowMessage(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"fatalbox.StorePathMessage(windowTitle, err)",
		"fatalbox.StoreOpenMessage(windowTitle, sysPath, err)",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("main.go lacks %q", want)
		}
	}
}
