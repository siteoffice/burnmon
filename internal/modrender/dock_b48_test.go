package modrender

// Run B48 and B49: the small world. The dock block dock-world of the Station mod (view mini) draws the world of the
// scene in use, with a head row and a Centre button. The cases run in the render harness with the demo casts.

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

var dockSizes = []map[string]int{{"width": 400, "height": 248}, {"width": 400, "height": 248}, {"width": 400, "height": 248}}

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
				r := runDock(t, dockCase{View: "mini", State: state, Scene: scene, Sizes: dockSizes,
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

// The mini view holds the world and the Centre button; the inspector is not in it (run B49).
func TestDockWorldHasCentreAndNoInspector(t *testing.T) {
	r := runDock(t, dockCase{View: "mini", State: "full", Scene: "building-site-v2", Sizes: dockSizes,
		Shared: map[string]string{"znd.scene.demo": "on {now} seven"}, Act: dockLookAct})
	var l dockLook
	_ = json.Unmarshal(r.Result, &l)
	if l.Items == 0 || !hasID(l.Ids, "dock-centre") || hasID(l.Ids, "inspector-root") {
		t.Errorf("want the stage and dock-centre but no inspector-root, got %d items, %v", l.Items, l.Ids)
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
		r := runDock(t, dockCase{View: "mini", State: "full", Scene: "building-site-v2", Hidden: hidden, Sizes: dockSizes,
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
	r := runDock(t, dockCase{View: "mini", State: "full", Sizes: dockSizes, Shared: map[string]string{"znd.view": "terminals"},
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
	// To dock puts the panel back that was open before World (znd.panel.child), as one press on the rail does.
	r = runDock(t, dockCase{View: "world", State: "full", Shared: map[string]string{"znd.view": "world", "znd.view.before": "git", "znd.panel.child": "panel-plan"},
		Act: dockSettle + `inst.goToDock(); return { view: host.shared("znd.view") };`})
	got = strings.Join(layoutCalls(r), ",")
	if got != "body=cockpit,centre=git,panels=panel-plan" {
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
	r := runDock(t, dockCase{View: "mini", State: "full", Sizes: dockSizes, Shared: map[string]string{"znd.view": "terminals"},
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

// The setting Small world: Show draws the world, Hide draws none and gives the block back to the panels with
// layout.hide (layout.show brings it back). P-R3: the layout property hidden and the commands layout.show and
// layout.hide, from the Herdr guide of the app home (chosen by lane A, for the gate).
func TestDockSettingShowAndHide(t *testing.T) {
	act := dockSettle + `const out = {};
inst.dockMode = "show"; out.show = inst.dockShows();
inst.dockMode = "hide"; out.hide = inst.dockShows();
return out;`
	r := runDock(t, dockCase{View: "mini", State: "full", Scene: "building-site-v2", Sizes: dockSizes, Shared: map[string]string{"znd.scene.demo": "on {now} one"}, Act: act})
	var x struct{ Show, Hide bool }
	if err := json.Unmarshal(r.Result, &x); err != nil {
		t.Fatal(err)
	}
	if !x.Show || x.Hide {
		t.Errorf("modes: %+v, want Show draws and Hide does not", x)
	}
}

// A change of the setting is read on the timer and moves the block: Hide calls layout.hide, Show calls layout.show,
// each for the block dock-world, and only on a change.
func TestDockStepMovesTheBlockOnASettingChange(t *testing.T) {
	act := dockSettle + `inst.dockMode = "show";
inst.readSkinSettings = async () => ({ dock: "hide" });
inst.dockSteps = inst.constructor.__eval("DOCK_MODE_EVERY") - 1;
await inst.dockStep(cx);
const afterHide = host.calls.filter((c) => c.name === "layout.hide" || c.name === "layout.show").map((c) => c.name + ":" + c.args.id);
inst.readSkinSettings = async () => ({ dock: "show" });
inst.dockSteps = inst.constructor.__eval("DOCK_MODE_EVERY") - 1;
await inst.dockStep(cx);
inst.dockSteps = inst.constructor.__eval("DOCK_MODE_EVERY") - 1;
await inst.dockStep(cx);
const all = host.calls.filter((c) => c.name === "layout.hide" || c.name === "layout.show").map((c) => c.name + ":" + c.args.id);
return { afterHide: afterHide, all: all, mode: inst.dockMode };`
	r := runDock(t, dockCase{View: "mini", State: "full", Scene: "building-site-v2", Sizes: dockSizes, Live: true,
		Shared: map[string]string{"znd.scene.demo": "on {now} one"}, Act: act})
	var x struct {
		AfterHide []string
		All       []string
		Mode      string
	}
	if err := json.Unmarshal(r.Result, &x); err != nil {
		t.Fatal(err)
	}
	if strings.Join(x.AfterHide, ",") != "layout.hide:dock-world" || strings.Join(x.All, ",") != "layout.hide:dock-world,layout.show:dock-world" || x.Mode != "show" {
		t.Errorf("hide calls %v, all calls %v, mode %q", x.AfterHide, x.All, x.Mode)
	}
}
