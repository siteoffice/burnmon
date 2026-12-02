package uistyle

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// D-B1: the five looks of rule 19 live in one embedded file.
func TestButtonStylesShared(t *testing.T) {
	if strings.TrimSpace(Buttons) == "" {
		t.Fatal("the shared button styles are empty")
	}
	for _, want := range []string{":hover", ":active", ":focus-visible", `[aria-disabled="true"]`, ":disabled"} {
		if !strings.Contains(Buttons, want) {
			t.Errorf("the shared block has no %s look", want)
		}
	}
}

// D-B2: the keyboard focus look is a 2 px ring.
func TestFocusRingTwoPixels(t *testing.T) {
	if !regexp.MustCompile(`:focus-visible\{[^}]*outline:2px solid`).MatchString(Buttons) {
		t.Error("the focus look is not a 2 px outline")
	}
}

// D-B3: no transition is longer than 100 ms, so a press shows within 150 ms.
func TestNoTransitionOver100ms(t *testing.T) {
	found := false
	for _, m := range regexp.MustCompile(`transition:([^;}]*)`).FindAllStringSubmatch(Buttons, -1) {
		for _, d := range regexp.MustCompile(`(\d+(?:\.\d+)?)(ms|s)\b`).FindAllStringSubmatch(m[1], -1) {
			found = true
			v, _ := strconv.ParseFloat(d[1], 64)
			if d[2] == "s" {
				v *= 1000
			}
			if v > 100 {
				t.Errorf("transition %s%s is over 100 ms", d[1], d[2])
			}
		}
	}
	if !found {
		t.Error("the shared block names no transition time")
	}
}

// D-B4: a button is at least 24 by 24 px.
func TestButtonMinimumSize(t *testing.T) {
	if !strings.Contains(Buttons, "min-width:24px") || !strings.Contains(Buttons, "min-height:24px") {
		t.Error("the shared block does not set a 24 by 24 px minimum")
	}
}

// Rule 19 colours come from each app's own variables through fallbacks (L13).
func TestColoursUseAppVariables(t *testing.T) {
	for _, v := range []string{"var(--blu,", "var(--amber,"} {
		if !strings.Contains(Buttons, v) {
			t.Errorf("no fallback for %s", v)
		}
	}
}

// U.9 (1): a segment button of a .seg group (System, Light, Dark; 60%, 80%, 100%)
// lights up as a whole on hover. An app's own rule for such a button sets the border to 0 and
// the background to none, so the generic hover look shows only the left edge line between two
// segments. The block therefore carries a hover rule that fills the whole button.
func TestSegmentHoverFillsWholeButton(t *testing.T) {
	m := regexp.MustCompile(`\.seg\s*>?\s*button:hover[^{]*\{([^}]*)\}`).FindStringSubmatch(Buttons)
	if m == nil {
		t.Fatal("the shared block has no hover rule for a segment button")
	}
	if !strings.Contains(m[1], "background") {
		t.Errorf("the segment hover rule does not fill the button: %q", m[1])
	}
	if strings.Contains(m[1], "border-left") || strings.Contains(m[1], "border-color") {
		t.Errorf("the segment hover rule must not rely on an edge line: %q", m[1])
	}
	sel := regexp.MustCompile(`\.seg\s*>?\s*button:hover([^{]*)\{`).FindStringSubmatch(Buttons)[1]
	if !strings.Contains(sel, ":not(:disabled)") || !strings.Contains(sel, `:not([aria-disabled="true"])`) {
		t.Errorf("an off segment button must not light up on hover: %q", sel)
	}
}

func TestInjectReplacesMarker(t *testing.T) {
	page := "<head><style>/*BM_UISTYLE*/</style></head>"
	got := Inject(page)
	if strings.Contains(got, Marker) {
		t.Error("the marker is still in the page")
	}
	if !strings.Contains(got, ":focus-visible") {
		t.Error("the block was not put in the page")
	}
	if Inject("<head></head>") != "<head></head>" {
		t.Error("a page without the marker must stay as it is")
	}
}
