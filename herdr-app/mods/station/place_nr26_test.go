package station

// Turn NR.26, block K: the picker and the guide. Written before the code. Order of the cards, the
// default scene, one line of text per card (scene.json key "blurb") and the README of the scenes
// folder. main.js and the files are read as source; no JavaScript runs here.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// pickerRank is the order of the run file (section 9, block K): Site, Office, War room, Station.
// The old rooms scene "station" comes last, after the place of the same title.
var pickerRank = []string{"building-site-v2", "orbital-yard", "site-place", "office", "war-room", "station-place", "station", "cat-cafe", "comic-book", "day-city", "metro", "neon-hub", "pixel-office", "pixel-station", "warm-office", "evening-office-3d", "daylight-city-3d", "neon-hub-3d", "robot-studio-3d", "lighthouse-bay-3d", "moon-base-3d", "cat-cafe-3d", "building-site-3d"}

func nr26Listed(t *testing.T) []string {
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/index.json")), &idx); err != nil {
		t.Fatal(err)
	}
	return idx.Scenes
}

func TestNR26PickerOrder(t *testing.T) {
	listed := nr26Listed(t)
	if len(listed) == 0 || listed[0] != "building-site-v2" {
		t.Fatalf("the picker starts with Building site (building-site-v2), got %v", listed)
	}
	last := -1
	for _, n := range listed {
		r := -1
		for i, p := range pickerRank {
			if p == n {
				r = i
			}
		}
		if r < 0 {
			t.Errorf("%q is listed but has no place in the picker order %v", n, pickerRank)
		}
		if r < last {
			t.Errorf("index.json order %v breaks the picker order %v", listed, pickerRank)
		}
		last = r
	}
}

func TestNR26DefaultScene(t *testing.T) {
	src := readFile(t, "main.js")
	if !strings.Contains(src, `const SCENE_DEFAULT = "site-place";`) {
		t.Errorf("the default scene of main.js must be site-place")
	}
	if !strings.Contains(src, `shared(SCENE_SLOT) || SCENE_DEFAULT`) {
		t.Errorf("the picker must mark the default when the shared value is empty")
	}
}

func TestNR26CardText(t *testing.T) {
	for _, n := range pickerRank {
		raw := readFile(t, "../../scenes/"+n+"/scene.json")
		var sc map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &sc); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		b := asStr(sc["blurb"])
		if b == "" {
			t.Errorf("%s: scene.json has no blurb (the one line of text on the card)", n)
			continue
		}
		if len(b) > 70 {
			t.Errorf("%s: blurb is %d characters, 70 at most so the card keeps one line", n, len(b))
		}
		for _, r := range b {
			if r > 126 || r < 32 {
				t.Errorf("%s: blurb %q is not plain ASCII", n, b)
				break
			}
		}
	}
	src := readFile(t, "main.js")
	load := funcBody(t, src, "\n  async loadThemes(")
	if !strings.Contains(load, "blurb:") || !strings.Contains(load, "sc.blurb") {
		t.Errorf("loadThemes must read the blurb of each scene")
	}
	render := funcBody(t, src, "\n  renderThemes(")
	if !strings.Contains(render, "t.blurb") {
		t.Errorf("renderThemes must draw the blurb on the card")
	}
	if !strings.Contains(src, "const PICK_H = PICK_IMG_H + 3 * ROW_H") {
		t.Errorf("PICK_H must hold three text rows (title, blurb, credit) so all cards keep one size")
	}
}

func TestNR26ScenesReadme(t *testing.T) {
	b, err := os.ReadFile("../../scenes/README.md")
	if err != nil {
		t.Fatalf("herdr-app\\scenes\\README.md: %v", err)
	}
	md := string(b)
	for _, r := range md {
		if r > 126 || (r < 32 && r != '\n' && r != '\r' && r != '\t') {
			t.Fatalf("README.md must be pure ASCII, found %U", r)
		}
	}
	for _, need := range []string{
		"Build a theme",
		"format version 0, not frozen; the freeze is Wilco's gate",
		"index.json", "scene.json", "place.json", "preview.png", "blurb",
		"place_lib.py", "naming_test.py", "CC0", "THIRD-PARTY.md",
		"scales", "Preview with demo agents", "site-place",
	} {
		if !strings.Contains(md, need) {
			t.Errorf("README.md does not mention %q", need)
		}
	}
	// every top-level key of a built place.json is described
	var pj map[string]interface{}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/site-place/place.json")), &pj); err != nil {
		t.Fatal(err)
	}
	for k := range pj {
		if k == "parts" || k == "images" || k == "retired_files" {
			continue
		}
		if !strings.Contains(md, "`"+k+"`") {
			t.Errorf("README.md does not describe the place.json key `%s`", k)
		}
	}
	if strings.Contains(md, "\xe2\x80\x94") {
		t.Errorf("README.md holds an em dash")
	}
}
