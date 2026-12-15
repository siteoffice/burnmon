package modrender

// Run B49, turn B49.2: the station view mini for every scene of scenes\index.json, in five states, with the demo
// cast and the real cast. The world is as wide as the block, no text under 9 px and no image under 1 px is drawn,
// and a scene of the old kind rooms says "No small world for this scene".

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

var miniSizes = []map[string]int{{"width": 400, "height": 248}, {"width": 400, "height": 248}, {"width": 400, "height": 248}}

type miniLook struct {
	Kind    string   `json:"kind"`
	Items   int      `json:"items"`
	W       int      `json:"w"`
	BlockW  int      `json:"blockW"`
	Texts   []int    `json:"texts"`
	Imgs    [][2]int `json:"imgs"`
	Ids     []string `json:"ids"`
	None    string   `json:"none"`
	WantNon string   `json:"wantNone"`
	Title   string   `json:"title"`
}

const miniAct = dockSettle + `
const ids = host.renderIds();
let st; try { st = inst.miniStats(); } catch (e) { st = { kind: 'ERR ' + e.stack, items: 0, w: 0, blockW: 0, texts: [], imgs: [] }; }
st.ids = ids; st.wantNone = inst.rules.words.mini_none;
return st;`

func indexScenes(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(appHome(t), "scenes", "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	if err := json.Unmarshal(b, &idx); err != nil {
		t.Fatal(err)
	}
	if len(idx.Scenes) == 0 {
		t.Fatal("scenes/index.json lists no scene")
	}
	return idx.Scenes
}

// Every scene of the index, five states, both casts: no error, the world is as wide as the block, no text under
// 9 px and no image under 1 px is drawn.
func TestMiniDrawsEverySceneInFiveStatesWithBothCasts(t *testing.T) {
	for _, scene := range indexScenes(t) {
		for _, cast := range []string{"demo", "real"} {
			for _, state := range []string{"empty", "partial", "error", "full", "loading"} {
				shared := map[string]string{}
				if cast == "demo" {
					shared["znd.scene.demo"] = "on {now} seven"
				}
				r := runDock(t, dockCase{View: "mini", State: state, Scene: scene, Sizes: miniSizes, Shared: shared, Act: miniAct})
				var l miniLook
				if err := json.Unmarshal(r.Result, &l); err != nil {
					t.Fatal(err)
				}
				name := scene + "/" + cast + "/" + state
				if state != "loading" && l.Kind != "none" && l.Items == 0 && !(cast == "real" && (state == "empty" || state == "error")) {
					t.Errorf("%s: no items drawn (kind %s)", name, l.Kind)
				}
				if l.Kind != "none" && l.Items > 0 && l.W != l.BlockW {
					t.Errorf("%s: the world is %d px wide, the block %d", name, l.W, l.BlockW)
				}
				for _, px := range l.Texts {
					if px < 9 {
						t.Errorf("%s: a text of %d px is drawn", name, px)
					}
				}
				for _, im := range l.Imgs {
					if im[0] < 1 || im[1] < 1 {
						t.Errorf("%s: an image of %dx%d px is drawn", name, im[0], im[1])
					}
				}
				if !hasID(l.Ids, "dock-centre") || !hasID(l.Ids, "mini-title") {
					t.Errorf("%s: the head row lacks the title or Centre: %v", name, l.Ids)
				}
			}
		}
	}
}

// A scene of the old kind rooms: the line "No small world for this scene" and no figure.
func TestMiniRoomsSceneShowsTheLine(t *testing.T) {
	for _, scene := range []string{"station", "site"} {
		r := runDock(t, dockCase{View: "mini", State: "full", Scene: scene, Sizes: miniSizes, Act: miniAct})
		var l miniLook
		if err := json.Unmarshal(r.Result, &l); err != nil {
			t.Fatal(err)
		}
		if l.Kind != "none" || !hasID(l.Ids, "mini-none") || l.WantNon != "No small world for this scene" {
			t.Errorf("%s: kind %q ids %v words %q, want the line", scene, l.Kind, l.Ids, l.WantNon)
		}
	}
}

// A place scene is built once at a whole scale and drawn with one factor: the file scale is a whole number from
// 1 to 6 (only the files _s1 to _s6 exist) and the factor fits the block.
func TestMiniPlaceUsesAWholeFileScale(t *testing.T) {
	act := dockSettle + `const b = inst.dockCache && inst.dockCache.built;
return b ? { fileScale: b.fileScale, scale: b.scale, fits: b.fits } : {};`
	for _, scene := range []string{"site-place", "office", "war-room", "station-place"} {
		r := runDock(t, dockCase{View: "mini", State: "full", Scene: scene, Sizes: miniSizes,
			Shared: map[string]string{"znd.scene.demo": "on {now} one"}, Act: act})
		var x struct {
			FileScale float64 `json:"fileScale"`
			Scale     float64 `json:"scale"`
			Fits      bool    `json:"fits"`
		}
		if err := json.Unmarshal(r.Result, &x); err != nil {
			t.Fatal(err)
		}
		if x.FileScale < 1 || x.FileScale > 6 || x.FileScale != float64(int(x.FileScale)) || x.Scale <= 0 || x.Scale > 1 || !x.Fits {
			t.Errorf("%s: file scale %v, draw factor %v, plan fits the build zone %v", scene, x.FileScale, x.Scale, x.Fits)
		}
	}
}

// The world status goes to the shared slot after a build, for the burn line.
func TestMiniWritesTheWorldStatus(t *testing.T) {
	act := dockSettle + `await inst.dockStep(cx); return host.shared("znd.world.status") || null;`
	r := runDock(t, dockCase{View: "mini", State: "full", Scene: "building-site-v2", Sizes: miniSizes, Live: true,
		Shared: map[string]string{"znd.scene.demo": "on {now} seven"}, Act: act})
	var s struct{ Agents, Working, Build, Source string }
	if err := json.Unmarshal(r.Result, &s); err != nil {
		t.Fatal(err)
	}
	if s.Agents == "" || s.Working == "" || s.Build == "" {
		t.Errorf("status %+v lacks a part", s)
	}
}
