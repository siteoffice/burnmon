package station

// Night run NR, turn NR.20 (step P.3 for the station place): the kit under herdr-app\scenes\station-place is
// read as data with the helpers of place_nr07_test.go. No JavaScript runs.

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadStationKit(t *testing.T) jm {
	t.Helper()
	var m jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/station-place/place.json")), &m); err != nil {
		t.Fatalf("station place.json: %v", err)
	}
	return m
}

func TestStationKitHeaderAndScene(t *testing.T) {
	pj := loadStationKit(t)
	if asStr(pj["name"]) != "station-place" || asStr(pj["kind"]) != "place" || asNum(pj["schema"]) != 0 || asStr(pj["title"]) != "Station" {
		t.Errorf("station place.json header wrong: %v %v %v %v", pj["name"], pj["kind"], pj["schema"], pj["title"])
	}
	var sc jm
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/station-place/scene.json")), &sc); err != nil {
		t.Fatalf("scene.json: %v", err)
	}
	if asStr(sc["kind"]) != "place" || asStr(sc["place"]) != "place.json" || asStr(sc["preview"]) != "preview.png" {
		t.Errorf("scene.json wrong: %v", sc)
	}
	f, err := os.Open("../../scenes/station-place/preview.png")
	if err != nil {
		t.Fatalf("preview.png: %v", err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width != 320 || cfg.Height != 180 {
		t.Errorf("preview.png is %dx%d (%v), want 320x180", cfg.Width, cfg.Height, err)
	}
}

func TestStationKitShapeAndParts(t *testing.T) {
	pj := loadStationKit(t)
	for _, k := range []string{"ground", "outside", "edge", "paths", "layout", "rooms", "desk", "workers", "marks",
		"landmarks", "props", "lamps", "mover", "nofar", "ink", "demo", "lines", "gags", "parts"} {
		if _, ok := pj[k]; !ok {
			t.Errorf("station place.json lacks the key %q", k)
		}
	}
	parts := asMap(pj["parts"])
	for _, n := range namedParts(pj) {
		if _, ok := parts[n]; !ok {
			t.Errorf("station place.json names the part %q and has no such part", n)
		}
	}
	main := 0
	for _, l := range asList(pj["landmarks"]) {
		lm := asMap(l)
		if lm["main"] == true {
			main++
			if asStr(lm["name"]) != "robot arm" {
				t.Errorf("main landmark is %v, want the robot arm", lm["name"])
			}
		}
	}
	if main != 1 {
		t.Errorf("%d main landmarks, want 1", main)
	}
	if n := len(asList(pj["landmarks"])); n < 14 {
		t.Errorf("%d landmarks, want 14 or more (the lower deck must not be bare)", n)
	}
	known := map[string]bool{}
	for _, k := range asList(loadRulesNR07(t).Place["engine_keys"]) {
		known[asStr(k)] = true
	}
	keys := map[string]bool{}
	for _, k := range lifeAndWhenKeys(pj) {
		keys[k] = true
		if k != "" && !known[k] {
			t.Errorf("station uses the key %q that the engine does not know", k)
		}
	}
	for _, k := range []string{"any_working", "all_working", "burn_high", "friday_late", "night"} {
		if !keys[k] {
			t.Errorf("no landmark lives by %q (arm, ring, reactor, crate, night)", k)
		}
	}
	e := asMap(pj["edge"])
	if asNum(e["inset"]) < 2 {
		t.Errorf("edge.inset = %v, want 2 or more (space round the hull)", e["inset"])
	}
	if g := asMap(e["gate"]); asNum(g["w"]) != 8 || asStr(g["sign"]) == "" {
		t.Errorf("airlock gate %v: want 8 tiles and a sign key", g)
	}
	o := asMap(pj["outside"])
	if o == nil || asStr(o["day"]) == "" || asStr(o["night"]) == "" || len(asList(o["extra"])) == 0 {
		t.Errorf("outside wants a day sheet, a night sheet and the planet corner: %v", pj["outside"])
	}
	rooms := asList(pj["rooms"])
	if len(rooms) != 2 {
		t.Fatalf("%d rooms, want 2 (two desks, four desks)", len(rooms))
	}
	for _, r := range rooms {
		if asNum(asMap(r)["h"]) != 9 || asNum(asMap(r)["wall"]) != 3 {
			t.Errorf("module %v: want 9 tiles high with a wall of 3", r)
		}
	}
	if len(asList(asMap(pj["nofar"])["frames"])) == 0 || len(asList(pj["lines"])) != 6 {
		t.Errorf("No.Far wants frames and six lines")
	}
	mv := asMap(pj["mover"])
	if asStr(mv["hover"]) == "" || len(asList(mv["spots"])) < 4 {
		t.Errorf("the sock wants a hover text and four spots")
	}
	gags := asMap(pj["gags"])
	for _, k := range []string{"friday_deploy", "shut_lock", "arm", "ring", "reactor_vent", "archive", "pod", "legacy", "crack", "dock", "drone", "airlock2", "sock", "dish", "dome", "coffee"} {
		if asStr(gags[k]) == "" {
			t.Errorf("gag %q is missing", k)
		}
	}
	if asStr(gags["shut_lock"]) != "back in 5 min (since HH:MM)" || asStr(asMap(e["gate"])["sign"]) != "shut_lock" {
		t.Errorf("shut gate text %q", gags["shut_lock"])
	}
	var ls []string
	for _, v := range asList(pj["lines"]) {
		ls = append(ls, asStr(v))
	}
	lines := strings.Join(ls, "|")
	for _, w := range []string{"orbit is clear", "all quiet", "tidying the void", "no leaks today", "who left the airlock open", "the sock is back"} {
		if !strings.Contains(lines, w) {
			t.Errorf("No.Far line %q is missing", w)
		}
	}
}

func TestStationKitNoSiteWords(t *testing.T) {
	pj := loadStationKit(t)
	delete(pj, "images")
	delete(pj, "retired_files")
	b, _ := json.Marshal(pj)
	txt := strings.ToLower(string(b))
	for _, w := range []string{"cabin", "crane", "yard", "generator", "crate", "pigeon", "fence", "plank"} {
		if strings.Contains(txt, w) {
			t.Errorf("station place.json holds the site word %q", w)
		}
	}
}

func TestStationKitScales(t *testing.T) {
	pj := loadStationKit(t)
	dir := "../../scenes/station-place"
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
	if len(files) > 900 {
		t.Errorf("%d files in the kit, want 900 or fewer", len(files))
	}
}

func TestStationKitDemoAndNotListed(t *testing.T) {
	pj := loadStationKit(t)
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
		if asStr(v) == "station-place" {
			listed = true
		}
	}
	if !listed {
		t.Errorf("station-place is not listed, but passed its listing gate on 2026-12-14")
	}
}

func TestStationKitIdleAndSock(t *testing.T) {
	pj := loadStationKit(t)
	st := asMap(asMap(pj["workers"])["state"])
	idle := asMap(st["idle"])
	steps := asList(idle["steps"])
	if len(steps) != 2 || asNum(asMap(steps[0])["after_s"]) != 600 || asNum(asMap(steps[1])["after_s"]) != 3600 {
		t.Errorf("idle steps %v, want 10 and 60 minutes", idle["steps"])
	}
	if asStr(asMap(asMap(pj["marks"])["zzz"])["part"]) == "" {
		t.Errorf("zzz mark (the sleeping bag) has no part")
	}
	if asStr(asMap(asMap(pj["workers"])["no_agent"])["part"]) == "" {
		t.Errorf("the empty console shows no helmet part")
	}
}
