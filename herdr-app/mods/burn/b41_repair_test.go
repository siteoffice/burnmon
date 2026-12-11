package burn

// Run B41, turn B41.4: repairs of the blind check findings (2026-12-11_design-burn_blind_check.md). The session
// rows scroll inside the detail, so the cap follows the section; the unit name is in the condensed font; the
// widest state word fits its cell; a cost figure is not cut; the dead leftovers are gone.

import (
	"encoding/json"
	"strings"
	"testing"
)

// F1: the detail scrolls, so twenty sessions all show and no count row appears; the count row stays for a very long list.
func TestB41RepairAllRowsShowInTheScrollingDetail(t *testing.T) {
	got := runB41(t, []string{"function fill(", "function stripRows("}, `
const rows = [];
for (let i = 0; i < 20; i++) rows.push({id: "r" + i, state: "coding", tokens: i, live: i >= 18});
const a = stripRows(rules, rows);
const big = [];
for (let i = 0; i < 100; i++) big.push({id: "b" + i, state: "coding", tokens: i, live: false});
const b = stripRows(rules, big);
console.log(JSON.stringify({n: a.shown.length, more: a.more, nb: b.shown.length, moreb: b.more, cap: rules.detail_rows}));`)
	var res struct {
		N     int    `json:"n"`
		More  string `json:"more"`
		NB    int    `json:"nb"`
		MoreB string `json:"moreb"`
		Cap   int    `json:"cap"`
	}
	if err := json.Unmarshal([]byte(got), &res); err != nil {
		t.Fatal(err)
	}
	if res.N != 20 || res.More != "" {
		t.Errorf("20 sessions: shown %d, more %q; want all 20 and no count row", res.N, res.More)
	}
	if res.NB != res.Cap-1 || !strings.HasSuffix(strings.TrimSpace(res.MoreB), "more below") {
		t.Errorf("100 sessions: shown %d of cap %d, more %q", res.NB, res.Cap, res.MoreB)
	}
	if res.Cap < 40 {
		t.Errorf("detail_rows %d, want at least 40 so a full window is not left empty", res.Cap)
	}
}

// F3: the unit name cell of the list is drawn in the condensed font, as the other info mods do.
func TestB41RepairUnitNameIsCondensed(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "tooltip(u.project).child(u.project)")
	if i < 0 {
		t.Fatal("the unit name cell is not found in main.js")
	}
	line := src[strings.LastIndex(src[:i], "\n"):i]
	if !strings.Contains(line, "font_family(this.rules.style.font_cond)") {
		t.Errorf("the unit name cell has no condensed font: %s", line)
	}
}

// F4: the widest state word fits the state cell at 12 px mono (0.6 em a letter) with room to spare.
func TestB41RepairStateCellFitsTheWidestWord(t *testing.T) {
	var rules struct {
		StateCell int               `json:"state_cell_px"`
		Words     map[string]string `json:"state_words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	widest := 0
	for _, w := range rules.Words {
		if len(w) > widest {
			widest = len(w)
		}
	}
	if need := float64(widest) * 12 * 0.6; float64(rules.StateCell) < need+6 {
		t.Errorf("state_cell_px %d, the widest word (%d letters) needs %.0f px at 12 px", rules.StateCell, widest, need)
	}
}

// F6: the cost cell shows the whole figure; the no price remark is one mark in the cell and the full text on the hover.
func TestB41RepairCostCellIsNotCut(t *testing.T) {
	got := runB41(t, []string{"function fmtCost(", "function costShort("}, `
console.log(JSON.stringify({a: costShort(rules, 1.2, true), b: costShort(rules, 0, true), c: costShort(rules, 123.456, false), full: fmtCost(rules, 1.2, true), px: rules.cost_cell_px}));`)
	var res struct {
		A, B, C, Full string
		PX            int `json:"px"`
	}
	if err := json.Unmarshal([]byte(got), &res); err != nil {
		t.Fatal(err)
	}
	if res.A != "EUR 1.20 +" || res.B != "no price" || res.C != "EUR 123.46" || res.Full != "EUR 1.20 + no price" {
		t.Errorf("costShort %+v", res)
	}
	if float64(res.PX) < float64(len("EUR 1234.56 +"))*12*0.6 {
		t.Errorf("cost_cell_px %d is narrower than EUR 1234.56 + at 12 px", res.PX)
	}
	src := readFile(t, "main.js")
	if strings.Count(src, "costShort(r, ") < 2 {
		t.Error("the unit rows and the session rows do not draw costShort")
	}
}

// F8: the unread leftovers are gone: the constructor field detail and the rules key detail_columns.
func TestB41RepairDeadLeftoversAreGone(t *testing.T) {
	if strings.Contains(readFile(t, "main.js"), "this.detail = \"\"") {
		t.Error("this.detail is set and never read")
	}
	if strings.Contains(readFile(t, "rules.json"), "detail_columns") {
		t.Error("detail_columns is in rules.json and never read")
	}
}

// F7: burn_spark is keyed by the session id alone; the recipe says so.
func TestB41RepairRecipeNamesTheSparkKey(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "keyed by the session id alone") {
		t.Error("RECIPE.md does not name the key of burn_spark")
	}
}
