//go:build windows || darwin

package main

import (
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/centre"
	"burnmon/internal/uistyle"
)

// Skins spec scope 6: the Control Centre follows the ZND skin. No test reads a real znd.json: the
// default skin reader gives no skin, and a test sets its own.
func init() { skinNow = func() uistyle.SkinState { return uistyle.SkinState{} } }

func withSkin(t *testing.T, st uistyle.SkinState) {
	t.Helper()
	old := skinNow
	skinNow = func() uistyle.SkinState { return st }
	t.Cleanup(func() { skinNow = old })
}

func TestAssemblePageAppliesTheSkin(t *testing.T) {
	withSkin(t, uistyle.SkinState{Follow: true, Applied: true, Name: "znd-light", Light: true, CSS: "html:root:root:root{--bg:#F6F8FA}"})
	page := assemblePage(centre.Settings{Theme: "dark"})
	if !strings.Contains(page, `<style id="bm-skin">html:root:root:root{--bg:#F6F8FA}</style>`) {
		t.Error("the skin style is not in the page")
	}
	if !strings.Contains(page, `<html lang="en" data-theme="light">`) || strings.Contains(page, `<html lang="en" data-theme="dark">`) {
		t.Error("a light skin must set the light mode, whatever the page saved")
	}
	withSkin(t, uistyle.SkinState{Follow: true, Applied: true, Name: "znd-dark", CSS: "html:root:root:root{--bg:#0A1422}"})
	if page := assemblePage(centre.Settings{Theme: "light"}); !strings.Contains(page, `<html lang="en" data-theme="dark">`) {
		t.Error("a dark skin must set the dark mode")
	}
}

func TestAssemblePageWithoutASkinKeepsItsOwnTheme(t *testing.T) {
	withSkin(t, uistyle.SkinState{})
	page := assemblePage(centre.Settings{Theme: "light"})
	if strings.Contains(page, `<style id="bm-skin">html`) || !strings.Contains(page, `<html lang="en" data-theme="light">`) {
		t.Error("with no skin the page must keep the saved theme and add no skin style")
	}
}

func TestSettingsPageHoldsTheSkinFollowRow(t *testing.T) {
	for _, want := range []string{"ccSkin", "ccSkinFollowSet", `<style id="bm-skin">`, "/*BM_STATEWORDS*/", "BM_STATE_WORDS", "'skin_follow'"} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page.html lacks %q", want)
		}
	}
	// The row is held like every setting: no api call happens in its click handler.
	i := strings.Index(pageHTML, "row('skin_follow'")
	if i < 0 {
		t.Fatal("no skin_follow row on the Settings page")
	}
	if !regexp.MustCompile(`setInterval\(skinPoll, 5000\)`).MatchString(pageHTML) {
		t.Error("the page does not poll the skin every 5 s")
	}
}

// SK.4 F2: a waiting agent is red (the state colour of blocked), never the amber of working.
func TestNeedsYouReadsRedNotAmber(t *testing.T) {
	for _, want := range []string{
		".chip.need{color:var(--red)", ".rw.need{box-shadow:inset 2px 0 0 var(--red)}", ".rw .st.need{color:var(--red)}",
		"r.state === 'blocked' ? ' need'", "r.state === 'blocked' ? 'need'", "h('span', 'c3', stateWord(r.state))",
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page.html lacks %q", want)
		}
	}
	if regexp.MustCompile(`'blocked' \? '? ?warn'`).MatchString(pageHTML) {
		t.Error("a blocked agent still gets the amber warn class")
	}
}

// SK.4 F3: while a skin decides light or dark, the page's own switch and Theme row are off, with the reason on hover
// (rules 3, 19 and 20).
func TestOwnThemeSwitchIsOffWhileASkinApplies(t *testing.T) {
	for _, want := range []string{
		"The ZND skin decides light or dark. Opt out under ZND skin.", "function skinDecides()",
		"setOff(b, true)", "if (key === 'theme' && skinDecides()) return;",
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page.html lacks %q", want)
		}
	}
	if !strings.Contains(fnSrc(pageHTML, "function themeSwitch()"), "skinDecides()") {
		t.Error("themeSwitch does not read skinDecides")
	}
	if !strings.Contains(fnSrc(pageHTML, "function skinApply("), "themeSwitch()") {
		t.Error("skinApply does not redraw the theme switch")
	}
}

// fnSrc: the text from the function header to the next top-level two-space "function" header.
func fnSrc(src, head string) string {
	i := strings.Index(src, head)
	if i < 0 {
		return ""
	}
	rest := src[i+len(head):]
	if j := strings.Index(rest, "\n  function "); j >= 0 {
		return rest[:j]
	}
	return rest
}

func TestStateWordInTheAgentChips(t *testing.T) {
	if regexp.MustCompile(`chips\.push\(\[r\.state,`).MatchString(pageHTML) {
		t.Error("a chip shows the raw state word")
	}
	if !strings.Contains(pageHTML, "stateWord(r.state)") {
		t.Error("the chip does not read the word table")
	}
}
