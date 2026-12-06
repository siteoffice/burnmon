package nextmove

// Run RA, turn RA.5: repairs of the RA.4 blind check findings F7 and F8
// (C:\ZND\10_holding\04_assets\2026-12-06_ra_blind_check.md). Source and data checks only.

import (
	"encoding/json"
	"strings"
	"testing"
)

// F7: an error (no list, no znd) never hides an agent that needs you. The agents branch
// comes before the error branch.
func TestF7ErrorDoesNotHideAgentsThatNeedYou(t *testing.T) {
	src := readFile(t, "main.js")
	banner := fnBody(t, src, "renderBanner(cx) {", "\n  renderViews(")
	errAt := strings.Index(banner, "if (st.err)")
	needAt := strings.Index(banner, "renderAgentsNeedYou(")
	if errAt < 0 || needAt < 0 {
		t.Fatalf("banner lacks the error branch (%d) or the agents branch (%d)", errAt, needAt)
	}
	if needAt > errAt {
		t.Error("the error branch is reached before the agents that need you")
	}
}

// F8: one rule for an age. The banner switches from hours to days at 172800 s, as the
// Station inspector does.
func TestF8AgeUnitsMatchStation(t *testing.T) {
	var r struct {
		AgeUnits []struct {
			Min  int    `json:"min"`
			Unit string `json:"unit"`
		} `json:"age_units"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	for _, u := range r.AgeUnits {
		if u.Unit == "d" && u.Min != 172800 {
			t.Errorf("days start at %d s, want 172800 as in the Station", u.Min)
		}
	}
}
