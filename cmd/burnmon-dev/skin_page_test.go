//go:build windows || (darwin && cgo)

package main

import (
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/uistyle"
)

// Skins spec scope 6: BurnMon Dev follows the ZND skin. Every test of this package reads no
// real znd.json: the default skin reader gives no skin, and a test sets its own.
func init() { skinNow = func() uistyle.SkinState { return uistyle.SkinState{} } }

func withSkin(t *testing.T, st uistyle.SkinState) {
	t.Helper()
	old := skinNow
	skinNow = func() uistyle.SkinState { return st }
	t.Cleanup(func() { skinNow = old })
}

func TestAssemblePageAppliesTheSkinBeforeFirstPaint(t *testing.T) {
	withSkin(t, uistyle.SkinState{Follow: true, Applied: true, Name: "znd-light", Light: true, CSS: "html:root:root:root{--bg:#F6F8FA}"})
	page := assemblePage("space", "dark")
	if !strings.Contains(page, `<style id="bm-skin">html:root:root:root{--bg:#F6F8FA}</style>`) {
		t.Error("the skin style is not in the page")
	}
	if !strings.Contains(page, `<html lang="en" data-theme="light">`) {
		t.Error("a light skin must set the light mode, whatever the app saved")
	}
	withSkin(t, uistyle.SkinState{Follow: true, Applied: true, Name: "znd-dark", Light: false, CSS: "html:root:root:root{--bg:#0A1422}"})
	if page := assemblePage("space", "light"); strings.Contains(page, `<html lang="en" data-theme="light">`) {
		t.Error("a dark skin must set the dark mode, whatever the app saved")
	}
}

func TestAssemblePageKeepsItsOwnLookWithoutASkin(t *testing.T) {
	withSkin(t, uistyle.SkinState{})
	page := assemblePage("space", "light")
	if strings.Contains(page, `<style id="bm-skin">html`) {
		t.Error("no skin applied, yet a skin style is in the page")
	}
	if !strings.Contains(page, `<html lang="en" data-theme="light">`) {
		t.Error("the saved light mode was lost")
	}
}

func TestGearHasTheSkinLineAndTheOptOut(t *testing.T) {
	for _, want := range []string{
		`id="secSkinLine"`, `id="secSkinFollow"`, `<style id="bm-skin">`, "bdevSkin", "bdevSetSkinFollow",
		"/*BM_STATEWORDS*/", "BM_STATE_WORDS",
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page.html lacks %q", want)
		}
	}
	// The opt out is a tick of the Controls tab, held and saved with that tab's Save (rule 19).
	i := strings.Index(pageHTML, `data-gear-panel="controls"`)
	j := strings.Index(pageHTML, `data-gear-panel="lamp"`)
	if i < 0 || j < i || !strings.Contains(pageHTML[i:j], `id="secSkinFollow"`) {
		t.Error("the opt out is not in the Controls tab")
	}
	// The page polls the skin every 5 s (the row K4 fallback is a 5 s read).
	if !regexp.MustCompile(`setInterval\(skinPoll, 5000\)`).MatchString(pageHTML) {
		t.Error("the page does not poll the skin every 5 s")
	}
}

// SK.4 F3: the L key does not fail silently while a skin decides light or dark.
func TestLKeySaysWhyWhileASkinApplies(t *testing.T) {
	for _, want := range []string{
		"The ZND skin decides light or dark. Opt out under ZND skin.", "function skinKeyNote()", `getElementById('skinKeyNote')`,
		"if(skinOn){ skinKeyNote(); return; }",
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page.html lacks %q", want)
		}
	}
}

func TestStateWordNeedsYouInTheWaitTiers(t *testing.T) {
	if strings.Contains(pageHTML, "['blocked','Blocked'") {
		t.Error("the tier still reads Blocked")
	}
	if !strings.Contains(pageHTML, "stateWordCap('blocked')") {
		t.Error("the tier label does not come from the word table")
	}
	if !strings.Contains(pageHTML, ".sectier.blocked{color:var(--red)}") {
		t.Error("needs you must read in red (the state colour of blocked)")
	}
}
