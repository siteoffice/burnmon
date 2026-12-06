package stationatlas

// Run SE, turn SE.2 (E2, the mock first): build_place_site.py writes two mock pictures of the
// building site seen from above and a manifest of what it drew, place_mock_manifest.json. No
// Python runs here. The manifest is read as data and the two scripts as source. The tests pin
// the numbers of section 2 and 3 of the run file 2026-12-06_run_se_site_place.md.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type placeMock struct {
	W, H       int
	Scale      int `json:"scale"`
	WorkerPx   int `json:"worker_px"`
	Cabins     []placeCabin
	Landmarks  []placeLandmark
	Images     int `json:"images"`
	ZoneW      int `json:"zone_w"`
	ZoneH      int `json:"zone_h"`
	File       string
	NoFar      bool `json:"nofar"`
	WallTiles  int  `json:"wall_tiles"`
	PlantTiles int  `json:"plant_tiles"`
	Layout     string `json:"layout"`
	Clusters   map[string][]string `json:"clusters"`
	TextSizes  []string `json:"text_classes"`
	CabinTiles int `json:"cabin_tiles"`
	Gate       struct {
		Posts int    `json:"posts"`
		Leaf  string `json:"leaf"`
	} `json:"gate"`
	Loose []string `json:"floor_loose"`
}

type placeCabin struct {
	Name  string      `json:"name"`
	Size  string      `json:"size"`
	Board string      `json:"board"`
	Desks []placeDesk `json:"desks"`
	Wall  []string    `json:"wall_things"`
	DemoLine bool `json:"demo_line"`
	Door  bool `json:"door"`
	DoorGap  bool   `json:"door_gap"`
	DoorLeaf string `json:"door_leaf"`
	Mat      bool   `json:"mat"`
	Step     bool   `json:"step"`
}

type placeDesk struct {
	Plate string `json:"plate"`
	State string `json:"state"`
	Agent bool   `json:"agent"`
	Mark  string `json:"mark"`
	HatOnChair bool `json:"hat_on_chair"`
	MonitorOff  bool `json:"monitor_off"`
	ChairPushed bool `json:"chair_pushed"`
}

type placeLandmark struct {
	Name   string `json:"name"`
	Placed bool   `json:"placed"`
	Why    string `json:"why"`
}

type placeNight struct {
	File      string `json:"file"`
	W         int    `json:"W"`
	H         int    `json:"H"`
	Pools     int    `json:"pools"`
	DoorGlows int    `json:"door_glows"`
	Ground    string `json:"ground"`
	Poles     string `json:"poles"`
}

type placeManifest struct {
	Night  placeNight  `json:"night"`
	Tile   int         `json:"tile"`
	Mocks  []placeMock `json:"mocks"`
	Source string      `json:"source"`
}

func loadPlace(t *testing.T) placeManifest {
	t.Helper()
	b, err := os.ReadFile("place_mock_manifest.json")
	if err != nil {
		t.Fatalf("place_mock_manifest.json: %v (run python build_place_site.py in this folder)", err)
	}
	var m placeManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	return m
}

func TestPlaceMockSizes(t *testing.T) {
	m := loadPlace(t)
	if m.Tile != 16 {
		t.Fatalf("tile = %d, want 16", m.Tile)
	}
	if len(m.Mocks) != 2 {
		t.Fatalf("mocks = %d, want 2", len(m.Mocks))
	}
	want := [][2]int{{1920, 1080}, {3440, 1392}}
	for i, w := range want {
		if m.Mocks[i].W != w[0] || m.Mocks[i].H != w[1] {
			t.Errorf("mock %d is %dx%d, want %dx%d", i, m.Mocks[i].W, m.Mocks[i].H, w[0], w[1])
		}
		if !strings.Contains(m.Mocks[i].File, "2026-12-06_site_place_mock_") {
			t.Errorf("mock %d file %q does not carry the run file name", i, m.Mocks[i].File)
		}
	}
}

func TestPlaceMockCast(t *testing.T) {
	m := loadPlace(t)
	for i, mk := range m.Mocks {
		if len(mk.Cabins) != 3 {
			t.Fatalf("mock %d: %d cabins, want 3", i, len(mk.Cabins))
		}
		desks := 0
		states := map[string]bool{}
		empty := 0
		marks := map[string]bool{}
		for _, c := range mk.Cabins {
			if !strings.Contains(c.Board, "needs you") && !strings.Contains(c.Board, "desks") {
				t.Errorf("mock %d cabin %s: name board %q has no counts", i, c.Name, c.Board)
			}
			if len(c.Wall) < 4 {
				t.Errorf("mock %d cabin %s: only %d wall things", i, c.Name, len(c.Wall))
			}
			for _, d := range c.Desks {
				desks++
				states[d.State] = true
				if !d.Agent {
					empty++
				}
				if d.Mark != "" {
					marks[d.Mark] = true
				}
			}
		}
		if desks != 8 {
			t.Errorf("mock %d: %d desks, want 8", i, desks)
		}
		for _, s := range []string{"working", "needs you", "done", "idle"} {
			if !states[s] {
				t.Errorf("mock %d: no desk in state %q", i, s)
			}
		}
		if empty != 1 {
			t.Errorf("mock %d: %d desks without an agent, want 1", i, empty)
		}
		for _, k := range []string{"bubble", "tick", "mug2", "zzz"} {
			if !marks[k] {
				t.Errorf("mock %d: no mark %q", i, k)
			}
		}
		if !mk.NoFar {
			t.Errorf("mock %d: No.Far is not on the picture", i)
		}
	}
}

func TestPlaceMockLandmarks(t *testing.T) {
	m := loadPlace(t)
	need := []string{"gate", "crane", "generator", "container", "mixer", "toilet", "skip", "hole", "picnic",
		"excavator", "pallets", "floodlights", "puddle", "pigeon", "crate"}
	for i, mk := range m.Mocks {
		got := map[string]placeLandmark{}
		for _, l := range mk.Landmarks {
			got[l.Name] = l
		}
		for _, n := range need {
			l, ok := got[n]
			if !ok {
				t.Errorf("mock %d: landmark %q missing from the manifest", i, n)
				continue
			}
			if !l.Placed {
				t.Errorf("mock %d: landmark %q dropped (%s)", i, n, l.Why)
			}
		}
	}
}

func TestPlaceMockScale(t *testing.T) {
	m := loadPlace(t)
	for i, mk := range m.Mocks {
		if mk.Scale < 2 || mk.Scale > 6 {
			t.Errorf("mock %d: scale %d outside 2 to 6", i, mk.Scale)
		}
		// the figure is 22 px at 1x
		if mk.WorkerPx != 22*mk.Scale {
			t.Errorf("mock %d: worker %d px, want %d", i, mk.WorkerPx, 22*mk.Scale)
		}
		if mk.W >= 3000 && (mk.WorkerPx < 50 || mk.WorkerPx > 100) {
			t.Errorf("mock %d: wide screen worker %d px, want 50 to 100", i, mk.WorkerPx)
		}
		// SE.4 (chosen by lane A, for the gate): a back wall is three tiles, a third of a cabin of nine
		// tiles, as Wilco asked ("bigger walls"); the run file said two.
		if mk.WallTiles != 3 || mk.CabinTiles != 9 {
			t.Errorf("mock %d: wall %d of %d tiles, want 3 of 9", i, mk.WallTiles, mk.CabinTiles)
		}
		if mk.PlantTiles < 2 {
			t.Errorf("mock %d: no plant", i)
		}
		if mk.Images > 300 {
			t.Errorf("mock %d: %d images over the budget of 300", i, mk.Images)
		}
	}
}

func TestPlaceScriptSource(t *testing.T) {
	for _, f := range []string{"build_place_site.py", "place_art.py", "place_things.py", "naming_test.py", "place_kit.py"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		for i := 0; i < len(b); i++ {
			if b[i] > 126 {
				t.Fatalf("%s has a non-ASCII byte at %d", f, i)
			}
		}
		if strings.Contains(s, "\r") {
			t.Errorf("%s has CR bytes", f)
		}
		if strings.Contains(s, "http") {
			t.Errorf("%s names a web address", f)
		}
	}
	b, _ := os.ReadFile("build_place_site.py")
	for _, need := range []string{"place_mock_manifest.json", "2026-12-06_site_place_mock_", "1920", "3440"} {
		if !strings.Contains(string(b), need) {
			t.Errorf("build_place_site.py does not mention %q", need)
		}
	}
}

func TestPlaceMockRepairs(t *testing.T) {
	m := loadPlace(t)
	// SE.3 findings 1, 2, 3, 6, 8, 9, 10
	want := map[int][3]interface{}{0: {"two", 3, 66}, 1: {"row", 4, 88}}
	for i, mk := range m.Mocks {
		w := want[i]
		if mk.Layout != w[0].(string) || mk.Scale != w[1].(int) || mk.WorkerPx != w[2].(int) {
			t.Errorf("mock %d: layout %s scale %d worker %d, want %v", i, mk.Layout, mk.Scale, mk.WorkerPx, w)
		}
		if len(mk.Clusters) < 3 {
			t.Errorf("mock %d: %d clusters, want storage, break and works", i, len(mk.Clusters))
		}
		for _, k := range []string{"storage", "break", "works"} {
			if len(mk.Clusters[k]) < 3 {
				t.Errorf("mock %d: cluster %s has %d things, want 3 or more", i, k, len(mk.Clusters[k]))
			}
		}
		if len(mk.TextSizes) > 2 {
			t.Errorf("mock %d: %d text sizes, want 2 at most", i, len(mk.TextSizes))
		}
		for _, c := range mk.Cabins {
			if !c.DemoLine || !c.Door {
				t.Errorf("mock %d cabin %s: demo line %v door %v", i, c.Name, c.DemoLine, c.Door)
			}
			for _, d := range c.Desks {
				if !d.Agent && !d.HatOnChair {
					t.Errorf("mock %d cabin %s: the empty desk has no hard hat on its chair", i, c.Name)
				}
			}
		}
	}
}

// Run NR, turn NR.02 (F1 to F5 of run SF): doors stand, the naming test, the empty desk, the gate, night.
func TestPlaceNR02Repairs(t *testing.T) {
	m := loadPlace(t)
	for i, mk := range m.Mocks {
		if mk.Gate.Posts != 2 || mk.Gate.Leaf != "open" {
			t.Errorf("mock %d: gate %+v, want two posts and an open leaf (F4)", i, mk.Gate)
		}
		if len(mk.Loose) != 0 {
			t.Errorf("mock %d: loose things on a cabin floor: %v (F2)", i, mk.Loose)
		}
		for _, c := range mk.Cabins {
			if !c.DoorGap || c.DoorLeaf != "standing" || !c.Mat || !c.Step {
				t.Errorf("mock %d cabin %s: gap %v leaf %q mat %v step %v (F1)", i, c.Name, c.DoorGap, c.DoorLeaf, c.Mat, c.Step)
			}
			hasRack := false
			for _, w := range c.Wall {
				if w == "coat rack" {
					hasRack = true
				}
				if w == "hooks" {
					t.Errorf("mock %d cabin %s: hooks was renamed coat rack (F2)", i, c.Name)
				}
			}
			if !hasRack {
				t.Errorf("mock %d cabin %s: no coat rack on the back wall (F2)", i, c.Name)
			}
			for _, d := range c.Desks {
				if !d.Agent && (!d.MonitorOff || !d.ChairPushed || !d.HatOnChair) {
					t.Errorf("mock %d cabin %s: empty desk monitor off %v chair pushed %v hat on chair %v (F3)", i, c.Name, d.MonitorOff, d.ChairPushed, d.HatOnChair)
				}
			}
		}
	}
	n := m.Night
	if n.W != 3440 || n.H != 1392 || !strings.Contains(n.File, "2026-12-06_site_place_mock_3440_night.png") {
		t.Errorf("night mock %+v, want 3440 by 1392 in the file ..._3440_night.png (F5)", n)
	}
	if n.Pools < 4 || n.DoorGlows != 3 || n.Poles != "on" {
		t.Errorf("night: pools %d door glows %d poles %q, want 4 or more, 3 and on (F5)", n.Pools, n.DoorGlows, n.Poles)
	}
	if n.Ground != "blue-brown" {
		t.Errorf("night ground %q, want blue-brown, not flat grey (F5)", n.Ground)
	}
	if _, err := os.Stat(n.File); err != nil {
		t.Errorf("night mock file: %v", err)
	}
}
