//go:build windows || darwin

package main

import (
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/skin"
	"burnmon/internal/uistyle"
)

// Run SE, E9 (skins blind check F4): the Control Centre draws the four agent states in Herdr's
// four colours, and the colours come through the skin map, so a skin changes all four.

var stateVars = map[string]string{
	"--st-working": "working", "--st-blocked": "blocked", "--st-done": "done", "--st-idle": "idle",
}

func TestSkinMapReadsTheFourStateColours(t *testing.T) {
	for v, from := range stateVars {
		found := false
		for _, m := range uistyle.Centre.Maps {
			if m.Var == v && len(m.From) == 1 && m.From[0] == from {
				found = true
			}
		}
		if !found {
			t.Errorf("the Control Centre map must read %s from the Herdr colour %q", v, from)
		}
	}
	css := uistyle.Centre.CSS(skin.Export{Light: true, Colors: map[string]string{
		"blocked": "#C62828", "working": "#8A5A00", "done": "#1F5FBF", "idle": "#5F6B7A",
	}})
	for _, want := range []string{"--st-blocked:#C62828", "--st-working:#8A5A00", "--st-done:#1F5FBF", "--st-idle:#5F6B7A"} {
		if !strings.Contains(css, want) {
			t.Errorf("the skin CSS lacks %s: %s", want, css)
		}
	}
}

// Each variable has a default in the three blocks of the page (light, dark by system, dark by switch),
// so the page shows four colours with no skin too.
func TestPageDeclaresTheStateColoursInEveryMode(t *testing.T) {
	for v := range stateVars {
		if n := strings.Count(pageHTML, v+":#"); n != 3 {
			t.Errorf("page.html declares %s %d times with a colour, want 3 (light, system dark, dark)", v, n)
		}
	}
}

func TestAgentStatesUseTheStateColours(t *testing.T) {
	for _, st := range []string{"working", "blocked", "done", "idle"} {
		for _, want := range []string{
			".rw .c3.st-" + st + "{color:var(--st-" + st + ")}",
			".chip.st-" + st + "{color:var(--st-" + st + ");border-color:var(--st-" + st + ")}",
		} {
			if !strings.Contains(pageHTML, want) {
				t.Errorf("page.html lacks %q", want)
			}
		}
	}
	if !strings.Contains(pageHTML, "function stateCls(") {
		t.Fatal("page.html has no stateCls")
	}
	// the class is one of the four, never the raw text of the agent list
	if !regexp.MustCompile(`function stateCls\(s\)\s*\{[^}]*(working|blocked)[^}]*(done|idle)`).MatchString(pageHTML) {
		t.Error("stateCls must name the four states")
	}
	if !strings.Contains(pageHTML, "stateCls(r.state)") {
		t.Error("the agent row and the agent chip must read stateCls(r.state)")
	}
	// a state differs by word and colour (rule 15), so the colour is never the only sign
	if !strings.Contains(pageHTML, "h('span', 'c3', stateWord(r.state))") {
		t.Error("the agent row must keep the state word")
	}
}
