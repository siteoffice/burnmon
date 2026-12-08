package station

// Night run NR, turn NR.12 (step P.5 for the office). The demo count line of the inspector read
// rules.json place.demo, which NR.07 moved into each place.json (demo.rooms). With the demo on the
// inspector threw "cannot read property 'Symbol.iterator' of undefined" and Herdr showed "This view
// could not be re-rendered" over the Station (NR.10b, NR.11, NR.12 shots). No JavaScript runs here:
// the test reads the source as text, as the other place tests do.

import (
	"regexp"
	"strings"
	"testing"
)

func TestCountLineReadsTheDemoFromPlaceData(t *testing.T) {
	js := readFile(t, "main.js")
	if strings.Contains(js, "rules.place.demo") {
		t.Errorf("main.js reads rules.place.demo, a key NR.07 moved to place.json (demo.rooms)")
	}
	i := strings.Index(js, "countLine(list) {")
	if i < 0 {
		t.Fatalf("countLine not found in main.js")
	}
	body := js[i : i+1400]
	if !regexp.MustCompile(`this\.scene\.data\.demo\.rooms`).MatchString(body) {
		t.Errorf("countLine does not read this.scene.data.demo.rooms")
	}
	if !regexp.MustCompile(`this\.scene\s*&&\s*this\.scene\.data`).MatchString(body) {
		t.Errorf("countLine does not guard a missing scene or place data before the demo cast")
	}
}

func TestRulesHoldNoPlaceDemo(t *testing.T) {
	rules := readFile(t, "rules.json")
	if regexp.MustCompile(`"place"\s*:\s*\{[^}]*"demo"\s*:\s*\[`).MatchString(rules) {
		t.Errorf("rules.json place block still holds a demo cast; it lives in place.json")
	}
}
