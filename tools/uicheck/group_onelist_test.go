package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWithSessionsList(t *testing.T) {
	out, err := withSessionsList([]byte(`{"sessions":[]}`), 8)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		List   []map[string]any `json:"sessions_list"`
		Counts map[string]int   `json:"agent_counts"`
	}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.List) != 8 || m.Counts["working"] != 4 || m.Counts["your_turn"] != 2 || m.Counts["open"] != 6 {
		t.Fatalf("rows %d counts %v", len(m.List), m.Counts)
	}
	for _, k := range []string{"vendor", "session_id", "project", "model", "kind", "state", "last_turn", "turns", "tokens", "cost_usd", "no_price", "subagents"} {
		if _, ok := m.List[0][k]; !ok {
			t.Errorf("row lacks %s", k)
		}
	}
}

func TestOnelistCheck(t *testing.T) {
	good := onelistRead{ListShown: true, Rows: 6, OrderOK: true}
	if bad := onelistCheck(good, 6); len(bad) != 0 {
		t.Fatalf("clean read failed: %v", bad)
	}
	bad := onelistCheck(onelistRead{Rows: 5, Gone: []string{"#sessionCards"}}, 6)
	if len(bad) != 4 {
		t.Fatalf("want four problems, got %v", bad)
	}
	if got := onelistRowHeights([]float64{28, 28.4, 23, 36}); len(got) != 2 || !strings.Contains(got[0], "row 2") {
		t.Fatalf("row heights: %v", got)
	}
}

func TestOnelistInstallPctIsJSON(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte(onelistInstallPct), &m); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"standard", "plain"} {
		sum := 0
		panes := m["panes_pct"].(map[string]any)[mode].(map[string]any)
		for _, id := range []string{"burn_30min", "sessions_list", "vendor_strip", "activity_heatmap", "turn_ticker"} {
			sum += int(panes[id].(float64))
			if mode == "plain" && id == "activity_heatmap" {
				sum -= int(panes[id].(float64))
			}
			if mode == "plain" && id == "turn_ticker" {
				sum -= int(panes[id].(float64))
			}
		}
		if sum != 100 {
			t.Errorf("%s: the shown Sessions panes add up to %d, want 100", mode, sum)
		}
	}
}

// B20.6: a screen too small for 1600x900 makes a one-list case print SKIPPED
// and pass over, never fail; any other error still fails.
func TestOnelistSkippedOnSmallScreen(t *testing.T) {
	small := fmt.Errorf("%w: %dx%d", errOnelistScreenTooSmall, 1600, 900)
	if !onelistSkipped("panes/one-list", small) {
		t.Error("a too-small screen was not skipped")
	}
	if onelistSkipped("panes/one-list", errors.New("eval failed")) {
		t.Error("another error was skipped")
	}
	if onelistSkipped("panes/one-list", nil) {
		t.Error("no error was skipped")
	}
}

// B20.6 (gear/g2 to g4): the frozen payload gives the Sessions section 60 percent and the
// list 16, which is 79 px in a stacked window (1550 CSS px, page room about 823 px)
// and the gear refuses it. the gear cases start from their own list share: it adds up to 100 and keeps
// the list at the 88 px of its head and two rows with 10 px to spare, stacked, also at the 40 percent of g4.
func TestGearPanesGiveTheListItsRoom(t *testing.T) {
	const room, section, listMin = 823.0, 40.0, 28*3 + 4 // g4 gives Sessions 40 percent, the least
	sum := 0
	for _, id := range []string{"burn_30min", "sessions_list", "vendor_strip", "activity_heatmap", "turn_ticker"} {
		sum += gearPanes[id]
	}
	if sum != 100 {
		t.Errorf("the Sessions panes add up to %d, want 100", sum)
	}
	if px := room * section / 100 * float64(gearPanes["sessions_list"]) / 100; px < listMin+10 {
		t.Errorf("the list gets %.0f px stacked, want at least %d", px, listMin+10)
	}
	// g2 types burn_30min 27 (g2, g3): the numbers must still add up to 100 or less then.
	if sum-gearPanes["burn_30min"]+27 > 100 {
		t.Errorf("g2 types burn_30min 27 (g2, g3) and the panes then add up to %d", sum-gearPanes["burn_30min"]+27)
	}
}
