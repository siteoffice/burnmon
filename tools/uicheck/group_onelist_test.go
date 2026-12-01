package main

import (
	"encoding/json"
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
		Counts map[string]int   `json:"session_counts"`
	}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.List) != 8 || m.Counts["running"] != 8 || m.Counts["open"] != 6 {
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
