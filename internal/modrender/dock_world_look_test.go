package modrender

// The small world fills its block and the big world draws inside Herdr's render limit: the block height follows the
// width, a place reaches every edge with its plan in the middle, Centre toggles, and a place in the centre is built
// once per data tick.

import (
	"encoding/json"
	"testing"
)

// The block asks for a height that follows its width and the shape of the scene, once per height, between 248 and 420.
func TestDockBlockGrowsWithItsWidth(t *testing.T) {
	act := dockSettle + `const ask = () => host.calls.filter((c) => c.name === "layout.resize" && c.args.id === "dock-world").map((c) => c.args.px);
const settle = () => new Promise((r) => setTimeout(r, 10));
const out = {};
for (const w of [300, 400, 598, 1200]) { host.calls.length = 0; inst.zoneW = w; inst.render(cx); inst.render(cx); await settle(); out[w] = ask(); }
return out;`
	for scene, want := range map[string]map[string]int{
		"war-room":         {"400": 248, "598": 358, "1200": 420},
		"building-site-v2": {"400": 248, "598": 330, "1200": 420},
	} {
		r := runDock(t, dockCase{View: "mini", State: "full", Scene: scene, Live: true, Sizes: []map[string]int{{"width": 350, "height": 248}}, Act: act})
		var got map[string][]int
		if err := json.Unmarshal(r.Result, &got); err != nil {
			t.Fatal(err)
		}
		for w, px := range want {
			if w == "400" {
				if len(got[w]) != 0 {
					t.Errorf("%s: width 400 asked again for %v, the block is 248 px already", scene, got[w])
				}
				continue
			}
			if len(got[w]) != 1 || got[w][0] != px {
				t.Errorf("%s: width %s asked for %v, want one resize to %d", scene, w, got[w], px)
			}
		}
	}
}

// A place fills the whole block at any shape: the ground covers it and the plan sits in the middle.
func TestMiniPlaceFillsTheBlockCentred(t *testing.T) {
	act := dockSettle + `const z = inst.miniZone(); const b = inst.dockCache.built; const P = inst.scene.data;
let gr = 0, gb = 0, l = 1e9, r = 0;
for (const it of b.items) {
  if (it.t !== "img") continue;
  if (it.cls === "ground" || it.cls === "groundin") { gr = Math.max(gr, (it.x + it.w) * b.scale); gb = Math.max(gb, (it.y + it.h) * b.scale); }
  if (it.cls === "core") { l = Math.min(l, it.x * b.scale); r = Math.max(r, (it.x + it.w) * b.scale); }
}
return { zw: z.zw, zh: z.zh, gr: gr, gb: gb, off: Math.abs(l - (z.zw - r)), tile: P.tile * b.scale };`
	for _, scene := range []string{"site-place", "office", "war-room", "station-place"} {
		for _, size := range []map[string]int{{"width": 598, "height": 248}, {"width": 598, "height": 358}, {"width": 400, "height": 420}} {
			r := runDock(t, dockCase{View: "mini", State: "full", Scene: scene, Sizes: []map[string]int{size, size}, Act: act})
			var x struct {
				Zw, Zh, Gr, Gb, Off, Tile float64
			}
			if err := json.Unmarshal(r.Result, &x); err != nil {
				t.Fatal(err)
			}
			if x.Zh != float64(size["height"]-22) || x.Gr < x.Zw-x.Tile-1 || x.Gb < x.Zh-x.Tile-1 || x.Off > x.Tile+1 {
				t.Errorf("%s %v: zone %vx%v, ground to %v,%v, off centre by %v (tile %v)", scene, size, x.Zw, x.Zh, x.Gr, x.Gb, x.Off, x.Tile)
			}
		}
	}
}

// A second press on Centre goes back to the view before, as a second press on the rail's World does.
func TestCentreTwiceGoesBack(t *testing.T) {
	r := runDock(t, dockCase{View: "mini", State: "full", Scene: "war-room", Sizes: dockSizes, Shared: map[string]string{"znd.view": "git"},
		Act: dockSettle + `inst.dockToCentre(); const one = host.shared("znd.view"); inst.dockToCentre(); return [one, host.shared("znd.view")];`})
	var v []string
	if err := json.Unmarshal(r.Result, &v); err != nil || len(v) != 2 || v[0] != "world" || v[1] != "git" {
		t.Errorf("views after one and two presses: %v (%v)", v, err)
	}
}

// A click on a desk of the big world keeps the world as the shown view, so the next World press still goes back.
func TestDeskClickKeepsTheWorldView(t *testing.T) {
	r := runDock(t, dockCase{View: "floor", State: "full", Scene: "war-room", Shared: map[string]string{"znd.view": "world", "znd.view.before": "git"},
		Act: dockSettle + `inst.selectDesk({ address: "s1/t1/p1" }); return host.shared("znd.view");`})
	if string(r.Result) != `"world"` {
		t.Errorf("znd.view is %s after a desk click, want world", r.Result)
	}
}

// A place in the centre is built once and drawn from the kept picture until the data tick, the size or the cast moves.
func TestCentrePlaceIsBuiltOncePerTick(t *testing.T) {
	act := dockSettle + `const a = inst.placeCache; inst.render(cx); inst.render(cx); const same = inst.placeCache === a;
inst.tick++; inst.render(cx); return { built: !!a, same: same, fresh: inst.placeCache !== a };`
	for _, scene := range []string{"site-place", "office", "war-room", "station-place"} {
		r := runDock(t, dockCase{View: "floor", State: "full", Scene: scene, Sizes: []map[string]int{{"width": 2590, "height": 1162}}, Act: act})
		var x struct{ Built, Same, Fresh bool }
		if err := json.Unmarshal(r.Result, &x); err != nil {
			t.Fatal(err)
		}
		if !x.Built || !x.Same || !x.Fresh {
			t.Errorf("%s: %+v, want one build per tick", scene, x)
		}
	}
}

// Every full view of the rail is a view World can go back to.
func TestWorldGoesBackToEveryRailView(t *testing.T) {
	for _, view := range []string{"waits", "run", "review", "git", "burn", "files", "skills", "rules", "machine", "plan", "hub-pass"} {
		r := runDock(t, dockCase{View: "mini", State: "full", Scene: "war-room", Sizes: dockSizes, Shared: map[string]string{"znd.view": view},
			Act: dockSettle + `inst.dockToCentre(); inst.dockToCentre(); return host.shared("znd.view");`})
		if string(r.Result) != `"`+view+`"` {
			t.Errorf("World from %s goes back to %s", view, r.Result)
		}
	}
}

// The scene buttons wrap to more rows on a narrow window, so no scene is out of reach, and the world gives them the room.
func TestScenePickerWrapsOnANarrowWindow(t *testing.T) {
	r := runDock(t, dockCase{View: "floor", State: "full", Scene: "war-room", Act: dockSettle + `const out = [];
for (const w of [4000, 1400, 700]) { inst.zoneW = w; inst.render(cx); out.push(inst.pickerH()); } return out;`})
	var h []int
	if err := json.Unmarshal(r.Result, &h); err != nil || len(h) != 3 || h[0] != 36 || h[1] <= h[0] || h[2] <= h[1] {
		t.Errorf("picker heights at 4000, 1400 and 700 px: %v (%v)", h, err)
	}
}

// Every scene has a way back from the demo agents, in the big world and in the small one, and only while they show.
func TestEverySceneLeavesTheDemoAgents(t *testing.T) {
	for _, scene := range indexScenes(t) {
		for view, id := range map[string]string{"floor": "demo-off", "mini": "dock-demo-off"} {
			r := runDock(t, dockCase{View: view, State: "full", Scene: scene, Sizes: dockSizes, Shared: map[string]string{"znd.scene.demo": "on {now} one"},
				Act: dockSettle + `const on = host.renderIds(); inst.toggleDemo(false); return { on: on, off: host.renderIds(), demo: inst.demoOn() };`})
			var x struct {
				On, Off []string
				Demo    bool
			}
			if err := json.Unmarshal(r.Result, &x); err != nil {
				t.Fatal(err)
			}
			if !hasID(x.On, id) || hasID(x.Off, id) || x.Demo {
				t.Errorf("%s/%s: button with demo agents %v, after it %v, demo still on %v", scene, view, hasID(x.On, id), hasID(x.Off, id), x.Demo)
			}
		}
	}
}

// One top bar for every scene in the centre: the title, the counts, To dock and Back, and no "reading" line that stays.
func TestEverySceneHasTheSameTopBar(t *testing.T) {
	for _, scene := range append(indexScenes(t), "station") {
		for _, cast := range []string{"", "on {now} one"} {
			r := runDock(t, dockCase{View: "floor", State: "full", Scene: scene, Shared: map[string]string{"znd.scene.demo": cast},
				Act: dockSettle + `const ids = host.renderIds(); return { ids: ids, all: inst.stageCounts.all, h: inst.worldBar().h, loaded: inst.state.loaded };`})
			var x struct {
				Ids    []string
				All, H int
				Loaded bool
			}
			if err := json.Unmarshal(r.Result, &x); err != nil {
				t.Fatal(err)
			}
			if !hasID(x.Ids, "to-dock") || !hasID(x.Ids, "back") || hasID(x.Ids, "world-state") || !x.Loaded || x.H != 44 || x.All == 0 {
				t.Errorf("%s cast %q: bar %d px, %d agents counted, loaded %v, state line %v", scene, cast, x.H, x.All, x.Loaded, hasID(x.Ids, "world-state"))
			}
		}
	}
}
