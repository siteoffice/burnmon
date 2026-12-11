package rulespanel

// Run B31, turn B31.2 (Wilco's choices of 2026-12-10, call 3): Disable and Enable in the foot strip of the
// full Rules view, for the rows of the user's own hook rules only. The dry run shows the change as a
// snippet, Confirm runs it with --yes, Cancel changes nothing. A row that Herdr may not switch shows
// "switch by hand" with the file path and no button. A rule with no guard shows no button.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestB31SwitchArgv(t *testing.T) {
	m := runJS(t, `out.dry = switchArgv(rules, "disable", "land", "--dry-run").join(" ");
out.yes = switchArgv(rules, "enable", "no-em-dash", "--yes").join(" ");`)
	if got := str(t, m, "dry"); got != "rules disable land --dry-run" {
		t.Errorf("dry argv %q", got)
	}
	if got := str(t, m, "yes"); got != "rules enable no-em-dash --yes" {
		t.Errorf("yes argv %q", got)
	}
}

type b31Info struct {
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Disable struct {
		On     bool   `json:"on"`
		Reason string `json:"reason"`
	} `json:"disable"`
	Enable struct {
		On     bool   `json:"on"`
		Reason string `json:"reason"`
	} `json:"enable"`
}

func b31Read(t *testing.T, m map[string]interface{}, k string) b31Info {
	t.Helper()
	var x b31Info
	if err := json.Unmarshal([]byte(str(t, m, k)), &x); err != nil {
		t.Fatalf("%s: %v", k, err)
	}
	return x
}

// The buttons show only for a row the znd report marks switchable. A rule that is on can be disabled, one that is
// off can be enabled, the other button says why it is off, and while a switch runs both are off.
func TestB31ButtonsOnlyForAnEligibleRow(t *testing.T) {
	m := runJS(t, `
const own = rule({ id: "land", switchable: true, switch_file: "C:/u/.claude/settings.json", guards: [{ scope: "user", match: "a.ps1" }], state: "guarded" });
out.on = JSON.stringify(switchInfo(rules, own, false));
out.off = JSON.stringify(switchInfo(rules, Object.assign({}, own, { disabled: true, state: "off" }), false));
out.busy = JSON.stringify(switchInfo(rules, own, true));
out.plugin = JSON.stringify(switchInfo(rules, rule({ id: "plug", switchable: false, switch_file: "C:/u/.claude/plugins/hooks.json", guards: [{ scope: "x@y", match: "b.ps1" }] }), false));
out.pluginNoFile = JSON.stringify(switchInfo(rules, rule({ id: "plug", switchable: false, switch_file: "", guards: [{ scope: "x@y", match: "b.ps1" }] }), false));
out.groundwork = JSON.stringify(switchInfo(rules, rule({ id: "raw-git", switchable: false, switch_file: "C:/g/hooks.json", guards: [{ scope: "groundwork@groundwork", match: "git_guard.ps1" }] }), false));
out.none = JSON.stringify(switchInfo(rules, rule({ id: "hand", guards: [] }), false));
out.nothing = JSON.stringify(switchInfo(rules, null, false));`)
	on, off, busy := b31Read(t, m, "on"), b31Read(t, m, "off"), b31Read(t, m, "busy")
	if on.Kind != "buttons" || !on.Disable.On || on.Enable.On || on.Enable.Reason == "" {
		t.Errorf("a rule that is on: %+v", on)
	}
	if off.Kind != "buttons" || off.Disable.On || !off.Enable.On || off.Disable.Reason == "" {
		t.Errorf("a rule that is off: %+v", off)
	}
	if busy.Disable.On || busy.Enable.On || busy.Enable.Reason == "" {
		t.Errorf("while a switch runs both are off, with a reason: %+v", busy)
	}
	for _, k := range []string{"plugin", "groundwork"} {
		x := b31Read(t, m, k)
		if x.Kind != "hand" || !strings.Contains(x.Text, "switch by hand") || !strings.Contains(x.Text, "hooks.json") {
			t.Errorf("%s must say switch by hand with the file path, and have no button: %+v", k, x)
		}
	}
	if x := b31Read(t, m, "pluginNoFile"); x.Kind != "hand" || !strings.Contains(x.Text, "x@y") {
		t.Errorf("with no file path the guard scope is named: %+v", x)
	}
	for _, k := range []string{"none", "nothing"} {
		if x := b31Read(t, m, k); x.Kind != "none" || x.Text != "" {
			t.Errorf("%s: a rule with no guard shows no button and no text: %+v", k, x)
		}
	}
}

func TestB31SwitchResultWordsAndStripLines(t *testing.T) {
	m := runJS(t, `
out.ok = JSON.stringify(switchResult(rules, { code: 0, stdout: "# runs in: znd\n# file: C:/u/.claude/settings.json\n# change: rule land is off: 1 hook entry leaves the file\n# they are kept in: C:/d/rules-disabled.json\n# PreToolUse entry 0: pwsh -File land.ps1\n", stderr: "" }));
out.hand = JSON.stringify(switchResult(rules, { code: 2, stdout: "", stderr: "refused: rule plug is guarded by x@y: switch by hand in C:/h.json\nmore" }));
out.gone = JSON.stringify(switchResult(rules, { code: -1, stdout: "", stderr: "program not found", rejected: true }));
out.lines = JSON.stringify(stripLines("# runs in: znd\n# file: C:/u/s.json\n# change: rule land is off\n\n# PreToolUse entry 0: a.ps1\n"));`)
	if ok := str(t, m, "ok"); !strings.Contains(ok, `"ok":true`) || !strings.Contains(ok, "rule land is off") {
		t.Errorf("ok: %s", ok)
	}
	if hand := str(t, m, "hand"); !strings.Contains(hand, `"ok":false`) || !strings.Contains(hand, "switch by hand in C:/h.json") || strings.Contains(hand, "more") {
		t.Errorf("hand: %s", hand)
	}
	if gone := str(t, m, "gone"); !strings.Contains(gone, "znd not found") {
		t.Errorf("gone: %s", gone)
	}
	if got := str(t, m, "lines"); got != `["# change: rule land is off","# PreToolUse entry 0: a.ps1"]` {
		t.Errorf("strip lines %s", got)
	}
}

// The count line names the rules that are off, in the compact view and the full view (one function).
func TestB31CountLineNamesTheRulesThatAreOff(t *testing.T) {
	m := runJS(t, `out.some = countLine(rules, { rules: 12, guarded: 3, by_hand: 6, hook_missing: 1, off: 2 });
out.none = countLine(rules, { rules: 12, guarded: 4, by_hand: 7, hook_missing: 1, off: 0 });
out.old = countLine(rules, { rules: 12, guarded: 4, by_hand: 7, hook_missing: 1 });`)
	if got := str(t, m, "some"); got != "12 rules, 3 guarded, 6 by hand, 1 hook missing, 2 off" {
		t.Errorf("count line %q", got)
	}
	if str(t, m, "none") != "12 rules, 4 guarded, 7 by hand, 1 hook missing" || str(t, m, "old") != str(t, m, "none") {
		t.Errorf("no rule is off, or an old znd: %q %q", str(t, m, "none"), str(t, m, "old"))
	}
	src := readFile(t, "main.js")
	compact := src[strings.Index(src, "  renderCompact("):strings.Index(src, "  renderFull(")]
	if !strings.Contains(compact, "countLine(r, counts)") {
		t.Error("the compact view must draw the count line, which holds the off count")
	}
}

func TestB31OffRowSortsLastAndHasARoundMark(t *testing.T) {
	m := runJS(t, `const l = [rule({id:"a",state:"off"}), rule({id:"b",state:"guarded"}), rule({id:"c",state:"hook missing"}), rule({id:"d",state:"by hand"})];
out.ids = sortRules(l).map((x) => x.id).join(","); out.word = stateWord(rules, "off"); out.mark = stateMark(rules, "off"); out.tok = stateToken(rules, "off");`)
	if str(t, m, "ids") != "c,d,b,a" {
		t.Errorf("order %s", str(t, m, "ids"))
	}
	if str(t, m, "word") != "off" || str(t, m, "mark") != loadRules(t).Marks["round"] || str(t, m, "tok") != "state_idle" {
		t.Errorf("off state: %v", m)
	}
}

// The foot strip draws the buttons only for an eligible row, and the Confirm and Cancel pair only while a
// dry run waits. A row to switch by hand draws its text, never a button.
func TestB31FootStripSource(t *testing.T) {
	src := readFile(t, "main.js")
	foot := src[strings.Index(src, "  renderFoot("):strings.Index(src, "  renderColumns(")]
	for _, need := range []string{`info.kind === "buttons"`, `info.kind === "hand"`, `"rules-disable"`, `"rules-enable"`, `"rules-confirm"`, `"rules-cancel"`,
		`"rules-open-source"`, "stripLines(text)", `st.phase === "dry"`} {
		if !strings.Contains(foot, need) {
			t.Errorf("renderFoot lacks %q", need)
		}
	}
	buttons := foot[strings.Index(foot, `info.kind === "buttons"`):]
	if strings.Index(buttons, `"rules-disable"`) > strings.Index(buttons, `"rules-open-source"`) {
		t.Error("Disable and Enable come before Open source")
	}
	// Disable and Enable are drawn only inside the check of the kind.
	if strings.Index(foot, `"rules-disable"`) < strings.Index(foot, `info.kind === "buttons"`) {
		t.Error("a Disable button is drawn before the check of the row kind")
	}
	for _, need := range []string{"pressSwitch(verb, rule, cx)", "confirmSwitch(cx)", "cancelSwitch(cx)", `"--dry-run"`, `"--yes"`, `switchArgv(rules, verb, id, flag)`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	full := src[strings.Index(src, "  renderFull("):strings.Index(src, "  renderFoot(")]
	if !strings.Contains(full, `e.keystroke === "escape"`) {
		t.Error("Escape must cancel a waiting change")
	}
}

// A different row picked while a change waits drops that change, so Confirm never acts on a row that is not shown.
func TestB31PickingAnotherRowDropsTheWaitingChange(t *testing.T) {
	src := readFile(t, "main.js")
	pick := src[strings.Index(src, "  selectRule("):strings.Index(src, "  // openSource opens")]
	if !strings.Contains(pick, "cancelSwitch") {
		t.Error("selectRule must drop a waiting change for another row")
	}
}

func TestB31WordsAndFiles(t *testing.T) {
	var r struct {
		SwitchArgv    []string          `json:"switch_argv"`
		SwitchTimeout int               `json:"switch_timeout_ms"`
		SwitchExit    map[string]string `json:"switch_exit_text"`
		Words         map[string]string `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if strings.Join(r.SwitchArgv, " ") != "rules {verb} {id} {flag}" || r.SwitchTimeout <= 0 {
		t.Errorf("switch argv %v timeout %d", r.SwitchArgv, r.SwitchTimeout)
	}
	for _, k := range []string{"disable", "enable", "confirm", "cancel", "switch_title", "switch_working", "already_off", "already_on", "no_hook", "switch_by_hand"} {
		if r.Words[k] == "" {
			t.Errorf("rules.json words lacks %q", k)
		}
	}
	if !strings.Contains(r.Words["switch_by_hand"], "switch by hand") {
		t.Errorf("switch_by_hand %q", r.Words["switch_by_hand"])
	}
	for _, c := range []string{"1", "2", "5", "other"} {
		if r.SwitchExit[c] == "" {
			t.Errorf("switch_exit_text lacks %q", c)
		}
	}
	// The recipe names the new commands (rule A-L7: every znd command a mod runs is listed).
	recipe := readFile(t, "RECIPE.md")
	for _, need := range []string{"znd rules disable", "znd rules enable", "rules-disabled.json", "switch by hand"} {
		if !strings.Contains(recipe, need) {
			t.Errorf("RECIPE.md lacks %q", need)
		}
	}
}

// Morning repair B34.1 (a): the recipe says what the record holds, and no longer says it copies the settings file.
func TestB34RecipeSaysTheRecordHoldsOnlyTheRemovedGroups(t *testing.T) {
	recipe := readFile(t, "RECIPE.md")
	for _, need := range []string{"only the removed hook groups", "sha256 of the settings file after Disable", "an `env` block never reaches it", "already sits in the"} {
		if !strings.Contains(recipe, need) {
			t.Errorf("RECIPE.md lacks %q", need)
		}
	}
	for _, gone := range []string{"keeps the whole settings file", "exact bytes"} {
		if strings.Contains(recipe, gone) {
			t.Errorf("RECIPE.md still says %q", gone)
		}
	}
}

// Run B31, turn B31.4. Finding 5: a row in state "hook missing" has no hook to switch off, so Disable is off
// with a reason, and Enable keeps its own reason.
func TestB31DisableIsOffForAHookMissingRow(t *testing.T) {
	m := runJS(t, `out.miss = JSON.stringify(switchInfo(rules, rule({ id: "emdash", switchable: true, switch_file: "C:/u/s.json", guards: [{ scope: "user", match: "a.ps1" }], state: "hook missing" }), false));
out.ok = JSON.stringify(switchInfo(rules, rule({ id: "land", switchable: true, switch_file: "C:/u/s.json", guards: [{ scope: "user", match: "a.ps1" }], state: "guarded" }), false));`)
	miss, ok := b31Read(t, m, "miss"), b31Read(t, m, "ok")
	if miss.Kind != "buttons" || miss.Disable.On || miss.Disable.Reason != "No hook to switch off" {
		t.Errorf("hook missing row: %+v", miss)
	}
	if !ok.Disable.On {
		t.Errorf("a guarded row can be disabled: %+v", ok)
	}
}

// Finding 1: the strip belongs to the row it was asked for. stripShown gives the strip only for that row.
func TestB31StripIsShownOnlyUnderItsOwnRow(t *testing.T) {
	m := runJS(t, `const st = { phase: "dry", id: "a" };
out.same = String(stripShown(st, rule({ id: "a" })) === st);
out.other = String(stripShown(st, rule({ id: "b" })));
out.none = String(stripShown(st, null));`)
	if str(t, m, "same") != "true" || str(t, m, "other") != "null" || str(t, m, "none") != "null" {
		t.Errorf("stripShown: %v", m)
	}
	src := readFile(t, "main.js")
	foot := src[strings.Index(src, "  renderFoot("):strings.Index(src, "  renderColumns(")]
	if !strings.Contains(foot, "stripShown(this.strip, sel)") {
		t.Error("renderFoot must draw the strip through stripShown")
	}
}

// Finding 1: a reply of a dry run or a confirm that comes after the strip was dropped or replaced does not
// bring the strip back. The reply is applied only when this.strip is still the object the run started with.
func TestB31LateReplyDoesNotRevive(t *testing.T) {
	src := readFile(t, "main.js")
	press := src[strings.Index(src, "  pressSwitch("):strings.Index(src, "  // confirmSwitch:")]
	if !strings.Contains(press, "this.strip !== mine") {
		t.Error("pressSwitch must drop a dry-run reply when the strip is no longer the one it started")
	}
	confirm := src[strings.Index(src, "  confirmSwitch("):strings.Index(src, "  // cancelSwitch:")]
	if !strings.Contains(confirm, "this.strip === mine") {
		t.Error("confirmSwitch must set the result only while the strip is still the one it started")
	}
	if !strings.Contains(confirm, "maybeRun(true)") {
		t.Error("confirmSwitch must read the rules again after a good run, also when the row changed")
	}
}
