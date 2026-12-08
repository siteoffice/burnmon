//go:build windows || darwin

package main

import (
	"burnmon/internal/testexec"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// RP.3 Q1 (rule 13, 2026-12-02): a single click opens. A list whose rows feed action buttons
// other than Open keeps select plus Open.
func TestWireOpenIsASingleClick(t *testing.T) {
	w := pageFunc(t, "wireOpen")
	if strings.Contains(w, "dblclick") {
		t.Error("wireOpen still listens for a double click")
	}
	mustContain(t, "wireOpen", "addEventListener('click'", "if (openOnly && !selectOnly) openSel();")
	mustContain(t, "detail", "openOnly = ")
	// Only the panel edge keeps a double click, and it opens nothing.
	for _, loc := range regexp.MustCompile(`'dblclick'`).FindAllStringIndex(pageHTML, -1) {
		if fn := enclosingFunc(loc[0]); fn != "panelEdge" {
			t.Errorf("'dblclick' lies in %q, want only panelEdge (it resets a width, it opens nothing)", fn)
		}
	}
}

// openOnly is true when the detail's only action is Open; then the click that selects also opens.
func TestOpenOnlyLogicRuns(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := "var openOnly = false;\n" +
		"function openSel() {}\n" +
		pageFunc(t, "isOpenOnly") + `
var out = [];
out.push(isOpenOnly({open: function() {}, act: [['Open', openSel, 'primary']]}));
out.push(isOpenOnly({open: function() {}, act: [['Open', openSel, 'primary'], ['Approve', function() {}]]}));
out.push(isOpenOnly({open: function() {}, act: []}));
out.push(isOpenOnly({act: [['Open', openSel, 'primary']]}));
out.push(isOpenOnly({open: function() {}}));
console.log(out.join('|'));`
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	// Open as the only action opens on click; with another action, or with no open target, the click selects.
	if got, want := strings.TrimSpace(string(b)), "true|false|true|false|true"; got != want {
		t.Errorf("isOpenOnly printed %s, want %s", got, want)
	}
}

// RP.3 Q12 (G2): closing the window with a held change asks Save, Discard or Keep editing, and
// the Control Centre locks its controls while a Save runs (G1).
func TestCloseWithHeldChangeAsks(t *testing.T) {
	mustContain(t, "askClose", "heldCount()", "leaveAsk(", "api.closeNow()")
	mustContain(t, "reportHeld", "api.held(", "heldCount()")
	mustContain(t, "paintHeld", "reportHeld()")
	mustContain(t, "heldDiscard", "reportHeld()")
	mustContain(t, "heldSave", "lockHeld(true)", "lockHeld(false)", "reportHeld()")
	if !strings.Contains(pageHTML, "window.ccAskClose = askClose") {
		t.Error("the page does not give the window the check to run on a close")
	}
}

func TestMainWiresTheCloseGuard(t *testing.T) {
	src := readSource(t, "main.go")
	for _, want := range []string{"winbind.CloseGuard", "winbind.InstallCloseGuard", "ccAskClose"} {
		if !strings.Contains(src, want) {
			t.Errorf("main.go lacks %s", want)
		}
	}
	b := readSource(t, "bindings.go")
	for _, want := range []string{`bind("ccHeld"`, `bind("ccCloseNow"`, "guard.SetHeld", "guard.CloseNow"} {
		if !strings.Contains(b, want) {
			t.Errorf("bindings.go lacks %s", want)
		}
	}
}

// G1: a change made while a Save runs would be dropped without a sign, so every hold is refused
// and the controls are off while it runs.
func TestHoldRefusedWhileSaving(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := heldHarness(t) + `
var out = [];
holdSetting('menu', 'icons'); out.push(heldCount());
held.busy = true;
holdSetting('theme', 'dark'); out.push(heldCount());
holdControl('approve', true, false); out.push(heldCount());
holdRoot('C:/x'); out.push(held.rootText === null);
held.busy = false;
holdSetting('theme', 'dark'); out.push(heldCount());
console.log(out.join('|'));`
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	if got, want := strings.TrimSpace(string(b)), "1|1|1|true|2"; got != want {
		t.Errorf("holds while saving printed %s, want %s", got, want)
	}
}

// G3: the top right theme switch saves at once; a held value that now equals the saved one is no change.
func TestSavedValueRebasesHeld(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	js := heldHarness(t) + `
var out = [];
holdSetting('theme', 'dark'); holdSetting('menu', 'icons'); out.push(heldCount());
settings.theme = 'dark'; heldRebase(); out.push(heldCount(), Object.keys(held.settings).join(','));
console.log(out.join('|'));`
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	if got, want := strings.TrimSpace(string(b)), "2|1|menu"; got != want {
		t.Errorf("rebase printed %s, want %s", got, want)
	}
	mustContain(t, "saveSetting", "heldRebase()")
}

// G6: the panel edge listener is added once, at start, never by applySettings.
func TestApplySettingsAddsNoListener(t *testing.T) {
	if strings.Contains(pageFunc(t, "applySettings"), "addEventListener") {
		t.Error("applySettings adds an event listener; each call would add another")
	}
	if n := strings.Count(pageHTML, "panelEdge();"); n != 1 {
		t.Errorf("panelEdge() is called %d times, want 1 (start)", n)
	}
}

// heldHarness is the held-change functions of the page under node, with stubs for its globals.
func heldHarness(t *testing.T) string {
	t.Helper()
	fns := []string{"heldInit", "settingBase", "settingCur", "rootDirty", "heldCount", "heldWhy", "paintHeld", "reportHeld",
		"lockHeld", "heldTouch", "holdSetting", "holdControl", "holdRoot", "heldRebase", "isOff", "setOff"}
	var parts []string
	for _, f := range fns {
		parts = append(parts, pageFunc(t, f))
	}
	return "var settings = {width: 80, menu: 'text', weeks: 2, theme: 'system', git_prs: false, panel: 'normal', panel_px: 0};\n" +
		"var held = null, heldSegs = [], heldBar = null, heldSent = false;\n" +
		"var skinSt = {applied: false, follow: true};\n" + pageFunc(t, "skinDecides") + "\n" +
		"var api = {held: function() {}};\n" +
		"var pane = {querySelectorAll: function() { return []; }};\n" +
		strings.Join(parts, "\n") + "\n"
}

func readSource(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
