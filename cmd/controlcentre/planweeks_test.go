//go:build windows || darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/centre"
	"burnmon/internal/settings"
)

// weeksEnv is a bind env whose znd.json and controlcentre.json live in one temp folder.
func weeksEnv(t *testing.T, znd, centreJSON string) bindEnv {
	t.Helper()
	e, _, _ := rootEnv(t, false)
	e.dataDir = t.TempDir()
	if znd != "" {
		writeTo(t, e.dataDir, "znd.json", znd)
	}
	if centreJSON != "" {
		writeTo(t, e.dataDir, "controlcentre.json", centreJSON)
	}
	return e
}

// The planning grid takes plan_weeks of znd.json (run B23): 4 builds four weeks, no key and no old file two.
func TestStateReadsPlanWeeksFromZndJSON(t *testing.T) {
	e := weeksEnv(t, `{"plan_weeks":"4"}`, `{"weeks":2}`)
	if got := stateNow(e, StateRequest{Rows: 10}).Planning.Weeks; got != 4 {
		t.Errorf("plan_weeks 4: grid has %d weeks", got)
	}
	e = weeksEnv(t, `{}`, "")
	if got := stateNow(e, StateRequest{Rows: 10}).Planning.Weeks; got != 2 {
		t.Errorf("no key: grid has %d weeks", got)
	}
}

// Migration, read only: no plan_weeks key reads the old weeks of controlcentre.json and writes nothing.
func TestStateMigrationReadsOldWeeks(t *testing.T) {
	e := weeksEnv(t, `{"scene":"x"}`, `{"weeks":4}`)
	if got := stateNow(e, StateRequest{Rows: 10}).Planning.Weeks; got != 4 {
		t.Errorf("old weeks 4: grid has %d weeks", got)
	}
	b, _ := os.ReadFile(filepath.Join(e.dataDir, "znd.json"))
	if string(b) != `{"scene":"x"}` {
		t.Errorf("znd.json was written: %q", b)
	}
}

func TestPlanWeeksBindingValueNoteAndSave(t *testing.T) {
	e := weeksEnv(t, `{"plan_weeks":"7"}`, "")
	v := planWeeksNow(e)
	if v.Weeks != 2 || !strings.Contains(v.Note, `plan_weeks is "7"`) {
		t.Errorf("bad value: %+v", v)
	}
	if err := planWeeksSet(e, 3); err == nil {
		t.Error("3 was accepted")
	}
	if err := planWeeksSet(e, 4); err != nil {
		t.Fatal(err)
	}
	if v := planWeeksNow(e); v.Weeks != 4 || v.Note != "" {
		t.Errorf("after save: %+v", v)
	}
	if w, _ := settings.PlanWeeks("", e.dataDir); w != 4 {
		t.Errorf("znd.json reads %d", w)
	}
}

// Scope step 4: a Save of the page keeps the old weeks of controlcentre.json as it was, whatever the page
// sends, so the migration read still has it. The horizon is saved by ccPlanWeeksSet only.
func TestSettingsSetKeepsTheOldWeeks(t *testing.T) {
	e := weeksEnv(t, "", "")
	e.settingsPath = filepath.Join(e.dataDir, centre.SettingsFile)
	cur := centre.DefaultSettings()
	cur.Weeks = 4
	e.settings.set(cur)
	saved, err := settingsSet(e, centre.Settings{Width: 60, Menu: "text", Weeks: 2, Theme: "dark"})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Weeks != 4 {
		t.Errorf("saved weeks %d, want the old 4 kept", saved.Weeks)
	}
	loaded, _ := centre.LoadSettings("", e.dataDir)
	if loaded.Weeks != 4 || loaded.Width != 60 {
		t.Errorf("file holds %+v", loaded)
	}
}

// The page reads and saves the horizon through znd.json: its own base value, held outside the page settings,
// written by the page's one Save, polled with the skin, and the note shown under the row.
func TestPageWeeksRowUsesZndJSON(t *testing.T) {
	if !strings.Contains(pageHTML, "var planWeeksSt") {
		t.Error("no planWeeksSt")
	}
	if sb := pageFunc(t, "settingBase"); !strings.Contains(sb, "key === 'weeks'") || !strings.Contains(sb, "planWeeksSt.weeks") {
		t.Errorf("settingBase does not read the horizon from planWeeksSt:\n%s", sb)
	} else if !strings.Contains(sb, "planWeeksSt.note ? 0") {
		// A bad plan_weeks must leave no button as the base, so choosing 2 weeks turns Save on.
		t.Errorf("settingBase gives a base that a button equals while the note is set:\n%s", sb)
	}
	hs := pageFunc(t, "heldSave")
	if !strings.Contains(hs, "k !== 'weeks'") {
		t.Error("heldSave still sends weeks with the page settings")
	}
	if !strings.Contains(hs, "api.planWeeksSet(hd.settings.weeks)") {
		t.Error("heldSave does not save weeks through api.planWeeksSet")
	}
	if sp := pageFunc(t, "skinPoll"); !strings.Contains(sp, "api.planWeeks()") {
		t.Error("skinPoll does not read the horizon")
	}
	ps := pageFunc(t, "pageSettings")
	if !strings.Contains(ps, "planweeksline") || !strings.Contains(ps, "planWeeksSt.note") {
		t.Error("the Settings page shows no note under the Planning horizon row")
	}
}
