package stationatlas

// Night run NR, turn NR.08 (step P.1 for the office, brief 5.1 of the run file
// 2026-12-06_night_run_nr_four_places.md): place_office.py writes three mock pictures of the office and a
// manifest of what it drew, office_mock_manifest.json. No Python runs here. The manifest is read as data
// and the scripts as source.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type officeDesk struct {
	Plate         string `json:"plate"`
	State         string `json:"state"`
	Agent         bool   `json:"agent"`
	Mark          string `json:"mark"`
	JacketOnChair bool   `json:"jacket_on_chair"`
	MonitorOff    bool   `json:"monitor_off"`
	ChairPushed   bool   `json:"chair_pushed"`
	Lanyard       bool   `json:"lanyard"`
	Personal      string `json:"personal"`
}

type officeRoom struct {
	Name      string       `json:"name"`
	Size      string       `json:"size"`
	Board     string       `json:"board"`
	Desks     []officeDesk `json:"desks"`
	Wall      []string     `json:"wall_things"`
	DemoLine  bool         `json:"demo_line"`
	DoorGap   bool         `json:"door_gap"`
	DoorLeaf  string       `json:"door_leaf"`
	Mat       bool         `json:"mat"`
	GlassSide bool         `json:"glass_sides"`
	Monstera  bool         `json:"monstera"`
}

type officeLandmark struct {
	Name   string `json:"name"`
	Placed bool   `json:"placed"`
	Main   bool   `json:"main"`
}

type officeMock struct {
	W, H       int
	File       string           `json:"file"`
	Scale      int              `json:"scale"`
	WorkerPx   int              `json:"worker_px"`
	Layout     string           `json:"layout"`
	Rooms      []officeRoom     `json:"rooms"`
	Landmarks  []officeLandmark `json:"landmarks"`
	Signs      []string         `json:"signs"`
	Images     int              `json:"images"`
	WallTiles  int              `json:"wall_tiles"`
	RoomTiles  int              `json:"room_tiles"`
	PlantTiles int              `json:"plant_tiles"`
	TextSizes  []string         `json:"text_classes"`
	NoFar      bool             `json:"nofar"`
	Mover      string           `json:"mover"`
	TopEdge    string           `json:"top_edge"`
	Lift       struct {
		State string `json:"state"`
		Sign  string `json:"sign"`
	} `json:"lift"`
	GroundFree  float64 `json:"ground_free"`
	Night       bool    `json:"night"`
	DeskLamps   int     `json:"desk_lamps"`
	ScreensLit  int     `json:"screens_lit"`
	SkylineLit  bool    `json:"skyline_lit"`
	Cart        bool    `json:"cart"`
	Ceiling     string  `json:"ceiling_lights"`
	CoffeeTiles [2]int  `json:"coffee_tiles"`
	LiftTiles   int     `json:"lift_tiles"`
	FloorThings int     `json:"floor_things"`
	Rugs        int     `json:"rugs"`
	CartPool    bool    `json:"cart_pool"`
}

type officeManifest struct {
	Tile   int          `json:"tile"`
	Source string       `json:"source"`
	Mocks  []officeMock `json:"mocks"`
}

func loadOffice(t *testing.T) officeManifest {
	t.Helper()
	b, err := os.ReadFile("office_mock_manifest.json")
	if err != nil {
		t.Fatalf("office_mock_manifest.json: %v (run python -B place_office.py in this folder)", err)
	}
	var m officeManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	return m
}

func TestOfficeMockSizes(t *testing.T) {
	m := loadOffice(t)
	if m.Tile != 16 {
		t.Fatalf("tile = %d, want 16", m.Tile)
	}
	if len(m.Mocks) != 3 {
		t.Fatalf("mocks = %d, want 3 (two day, one night)", len(m.Mocks))
	}
	want := [][3]interface{}{{1920, 1080, "2026-12-06_office_mock_1920.png"},
		{3440, 1392, "2026-12-06_office_mock_3440.png"}, {3440, 1392, "2026-12-06_office_mock_3440_night.png"}}
	for i, w := range want {
		mk := m.Mocks[i]
		if mk.W != w[0].(int) || mk.H != w[1].(int) {
			t.Errorf("mock %d is %dx%d, want %dx%d", i, mk.W, mk.H, w[0], w[1])
		}
		if !strings.HasSuffix(mk.File, w[2].(string)) {
			t.Errorf("mock %d file %q, want it to end in %s", i, mk.File, w[2])
		}
		if _, err := os.Stat(mk.File); err != nil {
			t.Errorf("mock %d file: %v", i, err)
		}
	}
}

func TestOfficeMockCast(t *testing.T) {
	m := loadOffice(t)
	for i, mk := range m.Mocks {
		if len(mk.Rooms) != 3 {
			t.Fatalf("mock %d: %d rooms, want 3", i, len(mk.Rooms))
		}
		desks, empty := 0, 0
		states, marks := map[string]bool{}, map[string]bool{}
		for _, r := range mk.Rooms {
			if !strings.Contains(r.Board, "desks") {
				t.Errorf("mock %d room %s: name board %q has no counts", i, r.Name, r.Board)
			}
			if !r.DemoLine || !r.GlassSide || !r.Monstera {
				t.Errorf("mock %d room %s: demo line %v glass sides %v monstera %v", i, r.Name, r.DemoLine, r.GlassSide, r.Monstera)
			}
			if !r.DoorGap || r.DoorLeaf != "standing" || !r.Mat {
				t.Errorf("mock %d room %s: door gap %v leaf %q mat %v", i, r.Name, r.DoorGap, r.DoorLeaf, r.Mat)
			}
			need := map[string]bool{"whiteboard": false, "sticky notes": false, "clock": false, "coats": false}
			for _, w := range r.Wall {
				need[w] = true
			}
			for k, v := range need {
				if !v {
					t.Errorf("mock %d room %s: no %s on the back wall", i, r.Name, k)
				}
			}
			if r.Size == "R4" {
				has := false
				for _, w := range r.Wall {
					if w == "binders" {
						has = true
					}
				}
				if !has {
					t.Errorf("mock %d room %s: no shelf with binders", i, r.Name)
				}
			}
			for _, d := range r.Desks {
				desks++
				states[d.State] = true
				if d.Mark != "" {
					marks[d.Mark] = true
				}
				if d.Agent && !d.Lanyard {
					t.Errorf("mock %d room %s: worker without a lanyard", i, r.Name)
				}
				if d.Personal == "" {
					t.Errorf("mock %d room %s: desk without a personal thing", i, r.Name)
				}
				if !d.Agent {
					empty++
					if !d.MonitorOff || !d.ChairPushed || !d.JacketOnChair {
						t.Errorf("mock %d room %s: empty desk monitor off %v chair pushed %v jacket %v", i, r.Name, d.MonitorOff, d.ChairPushed, d.JacketOnChair)
					}
				}
			}
		}
		if desks != 8 || empty != 1 {
			t.Errorf("mock %d: %d desks and %d empty, want 8 and 1", i, desks, empty)
		}
		for _, s := range []string{"working", "needs you", "done", "idle"} {
			if !states[s] {
				t.Errorf("mock %d: no desk in state %q", i, s)
			}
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

func TestOfficeMockLandmarks(t *testing.T) {
	m := loadOffice(t)
	need := []string{"coffee corner", "printer", "water cooler", "meeting room", "server cupboard", "table tennis",
		"kanban wall", "legacy plants", "lost property", "force push counter", "vending machine", "reception desk"}
	for i, mk := range m.Mocks {
		got := map[string]officeLandmark{}
		for _, l := range mk.Landmarks {
			got[l.Name] = l
		}
		for _, n := range need {
			l, ok := got[n]
			if !ok || !l.Placed {
				t.Errorf("mock %d: landmark %q missing or dropped", i, n)
			}
		}
		if !got["coffee corner"].Main {
			t.Errorf("mock %d: the coffee corner is not the main landmark", i)
		}
		if len(need) < 9 {
			t.Fatal("the brief wants a main landmark and eight to twelve more")
		}
	}
}

func TestOfficeMockJokes(t *testing.T) {
	m := loadOffice(t)
	signs := []string{"paper jam since 2019", "booked: could have been an email", "it works, do not touch",
		"storage", "legacy", "technical debt", "days since the last force push: 0"}
	for i, mk := range m.Mocks {
		have := strings.Join(mk.Signs, "|")
		for _, s := range signs {
			if !strings.Contains(have, s) {
				t.Errorf("mock %d: sign %q is not on the picture", i, s)
			}
		}
		if mk.Mover != "cat" {
			t.Errorf("mock %d: mover %q, want the office cat", i, mk.Mover)
		}
	}
}

func TestOfficeMockScaleAndPlace(t *testing.T) {
	m := loadOffice(t)
	for i, mk := range m.Mocks {
		if mk.Scale < 2 || mk.Scale > 6 {
			t.Errorf("mock %d: scale %d outside 2 to 6", i, mk.Scale)
		}
		if mk.WorkerPx != 22*mk.Scale {
			t.Errorf("mock %d: worker %d px, want %d", i, mk.WorkerPx, 22*mk.Scale)
		}
		if mk.W >= 3000 && (mk.WorkerPx < 50 || mk.WorkerPx > 100) {
			t.Errorf("mock %d: wide screen worker %d px, want 50 to 100", i, mk.WorkerPx)
		}
		if mk.WallTiles != 3 || mk.RoomTiles != 9 {
			t.Errorf("mock %d: wall %d of %d tiles, want 3 of 9", i, mk.WallTiles, mk.RoomTiles)
		}
		if mk.PlantTiles < 2 {
			t.Errorf("mock %d: no plant as tall as a worker", i)
		}
		if mk.Images > 300 {
			t.Errorf("mock %d: %d images over the budget of 300", i, mk.Images)
		}
		if len(mk.TextSizes) > 2 {
			t.Errorf("mock %d: %d text sizes, want 2 at most", i, len(mk.TextSizes))
		}
		if mk.TopEdge != "windows and skyline" {
			t.Errorf("mock %d: top edge %q, want windows and skyline", i, mk.TopEdge)
		}
		if mk.Lift.State != "open" || mk.Lift.Sign != "back in 5 min (since HH:MM)" {
			t.Errorf("mock %d: lift %+v, want open, with the shut sign text on record", i, mk.Lift)
		}
		if mk.GroundFree < 0.33 {
			t.Errorf("mock %d: %.2f of the view is free ground, want a third or more (rule 7)", i, mk.GroundFree)
		}
	}
}

func TestOfficeMockNight(t *testing.T) {
	m := loadOffice(t)
	n := m.Mocks[2]
	if !n.Night || n.Ceiling != "off" {
		t.Errorf("night mock: night %v ceiling lights %q, want true and off", n.Night, n.Ceiling)
	}
	if n.DeskLamps < 8 || n.ScreensLit < 1 || !n.SkylineLit || !n.Cart {
		t.Errorf("night: lamps %d screens lit %d skyline lit %v cart %v", n.DeskLamps, n.ScreensLit, n.SkylineLit, n.Cart)
	}
	for _, d := range m.Mocks[:2] {
		if d.Night {
			t.Errorf("a day mock is marked night")
		}
	}
}

func TestOfficeScriptSource(t *testing.T) {
	for _, f := range []string{"place_office.py", "place_office_art.py"} {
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
	b, _ := os.ReadFile("place_office.py")
	for _, need := range []string{"import place_lib", "office_mock_manifest.json", "2026-12-06_office_mock_", "1920", "3440"} {
		if !strings.Contains(string(b), need) {
			t.Errorf("place_office.py does not mention %q", need)
		}
	}
}

// NR.10 (step P.3, repairs by the review of NR.09): the mock shows the coffee corner at 8 by 4 tiles, a lift
// 8 tiles wide, floor things that fill the ground, and a cleaning cart on a light pool at night.
func TestOfficeMockRepairs(t *testing.T) {
	m := loadOffice(t)
	for i, mk := range m.Mocks {
		if mk.CoffeeTiles != [2]int{8, 4} {
			t.Errorf("mock %d: coffee corner %v tiles, want 8 by 4 (review 2)", i, mk.CoffeeTiles)
		}
		if mk.LiftTiles != 8 {
			t.Errorf("mock %d: lift %d tiles wide, want 8 (review 8)", i, mk.LiftTiles)
		}
		if mk.FloorThings < 8 {
			t.Errorf("mock %d: %d floor things, want 8 or more (review 1)", i, mk.FloorThings)
		}
		if mk.Rugs < 3 {
			t.Errorf("mock %d: %d room rugs, want one per room (review 9)", i, mk.Rugs)
		}
	}
	if !m.Mocks[2].CartPool {
		t.Errorf("night mock: the cleaning cart has no light pool (review 6)")
	}
}
