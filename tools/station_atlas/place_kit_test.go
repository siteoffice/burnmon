package stationatlas

// Run SE, turn SE.4 (E3, the kit of parts): place_kit.py writes the parts the place engine draws, at
// the scales 1 to 6, into herdr-app\scenes\site-place, and place.json that names them. No Python runs
// here. The tests read place.json and the folder as data: every PNG named exists, every PNG in the
// folder is named, each part has the size its 1x size times its scale, ground pieces stay under 1024
// px, and the file carries what the engine needs (cabin slots and door, landmark rules, lines, gags).

import (
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const kitDir = "../../herdr-app/scenes/site-place"

type kitPart struct {
	File string `json:"file"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}

type kitRoom struct {
	Desks   int      `json:"desks"`
	W       int      `json:"w"`
	H       int      `json:"h"`
	Wall    int      `json:"wall"`
	Slots   [][2]int `json:"slots"`
	DoorX   int      `json:"door_x"`
	Board   []int    `json:"board"`
	Picture struct {
		Day   string `json:"day"`
		Night string `json:"night"`
	} `json:"picture"`
}

type kitLandmark struct {
	Name  string `json:"name"`
	Part  string `json:"part"`
	Tiles [2]int `json:"tiles"`
	Rule  string `json:"rule"`
}

type kitPlace struct {
	Schema    int                `json:"schema"`
	Kind      string             `json:"kind"`
	Tile      int                `json:"tile"`
	Scales    []int              `json:"scales"`
	Preview   string             `json:"preview"`
	Images    []string           `json:"images"`
	Parts     map[string]kitPart `json:"parts"`
	Rooms     []kitRoom          `json:"rooms"`
	Landmarks []kitLandmark      `json:"landmarks"`
	Lines     []string           `json:"lines"`
	Gags      map[string]string  `json:"gags"`
}

func loadKit(t *testing.T) kitPlace {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(kitDir, "place.json"))
	if err != nil {
		t.Fatalf("place.json: %v (run python place_kit.py in this folder)", err)
	}
	var k kitPlace
	if err := json.Unmarshal(b, &k); err != nil {
		t.Fatalf("place.json: %v", err)
	}
	return k
}

func pngSize(t *testing.T, name string) (int, int) {
	t.Helper()
	f, err := os.Open(filepath.Join(kitDir, name))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer f.Close()
	c, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return c.Width, c.Height
}

func TestKitNamesEveryPNG(t *testing.T) {
	k := loadKit(t)
	if k.Kind != "place" || k.Tile != 16 {
		t.Fatalf("kind %q tile %d, want place and 16", k.Kind, k.Tile)
	}
	named := map[string]bool{}
	for _, n := range k.Images {
		named[n] = true
		if _, err := os.Stat(filepath.Join(kitDir, n)); err != nil {
			t.Errorf("place.json names %s, which is not in the folder", n)
		}
	}
	if !named[k.Preview] {
		t.Errorf("preview %q is not in images", k.Preview)
	}
	ents, err := os.ReadDir(kitDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".png") && !named[e.Name()] {
			t.Errorf("%s is in the folder and not named in place.json", e.Name())
		}
	}
}

func TestKitScalesAndSizes(t *testing.T) {
	k := loadKit(t)
	want := []int{1, 2, 3, 4, 5, 6}
	if len(k.Scales) != 6 {
		t.Fatalf("scales %v, want 1 to 6", k.Scales)
	}
	for i, s := range want {
		if k.Scales[i] != s {
			t.Fatalf("scales %v, want 1 to 6", k.Scales)
		}
	}
	for key, p := range k.Parts {
		if !strings.Contains(p.File, "{s}") {
			t.Errorf("part %s: file %q has no {s}", key, p.File)
			continue
		}
		for _, s := range k.Scales {
			name := strings.Replace(p.File, "{s}", string(rune('0'+s)), 1)
			w, h := pngSize(t, name)
			if w != p.W*s || h != p.H*s {
				t.Errorf("%s is %dx%d, want %dx%d", name, w, h, p.W*s, p.H*s)
			}
			if strings.HasPrefix(key, "ground") && (w > 1024 || h > 1024) {
				t.Errorf("%s is %dx%d, ground pieces stay at 1024 px or less", name, w, h)
			}
		}
	}
	// every part file is in images
	named := map[string]bool{}
	for _, n := range k.Images {
		named[n] = true
	}
	for key, p := range k.Parts {
		for _, s := range k.Scales {
			name := strings.Replace(p.File, "{s}", string(rune('0'+s)), 1)
			if !named[name] {
				t.Errorf("part %s: %s not in images", key, name)
			}
		}
	}
}

func TestKitParts(t *testing.T) {
	k := loadKit(t)
	need := []string{"ground", "ground_night", "plank_h", "plank_v", "fence_h", "fence_v",
		"cabin_C2", "cabin_C4", "cabin_C2_night", "cabin_C4_night", "desk", "monitor_off", "monitor_0",
		"monitor_1", "chair", "chair_empty", "gate_open", "gate_shut", "pool", "glow_door", "mark_bubble", "mark_tick", "mark_mug2", "mark_zzz",
		"nofar_0", "nofar_1", "worker_L0_sit_0", "worker_L7_mug", "worker_L3_wave_1", "worker_L5_done",
		"plant", "cabinet", "pole_off", "pole_on", "generator_smoke", "crane_12_0",
		"crane_12_2", "crane_8_1", "mixer_0", "mixer_1", "prop_cones", "prop_barrel", "pigeon_0", "pigeon_1"}
	for _, n := range need {
		if _, ok := k.Parts[n]; !ok {
			t.Errorf("part %q missing", n)
		}
	}
	// NR.02 (F1, F2, F3): the loose rack, the loose printer and the hat on the monitor are gone
	for _, n := range []string{"printer", "rack", "hat_item"} {
		if _, ok := k.Parts[n]; ok {
			t.Errorf("part %q must not be in the kit any more", n)
		}
	}
	// the figure is 22 px at 1x, the plant is taller than the figure
	if p := k.Parts["plant"]; p.H <= 22 {
		t.Errorf("plant is %d px high at 1x, want more than the 22 px figure", p.H)
	}
}

func TestKitCabinsAndRules(t *testing.T) {
	k := loadKit(t)
	if len(k.Rooms) != 2 {
		t.Fatalf("%d rooms, want 2 (one of two desks, one of four)", len(k.Rooms))
	}
	for i, size := range []string{"C2", "C4"} {
		c := k.Rooms[i]
		if c.H != 9 || c.Wall != 3 {
			t.Errorf("%s: %d tiles high with a %d tile wall, want 9 and 3", size, c.H, c.Wall)
		}
		pairs := map[string]int{"C2": 2, "C4": 4}[size]
		if len(c.Slots) != pairs || c.Desks != pairs {
			t.Errorf("%s: %d desk slots for %d desks, want %d", size, len(c.Slots), c.Desks, pairs)
		}
		for _, s := range c.Slots {
			if s[0] < 16 || s[0]+48 > c.W*16-16+2 {
				t.Errorf("%s: slot %v outside the floor", size, s)
			}
		}
		if c.DoorX <= 0 || len(c.Board) != 4 {
			t.Errorf("%s: door %d, board %v", size, c.DoorX, c.Board)
		}
		if p := k.Parts[c.Picture.Day]; p.W != c.W*16 || p.H != c.H*16 {
			t.Errorf("%s: part %dx%d does not match %d x %d tiles", size, p.W, p.H, c.W, c.H)
		}
		if p := k.Parts[c.Picture.Night]; p.W != c.W*16 || p.H != c.H*16 {
			t.Errorf("%s night: part %dx%d does not match %d x %d tiles", size, p.W, p.H, c.W, c.H)
		}
	}
	got := map[string]bool{}
	for _, l := range k.Landmarks {
		got[l.Name] = true
		if _, ok := k.Parts[l.Part]; !ok {
			t.Errorf("landmark %s names part %q, which does not exist", l.Name, l.Part)
		}
		if l.Rule == "" || l.Tiles[0] < 1 || l.Tiles[1] < 1 {
			t.Errorf("landmark %s: rule %q tiles %v", l.Name, l.Rule, l.Tiles)
		}
	}
	for _, n := range []string{"crane", "generator", "container", "mixer", "toilet", "skip", "hole", "picnic",
		"excavator", "pallets", "puddle", "crate", "gate_board"} {
		if !got[n] {
			t.Errorf("landmark %s has no rule", n)
		}
	}
	if len(k.Lines) < 4 {
		t.Errorf("%d No.Far lines, want 4 or more", len(k.Lines))
	}
	for _, g := range []string{"friday_crate", "shut_gate", "toilet", "skip", "hole", "gate_board", "burn_high", "night"} {
		if k.Gags[g] == "" {
			t.Errorf("gag %q missing", g)
		}
	}
}

func TestKitScriptSource(t *testing.T) {
	all := ""
	for _, name := range []string{"place_kit.py", "place_lib.py", "place_site.py"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		for i := 0; i < len(b); i++ {
			if b[i] > 126 {
				t.Fatalf("%s has a non-ASCII byte at %d", name, i)
			}
		}
		if strings.Contains(s, "\r") || strings.Contains(s, "http") {
			t.Errorf("%s has CR bytes or a web address", name)
		}
		all += s
	}
	for _, need := range []string{"place.json", "site-place", "NEAREST", "preview.png", "--check"} {
		if !strings.Contains(all, need) {
			t.Errorf("the place scripts do not mention %q", need)
		}
	}
}
