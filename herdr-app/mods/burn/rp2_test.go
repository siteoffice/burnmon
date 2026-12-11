package burn

// Run RP, turn RP.2: the repair list of pull request 83 for the Burn mod.
// Q1 (rule 13), Q2 (rule 14), Q5, Q10 words, Q11 (rule 20), Q14, Q21 (rule 19).

import (
	"strings"
	"testing"
)

func TestRP2Rule19FiveLooks(t *testing.T) {
	lines := strings.Split(readFile(t, "main.js"), "\n")
	n := 0
	for i, l := range lines {
		if !strings.Contains(l, ".h(24)") && !strings.Contains(l, ".h(b.h)") {
			continue
		}
		n++
		end := i + 14
		if end > len(lines) {
			end = len(lines)
		}
		chain := strings.Join(lines[i:end], "\n")
		for _, need := range []string{".hover(", ".active(", ".focus(", "track_focus("} {
			if !strings.Contains(chain, need) {
				t.Errorf("the button at line %d lacks %s (rule 19)", i+1, need)
			}
		}
	}
	if n == 0 {
		t.Error("no 24 px button found")
	}
}

// Q1: a single click on a unit opens its sessions (layout v2: the detail shows the selected unit).
func TestRP2SingleClickOpens(t *testing.T) {
	src := readFile(t, "main.js")
	if strings.Contains(src, "click_count") {
		t.Error("main.js still reads click_count (rule 13)")
	}
	r := loadRules(t)
	if got := r.Words["detail_empty"]; got != "Click a unit to see its sessions" {
		t.Errorf("detail_empty = %q", got)
	}
	unit := src[strings.Index(src, "renderUnit(u, count, st, now, cells) {"):]
	if !strings.Contains(unit, `this.selected = u.project`) {
		t.Error("a single click on a unit does not select it (the detail shows the selected unit)")
	}
}

// Q2 (J4): the mouse back button acts window-wide while the Burn view shows.
func TestRP2WindowWideBack(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `on_window_mouse_up("back"`) || !strings.Contains(src, `on_mouse_down("back"`) {
		t.Error("the Burn view lacks the window-wide or the zone handler of the mouse back button")
	}
	if !strings.Contains(readFile(t, "RECIPE.md"), "on_window_mouse_up") {
		t.Error("RECIPE.md does not name the window-wide hook of rule 14")
	}
}

// Q5 (J3): the header always shows the cost label, also with zero units. The label
// comes from burn_units_total when BurnMon writes it (Q9, RP.4) and else from the rules word.
func TestRP2CostLabelAlways(t *testing.T) {
	r := loadRules(t)
	if got := r.Words["cost_label"]; got != "API price equivalent" {
		t.Errorf("words.cost_label = %q", got)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"words.cost_label", "burn_units_total", "function costLabel("} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	if strings.Contains(src, `const label = units.length && units[0].cost ? units[0].cost.label : "";`) {
		t.Error("the header label is empty with zero units (J3)")
	}
	for _, bad := range []string{"units[0].cost.label", "b.cost && b.cost.label"} {
		if strings.Contains(src, bad) {
			t.Errorf("a cost label is read without the fallback: %s", bad)
		}
	}
}

// Q10 and Q11 (rule 20): the panel names its source in plain words.
func TestRP2SourceWords(t *testing.T) {
	r := loadRules(t)
	if got := r.Words["file"]; got != "from BurnMon Dev's snapshot" {
		t.Errorf("words.file = %q", got)
	}
	if got := r.Words["collector"]; got != "BurnMon Dev closed, collector every minute" {
		t.Errorf("words.collector = %q", got)
	}
	if strings.TrimSpace(r.Words["needs"]) == "" {
		t.Error("words.needs is empty")
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "w.needs") {
		t.Error("the empty state does not name what the panel needs")
	}
	if !strings.Contains(readFile(t, "RECIPE.md"), "Depends on:") {
		t.Error("RECIPE.md has no Depends on: line (rule 20)")
	}
}

// Q14: an error shows plain words and the first error line; a timeout reads
// "znd did not answer in 40 s", never "not found".
func TestRP2ErrorWords(t *testing.T) {
	r := loadRules(t)
	if got := r.Words["timeout"]; got != "znd did not answer in 40 s" {
		t.Errorf("words.timeout = %q", got)
	}
	if strings.TrimSpace(r.Words["znd_failed"]) == "" {
		t.Error("words.znd_failed is empty")
	}
	src := readFile(t, "main.js")
	start := strings.Index(src, "async collect() {")
	body := src[start : start+strings.Index(src[start:], "\n  }\n")]
	for _, need := range []string{"w.timeout", "w.no_znd", "w.znd_failed", "firstLine(r.stderr)"} {
		if !strings.Contains(body, need) {
			t.Errorf("collect lacks %s", need)
		}
	}
	if strings.Contains(body, `: firstLine(r.stderr) || this.rules.words.collector_failed`) {
		t.Error("a rejected run still drops the plain words for the bare first line")
	}
}
