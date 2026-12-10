package skillspanel

// Run B27, turn B27.2, scope step 7 (Wilco, 2026-12-10, reopens rule A5 for Skills only): Disable, Enable and
// Analyse in the foot strip for the selected skill. Disable and Enable work like the Git buttons: the dry run
// shows the change as a snippet, Confirm runs it with --yes, Cancel changes nothing. Analyse fills the detail.

import (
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
