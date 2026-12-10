package burn

// Run B29, scope step 1 and tests T5: the foot strip draws burn_units[].sessions[] of the picked unit, the
// 30 minute figures in the columns and the lifetime total in the hover with the words "since start". With
// no sessions[] (an older BurnMon) it falls back to the flat sessions of the document. Source checks only:
// no JavaScript runs.

import (
	"encoding/json"
	"strings"
	"testing"
)

func b29DetailBody(t *testing.T) string {
	t.Helper()
	src := readFile(t, "main.js")
	i := strings.Index(src, "renderDetail(st) {")
	if i < 0 {
		t.Fatal("renderDetail not found in main.js")
	}
	return src[i:]
}

func TestB29StripReadsTheUnitSessionList(t *testing.T) {
	body := b29DetailBody(t)
	if !strings.Contains(body, "detailRows(") {
		t.Error("renderDetail does not call detailRows")
	}
	src := readFile(t, "main.js")
	i := strings.Index(src, "function detailRows(")
	if i < 0 {
		t.Fatal("function detailRows not found")
	}
	fn := src[i:]
	if j := strings.Index(fn, "\n}\n"); j > 0 {
		fn = fn[:j]
	}
	for _, want := range []string{"u.sessions", "tokens_since_start", "cost_since_start", "data.sessions"} {
		if !strings.Contains(fn, want) {
			t.Errorf("detailRows does not read %s", want)
		}
	}
}

func TestB29StripHoverNamesTheLifetimeTotal(t *testing.T) {
	var rules struct {
		Words map[string]string `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rules.Words["since_start"], "since start") {
		t.Errorf("words.since_start is %q, want it to hold \"since start\"", rules.Words["since_start"])
	}
	if !strings.Contains(b29DetailBody(t), "w.since_start") {
		t.Error("the strip hover does not use words.since_start")
	}
}

func TestB29RecipeNamesTheStripSource(t *testing.T) {
	if !strings.Contains(readFile(t, "RECIPE.md"), "burn_units[].sessions[]") {
		t.Error("RECIPE.md does not name burn_units[].sessions[] as the source of the foot strip")
	}
}
