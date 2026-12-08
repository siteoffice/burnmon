package sections

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// D-S4: Status keeps one pane, the top row, with Waits on you, Agents map and
// the other parts of the top row. The Sessions and Recent unattended panes are gone.
func TestStatusPanes(t *testing.T) {
	var status []Pane
	for _, p := range Panes {
		if p.Section == "status" {
			status = append(status, p)
		}
	}
	if len(status) != 1 || status[0].ID != "status_row1" {
		t.Fatalf("status panes = %+v, want only status_row1", status)
	}
	want := []string{Waits, Outcomes, Burn, Git, AgentsMap}
	if !reflect.DeepEqual(status[0].Parts, want) {
		t.Errorf("status_row1 parts = %v, want %v", status[0].Parts, want)
	}
	for _, id := range IDs {
		if id == "sessions" || id == "recent_unattended" {
			t.Errorf("part %q still exists", id)
		}
	}
}

// D-S1 and D-S5: the section "Sessions, last 30 min" holds the chart, then one list.
func TestSessionsSectionHoldsChartThenList(t *testing.T) {
	var ids []string
	for _, p := range Panes {
		if p.Section == "sessions_30min" {
			ids = append(ids, p.ID)
		}
	}
	want := []string{"burn_30min", "sessions_list", "vendor_strip", "activity_heatmap", "turn_ticker"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("sessions_30min panes = %v, want %v", ids, want)
	}
}

// D-S6: the new defaults add up, per mode, for the shown panes of each shown section.
func TestDefaultPctAddsUp(t *testing.T) {
	d := Default()
	for _, mode := range []string{ModeStandard, ModePlain} {
		secs := d.ShownSections(mode)
		sum := 0
		for _, s := range secs {
			sum += DefaultSectionsPct[mode][s]
		}
		if sum != 100 {
			t.Errorf("%s: shown sections add up to %d, want 100", mode, sum)
		}
		for _, s := range secs {
			sum := 0
			for _, p := range d.ShownPanes(mode, s) {
				sum += DefaultPanesPct[mode][p]
			}
			if sum != 100 {
				t.Errorf("%s: panes of %s add up to %d, want 100", mode, s, sum)
			}
		}
		if err := d.CheckPct(mode, d.SectionsPctOf(mode), d.PanesPctOf(mode)); err != nil {
			t.Errorf("%s: defaults refused: %v", mode, err)
		}
	}
	want := map[string]int{"status_row1": 100, "burn_30min": 25, "sessions_list": 37, "vendor_strip": 15, "activity_heatmap": 10, "turn_ticker": 13}
	for k, v := range want {
		if DefaultPanesPct[ModeStandard][k] != v {
			t.Errorf("standard %s = %d, want %d", k, DefaultPanesPct[ModeStandard][k], v)
		}
	}
	wantPlain := map[string]int{"status_row1": 100, "burn_30min": 35, "sessions_list": 40, "vendor_strip": 25}
	for k, v := range wantPlain {
		if DefaultPanesPct[ModePlain][k] != v {
			t.Errorf("plain %s = %d, want %d", k, DefaultPanesPct[ModePlain][k], v)
		}
	}
	if !d.OnIn(ModeStandard, SessionsList) || !d.OnIn(ModePlain, SessionsList) {
		t.Error("the sessions list is off at install")
	}
}

// D-S7: a saved file that names the old panes loads without loss. The tick of
// sessions becomes the tick of the list; old pane percents fall back to the defaults.
func TestMigrateOldPanes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "view.json")
	body := `{"plain_mode": false, "overall_scrollbar": false,
 "parts_standard": {"waits": true, "sessions": false, "recent_unattended": true, "burn_30min": true},
 "parts_plain": {"sessions": true},
 "sections_pct": {"standard": {"status": 20, "sessions_30min": 50}},
 "panes_pct": {"standard": {"status_row1": 60, "sessions": 40, "recent_unattended": 15, "burn_30min": 40}, "plain": {"burn_30min": 40}}}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	st := Load(path)
	if st.OnIn(ModeStandard, SessionsList) {
		t.Error("standard: a switched-off sessions tick must switch the list off")
	}
	if !st.OnIn(ModePlain, SessionsList) {
		t.Error("plain: a switched-on sessions tick must switch the list on")
	}
	if !st.OnIn(ModeStandard, Waits) || !st.OnIn(ModeStandard, Burn30) {
		t.Error("other ticks lost")
	}
	// The panes of the old section fall back to the defaults; status_row1 is
	// another section's pane and keeps its saved 60 (blind check F2).
	wantStd := map[string]int{"status_row1": 60, "burn_30min": 25, "sessions_list": 37, "vendor_strip": 15,
		"activity_heatmap": 10, "turn_ticker": 13}
	if got := st.PanesPctOf(ModeStandard); !reflect.DeepEqual(got, wantStd) {
		t.Errorf("standard panes after migration = %v, want %v", got, wantStd)
	}
	// A mode that never named an old pane keeps what the person saved.
	if got := st.PanesPctOf(ModePlain); !reflect.DeepEqual(got, map[string]int{"burn_30min": 40}) {
		t.Errorf("plain panes = %v, want the saved {burn_30min:40}", got)
	}
	if got := st.SectionsPctOf(ModeStandard); got["status"] != 20 || got["sessions_30min"] != 50 {
		t.Errorf("section numbers lost: %v", got)
	}
	// The migrated state saves in the new shape.
	if err := Save(path, st); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), `"recent_unattended"`) || strings.Contains(string(b), `"sessions":`) {
		t.Errorf("old keys survive the save: %s", b)
	}
}

// Blind check F2: a file that names an old pane resets only the panes of the
// section that held the old panes. System, Process groups, Processes and the
// Status pane keep their saved numbers; the old keys are gone.
func TestMigrateOldPanesKeepsOtherSections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "view.json")
	body := `{"plain_mode": false, "overall_scrollbar": false,
 "panes_pct": {"standard": {"status_row1": 100, "sessions": 40, "recent_unattended": 15, "burn_30min": 55,
  "vendor_strip": 5, "system": 70, "process_groups": 30, "processes": 33}}}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Load(path).PanesPctOf(ModeStandard)
	for k, want := range map[string]int{"system": 70, "process_groups": 30, "processes": 33, "status_row1": 100} {
		if got[k] != want {
			t.Errorf("%s = %d, want the saved %d", k, got[k], want)
		}
	}
	for _, id := range []string{"burn_30min", "sessions_list", "vendor_strip", "activity_heatmap", "turn_ticker"} {
		if got[id] != DefaultPanesPct[ModeStandard][id] {
			t.Errorf("%s = %d, want the install %d", id, got[id], DefaultPanesPct[ModeStandard][id])
		}
	}
	if _, ok := got["sessions"]; ok {
		t.Errorf("old key sessions survives: %v", got)
	}
}

// D-P1: one name per pane and per section, the same in the gear and on the screen.
func TestPaneWords(t *testing.T) {
	for _, p := range Panes {
		w, ok := PaneNames[p.ID]
		if !ok {
			t.Errorf("pane %s has no name in words.go", p.ID)
		}
		if p.Label != w {
			t.Errorf("pane %s label %q differs from words.go %q", p.ID, p.Label, w)
		}
	}
	if len(PaneNames) != len(Panes) {
		t.Errorf("words.go has %d pane names for %d panes", len(PaneNames), len(Panes))
	}
	for _, g := range Groups {
		w, ok := SectionNames[g.ID]
		if !ok || g.Label != w {
			t.Errorf("section %s label %q differs from words.go %q", g.ID, g.Label, w)
		}
	}
	if len(SectionNames) != len(Groups) {
		t.Errorf("words.go has %d section names for %d sections", len(SectionNames), len(Groups))
	}
	if SectionNames["sessions_30min"] != "Sessions, last 30 min" || PaneNames["burn_30min"] != "Chart" ||
		PaneNames["sessions_list"] != "Sessions list" || PaneNames["status_row1"] != "Top row" {
		t.Error("names of note section 5.4 and spec L6 are not the ones in words.go")
	}
	// Every pane part exists, every part sits in one pane.
	seen := map[string]int{}
	for _, p := range Panes {
		for _, part := range p.Parts {
			seen[part]++
		}
	}
	for _, id := range IDs {
		if seen[id] != 1 {
			t.Errorf("part %s is in %d panes, want 1", id, seen[id])
		}
	}
}
