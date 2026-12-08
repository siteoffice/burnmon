package station

// Night run NR, turn NR.10 (step P.3 for the office): the office kit under herdr-app\scenes\office is read
// as data with the helpers of place_nr07_test.go. No JavaScript runs. The engine gets one data key,
// edge.top.rows (how many tiles high the top edge is), because the office wall is three tiles of windows.

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func loadOffice(t *testing.T) jm {
	t.Helper()
	return func() jm {
		var m jm
		if err := json.Unmarshal([]byte(readFile(t, "../../scenes/office/place.json")), &m); err != nil {
			t.Fatalf("office place.json: %v", err)
		}
		return m
	}()
}

func TestOfficeKitHeaderAndScene(t *testing.T) {
	pj := loadOffice(t)
	if asStr(pj["name"]) != "office" || asStr(pj["kind"]) != "place" || asNum(pj["schema"]) != 0 || asStr(pj["title"]) != "Office" {
		t.Errorf("office place.json header wrong: %v %v %v %v", pj["name"], pj["kind"], pj["schema"], pj["title"])
	}
	var sc jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/office/scene.json")), &sc); err != nil {
		t.Fatalf("scene.json: %v", err)
	}
	if asStr(sc["kind"]) != "place" || asStr(sc["place"]) != "place.json" || asStr(sc["preview"]) != "preview.png" {
		t.Errorf("scene.json wrong: %v", sc)
	}
	f, err := os.Open("../../scenes/office/preview.png")
	if err != nil {
		t.Fatalf("preview.png: %v", err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width != 320 || cfg.Height != 180 {
		t.Errorf("preview.png is %dx%d (%v), want 320x180", cfg.Width, cfg.Height, err)
	}
}

func TestOfficeKitShapeAndParts(t *testing.T) {
	pj := loadOffice(t)
	for _, k := range []string{"ground", "outside", "edge", "paths", "layout", "rooms", "desk", "workers", "marks",
		"landmarks", "props", "lamps", "mover", "nofar", "ink", "demo", "lines", "gags", "parts"} {
		if _, ok := pj[k]; !ok {
			t.Errorf("office place.json lacks the key %q", k)
		}
	}
	parts := asMap(pj["parts"])
	for _, n := range namedParts(pj) {
		if _, ok := parts[n]; !ok {
			t.Errorf("office place.json names the part %q and has no such part", n)
		}
	}
	main, gate := 0, 0
	for _, l := range asList(pj["landmarks"]) {
		lm := asMap(l)
		if lm["main"] == true {
			main++
			if asStr(lm["name"]) != "coffee corner" {
				t.Errorf("main landmark is %v, want the coffee corner", lm["name"])
			}
			if tl := asList(lm["tiles"]); len(tl) == 2 && (asNum(tl[0]) < 8 || asNum(tl[1]) < 4) {
				t.Errorf("coffee corner is %v tiles, want 8 by 4 or more (review finding 2)", tl)
			}
		}
		if asStr(lm["role"]) == "gate_sign" {
			gate++
		}
	}
	if main != 1 || gate > 1 {
		t.Errorf("main %d, gate sign %d", main, gate)
	}
	if n := len(asList(pj["landmarks"])); n < 20 {
		t.Errorf("%d landmarks, want 20 or more (the floor must not be bare, review finding 1)", n)
	}
	known := map[string]bool{}
	for _, k := range asList(loadRulesNR07(t).Place["engine_keys"]) {
		known[asStr(k)] = true
	}
	for _, k := range lifeAndWhenKeys(pj) {
		if !known[k] {
			t.Errorf("office uses the key %q that the engine does not know", k)
		}
	}
	e := asMap(pj["edge"])
	if asNum(asMap(e["top"])["rows"]) != 3 {
		t.Errorf("edge.top.rows = %v, want 3 (a wall of three tiles)", asMap(e["top"])["rows"])
	}
	if g := asMap(e["gate"]); asNum(g["w"]) < 8 || asStr(g["sign"]) == "" {
		t.Errorf("lift gate %v: want a width of 8 tiles or more and a sign key (review finding 8)", g)
	}
	if pj["outside"] != nil {
		t.Errorf("office has no outside sheet")
	}
	rooms := asList(pj["rooms"])
	if len(rooms) != 2 {
		t.Fatalf("%d rooms, want 2 (two desks, four desks)", len(rooms))
	}
	for _, r := range rooms {
		if asNum(asMap(r)["h"]) != 9 || asNum(asMap(r)["wall"]) != 3 {
			t.Errorf("room %v: want 9 tiles high with a wall of 3", r)
		}
	}
	if len(asList(asMap(pj["nofar"])["frames"])) == 0 || len(asList(pj["lines"])) != 6 {
		t.Errorf("No.Far wants frames and six lines")
	}
	if asStr(asMap(pj["mover"])["hover"]) == "" || len(asList(asMap(pj["mover"])["spots"])) < 4 {
		t.Errorf("the cat wants a hover text and four kinds of spot")
	}
	gags := asMap(pj["gags"])
	for _, k := range []string{"friday_deploy", "shut_lift", "printer", "meeting", "cupboard", "storage", "legacy", "debt", "counter"} {
		if asStr(gags[k]) == "" {
			t.Errorf("gag %q is missing", k)
		}
	}
	if asStr(gags["shut_lift"]) != "back in 5 min (since HH:MM)" {
		t.Errorf("shut lift text %q", gags["shut_lift"])
	}
}

func TestOfficeKitNoSiteWords(t *testing.T) {
	// the file names of retired parts (images, retired_files) are leftovers of a rebuild, not data the
	// engine reads, so they are left out of the word check
	pj := loadOffice(t)
	delete(pj, "images")
	delete(pj, "retired_files")
	b, _ := json.Marshal(pj)
	txt := strings.ToLower(string(b))
	for _, w := range []string{"cabin", "crane", "yard", "generator", "crate", "pigeon", "fence", "plank"} {
		if strings.Contains(txt, w) {
			t.Errorf("office place.json holds the site word %q", w)
		}
	}
}

func TestOfficeKitScales(t *testing.T) {
	pj := loadOffice(t)
	dir := "../../scenes/office"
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
}

func TestOfficeKitDemoAndLife(t *testing.T) {
	pj := loadOffice(t)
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
	keys := map[string]bool{}
	for _, k := range lifeAndWhenKeys(pj) {
		keys[k] = true
	}
	for _, k := range []string{"any_working", "all_working", "burn_high", "friday_late", "night"} {
		if !keys[k] {
			t.Errorf("no landmark lives by the key %q (coffee steam, cooler, printer smoke, Friday sign, night cart)", k)
		}
	}
}

func TestEngineTopRows(t *testing.T) {
	code := placeEngineCode(t)
	for _, need := range []string{"E.top.rows", "topH"} {
		if !strings.Contains(code, need) {
			t.Errorf("the place engine does not read %s: the office wall is three tiles high", need)
		}
	}
	if !regexp.MustCompile(`top_extra`).MatchString(code) {
		t.Errorf("placePickLayout does not add the extra top rows to the plan height")
	}
}
