package skillspanel

// Run B27, turn B27.2, scope step 7 (Wilco, 2026-12-10, reopens rule A5 for Skills only): Disable, Enable and
// Analyse in the foot strip for the selected skill. Disable and Enable work like the Git buttons: the dry run
// shows the change as a snippet, Confirm runs it with --yes, Cancel changes nothing. Analyse fills the detail.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestB27SwitchArgv(t *testing.T) {
	m := runJS(t, `out.dry = switchArgv(rules, "disable", "graphify", "--dry-run").join(" ");
out.yes = switchArgv(rules, "enable", "one-loop", "--yes").join(" ");`)
	if got := str(t, m, "dry"); got != "skills disable graphify --dry-run" {
		t.Errorf("dry argv %q", got)
	}
	if got := str(t, m, "yes"); got != "skills enable one-loop --yes" {
		t.Errorf("yes argv %q", got)
	}
}

func TestB27SwitchButtonsAreOffWithAReason(t *testing.T) {
	m := runJS(t, `
out.none = JSON.stringify(switchOff(rules, null));
out.priv = JSON.stringify(switchOff(rules, skill({ id: "", private: true })));
out.ok = JSON.stringify(switchOff(rules, skill()));`)
	if !strings.Contains(str(t, m, "none"), `"on":false`) || !strings.Contains(str(t, m, "none"), "Pick a skill") {
		t.Errorf("no selection: %s", str(t, m, "none"))
	}
	if !strings.Contains(str(t, m, "priv"), `"on":false`) || !strings.Contains(str(t, m, "priv"), "private skill") {
		t.Errorf("private skill: %s", str(t, m, "priv"))
	}
	if !strings.Contains(str(t, m, "ok"), `"on":true`) {
		t.Errorf("a skill with a name: %s", str(t, m, "ok"))
	}
}

func TestB27SwitchResultWords(t *testing.T) {
	m := runJS(t, `
out.ok = JSON.stringify(switchResult(rules, { code: 0, stdout: "# runs in: znd\n# file: C:/u/.claude/settings.json\n# change: skillOverrides.graphify -> off\n", stderr: "" }));
out.bad = JSON.stringify(switchResult(rules, { code: 5, stdout: "", stderr: "refused: settings.json is not valid JSON\nsecond line" }));
out.gone = JSON.stringify(switchResult(rules, { code: -1, stdout: "", stderr: "program not found", rejected: true }));`)
	if ok := str(t, m, "ok"); !strings.Contains(ok, `"ok":true`) || !strings.Contains(ok, "skillOverrides.graphify -> off") {
		t.Errorf("ok: %s", ok)
	}
	if bad := str(t, m, "bad"); !strings.Contains(bad, `"ok":false`) || !strings.Contains(bad, "Refused: refused: settings.json is not valid JSON") || strings.Contains(bad, "second line") {
		t.Errorf("bad: %s", bad)
	}
	if gone := str(t, m, "gone"); !strings.Contains(gone, "znd not found") {
		t.Errorf("gone: %s", gone)
	}
}

func TestB27AnalyseFillsTheDetail(t *testing.T) {
	m := runJS(t, `out.lines = JSON.stringify(analyseLines(rules, skill({ verdict: "unused", est_tokens: 25, calls_window: 3, sessions_window: 2, calls_total: 9 }), { window_days: 30 }));`)
	lines := str(t, m, "lines")
	for _, want := range []string{"about 25 tokens", "3 calls, 2 sessions in 30 d", "Never called", "SKILL.md"} {
		if !strings.Contains(lines, want) {
			t.Errorf("analysis lacks %q:\n%s", want, lines)
		}
	}
}

func TestB27FullViewUsesTheSharedLayoutAndTheFootStrip(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"fullLayout(ui, r.grid, {", `"skills-disable"`, `"skills-enable"`, `"skills-analyse"`, `"skills-confirm"`, `"skills-cancel"`,
		"switchArgv(rules, verb, id, flag)", `"--dry-run"`, `"--yes"`, "this.analysed"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	full := src[strings.Index(src, "  renderFull("):strings.Index(src, "  renderColumns(")]
	if strings.Contains(full, "Pick a skill") || strings.Contains(full, "w.detail_hover") {
		t.Error("no hint text outside the foot strip")
	}
	// Rules keeps no switch: this file is the Skills mod only, and the Rules mod has no --yes (rule A5 holds there).
	if strings.Contains(readFile(t, "../rules/main.js"), `"--yes"`) {
		t.Error("the Rules mod must keep no switch")
	}
}

// Run B27, turn B27.4, blind check F1: the buttons follow the state of the selected skill. A skill that is on
// can be disabled, one that is off can be enabled, and the other button says why it is off. While a switch runs
// both are off. Analyse stays on for any skill with a name.
func TestB27ButtonsFollowTheSkillState(t *testing.T) {
	m := runJS(t, `
out.on = JSON.stringify(switchButtons(rules, skill(), false));
out.off = JSON.stringify(switchButtons(rules, skill({ off: true }), false));
out.busy = JSON.stringify(switchButtons(rules, skill({ off: true }), true));
out.none = JSON.stringify(switchButtons(rules, null, false));
out.priv = JSON.stringify(switchButtons(rules, skill({ id: "", private: true }), false));`)
	type b struct {
		Disable, Enable, Analyse struct {
			On     bool   `json:"on"`
			Reason string `json:"reason"`
		}
	}
	read := func(k string) b {
		var x b
		if err := json.Unmarshal([]byte(str(t, m, k)), &x); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		return x
	}
	on, off, busy := read("on"), read("off"), read("busy")
	if !on.Disable.On || on.Enable.On || on.Enable.Reason == "" || !on.Analyse.On {
		t.Errorf("a skill that is on: %+v", on)
	}
	if off.Disable.On || !off.Enable.On || off.Disable.Reason == "" || !off.Analyse.On {
		t.Errorf("a skill that is off: %+v", off)
	}
	if busy.Disable.On || busy.Enable.On || busy.Enable.Reason == "" {
		t.Errorf("while a switch runs both are off, with a reason: %+v", busy)
	}
	for _, k := range []string{"none", "priv"} {
		if x := read(k); x.Disable.On || x.Enable.On || x.Analyse.On || x.Disable.Reason == "" {
			t.Errorf("%s: nothing acts: %+v", k, x)
		}
	}
}

// F1: an off skill shows its state in the row name and in the detail, so the panel shows what Enable would change.
func TestB27OffSkillShowsItsState(t *testing.T) {
	m := runJS(t, `
out.rowOn = rowName(rules, skill());
out.rowOff = rowName(rules, skill({ off: true }));
out.detOn = JSON.stringify(detailLines(rules, skill(), { window_days: 30 }));
out.detOff = JSON.stringify(detailLines(rules, skill({ off: true }), { window_days: 30 }));`)
	if got := str(t, m, "rowOn"); got != "graphify" {
		t.Errorf("an on skill has its plain name, got %q", got)
	}
	if got := str(t, m, "rowOff"); got != "graphify (off)" {
		t.Errorf("an off skill shows (off), got %q", got)
	}
	if strings.Contains(str(t, m, "detOn"), "STATE") {
		t.Error("an on skill has no state line")
	}
	if !strings.Contains(str(t, m, "detOff"), "STATE") || !strings.Contains(str(t, m, "detOff"), "Switched off") {
		t.Errorf("an off skill has a state line: %s", str(t, m, "detOff"))
	}
}

// F2: the strip shows the change line and the other skills the switch takes with it, not the "runs in" and
// "file" lines that znd prints first. The whole text stays in the hover.
func TestB27StripShowsTheChangeAndTheOtherSkills(t *testing.T) {
	m := runJS(t, `
const plugin = "# runs in: znd\n# file: C:/u/.claude/settings.json\n# change: enabledPlugins.groundwork@mkt -> false\n# siteoffice-git is a plugin skill: the switch is the plugin groundwork@mkt\n# it also takes these skills with it: handover, one-loop, retro\n";
const user = "# runs in: znd\n# file: C:/u/.claude/settings.json\n# change: skillOverrides.graphify -> off\n";
out.plugin = JSON.stringify(stripLines(plugin));
out.user = JSON.stringify(stripLines(user));
out.empty = JSON.stringify(stripLines(""));`)
	var plugin, user, empty []string
	for k, dst := range map[string]*[]string{"plugin": &plugin, "user": &user, "empty": &empty} {
		if err := json.Unmarshal([]byte(str(t, m, k)), dst); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
	}
	if len(plugin) != 2 || !strings.Contains(plugin[0], "enabledPlugins.groundwork@mkt -> false") || !strings.Contains(plugin[1], "handover, one-loop, retro") {
		t.Errorf("a plugin switch shows the change and the other skills: %q", plugin)
	}
	if len(user) != 1 || !strings.Contains(user[0], "skillOverrides.graphify -> off") {
		t.Errorf("a user skill shows its change only: %q", user)
	}
	if len(empty) != 0 {
		t.Errorf("no text, no lines: %q", empty)
	}
	src := readFile(t, "main.js")
	if strings.Contains(src, "lines.slice(0, 2)") || !strings.Contains(src, "stripLines(text)") {
		t.Error("renderFoot must draw the lines of stripLines, not the first two lines of the dry run")
	}
	if !strings.Contains(src, "this.button(\"skills-disable\", w.disable, (e, cx2) => this.pressSwitch(\"disable\", sel, cx2), btn.disable.on, true, btn.disable.reason)") {
		t.Error("the Disable button takes its state from switchButtons")
	}
}
