package burn

// Run B28, scope step 2: the unit rows and the header of Burn count the last 30 minutes and say so.
// Source checks only: no JavaScript runs.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestB28HeaderAndColumnsSayLast30Minutes(t *testing.T) {
	var rules struct {
		Words   map[string]string `json:"words"`
		Columns []string          `json:"columns"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rules.Words["total"], "30 min") {
		t.Errorf("the header word %q does not say the window", rules.Words["total"])
	}
	for _, i := range []int{4, 5} {
		if i >= len(rules.Columns) || !strings.Contains(rules.Columns[i], "30 min") {
			t.Errorf("column %d of the unit rows does not say the window: %v", i, rules.Columns)
		}
	}
}

// The RECIPE no longer says the window of a unit cost is not known: the unit figures are the 30 minute figures.
func TestB28RecipeNamesTheUnitWindow(t *testing.T) {
	recipe := readFile(t, "RECIPE.md")
	if strings.Contains(recipe, "window not known") {
		t.Error("RECIPE.md still says the window of the unit cost is not known")
	}
	if !strings.Contains(recipe, "last 30 minutes only") {
		t.Error("RECIPE.md does not say that unit tokens and cost count the last 30 minutes only")
	}
}
