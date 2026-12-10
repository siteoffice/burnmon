package station

// Chain A3, turn SC.6: repairs of the SC.5 findings F1 to F4, F6, F7 and F10
// (C:\ZND\10_holding\04_assets\2026-12-06_scenes_blind_check.md). Scene files and rules.json
// are read as data, main.js as source; the Go models mirror the pure functions of main.js.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type sc6Prop struct {
	Sprite   string   `json:"sprite"`
	W        int      `json:"w"`
	H        int      `json:"h"`
	Zone     string   `json:"zone"`
	Dx       int      `json:"dx"`
	Dy       int      `json:"dy"`
	Fx       *float64 `json:"fx"`
	Priority int      `json:"priority"`
}

type sc6Scene struct {
	Room struct {
		WallH     int `json:"wall_h"`
		FloorSeam int `json:"floor_seam"`
	} `json:"room"`
	Props []sc6Prop `json:"props"`
	Gags  []struct {
		When string `json:"when"`
		Show struct {
			Sprite string `json:"sprite"`
			Text   string `json:"text"`
			At     string `json:"at"`
			W      int    `json:"w"`
			H      int    `json:"h"`
			Dy     int    `json:"dy"`
		} `json:"show"`
	} `json:"gags"`
}

func loadSC6(t *testing.T, name string) sc6Scene {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(scenesRoot, name, "scene.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s sc6Scene
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// spreadDx mirrors spreadDx of main.js: a prop with fx stands at that share of the free width.
func spreadDx(p sc6Prop, roomW int) int {
	if p.Fx == nil {
		return p.Dx
	}
	return int(math.Round(*p.Fx * float64(roomW-p.W)))
}

func fitSpread(props []sc6Prop, roomW int) []sc6Prop {
	var wall []sc6Prop
	for _, p := range props {
		if p.Zone == "wall" {
			p.Dx = spreadDx(p, roomW)
			wall = append(wall, p)
		}
	}
	sort.SliceStable(wall, func(i, j int) bool { return wall[i].Priority < wall[j].Priority })
	var kept []sc6Prop
	for _, p := range wall {
		if p.Dx < 0 || p.Dx+p.W > roomW {
			continue
		}
		ok := true
		for _, k := range kept {
			if p.Dx < k.Dx+k.W && k.Dx < p.Dx+p.W {
				ok = false
			}
		}
		if ok {
			kept = append(kept, p)
		}
	}
	return kept
}

// F1: wall props stand over the whole wall, by a share of the room width, not in one corner.
func TestSC6WallPropsSpread(t *testing.T) {
	for _, name := range sceneNames {
		s := loadSC6(t, name)
		walls := 0
		for _, p := range s.Props {
			if p.Zone != "wall" {
				continue
			}
			walls++
			if p.Fx == nil || *p.Fx < 0 || *p.Fx > 1 {
				t.Errorf("%s: wall prop %s has no fx between 0 and 1", name, p.Sprite)
			}
		}
		kept := fitSpread(s.Props, 1440)
		if len(kept) != walls {
			t.Errorf("%s: %d of %d wall props kept at 1440 px", name, len(kept), walls)
		}
		right := 0
		for _, k := range kept {
			if k.Dx+k.W > right {
				right = k.Dx + k.W
			}
		}
		if float64(right) < 0.8*1440 {
			t.Errorf("%s: wall props end at %d px of 1440, want the wall used to at least 80 percent", name, right)
		}
		for _, w := range []int{240, 400, 800, 1440} {
			got := fitSpread(s.Props, w)
			if len(got) == 0 {
				t.Errorf("%s at %d px: no wall prop kept", name, w)
			}
			for i, a := range got {
				if a.Dx < 0 || a.Dx+a.W > w {
					t.Errorf("%s at %d px: %s leaves the room", name, w, a.Sprite)
				}
				for _, b := range got[i+1:] {
					if a.Dx < b.Dx+b.W && b.Dx < a.Dx+a.W {
						t.Errorf("%s at %d px: %s overlaps %s", name, w, a.Sprite, b.Sprite)
					}
				}
			}
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "function spreadDx(") {
		t.Error("main.js has no spreadDx")
	}
	if !strings.Contains(fnBody(t, src, "function normScene(raw)"), "fx") {
		t.Error("normScene does not read fx")
	}
	fp := src[strings.Index(src, "function fitProps("):]
	fp = fp[:strings.Index(fp, "\n}\n")]
	if !strings.Contains(fp, "spreadDx(") {
		t.Error("fitProps does not place props with spreadDx")
	}
}

// F1: the floor has seams (a second tone), drawn as a few thin lines, not one image per tile.
func TestSC6FloorSeams(t *testing.T) {
	for _, name := range sceneNames {
		s := loadSC6(t, name)
		if s.Room.FloorSeam < 16 || s.Room.FloorSeam > 160 {
			t.Errorf("%s: room.floor_seam = %d, want 16 to 160 px", name, s.Room.FloorSeam)
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "floor_seam") || !strings.Contains(src, "renderFloorSeams(") {
		t.Error("main.js does not draw floor seams")
	}
	if !strings.Contains(fnBody(t, src, "  renderRoom("), "renderFloorSeams(") {
		t.Error("renderRoom does not draw the floor seams")
	}
}

// nofarLane mirrors nofarLane of main.js: the part of the front strip that no bottom prop covers.
func nofarLane(kept []sceneProp, roomW int) (int, int) {
	x0, x1 := 0, roomW
	for _, p := range kept {
		switch p.Zone {
		case "corner_bl", "front":
			if p.Dx+p.W+6 > x0 {
				x0 = p.Dx + p.W + 6
			}
		case "corner_br":
			if roomW-p.Dx-p.W-6 < x1 {
				x1 = roomW - p.Dx - p.W - 6
			}
		}
	}
	return x0, x1
}

// F2: No.Far walks only where no front prop stands, so it never crosses a prop.
func TestSC6NoFarNeverCrossesProps(t *testing.T) {
	for _, name := range sceneNames {
		sc := loadScene2(t, name)
		for _, w := range []int{800, 1440} {
			kept := fitCornersModel(sc, w, 600, 28, 1)
			x0, x1 := nofarLane(kept, w)
			if x1-x0 < 2*18 {
				continue
			}
			pos := nfPos{0, x0}
			for i := 0; i < 400; i++ {
				pos = nofarAdvanceLane(pos, 3, x0, x1, 18, 8)
				for _, p := range kept {
					if p.Zone != "corner_bl" && p.Zone != "front" && p.Zone != "corner_br" {
						continue
					}
					px0, px1 := p.Dx, p.Dx+p.W
					if p.Zone == "corner_br" {
						px0, px1 = w-p.Dx-p.W, w-p.Dx
					}
					if pos.X < px1 && px0 < pos.X+18 {
						t.Fatalf("%s at %d px: No.Far at x=%d crosses %s (%d to %d)", name, w, pos.X, p.Sprite, px0, px1)
					}
				}
			}
		}
	}
	site := loadScene2(t, "site")
	x0, x1 := nofarLane(fitCornersModel(site, 1440, 600, 40, 1), 1440)
	if x1-x0 < 200 {
		t.Errorf("site at 1440 px leaves No.Far a lane of %d px, want at least 200", x1-x0)
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function nofarLane(", "function nofarAdvance(pos, rooms, roomW, w, step, x0)"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !strings.Contains(fnBody(t, src, "  renderRoom("), "nofarLane(") {
		t.Error("renderRoom does not work out the lane")
	}
	if !strings.Contains(fnBody(t, src, "  renderNoFar("), "lane") {
		t.Error("renderNoFar does not keep to the lane")
	}
}

func loadScene2(t *testing.T, name string) []sceneProp {
	t.Helper()
	return loadSC4Scene(t, name).Props
}

// nofarAdvanceLane mirrors nofarAdvance with x0: at the lane end No.Far enters the next room at x0.
func nofarAdvanceLane(p nfPos, rooms, x0, x1, w, step int) nfPos {
	x := p.X + step
	if x+w > x1 {
		return nfPos{(p.Room + 1) % rooms, x0}
	}
	return nfPos{p.Room, x}
}

// F3: the door sign always carries words; the time of the last agent is added when it is known.
func TestSC6DoorSignWords(t *testing.T) {
	r := loadSC4Rules(t)
	if !strings.Contains(r.Words["door_since"], "{time}") {
		t.Errorf("rules.json words.door_since = %q, want a text with {time}", r.Words["door_since"])
	}
	s := loadSC6(t, "site")
	found := false
	for _, g := range s.Gags {
		if g.When != "no_agents" {
			continue
		}
		found = true
		if !strings.Contains(strings.ToLower(g.Show.Text), "back in 5 min") {
			t.Errorf("door sign text = %q, want \"back in 5 min\"", g.Show.Text)
		}
		if strings.Contains(g.Show.Text, "{time}") {
			t.Errorf("door sign text %q holds the time; the time comes from words.door_since", g.Show.Text)
		}
		if g.Show.At != "corner_tr" || g.Show.Dy+g.Show.H+12 > s.Room.WallH {
			t.Errorf("door sign sits at %s dy %d, want on the wall (picture and words inside %d px)", g.Show.At, g.Show.Dy, s.Room.WallH)
		}
	}
	if !found {
		t.Fatal("site has no no_agents gag")
	}
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderZoneGags(")
	if regexp.MustCompile(`g\.text\s*&&\s*this\.lastAgentMs`).MatchString(body) {
		t.Error("the door words are drawn only after an agent was seen")
	}
	if !strings.Contains(body, "door_since") {
		t.Error("renderZoneGags does not use words.door_since")
	}
}

// F4: the empty desk of the site shows a cone on the chair (orange pixels), the desk with a worker does not.
func TestSC6ConeOnChair(t *testing.T) {
	count := func(name string) int {
		im := readPNG(t, filepath.Join(scenesRoot, "site"), name)
		b := im.Bounds()
		n := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := im.At(x, y).RGBA()
				if a>>8 > 200 && r>>8 >= 240 && g>>8 >= 100 && g>>8 <= 140 && bl>>8 <= 40 {
					n++
				}
			}
		}
		return n
	}
	if n := count("desk_empty.png"); n < 10 {
		t.Errorf("desk_empty.png has %d cone pixels, want at least 10", n)
	}
	if n := count("desk.png"); n != 0 {
		t.Errorf("desk.png has %d cone pixels, want none", n)
	}
}

// F6: a settings row with no fixed values (the scene key) shows one button that opens the picker.
func TestSC6SettingsRowOpensPicker(t *testing.T) {
	b, err := os.ReadFile("../znd-settings/main.js")
	if err != nil {
		t.Fatal(err)
	}
	row := fnBody(t, string(b), "  renderRow(e, enabled, groupW) {")
	for _, need := range []string{"e.values.length === 0", "pick_in_theme", `"themes"`, "znd.view.before"} {
		if !strings.Contains(row, need) {
			t.Errorf("renderRow lacks %q", need)
		}
	}
	rb, _ := os.ReadFile("../znd-settings/rules.json")
	var rr struct {
		PickInTheme string `json:"pick_in_theme"`
	}
	if err := json.Unmarshal(rb, &rr); err != nil || rr.PickInTheme == "" {
		t.Errorf("znd-settings rules.json has no pick_in_theme (%v)", err)
	}
}

// F7: a picker card has the pressed look of rule 19.
func TestSC6PickerCardPressedLook(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderThemes(cx) {")
	if !strings.Contains(body, ".active(") {
		t.Error("the picker card has no pressed look (.active)")
	}
}

// F10: no non-ASCII byte in the test of the scene key (A-L12), nor in the files of this turn.
func TestSC6ASCII(t *testing.T) {
	for _, p := range []string{"../../../internal/settings/scene_test.go", "sc6_test.go", "main.js", "rules.json",
		"../znd-settings/main.js", "../znd-settings/rules.json",
		"../../scenes/site/scene.json", "../../scenes/station/scene.json"} {
		b, err := os.ReadFile(filepath.FromSlash(p))
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range b {
			if c > 127 {
				t.Errorf("%s holds a non-ASCII byte at offset %d", p, i)
				break
			}
		}
	}
}
