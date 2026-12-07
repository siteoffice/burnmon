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
	mon := strings.Index(src, `"monitor_off"`)
	chair := strings.Index(src, `img("chair_empty"`)
	if mon < 0 || chair < 0 {
		t.Fatalf("main.js lacks the monitor_off or the chair_empty draw (%d, %d)", mon, chair)
	}
	if chair < mon {
		t.Errorf("chair_empty is drawn before the monitor, so it can sit on top of it (blocker 2)")
	}
	if strings.Contains(src, `img("chair_empty", sx + 9, sy,`) {
		t.Errorf("chair_empty is still drawn at the old spot above the monitor")
	}
}

func TestPlaceNR05OnePropAgainstLandmark(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, "put >= 1 || k[0] > Math.max(pl.w, pl.h) / 2 + 1") {
		t.Errorf("props are not limited to one per landmark and next to it (polish 5)")
	}
}
