package burn

// Run DA, turn DA.09: S1 of the second diff
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_diff.md. Source checks only.

import (
	"strings"
	"testing"
)

// S1, as changed by run B28: the unit figures count the last 30 minutes, and the RECIPE names that window
// (the earlier text said "window not known"). The unit row hover keeps the label BurnMon wrote.
func TestDA09CostWindowNamedInRecipe(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "last 30 minutes only") {
		t.Error("RECIPE.md does not name the 30 minute window of the unit cost")
	}
}
