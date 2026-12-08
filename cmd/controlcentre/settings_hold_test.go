//go:build windows || darwin

package main

import (
	"burnmon/internal/testexec"
	"os/exec"
	"strings"
	"testing"
)

// U.9 (2): the Settings page of the Control Centre follows the Save behaviour of the gear of
// BurnMon Dev. Changes are held, the page has one Save and one Discard named after it with a
// state line beside them, Save is off until something changed, leaving with a change held asks
// first, Root joins the one Save, and no setting applies before Save.

func noneOf(t *testing.T, fn string, bad ...string) {
	t.Helper()
	body := pageFunc(t, fn)
	for _, b := range bad {
		if strings.Contains(body, b) {
			t.Errorf("%s must not contain %s: nothing on the page writes or applies a setting before Save", fn, b)
		}
	}
}

// No control of the page writes or applies a setting; each one only holds a change.
func TestSettingsControlsOnlyHold(t *testing.T) {
	for _, fn := range []string{"pageSettings", "controlsRows", "rootRow", "holdSetting", "holdControl", "holdRoot"} {
		noneOf(t, fn, "saveSetting(", "api.settingsSet(", "api.controlSet(", "api.rootSet(", "applySettings(")
	}
	mustContain(t, "pageSettings", "holdSetting(")
	mustContain(t, "controlsRows", "holdControl(")
	mustContain(t, "rootRow", "holdRoot(")
}

// One Save and one Discard, named after the page, and a state line beside them.
func TestSettingsOneSaveOneDiscard(t *testing.T) {
	mustContain(t, "pageSettings", "settingsBar(")
	mustContain(t, "settingsBar", "'Save settings'", "'Discard'", "gstate", "heldSave", "heldDiscard")
	if n := strings.Count(pageHTML, "'Save settings'"); n != 2 {
		t.Errorf("'Save settings' appears %d times, want 2 (the bar and the leave check)", n)
	}
	rr := pageFunc(t, "rootRow")
	if strings.Contains(rr, "'Save'") || strings.Contains(rr, "save.") {
		t.Error("the Root row still has a Save of its own")
	}
}

// Save is off until something changed (and while a held change cannot be saved); the look is the
// shared aria-disabled one, so the button keeps its place in the Tab order.
func TestSettingsSaveOffUntilChange(t *testing.T) {
	mustContain(t, "paintHeld", "heldCount()", "heldWhy()", "setOff(heldBar.sv", "'No changes'", "not saved", "'Not saved: '")
	mustContain(t, "setOff", "aria-disabled")
	mustContain(t, "heldSave", "heldCount()", "heldWhy()", "held.busy")
	mustContain(t, "heldWhy", "Checking the folder")
	mustContain(t, "heldCount", "rootDirty()")
}

// Save writes the held settings, then the held controls, then the held root, and clears each part
// only after it was written; a failure keeps what was not written and says so.
func TestSettingsSaveWritesHeld(t *testing.T) {
	s := pageFunc(t, "heldSave")
	a, b, c := strings.Index(s, "api.settingsSet("), strings.Index(s, "api.controlSet("), strings.Index(s, "api.rootSet(")
	if a < 0 || b < 0 || c < 0 || !(a < b && b < c) {
		t.Errorf("heldSave writes settings, controls, root in that order; offsets %d %d %d", a, b, c)
	}
	for _, w := range []string{"applySettings(", "hd.fail", "loadState()"} {
		if !strings.Contains(s, w) {
			t.Errorf("heldSave lacks %s", w)
		}
	}
	mustContain(t, "heldDiscard", "held = null", "render()")
}

// Leaving the page with a change held asks first: a page change, Back, the mouse back button and
// Alt+Left all pass through go() or back().
func TestSettingsLeaveAsks(t *testing.T) {
	mustContain(t, "go", "leaveOk(")
	mustContain(t, "back", "leaveOk(")
	mustContain(t, "leaveOk", "view.page !== 'settings'", "heldCount()", "leaveAsk(")
	mustContain(t, "leaveAsk", "'Save settings'", "'Discard'", "'Keep editing'", "heldSave()", "heldDiscard()", "role")
}

// The held changes survive a redraw of the page, so a poll or a resize cannot lose them.
func TestSettingsHeldSurviveRedraw(t *testing.T) {
	if !strings.Contains(pageHTML, "var held = null") {
		t.Error("the held changes are not kept outside the page function")
	}
	mustContain(t, "settingCur", "held.settings")
	mustContain(t, "rootRow", "held.rootText")
}

// The held-change logic runs: a change equal to the saved value is no change, a held value shows
// in the row, a typed root counts once its check is back, and the same folder typed another way
// is no change. The page's own functions run under node with stubs for the page's globals.
func TestSettingsHeldLogicRuns(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := "var settings = {width: 80, menu: 'text', weeks: 2, theme: 'system', git_prs: false, panel: 'normal', panel_px: 0};\n" +
		"var held = null, heldSegs = [], heldBar = null, heldSent = false;\n" +
		"var skinSt = {applied: false, follow: true};\n" + pageFunc(t, "skinDecides") + "\n" +
		"var api = {held: function() {}};\n" +
		strings.Join([]string{pageFunc(t, "heldInit"), pageFunc(t, "settingBase"), pageFunc(t, "settingCur"), pageFunc(t, "rootDirty"),
			pageFunc(t, "heldCount"), pageFunc(t, "heldWhy"), pageFunc(t, "paintHeld"), pageFunc(t, "reportHeld"), pageFunc(t, "heldTouch"),
			pageFunc(t, "holdSetting"), pageFunc(t, "holdControl"), pageFunc(t, "holdRoot")}, "\n") + `
var out = [];
holdSetting('theme', 'dark'); out.push(heldCount(), settingCur('theme'));
holdSetting('theme', 'system'); out.push(heldCount(), settingCur('theme'));
holdSetting('git_prs', true); holdControl('approve', true, false); out.push(heldCount());
holdControl('approve', false, false); out.push(heldCount());
settings.panel_px = 345; holdSetting('panel', 'normal'); out.push(heldCount());
held.settings = {}; held.controls = {};
held.rootNow = 'C:\\a'; holdRoot('C:\\b'); out.push(heldCount(), heldWhy());
held.rootCheck = {text: 'C:\\b', ok: false, line: 'No such folder', path: ''}; out.push(heldWhy());
held.rootCheck = {text: 'C:\\b', ok: true, line: 'ok', path: 'C:\\b'}; out.push(JSON.stringify(heldWhy()), heldCount());
holdRoot('C:\\a\\'); held.rootCheck = {text: 'C:\\a\\', ok: true, line: 'ok', path: 'C:\\a'}; out.push(heldCount());
console.log(out.join('|'));`
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	want := "1|dark|0|system|2|1|2|1|Checking the folder.|No such folder|\"\"|1|0"
	if got := strings.TrimSpace(string(b)); got != want {
		t.Errorf("held logic printed\n%s\nwant\n%s", got, want)
	}
}

// The bar and the leave check are styled like the gear's: a state line that grows, three tones.
func TestSettingsBarStyles(t *testing.T) {
	for _, sel := range []string{".setsave", ".setsave .gstate", ".setsave .gstate.warn", ".setcheck"} {
		ruleFor(t, sel)
	}
}
