//go:build windows

package main

import (
	"strings"
	"testing"

	"burnmon/internal/pricing"
)

// Without owner rules the History settings hold no owner row and no sentence.
func TestNoOwnerRowWithoutRules(t *testing.T) {
	a := &app{}
	html := a.historyBlockHTML()
	for _, bad := range []string{"owner rules", ">Owners", "cc_h_owner\" value"} {
		if strings.Contains(html, bad) {
			t.Errorf("the settings hold %q without owner rules", bad)
		}
	}
	a.cfg.Owners = []pricing.OwnerRule{{Match: `C:\example\*`, Owner: "example-owner"}}
	if html := a.historyBlockHTML(); !strings.Contains(html, ">Owners") || !strings.Contains(html, "example-owner") {
		t.Error("the owner row is missing with a rule")
	}
}
