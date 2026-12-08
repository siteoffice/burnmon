//go:build windows || darwin

package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Run B21 (Control Centre press and Back). Both faults came in with changes whose tests only read
// page text, so these tests read the page text for the cause and tools\uicheck presses the real window.

// TestNoButtonRoleCarriesATransformAttribute: the rule 19 block gives a pressed [role="button"] the CSS
// transform translateY(1px), and a CSS transform replaces an SVG transform attribute. So no element of
// the three pages may hold a button role and a transform attribute in one call or tag.
func TestNoButtonRoleCarriesATransformAttribute(t *testing.T) {
	files := map[string]string{
		"controlcentre page.html": "page.html",
		"burnmon-dev page.html":   "../burnmon-dev/page.html",
		"burnmon template.html":   "../../internal/report/template.html",
		"burnmon-dev lamp.html":   "../burnmon-dev/lamp.html",
		"burnmon-dev lamp_card":   "../burnmon-dev/lamp_card.html",
	}
	role := regexp.MustCompile(`role\s*[:=]\s*['"]button['"]`)
	attr := regexp.MustCompile(`\btransform\s*[:=]\s*['"]`)
	for name, path := range files {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// A window of the line and the two lines after it, so a call spread over lines is still one call.
		lines := strings.Split(string(b), "\n")
		for i, line := range lines {
			if !role.MatchString(line) {
				continue
			}
			win := strings.Join(lines[i:min(i+3, len(lines))], "\n")
			if attr.MatchString(win) {
				t.Errorf("%s line %d has a button role and a transform attribute within three lines: %s", name, i+1, strings.TrimSpace(line))
			}
		}
	}
	// The map box is the one SVG element with a button role: its place sits on an outer group without a role.
	box := pageFunc(t, "box")
	if !regexp.MustCompile(`transform\s*:\s*'translate\(`).MatchString(box) {
		t.Error("box does not set a translate place on any group")
	}
}

// TestRestoreNeverCallsClick: a restored selection (Back, a re-draw) only selects. No draw function ends
// its restore with a bare .click(); one helper does it, so the rule sits in one place (rule 16).
func TestRestoreNeverCallsClick(t *testing.T) {
	if n := strings.Count(pageHTML, "picked.click()"); n != 0 {
		t.Errorf("page.html calls picked.click() %d times; a restore must call restorePick(picked)", n)
	}
	if n := strings.Count(pageHTML, "restorePick(picked)"); n < 5 {
		t.Errorf("page.html calls restorePick(picked) %d times, want one per draw function (5)", n)
	}
	// The one other .click() of the page opens the hidden file input of the popup; it is not a restore.
	for _, m := range regexp.MustCompile(`(\w+)\.click\(\)`).FindAllStringSubmatchIndex(pageHTML, -1) {
		if who := pageHTML[m[2]:m[3]]; who != "fileIn" && enclosingFunc(m[0]) != "restorePick" {
			t.Errorf("page.html calls %s.click() inside %q; a restore goes through restorePick", who, enclosingFunc(m[0]))
		}
	}
}

// TestRestorePickSelectsOnly: the helper runs the row's own pick handler once and the open handler never.
// It raises a flag for the one scripted click, and wireOpen's click listener skips Open while it is up.
func TestRestorePickSelectsOnly(t *testing.T) {
	// Chosen by lane A, for the gate (finding F1 of the blind check): the helper calls the pick function that
	// btn kept on the row, so no click listener runs at all and no flag is needed.
	mustContain(t, "btn", "b.pickFn = fn")
	mustContain(t, "restorePick", "row.pickFn()")
	body := pageFunc(t, "restorePick")
	if strings.Contains(body, ".click") || strings.Contains(body, "openSel") {
		t.Error("restorePick must call the pick function only: no .click and no openSel")
	}
	if strings.Count(body, "pickFn()") != 1 {
		t.Error("restorePick must call the pick function exactly once")
	}
	if strings.Contains(pageHTML, "restoring") {
		t.Error("page.html still has the restoring flag; a restore needs none")
	}
}
