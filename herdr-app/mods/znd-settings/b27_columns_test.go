package zndsettings

// Run B27, turn B27.2, scope step 5: the value buttons of the Settings page sit in fixed-width columns,
// so the first button of every row lines up, then the second, and so on. The hint text starts in one
// column after the widest button group. Source checks only: no JavaScript runs.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestB27ValueButtonsSitInFixedColumns(t *testing.T) {
	var rules map[string]any
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	col, ok := rules["value_col_px"].(float64)
	if !ok || col < 64 || int(col)%8 != 0 {
		t.Errorf("rules.value_col_px = %v: want a number of at least 64 that is a multiple of 8", rules["value_col_px"])
	}
	src := readFile(t, "main.js")
	for _, need := range []string{
		"widestGroup(",   // the widest button group over all rows
		"r.value_col_px", // every value button has the column width
		".w(groupW)",     // every row gives its button group the same width
		`div().w(220)`,   // the title column keeps its width
	} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, "const buttons = h_flex().gap(4);") {
		t.Error("the button group still sizes itself by its content")
	}
}

// Run B27, turn B27.4, blind check F3 (rule 21): the value buttons of a group sit one grid gap (8 px) apart, not 4,
// and the width of a group counts that same gap.
func TestB27ValueButtonGapIsTheGridGap(t *testing.T) {
	src := readFile(t, "main.js")
	if strings.Contains(src, "const buttons = h_flex().w(groupW).flex_none().gap(4);") || strings.Contains(src, "(n - 1) * 4;") {
		t.Error("the value buttons still sit 4 px apart")
	}
	for _, need := range []string{"const buttons = h_flex().w(groupW).flex_none().gap(8);", "(n - 1) * 8;"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}
