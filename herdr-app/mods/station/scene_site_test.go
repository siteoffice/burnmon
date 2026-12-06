package station

// Chain A3, turn SC.3: the scene "site" (scene spec 2026-12-06, scopes 4 and 7). The scene
// file and its pictures are read as data, main.js as source. fitCornersModel mirrors
// fitCorners of main.js, the way fitPropsModel mirrors fitProps.

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const siteDir = "../../scenes/site"

type siteGag struct {
	When string `json:"when"`
	Show struct {
		Sprite string `json:"sprite"`
		Line   string `json:"line"`
		Motion string `json:"motion"`
		W      int    `json:"w"`
		H      int    `json:"h"`
		At     string `json:"at"`
		Swap   string `json:"swap"`
	} `json:"show"`
	OncePer int    `json:"once_per"`
	Hover   string `json:"hover"`
}

type siteScene struct {
	sceneFile
	GagList []siteGag `json:"gags"`
}

func loadSite(t *testing.T) siteScene {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(siteDir, "scene.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s siteScene
	if err := jsonInto(string(b), &s); err != nil {
		t.Fatalf("scene.json: %v", err)
	}
	return s
}

func readPNG(t *testing.T, dir, name string) image.Image {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		t.Fatalf("%s is not a PNG: %v", name, err)
	}
	return im
}

var gagKeys = map[string]bool{"idle_10min": true, "idle_60min": true, "needs_you_5min": true,
	"needs_you_20min": true, "all_idle": true, "all_working": true, "done_just_now": true,
	"burn_high": true, "no_agents": true, "friday_late": true, "night": true}

func TestSceneSiteValidates(t *testing.T) {
	s := loadSite(t)
	if s.Schema != 0 || s.Name != "site" || s.Title == "" || s.Author == "" || s.Licence == "" {
		t.Errorf("header = %+v", s.sceneFile)
	}
	if len(s.Credits) == 0 {
		t.Fatal("credits[] is empty")
	}
	drawn := false
	for _, c := range s.Credits {
		if c.Source == "" || c.Licence == "" {
			t.Errorf("credit row %+v lacks source or licence", c)
		}
		if strings.Contains(c.Source, "drawn for ZND") && c.Licence == "CC0" {
			drawn = true
		}
	}
	if !drawn {
		t.Error(`credits[] has no "drawn for ZND" row with licence CC0`)
	}
	if s.Room.Wall == "" || s.Room.WallH <= 0 || s.Room.WallTile <= 0 || s.Room.Min.W <= 0 || s.Room.Min.H <= 0 {
		t.Errorf("room = %+v", s.Room)
	}
	for _, k := range []string{"empty", "desk", "idle", "working", "working_2", "needs_you", "done", "bubble_needs_you", "glow"} {
		if s.Desk.Sprites[k] == "" {
			t.Errorf("desk.sprites lacks %q", k)
		}
	}
	if len(s.Figures) < 3 {
		t.Errorf("the site has %d figure sets, want the three workers", len(s.Figures))
	}
	for i, f := range s.Figures {
		for _, k := range []string{"idle", "working", "working_2", "needs_you", "done"} {
			if f[k] == "" {
				t.Errorf("figure %d lacks %q", i, k)
			}
		}
	}
	prio := map[int]bool{}
	for i, p := range s.Props {
		if p.Sprite == "" || p.W <= 0 || p.H <= 0 || p.Hover == "" {
			t.Errorf("prop %d = %+v", i, p)
		}
		if !sceneZones[p.Zone] {
			t.Errorf("prop %d zone %q is not a zone of the format", i, p.Zone)
		}
		if p.Priority < 1 || prio[p.Priority] {
			t.Errorf("prop %d priority %d is below 1 or used twice", i, p.Priority)
		}
		prio[p.Priority] = true
		if p.Zone == "wall" && (p.Dy < 0 || p.Dy+p.H > s.Room.WallH) {
			t.Errorf("wall prop %s leaves the wall strip (dy %d, h %d, wall %d)", p.Sprite, p.Dy, p.H, s.Room.WallH)
		}
	}
	// The spec's wall: window, board, clock, shelf, key hook; corners: bucket plant, crates, cones,
	// generator, pallet.
	want := map[string]bool{"window.png": false, "board.png": false, "clock.png": false, "shelf.png": false,
		"key_hook.png": false, "bucket_plant.png": false, "crates.png": false, "cones.png": false,
		"generator.png": false, "pallet.png": false}
	for _, p := range s.Props {
		if _, ok := want[p.Sprite]; ok {
			want[p.Sprite] = true
		}
	}
	for f, ok := range want {
		if !ok {
			t.Errorf("the site room lacks the prop %s", f)
		}
	}
	// Humour: every fixed gag key used is a key of version 0, and the spec's gags are all there.
	seen := map[string]bool{}
	for i, g := range s.GagList {
		if !gagKeys[g.When] {
			t.Errorf("gag %d uses the key %q, not a key of version 0", i, g.When)
		}
		if (g.Show.Sprite == "" && g.Show.Line == "" && g.Show.Motion == "") || g.Hover == "" {
			t.Errorf("gag %d lacks a sprite, a line or a motion, or a hover text: %+v", i, g)
		}
		seen[g.When] = true
	}
	for _, k := range []string{"idle_10min", "idle_60min", "needs_you_5min", "needs_you_20min", "burn_high",
		"friday_late", "night", "no_agents"} {
		if !seen[k] {
			t.Errorf("no gag for %q", k)
		}
	}
}

// Every PNG the scene names exists and every PNG in the folder is named (the preview picture of
// the picker is the one file no field names).
func TestSceneSitePNGsMatch(t *testing.T) {
	s := loadSite(t)
	named := map[string]bool{s.Room.Wall: true, "preview.png": true}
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
	for _, f := range s.NoFar.Frames {
		named[f] = true
	}
	for _, g := range s.GagList {
		if g.Show.Sprite != "" {
			named[g.Show.Sprite] = true
		}
		if g.Show.Swap != "" {
			named[g.Show.Swap] = true
		}
	}
	for f := range named {
		if _, err := os.Stat(filepath.Join(siteDir, f)); err != nil {
			t.Errorf("scene names %s, the file is missing: %v", f, err)
		}
	}
	entries, err := os.ReadDir(siteDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") && !named[e.Name()] {
			t.Errorf("%s is in the scene folder and no field names it", e.Name())
		}
	}
}

// A picture is drawn at the size of its file (row S2 of SC.1: a stretched picture is smoothed),
// so every size in the scene equals the PNG, and the mod's fixed desk cell gets fixed sizes.
func TestSceneSiteSizes(t *testing.T) {
	s := loadSite(t)
	for _, p := range s.Props {
		b := readPNG(t, siteDir, p.Sprite).Bounds()
		if b.Dx() != p.W || b.Dy() != p.H {
			t.Errorf("prop %s is %dx%d in the file and %dx%d in scene.json", p.Sprite, b.Dx(), b.Dy(), p.W, p.H)
		}
	}
	fixed := map[string][2]int{s.Desk.Sprites["desk"]: {80, 55}, s.Desk.Sprites["empty"]: {80, 55},
		s.Desk.Sprites["bubble_needs_you"]: {24, 24}, s.Desk.Sprites["glow"]: {20, 20}}
	for _, fig := range s.Figures {
		for _, f := range fig {
			fixed[f] = [2]int{34, 53}
		}
	}
	for f, want := range fixed {
		b := readPNG(t, siteDir, f).Bounds()
		if b.Dx() != want[0] || b.Dy() != want[1] {
			t.Errorf("%s is %dx%d, the desk cell draws it at %dx%d", f, b.Dx(), b.Dy(), want[0], want[1])
		}
	}
	wb := readPNG(t, siteDir, s.Room.Wall).Bounds()
	if wb.Dx() != s.Room.WallTile || wb.Dy() != s.Room.WallH {
		t.Errorf("wall tile is %dx%d, scene.json says %dx%d", wb.Dx(), wb.Dy(), s.Room.WallTile, s.Room.WallH)
	}
	for _, g := range s.GagList {
		if g.Show.Sprite == "" {
			continue
		}
		b := readPNG(t, siteDir, g.Show.Sprite).Bounds()
		if g.Show.W != b.Dx() || g.Show.H != b.Dy() {
			t.Errorf("gag sprite %s is %dx%d, scene.json says %dx%d", g.Show.Sprite, b.Dx(), b.Dy(), g.Show.W, g.Show.H)
		}
	}
	pv := readPNG(t, siteDir, "preview.png").Bounds()
	if pv.Dx()*9 != pv.Dy()*16 {
		t.Errorf("preview.png is %dx%d, the picker wants 16:9", pv.Dx(), pv.Dy())
	}
}

// Every PNG is cropped tight: a prop or gag picture has a visible pixel on each edge.
func TestSceneSiteCroppedTight(t *testing.T) {
	s := loadSite(t)
	var files []string
	for _, p := range s.Props {
		files = append(files, p.Sprite)
	}
	for _, g := range s.GagList {
		if g.Show.Sprite != "" {
			files = append(files, g.Show.Sprite)
		}
	}
	files = append(files, s.NoFar.Frames...)
	for _, f := range files {
		im := readPNG(t, siteDir, f)
		b := im.Bounds()
		visible := func(x, y int) bool { _, _, _, a := im.At(x, y).RGBA(); return a > 0 }
		edge := map[string]bool{}
		for x := b.Min.X; x < b.Max.X; x++ {
			if visible(x, b.Min.Y) {
				edge["top"] = true
			}
			if visible(x, b.Max.Y-1) {
				edge["bottom"] = true
			}
		}
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if visible(b.Min.X, y) {
				edge["left"] = true
			}
			if visible(b.Max.X-1, y) {
				edge["right"] = true
			}
		}
		for _, side := range []string{"top", "bottom", "left", "right"} {
			if !edge[side] {
				t.Errorf("%s has an empty %s edge: crop it tight", f, side)
			}
		}
	}
}

func TestSceneSiteASCII(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(siteDir, "scene.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range b {
		if c > 127 || (c < 32 && c != '\n') {
			t.Fatalf("scene.json byte %d is %d: pure ASCII and LF only", i, c)
		}
	}
	for _, name := range []string{"../../../tools/station_atlas/draw_scene_site.py"} {
		src, err := os.ReadFile(filepath.Join(siteDir, name))
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range src {
			if c > 127 || c == '\r' {
				t.Fatalf("%s byte %d is %d: pure ASCII and LF only", name, i, c)
			}
		}
	}
}

// Wall props of the site at 240, 400 and 800 px: none crosses the room edge, none overlaps, the
// window (priority 1) stays in the narrowest room that holds it, a narrower room keeps no more.
func TestSceneSiteWallFit(t *testing.T) {
	s := loadSite(t)
	prev := -1
	for _, w := range []int{60, 120, 240, 400, 800} {
		kept := fitPropsModel(s.Props, w)
		for i, a := range kept {
			if a.Dx+a.W > w {
				t.Errorf("room %d px: %s crosses the edge", w, a.Sprite)
			}
			for _, b := range kept[i+1:] {
				if a.Dx < b.Dx+b.W && b.Dx < a.Dx+a.W {
					t.Errorf("room %d px: %s and %s overlap", w, a.Sprite, b.Sprite)
				}
			}
		}
		if len(kept) < prev {
			t.Errorf("room %d px keeps %d wall props, a narrower room kept %d", w, len(kept), prev)
		}
		prev = len(kept)
	}
	if got := fitPropsModel(s.Props, 70); len(got) == 0 || got[0].Priority != 1 {
		t.Errorf("a 70 px room keeps %+v, want the priority 1 prop first", got)
	}
	if got := fitPropsModel(s.Props, 800); len(got) != 5 {
		t.Errorf("an 800 px room keeps %d wall props, want 5", len(got))
	}
}

type rectP struct{ x0, y0, x1, y1 int }

func (a rectP) hit(b rectP) bool { return a.x0 < b.x1 && b.x0 < a.x1 && a.y0 < b.y1 && b.y0 < a.y1 }

// fitCornersModel mirrors fitCorners of main.js: the corner and edge props, in priority order,
// kept when inside the room below the wall, clear of the desk area and of a kept prop.
func fitCornersModel(props []sceneProp, roomW, roomH, wallH, desks int) []sceneProp {
	const cellW, cellH, rowH, gap, rightPad = 104, 104, 16, 8, 70
	perRow := (roomW - 8 - rightPad + gap) / (cellW + 4 + gap)
	if perRow < 1 {
		perRow = 1
	}
	rows := (desks + perRow - 1) / perRow
	if rows < 1 {
		rows = 1
	}
	deskBottom := wallH + 8 + rows*(cellH+3*rowH+4) + (rows-1)*gap + 8
	deskRect := rectP{0, wallH, roomW - rightPad, deskBottom}
	var list []sceneProp
	for _, p := range props {
		if p.Zone != "wall" {
			list = append(list, p)
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Priority < list[j].Priority })
	var kept []sceneProp
	var rects []rectP
	for _, p := range list {
		var r rectP
		switch p.Zone {
		case "corner_tr", "edge_right":
			r = rectP{roomW - p.Dx - p.W, p.Dy, roomW - p.Dx, p.Dy + p.H}
		case "corner_bl", "front":
			r = rectP{p.Dx, roomH - p.Dy - p.H, p.Dx + p.W, roomH - p.Dy}
		case "corner_br":
			r = rectP{roomW - p.Dx - p.W, roomH - p.Dy - p.H, roomW - p.Dx, roomH - p.Dy}
		default:
			r = rectP{p.Dx, p.Dy, p.Dx + p.W, p.Dy + p.H}
		}
		if r.x0 < 0 || r.x1 > roomW || r.y0 < wallH || r.y1 > roomH || r.hit(deskRect) {
			continue
		}
		clear := true
		for _, k := range rects {
			if r.hit(k) {
				clear = false
			}
		}
		if clear {
			kept = append(kept, p)
			rects = append(rects, r)
		}
	}
	return kept
}

// No corner or edge prop of either scene ever covers the desk area, whatever the room: wide,
// narrow, tall, short, one desk or two. Props leave by priority; the desks do not move.
func TestSceneCornersNeverCoverDesks(t *testing.T) {
	for _, dir := range []string{sceneDir, siteDir} {
		b, err := os.ReadFile(filepath.Join(dir, "scene.json"))
		if err != nil {
			t.Fatal(err)
		}
		var s sceneFile
		if err := jsonInto(string(b), &s); err != nil {
			t.Fatal(err)
		}
		for _, w := range []int{240, 400, 800} {
			for _, h := range []int{160, 240, 400, 600} {
				for _, desks := range []int{0, 1, 2} {
					kept := fitCornersModel(s.Props, w, h, s.Room.WallH, desks)
					for i, a := range kept {
						for _, c := range kept[i+1:] {
							if a.Zone == c.Zone && a.Dx < c.Dx+c.W && c.Dx < a.Dx+a.W && a.Zone == "corner_bl" {
								t.Errorf("%s room %dx%d: %s and %s overlap", dir, w, h, a.Sprite, c.Sprite)
							}
						}
					}
				}
			}
		}
		// A tall, wide room with one desk holds every corner prop of the scene.
		var corners int
		for _, p := range s.Props {
			if p.Zone != "wall" {
				corners++
			}
		}
		if got := fitCornersModel(s.Props, 800, 600, s.Room.WallH, 1); len(got) != corners {
			t.Errorf("%s: an 800x600 room with one desk keeps %d of %d corner props", dir, len(got), corners)
		}
		// A room too short for the desk row and a prop keeps no bottom-left prop (the right column is
		// the plant column and never holds a desk).
		for _, p := range fitCornersModel(s.Props, 800, s.Room.WallH+8+156+8, s.Room.WallH, 1) {
			if p.Zone == "corner_bl" || p.Zone == "front" {
				t.Errorf("%s: a room with no space under the desks still keeps %s", dir, p.Sprite)
			}
		}
	}
}

// The mod draws the per-state pictures of a scene: a figure for needs you and done, an empty desk
// picture, and the corner rule above.
func TestModDrawsSceneStates(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"function fitCorners(", "needs_you", "done", "empty", "this.zoneH", "rowCount"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	room := fnBody(t, src, "  renderRoom(")
	if !strings.Contains(room, "fitCorners(") {
		t.Error("renderRoom does not fit the corner props to the room (fitCorners)")
	}
	desk := fnBody(t, src, "  renderDesk(")
	if !strings.Contains(desk, `"desk_empty"`) {
		t.Error(`renderDesk does not draw the scene's empty desk picture ("desk_empty")`)
	}
	r := loadRules(t)
	for _, k := range []string{"agent_needs_you", "agent_done", "desk_empty"} {
		if r.Sprites[k] == "" {
			t.Errorf("rules.json sprites lacks %q, the fallback of a scene without that picture", k)
		}
	}
}

// THIRD-PARTY.md has a row for each kit the site pictures come from, and the licence file of the
// kit sits under tools/station_atlas (A-L8).
func TestSiteKitRows(t *testing.T) {
	root := "../../.."
	tp, err := os.ReadFile(filepath.Join(root, "THIRD-PARTY.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kit := range []struct{ row, file string }{
		{"Kenney Factory Kit", "KENNEY_FACTORY_KIT_LICENSE.txt"},
		{"Kenney Car Kit", "KENNEY_CAR_KIT_LICENSE.txt"},
	} {
		if !strings.Contains(string(tp), kit.row) {
			t.Errorf("THIRD-PARTY.md has no row %q", kit.row)
		}
		if _, err := os.Stat(filepath.Join(root, "tools", "station_atlas", kit.file)); err != nil {
			t.Errorf("licence file %s is missing: %v", kit.file, err)
		}
	}
}
