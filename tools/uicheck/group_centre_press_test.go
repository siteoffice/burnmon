package main

import "testing"

// Run B21: the four press and Back cases are centre checks, registered, and the default run of the centre
// script lists them.
func TestCentrePressCasesAreRouted(t *testing.T) {
	for _, name := range []string{"centre/boxpress", "centre/unitpress", "centre/backfile", "gitpage/back"} {
		if checks[name] == nil {
			t.Errorf("%s is not registered", name)
		}
		if !isCentreCheck(name) {
			t.Errorf("%s is not a centre check", name)
		}
		if isDevCheck(name) {
			t.Errorf("%s is counted as a burnmon-dev check", name)
		}
	}
	found := false
	for _, c := range gitpageCases {
		if c.Name == "back" {
			found = true
		}
	}
	if !found {
		t.Error("gitpage/back is not in the gitpage group")
	}
}

func TestCentrePressProblems(t *testing.T) {
	before := centreBoxRead{Found: true, X: 575, Y: 218, W: 231, H: 40, ColX: 319, ColR: 500, ColY: 109, ColB: 120}
	good := before
	good.Active = true
	good.Y += 1
	if p := centrePressProblems(before, good); len(p) != 0 {
		t.Errorf("a box that moved 1 px has problems: %v", p)
	}
	moved := good
	moved.X, moved.Y = 319, 105 // the fault: drawn at 0,1 of the map, over the column title
	p := centrePressProblems(before, moved)
	if len(p) != 2 {
		t.Errorf("the box at the top left should give a move and a cover problem, got %v", p)
	}
	idle := before
	if p := centrePressProblems(before, idle); len(p) != 1 {
		t.Errorf("a box that is not :active should give one problem, got %v", p)
	}
}

// F3 of the B21 blind check: the detail title must equal the box title, not merely start it.
func TestCentreBoxTitle(t *testing.T) {
	if got := centreBoxTitle("alpha, 3 files"); got != "alpha" {
		t.Errorf("centreBoxTitle cut at the comma gave %q, want alpha", got)
	}
	if got := centreBoxTitle("ShopPilot"); got != "ShopPilot" {
		t.Errorf("centreBoxTitle without a comma gave %q, want ShopPilot", got)
	}
	if centreTitleMatches("Shop", "ShopPilot, 2 items") {
		t.Error("a short prefix of the title must not match")
	}
	if !centreTitleMatches("ShopPilot", "ShopPilot, 2 items") {
		t.Error("the exact title must match")
	}
	if centreTitleMatches("", "ShopPilot") {
		t.Error("an empty detail title must not match")
	}
}
