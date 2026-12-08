package station

// Run SE, turn SE.5: the place engine (E4), the demo cast (E5) and the clicks (E7). No JavaScript
// runs here: the data files are read as data, main.js as source, and the Go models below mirror
// the pure functions of main.js (placePickLayout, placeCabinSize, placeDeskPose).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const placeDir = "../../scenes/site-place"

type placeScene struct {
	Schema  int    `json:"schema"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Preview string `json:"preview"`
	Credits []struct {
		Source  string `json:"source"`
		Licence string `json:"licence"`
	} `json:"credits"`
}

type placeParts struct {
	Parts map[string]struct {
		File  string          `json:"file"`
		W     int             `json:"w"`
		H     int             `json:"h"`
		Texts [][]interface{} `json:"texts"`
	} `json:"parts"`
}

type placeRules struct {
	Place struct {
		ImageBudget int               `json:"image_budget"`
		Words       map[string]string `json:"words"`
	} `json:"place"`
}

func loadPlaceRules(t *testing.T) placeRules {
	t.Helper()
	var r placeRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

func TestPlaceSceneFile(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(placeDir, "scene.json"))
	if err != nil {
		t.Fatalf("site-place needs scene.json (the picker reads it): %v", err)
	}
	var s placeScene
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if s.Schema != 0 || s.Kind != "place" || s.Name != "site-place" || s.Title == "" {
		t.Errorf("scene.json header wrong: %+v", s)
	}
	if len(s.Credits) == 0 || s.Credits[0].Licence != "CC0" {
		t.Errorf("scene.json needs a CC0 credit row: %+v", s.Credits)
	}
	if _, err := os.Stat(filepath.Join(placeDir, s.Preview)); err != nil || s.Preview == "" {
		t.Errorf("preview %q missing", s.Preview)
	}
}

func TestPlaceKitHasStripsAndTexts(t *testing.T) {
	var k placeParts
	if err := json.Unmarshal([]byte(readFile(t, filepath.ToSlash(filepath.Join(placeDir, "place.json")))), &k); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"fence_h8", "fence_v8", "plank_h8", "plank_v8"} {
		part, ok := k.Parts[p]
		if !ok {
			t.Errorf("place.json has no strip part %s (a fence or path of 8 tiles is one image)", p)
			continue
		}
		long := part.W
		if strings.HasSuffix(p, "v8") {
			long = part.H
		}
		if long != 128 {
			t.Errorf("%s is %d px long at 1x, want 128", p, long)
		}
	}
	for _, p := range []string{"toilet", "skip", "hole", "crate", "gate_board"} {
		if len(k.Parts[p].Texts) == 0 {
			t.Errorf("part %s carries no texts (its sign is drawn by the engine as text)", p)
		}
	}
}

func TestPlaceRulesBlock(t *testing.T) {
	r := loadPlaceRules(t)
	if r.Place.ImageBudget != 300 {
		t.Errorf("image_budget = %d, want 300 (SE.1)", r.Place.ImageBudget)
	}
	// the demo cast and the inks are in place.json (TestPlaceJsonShape reads the cast)
	ink := asMap(loadPlaceJSON(t)["ink"])
	if asStr(ink["board"]) == "" || asStr(ink["small"]) == "" {
		t.Errorf("place.json ink needs board and small")
	}
	for _, k := range []string{"demo_line", "preview_demo", "back_to_agents", "plus_more", "no_agent", "board_count"} {
		if r.Place.Words[k] == "" {
			t.Errorf("rules.json place.words.%s missing", k)
		}
	}
	if r.Place.Words["demo_line"] != "demo agents, not your sessions" {
		t.Errorf("demo_line = %q", r.Place.Words["demo_line"])
	}
	if r.Place.Words["preview_demo"] != "Preview with demo agents" || r.Place.Words["back_to_agents"] != "Back to your agents" {
		t.Errorf("button words wrong: %q / %q", r.Place.Words["preview_demo"], r.Place.Words["back_to_agents"])
	}
}

// ---- Go models of the pure functions ----

type cabSpec struct{ W int }

// placePickLayoutModel is placePickLayout of main.js: from scale 6 down to 1, from one row to one
// row per cabin, the first plan that fits the zone wins (a plan of fewer rows wins a tie). A row of
// cabins is 2 tiles apart; a one row plan is 15 tiles high, a plan of R rows is 10 R + 2.
func placePickLayoutModel(cabs []cabSpec, zoneW, zoneH int) (scale, rows int) {
	n := len(cabs)
	if n == 0 {
		return 1, 1
	}
	for s := 6; s >= 1; s-- {
		for r := 1; r <= n; r++ {
			per := (n + r - 1) / r
			maxW := 0
			for i := 0; i < n; i += per {
				w, end := 0, i+per
				if end > n {
					end = n
				}
				for j := i; j < end; j++ {
					w += cabs[j].W
				}
				w += 2 * (end - i - 1)
				if w > maxW {
					maxW = w
				}
			}
			pw := maxW + 2
			ph := 15
			if nr := (n + per - 1) / per; nr > 1 {
				ph = 10*nr + 2
			}
			if pw*16*s <= zoneW && ph*16*s <= zoneH {
				return s, r
			}
		}
	}
	return 1, n
}

func TestPlaceLayoutPicksLargestScale(t *testing.T) {
	cabs := []cabSpec{{17}, {10}, {10}}
	s, r := placePickLayoutModel(cabs, 2900, 1220)
	if s != 4 || r != 1 {
		t.Errorf("3440 wide: scale %d rows %d, want 4 and 1 (worker 88 px)", s, r)
	}
	s, r = placePickLayoutModel(cabs, 1920, 1080)
	if s != 3 || r != 2 {
		t.Errorf("1920: scale %d rows %d, want 3 and 2 (worker 66 px)", s, r)
	}
	s, _ = placePickLayoutModel(cabs[:1], 100, 100)
	if s != 1 {
		t.Errorf("a zone nothing fits in must still give scale 1, got %d", s)
	}
}

// placeRoomForModel is placeRoomFor of main.js: the index of the smallest room with a slot for each
// desk, else the largest.
func placeRoomForModel(desksOf []int, desks int) int {
	best := -1
	for i, d := range desksOf {
		if d >= desks && (best < 0 || d < desksOf[best]) {
			best = i
		}
	}
	if best >= 0 {
		return best
	}
	best = 0
	for i, d := range desksOf {
		if d > desksOf[best] {
			best = i
		}
	}
	return best
}

func TestPlaceRoomFor(t *testing.T) {
	var desksOf []int
	for _, r := range asList(loadPlaceJSON(t)["rooms"]) {
		desksOf = append(desksOf, asNum(asMap(r)["desks"]))
	}
	if len(desksOf) != 2 || desksOf[0] != 2 || desksOf[1] != 4 {
		t.Fatalf("the site has rooms of 2 and 4 desks, got %v", desksOf)
	}
	for n, want := range map[int]int{0: 0, 1: 0, 2: 0, 3: 1, 4: 1, 9: 1} {
		if got := placeRoomForModel(desksOf, n); got != want {
			t.Errorf("%d desks: room %d, want %d", n, got, want)
		}
	}
}

type deskPose struct {
	Pose, Mark string
	Monitor    bool
	Hat        bool
}

// placeDeskPoseModel is placeDeskPose of main.js read with the workers block of place.json: the
// pose is the first part of the first pose (sit_0 is sit), a later idle step overrides the mark.
func placeDeskPoseModel(t *testing.T, agent bool, status string, ageS int) deskPose {
	W := asMap(loadPlaceJSON(t)["workers"])
	if !agent {
		return deskPose{Hat: true}
	}
	st := asMap(asMap(W["state"])[status])
	if st == nil {
		st = asMap(asMap(W["state"])["idle"])
	}
	mark := asStr(st["mark"])
	for _, s := range asList(st["steps"]) {
		if ageS >= asNum(asMap(s)["after_s"]) {
			mark = asStr(asMap(s)["mark"])
		}
	}
	pose := asStr(asList(st["poses"])[0])
	if i := strings.Index(pose, "_"); i > 0 {
		pose = pose[:i]
	}
	return deskPose{Pose: pose, Mark: mark, Monitor: st["monitor"] == true}
}

func TestPlaceDeskPoseByState(t *testing.T) {
	cases := []struct {
		agent  bool
		status string
		age    int
		want   deskPose
	}{
		{true, "working", 0, deskPose{Pose: "sit", Monitor: true}},
		{true, "blocked", 240, deskPose{Pose: "wave", Mark: "bubble"}},
		{true, "done", 0, deskPose{Pose: "done", Mark: "tick"}},
		{true, "idle", 60, deskPose{Pose: "mug"}},
		{true, "idle", 840, deskPose{Pose: "mug", Mark: "mug2"}},
		{true, "idle", 4500, deskPose{Pose: "mug", Mark: "zzz"}},
		{false, "", 0, deskPose{Hat: true}},
	}
	for _, c := range cases {
		if got := placeDeskPoseModel(t, c.agent, c.status, c.age); got != c.want {
			t.Errorf("%v %s %ds: %+v, want %+v", c.agent, c.status, c.age, got, c.want)
		}
	}
}

// ---- source checks of main.js ----

func funcBody(t *testing.T, src, name string) string {
	t.Helper()
	i := strings.Index(src, name)
	if i < 0 {
		t.Fatalf("main.js has no %s", name)
	}
	rest := src[i:]
	if j := regexp.MustCompile(`\n  [a-zA-Z]+\(|\nfunction |\nexport `).FindStringIndex(rest[len(name):]); j != nil {
		return rest[:len(name)+j[0]]
	}
	return rest
}

func TestPlaceEngineSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, want := range []string{
		"function placePickLayout(", "function placeRoomFor(", "function placeDeskPose(", "function placeBuild(",
		"renderPlace(", `raw.kind === "place"`, `const DEMO_SLOT = "znd.scene.demo"`, "image_budget",
		"place.json", "pickPlace", "toggleDemo(", "const DEMO_TTL_MS",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("main.js lacks %q", want)
		}
	}
	// a picture sits in an absolute div (SE.1: image().absolute() alone may not draw)
	if !strings.Contains(funcBody(t, src, "\n  placeImage("), "div().absolute()") {
		t.Errorf("placeImage must wrap the picture in an absolute div")
	}
	// the words come from the word file
	for _, lit := range []string{"Preview with demo agents", "Back to your agents", "demo agents, not your sessions"} {
		if strings.Contains(src, lit) {
			t.Errorf("main.js holds the literal %q, it belongs in rules.json", lit)
		}
	}
	// the place does not jump when a state changes: the plan is built from the rooms, not the states
	if strings.Contains(funcBody(t, src, "function placePickLayout("), "status") {
		t.Errorf("placePickLayout must not read a state (rule 6)")
	}
}

func TestPlaceClicksAndDemoRules(t *testing.T) {
	src := readFile(t, "main.js")
	body := funcBody(t, src, "\n  renderPlace(")
	for _, want := range []string{"selectDesk(", `"space.select"`, ".hover(", ".active(", ".focus(", ".on_key_down(", ".tab_index(0)", ".tooltip("} {
		if !strings.Contains(body+funcBody(t, src, "\n  placeHit("), want) {
			t.Errorf("place clicks lack %s (the five looks of rule 19)", want)
		}
	}
	hit := funcBody(t, src, "\n  placeHit(")
	if !strings.Contains(hit, "demo") {
		t.Errorf("placeHit must switch a demo desk off (not selectable)")
	}
	// the demo flag is never written to a file
	if regexp.MustCompile(`writeTextFile\([^)]*demo`).MatchString(src) {
		t.Errorf("the demo flag must not be written to a file")
	}
	// the picker card has the demo button, the gate board the way back
	if !strings.Contains(funcBody(t, src, "\n  renderThemes("), "preview_demo") {
		t.Errorf("the picker card of a place scene needs the Preview with demo agents button")
	}
	if !strings.Contains(body, "back_to_agents") {
		t.Errorf("the gate board in demo mode needs Back to your agents")
	}
	// the inspector count line says demo
	if !strings.Contains(funcBody(t, src, "\n  countLine("), "demo_line") {
		t.Errorf("the inspector count line must say the demo line while the demo shows")
	}
}

func TestPlaceNoNewPrograms(t *testing.T) {
	src := readFile(t, "main.js")
	if n := strings.Count(src, "exec("); n != 1 {
		t.Errorf("main.js calls exec( %d times, only zndRun may (1)", n)
	}
}
