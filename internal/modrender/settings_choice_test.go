package modrender

// The settings page shows a press at once, and the small world follows a saved setting on its next step.

import (
	"encoding/json"
	"testing"
)

// A pressed value is the chosen one while it waits for Save and while it is saved; the saved value takes it back;
// Discard shows the saved value again; a save names its key in the shared slot.
func TestSettingsShowThePressedValueAtOnce(t *testing.T) {
	r := runAct(t, "znd-settings", actCase{View: "", State: "full", Live: true, Act: `
const e = { key: "git_read", title: "Git reading", group: "git", current: "local", valid: true, values: [{ value: "local", label: "Local git only" }, { value: "github", label: "Git and GitHub" }] };
const wait = () => new Promise((r) => setTimeout(r, 30));
inst.refresh = async () => { e.current = "github"; };
const out = [inst.chosenValue(e)];
inst.pressValue(e, e.values[1], cx); out.push(inst.chosenValue(e)); await wait(); out.push(inst.strip.phase + ":" + inst.chosenValue(e));
inst.pressValue(e, e.values[0], cx); out.push(inst.strip.phase + ":" + inst.chosenValue(e));
inst.pressValue(e, e.values[1], cx); await wait(); inst.cancel(cx); out.push(inst.chosenValue(e));
inst.pressValue(e, e.values[1], cx); await wait(); inst.confirm(cx); out.push(inst.strip.phase + ":" + inst.chosenValue(e)); await wait(); out.push(inst.chosenValue(e));
out.push(String(host.shared("znd.settings.saved")).split(" ")[0]);
return out;`})
	var got []string
	if err := json.Unmarshal(r.Result, &got); err != nil {
		t.Fatal(err)
	}
	want := []string{"local", "github", "dry:github", "empty:local", "local", "running:github", "github", "git_read"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("step %d: %q, want %q (all %v)", i, got[i], want[i], got)
		}
	}
}

// A save on the settings page moves the small world on the next step of its timer, not after a minute.
func TestSmallWorldFollowsASavedSettingAtOnce(t *testing.T) {
	r := runDock(t, dockCase{View: "mini", State: "full", Scene: "war-room", Sizes: dockSizes, Live: true, Act: dockSettle + `
inst.dockMode = "show"; inst.dockSteps = 1; let reads = 0;
inst.readSkinSettings = async () => { reads++; return { dock: "hide", light: "auto" }; };
await inst.dockStep(cx); const before = inst.dockMode;
host.setShared("znd.settings.saved", "world_in_dock 1");
await inst.dockStep(cx); await inst.dockStep(cx);
return [before, inst.dockMode, String(reads), host.calls.filter((c) => c.name === "layout.hide").length + ""];`})
	var got []string
	if err := json.Unmarshal(r.Result, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0] != "show" || got[1] != "hide" || got[2] != "1" || got[3] != "1" {
		t.Errorf("before, after, reads, hides = %v, want show hide 1 1", got)
	}
}

// The step of the small world works with real agents in every scene: a place has no signs, and reading them stopped
// every step before its redraw.
func TestSmallWorldStepsWithRealAgentsInEveryScene(t *testing.T) {
	for _, scene := range indexScenes(t) {
		r := runDock(t, dockCase{View: "mini", State: "full", Scene: scene, Sizes: dockSizes, Live: true, Act: dockSettle + `
let drawn = 0; const c2 = Object.assign({}, cx, { notify() { drawn++; } });
inst.dockSigSeen = ""; const ok = await inst.dockStep(c2); return [ok, drawn];`})
		if string(r.Result) != "[true,1]" {
			t.Errorf("%s: step and redraws %s, want [true,1]", scene, r.Result)
		}
	}
}
