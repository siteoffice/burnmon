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
