package gitpanel

// Run B5, turn B5.4: tests for the repairs of the blind check (findings F1, F2, F4, F5, F6, F10).

import (
	"regexp"
	"strings"
	"testing"
)

// F1: the key handler of the full view must start the --yes run on Enter in a ready strip. The decision
// is the pure function keyOutcome, which the handler calls; before the repair the handler took the
// "strip changed" branch first and never started znd.
func TestEnterStartsOneRun(t *testing.T) {
	m := runJS(t, `
const ready = (recipe) => stripOnDry(rules, stripPick(rules, repo(), recipe), { code: 0, stdout: "x", stderr: "" });
out.share = keyOutcome(ready("share"), "enter", false);
out.shareText = keyOutcome(ready("share"), "enter", true);
out.land = keyOutcome(ready("land"), "enter", false);
out.esc = keyOutcome(ready("share"), "escape", false);
out.none = keyOutcome(null, "enter", false);
out.other = keyOutcome(ready("share"), "a", false);
`)
	want := map[string]string{"share": "confirm", "shareText": "none", "land": "none", "esc": "clear", "none": "none", "other": "none"}
	for k, v := range want {
		if asString(t, m, k) != v {
			t.Errorf("keyOutcome %s = %v, want %s", k, m[k], v)
		}
	}
	src := readFile(t, "main.js")
	if !regexp.MustCompile(`keyOutcome\(this\.strip, e\.keystroke, this\.msgFocused\)`).MatchString(src) {
		t.Error("the key handler of renderFull must call keyOutcome")
	}
	if strings.Contains(src, "if (out.strip !== this.strip)") {
		t.Error("the handler still decides by comparing strip objects")
	}
}

// F2: a ready Land strip names the Review stage note and the open pull request count.
func TestLandStripNote(t *testing.T) {
	m := runJS(t, `
const r = withLane(repo({ prs: 2 }), "Review", "active");
r.lane = r.lane.map((s) => s.stage === "Review" ? Object.assign({}, s, { note: "2 open" }) : s);
out.note = landNote(rules, r);
out.none = landNote(rules, repo({ prs: 0 }));
out.unread = landNote(rules, repo({ prs: -1 }));
`)
	n := asString(t, m, "note")
	if !strings.Contains(n, "Review") || !strings.Contains(n, "2 open") || !strings.Contains(n, "2 open pull requests") {
		t.Errorf("land note = %q", n)
	}
	if !strings.Contains(asString(t, m, "none"), "0 open pull requests") {
		t.Errorf("land note for none = %q", m["none"])
	}
	if !strings.Contains(asString(t, m, "unread"), "not read") {
		t.Errorf("land note for unread = %q", m["unread"])
	}
	if !strings.Contains(readFile(t, "main.js"), "landNote(r, repo)") {
		t.Error("renderStrip must draw landNote for a ready Land strip")
	}
}

// F4: a repo whose folder is gone shows "folder missing" and all five buttons are off with that reason.
func TestFolderMissing(t *testing.T) {
	m := runJS(t, `
const f = fitsTable(rules, repo({ missing: true, dirty: 3, behind: 2, prs: 1 }));
out.allOff = ["save","share","land","tag","sync"].every((k) => f[k].on === false);
out.reasons = ["save","share","land","tag","sync"].map((k) => f[k].reason);
out.word = rules.words.repo_missing;
out.normal = fitsTable(rules, repo({ dirty: 1 })).tag.on;
`)
	if !asBool(t, m, "allOff") {
		t.Errorf("a missing repo must have all five buttons off: %v", m)
	}
	for _, r := range m["reasons"].([]interface{}) {
		if r != "folder missing" {
			t.Errorf("reason = %v, want folder missing", r)
		}
	}
	if !strings.Contains(readFile(t, "main.js"), "repo.missing") {
		t.Error("the rows must read repo.missing")
	}
}

// F5: a click elsewhere resets a half-confirmed Land to the dry run step; a click inside the strip does
// not (the Confirm button itself stops the press from reaching the window).
func TestLandClickAway(t *testing.T) {
	m := runJS(t, `
let s = stripOnDry(rules, stripPick(rules, repo(), "land"), { code: 0, stdout: "x", stderr: "" });
s = stripConfirm(s).strip;
const away = stripClickAway(s);
out.armedBefore = s.armed; out.away = away === null;
const ready = stripOnDry(rules, stripPick(rules, repo(), "share"), { code: 0, stdout: "x", stderr: "" });
out.shareKept = stripClickAway(ready) === ready;
out.nullKept = stripClickAway(null) === null;
`)
	if !asBool(t, m, "armedBefore") || !asBool(t, m, "away") || !asBool(t, m, "shareKept") || !asBool(t, m, "nullKept") {
		t.Errorf("click away: %v", m)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, `.on_mouse_down("left"`) || !strings.Contains(src, "stripClickAway(this.strip)") {
		t.Error("the root must reset an armed Land on a left press")
	}
	if !strings.Contains(src, "cx3.stop_propagation()") {
		t.Error("the strip must stop a press inside it from reaching the root")
	}
}

// F6: Cancel runs nothing, proved by the pure step (the counter of the old test was never raised).
func TestCancelDoesNotCountExec(t *testing.T) {
	if strings.Contains(readFile(t, "git_test.go"), "execCalls") {
		t.Error("git_test.go still holds the vacuous execCalls counter")
	}
}

// F10: every key of rules.json is read by main.js, so no rule is written and ignored. The state tables
// and exit codes are read by a variable key, so their members are skipped.
func TestRulesKeysAllRead(t *testing.T) {
	src := readFile(t, "main.js")
	rules := readFile(t, "rules.json")
	dynamic := map[string]bool{"schema": true, "done": true, "active": true, "todo": true, "off": true, "warn": true, "bad": true,
		"round": true, "square": true, "build": true, "docs": true, "0": true, "1": true, "2": true, "5": true}
	for _, m := range regexp.MustCompile(`"([a-z_0-9]+)":`).FindAllStringSubmatch(rules, -1) {
		k := m[1]
		if dynamic[k] {
			continue
		}
		if !regexp.MustCompile(`\b` + k + `\b`).MatchString(src) {
			t.Errorf("rules.json key %q is never read by main.js", k)
		}
	}
	for _, w := range []string{"message_placeholder", "tag_placeholder"} {
		if !strings.Contains(src, "words."+w) && !strings.Contains(src, "w."+w) {
			t.Errorf("the text fields must take their placeholder from %s", w)
		}
	}
}

// F7: RECIPE.md no longer names a Views list and no longer marks A11, A13 or A14 as not measured.
func TestRecipeFreshWords(t *testing.T) {
	r := readFile(t, "RECIPE.md")
	if strings.Contains(r, "Views list") {
		t.Error("RECIPE.md still names a Views list")
	}
	for _, row := range []string{"A11", "A13", "A14"} {
		for _, line := range strings.Split(r, "\n") {
			if strings.Contains(line, row) && strings.Contains(strings.ToLower(line), "not measured") {
				t.Errorf("RECIPE.md still marks %s as not measured: %s", row, line)
			}
		}
	}
}
