package station

// Run SE, turn SE.6: life in the place (E6), the appearance of a light skin (E8). No JavaScript
// runs here: main.js is read as source, rules.json and place.json as data, and the Go models
// below mirror the pure functions of main.js (placeWalkIndex, placeNofarNodes, placePigeonPost,
// placeLife), as the SE.5 tests do.

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
)

// placeWalkIndexModel is placeWalkIndex of main.js: a ping-pong over n stops, one step per data tick.
func placeWalkIndexModel(tick, n int) int {
	if n < 2 {
		return 0
	}
	period := 2 * (n - 1)
	k := ((tick % period) + period) % period
	if k < n {
		return k
	}
	return period - k
}

func TestPlaceWalkPingPongs(t *testing.T) {
	want := []int{0, 1, 2, 1, 0, 1, 2}
	for tick, w := range want {
		if got := placeWalkIndexModel(tick, 3); got != w {
			t.Errorf("tick %d of 3 stops: stop %d, want %d", tick, got, w)
		}
	}
	if placeWalkIndexModel(9, 1) != 0 || placeWalkIndexModel(9, 0) != 0 {
		t.Errorf("fewer than two stops must stay at stop 0")
	}
}

// placeNofarNodesModel is placeNofarNodes of main.js: the stops of No.Far on the main path row,
// the doors and the gate foot (or every second tile when it sweeps), sorted, no repeat.
func placeNofarNodesModel(doors []int, gx, x0, x1 int, sweep bool) []int {
	set := map[int]bool{}
	if sweep {
		for x := x0; x <= x1; x += 2 {
			set[x] = true
		}
	} else {
		for _, d := range doors {
			set[d] = true
		}
		set[gx] = true
	}
	var out []int
	for x := range set {
		out = append(out, x)
	}
	sort.Ints(out)
	return out
}

func TestPlaceNofarStops(t *testing.T) {
	got := placeNofarNodesModel([]int{7, 20, 30}, 20, 7, 31, false)
	if len(got) != 3 || got[0] != 7 || got[1] != 20 || got[2] != 30 {
		t.Errorf("stops = %v, want the doors 7, 20, 30 once each (the gate foot 20 equals a door)", got)
	}
	got = placeNofarNodesModel([]int{7, 30}, 18, 7, 31, false)
	if len(got) != 3 || got[1] != 18 {
		t.Errorf("stops = %v, want the gate foot 18 between the doors", got)
	}
	sw := placeNofarNodesModel([]int{7, 30}, 18, 7, 31, true)
	if len(sw) != 13 || sw[0] != 7 || sw[12] != 31 {
		t.Errorf("sweep stops = %v, want every second tile from 7 to 31", sw)
	}
}

// placePigeonPostModel is placePigeonPost of main.js: the fence posts stand every 4 tiles from
// tile 2; the post changes every 10 data ticks, by a sum of hashed steps that are never 0 mod n.
func placePigeonPostModel(tick, wt int) int {
	var posts []int
	for x := 2; x <= wt-3; x += 4 {
		posts = append(posts, x)
	}
	n := len(posts)
	if n == 0 {
		return 2
	}
	if n < 2 {
		return posts[0]
	}
	bucket := tick / 10
	if tick < 0 {
		bucket = 0
	}
	i := 0
	for b := 1; b <= bucket; b++ {
		h := uint32(b) * 2654435761
		i = (i + 1 + int(h%uint32(n-1))) % n
	}
	return posts[i]
}

func TestPlacePigeonMovesEveryTenTicks(t *testing.T) {
	const wt = 60
	for b := 0; b < 200; b++ {
		first := placePigeonPostModel(b*10, wt)
		for k := 1; k < 10; k++ {
			if got := placePigeonPostModel(b*10+k, wt); got != first {
				t.Fatalf("tick %d: post %d, the bucket started on %d", b*10+k, got, first)
			}
		}
		if next := placePigeonPostModel(b*10+10, wt); next == first {
			t.Fatalf("bucket %d and %d share post %d: the pigeon must go to another post", b, b+1, first)
		}
		if first < 2 || first > wt-3 || (first-2)%4 != 0 {
			t.Fatalf("post %d is not a fence post inside the yard", first)
		}
	}
}

type lifeDesk struct {
	Agent  bool
	Status string
}

// placeLifeModel is placeLife of main.js: crane (any agent works), mixer (every agent works, at
// least one) and the sweep (every agent idle, at least one).
func placeLifeModel(desks []lifeDesk) (anyW, all, idle bool) {
	n, w, i := 0, 0, 0
	for _, d := range desks {
		if !d.Agent {
			continue
		}
		n++
		if d.Status == "working" {
			w++
		}
		if d.Status == "idle" {
			i++
		}
	}
	return w > 0, n > 0 && w == n, n > 0 && i == n
}

func TestPlaceLifeFlags(t *testing.T) {
	cases := []struct {
		name  string
		desks []lifeDesk
		any   bool
		all   bool
		idle  bool
	}{
		{"no desk", nil, false, false, false},
		{"empty terminals only", []lifeDesk{{false, ""}}, false, false, false},
		{"one working", []lifeDesk{{true, "working"}, {false, ""}}, true, true, false},
		{"mixed", []lifeDesk{{true, "working"}, {true, "blocked"}}, true, false, false},
		{"all idle", []lifeDesk{{true, "idle"}, {true, "idle"}}, false, false, true},
	}
	for _, c := range cases {
		a, al, id := placeLifeModel(c.desks)
		if a != c.any || al != c.all || id != c.idle {
			t.Errorf("%s: any %v all %v idle %v, want %v %v %v", c.name, a, al, id, c.any, c.all, c.idle)
		}
	}
}

func TestPlaceLifeSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, want := range []string{
		"function placeWalkIndex(", "function placeNofarNodes(", "function placeMoverIndex(", "function placeLife(",
		"P.ground.night", "LP.night", "rd.picture.night", "NF.frames[tick", "MV.frames[tick", `"place-nofar"`, `"place-mover"`,
		"tick: this.tick",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q", want)
		}
	}
	// funcBody stops at the first indented call, so the whole of placeBuild is cut by its two ends
	i, j := strings.Index(src, "function placeBuild("), strings.Index(src, "export default class")
	if i < 0 || j < i {
		t.Fatal("main.js has no placeBuild before the class")
	}
	build := src[i:j]
	// a landmark frame steps on the data tick (a second whole picture would show two hooks)
	if !strings.Contains(src, "e.frames[tick % e.frames.length]") || !strings.Contains(src, "life.any") {
		t.Errorf("a life entry with frames must step on the data tick while its key is on")
	}
	// a loop part turns by a native loop while its key is on
	if !strings.Contains(src, "e.loop && on") || !strings.Contains(build, "loop: { from: 0, to: 1") {
		t.Errorf("a life entry with a loop must fade its part by a native loop while its key is on")
	}
	// the site data: the crane hook steps on any_working, the mixer drum loops on all_working
	pj := loadPlaceJSON(t)
	seen := map[string]string{}
	for _, l := range asList(pj["landmarks"]) {
		for _, lf := range asList(asMap(l)["life"]) {
			if asMap(lf)["overlay"] != nil {
				continue // the overlays of block L (NR.23) are tested in place_nr23_test.go
			}
			seen[asStr(asMap(l)["name"])] = asStr(asMap(lf)["key"])
		}
	}
	if seen["crane"] != "any_working" || seen["mixer"] != "all_working" || seen["generator"] != "burn_high" {
		t.Errorf("site life keys wrong: %v", seen)
	}
	// No.Far sweeps when every desk is idle, and is never an agent: no desk, no hit, no selection
	if !strings.Contains(build, "NF.sweep_key") || strings.Contains(build, `act: "nofar"`) {
		t.Errorf("No.Far sweeps on its sweep key and has no click")
	}
	// the place does not jump: the layout is picked from the cabins before any life is read
	if strings.Contains(funcBody(t, src, "function placePickLayout("), "life") {
		t.Errorf("placePickLayout must not read life (rule 6)")
	}
	img := funcBody(t, src, "\n  placeImage(")
	for _, want := range []string{"it.glide", "it.loop", "it.id", "it.tip", "div().absolute()", `"left"`, `"opacity"`} {
		if !strings.Contains(img, want) {
			t.Errorf("placeImage lacks %s (glide, loop, id and tip of a life part)", want)
		}
	}
	// motion is a native loop or a step on the data tick, never a timer of its own
	if strings.Contains(build, "timer") || strings.Contains(funcBody(t, src, "\n  renderPlace("), "timer") {
		t.Errorf("the place draws motion with .loop, .transition or the data tick, never a timer")
	}
	// the demo has no data: each poll is its data tick, so the demo place lives too
	if !strings.Contains(funcBody(t, src, "\n  async tickData("), "demoOn()") {
		t.Errorf("tickData must count a poll as the data tick while the demo shows")
	}
}

type se6Rules struct {
	Place struct {
		Nofar struct {
			SayEvery int `json:"say_every"`
		} `json:"nofar"`
	} `json:"place"`
	Writes []string          `json:"writes"`
	Words  map[string]string `json:"words"`
}

func loadSE6Rules(t *testing.T) se6Rules {
	t.Helper()
	var r se6Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPlaceNofarWords(t *testing.T) {
	r := loadSE6Rules(t)
	if r.Place.Nofar.SayEvery < 1 {
		t.Errorf("rules.json place.nofar.say_every = %d, want 1 or more", r.Place.Nofar.SayEvery)
	}
	nf := asMap(loadPlaceJSON(t)["nofar"])
	sweep := asList(nf["sweep_lines"])
	if len(sweep) < 2 {
		t.Errorf("place.json nofar.sweep_lines needs lines for the sweep")
	}
	for _, k := range []string{"burn_high", "night", "friday_late"} {
		if asStr(asMap(nf["key_lines"])[k]) == "" {
			t.Errorf("place.json nofar.key_lines.%s missing (the gag its line is read from)", k)
		}
	}
	for _, l := range sweep {
		if strings.ContainsRune(asStr(l), 0x2014) {
			t.Errorf("sweep line %q holds an em dash", asStr(l))
		}
	}
}

func TestPlaceKitHasLifeParts(t *testing.T) {
	var k placeParts
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/site-place/place.json")), &k); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"ground_night", "cabin_C2_night", "cabin_C4_night", "pole_on", "pole_off", "pigeon_0", "pigeon_1",
		"nofar_0", "nofar_1", "mixer_0", "mixer_1", "crane_12_0", "crane_12_1", "crane_12_2", "crane_8_0", "crane_8_1", "crane_8_2",
		"generator", "generator_smoke"} {
		if _, ok := k.Parts[p]; !ok {
			t.Errorf("place.json has no part %s", p)
		}
	}
}

// E8 (skins blind check F1): a light skin sets Herdr's appearance to light, a dark one to dark.
func TestSkinSetsHerdrAppearance(t *testing.T) {
	src := readFile(t, "main.js")
	set := fnBody(t, src, "  async setAppearance(")
	for _, want := range []string{"/settings.json", "appearance", "settings().dark", "checking()", "readTextFile(", "writeTextFile(", "JSON.parse(", "skin_appearance_not_set"} {
		if !strings.Contains(set, want) {
			t.Errorf("setAppearance lacks %q", want)
		}
	}
	// the write names the text it read (a stale file is refused), and no key but appearance changes
	if !strings.Contains(set, ", raw)") {
		t.Errorf("setAppearance must pass the text it read as the expected text of writeTextFile")
	}
	if strings.Count(set, "obj.") != 1 || !strings.Contains(set, "obj.appearance = ") {
		t.Errorf("setAppearance must touch obj.appearance and nothing else of the person's file")
	}
	pick := fnBody(t, src, "  async pickSkin(")
	if !strings.Contains(pick, "setAppearance(") {
		t.Errorf("pickSkin must call setAppearance")
	}
	// Herdr keeps its own theme when the person opted out: then the appearance is theirs too
	if !strings.Contains(pick, "opt_out") {
		t.Errorf("pickSkin must leave the appearance alone when Herdr opted out")
	}
	if n := strings.Count(src, "writeTextFile("); n != 2 {
		t.Errorf("main.js calls writeTextFile %d times, want 2 (skin-current.json and the appearance key)", n)
	}
	r := loadSE6Rules(t)
	if strings.Join(r.Writes, ",") != "herdr-app/skin-current.json,herdr-app/settings.json (the appearance key only)" {
		t.Errorf("writes = %v, want the two files named", r.Writes)
	}
	if r.Words["skin_appearance_not_set"] == "" {
		t.Errorf("rules.json words.skin_appearance_not_set missing")
	}
	if want := "A light skin sets Herdr's appearance to light, a dark skin to dark."; r.Words["skin_light_note"] != want {
		t.Errorf("skin_light_note = %q, want %q", r.Words["skin_light_note"], want)
	}
}
