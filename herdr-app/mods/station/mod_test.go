package station

// Run A2, turn N2.2: the skeleton of the Station mod (sprites, floor, rooms, desks,
// three states). These tests check the DATA of the mod (rules.json, sprites, tokens,
// recipe, licence row) and the SOURCE of main.js. No JavaScript is executed: no runner
// exists on main (Q15 not built) and A-L6 forbids starting one. The floor plan (one room
// per space, one desk per agent, fixed order, column count) is checked as a small Go
// model that reads the same numbers from rules.json as the mod does; the source tests
// check that main.js reads them from rules.json and holds none of its own.

import (
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const root = "../../.."

type stateRule struct {
	Word   string `json:"word"`
	Colour string `json:"colour"`
	Sprite string `json:"sprite"`
	Motion string `json:"motion"`
}

type rules struct {
	Schema        int  `json:"schema"`
	ReducedMotion bool `json:"reduced_motion"`
	Grid          []struct {
		MaxRooms int `json:"max_rooms"`
		Columns  int `json:"columns"`
	} `json:"grid"`
	Sprites map[string]string    `json:"sprites"`
	States  map[string]stateRule `json:"states"`
	Words   map[string]string    `json:"words"`
	Motion  struct {
		WorkingMS int `json:"working_ms"`
		BlockedMS int `json:"blocked_ms"`
	} `json:"motion"`
}

func readFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("cannot read %s: %v", rel, err)
	}
	return string(b)
}

func loadRules(t *testing.T) rules {
	t.Helper()
	var r rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

// A fixed fixture in the shape of herdr.d.ts: the fields the mod reads.
type fxSpace struct {
	ID, Name string
}
type fxAgent struct {
	Address, Space, Tab, TabName string
	TabIndex, Seq                int
	Status                       string
}

var fxSpaces = []fxSpace{{"s1", "burnmon"}, {"s2", "groundwork"}, {"s3", "empty-room"}}
var fxAgents = []fxAgent{
	{"t3", "s1", "b", "review", 1, 9, "blocked"},
	{"t1", "s1", "a", "build", 0, 5, "working"},
	{"t2", "s1", "a", "build2", 0, 7, "idle"},
	{"t4", "s2", "c", "docs", 0, 2, "done"},
}

type room struct {
	Space string
	Desks []string
}

// floorPlan is the Go model of the mod's planFloor: one room per space, one desk per
// agent, in order of tab_index then seq. An agent whose space is unknown has no room.
func floorPlan(spaces []fxSpace, agents []fxAgent) []room {
	var out []room
	for _, s := range spaces {
		var mine []fxAgent
		for _, a := range agents {
			if a.Space == s.ID {
				mine = append(mine, a)
			}
		}
		sort.SliceStable(mine, func(i, j int) bool {
			if mine[i].TabIndex != mine[j].TabIndex {
				return mine[i].TabIndex < mine[j].TabIndex
			}
			return mine[i].Seq < mine[j].Seq
		})
		r := room{Space: s.Name}
		for _, a := range mine {
			r.Desks = append(r.Desks, a.Address)
		}
		out = append(out, r)
	}
	return out
}

// columnsFor is the Go model of the mod's column choice (spec scope 2).
func columnsFor(r rules, rooms int) int {
	for _, g := range r.Grid {
		if rooms <= g.MaxRooms {
			return g.Columns
		}
	}
	return r.Grid[len(r.Grid)-1].Columns
}

func TestModFiles(t *testing.T) {
	if got := strings.Join(strings.Fields(readFile(t, "mod.json")), ""); got != `{"place":"none"}` {
		t.Errorf(`mod.json = %s, want {"place": "none"} (N2.1 fact 3: any other place opens a stray panel)`, got)
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md"} {
		if len(readFile(t, f)) == 0 {
			t.Errorf("%s is empty", f)
		}
	}
}

// Every sprite the rules name is a real PNG in sprites\, with a path in the form the
// R1 row measured, and the folder holds no PNG the rules do not name.
func TestSpritesExistAndDecode(t *testing.T) {
	r := loadRules(t)
	for _, need := range []string{"desk", "agent_working_1", "agent_working_2", "agent_idle", "bubble", "monitor_glow", "floor", "plant"} {
		if _, ok := r.Sprites[need]; !ok {
			t.Errorf("rules.json names no sprite %q", need)
		}
	}
	named := map[string]bool{}
	for name, p := range r.Sprites {
		if !strings.HasPrefix(p, "mods/station/sprites/") || !strings.HasSuffix(p, ".png") {
			t.Errorf("sprite %s path %q is not mods/station/sprites/<file>.png", name, p)
			continue
		}
		file := strings.TrimPrefix(p, "mods/station/")
		named[filepath.Base(p)] = true
		f, err := os.Open(filepath.FromSlash(file))
		if err != nil {
			t.Errorf("sprite %s: %v", name, err)
			continue
		}
		im, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Errorf("sprite %s does not decode: %v", name, err)
			continue
		}
		b := im.Bounds()
		if b.Dx() < 8 || b.Dy() < 8 || b.Dx() > 160 || b.Dy() > 160 {
			t.Errorf("sprite %s is %dx%d, want 8 to 160 px (N2.1 R1: a tile must be cropped tight)", name, b.Dx(), b.Dy())
		}
		seen := false
		for y := b.Min.Y; y < b.Max.Y && !seen; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if _, _, _, a := im.At(x, y).RGBA(); a > 0 {
					seen = true
					break
				}
			}
		}
		if !seen {
			t.Errorf("sprite %s is fully transparent", name)
		}
	}
	entries, err := os.ReadDir("sprites")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !named[e.Name()] {
			t.Errorf("sprites\\%s is not named in rules.json", e.Name())
		}
	}
}

func TestStatesFromWordFile(t *testing.T) {
	r := loadRules(t)
	want := map[string]string{"working": "working", "blocked": "needs you", "done": "done", "idle": "idle"}
	tokens := readFile(t, "../../tokens/znd.json")
	for st, word := range want {
		s, ok := r.States[st]
		if !ok {
			t.Errorf("rules.json has no state %q", st)
			continue
		}
		if s.Word != word {
			t.Errorf("state %s word = %q, want %q (spec scope 3)", st, s.Word, word)
		}
		if !strings.Contains(tokens, `"`+s.Colour+`"`) {
			t.Errorf("state %s token %q is not in tokens/znd.json (colours come from the token file only)", st, s.Colour)
		}
		if _, ok := r.Sprites[s.Sprite]; !ok {
			t.Errorf("state %s sprite %q is not a sprite of rules.json", st, s.Sprite)
		}
	}
	if len(r.States) != len(want) {
		t.Errorf("rules.json has %d states, want %d", len(r.States), len(want))
	}
	// R1 (run RA): the line "No agents. Start a terminal..." is gone, rooms always show.
	if got, ok := r.Words["empty"]; ok {
		t.Errorf("words.empty = %q, want it removed (R1)", got)
	}
	// Every state differs by shape, word and colour: no two states share a word or a token.
	words, toks := map[string]bool{}, map[string]bool{}
	for st, s := range r.States {
		if words[s.Word] || toks[s.Colour] {
			t.Errorf("state %s repeats a word or a colour token (rule 15, spec scope 3)", st)
		}
		words[s.Word], toks[s.Colour] = true, true
	}
}

func TestOneRoomPerSpaceOneDeskPerAgent(t *testing.T) {
	plan := floorPlan(fxSpaces, fxAgents)
	if len(plan) != len(fxSpaces) {
		t.Fatalf("%d rooms for %d spaces", len(plan), len(fxSpaces))
	}
	desks := 0
	for _, r := range plan {
		desks += len(r.Desks)
	}
	if desks != len(fxAgents) {
		t.Errorf("%d desks for %d agents", desks, len(fxAgents))
	}
	if got := strings.Join(plan[0].Desks, ","); got != "t1,t2,t3" {
		t.Errorf("room burnmon desks = %s, want t1,t2,t3 (tab_index, then seq)", got)
	}
	if len(plan[2].Desks) != 0 {
		t.Errorf("a space with no agent keeps its room and gets no desk")
	}
}

func TestColumnsFollowRoomCount(t *testing.T) {
	r := loadRules(t)
	for rooms, want := range map[int]int{1: 2, 2: 2, 4: 2, 5: 3, 9: 3, 10: 4, 25: 4} {
		if got := columnsFor(r, rooms); got != want {
			t.Errorf("%d rooms give %d columns, want %d (spec scope 2)", rooms, got, want)
		}
	}
	if len(r.Grid) != 3 {
		t.Errorf("grid has %d bands, want 3", len(r.Grid))
	}
}

// main.js applies the rules; it holds no word, no colour value, no column number of its own.
func TestMainReadsRulesHoldsNoneOfItsOwn(t *testing.T) {
	src := readFile(t, "main.js")
	r := loadRules(t)
	for _, w := range []string{r.Words["empty"], r.States["blocked"].Word, "needs you"} {
		if w != "" && strings.Contains(src, `"`+w+`"`) {
			t.Errorf("main.js holds the word %q itself; it belongs in rules.json (rule 15)", w)
		}
	}
	if regexp.MustCompile(`#[0-9a-fA-F]{6}\b`).MatchString(src) || regexp.MustCompile(`rgba?\(`).MatchString(src) {
		t.Error("main.js holds a colour value; colours come from tokens/znd.json")
	}
	for _, need := range []string{"agents()", "spaces()", "image(", ".absolute()", "rules.json", "tokens/znd.json", "planFloor("} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %s", need)
		}
	}
	for _, bad := range []string{"fetch(", "XMLHttpRequest", "setInterval", "click_count"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js contains %s: the mod makes no network call and runs no data timer here (the one file it writes is checked in sk2_test.go)", bad)
		}
	}
	if !strings.Contains(src, `.sort(`) || !strings.Contains(src, "tab_index") || !strings.Contains(src, ".seq") {
		t.Error("main.js does not order desks by tab_index then seq")
	}
}

// Reduced motion: one flag, false today (N2.1 fact 6). Every .loop( sits behind it, so
// the test of scope 8 can still run when Herdr exposes a value.
func TestMotionBehindOneFlag(t *testing.T) {
	r := loadRules(t)
	if r.ReducedMotion {
		t.Error("reduced_motion is true: Herdr exposes no such value, so the flag stays false today")
	}
	if r.Motion.WorkingMS < 100 || r.Motion.BlockedMS < 100 {
		t.Error("motion periods must be at least 100 ms (gpui-kit loop)")
	}
	src := readFile(t, "main.js")
	if !strings.Contains(src, "reduced_motion") {
		t.Error("main.js does not read the reduced_motion flag")
	}
	lines := strings.Split(src, "\n")
	n := 0
	for i, l := range lines {
		if strings.Contains(l, ".frames(") {
			t.Errorf("line %d uses .frames: it cycles text only; sprites swap through .loop on opacity", i+1)
		}
		if !strings.Contains(l, ".loop(") {
			continue
		}
		n++
		from := i - 3
		if from < 0 {
			from = 0
		}
		if !strings.Contains(strings.Join(lines[from:i+1], "\n"), "this.motion") {
			t.Errorf("line %d: .loop( is not behind this.motion", i+1)
		}
	}
	if n < 2 {
		t.Errorf("main.js has %d .loop( calls, want the working and the blocked motion", n)
	}
}

func TestRecipeHasFiveParts(t *testing.T) {
	rec := readFile(t, "RECIPE.md")
	last := -1
	for _, h := range []string{"### 1. What you see", "### 2. How it behaves", "### 3. Built from", "### 4. Watch out", "### 5. Done when"} {
		i := strings.Index(rec, h)
		if i < 0 {
			t.Errorf("RECIPE.md lacks %q", h)
		}
		if i < last {
			t.Errorf("RECIPE.md part %q is out of order", h)
		}
		last = i
	}
	// Chain A3, SC.4 and SK.2: the Theme picker adds znd settings set scene, set skin and show to the runs line.
	if !strings.Contains(rec, "\nruns: znd waits --json, znd answer, znd settings set scene, znd settings set skin, znd settings show --json\n") || !strings.Contains(rec, "\nacts: yes\n") {
		t.Error("RECIPE.md lacks the fixed lines `runs: znd waits --json, znd answer, znd settings set scene, znd settings set skin, znd settings show --json` and `acts: yes`")
	}
	if !strings.Contains(rec, "herdr-app check") {
		t.Error("RECIPE.md lacks the fixed Done when line for herdr-app check")
	}
}

// The age on a blocked desk reads "45 s", "12 min", "5 h", "19 d" (rule 17).
func TestAgeUnits(t *testing.T) {
	var r struct {
		AgeUnits []struct {
			Min  int64  `json:"min"`
			Div  int64  `json:"div"`
			Unit string `json:"unit"`
		} `json:"age_units"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	age := func(s int64) string {
		for _, u := range r.AgeUnits {
			if s >= u.Min {
				return strconv.FormatInt(s/u.Div, 10) + " " + u.Unit
			}
		}
		return ""
	}
	for s, want := range map[int64]string{0: "0 s", 45: "45 s", 720: "12 min", 18000: "5 h", 1641600: "19 d"} {
		if got := age(s); got != want {
			t.Errorf("age of %d s = %q, want %q", s, got, want)
		}
	}
}

func TestFilesAreAscii(t *testing.T) {
	for _, f := range []string{"mod.json", "main.js", "rules.json", "RECIPE.md", "doc.go"} {
		for i, c := range []byte(readFile(t, f)) {
			if c > 127 {
				t.Errorf("%s holds a byte above 127 at offset %d", f, i)
				break
			}
		}
	}
}

func TestSpritesHaveAThirdPartyRow(t *testing.T) {
	tp := readFile(t, root+"/THIRD-PARTY.md")
	found := false
	for _, l := range strings.Split(tp, "\n") {
		if strings.Contains(l, "Kenney Space Kit") && strings.Contains(l, "herdr-app/mods/station") && strings.Contains(l, "CC0") {
			found = true
		}
	}
	if !found {
		t.Error("THIRD-PARTY.md has no row naming Kenney Space Kit, CC0 and herdr-app/mods/station")
	}
}
