//go:build windows || darwin

package main

import (
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/centre"
	"burnmon/internal/uistyle"
)

// D-B1, D-B2, D-B3: the served Control Centre page carries the one shared block
// of rule 19, and its own palette feeds the block.
func TestRule19Styles(t *testing.T) {
	if !strings.Contains(pageHTML, uistyle.Marker) {
		t.Fatal("page.html lacks the marker of the shared block")
	}
	for _, theme := range []string{"system", "light", "dark"} {
		page := assemblePage(centre.Settings{Theme: theme})
		if strings.Contains(page, uistyle.Marker) {
			t.Fatalf("theme %s: the marker is still in the served page", theme)
		}
		for _, want := range []string{":hover", ":active", ":focus-visible", `[aria-disabled="true"]`, ":disabled", "outline:2px solid"} {
			if !strings.Contains(page, want) {
				t.Errorf("theme %s: served page lacks %s", theme, want)
			}
		}
	}
	if !regexp.MustCompile(`--bm-edge:\s*var\(--accent`).MatchString(pageHTML) {
		t.Error("page.html does not map --bm-edge to its own accent")
	}
	for _, m := range regexp.MustCompile(`transition:([^;}]*)`).FindAllStringSubmatch(uistyle.Buttons, -1) {
		for _, d := range regexp.MustCompile(`(\d+)ms`).FindAllStringSubmatch(m[1], -1) {
			if len(d[1]) > 2 && d[1] != "100" {
				t.Errorf("transition %sms is over 100 ms", d[1])
			}
		}
	}
}
