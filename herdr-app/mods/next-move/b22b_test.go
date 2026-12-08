package nextmove

// Run B22b, turn B22b.2: every rail entry toggles. One helper, toggleView, keeps the view before an
// entry's own view in the one shared slot znd.view.before (the Theme Back of Station reads it) and
// goes back to it on a second press. Source checks only: no JavaScript is run (rule A-L6).

import (
	"strings"
	"testing"
)

func TestB22bToggleViewHelper(t *testing.T) {
	src := readFile(t, "main.js")
	h := fnBody(t, src, "  toggleView(", "\n  }\n")
	for _, need := range []string{`shared("znd.view")`, `setShared("znd.view.before"`, "this.backView("} {
		if !strings.Contains(h, need) {
			t.Errorf("toggleView lacks %q", need)
		}
	}
	back := fnBody(t, src, "  backView(", "\n  }\n")
	kept := fnBody(t, src, "  keptView(", "\n  }\n")
	if !strings.Contains(kept, `shared("znd.view.before")`) || !strings.Contains(back, "this.keptView(") {
		t.Error("backView must read the slot znd.view.before through keptView")
	}
	for _, need := range []string{`"terminals"`, `layout.select`, `"world"`, "focusTerminal"} {
		if !strings.Contains(back, need) {
			t.Errorf("backView lacks %q", need)
		}
	}
}

// World, Theme and Settings: first press their view, second press back (two presses each).
func TestB22bWorldThemeSettingsToggle(t *testing.T) {
	press := fnBody(t, readFile(t, "main.js"), "  pressRail(e, cx) {", "\n  }\n")
	for _, own := range []string{`"world"`, `"themes"`, `"settings"`} {
		if !strings.Contains(press, "this.toggleView("+own) {
			t.Errorf("pressRail does not toggle %s through toggleView", own)
		}
	}
	// The old one-way branches are gone: no entry sets znd.view.before itself any more.
	if strings.Contains(press, `setShared("znd.view.before"`) {
		t.Error("pressRail still writes znd.view.before; toggleView is the one place")
	}
}

// Burn: panel, then the full view, then back to the view before the full view (three presses).
func TestB22bBurnThreePresses(t *testing.T) {
	press := fnBody(t, readFile(t, "main.js"), "  pressRail(e, cx) {", "\n  }\n")
	if !strings.Contains(press, "this.toggleView(e.centre") {
		t.Error("the entry with a centre field must toggle its full view through toggleView")
	}
	if !strings.Contains(press, `shared("znd.panel") === e.id`) {
		t.Error("the full view still opens only while the entry's own panel shows")
	}
	if strings.Contains(press, `e.id === "burn"`) {
		t.Error("pressRail must not name burn")
	}
}

// A panel with no centre field: a second press does nothing new (it shows the same panel again).
func TestB22bPanelWithoutCentreDoesNothingNew(t *testing.T) {
	press := fnBody(t, readFile(t, "main.js"), "  pressRail(e, cx) {", "\n  }\n")
	if !strings.Contains(press, "this.showPanel(e.id, e.child || \"panel-soon\")") {
		t.Error("an entry with no centre field must only show its panel")
	}
}

// Back and "Back to terminals" keep working: Station's own back path still reads the same slot.
func TestB22bBackPathsUnchanged(t *testing.T) {
	st := readFile(t, "../station/main.js")
	back := fnBody(t, st, "  goBackThemes() {", "\n  }\n")
	if !strings.Contains(back, `shared("znd.view.before")`) {
		t.Error("goBackThemes no longer reads znd.view.before")
	}
}
