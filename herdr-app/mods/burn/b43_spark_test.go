package burn

// Run B43, repair A6r, item (b): the sparkline reads burn_spark from a fresh snapshot file. An old snapshot
// without the field still draws "not measured".

import (
	"strings"
	"testing"
)

func TestB43NormDocReadsBurnSparkFromTheSnapshotFile(t *testing.T) {
	got := runB41(t, []string{"function normDoc(", "function flatten(", "function sparkFor(", "function sparkBars("}, `
const base = {written_at: "2026-12-11T12:00:00Z", tick_seconds: 5, burn_units: [], sessions: []};
const fresh = normDoc(Object.assign({}, base, {burn_spark: {bucket_seconds: 600, sessions: {s1: [0, 4, 8]}}}));
const old = normDoc(base);
console.log(JSON.stringify({fresh: sparkBars(sparkFor(fresh.spark, "s1"), 20), old: sparkFor(old.spark, "s1"), oldNull: old.spark === null}));`)
	if got != `{"fresh":[0,10,20],"old":null,"oldNull":true}` {
		t.Errorf("got %s", got)
	}
}

func TestB43RecipeSaysTheSnapshotFileHoldsBurnSpark(t *testing.T) {
	rec := readFile(t, "RECIPE.md")
	if strings.Contains(rec, "snapshot file does not hold it") {
		t.Error("RECIPE.md still says the snapshot file does not hold burn_spark")
	}
	if !strings.Contains(rec, "snapshot file") || !strings.Contains(rec, "burn_spark") {
		t.Error("RECIPE.md does not say that the snapshot file carries burn_spark")
	}
}
