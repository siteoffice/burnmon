package nextmove

// Run RS, turn RS.3: the load repair after RS.2 measured `znd waits --json` at 0.5 to 0.9 CPU s
// a call, started every 3 s while the snapshot is stale. Source checks only: no JavaScript is
// run (rule A-L6).

import (
	"encoding/json"
	"strings"
	"testing"
)

// The znd waits run is spaced by its own interval, counted from the end of the last run, so a
// slow run under load never leads to calls back to back. Chosen by lane A, for the gate: 15 s.
func TestRS3WaitsRunIsSpacedFromItsEnd(t *testing.T) {
	var r struct {
		PollMS     int `json:"poll_ms"`
		WaitsMinMS int `json:"waits_min_interval_ms"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	if r.WaitsMinMS < 10000 {
		t.Errorf("waits_min_interval_ms = %d, want at least 10000 (a znd run costs 0.5 to 0.9 CPU s)", r.WaitsMinMS)
	}
	if r.WaitsMinMS <= r.PollMS {
		t.Errorf("waits_min_interval_ms %d is not above poll_ms %d", r.WaitsMinMS, r.PollMS)
	}
	src := readFile(t, "main.js")
	i := strings.Index(src, "async waitsRead(")
	j := strings.Index(src, "\n  tok(name)")
	if i < 0 || j < i {
		t.Fatal("waitsRead not found")
	}
	body := src[i:j]
	for _, need := range []string{"waits_min_interval_ms", "endMs"} {
		if !strings.Contains(body, need) {
			t.Errorf("waitsRead lacks %q", need)
		}
	}
	if strings.Contains(body, "this.rules.poll_ms") {
		t.Error("waitsRead still spaces the run by poll_ms")
	}
}

// The recipe names the spacing, so the user can see why the list is up to 15 s old (rule 20).
func TestRS3RecipeNamesWaitsSpacing(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "waits_min_interval_ms") {
		t.Error("RECIPE.md does not name waits_min_interval_ms")
	}
}
