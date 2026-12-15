package modrender

// The drawn 3D scenes (stage key units.mode "plots"): the scenes whose name ends in 3d. The cases
// run the engine's own build: units on plots, back to front, the caps over the figures, no sign over another sign.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

var scenes3D = map[string]string{"evening-office-3d": "evening_office_3d_art.py", "daylight-city-3d": "daylight_city_3d_art.py", "neon-hub-3d": "neon_hub_3d_art.py",
	"robot-studio-3d": "robot_studio_3d_art.py", "lighthouse-bay-3d": "lighthouse_bay_3d_art.py", "moon-base-3d": "moon_base_3d_art.py", "cat-cafe-3d": "cat_cafe_3d_art.py", "building-site-3d": "building_site_3d_art.py"}

const build3D = dockSettle + `const D = inst.scene.data; const build = inst.constructor.__eval("stageBuild");
const ctx = { keys: [], tick: 7, say_every: 5, nofar: inst.rules.nofar, words: inst.rules.words, light: "day" };
const look = (cast) => { const b = build(D, cast, 1360, 700, ctx); const of = (t, re) => b.items.filter((i) => i.t === t && re.test(i.id || i.part || ""));
  return { figs: of("hit", /^stage-fig-/).map((i) => i.address), units: of("hit", /^stage-unit-/).map((i) => i.space),
    signs: of("hit", /^stage-bub-/).map((i) => [i.x, i.y, i.w, i.h]), words: b.items.filter((i) => i.t === "plate").map((i) => i.txt),
    order: b.items.filter((i) => (i.t === "img" && /^fig_/.test(i.part))).map((i) => i.y), caps: b.items.map((i) => i.part).filter((p) => p === "mask_cap" || /^fig_(?!empty)/.test(p || "")) }; };
`

type look3D struct {
	Figs, Units, Words, Caps []string
	Signs                    [][4]float64
	Order                    []float64
}

func run3D(t *testing.T, scene, act string) look3D {
	t.Helper()
	r := runDock(t, dockCase{View: "mini", State: "full", Scene: scene, Sizes: dockSizes, Act: build3D + act})
	var l look3D
	if err := json.Unmarshal(r.Result, &l); err != nil {
		t.Fatal(err)
	}
	return l
}

// Every demo cast: figures from back to front, a cap over each agent, no sign over another, all inside the picture.
func TestScenes3DDrawEveryCast(t *testing.T) {
	for scene := range scenes3D {
		for _, cast := range []string{"artboard", "one", "seven"} {
			l := run3D(t, scene, `return look(inst.stageDemoCast("`+cast+`"));`)
			name := scene + "/" + cast
			if len(l.Signs) == 0 || len(l.Figs) == 0 {
				t.Fatalf("%s: nothing drawn", name)
			}
			for i := 1; i < len(l.Order); i++ {
				if l.Order[i] < l.Order[i-1] {
					t.Errorf("%s: a figure further back is drawn over a nearer one", name)
				}
			}
			for i, p := range l.Caps {
				if i%2 == 1 && p != "mask_cap" || i%2 == 0 && p == "mask_cap" {
					t.Errorf("%s: the caps do not lie over their figures: %v", name, l.Caps)
					break
				}
			}
			for i, a := range l.Signs {
				if a[0] < 0 || a[1] < 0 || a[0]+a[2] > 1360 || a[1]+a[3] > 700 {
					t.Errorf("%s: sign %v leaves the picture", name, a)
				}
				for _, b := range l.Signs[i+1:] {
					if a[0] < b[0]+b[2] && b[0] < a[0]+a[2] && a[1] < b[1]+b[3] && b[1] < a[1]+a[3] {
						t.Errorf("%s: signs %v and %v overlap", name, a, b)
					}
				}
			}
		}
	}
}

// More agents than spots and more units than plots are counted in words, and an agent that needs you keeps its spot.
func TestScenes3DCountWhatDoesNotFit(t *testing.T) {
	for scene := range scenes3D {
		l := run3D(t, scene, `const desk = (u, k) => ({ address: "u" + u + "a" + k, agent: {}, status: k === 6 ? "blocked" : "working", text: "t", tip: "t", space: "u" + u });
return look({ order: "agents_first", units: Array.from({ length: 8 }, (_, u) => ({ id: "u" + u, name: "UNIT " + u, desks: Array.from({ length: 7 }, (_, k) => desk(u, k)) })) });`)
		words, figs := strings.Join(l.Words, "|"), strings.Join(l.Figs, " ")
		if len(l.Units) != 6 || !strings.Contains(words, "+2 more units") || !(strings.Contains(words, "+3") || strings.Contains(words, "+4")) {
			t.Errorf("%s: units %v, words %s", scene, l.Units, words)
		}
		for _, u := range l.Units {
			if !strings.Contains(figs, u+"a6") {
				t.Errorf("%s: the agent of %s that needs you has no spot", scene, u)
			}
		}
	}
}

// The files on disk are what the art scripts write, in both lights, with no text element.
func TestScenes3DFilesMatchTheirScripts(t *testing.T) {
	py, err := exec.LookPath("python")
	if err != nil {
		t.Skip("python is not installed")
	}
	home := appHome(t)
	for scene, script := range scenes3D {
		if out, err := testexec.Command(py, "-B", filepath.Join(home, "..", "tools", "station_atlas", script), "--check").CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", script, err, out)
		}
		files, _ := filepath.Glob(filepath.Join(home, "scenes", scene, "parts", "*", "*.svg"))
		if len(files) == 0 {
			t.Errorf("%s has no parts", scene)
		}
		for _, f := range files {
			if b, err := os.ReadFile(f); err != nil || strings.Contains(string(b), "<text") {
				t.Errorf("%s: %v or a text element", f, err)
			}
		}
	}
}

// A double click on a desk of the small world opens its terminal with a space and a tab that exist: a place such as
// War room hands over the desk of the floor model, not the drawn desk that lacks both.
func TestDockDoubleClickOnAPlaceDeskKnowsSpaceAndTab(t *testing.T) {
	act := dockSettle + `const it = inst.dockCache.built.items.find((i) => i.t === "hit" && i.act === "desk" && i.ref.agent);
const src = inst.placeHit.toString();
const ref = (it.ref && it.ref.ref) || it.ref;
return { address: ref.address, space: ref.space, tab: ref.tab, wired: src.includes("it.ref.ref") };`
	for _, scene := range []string{"war-room", "office", "site-place", "station-place"} {
		r := runDock(t, dockCase{View: "mini", State: "full", Scene: scene, Sizes: dockSizes, Act: act})
		var x struct {
			Address, Space, Tab string
			Wired               bool
		}
		if err := json.Unmarshal(r.Result, &x); err != nil {
			t.Fatal(err)
		}
		if x.Address == "" || x.Space == "" || x.Tab == "" || !x.Wired {
			t.Errorf("%s: a desk opens with %+v, want its space and tab", scene, x)
		}
	}
}

// What stands on a plot is behind its own work places: no dome or building is drawn over a desk of its unit.
func TestScenes3DObjectsStandBehindTheirDesks(t *testing.T) {
	for scene := range scenes3D {
		b, err := os.ReadFile(filepath.Join(appHome(t), "scenes", scene, "stage.json"))
		if err != nil {
			t.Fatal(err)
		}
		var st struct {
			Units struct {
				Plots []struct {
					Spots   []struct{ Y float64 }
					Objects []struct {
						Part  string
						Depth float64
					}
				}
			}
		}
		if err := json.Unmarshal(b, &st); err != nil {
			t.Fatal(err)
		}
		for i, p := range st.Units.Plots {
			for _, o := range p.Objects {
				for _, s := range p.Spots {
					if o.Depth > s.Y {
						t.Errorf("%s plot %d: %s (depth %v) is drawn over a desk at %v", scene, i, o.Part, o.Depth, s.Y)
					}
				}
			}
		}
	}
}
