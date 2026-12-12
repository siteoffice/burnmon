package burn

// Run RA, turn RA.3: R12 (the burn strip is a button; at 60 percent width its neighbours do
// not overlap it) and the Back focus of R10. Source and data checks only: no JavaScript runs.

import (
	"encoding/json"
	"strings"
	"testing"
)

func fnSlice(t *testing.T, src, start, end string) string {
	t.Helper()
	i := strings.Index(src, start)
	if i < 0 {
		t.Fatalf("main.js has no %q", start)
	}
	j := strings.Index(src[i:], end)
	if j < 0 {
		t.Fatalf("main.js has no %q after %q", end, start)
	}
	return src[i : i+j]
}

// R12: the click area of the strip is at least 24 px high (rule 19: 24 px).
func TestR12StripButtonSize(t *testing.T) {
	var r struct {
		Strip struct {
			ButtonPX int `json:"button_px"`
			MaxPX    int `json:"max_px"`
		} `json:"strip"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	// Run B36: the button height is the token file's, applyBase copies it into strip.button_px.
	var tf struct {
		Layout struct {
			ButtonH int `json:"button_h"`
		} `json:"layout"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	r.Strip.ButtonPX = tf.Layout.ButtonH
	if r.Strip.ButtonPX < 24 {
		t.Errorf("strip.button_px = %d, want at least 24", r.Strip.ButtonPX)
	}
	if r.Strip.MaxPX+4 > r.Strip.ButtonPX {
		t.Errorf("bars %d px plus the 2 px ring on both sides do not fit the %d px button", r.Strip.MaxPX, r.Strip.ButtonPX)
	}
}

// R12: the strip has the five looks of rule 19 (default, hover, pressed, a 2 px focus ring,
// off) and Enter or Space opens the Burn view; the rate, the strip and the source word keep
// their size and the cost text is the one that gives way (min_w 0, truncated with a hover).
func TestR12StripIsAButtonAndLineDoesNotOverlap(t *testing.T) {
	src := readFile(t, "main.js")
	strip := fnSlice(t, src, "  renderStrip(chart) {", "\n  renderBurn(cx) {")
	for _, need := range []string{`.id("burn-strip")`, "track_focus(", "tab_index(0)", ".hover(", ".active(", ".focus(", "border_2()", `"enter"`, `"space"`, ".on_click(", "s.button_px", ".flex_none()", ".opacity("} {
		if !strings.Contains(strip, need) {
			t.Errorf("renderStrip lacks %q", need)
		}
	}
	// Since DA.05 the line has no rate and no strip (they are in the Burn panel); the sources, the order and
	// the cost text that gives way first are pinned in da05_test.go.
	line := fnSlice(t, src, "  renderLine(cx) {", "  // renderStrip is")
	for _, need := range []string{"costText", "headerWord(r, st, now)"} {
		if !strings.Contains(line, need) {
			t.Errorf("renderLine lacks %q", need)
		}
	}
	if !strings.Contains(line, ".min_w(0).truncate()") {
		t.Error("the cost text does not give way first (min_w 0, truncate)")
	}
}

// R10: Back (the button and the mouse back button) shows Terminals, then puts the keyboard
// in a terminal (focused(), else the first terminal of the active tab).
func TestR10BackFocusesATerminal(t *testing.T) {
	src := readFile(t, "main.js")
	show := fnSlice(t, src, "  showTerminals() {", "\n  // terminalCounts")
	if !strings.Contains(show, "focusTerminal()") {
		t.Error("showTerminals does not focus a terminal")
	}
	fn := fnSlice(t, src, "function focusTerminal(", "\n}\n")
	for _, need := range []string{"focused()", "spaces()", "panes()", `run("pane.focus"`, ".active"} {
		if !strings.Contains(fn, need) {
			t.Errorf("focusTerminal lacks %q", need)
		}
	}
}
