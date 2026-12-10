package burn

// Run B27, turn B27.2, scope step 9: the Burn panel, the full view and the burn line count the last
// 30 minutes and say "last 30 min". Source checks only: no JavaScript runs.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestB27BurnWordsSayLast30Minutes(t *testing.T) {
	var rules map[string]any
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	w := rules["words"].(map[string]any)
	if w["last_30_min"] != "last 30 min" {
		t.Errorf("words.last_30_min = %v", w["last_30_min"])
	}
	if !strings.Contains(w["no_sessions"].(string), "30 minutes") {
		t.Errorf("words.no_sessions = %v", w["no_sessions"])
	}
	for k, v := range w {
		if s, ok := v.(string); ok && k != "last_5_min_fallback" && strings.Contains(s, "5 min") {
			t.Errorf("words.%s still names a 5 minute window: %q", k, s)
		}
	}
}

func TestB27BurnReadsTheThirtyMinuteFields(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"tokens_per_minute_30min", "cost_30min", "w.last_30_min"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if strings.Contains(src, "w.last_5_min ") || strings.Contains(src, "w.last_5_min)") {
		t.Error("main.js still draws the 5 minute word")
	}
	// An older BurnMon writes no 30 minute fields: the mod falls back and says which window it shows.
	if !strings.Contains(src, "burnFigures(") || !strings.Contains(src, "last_5_min_fallback") {
		t.Error("main.js has no fallback word for a snapshot without the 30 minute fields")
	}
}
