package burn

// Run RP, turn RP.4: the Burn mod reads BurnMon's burn_units_total and sums nothing (Q9).

import (
	"strings"
	"testing"
)

func TestRP4HeaderSumsNothing(t *testing.T) {
	src := readFile(t, "main.js")
	for _, bad := range []string{"tokens += Number(u.tokens)", "eur += (u.cost && u.cost.eur)", "units.some((u) => u.no_price)", "stands in"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js still sums the units itself: %q", bad)
		}
	}
	for _, need := range []string{"doc.burn_units_total", "tot.tokens", "tot.cost.eur", "tot.no_price"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
}
