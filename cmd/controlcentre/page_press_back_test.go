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
	}
	role := regexp.MustCompile(`role\s*[:=]\s*['"]button['"]`)
	attr := regexp.MustCompile(`\btransform\s*[:=]\s*['"]`)
	for name, path := range files {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if role.MatchString(line) && attr.MatchString(line) {
				t.Errorf("%s line %d has a button role and a transform attribute: %s", name, i+1, strings.TrimSpace(line))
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
	mustContain(t, "restorePick", "restoring = true", "restoring = false", "finally", ".click()")
	if n := strings.Count(pageFunc(t, "restorePick"), ".click()"); n != 1 {
		t.Errorf("restorePick calls .click() %d times, want exactly 1 (the pick handler runs once)", n)
	}
	mustContain(t, "wireOpen", "!restoring")
	if strings.Contains(pageFunc(t, "restorePick"), "openSel") {
		t.Error("restorePick must never call openSel")
	}
	if n := strings.Count(pageHTML, "var restoring"); n != 1 {
		t.Errorf("page.html declares restoring %d times, want 1", n)
	}
}
