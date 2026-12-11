package rules

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// Run B31, turn B31.2: which rules Herdr may switch, and what a switched-off rule looks like in the report.

const switchRules = `{"rules":[
 {"id":"land","sentence":"Land asks.","guards":[{"scope":"user","event":"PreToolUse","match":"land_apply_ask.ps1"}]},
 {"id":"emdash","sentence":"No em dash.","guards":[{"scope":"user","event":"Stop","match":"reply-guard.ps1"}]},
 {"id":"plug","sentence":"Plugin.","guards":[{"scope":"x@y","match":"a.ps1"}]},
 {"id":"mixed","sentence":"Mixed.","guards":[{"scope":"user","match":"a.ps1"},{"scope":"x@y","match":"b.ps1"}]},
 {"id":"nomatch","sentence":"No match text.","guards":[{"scope":"user","event":"Stop"}]},
 {"id":"hand","sentence":"By hand."},
 {"id":"delete-and-send","sentence":"Override.","guards":[{"scope":"user","match":"x.ps1"}]}]}`

func TestSwitchableOnlyForRowsWhoseEveryGuardIsUserScope(t *testing.T) {
	h := newHome(t)
	proj := filepath.Join(t.TempDir(), "settings.json")
	h.write(proj, `{}`)
	h.write(filepath.Join(h.data, "rules.json"), switchRules)
	r := Evaluate(h.env())
	want := map[string]bool{"land": true, "emdash": true, "plug": false, "mixed": false, "nomatch": false,
		"hand": false, "raw-git": false, "delete-and-send": false}
	for id, ok := range want {
		if got := find(t, r, id).Switchable; got != ok {
			t.Errorf("%s: switchable %v, want %v", id, got, ok)
		}
	}
}

func TestProjectFileGuardIsNotSwitchable(t *testing.T) {
	h := newHome(t)
	proj := filepath.Join(t.TempDir(), "settings.json")
	h.write(proj, `{}`)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[{"id":"p","sentence":"P.","guards":[{"scope":`+quote(proj)+`,"event":"Stop","match":"a.py"}]}]}`)
	p := find(t, Evaluate(h.env()), "p")
	if p.Switchable || p.SwitchFile != proj {
		t.Errorf("switchable %v, switch_file %q, want false and %q", p.Switchable, p.SwitchFile, proj)
	}
}

func TestSwitchFileIsTheFileOfTheFirstGuard(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), switchRules)
	r := Evaluate(h.env())
	if got := find(t, r, "land").SwitchFile; got != filepath.Join(h.claude, "settings.json") {
		t.Errorf("land switch_file %q", got)
	}
	if got := find(t, r, "hand").SwitchFile; got != "" {
		t.Errorf("a rule with no guard has no switch file, got %q", got)
	}
}

func TestFieldsInRulesJSONNeverSetTheSwitchState(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), `{"rules":[{"id":"x","sentence":"X.","disabled":true,"switchable":true,"switch_file":"C:\\made-up","state":"off"}]}`)
	x := find(t, Evaluate(h.env()), "x")
	if x.Disabled || x.Switchable || x.SwitchFile != "" || x.State != StateByHand {
		t.Errorf("a rules.json must not set the switch state: %+v", x)
	}
}

func TestDisabledRecordMakesTheRuleOffAndCountsIt(t *testing.T) {
	h := newHome(t)
	h.userSettings(`{}`)
	h.write(filepath.Join(h.data, "rules.json"), switchRules)
	h.write(filepath.Join(h.data, DisabledFile), `{"schema":1,"rules":{"land":{"groups":[{"event":"PreToolUse","index":0,"group":{"hooks":[]}}],"after_sha256":"x","before":""}}}`)
	r := Evaluate(h.env())
	land := find(t, r, "land")
	if !land.Disabled || land.State != StateOff {
		t.Errorf("land: disabled %v state %q, want true and off", land.Disabled, land.State)
	}
	if r.Counts.Off != 1 {
		t.Errorf("counts.off %d, want 1 (%+v)", r.Counts.Off, r.Counts)
	}
	// The switched-off rule is not also counted as a missing hook, and the others still are.
	if r.Counts.HookMissing != 6 {
		t.Errorf("hook missing %d, want 6 (raw-git, delete-and-send, emdash, plug, mixed, nomatch): %+v", r.Counts.HookMissing, r.Counts)
	}
	if find(t, r, "emdash").Disabled {
		t.Error("only the recorded rule is off")
	}
}

func TestBrokenDisabledRecordChangesNothing(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, "rules.json"), switchRules)
	h.write(filepath.Join(h.data, DisabledFile), `{not json`)
	r := Evaluate(h.env())
	if r.Counts.Off != 0 || find(t, r, "land").Disabled {
		t.Errorf("a broken record switches nothing off: %+v", r.Counts)
	}
}

func TestSortPutsOffRowsLast(t *testing.T) {
	rs := []Rule{{ID: "a", State: StateOff}, {ID: "b", State: StateGuarded}, {ID: "c", State: StateHookMissing}}
	SortForView(rs)
	if rs[0].ID != "c" || rs[2].ID != "a" {
		t.Errorf("order %v %v %v", rs[0].ID, rs[1].ID, rs[2].ID)
	}
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
