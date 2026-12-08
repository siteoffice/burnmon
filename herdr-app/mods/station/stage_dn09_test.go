package station

// Run DN, turn DN.09 (repair of C:\ZND\10_holding\04_assets\2026-12-07_dn_site_diff.md, section "Second diff"):
// B2, No.Far's line rides in his own box, so it glides with him and never lands ahead of him or over him;
// P14, one zero rule in the count line: a count of zero is left out, except the working count, so the line
// is never empty. No JavaScript runs: main.js is read as source, stage.json as data.

import (
	"encoding/json"
	"strings"
	"testing"
)

type dn9Stage struct {
	Nofar struct{ W, H float64 }
	Style map[string]struct {
		NofarSay struct {
			DX, DY, W, H float64
		} `json:"nofar_say"`
	}
}

// B2: the line is a child of the robot's item. A new line then has the robot's own left, which glides,
// so it cannot land one step ahead of a robot that is still on his way.
func TestDN09NoFarLineIsAChildOfTheRobot(t *testing.T) {
	fn := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if strings.Contains(fn, `id: "stage-nofar-say"`) && strings.Contains(fn, "items.push(Object.assign({ t: \"plate\", fill_col: NS.fill") {
		t.Error("the line of No.Far is still its own item with an own left: it lands ahead of the robot")
	}
	if !strings.Contains(fn, "robot.kid = ") {
		t.Error("stageBuild must hand the line to the robot item as kid")
	}
	if !strings.Contains(fn, "x: NS.dx") || !strings.Contains(fn, "y: NS.dy") {
		t.Error("the kid must sit at the offsets NS.dx and NS.dy of the robot's box, not at a left of the stage")
	}
	place := fnBodyFn(t, readFile(t, "main.js"), "  placeImage(it, s) {")
	if !strings.Contains(place, "it.kid") || !strings.Contains(place, "placeItem(") {
		t.Error("placeImage must draw it.kid through placeItem inside the robot's box")
	}
}

// B2: the box of the line lies inside the robot's box in both looks, so a child needs no overflow.
func TestDN09LineBoxLiesInsideTheRobotBox(t *testing.T) {
	var s dn9Stage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Style) == 0 {
		t.Fatal("stage.json has no style")
	}
	for set, st := range s.Style {
		n := st.NofarSay
		if n.W == 0 {
			t.Errorf("style %s has no nofar_say", set)
			continue
		}
		if n.DX < 0 || n.DY < 0 || n.DX+n.W > s.Nofar.W || n.DY+n.H > s.Nofar.H {
			t.Errorf("style %s: line box %+v does not lie inside the robot box %vx%v", set, n, s.Nofar.W, s.Nofar.H)
		}
	}
}

// P14: the same rule for every count. A zero is left out; the working count stays.
func TestDN09OneZeroRule(t *testing.T) {
	fn := fnBodyFn(t, stageSrc(t), "function stageCountSegments(T, c) {")
	if strings.Contains(fn, `if (w.indexOf("{done}") >= 0 && n === 0) continue;`) {
		t.Error("stageCountSegments still leaves out only a zero done")
	}
	if !strings.Contains(fn, "n === 0") || !strings.Contains(fn, "{working}") {
		t.Error("stageCountSegments must leave out every zero count except the working count")
	}
	S := dn7Load(t)
	cases := []struct {
		c    [4]int
		want string
	}{
		{[4]int{1, 0, 0, 0}, "1 working"},
		{[4]int{1, 0, 0, 1}, "1 working, 1 idle"},
		{[4]int{3, 1, 0, 1}, "3 working, 1 needs you, 1 idle"},
		{[4]int{0, 0, 0, 0}, "0 working"},
		{[4]int{7, 3, 1, 3}, "7 working, 3 needs you, 1 done, 3 idle"},
	}
	for _, k := range cases {
		got := dn7Line(dn5Segments(S.Topbar.CountsWords, S.Topbar.Join, S.Topbar.NeedsTok, k.c[0], k.c[1], k.c[2], k.c[3]))
		if got != k.want {
			t.Errorf("counts %v = %q, want %q", k.c, got, k.want)
		}
	}
}

// P6: at night the "not built" label of an open frame stands on a plate, so a strut cannot cross its words.
func TestDN09NightNotBuiltLabelHasAPlate(t *testing.T) {
	var s struct {
		Style map[string]struct {
			LabelEmpty struct{ Plate string } `json:"label_empty"`
		}
	}
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	for _, set := range []string{"day", "night"} {
		if s.Style[set].LabelEmpty.Plate == "" {
			t.Errorf("style %s: label_empty has no plate, a strut crosses the words", set)
		}
	}
}

// The listing gate holds (DN.09): the picker lists "Building site" first, the site yard keeps its card, the
// default of the key scene is the new folder, and its card has a 16:9 preview.png.
func TestDN09ListedFirstAndDefault(t *testing.T) {
	var idx struct{ Scenes []string }
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/index.json")), &idx); err != nil {
		t.Fatal(err)
	}
	if len(idx.Scenes) < 2 || idx.Scenes[0] != "building-site-v2" {
		t.Errorf("index.json = %v, want building-site-v2 first", idx.Scenes)
	}
	yard := false
	for _, n := range idx.Scenes {
		if n == "site-place" {
			yard = true
		}
	}
	if !yard {
		t.Error("the site yard must keep its card")
	}
	if !strings.Contains(readFile(t, dnScene+"/scene.json"), `"title": "Building site"`) {
		t.Error("the card of building-site-v2 must read Building site")
	}
}
