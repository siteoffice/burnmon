package burn

// Run DA, turn DA.09: S1 of the second diff
// C:\ZND\10_holding\04_assets\2026-12-07_da_cockpit_diff.md. Source checks only.

import (
	"strings"
	"testing"
)

// S1: the snapshot does not name a time window for burn_units[].cost, so the mod names none. The RECIPE
// says so, and the unit row hover keeps the label BurnMon wrote.
func TestDA09CostWindowNotKnownInRecipe(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "window not known") {
		t.Error("RECIPE.md does not say that the window of the unit cost is not known")
	}
}
