package station

// Night run NR, turn NR.15 (step P.3 for the war room): the war room kit under herdr-app\scenes\war-room is
// read as data with the helpers of place_nr07_test.go and place_nr10_test.go. No JavaScript runs.

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadWarRoomKit(t *testing.T) jm {
	t.Helper()
	var m jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/war-room/place.json")), &m); err != nil {
		t.Fatalf("war room place.json: %v", err)
	}
	return m
}

func TestWarRoomKitHeaderAndScene(t *testing.T) {
	pj := loadWarRoomKit(t)
	if asStr(pj["name"]) != "war-room" || asStr(pj["kind"]) != "place" || asNum(pj["schema"]) != 0 || asStr(pj["title"]) != "War room" {
		t.Errorf("war room place.json header wrong: %v %v %v %v", pj["name"], pj["kind"], pj["schema"], pj["title"])
	}
	var sc jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/war-room/scene.json")), &sc); err != nil {
		t.Fatalf("scene.json: %v", err)
	}
	if asStr(sc["kind"]) != "place" || asStr(sc["place"]) != "place.json" || asStr(sc["preview"]) != "preview.png" {
		t.Errorf("scene.json wrong: %v", sc)
	}
	f, err := os.Open("../../scenes/war-room/preview.png")
	if err != nil {
		t.Fatalf("preview.png: %v", err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width != 320 || cfg.Height != 180 {
		t.Errorf("preview.png is %dx%d (%v), want 320x180", cfg.Width, cfg.Height, err)
	}
}

func TestWarRoomKitShapeAndParts(t *testing.T) {
	pj := loadWarRoomKit(t)
	for _, k := range []string{"ground", "outside", "edge", "paths", "layout", "rooms", "desk", "workers", "marks",
		"landmarks", "props", "lamps", "mover", "nofar", "ink", "demo", "lines", "gags", "parts"} {
		if _, ok := pj[k]; !ok {
			t.Errorf("war room place.json lacks the key %q", k)
		}
	}
	parts := asMap(pj["parts"])
	for _, n := range namedParts(pj) {
		if _, ok := parts[n]; !ok {
			t.Errorf("war room place.json names the part %q and has no such part", n)
		}
	}
	main := 0
	for _, l := range asList(pj["landmarks"]) {
		lm := asMap(l)
		if lm["main"] == true {
			main++
			if asStr(lm["name"]) != "map table" {
				t.Errorf("main landmark is %v, want the map table", lm["name"])
			}
		}
	}
	if main != 1 {
		t.Errorf("%d main landmarks, want 1", main)
	}
	if n := len(asList(pj["landmarks"])); n < 16 {
		t.Errorf("%d landmarks, want 16 or more (the floor must not be bare)", n)
	}
	known := map[string]bool{}
	for _, k := range asList(loadRulesNR07(t).Place["engine_keys"]) {
		known[asStr(k)] = true
	}
	keys := map[string]bool{}
	for _, k := range lifeAndWhenKeys(pj) {
		keys[k] = true
		if k != "" && !known[k] {
			t.Errorf("war room uses the key %q that the engine does not know", k)
		}
	}
	for _, k := range []string{"any_working", "burn_high", "friday_late", "night"} {
		if !keys[k] {
			t.Errorf("no landmark lives by %q (radar, siren, change freeze banner, night)", k)
		}
	}
	counted := false
	for _, l := range asList(pj["landmarks"]) {
		for _, lf := range asList(asMap(l)["life"]) {
			if asMap(lf)["count"] != nil {
				counted = true
			}
		}
	}
	if !counted {
		t.Errorf("no landmark grows with the working agents (the pizza stack)")
	}
	e := asMap(pj["edge"])
	if asNum(asMap(e["top"])["rows"]) != 3 {
		t.Errorf("edge.top.rows = %v, want 3 (a wall of screens, three tiles)", asMap(e["top"])["rows"])
	}
	if g := asMap(e["gate"]); asNum(g["w"]) != 8 || asStr(g["sign"]) == "" {
		t.Errorf("vault gate %v: want 8 tiles and a sign key", g)
	}
	if pj["outside"] != nil {
		t.Errorf("the war room has no outside sheet")
	}
	rooms := asList(pj["rooms"])
	if len(rooms) != 2 {
		t.Fatalf("%d rooms, want 2 (two desks, four desks)", len(rooms))
	}
	for _, r := range rooms {
		if asNum(asMap(r)["h"]) != 9 || asNum(asMap(r)["wall"]) != 3 {
			t.Errorf("bay %v: want 9 tiles high with a wall of 3", r)
		}
	}
	if len(asList(asMap(pj["nofar"])["frames"])) == 0 || len(asList(pj["lines"])) != 6 {
		t.Errorf("No.Far wants frames and six lines")
	}
	if asStr(asMap(pj["mover"])["hover"]) == "" || len(asList(asMap(pj["mover"])["spots"])) < 4 {
		t.Errorf("the mouse wants a hover text and four kinds of spot")
	}
	gags := asMap(pj["gags"])
	for _, k := range []string{"friday_deploy", "shut_lift", "radar", "siren", "fuel", "postmortems", "incident", "button", "rack", "prod", "oncall", "pizza", "tube", "exit", "map"} {
		if asStr(gags[k]) == "" {
			t.Errorf("gag %q is missing", k)
		}
	}
	if asStr(gags["shut_lift"]) != "back in 5 min (since HH:MM)" {
		t.Errorf("shut gate text %q", gags["shut_lift"])
	}
	lines := strings.Join(func() []string {
		var o []string
		for _, v := range asList(pj["lines"]) {
			o = append(o, asStr(v))
		}
		return o
	}(), "|")
	for _, w := range []string{"all quiet on prod", "who has the pager", "it is always the cache", "holding the line", "coffee level: critical", "nobody panic"} {
		if !strings.Contains(lines, w) {
			t.Errorf("No.Far line %q is missing", w)
		}
	}
}

func TestWarRoomKitNoSiteWords(t *testing.T) {
	pj := loadWarRoomKit(t)
	delete(pj, "images")
	delete(pj, "retired_files")
	b, _ := json.Marshal(pj)
	txt := strings.ToLower(string(b))
	for _, w := range []string{"cabin", "crane", "yard", "generator", "crate", "pigeon", "fence", "plank"} {
		if strings.Contains(txt, w) {
			t.Errorf("war room place.json holds the site word %q", w)
		}
	}
}

func TestWarRoomKitScales(t *testing.T) {
	pj := loadWarRoomKit(t)
	dir := "../../scenes/war-room"
	named := map[string]bool{}
	for _, v := range asList(pj["images"]) {
		named[asStr(v)] = true
	}
	for name, v := range asMap(pj["parts"]) {
		p := asMap(v)
		for s := 1; s <= 6; s++ {
			fn := strings.Replace(asStr(p["file"]), "{s}", string(rune('0'+s)), 1)
			f, err := os.Open(filepath.Join(dir, fn))
			if err != nil {
				t.Errorf("part %s: %v", name, err)
				continue
			}
			cfg, _, err := image.DecodeConfig(f)
			f.Close()
			if err != nil || cfg.Width != asNum(p["w"])*s || cfg.Height != asNum(p["h"])*s {
				t.Errorf("%s is %dx%d, want %dx%d", fn, cfg.Width, cfg.Height, asNum(p["w"])*s, asNum(p["h"])*s)
			}
			if !named[fn] {
				t.Errorf("%s is not in images", fn)
			}
		}
	}
	files, _ := filepath.Glob(dir + "/*.png")
	for _, f := range files {
		if !named[filepath.Base(f)] {
			t.Errorf("file %s is not named in place.json", filepath.Base(f))
		}
	}
	if n := len(asList(pj["images"])); n < 100 {
		t.Errorf("%d images, want a whole kit", n)
	}
	// the save limit: the kit is written in two parts, so one part stays under 300 files
	if files := len(files); files > 900 {
		t.Errorf("%d files in the kit, want 900 or fewer", files)
	}
}

func TestWarRoomKitDemoAndNotListed(t *testing.T) {
	pj := loadWarRoomKit(t)
	rooms := asList(asMap(pj["demo"])["rooms"])
	desks, seen := 0, map[string]bool{}
	for _, r := range rooms {
		for _, d := range asList(asMap(r)["desks"]) {
			desks++
			if asMap(d)["agent"] == true {
				seen[asStr(asMap(d)["status"])] = true
			}
		}
	}
	if len(rooms) != 3 || desks != 8 {
		t.Errorf("demo cast %d rooms %d desks, want 3 and 8", len(rooms), desks)
	}
	for _, st := range []string{"working", "blocked", "done", "idle"} {
		if !seen[st] {
			t.Errorf("demo cast has no %s desk", st)
		}
	}
		var idx jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/index.json")), &idx); err != nil {
		t.Fatal(err)
	}
	// Wilco's listing gate of 2026-12-14 (hub chat): the place is listed in the picker.
	listed := false
	for _, v := range asList(idx["scenes"]) {
		if asStr(v) == "war-room" {
			listed = true
		}
	}
	if !listed {
		t.Errorf("war-room is not listed, but passed its listing gate on 2026-12-14")
	}
}

// The war room needs a red, a blue and a dim screen per state: the engine reads one data key for it,
// workers.state.<status>.screen (a part name), and falls back to the lit and the dark screen without it.
func TestEngineStateScreenKey(t *testing.T) {
	code := placeEngineCode(t)
	if !strings.Contains(code, "po.state.screen") {
		t.Errorf("the place engine does not read workers.state.<status>.screen")
	}
}

func TestWarRoomKitStateScreens(t *testing.T) {
	pj := loadWarRoomKit(t)
	parts := asMap(pj["parts"])
	st := asMap(asMap(pj["workers"])["state"])
	for _, k := range []string{"blocked", "done", "idle"} {
		sc := asStr(asMap(st[k])["screen"])
		if sc == "" {
			t.Errorf("state %s names no screen part (review finding 6)", k)
		} else if _, ok := parts[sc]; !ok {
			t.Errorf("state %s names the screen %q and there is no such part", k, sc)
		}
	}
	if sc := asStr(asMap(st["working"])["screen"]); sc != "" {
		t.Errorf("working keeps the two frames of monitor_on, not a fixed screen %q", sc)
	}
}
