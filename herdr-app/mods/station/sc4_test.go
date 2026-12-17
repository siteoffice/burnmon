package station

// Chain A3, turn SC.4: No.Far, the gag engine, the theme picker and the catalog and layout
// lines (scene spec 2026-12-06, scopes 5 and 6). No JavaScript runs here: scene files and
// rules.json are read as data, main.js as source. The Go models below mirror the pure
// functions of main.js (nofarAdvance, nofarSay, deskGagKeys, stateGagKeys, gagPos,
// deskBottom, pickerCards); the source tests keep each name and its key numbers together.

import (
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const scenesRoot = "../../scenes"

var sceneNames = []string{"station", "site"}

type sc4Gag struct {
	When string `json:"when"`
	Show struct {
		Sprite string `json:"sprite"`
		Line   string `json:"line"`
		Motion string `json:"motion"`
		Text   string `json:"text"`
		W      int    `json:"w"`
		H      int    `json:"h"`
		At     string `json:"at"`
		Swap   string `json:"swap"`
	} `json:"show"`
	Hover string `json:"hover"`
}

type sc4Scene struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Credits []struct {
		Source  string `json:"source"`
		Licence string `json:"licence"`
	} `json:"credits"`
	Props []sceneProp `json:"props"`
	NoFar struct {
		Frames   []string `json:"frames"`
		W        int      `json:"w"`
		H        int      `json:"h"`
		Lines    []string `json:"lines"`
		SayEvery int      `json:"say_every"`
	} `json:"nofar"`
	Gags []sc4Gag `json:"gags"`
}

func loadSC4Scene(t *testing.T, name string) sc4Scene {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(scenesRoot, name, "scene.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s sc4Scene
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatalf("%s scene.json: %v", name, err)
	}
	return s
}

type sc4Rules struct {
	Nofar struct {
		FixedLines []string `json:"fixed_lines"`
		StepPx     int      `json:"step_px"`
		SayTicks   int      `json:"say_ticks"`
		GlideMS    int      `json:"glide_ms"`
	} `json:"nofar"`
	Gags         map[string]float64 `json:"gags"`
	SceneSetArgv []string           `json:"scene_set_argv"`
	Words        map[string]string  `json:"words"`
}

func loadSC4Rules(t *testing.T) sc4Rules {
	t.Helper()
	var r sc4Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

func isASCIIText(s string) bool {
	for _, c := range []byte(s) {
		if c > 127 || (c < 32 && c != '\n') {
			return false
		}
	}
	return true
}

// ---- No.Far ----

func TestNoFarInBothScenes(t *testing.T) {
	r := loadSC4Rules(t)
	for _, name := range sceneNames {
		s := loadSC4Scene(t, name)
		n := s.NoFar
		if len(n.Frames) != 2 || n.W <= 0 || n.H <= 0 || n.SayEvery < 3 {
			t.Fatalf("%s: nofar = %+v, want two frames, a size and say_every of 3 or more", name, n)
		}
		for _, f := range n.Frames {
			fh, err := os.Open(filepath.Join(scenesRoot, name, f))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			im, err := png.Decode(fh)
			fh.Close()
			if err != nil {
				t.Fatalf("%s %s: %v", name, f, err)
			}
			if b := im.Bounds(); b.Dx() != n.W || b.Dy() != n.H {
				t.Errorf("%s %s is %dx%d, scene.json says %dx%d", name, f, b.Dx(), b.Dy(), n.W, n.H)
			}
		}
		if len(n.Lines) < 3 {
			t.Errorf("%s: %d theme lines, want 3 or more", name, len(n.Lines))
		}
		fixed := map[string]bool{}
		for _, l := range r.Nofar.FixedLines {
			fixed[l] = true
		}
		for _, l := range n.Lines {
			if l == "" || len(l) > 24 || !isASCIIText(l) || fixed[l] {
				t.Errorf("%s: theme line %q is empty, over 24 characters, not ASCII or one of the fixed four", name, l)
			}
		}
		drawn := false
		for _, c := range s.Credits {
			if strings.Contains(c.Source, "No.Far") && strings.Contains(c.Source, "drawn for ZND") && c.Licence == "CC0" {
				drawn = true
			}
		}
		if !drawn {
			t.Errorf("%s: credits[] has no row \"drawn for ZND\" naming No.Far with licence CC0", name)
		}
	}
}

func TestNoFarFixedLines(t *testing.T) {
	r := loadSC4Rules(t)
	want := []string{"help!", "can I help you?", "please clean!!", "?"}
	if strings.Join(r.Nofar.FixedLines, "|") != strings.Join(want, "|") {
		t.Errorf("nofar.fixed_lines = %q, want %q", r.Nofar.FixedLines, want)
	}
	if r.Nofar.StepPx <= 0 || r.Nofar.SayTicks < 1 || r.Nofar.GlideMS <= 0 {
		t.Errorf("nofar numbers = %+v", r.Nofar)
	}
}

type nfPos struct{ Room, X int }

// nofarAdvance mirrors the function of main.js: one data tick moves No.Far step px to the
// right along the front of its room; at the edge it enters the next room, after the last it
// returns to the first. An unknown room width keeps it where it is.
func nofarAdvance(p nfPos, rooms, roomW, w, step int) nfPos {
	if rooms < 1 {
		return nfPos{}
	}
	if roomW <= 0 {
		return p
	}
	x := p.X + step
	if x+w > roomW {
		return nfPos{(p.Room + 1) % rooms, 0}
	}
	return nfPos{p.Room, x}
}

func TestNoFarWalksRoomToRoom(t *testing.T) {
	r := loadSC4Rules(t)
	step := r.Nofar.StepPx
	p := nfPos{0, 0}
	moved := 0
	for i := 0; i < 400 && p.Room == 0; i++ {
		q := nofarAdvance(p, 3, 200, 18, step)
		if q.Room == 0 && q.X != p.X+step {
			t.Fatalf("tick %d: x went %d to %d, want a step of %d", i, p.X, q.X, step)
		}
		p = q
		moved++
	}
	if p.Room != 1 || p.X != 0 || moved < 3 {
		t.Errorf("after the edge No.Far is at %+v after %d ticks, want room 1 at 0", p, moved)
	}
	seen := map[int]bool{}
	for i := 0; i < 2000; i++ {
		p = nofarAdvance(p, 3, 200, 18, step)
		seen[p.Room] = true
	}
	if len(seen) != 3 {
		t.Errorf("No.Far visited rooms %v, want all three", seen)
	}
	if got := nofarAdvance(nfPos{0, 40}, 1, 200, 18, step); got.Room != 0 {
		t.Errorf("with one room No.Far stays in it, got %+v", got)
	}
	if got := nofarAdvance(nfPos{2, 30}, 3, 0, 18, step); got != (nfPos{2, 30}) {
		t.Errorf("an unknown room width must keep the position, got %+v", got)
	}
	if got := nofarAdvance(nfPos{5, 30}, 0, 200, 18, step); got != (nfPos{}) {
		t.Errorf("no rooms gives %+v", got)
	}
}

// nofarSay mirrors the function of main.js: a line shows for sayTicks ticks every sayEvery
// ticks, and the next window shows the next line of the pool.
func nofarSay(tick, every, ticks int, pool []string) string {
	if every < 1 || len(pool) == 0 || tick%every >= ticks {
		return ""
	}
	return pool[(tick/every)%len(pool)]
}

func TestNoFarSaysAllFixedLines(t *testing.T) {
	r := loadSC4Rules(t)
	s := loadSC4Scene(t, "site")
	pool := append(append([]string{}, r.Nofar.FixedLines...), s.NoFar.Lines...)
	every, ticks := s.NoFar.SayEvery, r.Nofar.SayTicks
	if ticks >= every {
		t.Fatalf("say_ticks %d must be below say_every %d, or No.Far never goes quiet", ticks, every)
	}
	if nofarSay(0, every, ticks, pool) != pool[0] || nofarSay(ticks, every, ticks, pool) != "" || nofarSay(every, every, ticks, pool) != pool[1] {
		t.Error("the say window is wrong")
	}
	said := map[string]bool{}
	for tick := 0; tick < every*len(pool); tick++ {
		if l := nofarSay(tick, every, ticks, pool); l != "" {
			said[l] = true
		}
	}
	for _, l := range pool {
		if !said[l] {
			t.Errorf("the line %q is never said in one round", l)
		}
	}
}

// No.Far is never selectable and never counted: renderNoFar has no id, click, focus or tab
// stop, and the room's desk count is made from the desks alone.
func TestNoFarIsNotADesk(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderNoFar(")
	for _, bad := range []string{".id(", ".on_click(", ".track_focus(", ".tab_index(", ".on_key_down("} {
		if strings.Contains(body, bad) {
			t.Errorf("renderNoFar uses %s: No.Far is never selectable", bad)
		}
	}
	room := fnBody(t, src, "  renderRoom(")
	if !strings.Contains(room, "this.renderNoFar(") {
		t.Error("renderRoom does not draw No.Far")
	}
	count := regexp.MustCompile(`const realDesks = [^\n]*\n`).FindString(room)
	if count == "" || strings.Contains(strings.ToLower(count), "nofar") {
		t.Errorf("the desk count line = %q, must not mention No.Far", count)
	}
	if strings.Contains(strings.ToLower(fnBody(t, src, "  countLine(")), "nofar") {
		t.Error("the agent count of the inspector counts No.Far")
	}
}

// The robot walks only where it covers no desk or name: its strip below the desk rows must
// fit, else it is not drawn in that room (props leave before anything overlaps).
func deskBottomModel(roomW, wallH, desks int) int {
	const cellW, cellH, rowH, gap, rightPad = 104, 104, 16, 8, 70
	perRow := (roomW - 8 - rightPad + gap) / (cellW + 4 + gap)
	if perRow < 1 {
		perRow = 1
	}
	rows := (desks + perRow - 1) / perRow
	if rows < 1 {
		rows = 1
	}
	return wallH + 8 + rows*(cellH+3*rowH+4) + (rows-1)*gap + 8
}

func TestNoFarOnlyWhereItFits(t *testing.T) {
	s := loadSC4Scene(t, "site")
	h := s.NoFar.H
	fits := func(roomW, roomH, wallH, desks int) bool {
		// 4 px under the robot and 20 px above it for its line (NOFAR_LINE_H of main.js)
		return roomH > 0 && deskBottomModel(roomW, wallH, desks)+h+4+20 <= roomH
	}
	if !fits(600, 400, 40, 1) {
		t.Error("one desk in a 600 by 400 room must leave room for No.Far")
	}
	if fits(300, 260, 40, 6) {
		t.Error("six desks in a 300 by 260 room must not draw No.Far over a name")
	}
	if fits(600, 0, 40, 1) {
		t.Error("an unknown room height draws no No.Far")
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "function deskBottom(") || !strings.Contains(fnBody(t, src, "  renderNoFar("), "deskBottom(") {
		t.Error("main.js does not use deskBottom to keep No.Far clear of the desks")
	}
	if !strings.Contains(topBody(t, src, "function fitCorners("), "deskBottom(") {
		t.Error("fitCorners and No.Far must share one deskBottom")
	}
}

// The data tick: No.Far advances only when the BurnMon snapshot or the collector's burn state
// is newer than the last one seen, so it stops when both are off (spec scope 5, rule of 2.4).
func TestNoFarAdvancesOnDataTickOnly(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  async tickData(")
	for _, need := range []string{"written_at", "atMs", "nofarAdvance(", "znd.burn.state"} {
		if !strings.Contains(body, need) {
			t.Errorf("tickData lacks %q", need)
		}
	}
	if n := strings.Count(src, "nofarAdvance("); n != 2 {
		t.Errorf("nofarAdvance appears %d times, want its definition and the one call in tickData", n)
	}
	body = fnBody(t, src, "  renderNoFar(")
	if !strings.Contains(body, `transition("left"`) || !strings.Contains(body, "this.motion") {
		t.Error("No.Far must glide with a native transition on left, behind the one motion flag")
	}
	if strings.Contains(body, "timer") {
		t.Error("renderNoFar starts a timer: only the data tick moves No.Far")
	}
}

// Every .loop of main.js sits behind the one motion flag (spec scope 8 of the Station).
func TestEveryLoopBehindMotionFlag(t *testing.T) {
	src := readFile(t, "main.js")
	for at := 0; ; {
		i := strings.Index(src[at:], ".loop(")
		if i < 0 {
			break
		}
		i += at
		from := i - 70
		if from < 0 {
			from = 0
		}
		if !strings.Contains(src[from:i], "this.motion") {
			t.Errorf("a .loop( at byte %d is not behind this.motion: %q", i, src[from:i+6])
		}
		at = i + 6
	}
}

// ---- gags ----

var allGagKeys = []string{"idle_10min", "idle_60min", "needs_you_5min", "needs_you_20min", "all_idle",
	"all_working", "done_just_now", "burn_high", "no_agents", "friday_late", "night"}

type agFx struct {
	Status string
	AgeS   int
}

func gagLimit(r sc4Rules, k string) int { return int(r.Gags[k]) }

// deskGagKeys mirrors the function of main.js: the keys of one desk. A desk idle for an hour
// has both mugs, so a later key includes the earlier one.
func deskGagKeys(r sc4Rules, status string, ageS int) []string {
	var out []string
	switch status {
	case "idle":
		if ageS >= gagLimit(r, "idle_10min") {
			out = append(out, "idle_10min")
		}
		if ageS >= gagLimit(r, "idle_60min") {
			out = append(out, "idle_60min")
		}
	case "blocked":
		if ageS >= gagLimit(r, "needs_you_5min") {
			out = append(out, "needs_you_5min")
		}
		if ageS >= gagLimit(r, "needs_you_20min") {
			out = append(out, "needs_you_20min")
		}
	}
	return out
}

// stateGagKeys mirrors the function of main.js: the keys of the whole Station.
func stateGagKeys(r sc4Rules, list []agFx, tpm float64, weekday, hour int) []string {
	var out []string
	if len(list) == 0 {
		out = append(out, "no_agents")
	} else {
		idle, work := 0, 0
		for _, a := range list {
			switch a.Status {
			case "idle":
				idle++
			case "working":
				work++
			}
			if a.Status == "done" && a.AgeS <= gagLimit(r, "done_just_now") {
				out = append(out, "done_just_now")
			}
		}
		if idle == len(list) {
			out = append(out, "all_idle")
		}
		if work == len(list) {
			out = append(out, "all_working")
		}
	}
	if tpm >= r.Gags["burn_high_tpm"] {
		out = append(out, "burn_high")
	}
	if weekday == 5 && hour >= gagLimit(r, "friday_from") {
		out = append(out, "friday_late")
	}
	if hour >= gagLimit(r, "night_from") || hour < gagLimit(r, "night_to") {
		out = append(out, "night")
	}
	return out
}

func has(list []string, k string) bool {
	for _, x := range list {
		if x == k {
			return true
		}
	}
	return false
}

// Every gag key fires on its fixture state and not otherwise.
func TestGagKeysFireOnTheirFixture(t *testing.T) {
	r := loadSC4Rules(t)
	for _, k := range []string{"idle_10min", "idle_60min", "needs_you_5min", "needs_you_20min", "done_just_now",
		"friday_from", "night_from", "night_to", "burn_high_tpm"} {
		if r.Gags[k] <= 0 && k != "night_to" {
			t.Fatalf("rules.json gags.%s = %v, want a number above 0", k, r.Gags[k])
		}
	}
	quiet := []agFx{{"working", 30}, {"idle", 60}}
	if got := stateGagKeys(r, quiet, 0, 2, 12); len(got) != 0 {
		t.Errorf("a quiet Tuesday noon fires %v, want nothing", got)
	}
	cases := []struct {
		key  string
		keys []string
	}{
		{"idle_10min", deskGagKeys(r, "idle", 10*60)},
		{"idle_60min", deskGagKeys(r, "idle", 60*60)},
		{"needs_you_5min", deskGagKeys(r, "blocked", 5*60)},
		{"needs_you_20min", deskGagKeys(r, "blocked", 20*60)},
		{"all_idle", stateGagKeys(r, []agFx{{"idle", 5}, {"idle", 9}}, 0, 2, 12)},
		{"all_working", stateGagKeys(r, []agFx{{"working", 5}, {"working", 9}}, 0, 2, 12)},
		{"done_just_now", stateGagKeys(r, []agFx{{"done", 20}, {"idle", 9}}, 0, 2, 12)},
		{"burn_high", stateGagKeys(r, quiet, r.Gags["burn_high_tpm"], 2, 12)},
		{"no_agents", stateGagKeys(r, nil, 0, 2, 12)},
		{"friday_late", stateGagKeys(r, quiet, 0, 5, 17)},
		{"night", stateGagKeys(r, quiet, 0, 2, 23)},
	}
	for _, c := range cases {
		if !has(c.keys, c.key) {
			t.Errorf("key %s does not fire on its fixture: %v", c.key, c.keys)
		}
	}
	not := []struct {
		key  string
		keys []string
	}{
		{"idle_10min", deskGagKeys(r, "idle", 10*60-1)},
		{"idle_60min", deskGagKeys(r, "idle", 59*60)},
		{"idle_10min", deskGagKeys(r, "working", 3600*5)},
		{"needs_you_5min", deskGagKeys(r, "blocked", 4*60)},
		{"needs_you_20min", deskGagKeys(r, "blocked", 19*60)},
		{"needs_you_5min", deskGagKeys(r, "idle", 3600)},
		{"all_idle", stateGagKeys(r, []agFx{{"idle", 5}, {"working", 9}}, 0, 2, 12)},
		{"all_idle", stateGagKeys(r, nil, 0, 2, 12)},
		{"all_working", stateGagKeys(r, []agFx{{"working", 5}, {"idle", 9}}, 0, 2, 12)},
		{"done_just_now", stateGagKeys(r, []agFx{{"done", 3600}}, 0, 2, 12)},
		{"burn_high", stateGagKeys(r, quiet, r.Gags["burn_high_tpm"]-1, 2, 12)},
		{"no_agents", stateGagKeys(r, quiet, 0, 2, 12)},
		{"friday_late", stateGagKeys(r, quiet, 0, 5, 12)},
		{"friday_late", stateGagKeys(r, quiet, 0, 4, 17)},
		{"night", stateGagKeys(r, quiet, 0, 2, 12)},
	}
	for _, c := range not {
		if has(c.keys, c.key) {
			t.Errorf("key %s fires where it must not: %v", c.key, c.keys)
		}
	}
	if !has(deskGagKeys(r, "idle", 3600), "idle_10min") {
		t.Error("an hour of idle must keep the first mug as well")
	}
	src := readFile(t, "main.js")
	dk := topBody(t, src, "function deskGagKeys(")
	for _, k := range []string{"idle_10min", "idle_60min", "needs_you_5min", "needs_you_20min"} {
		if !strings.Contains(dk, k) {
			t.Errorf("deskGagKeys of main.js lacks %q", k)
		}
	}
	sk := topBody(t, src, "function stateGagKeys(")
	for _, k := range []string{"all_idle", "all_working", "done_just_now", "burn_high", "no_agents", "friday_late", "night"} {
		if !strings.Contains(sk, k) {
			t.Errorf("stateGagKeys of main.js lacks %q", k)
		}
	}
}

type gpos struct {
	X  string
	Xv int
	Y  string
	Yv int
}

// gagPos mirrors the function of main.js: a gag picture attached to a prop. dx moves right and
// dy moves down from the prop's top left corner, and the result uses the same edges as the
// prop does, so it follows the prop in every zone.
func gagPos(p sceneProp, dx, dy, h int) gpos {
	var g gpos
	switch p.Zone {
	case "corner_tr", "edge_right", "corner_br":
		g.X, g.Xv = "right", p.Dx-dx
	default:
		g.X, g.Xv = "left", p.Dx+dx
	}
	switch p.Zone {
	case "corner_bl", "front", "corner_br":
		g.Y, g.Yv = "bottom", p.Dy+p.H-dy-h
	default:
		g.Y, g.Yv = "top", p.Dy+dy
	}
	return g
}

func TestGagPosFollowsItsProp(t *testing.T) {
	gen := sceneProp{Zone: "corner_bl", Dx: 150, Dy: 4, W: 38, H: 50}
	if got := gagPos(gen, 14, -22, 22); got != (gpos{"left", 164, "bottom", 54}) {
		t.Errorf("smoke above the generator = %+v", got)
	}
	wall := sceneProp{Zone: "wall", Dx: 12, Dy: 4, W: 44, H: 32}
	if got := gagPos(wall, 5, 6, 7); got != (gpos{"left", 17, "top", 10}) {
		t.Errorf("a gag on a wall prop = %+v", got)
	}
	plant := sceneProp{Zone: "corner_br", Dx: 8, Dy: 4, W: 26, H: 34}
	if got := gagPos(plant, 3, 2, 10); got != (gpos{"right", 5, "bottom", 26}) {
		t.Errorf("a gag on the right corner prop = %+v", got)
	}
	if !strings.Contains(topBody(t, readFile(t, "main.js"), "function gagPos("), "bottom") {
		t.Error("gagPos of main.js does not handle the bottom zones")
	}
}

// The gags of both scenes are data of the fixed keys, each shows one thing, every picture they
// name exists at the size they say, and the site holds a gag for all eleven keys.
func TestGagDataOfBothScenes(t *testing.T) {
	known := map[string]bool{}
	for _, k := range allGagKeys {
		known[k] = true
	}
	for _, name := range sceneNames {
		s := loadSC4Scene(t, name)
		props := map[string]bool{}
		for _, p := range s.Props {
			props[p.Sprite] = true
		}
		seen := map[string]bool{}
		for i, g := range s.Gags {
			if !known[g.When] {
				t.Errorf("%s gag %d: key %q is not a key of version 0", name, i, g.When)
			}
			seen[g.When] = true
			kinds := 0
			for _, on := range []bool{g.Show.Sprite != "", g.Show.Line != "", g.Show.Motion != ""} {
				if on {
					kinds++
				}
			}
			if kinds != 1 || g.Hover == "" {
				t.Errorf("%s gag %d (%s) must show one of sprite, line or motion and have a hover: %+v", name, i, g.When, g)
			}
			if !isASCIIText(g.Show.Line) || !isASCIIText(g.Show.Text) || !isASCIIText(g.Hover) {
				t.Errorf("%s gag %d has non ASCII text", name, i)
			}
			if strings.HasPrefix(g.Show.At, "prop:") && !props[strings.TrimPrefix(g.Show.At, "prop:")] {
				t.Errorf("%s gag %d is attached to %s, no prop of the scene", name, i, g.Show.At)
			}
			if g.Show.Motion != "" && (g.Show.Motion != "hum" || !strings.HasPrefix(g.Show.At, "prop:")) {
				t.Errorf("%s gag %d: motion %q at %q, version 0 knows hum on a prop", name, i, g.Show.Motion, g.Show.At)
			}
			if g.Show.Sprite != "" {
				fh, err := os.Open(filepath.Join(scenesRoot, name, g.Show.Sprite))
				if err != nil {
					t.Errorf("%s gag %d: %v", name, i, err)
					continue
				}
				im, err := png.Decode(fh)
				fh.Close()
				if err == nil && (im.Bounds().Dx() != g.Show.W || im.Bounds().Dy() != g.Show.H) {
					t.Errorf("%s gag %d: %s is %dx%d, scene.json says %dx%d", name, i, g.Show.Sprite, im.Bounds().Dx(), im.Bounds().Dy(), g.Show.W, g.Show.H)
				}
			}
		}
		if name == "site" {
			for _, k := range allGagKeys {
				if !seen[k] {
					t.Errorf("the site has no gag for %q", k)
				}
			}
		}
	}
	src := readFile(t, "main.js")
	for _, need := range []string{"function normGags(", "renderGagsOnDesk(", "gagLinesFor(", "activeGags("} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	if !strings.Contains(fnBody(t, src, "  renderRoom("), "gagSwaps") {
		t.Error("renderRoom does not apply the swaps of the night gag to the wall props")
	}
}

// ---- picker ----

func pickerCards(names []string, current string) []string {
	var out []string
	for _, n := range names {
		m := n
		if n == current {
			m = n + "*"
		}
		out = append(out, m)
	}
	return out
}

func TestPickerListsSceneFolders(t *testing.T) {
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	b, err := os.ReadFile(filepath.Join(scenesRoot, "index.json"))
	if err != nil {
		t.Fatalf("the picker reads scenes/index.json: %v", err)
	}
	if err := json.Unmarshal(b, &idx); err != nil || !isASCIIText(string(b)) {
		t.Fatalf("index.json: %v (pure ASCII needed)", err)
	}
	entries, err := os.ReadDir(scenesRoot)
	if err != nil {
		t.Fatal(err)
	}
	var folders []string
	for _, e := range entries {
		if e.IsDir() {
			folders = append(folders, e.Name())
		}
	}
	sort.Strings(folders)
	// NR.03 (F9): a folder may stay in the repo unlisted (the rooms scene "site"); a listed name
	// must be a folder.
	// NR.10, NR.15 and NR.20: the office, the war room and the station place are built and not listed until their listing gate (P.5).
	// DA.20: the building site (a stage scene) is built and not listed until its listing gate (DA.25).
	// DN.09: building-site-v2 passed its listing gate and is listed first.
	// DN.14: orbital-yard passed its listing gate and is listed after the building site.
	// 2026-12-14 (Wilco, hub chat): office, war-room and station-place passed their listing gate; the old rooms
	// scene "station" left the picker and stays in the repo unlisted.
	unlisted := map[string]bool{"site": true, "station": true, "building-site": true}
	have := map[string]bool{}
	for _, f := range folders {
		have[f] = true
	}
	for _, n := range idx.Scenes {
		if !have[n] {
			t.Errorf("index.json lists %q, which is not a scene folder (%v)", n, folders)
		}
	}
	listed := map[string]bool{}
	for _, n := range idx.Scenes {
		listed[n] = true
	}
	for _, f := range folders {
		if !listed[f] && !unlisted[f] {
			t.Errorf("scene folder %q is not in index.json %v", f, idx.Scenes)
		}
	}
	for _, n := range idx.Scenes {
		pv, err := os.Open(filepath.Join(scenesRoot, n, "preview.png"))
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		im, err := png.Decode(pv)
		pv.Close()
		if err != nil || im.Bounds().Dx()*9 != im.Bounds().Dy()*16 {
			t.Errorf("%s preview.png must be a 16:9 PNG (%v)", n, err)
		}
	}
	cards := pickerCards(idx.Scenes, "building-site-v2")
	marked := 0
	for _, c := range cards {
		if strings.HasSuffix(c, "*") {
			marked++
		}
	}
	for _, c := range pickerCards(idx.Scenes, "no-such-scene") {
		if strings.HasSuffix(c, "*") {
			marked++
		}
	}
	if marked != 1 {
		t.Errorf("cards = %v, want exactly the current one marked", cards)
	}
}

func TestPickerSourceAndCalls(t *testing.T) {
	src := readFile(t, "main.js")
	r := loadSC4Rules(t)
	if strings.Join(r.SceneSetArgv, " ") != "settings set scene {name} --yes" {
		t.Errorf("scene_set_argv = %v", r.SceneSetArgv)
	}
	for _, w := range []string{"themes_title", "skins_title", "scene_current"} {
		if r.Words[w] == "" {
			t.Errorf("rules.json words.%s is missing", w)
		}
	}
	if r.Words["skins_title"] != "Skins" {
		t.Errorf("skins_title = %q", r.Words["skins_title"])
	}
	for _, need := range []string{"function pickerCards(", `case "themes"`, "renderThemes(", "async pickScene(", "scenes/index.json", "znd.view.before"} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	pick := fnBody(t, src, "  async pickScene(")
	if !strings.Contains(pick, "setShared(SCENE_SLOT") || !strings.Contains(pick, "scene_set_argv") || !strings.Contains(pick, "zndRun(") {
		t.Error("a click must set the shared value and run the settings call")
	}
	if strings.Contains(pick, "confirm") || strings.Contains(pick, "strip") {
		t.Error("the picker asks no confirm: a look is undone with one more click")
	}
	th := fnBody(t, src, "  renderThemes(")
	for _, need := range []string{"this.button(\"back\"", "on_window_mouse_up", "image(c.image)", "miniCockpit(", "theme_in_use", "tooltip("} {
		if !strings.Contains(th, need) {
			t.Errorf("renderThemes lacks %q (Back, mouse back, preview, skins section, current mark, hover)", need)
		}
	}
	back := fnBody(t, src, "  goBackThemes(")
	if !strings.Contains(back, "znd.view.before") || !strings.Contains(back, "layout.select") {
		t.Error("goBackThemes must return to the view before")
	}
}

// ---- layout, dock, catalog, recipe ----

func TestLayoutHasThemesChild(t *testing.T) {
	var n lnode
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/layouts/groundwork.json")), &n); err != nil {
		t.Fatal(err)
	}
	byID := map[string]lnode{}
	parent := map[string]string{}
	walkLayout(n, func(x lnode, p string) { byID[x.ID] = x; parent[x.ID] = p })
	th, ok := byID["themes"]
	props, _ := th.Content["props"].(map[string]any)
	if !ok || th.Content["mod"] != "station" || props["view"] != "themes" || parent["themes"] != "centre" {
		t.Fatalf("themes block = %+v, want mod station, view themes, inside centre", th)
	}
	centre := byID["centre"]
	ids := []string{}
	for _, c := range centre.Children {
		ids = append(ids, c.ID)
	}
	if centre.Active != "terminals" || strings.Join(ids, ",") != "terminals,settings,waits,burn,git,rules,skills,machine,files,browser,review,plan,hub-pass,run,themes,world" {
		t.Errorf("centre = active %q, children %v", centre.Active, ids)
	}
}

func TestDockButtonThemeBetween(t *testing.T) {
	nm := readFile(t, "../next-move/main.js")
	dock := fnBody(t, nm, "renderDock(cx) {")
	st, th, tm := strings.Index(dock, `"dock-station"`), strings.Index(dock, `"dock-theme"`), strings.Index(dock, `"dock-terminals"`)
	if !(st >= 0 && th > st && tm > th) {
		t.Fatalf("dock-station (%d), dock-theme (%d), dock-terminals (%d) must come in that order", st, th, tm)
	}
	if !strings.Contains(dock, `"Theme"`) || !strings.Contains(dock, `showCentre("themes")`) || !strings.Contains(dock, "znd.view.before") {
		t.Error(`the Theme button must say "Theme", remember the view before and call showCentre("themes")`)
	}
}

func TestCatalogAndRecipeSC4(t *testing.T) {
	var rows []struct {
		ID   string `json:"id"`
		Does string `json:"does"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/catalog.json")), &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ID == "station" {
			if !strings.Contains(r.Does, "scene") || !strings.Contains(r.Does, "No.Far") {
				t.Errorf("station does = %q, want it to name the scenes and No.Far", r.Does)
			}
		}
	}
	rec := readFile(t, "RECIPE.md")
	if !regexp.MustCompile("(?m)^runs: .*znd settings set scene").MatchString(rec) || !regexp.MustCompile("(?m)^acts: yes$").MatchString(rec) {
		t.Error("RECIPE.md must list znd settings set scene in its runs: line and keep acts: yes")
	}
	for _, need := range []string{"No.Far", "Theme", "scenes", "scene.json"} {
		if !strings.Contains(rec, need) {
			t.Errorf("RECIPE.md does not mention %q", need)
		}
	}
}

func TestSC4ASCII(t *testing.T) {
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "../../scenes/index.json", "../../scenes/site/scene.json",
		"../../scenes/station/scene.json", "../../../tools/station_atlas/draw_nofar.py", "../next-move/main.js",
		"../../layouts/groundwork.json", "../../catalog.json"} {
		b, err := os.ReadFile(filepath.FromSlash(f))
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		for i, c := range b {
			if c > 127 || c == '\r' {
				t.Errorf("%s byte %d is %d: pure ASCII and LF only", f, i, c)
				break
			}
		}
	}
}
