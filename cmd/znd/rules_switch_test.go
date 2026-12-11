package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/rules"
)

// Run B31, turn B31.2: znd rules disable|enable switches one of the user's own hook rules in a copy of the
// Claude Code settings file. Every test uses a temp folder; no test touches a real settings file.

const ruleSwitchRules = `{"rules":[
 {"id":"land","sentence":"Land asks.","guards":[{"scope":"user","event":"PreToolUse","match":"land_apply_ask.ps1"}]},
 {"id":"emdash","sentence":"No em dash.","guards":[{"scope":"user","event":"Stop","match":"reply-guard.ps1"}]},
 {"id":"gone","sentence":"Hook not in the file.","guards":[{"scope":"user","event":"Stop","match":"not-there.ps1"}]},
 {"id":"plug","sentence":"Plugin.","guards":[{"scope":"groundwork@groundwork","match":"git_guard.ps1"}]},
 {"id":"hand","sentence":"By hand."}]}`

// A compact file in a layout the switch does not write, so a byte-exact Enable proves the record works.
const ruleSwitchSettings = `{"model":"opus","hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"pwsh -File C:/x/land_apply_ask.ps1","timeout":5}]},{"matcher":"Edit","hooks":[{"type":"command","command":"other.ps1"}]}],"Stop":[{"hooks":[{"type":"command","command":"pwsh -File C:/x/reply-guard.ps1"}]}]}}`

type ruleRig struct {
	claude, data, audit string
	d                   deps
}

func newRuleRig(t *testing.T, settingsJSON string) ruleRig {
	t.Helper()
	claude, data := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(claude, "settings.json"), []byte(settingsJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "rules.json"), []byte(ruleSwitchRules), 0o644); err != nil {
		t.Fatal(err)
	}
	audit := filepath.Join(t.TempDir(), "audit.ndjson")
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	d := deps{
		rules: func() rules.Env {
			return rules.Env{DataDir: data, ClaudeDir: claude, Now: func() time.Time { return now }}
		},
		audit: func() auditEnv { return auditEnv{Path: audit, Now: func() time.Time { return now }} },
	}
	return ruleRig{claude: claude, data: data, audit: audit, d: d}
}

func (r ruleRig) settings(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(r.claude, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (r ruleRig) set(t *testing.T, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.claude, "settings.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (r ruleRig) exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (r ruleRig) auditLines(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(r.audit)
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func (r ruleRig) report(t *testing.T) rules.Report {
	t.Helper()
	code, out, errs := runRulesCmd(r.d, "--json")
	if code != 0 {
		t.Fatalf("rules --json: exit %d, %s", code, errs)
	}
	var rep rules.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}

func (r ruleRig) rule(t *testing.T, id string) rules.Rule {
	t.Helper()
	for _, x := range r.report(t).Rules {
		if x.ID == id {
			return x
		}
	}
	t.Fatalf("no rule %s", id)
	return rules.Rule{}
}

func (r ruleRig) nothingWritten(t *testing.T, want string) {
	t.Helper()
	if got := r.settings(t); got != want {
		t.Errorf("the settings file changed:\n%s", got)
	}
	for _, f := range []string{"settings.json.prev"} {
		if r.exists(filepath.Join(r.claude, f)) {
			t.Errorf("%s was written", f)
		}
	}
	if r.exists(filepath.Join(r.data, rules.DisabledFile)) {
		t.Error("rules-disabled.json was written")
	}
	if r.exists(r.audit) {
		t.Error("an audit line was written")
	}
}

func callRulesSwitch(d deps, args ...string) (int, string, string) { return runRulesCmd(d, args...) }

func TestRulesDisableDryRunWritesNothing(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	code, out, errs := callRulesSwitch(r.d, "disable", "land", "--dry-run")
	if code != exitOK || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	for _, want := range []string{"# runs in: znd", "settings.json", rules.DisabledFile, "PreToolUse", "land_apply_ask.ps1"} {
		if !strings.Contains(out, want) {
			t.Errorf("the snippet lacks %q:\n%s", want, out)
		}
	}
	r.nothingWritten(t, ruleSwitchSettings)
}

func TestRulesSwitchNeedsOneOfDryRunOrYes(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	for _, args := range [][]string{{"disable", "land"}, {"disable", "land", "--yes", "--dry-run"}, {"disable"}, {"enable"}, {"disable", "land", "emdash", "--yes"}, {"disable", "land", "--bogus"}} {
		if code, _, _ := callRulesSwitch(r.d, args...); code != exitUsage {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	r.nothingWritten(t, ruleSwitchSettings)
}

func TestRulesDisableYesWritesPrevRecordAndAudit(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes")
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	got := r.settings(t)
	if strings.Contains(got, "land_apply_ask.ps1") {
		t.Errorf("the hook is still in the file:\n%s", got)
	}
	for _, keep := range []string{`"model": "opus"`, "other.ps1", "reply-guard.ps1"} {
		if !strings.Contains(got, keep) {
			t.Errorf("the new file lost %q:\n%s", keep, got)
		}
	}
	prev, err := os.ReadFile(filepath.Join(r.claude, "settings.json.prev"))
	if err != nil || string(prev) != ruleSwitchSettings {
		t.Errorf(".prev must hold the file before the change: %v %q", err, prev)
	}
	lines := r.auditLines(t)
	if len(lines) != 2 || !strings.Contains(lines[0], `"phase":"start"`) || !strings.Contains(lines[0], "rules_disable") ||
		!strings.Contains(lines[1], "rules_disable") || !strings.Contains(lines[1], "rules disable land") {
		t.Errorf("want a start and a result audit line:\n%s", strings.Join(lines, "\n"))
	}
	land := r.rule(t, "land")
	if !land.Disabled || land.State != rules.StateOff {
		t.Errorf("znd rules --json must show land off: %+v", land)
	}
	if r.report(t).Counts.Off != 1 {
		t.Errorf("counts.off must be 1: %+v", r.report(t).Counts)
	}
	if rec, err := rules.ReadDisabled(r.data); err != nil || len(rec.Rules["land"].Groups) != 1 {
		t.Errorf("the record must hold the moved group: %v %+v", err, rec)
	}
}

func TestRulesDisableThenEnableGivesTheSameBytes(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitOK {
		t.Fatalf("disable: exit %d, %q", code, errs)
	}
	code, out, errs := callRulesSwitch(r.d, "enable", "land", "--dry-run")
	if code != exitOK || !strings.Contains(out, "land_apply_ask.ps1") {
		t.Fatalf("enable dry run: exit %d, %q\n%s", code, errs, out)
	}
	if code, _, errs := callRulesSwitch(r.d, "enable", "land", "--yes"); code != exitOK {
		t.Fatalf("enable: exit %d, %q", code, errs)
	}
	if got := r.settings(t); got != ruleSwitchSettings {
		t.Errorf("enable must give back the same bytes:\n%s", got)
	}
	if land := r.rule(t, "land"); land.Disabled {
		t.Errorf("land must be on again: %+v", land)
	}
	if lines := r.auditLines(t); len(lines) != 4 || !strings.Contains(lines[3], "rules_enable") {
		t.Errorf("want four audit lines, the last of rules_enable:\n%s", strings.Join(lines, "\n"))
	}
}

func TestRulesDisableOfTheOnlyGroupOfAnEventDropsTheEventAndEnableBringsItBack(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if code, _, errs := callRulesSwitch(r.d, "disable", "emdash", "--yes"); code != exitOK {
		t.Fatalf("exit %d, %q", code, errs)
	}
	if got := r.settings(t); strings.Contains(got, `"Stop"`) || strings.Contains(got, "reply-guard") {
		t.Errorf("an event left with no hook must not stay as an empty list:\n%s", got)
	}
	if code, _, errs := callRulesSwitch(r.d, "enable", "emdash", "--yes"); code != exitOK {
		t.Fatalf("exit %d, %q", code, errs)
	}
	if r.settings(t) != ruleSwitchSettings {
		t.Errorf("not the same bytes:\n%s", r.settings(t))
	}
}

// When the file changed after Disable, Enable cannot write the old bytes: it puts the hook back at its place.
func TestRulesEnableAfterTheFileChangedReinsertsAtTheOldPlace(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitOK {
		t.Fatalf("exit %d, %q", code, errs)
	}
	r.set(t, strings.Replace(r.settings(t), `"model": "opus"`, `"model": "opus", "theme": "dark"`, 1))
	if code, out, errs := callRulesSwitch(r.d, "enable", "land", "--dry-run"); code != exitOK || !strings.Contains(out, "layout") {
		t.Fatalf("the dry run must say the layout may differ: exit %d, %q\n%s", code, errs, out)
	}
	if code, _, errs := callRulesSwitch(r.d, "enable", "land", "--yes"); code != exitOK {
		t.Fatalf("exit %d, %q", code, errs)
	}
	var doc struct {
		Theme string `json:"theme"`
		Hooks struct {
			Pre []struct {
				Matcher string `json:"matcher"`
			} `json:"PreToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(r.settings(t)), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Theme != "dark" || len(doc.Hooks.Pre) != 2 || doc.Hooks.Pre[0].Matcher != "Bash" {
		t.Errorf("the other change must stay and the hook must stand first again: %+v", doc)
	}
}

func TestRulesSwitchRefusesWhatIsNotYoursWithSwitchByHand(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	// plug has a plugin guard; raw-git and delete-and-send are Groundwork's own rules; hand has no guard.
	for _, id := range []string{"plug", "raw-git", "delete-and-send", "hand"} {
		for _, verb := range []string{"disable", "enable"} {
			for _, flag := range []string{"--dry-run", "--yes"} {
				code, _, errs := callRulesSwitch(r.d, verb, id, flag)
				if code != exitUsage || !strings.Contains(errs, "switch by hand") {
					t.Errorf("%s %s %s: exit %d, stderr %q", verb, id, flag, code, errs)
				}
			}
		}
	}
	r.nothingWritten(t, ruleSwitchSettings)
}

func TestRulesSwitchRefusalNamesTheFileToEditByHand(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	_, _, errs := callRulesSwitch(r.d, "disable", "plug", "--yes")
	if !strings.Contains(errs, "hooks.json") && !strings.Contains(errs, "groundwork@groundwork") {
		t.Errorf("the refusal must name where the hook is: %q", errs)
	}
	_, _, errs = callRulesSwitch(r.d, "disable", "raw-git", "--yes")
	if !strings.Contains(errs, "Groundwork") {
		t.Errorf("the refusal must say it is a Groundwork rule: %q", errs)
	}
}

func TestRulesSwitchOverrideOfAGroundworkRuleWithAUserGuardIsStillRefused(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	os.WriteFile(filepath.Join(r.data, "rules.json"), []byte(`{"rules":[{"id":"raw-git","sentence":"Mine.","guards":[{"scope":"user","event":"Stop","match":"reply-guard.ps1"}]}]}`), 0o644)
	if code, _, errs := callRulesSwitch(r.d, "disable", "raw-git", "--yes"); code != exitUsage || !strings.Contains(errs, "switch by hand") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	r.nothingWritten(t, ruleSwitchSettings)
}

func TestRulesSwitchUnknownRuleAndMissingHookAndStateErrors(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if code, _, errs := callRulesSwitch(r.d, "disable", "nope", "--yes"); code != exitFailed || !strings.Contains(errs, "no rule named nope") {
		t.Errorf("unknown rule: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := callRulesSwitch(r.d, "disable", "gone", "--yes"); code != exitUsage || !strings.Contains(errs, "not-there.ps1") {
		t.Errorf("a rule whose hook is not in the file: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := callRulesSwitch(r.d, "enable", "land", "--yes"); code != exitUsage || !strings.Contains(errs, "not off") {
		t.Errorf("enable of a rule that is on: exit %d, stderr %q", code, errs)
	}
	r.nothingWritten(t, ruleSwitchSettings)
	if code, _, _ := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitOK {
		t.Fatalf("disable: exit %d", code)
	}
	before := r.settings(t)
	if code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitUsage || !strings.Contains(errs, "already off") {
		t.Errorf("a second disable: exit %d, stderr %q", code, errs)
	}
	if r.settings(t) != before {
		t.Error("a refused second disable changed the file")
	}
}

func TestRulesSwitchBrokenSettingsFileChangesNothing(t *testing.T) {
	r := newRuleRig(t, `{not json`)
	if code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitRefused || !strings.Contains(errs, "not valid JSON") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	r.nothingWritten(t, `{not json`)
}

func TestRulesSwitchWithoutFoldersExitsOne(t *testing.T) {
	if code, _, errs := callRulesSwitch(deps{}, "disable", "land", "--yes"); code != exitFailed || !strings.Contains(errs, "no folders") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestRulesReadCommandStillTakesNoSwitchFlags(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	for _, a := range []string{"--dry-run", "--yes"} {
		if code, _, errs := runRulesCmd(r.d, "--json", a); code != exitUsage || !strings.Contains(errs, "read command") {
			t.Errorf("%s: exit %d, stderr %q", a, code, errs)
		}
	}
}

func TestRulesJSONReportsSwitchableAndTheFile(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if land := r.rule(t, "land"); !land.Switchable || land.SwitchFile != filepath.Join(r.claude, "settings.json") {
		t.Errorf("land: %+v", land)
	}
	for _, id := range []string{"plug", "raw-git", "hand"} {
		if x := r.rule(t, id); x.Switchable {
			t.Errorf("%s must not be switchable", id)
		}
	}
	code, out, _ := runRulesCmd(r.d, "--json")
	if code != 0 || !bytes.Contains([]byte(out), []byte(`"switchable"`)) || !bytes.Contains([]byte(out), []byte(`"off": 0`)) {
		t.Errorf("the document must hold the new fields:\n%s", out)
	}
}

func TestUsageNamesRulesSwitch(t *testing.T) {
	if !strings.Contains(usage, "znd rules disable|enable <id> (--dry-run | --yes)") {
		t.Error("usage lacks the rules switch line")
	}
}

// Run B31, turn B31.4: repairs of the blind check.

// Finding 3: an off rule whose rules.json entry changed so that it is no longer switchable is refused on
// Enable, and the refusal names rules-disabled.json, where its hook entries now live.
func TestRulesEnableOfAnOffRuleThatIsNoLongerSwitchableNamesTheRecord(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitOK {
		t.Fatalf("disable: exit %d, %q", code, errs)
	}
	changed := strings.Replace(ruleSwitchRules, `{"scope":"user","event":"PreToolUse","match":"land_apply_ask.ps1"}`, `{"scope":"groundwork@groundwork","match":"land_apply_ask.ps1"}`, 1)
	if err := os.WriteFile(filepath.Join(r.data, "rules.json"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errs := callRulesSwitch(r.d, "enable", "land", "--yes")
	if code != exitUsage || !strings.Contains(errs, rules.DisabledFile) || !strings.Contains(errs, "switch by hand") {
		t.Errorf("exit %d, stderr %q: want exit 2 naming %s", code, errs, rules.DisabledFile)
	}
}

// Finding 3: a record whose id has no rule any more is named in a note, so its hook entries are not forgotten.
func TestReportNotesARecordThatBelongsToNoRule(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitOK {
		t.Fatalf("disable: exit %d, %q", code, errs)
	}
	changed := strings.Replace(ruleSwitchRules, `{"id":"land","sentence":"Land asks.","guards":[{"scope":"user","event":"PreToolUse","match":"land_apply_ask.ps1"}]},`, "", 1)
	if err := os.WriteFile(filepath.Join(r.data, "rules.json"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, n := range r.report(t).Notes {
		if strings.Contains(n, rules.DisabledFile) && strings.Contains(n, "1 switched-off hook") {
			found = true
		}
	}
	if !found {
		t.Errorf("want a note that 1 switched-off hook belongs to no rule: %v", r.report(t).Notes)
	}
}

// Finding 4: a matcher group with two hooks moves as one group, and the dry run names both commands.
func TestRulesDisableDryRunNamesEveryCommandOfAGroupWithTwoHooks(t *testing.T) {
	two := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"pwsh -File C:/x/land_apply_ask.ps1"},{"type":"command","command":"pwsh -File C:/x/second_hook.ps1"}]}]}}`
	r := newRuleRig(t, two)
	code, out, errs := callRulesSwitch(r.d, "disable", "land", "--dry-run")
	if code != exitOK || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	for _, want := range []string{"land_apply_ask.ps1", "second_hook.ps1"} {
		if !strings.Contains(out, want) {
			t.Errorf("the dry run lacks %q:\n%s", want, out)
		}
	}
	r.nothingWritten(t, two)
}

// Finding 8: a settings write that fails after the record was written takes the record entry out again, and
// the settings file keeps its bytes.
func TestRulesDisableRollsTheRecordBackWhenTheSettingsWriteFails(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	// A folder named settings.json.prev makes the .prev write fail, after the record write.
	if err := os.Mkdir(filepath.Join(r.claude, "settings.json.prev"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes")
	if code != exitRefused || !strings.Contains(errs, "refused") {
		t.Errorf("exit %d, stderr %q: want exit 5", code, errs)
	}
	if got := r.settings(t); got != ruleSwitchSettings {
		t.Errorf("the settings file changed:\n%s", got)
	}
	rec, err := rules.ReadDisabled(r.data)
	if err != nil || len(rec.Rules) != 0 {
		t.Errorf("the record must hold no entry after the refusal: %v %+v", err, rec)
	}
	if land := r.rule(t, "land"); land.Disabled {
		t.Error("land must not read as off")
	}
}

// Finding 8: Disable whose record write fails writes nothing to the settings file.
func TestRulesDisableWritesNoSettingsWhenTheRecordWriteFails(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if err := os.Mkdir(filepath.Join(r.data, rules.DisabledFile+".tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes")
	if code != exitRefused || !strings.Contains(errs, "refused") {
		t.Errorf("exit %d, stderr %q: want exit 5", code, errs)
	}
	if got := r.settings(t); got != ruleSwitchSettings {
		t.Errorf("the settings file changed:\n%s", got)
	}
}

// Finding 8: Enable whose record write fails has already put the hook back, and the refusal says which entry
// to take out of the record by hand.
func TestRulesEnableSaysWhatToDoWhenTheRecordWriteFails(t *testing.T) {
	r := newRuleRig(t, ruleSwitchSettings)
	if code, _, errs := callRulesSwitch(r.d, "disable", "land", "--yes"); code != exitOK {
		t.Fatalf("disable: exit %d, %q", code, errs)
	}
	if err := os.Mkdir(filepath.Join(r.data, rules.DisabledFile+".tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, _, errs := callRulesSwitch(r.d, "enable", "land", "--yes")
	if code != exitRefused || !strings.Contains(errs, "take the entry for land out by hand") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	if got := r.settings(t); got != ruleSwitchSettings {
		t.Errorf("the hook must be back, byte for byte:\n%s", got)
	}
}
