package modrender

// Run B48, turn B48.2: the world in the dock. The dock block of the Station mod (view inspector) draws a small
// stage above the inspector. The cases run in the render harness with the demo casts one and seven.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

type dockCase struct {
	View   string            `json:"view"`
	State  string            `json:"state"`
	Scene  string            `json:"scene,omitempty"`
	Shared map[string]string `json:"shared,omitempty"`
	Act    string            `json:"act"`
	Live   bool              `json:"live,omitempty"`
	Hidden bool              `json:"hidden,omitempty"`
	Sizes  []map[string]int  `json:"sizes,omitempty"`
}

func runDock(t *testing.T, c dockCase) actResult {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	home := appHome(t)
	driver, _ := filepath.Abs(filepath.Join("testdata", "driver.js"))
	fixtures, _ := filepath.Abs(filepath.Join("testdata", "fixtures.json"))
	if _, err := os.Stat(driver); err != nil {
		t.Fatal(err)
	}
	cj, _ := json.Marshal([]dockCase{c})
	out, err := testexec.Command(node, driver, home, "station", string(cj), fixtures).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var r actResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &r); err != nil {
		t.Fatalf("not a result line: %s", out)
	}
	if r.Error != "" {
		t.Fatalf("station dock: %s", r.Error)
	}
	return r
}

var dockSizes = []map[string]int{{"width": 400, "height": 700}, {"width": 400, "height": 700}, {"width": 400, "height": 700}}

const dockSettle = `await new Promise((r) => setTimeout(r, 60)); host.renderIds();`

type dockLook struct {
	Items int      `json:"items"`
	Bad   []string `json:"bad"`
	Drawn int      `json:"drawn"`
	Ids   []string `json:"ids"`
	W     int      `json:"w"`
}

const dockLookAct = dockSettle + `
const ids = host.renderIds();
const b = inst.dockCache ? inst.dockCache.built : null;
const bad = []; let drawn = 0;
if (b) for (const it of b.items) {
  if (it.t !== "text" && it.t !== "bubble" && it.t !== "plate") continue;
  const px = inst.dockTextPx(it, b.scale);
  if (px === 0) continue;
  drawn++;
  if (px < 9) bad.push(it.t + ":" + it.txt + ":" + px);
}
return { items: b ? b.items.length : 0, bad: bad, drawn: drawn, ids: ids, w: inst.zoneW };`

// The dock view draws in all five states with the casts one and seven, with no error and no host refusal. The
// stage is there where the scene file is read (every state but loading) and no text item is under 9 px.
func TestDockWorldRendersInFiveStatesWithBothCasts(t *testing.T) {
	for _, scene := range []string{"building-site-v2", "orbital-yard"} {
		for _, cast := range []string{"one", "seven"} {
			for _, state := range []string{"empty", "partial", "error", "full", "loading"} {
				r := runDock(t, dockCase{View: "inspector", State: state, Scene: scene, Sizes: dockSizes,
					Shared: map[string]string{"znd.scene.demo": "on {now} " + cast}, Act: dockLookAct})
				var l dockLook
				if err := json.Unmarshal(r.Result, &l); err != nil {
					t.Fatal(err)
				}
				name := scene + "/" + cast + "/" + state
				if state != "loading" && l.Items == 0 {
					t.Errorf("%s: no stage items in the dock", name)
				}
				if len(l.Bad) > 0 {
					t.Errorf("%s: text under 9 px is drawn: %v", name, l.Bad)
				}
			}
		}
	}
}

// The inspector below the stage stays: its root id is still there with the stage drawn.
func TestDockWorldKeepsTheInspector(t *testing.T) {
	r := runDock(t, dockCase{View: "inspector", State: "full", Scene: "building-site-v2", Sizes: dockSizes,
		Shared: map[string]string{"znd.scene.demo": "on {now} seven"}, Act: dockLookAct})
	var l dockLook
	_ = json.Unmarshal(r.Result, &l)
	if l.Items == 0 || !hasID(l.Ids, "inspector-root") || !hasID(l.Ids, "dock-centre") {
		t.Errorf("want the stage, inspector-root and dock-centre, got %d items, %v", l.Items, l.Ids)
	}
}

// The redraw step does nothing when Herdr is hidden and works when it shows.
func TestDockTimerStopsWhenHidden(t *testing.T) {
	act := dockSettle + `return { step: await inst.dockStep(cx), ms: inst.constructor.__eval("DOCK_TICK_MS") };`
	type res struct {
		Step bool `json:"step"`
		Ms   int  `json:"ms"`
	}
	for _, hidden := range []bool{false, true} {
		r := runDock(t, dockCase{View: "inspector", State: "full", Scene: "building-site-v2", Hidden: hidden, Sizes: dockSizes,
			Shared: map[string]string{"znd.scene.demo": "on {now} seven"}, Act: act})
		var x res
		if err := json.Unmarshal(r.Result, &x); err != nil {
			t.Fatal(err)
		}
		if x.Ms < 500 {
			t.Errorf("the dock timer runs every %d ms, more than twice a second", x.Ms)
		}
		if hidden && x.Step {
			t.Error("the dock redraws while Herdr is hidden")
		}
		if !hidden && !x.Step {
			t.Error("the dock step did nothing while Herdr shows")
		}
	}
}

func layoutCalls(r actResult) []string {
	var out []string
	for _, c := range r.Calls {
		if c.Name == "layout.select" {
			out = append(out, c.Args["stack"].(string)+"="+c.Args["child"].(string))
		}
	}
	return out
}

// Centre opens the full world in the centre, as the rail does (the view before is kept); To dock goes back to
// the kept view and keeps the world panel in the dock.
func TestDockSwapButtonsCallTheRightLayoutCommands(t *testing.T) {
	r := runDock(t, dockCase{View: "inspector", State: "full", Sizes: dockSizes, Shared: map[string]string{"znd.view": "terminals"},
		Act: dockSettle + `inst.dockToCentre(); return { view: host.shared("znd.view"), before: host.shared("znd.view.before") };`})
	got := strings.Join(layoutCalls(r), ",")
	if got != "body=cockpit,centre=world,panels=panel-world" {
		t.Errorf("Centre calls %q", got)
	}
	var v struct{ View, Before string }
	_ = json.Unmarshal(r.Result, &v)
	if v.View != "world" || v.Before != "terminals" {
		t.Errorf("Centre left znd.view %q and before %q", v.View, v.Before)
	}
	r = runDock(t, dockCase{View: "world", State: "full", Shared: map[string]string{"znd.view": "world", "znd.view.before": "git"},
		Act: dockSettle + `inst.goToDock(); return { view: host.shared("znd.view") };`})
	got = strings.Join(layoutCalls(r), ",")
	if got != "body=cockpit,centre=git,panels=panel-world" {
		t.Errorf("To dock calls %q", got)
	}
	_ = json.Unmarshal(r.Result, &v)
	if v.View != "git" {
		t.Errorf("To dock left znd.view %q", v.View)
	}
}

// The centre world carries a To dock button.
func TestCentreWorldHasToDock(t *testing.T) {
	r := runDock(t, dockCase{View: "world", State: "full", Scene: "building-site-v2", Shared: map[string]string{"znd.view": "world"},
		Act: dockSettle + `return host.renderIds();`})
	var ids []string
	_ = json.Unmarshal(r.Result, &ids)
	if !hasID(ids, "to-dock") {
		t.Errorf("no To dock button in the centre world: %v", ids)
	}
}

// A click on a figure selects it for the inspector without leaving the view; a double click opens its terminal.
func TestDockClickSelectsAndDoubleClickOpens(t *testing.T) {
	r := runDock(t, dockCase{View: "inspector", State: "full", Sizes: dockSizes, Shared: map[string]string{"znd.view": "terminals"},
		Act: dockSettle + `const a = { address: "s1/t1/p1", space: "s1" };
inst.dockPick(a, 1); const sel = host.shared("znd.station.selected"); const view1 = host.shared("znd.view"); const n1 = host.calls.length;
inst.dockPick(a, 2);
return { sel: sel, view: view1, quiet: n1 === 0, opened: host.calls.map((c) => c.name) };`})
	var x struct {
		Sel    string   `json:"sel"`
		View   string   `json:"view"`
		Quiet  bool     `json:"quiet"`
		Opened []string `json:"opened"`
	}
	if err := json.Unmarshal(r.Result, &x); err != nil {
		t.Fatal(err)
	}
	if x.Sel != "s1/t1/p1" || x.View != "terminals" || !x.Quiet {
		t.Errorf("a single click: %+v", x)
	}
	if !strings.Contains(strings.Join(x.Opened, ","), "space.select") {
		t.Errorf("a double click did not open the terminal: %v", x.Opened)
	}
}

// The setting World in the dock decides whether the stage shows outside the World view.
func TestDockSettingModes(t *testing.T) {
	act := dockSettle + `const out = {};
inst.dockMode = "working"; out.working = inst.dockShows();
inst.dockMode = "world"; out.world = inst.dockShows();
host.setShared("znd.view", "world"); out.worldOn = inst.dockShows();
return out;`
	r := runDock(t, dockCase{View: "inspector", State: "full", Scene: "building-site-v2", Sizes: dockSizes, Shared: map[string]string{"znd.view": "terminals", "znd.scene.demo": "on {now} one"}, Act: act})
	var x struct{ Working, World, WorldOn bool }
	if err := json.Unmarshal(r.Result, &x); err != nil {
		t.Fatal(err)
	}
	if !x.Working || x.World || !x.WorldOn {
		t.Errorf("modes: %+v, want working shows, world hides outside World, shows on World", x)
	}
}

// Repair of B48.3 findings 2 and 3: after To dock the stage keeps showing in mode "world" (the dock world is the
// panel chosen), and a setting change is read while the stage is hidden.
func TestDockToDockKeepsStageInWorldMode(t *testing.T) {
	act := dockSettle + `inst.dockMode = "world"; inst.goToDock(); return { shows: inst.dockShows(), slot: host.shared("znd.world.dock") };`
	r := runDock(t, dockCase{View: "inspector", State: "full", Scene: "building-site-v2", Sizes: dockSizes,
		Shared: map[string]string{"znd.view": "world", "znd.view.before": "terminals", "znd.scene.demo": "on {now} one"}, Act: act})
	var x struct {
		Shows bool
		Slot  string
	}
	if err := json.Unmarshal(r.Result, &x); err != nil {
		t.Fatal(err)
	}
	if !x.Shows || x.Slot != "1" {
		t.Errorf("after To dock in mode world: %+v, want the stage shown and the slot set", x)
	}
}

func TestDockStepReadsSettingWhileStageHidden(t *testing.T) {
	act := dockSettle + `inst.dockMode = "world";
inst.readSkinSettings = async () => ({ dock: "working" });
inst.dockSteps = inst.constructor.__eval("DOCK_MODE_EVERY") - 1;
const before = inst.dockShows();
await inst.dockStep(cx);
return { before: before, mode: inst.dockMode, after: inst.dockShows() };`
	r := runDock(t, dockCase{View: "inspector", State: "full", Scene: "building-site-v2", Sizes: dockSizes,
		Shared: map[string]string{"znd.view": "terminals", "znd.scene.demo": "on {now} one"}, Act: act})
	var x struct {
		Before bool
		Mode   string
		After  bool
	}
	if err := json.Unmarshal(r.Result, &x); err != nil {
		t.Fatal(err)
	}
	if x.Before || x.Mode != "working" || !x.After {
		t.Errorf("setting pickup: %+v, want hidden, then mode working and shown", x)
	}
}
