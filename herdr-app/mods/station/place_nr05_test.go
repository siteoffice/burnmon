package station

// Run NR, turn NR.05: repairs of the SF.4 blind check. The chair of a desk with no agent is drawn after
// the monitor and beside the desk, so it never reads as a hat on the monitor. A cluster gets one prop,
// against its landmark, so no barrel stands alone in the yard. main.js is read as source.

import (
	"strings"
	"testing"
)

func TestPlaceNR05ChairBesideDesk(t *testing.T) {
	src := readFile(t, "main.js")
	mon := strings.Index(src, "D.parts.monitor_off")
	chair := strings.Index(src, "img(W.no_agent.part")
	if mon < 0 || chair < 0 {
		t.Fatalf("main.js lacks the monitor_off or the no agent object draw (%d, %d)", mon, chair)
	}
	if chair < mon {
		t.Errorf("the empty chair is drawn before the monitor, so it can sit on top of it (blocker 2)")
	}
	// the data: the empty chair stands at the right of the desk, and no second chair is drawn
	W := asMap(loadPlaceJSON(t)["workers"])
	na := asMap(W["no_agent"])
	at := asMap(asMap(loadPlaceJSON(t)["desk"])["at"])
	if asStr(na["part"]) != "chair_empty" || asStr(na["at"]) != "empty" || na["chair"] != false {
		t.Errorf("workers.no_agent must be chair_empty at empty with chair false: %v", na)
	}
	if e := asList(at["empty"]); asNum(e[0]) != 26 || asNum(e[1]) != 14 {
		t.Errorf("the empty chair spot moved: %v", e)
	}
}

func TestPlaceNR05OnePropAgainstLandmark(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "put >= PR.per_landmark || k[0] > Math.max(pl.w, pl.h) / 2 + 1") ||
		asNum(asMap(loadPlaceJSON(t)["props"])["per_landmark"]) != 1 {
		t.Errorf("props are not limited to one per landmark and next to it (polish 5)")
	}
}
