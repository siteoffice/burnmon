package station

// Chain A3, turn SC.2: the scene format, version 0, and the scene "station" (scene spec
// 2026-12-06, scope 1 to 3). No JavaScript runs here: the scene file is read as data and
// main.js as source. fitPropsModel mirrors fitProps of main.js, the way the floor plan model
// of the older tests mirrors planFloor; the source test below keeps the two names together.

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const sceneDir = "../../scenes/station"

type sceneProp struct {
	Sprite   string `json:"sprite"`
	W        int    `json:"w"`
	H        int    `json:"h"`
	Zone     string `json:"zone"`
	Dx       int    `json:"dx"`
	Dy       int    `json:"dy"`
	Priority int    `json:"priority"`
	Hover    string `json:"hover"`
}

type sceneFile struct {
	Schema  int    `json:"schema"`
	Name    string `json:"name"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	Licence string `json:"licence"`
	Credits []struct {
		Source  string `json:"source"`
		Licence string `json:"licence"`
	} `json:"credits"`
	Room struct {
		Floor    string `json:"floor"`
		Wall     string `json:"wall"`
		WallH    int    `json:"wall_h"`
		WallTile int    `json:"wall_tile_w"`
		Min      struct {
			W int `json:"w"`
			H int `json:"h"`
		} `json:"min"`
	} `json:"room"`
	Props []sceneProp `json:"props"`
	Desk  struct {
		W       int               `json:"w"`
		H       int               `json:"h"`
		Sprites map[string]string `json:"sprites"`
	} `json:"desk"`
	Figures []map[string]string `json:"figures"`
	Gags    []any               `json:"gags"`
	NoFar   struct {
		Frames []string `json:"frames"`
	} `json:"nofar"`
}

var sceneZones = map[string]bool{"wall": true, "corner_tl": true, "corner_tr": true, "corner_bl": true,
	"corner_br": true, "edge_left": true, "edge_right": true, "front": true}

func loadScene(t *testing.T) sceneFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(sceneDir, "scene.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s sceneFile
	if err := jsonInto(string(b), &s); err != nil {
		t.Fatalf("scene.json: %v", err)
	}
	return s
}

// scene_json_validates: the scene "station" holds every field of format version 0 that this
// scene uses, and its values are in range.
func TestSceneStationValidates(t *testing.T) {
	s := loadScene(t)
	if s.Schema != 0 || s.Name != "station" || s.Title == "" || s.Author == "" || s.Licence == "" {
		t.Errorf("header = %+v", s)
	}
	if len(s.Credits) == 0 {
		t.Error("credits[] is empty: every kit needs a source and a licence")
	}
	for _, c := range s.Credits {
		if c.Source == "" || c.Licence == "" {
			t.Errorf("credit row %+v lacks source or licence", c)
		}
	}
	if s.Room.Wall == "" || s.Room.WallH <= 0 || s.Room.WallTile <= 0 || s.Room.Min.W <= 0 || s.Room.Min.H <= 0 {
		t.Errorf("room = %+v", s.Room)
	}
	if s.Desk.W <= 0 || s.Desk.H <= 0 || s.Desk.Sprites["desk"] == "" || s.Desk.Sprites["empty"] == "" {
		t.Errorf("desk = %+v", s.Desk)
	}
	for _, k := range []string{"idle", "working", "working_2", "needs_you", "done", "bubble_needs_you", "glow"} {
		if s.Desk.Sprites[k] == "" {
			t.Errorf("desk.sprites lacks %q", k)
		}
	}
	if len(s.Figures) < 1 {
		t.Error("figures[] needs at least one figure set")
	}
	prio := map[int]bool{}
	for i, p := range s.Props {
		if p.Sprite == "" || p.W <= 0 || p.H <= 0 || p.Hover == "" {
			t.Errorf("prop %d = %+v", i, p)
		}
		if !sceneZones[p.Zone] {
			t.Errorf("prop %d zone %q is not a zone of the format (a prop never sits in the desk zone)", i, p.Zone)
		}
		if p.Priority < 1 || prio[p.Priority] {
			t.Errorf("prop %d priority %d is below 1 or used twice", i, p.Priority)
		}
		prio[p.Priority] = true
	}
}

// every_png_named: every PNG the scene names exists, and every PNG in the folder is named.
func TestSceneStationPNGsMatch(t *testing.T) {
	s := loadScene(t)
	// preview.png is the picture of the picker, the one file no field names.
	named := map[string]bool{s.Room.Wall: true, "preview.png": true}
	for _, f := range s.NoFar.Frames {
		named[f] = true
	}
	for _, p := range s.Props {
		named[p.Sprite] = true
	}
	for _, f := range s.Desk.Sprites {
		named[f] = true
	}
	for _, fig := range s.Figures {
		for _, f := range fig {
			named[f] = true
		}
	}
	for f := range named {
		if _, err := os.Stat(filepath.Join(sceneDir, f)); err != nil {
			t.Errorf("scene names %s, the file is missing: %v", f, err)
		}
	}
	entries, err := os.ReadDir(sceneDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") && !named[e.Name()] {
			t.Errorf("%s is in the scene folder and no field names it", e.Name())
		}
	}
}

func TestSceneStationASCII(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(sceneDir, "scene.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range b {
		if c > 127 || (c < 32 && c != '\n') {
			t.Fatalf("scene.json byte %d is %d: pure ASCII and LF only", i, c)
		}
	}
}

// fitPropsModel mirrors fitProps of main.js: wall props in priority order (1 stays longest),
// each kept only when it lies inside the wall and clear of a kept prop. Zones other than the
// wall are not placed here: they follow the room rule of renderRoom (showPlant).
func fitPropsModel(props []sceneProp, roomW int) []sceneProp {
	var wall []sceneProp
	for _, p := range props {
		if p.Zone == "wall" {
			wall = append(wall, p)
		}
	}
	sort.SliceStable(wall, func(i, j int) bool { return wall[i].Priority < wall[j].Priority })
	var kept []sceneProp
	for _, p := range wall {
		if p.Dx < 0 || p.Dx+p.W > roomW {
			continue
		}
		clear := true
		for _, k := range kept {
			if p.Dx < k.Dx+k.W && k.Dx < p.Dx+p.W {
				clear = false
			}
		}
		if clear {
			kept = append(kept, p)
		}
	}
	return kept
}

// A prop never leaves a gap in the wrong order: at 240, 400 and 800 px no wall prop crosses
// the room edge, none overlaps another, and a smaller room keeps the longest-staying props.
func TestFitPropsByPriority(t *testing.T) {
	s := loadScene(t)
	prev := -1
	for _, w := range []int{60, 120, 240, 400, 800} {
		kept := fitPropsModel(s.Props, w)
		for i, a := range kept {
			if a.Dx+a.W > w {
				t.Errorf("room %d px: %s at %d crosses the edge", w, a.Sprite, a.Dx)
			}
			for _, b := range kept[i+1:] {
				if a.Dx < b.Dx+b.W && b.Dx < a.Dx+a.W {
					t.Errorf("room %d px: two wall props overlap", w)
				}
			}
		}
		if len(kept) < prev {
			t.Errorf("room %d px keeps %d wall props, a narrower room kept %d", w, len(kept), prev)
		}
		prev = len(kept)
	}
	if got := fitPropsModel(s.Props, 70); len(got) == 0 || got[0].Priority != 1 {
		t.Errorf("the narrowest room keeps %+v, want priority 1 first", got)
	}
	if got := fitPropsModel(s.Props, 800); len(got) != 3 {
		t.Errorf("an 800 px room keeps %d wall props, want 3", len(got))
	}
}

// The room rule for corner and edge props stays the plant rule of R3 (F3): they draw only
// where the room is wide and holds few desks, so a prop never covers a desk.
func TestSceneLoaderInMainJS(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"function normScene(", "function fitProps(", "function figureIndex(",
		"async syncScene(", `const SCENE_SLOT = "znd.scene"`, "scenes/", "scene_unreadable"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	r := loadRules(t)
	if !strings.Contains(r.Words["scene_unreadable"], "{name}") {
		t.Errorf("rules.json words.scene_unreadable = %q, want a text with {name}", r.Words["scene_unreadable"])
	}
	if !strings.Contains(fnBody(t, src, "renderInspector(_cx) {"), "this.sceneNote") {
		t.Error("the inspector's source row does not show the scene note (rule 20)")
	}
	room := fnBody(t, src, "  renderRoom(")
	for _, need := range []string{"renderWall(", "showPlant", "wallH"} {
		if !strings.Contains(room, need) {
			t.Errorf("renderRoom lacks %q", need)
		}
	}
	if !strings.Contains(fnBody(t, src, "  renderWall("), "fitProps(") {
		t.Error("renderWall does not fit its props to the room (fitProps)")
	}
	// Run SE, E8: the second writeTextFile is the appearance key of settings.json (place_se6_test.go).
	if strings.Contains(src, "readFile(") || strings.Count(src, "writeTextFile(") != 2 {
		t.Error("the mod reads outside readTextFile or writes more than skin-current.json and the appearance key")
	}
}

// The figure of a desk comes from a stable hash of its terminal address, so an agent keeps
// its face. The model is the hash of figureIndex in main.js: h = h * 31 + code, 32 bit.
func figureIndexModel(address string, n int) int {
	var h uint32
	for _, c := range []byte(address) {
		h = h*31 + uint32(c)
	}
	return int(h % uint32(n))
}

func TestFigureHashStable(t *testing.T) {
	for _, a := range []string{"t1", "t7", "paa2c4f7", ""} {
		if figureIndexModel(a, 3) != figureIndexModel(a, 3) {
			t.Errorf("hash of %q is not stable", a)
		}
	}
	if figureIndexModel("t1", 3) == figureIndexModel("t2", 3) && figureIndexModel("t1", 3) == figureIndexModel("t3", 3) {
		t.Error("three neighbouring addresses all pick one figure")
	}
	src := fnBody(t, readFile(t, "main.js"), "function figureIndex(")
	if !strings.Contains(src, "* 31") || !strings.Contains(src, ">>> 0") {
		t.Error("figureIndex of main.js is not the 31 hash of the model")
	}
}
