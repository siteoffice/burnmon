package stationatlas

// Night run NR, turn NR.18 (step P.1 for the station place, brief 5.3 of the run file
// 2026-12-06_night_run_nr_four_places.md): place_station.py writes three mock pictures of the station and a
// manifest of what it drew, station_mock_manifest.json. No Python runs here. The manifest is read as data
// and the scripts as source.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type stDesk struct {
	Plate     string `json:"plate"`
	State     string `json:"state"`
	Agent     bool   `json:"agent"`
	Mark      string `json:"mark"`
	Screens   string `json:"screens"`
	Helmet    bool   `json:"helmet_on_seat"`
	ScreenOff bool   `json:"screens_off"`
	Floating  bool   `json:"floating"`
	Pouch     bool   `json:"pouch"`
	Bag       bool   `json:"sleeping_bag"`
	Jumpsuit  bool   `json:"jumpsuit"`
}

type stRoom struct {
	Name      string   `json:"name"`
	Size      string   `json:"size"`
	Board     string   `json:"board"`
	Desks     []stDesk `json:"desks"`
	Wall      []string `json:"wall_things"`
	DemoLine  bool     `json:"demo_line"`
	HatchGap  bool     `json:"hatch_gap"`
	HatchLeaf string   `json:"hatch_leaf"`
	Mat       bool     `json:"mat"`
	Rounded   bool     `json:"rounded_bulkheads"`
	Window    bool     `json:"window_to_stars"`
	Tower     bool     `json:"hydroponics_tower"`
}

type stLandmark struct {
	Name   string `json:"name"`
	Placed bool   `json:"placed"`
	Main   bool   `json:"main"`
}

type stMock struct {
	W, H      int
	File      string       `json:"file"`
	Scale     int          `json:"scale"`
	WorkerPx  int          `json:"worker_px"`
	Rooms     []stRoom     `json:"rooms"`
	Landmarks []stLandmark `json:"landmarks"`
	Signs     []string     `json:"signs"`
	Images    int          `json:"images"`
	WallTiles int          `json:"wall_tiles"`
	RoomTiles int          `json:"room_tiles"`
	PlantTile int          `json:"plant_tiles"`
	TextSizes []string     `json:"text_classes"`
	NoFar     bool         `json:"nofar"`
	NoFarLine string       `json:"nofar_line"`
	Mover     string       `json:"mover"`
	TopEdge   string       `json:"top_edge"`
	Outside   string       `json:"outside"`
	Planet    bool         `json:"planet"`
	Gate      struct {
		State string `json:"state"`
		Sign  string `json:"sign"`
		Shape string `json:"shape"`
	} `json:"gate"`
	GateTiles  int      `json:"gate_tiles"`
	Mat        bool     `json:"gate_mat"`
	GroundFree float64  `json:"ground_free"`
	Night      bool     `json:"night"`
	Portholes  int      `json:"portholes"`
	Grating    int      `json:"grating_tiles"`
	Clusters   int      `json:"clusters"`
	ArmOutside bool     `json:"arm_outside_hull"`
	ClockHands int      `json:"clock_hands"`
	CityLights bool     `json:"city_lights"`
	Glow       int      `json:"lit_screens"`
	PortGlow   int      `json:"porthole_glow"`
	Dark       string   `json:"night_light"`
	Floor      int      `json:"floor_things"`
	Hull       []string `json:"hull_parts"`
	SockH      int      `json:"sock_h"`
	DroneW     int      `json:"drone_w"`
	CrackOn    string   `json:"crack_on"`
	ZoneLine   bool     `json:"zone_outline"`
	Repeats    int      `json:"repeated_sprites"`
	ArmMargin  int      `json:"arm_top_margin_px"`
	ArmW       int      `json:"arm_w"`
	FloatGap   int      `json:"float_gap_px"`
	ModLight   bool     `json:"module_night_light"`
	RingSpokes int      `json:"ring_spokes"`
	Core       string   `json:"reactor_core"`
}

type stManifest struct {
	Tile   int      `json:"tile"`
	Source string   `json:"source"`
	Mocks  []stMock `json:"mocks"`
}

func loadStation(t *testing.T) stManifest {
	t.Helper()
	b, err := os.ReadFile("station_mock_manifest.json")
	if err != nil {
		t.Fatalf("station_mock_manifest.json: %v (run python -B place_station.py in this folder)", err)
	}
	var m stManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	return m
}

func TestStationMockSizes(t *testing.T) {
	m := loadStation(t)
	if m.Tile != 16 {
		t.Fatalf("tile = %d, want 16", m.Tile)
	}
	if len(m.Mocks) != 3 {
		t.Fatalf("mocks = %d, want 3 (two day, one night)", len(m.Mocks))
	}
	want := [][3]interface{}{{1920, 1080, "2026-12-06_station-place_mock_1920.png"},
		{3440, 1392, "2026-12-06_station-place_mock_3440.png"}, {3440, 1392, "2026-12-06_station-place_mock_3440_night.png"}}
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

func TestStationMockCast(t *testing.T) {
	m := loadStation(t)
	for i, mk := range m.Mocks {
		if len(mk.Rooms) != 3 {
			t.Fatalf("mock %d: %d rooms, want 3", i, len(mk.Rooms))
		}
		desks, empty := 0, 0
		states, marks := map[string]bool{}, map[string]bool{}
		for _, r := range mk.Rooms {
			if !strings.Contains(r.Board, "desks") {
				t.Errorf("mock %d module %s: name board %q has no counts", i, r.Name, r.Board)
			}
			if !r.DemoLine || !r.Rounded || !r.Window || !r.Tower {
				t.Errorf("mock %d module %s: demo line %v rounded %v window %v tower %v", i, r.Name, r.DemoLine, r.Rounded, r.Window, r.Tower)
			}
			if !r.HatchGap || r.HatchLeaf != "standing" || !r.Mat {
				t.Errorf("mock %d module %s: hatch gap %v leaf %q mat %v", i, r.Name, r.HatchGap, r.HatchLeaf, r.Mat)
			}
			need := map[string]bool{"window": false, "control panels": false, "hydroponics rack": false, "wall clock": false}
			for _, w := range r.Wall {
				need[w] = true
			}
			for k, v := range need {
				if !v {
					t.Errorf("mock %d module %s: no %s on the back wall", i, r.Name, k)
				}
			}
			if r.Size == "R4" {
				has := false
				for _, w := range r.Wall {
					if w == "lockers" {
						has = true
					}
				}
				if !has {
					t.Errorf("mock %d module %s: no lockers", i, r.Name)
				}
			}
			for _, d := range r.Desks {
				desks++
				states[d.State] = true
				if d.Mark != "" {
					marks[d.Mark] = true
				}
				if d.Agent && !d.Jumpsuit {
					t.Errorf("mock %d module %s: crew without a jumpsuit", i, r.Name)
				}
				if d.State == "idle" && d.Agent && !d.Floating && !d.Bag {
					t.Errorf("mock %d module %s: idle crew neither floating nor in a bag", i, r.Name)
				}
				if d.State == "idle" && d.Mark == "zzz" && !d.Bag {
					t.Errorf("mock %d module %s: zzz without a sleeping bag on the wall", i, r.Name)
				}
				if !d.Agent {
					empty++
					if !d.ScreenOff || !d.Helmet {
						t.Errorf("mock %d module %s: empty console screens off %v helmet %v", i, r.Name, d.ScreenOff, d.Helmet)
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
		for _, k := range []string{"bubble", "tick", "pouch2", "zzz"} {
			if !marks[k] {
				t.Errorf("mock %d: no mark %q", i, k)
			}
		}
		if !mk.NoFar || mk.NoFarLine == "" {
			t.Errorf("mock %d: No.Far with a line is not on the picture", i)
		}
	}
}

func TestStationMockLandmarks(t *testing.T) {
	m := loadStation(t)
	need := []string{"robot arm", "gravity ring", "reactor", "cargo boxes", "escape pod", "dish antenna", "glass dome",
		"coffee machine", "legacy bin", "hull crack", "docking board", "window drone", "second airlock"}
	for i, mk := range m.Mocks {
		got := map[string]stLandmark{}
		for _, l := range mk.Landmarks {
			got[l.Name] = l
		}
		for _, n := range need {
			l, ok := got[n]
			if !ok || !l.Placed {
				t.Errorf("mock %d: landmark %q missing or dropped", i, n)
			}
		}
		if !got["robot arm"].Main {
			t.Errorf("mock %d: the robot arm is not the main landmark", i)
		}
		if !mk.ArmOutside {
			t.Errorf("mock %d: the robot arm is not outside the hull", i)
		}
	}
}

func TestStationMockJokes(t *testing.T) {
	m := loadStation(t)
	signs := []string{"ARCHIVE", "out of order", "legacy", "technical debt", "days since the last", "force push: 0",
		"do not open", "(again)"}
	for i, mk := range m.Mocks {
		have := strings.Join(mk.Signs, "|")
		for _, s := range signs {
			if !strings.Contains(have, s) {
				t.Errorf("mock %d: sign %q is not on the picture", i, s)
			}
		}
		if mk.Mover != "sock" {
			t.Errorf("mock %d: mover %q, want the lost sock", i, mk.Mover)
		}
		if mk.ClockHands != 2 {
			t.Errorf("mock %d: wall clock with %d hands, want 2 for two time zones", i, mk.ClockHands)
		}
	}
}

func TestStationMockScaleAndPlace(t *testing.T) {
	m := loadStation(t)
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
		if mk.PlantTile < 2 {
			t.Errorf("mock %d: no plant as tall as a worker", i)
		}
		if mk.Images > 300 {
			t.Errorf("mock %d: %d images over the budget of 300", i, mk.Images)
		}
		if len(mk.TextSizes) > 2 {
			t.Errorf("mock %d: %d text sizes, want 2 at most", i, len(mk.TextSizes))
		}
		if mk.TopEdge != "hull with portholes" || mk.Outside != "space" || !mk.Planet {
			t.Errorf("mock %d: top edge %q, outside %q, planet %v", i, mk.TopEdge, mk.Outside, mk.Planet)
		}
		if mk.Portholes < 8 {
			t.Errorf("mock %d: %d portholes, want 8 or more", i, mk.Portholes)
		}
		if mk.Gate.State != "open" || mk.Gate.Sign != "back in 5 min (since HH:MM)" || mk.Gate.Shape != "airlock" {
			t.Errorf("mock %d: gate %+v, want an open airlock with the shut sign text on record", i, mk.Gate)
		}
		if mk.GateTiles != 8 || !mk.Mat {
			t.Errorf("mock %d: gate %d tiles wide, mat %v", i, mk.GateTiles, mk.Mat)
		}
		if mk.GroundFree < 0.33 || mk.GroundFree > 0.50 {
			t.Errorf("mock %d: %.3f of the deck is free ground, want 0.33 to 0.50 (rule 7)", i, mk.GroundFree)
		}
		if mk.Grating < 20 || mk.Clusters < 3 {
			t.Errorf("mock %d: %d grating tiles and %d clusters, want 20 and 3 or more", i, mk.Grating, mk.Clusters)
		}
	}
}

func TestStationMockNight(t *testing.T) {
	m := loadStation(t)
	n := m.Mocks[2]
	if !n.Night || n.Dark != "blue" {
		t.Errorf("night mock: night %v light %q, want true and blue", n.Night, n.Dark)
	}
	if n.Glow < 1 || !n.CityLights || n.PortGlow < 8 {
		t.Errorf("night: screens lit %d city lights %v porthole glow %d", n.Glow, n.CityLights, n.PortGlow)
	}
	for _, d := range m.Mocks[:2] {
		if d.Night {
			t.Errorf("a day mock is marked night")
		}
	}
}

func TestStationScriptSource(t *testing.T) {
	files := []string{"place_station.py", "place_station_art.py", "place_station_bay.py", "place_station_more.py"}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		for i := 0; i < len(b); i++ {
			if b[i] > 126 || b[i] == 0 {
				t.Fatalf("%s has a non-ASCII or NUL byte at %d", f, i)
			}
		}
		if strings.Contains(s, "\r") {
			t.Errorf("%s has CR bytes", f)
		}
		if strings.Contains(s, "http") {
			t.Errorf("%s names a web address", f)
		}
	}
	b, _ := os.ReadFile("place_station.py")
	for _, need := range []string{"import place_lib", "station_mock_manifest.json", "2026-12-06_station-place_mock_", "1920", "3440"} {
		if !strings.Contains(string(b), need) {
			t.Errorf("place_station.py does not mention %q", need)
		}
	}
}

// NR.20 (step P.3): the repairs by the review of NR.19. The manifest records what the mock drew.
func TestStationMockRepairs(t *testing.T) {
	m := loadStation(t)
	for i, mk := range m.Mocks {
		if mk.SockH < 12 {
			t.Errorf("mock %d: sock %d px high, want 12 or more", i, mk.SockH)
		}
		if mk.DroneW < 40 {
			t.Errorf("mock %d: drone %d px wide, want 40 or more", i, mk.DroneW)
		}
		if mk.CrackOn != "hull" {
			t.Errorf("mock %d: the crack is on %q, want the hull", i, mk.CrackOn)
		}
		if mk.ZoneLine {
			t.Errorf("mock %d: groups still sit in thin outline boxes", i)
		}
		if mk.Repeats != 0 {
			t.Errorf("mock %d: %d sprites repeat in the same bay, want 0", i, mk.Repeats)
		}
		if mk.ArmMargin < 8 || mk.ArmW < 12 {
			t.Errorf("mock %d: arm %d tiles wide, %d px of margin above, want 12 and 8", i, mk.ArmW, mk.ArmMargin)
		}
		if mk.FloatGap < 4 {
			t.Errorf("mock %d: floating crew %d px above the seat, want 4 or more", i, mk.FloatGap)
		}
		if mk.RingSpokes < 6 || mk.Core != "cylinder" {
			t.Errorf("mock %d: ring spokes %d, reactor core %q", i, mk.RingSpokes, mk.Core)
		}
	}
	if !m.Mocks[2].ModLight {
		t.Errorf("night mock: the modules carry no light of their own")
	}
}
