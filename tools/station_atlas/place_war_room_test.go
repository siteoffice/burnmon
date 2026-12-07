package stationatlas

// Night run NR, turn NR.13 (step P.1 for the war room, brief 5.2 of the run file
// 2026-12-06_night_run_nr_four_places.md): place_war_room.py writes three mock pictures of the war room and a
// manifest of what it drew, war_room_mock_manifest.json. No Python runs here. The manifest is read as data
// and the scripts as source.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type wrDesk struct {
	Plate     string `json:"plate"`
	State     string `json:"state"`
	Agent     bool   `json:"agent"`
	Mark      string `json:"mark"`
	HeadsetCh bool   `json:"headset_on_chair"`
	ScreenOff bool   `json:"screens_off"`
	ChairPush bool   `json:"chair_pushed"`
	Headset   bool   `json:"headset"`
	Beacon    string `json:"beacon"`
	Feet      bool   `json:"feet_on_desk"`
	Two       bool   `json:"two_screens"`
	Switches  bool   `json:"switches"`
}

type wrRoom struct {
	Name     string   `json:"name"`
	Size     string   `json:"size"`
	Board    string   `json:"board"`
	Desks    []wrDesk `json:"desks"`
	Wall     []string `json:"wall_things"`
	DemoLine bool     `json:"demo_line"`
	DoorGap  bool     `json:"door_gap"`
	DoorLeaf string   `json:"door_leaf"`
	Mat      bool     `json:"mat"`
	LowPart  bool     `json:"low_partitions"`
	Fern     bool     `json:"fern_morale"`
}

type wrLandmark struct {
	Name   string `json:"name"`
	Placed bool   `json:"placed"`
	Main   bool   `json:"main"`
}

type wrMock struct {
	W, H      int
	File      string       `json:"file"`
	Scale     int          `json:"scale"`
	WorkerPx  int          `json:"worker_px"`
	Rooms     []wrRoom     `json:"rooms"`
	Landmarks []wrLandmark `json:"landmarks"`
	Signs     []string     `json:"signs"`
	Images    int          `json:"images"`
	WallTiles int          `json:"wall_tiles"`
	RoomTiles int          `json:"room_tiles"`
	PlantTile int          `json:"plant_tiles"`
	TextSizes []string     `json:"text_classes"`
	NoFar     bool         `json:"nofar"`
	Clipboard bool         `json:"nofar_clipboard"`
	Mover     string       `json:"mover"`
	TopEdge   string       `json:"top_edge"`
	Gate      struct {
		State string `json:"state"`
		Sign  string `json:"sign"`
		Shape string `json:"shape"`
	} `json:"gate"`
	GroundFree float64  `json:"ground_free"`
	Night      bool     `json:"night"`
	DeskLamps  int      `json:"desk_lamps"`
	ScreensLit int      `json:"screens_lit"`
	Clocks     []string `json:"clocks"`
	ProdWrong  bool     `json:"prod_clock_wrong"`
	Emergency  string   `json:"emergency_light"`
	RedPools   int      `json:"red_pools"`
	MapGlow    bool     `json:"map_glow"`
	Pizza      int      `json:"pizza_boxes"`
	PizzaMax   int      `json:"pizza_max"`
	FloorThing int      `json:"floor_things"`
	Trays      int      `json:"cable_trays"`
	LaneLines  bool     `json:"lane_lines"`
	GateTiles  int      `json:"gate_tiles"`
	MapTiles   [2]int   `json:"map_tiles"`
	HazardMat  bool     `json:"hazard_mat"`
	// NR.15 (step P.3): the fields of the repairs of the review of NR.14
	MapDx       int      `json:"map_centre_dx"`
	MoverPx     [2]int   `json:"mover_px"`
	MoverClear  bool     `json:"mover_clear"`
	WallPanels  []string `json:"wall_panels"`
	WallCut     bool     `json:"wall_panel_cut"`
	Clusters    int      `json:"clusters"`
	EmgLamps    int      `json:"emergency_lamps"`
	PlantsGreen bool     `json:"plants_green"`
	WallSpill   bool     `json:"wall_spill"`
	Columns     int      `json:"columns"`
}

// wrNR15 holds what the NR.15 fields add to a desk and a bay.
type wrDeskNR15 struct {
	Screens   string `json:"screens"`
	HeadsetPx int    `json:"headset_px"`
	FeetEdge  bool   `json:"boots_on_edge"`
}

type wrManifest struct {
	Tile   int      `json:"tile"`
	Source string   `json:"source"`
	Mocks  []wrMock `json:"mocks"`
}

func loadWarRoom(t *testing.T) wrManifest {
	t.Helper()
	b, err := os.ReadFile("war_room_mock_manifest.json")
	if err != nil {
		t.Fatalf("war_room_mock_manifest.json: %v (run python -B place_war_room.py in this folder)", err)
	}
	var m wrManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	return m
}

func TestWarRoomMockSizes(t *testing.T) {
	m := loadWarRoom(t)
	if m.Tile != 16 {
		t.Fatalf("tile = %d, want 16", m.Tile)
	}
	if len(m.Mocks) != 3 {
		t.Fatalf("mocks = %d, want 3 (two day, one night)", len(m.Mocks))
	}
	want := [][3]interface{}{{1920, 1080, "2026-12-06_war-room_mock_1920.png"},
		{3440, 1392, "2026-12-06_war-room_mock_3440.png"}, {3440, 1392, "2026-12-06_war-room_mock_3440_night.png"}}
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

func TestWarRoomMockCast(t *testing.T) {
	m := loadWarRoom(t)
	for i, mk := range m.Mocks {
		if len(mk.Rooms) != 3 {
			t.Fatalf("mock %d: %d rooms, want 3", i, len(mk.Rooms))
		}
		desks, empty := 0, 0
		states, marks := map[string]bool{}, map[string]bool{}
		beacons := map[string]bool{}
		for _, r := range mk.Rooms {
			if !strings.Contains(r.Board, "desks") {
				t.Errorf("mock %d bay %s: name board %q has no counts", i, r.Name, r.Board)
			}
			if !r.DemoLine || !r.LowPart || !r.Fern {
				t.Errorf("mock %d bay %s: demo line %v low partitions %v fern %v", i, r.Name, r.DemoLine, r.LowPart, r.Fern)
			}
			if !r.DoorGap || r.DoorLeaf != "standing" || !r.Mat {
				t.Errorf("mock %d bay %s: door gap %v leaf %q mat %v", i, r.Name, r.DoorGap, r.DoorLeaf, r.Mat)
			}
			need := map[string]bool{"status board": false, "red telephone": false, "headsets": false, "paper map": false}
			for _, w := range r.Wall {
				need[w] = true
			}
			for k, v := range need {
				if !v {
					t.Errorf("mock %d bay %s: no %s on the back wall", i, r.Name, k)
				}
			}
			if r.Size == "R4" {
				has := false
				for _, w := range r.Wall {
					if w == "key cabinet" {
						has = true
					}
				}
				if !has {
					t.Errorf("mock %d bay %s: no key cabinet", i, r.Name)
				}
			}
			for _, d := range r.Desks {
				desks++
				states[d.State] = true
				beacons[d.Beacon] = true
				if d.Mark != "" {
					marks[d.Mark] = true
				}
				if !d.Two || !d.Switches {
					t.Errorf("mock %d bay %s: console without two screens or switches", i, r.Name)
				}
				if d.Agent && !d.Headset {
					t.Errorf("mock %d bay %s: operator without a headset", i, r.Name)
				}
				if d.State == "idle" && !d.Feet {
					t.Errorf("mock %d bay %s: idle operator without feet on the desk", i, r.Name)
				}
				if !d.Agent {
					empty++
					if !d.ScreenOff || !d.ChairPush || !d.HeadsetCh || d.Beacon != "off" {
						t.Errorf("mock %d bay %s: empty console screens off %v chair pushed %v headset %v beacon %q", i, r.Name, d.ScreenOff, d.ChairPush, d.HeadsetCh, d.Beacon)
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
			if !beacons[s] {
				t.Errorf("mock %d: no beacon in colour of state %q", i, s)
			}
		}
		for _, k := range []string{"bubble", "tick", "mug2", "zzz"} {
			if !marks[k] {
				t.Errorf("mock %d: no mark %q", i, k)
			}
		}
		if !mk.NoFar || !mk.Clipboard {
			t.Errorf("mock %d: No.Far with a clipboard is not on the picture", i)
		}
	}
}

func TestWarRoomMockLandmarks(t *testing.T) {
	m := loadWarRoom(t)
	need := []string{"map table", "radar dish", "siren lamp", "coffee urn", "shredder", "incident board", "red button",
		"server rack", "blast door", "bunk", "pizza boxes", "pneumatic tube", "exit sign"}
	if len(need) < 9 {
		t.Fatal("the brief wants a main landmark and eight to twelve more")
	}
	for i, mk := range m.Mocks {
		got := map[string]wrLandmark{}
		for _, l := range mk.Landmarks {
			got[l.Name] = l
		}
		for _, n := range need {
			l, ok := got[n]
			if !ok || !l.Placed {
				t.Errorf("mock %d: landmark %q missing or dropped", i, n)
			}
		}
		if !got["map table"].Main {
			t.Errorf("mock %d: the map table is not the main landmark", i)
		}
		if mk.MapTiles != [2]int{8, 5} {
			t.Errorf("mock %d: map table %v tiles, want 8 by 5", i, mk.MapTiles)
		}
		if mk.Pizza < 1 || mk.Pizza > mk.PizzaMax || mk.PizzaMax != 5 {
			t.Errorf("mock %d: pizza boxes %d of %d, want a stack of one to five", i, mk.Pizza, mk.PizzaMax)
		}
	}
}

func TestWarRoomMockJokes(t *testing.T) {
	m := loadWarRoom(t)
	signs := []string{"break glass", "rollback", "fuel", "postmortems", "days since the last", "incident: 0", "do not",
		"prod", "on call", "escalations", "morale", "UTC", "local"}
	for i, mk := range m.Mocks {
		have := strings.Join(mk.Signs, "|")
		for _, s := range signs {
			if !strings.Contains(have, s) {
				t.Errorf("mock %d: sign %q is not on the picture", i, s)
			}
		}
		if mk.Mover != "mouse" {
			t.Errorf("mock %d: mover %q, want the bunker mouse", i, mk.Mover)
		}
		if !mk.ProdWrong || len(mk.Clocks) != 3 || mk.Clocks[2] != "prod" {
			t.Errorf("mock %d: clocks %v, prod wrong %v", i, mk.Clocks, mk.ProdWrong)
		}
	}
}

func TestWarRoomMockScaleAndPlace(t *testing.T) {
	m := loadWarRoom(t)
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
		if mk.TopEdge != "wall of screens" {
			t.Errorf("mock %d: top edge %q, want wall of screens", i, mk.TopEdge)
		}
		if mk.Gate.State != "open" || mk.Gate.Sign != "back in 5 min (since HH:MM)" || mk.Gate.Shape != "round vault door" {
			t.Errorf("mock %d: gate %+v, want an open round vault door with the shut sign text on record", i, mk.Gate)
		}
		if mk.GateTiles != 8 || !mk.HazardMat || !mk.LaneLines {
			t.Errorf("mock %d: gate %d tiles wide, hazard mat %v, lane lines %v", i, mk.GateTiles, mk.HazardMat, mk.LaneLines)
		}
		if mk.GroundFree < 0.33 {
			t.Errorf("mock %d: %.2f of the view is free ground, want a third or more (rule 7)", i, mk.GroundFree)
		}
		if mk.FloorThing < 6 || mk.Trays < 10 {
			t.Errorf("mock %d: %d floor things and %d cable tray tiles, want 6 and 10 or more", i, mk.FloorThing, mk.Trays)
		}
	}
}

func TestWarRoomMockNight(t *testing.T) {
	m := loadWarRoom(t)
	n := m.Mocks[2]
	if !n.Night || n.Emergency != "red" {
		t.Errorf("night mock: night %v emergency light %q, want true and red", n.Night, n.Emergency)
	}
	if n.DeskLamps < 8 || n.ScreensLit < 1 || !n.MapGlow || n.RedPools < 2 {
		t.Errorf("night: lamps %d screens lit %d map glow %v red pools %d", n.DeskLamps, n.ScreensLit, n.MapGlow, n.RedPools)
	}
	for _, d := range m.Mocks[:2] {
		if d.Night {
			t.Errorf("a day mock is marked night")
		}
	}
}

// The repairs of the review of NR.14 (step P.3). Each test names the finding of
// 2026-12-06_war-room_mock_review.md it holds.
func TestWarRoomRepairsByReview(t *testing.T) {
	m := loadWarRoom(t)
	var raw struct {
		Mocks []struct {
			Rooms []struct {
				Variant string       `json:"variant"`
				Desks   []wrDeskNR15 `json:"desks"`
			} `json:"rooms"`
		} `json:"mocks"`
	}
	b, _ := os.ReadFile("war_room_mock_manifest.json")
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	for i, mk := range m.Mocks {
		// 1: the floor is grouped into places, not stamps (a third to under half bare)
		if mk.Clusters < 3 {
			t.Errorf("mock %d: %d landmark clusters, want 3 or more (finding 1)", i, mk.Clusters)
		}
		if mk.GroundFree < 0.33 || mk.GroundFree > 0.46 {
			t.Errorf("mock %d: free ground %.3f, want 0.33 to 0.46 (rule 7 and finding 1)", i, mk.GroundFree)
		}
		if mk.Columns != 0 {
			t.Errorf("mock %d: %d lone columns, want none (smaller findings)", i, mk.Columns)
		}
		// 2: the map table is in the middle and glows by day too
		if mk.MapDx < -3 || mk.MapDx > 3 || !mk.MapGlow {
			t.Errorf("mock %d: map table %d tiles off the centre, glow %v (finding 2)", i, mk.MapDx, mk.MapGlow)
		}
		// 3: the mover is at least half a tile and clear of the bucket
		if mk.MoverPx[0] < 14 || mk.MoverPx[1] < 8 || !mk.MoverClear {
			t.Errorf("mock %d: mouse %v px, clear %v (finding 3)", i, mk.MoverPx, mk.MoverClear)
		}
		// 8: a varied screen wall, whole panels only
		kinds := map[string]bool{}
		for _, p := range mk.WallPanels {
			kinds[p] = true
		}
		if len(kinds) < 5 || mk.WallCut {
			t.Errorf("mock %d: %d panel kinds, cut %v (finding 8)", i, len(kinds), mk.WallCut)
		}
		// 6, 7: screens of every state, headset on the empty chair, boots on the console edge
		got := map[string]string{}
		for _, r := range raw.Mocks[i].Rooms {
			for _, d := range r.Desks {
				got[d.Screens] = "x"
			}
		}
		for _, s := range []string{"lit", "red", "blue", "dim", "off"} {
			if _, ok := got[s]; !ok {
				t.Errorf("mock %d: no desk with screens %q (finding 6)", i, s)
			}
		}
		for ri, r := range raw.Mocks[i].Rooms {
			for di, d := range r.Desks {
				dk := m.Mocks[i].Rooms[ri].Desks[di]
				want := map[string]string{"working": "lit", "needs you": "red", "done": "blue", "idle": "dim"}[dk.State]
				if !dk.Agent {
					want = "off"
				}
				if d.Screens != want {
					t.Errorf("mock %d bay %d desk %d: screens %q, want %q", i, ri, di, d.Screens, want)
				}
				if !dk.Agent && d.HeadsetPx < 12 {
					t.Errorf("mock %d: headset on the empty chair %d px wide, want 12 or more (finding 6)", i, d.HeadsetPx)
				}
				if dk.State == "idle" && !d.FeetEdge {
					t.Errorf("mock %d: idle boots are not on the console edge (finding 7)", i)
				}
			}
		}
		// 9: each bay carries one thing of its own
		seen := map[string]bool{}
		for _, r := range raw.Mocks[i].Rooms {
			seen[r.Variant] = true
		}
		if len(seen) != 3 || seen[""] {
			t.Errorf("mock %d: bay variants %v, want three different (finding 9)", i, seen)
		}
	}
	// 10: night has a lamp over every red pool, green plants and the light of the screen wall
	n := m.Mocks[2]
	if n.EmgLamps != n.RedPools || n.RedPools < 2 || !n.PlantsGreen || !n.WallSpill {
		t.Errorf("night: lamps %d pools %d plants green %v wall spill %v (finding 10)", n.EmgLamps, n.RedPools, n.PlantsGreen, n.WallSpill)
	}
}

func TestWarRoomScriptSource(t *testing.T) {
	files := []string{"place_war_room.py", "place_war_room_art.py", "place_war_room_bay.py", "place_war_room_lm.py"}
	for _, f := range files {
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
	b, _ := os.ReadFile("place_war_room.py")
	for _, need := range []string{"import place_lib", "war_room_mock_manifest.json", "2026-12-06_war-room_mock_", "1920", "3440"} {
		if !strings.Contains(string(b), need) {
			t.Errorf("place_war_room.py does not mention %q", need)
		}
	}
}
