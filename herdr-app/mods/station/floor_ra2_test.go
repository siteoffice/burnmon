package station

// Run RA, turn RA.2: the floor repairs R1 to R7 of
// C:\ZND\10_holding\02_roadmap\2026-12-06_run_ra_station_repairs.md. As in the other test
// files, no JavaScript runs: these tests read main.js, rules.json, the token file and the
// bubble sprite as source or data.

import (
	"encoding/json"
	"image/png"
	"os"
	"regexp"
	"strings"
	"testing"
)

func jsonInto(src string, v any) error { return json.Unmarshal([]byte(src), v) }

// topBody returns a top-level function of main.js, from its head to the closing brace in
// column 0 (fnBody stops at a method's two-space brace).
func topBody(t *testing.T, src, head string) string {
	t.Helper()
	at := strings.Index(src, head)
	if at < 0 {
		t.Fatalf("main.js has no %s", head)
	}
	body := src[at:]
	if end := strings.Index(body, "\n}\n"); end > 0 {
		body = body[:end]
	}
	return body
}

type fxTerm struct {
	Address, Tab, Program string
}
type fxTab struct {
	ID, Name string
	Named    bool
}

// deskModel is the Go model of the mod's planFloor after R1: one room per space; one desk
// per terminal in it, agent or not; a room with no terminal gets one empty desk.
func deskModel(spaces []fxSpace, tabs map[string][]fxTab, terms []fxTerm) map[string][]string {
	spaceOf := map[string]string{}
	for sp, ts := range tabs {
		for _, tb := range ts {
			spaceOf[tb.ID] = sp
		}
	}
	out := map[string][]string{}
	for _, s := range spaces {
		out[s.ID] = nil
	}
	for _, t := range terms {
		sp := spaceOf[t.Tab]
		out[sp] = append(out[sp], t.Address)
	}
	for _, s := range spaces {
		if len(out[s.ID]) == 0 {
			out[s.ID] = []string{"no terminal"}
		}
	}
	return out
}

// R1: the rooms are always there, a terminal without an agent is a dim empty desk, a space
// with no terminal shows one empty desk with the words "no terminal".
func TestR1RoomsAlwaysThere(t *testing.T) {
	tabs := map[string][]fxTab{"s1": {{"a", "build", true}}, "s2": {{"b", "2", false}}, "s3": nil}
	terms := []fxTerm{{"t1", "a", "Claude Code"}, {"t2", "a", "pwsh"}, {"t3", "b", "pwsh"}}
	plan := deskModel(fxSpaces, tabs, terms)
	if got := strings.Join(plan["s1"], ","); got != "t1,t2" {
		t.Errorf("room s1 desks = %s, want t1,t2 (one desk per terminal, agent or not)", got)
	}
	if got := strings.Join(plan["s3"], ","); got != "no terminal" {
		t.Errorf("room s3 desks = %s, want one empty desk, no terminal", got)
	}

	r := loadRules(t)
	if _, ok := r.Words["empty"]; ok {
		t.Error(`rules.json words still has "empty": the line "No agents. Start a terminal..." is gone (R1)`)
	}
	if r.Words["no_terminal"] != "no terminal" {
		t.Errorf("words.no_terminal = %q, want \"no terminal\"", r.Words["no_terminal"])
	}
	src := readFile(t, "main.js")
	if strings.Contains(src, "words.empty") {
		t.Error("main.js still uses words.empty (R1)")
	}
	plan2 := topBody(t, src, "function planFloor(")
	for _, need := range []string{"termList", "agentList", "no_terminal", ".tabs"} {
		if !strings.Contains(plan2, need) {
			t.Errorf("planFloor lacks %q (R1)", need)
		}
	}
	floor := fnBody(t, src, "  renderFloor(")
	if !strings.Contains(floor, "floorModel()") || strings.Contains(floor, "list.length === 0") {
		t.Error("renderFloor must draw floorModel() and never show a no-agent page (R1)")
	}
	if !strings.Contains(fnBody(t, src, "  floorModel("), "terminals()") {
		t.Error("floorModel must plan from terminals() (R1)")
	}
	desk := fnBody(t, src, "  renderDesk(")
	if !strings.Contains(desk, "opacity(") || !strings.Contains(desk, "d.agent") {
		t.Error("renderDesk must draw an agent-less desk dim and without a figure (R1)")
	}
}

// R2: equal rooms in one grid from the top left, sized in percent of the centre zone.
func TestR2GridOfEqualRooms(t *testing.T) {
	src := readFile(t, "main.js")
	floor := fnBody(t, src, "  renderFloor(")
	for _, need := range []string{"100 / cols", "100 / rowCount", `"%"`, "columnsFor("} {
		if !strings.Contains(floor, need) {
			t.Errorf("renderFloor lacks %q: rooms are sized in percent of the zone (R2)", need)
		}
	}
	if strings.Contains(floor, "slice.push(") {
		t.Error("renderFloor pads rows with filler slots: with percent cells it needs none (R2)")
	}
	if strings.Contains(floor, "justify_center") || strings.Contains(floor, "items_center().justify") {
		t.Error("renderFloor centres the grid: it starts at the top left (R2)")
	}
	room := fnBody(t, src, "  renderRoom(")
	if !strings.Contains(room, "overflow_hidden") || !strings.Contains(room, "h_full()") {
		t.Error("renderRoom must fill its cell and clip inside it (R2)")
	}
}

// R3: no decoration covers a desk, a name or a state word; one even floor.
func TestR3NoDecorationOverDesks(t *testing.T) {
	r := loadRules(t)
	src := readFile(t, "main.js")
	room := fnBody(t, src, "  renderRoom(")
	if strings.Contains(room, `sprite("floor")`) {
		t.Error("renderRoom still draws the floor tile (the grey diamond), R3")
	}
	if !strings.Contains(room, `sprite("plant")`) || !strings.Contains(room, ".right(") {
		t.Error("the plant must stand in the right corner of the room (R3)")
	}
	if !strings.Contains(room, ".pr(") || !strings.Contains(room, "room.plant_w") {
		t.Error("the desk area must keep a column free for the plant, width room.plant_w from rules.json (R3)")
	}
	var plantW struct {
		Room struct {
			PlantW int `json:"plant_w"`
		} `json:"room"`
	}
	if err := jsonInto(readFile(t, "rules.json"), &plantW); err != nil || plantW.Room.PlantW < 40 {
		t.Errorf("rules.json room.plant_w = %d, want the plant width, 40 or more (R3)", plantW.Room.PlantW)
	}
	if regexp.MustCompile(`sprite\("plant"\)[^\n]*\.w\(\d+\)`).MatchString(room) {
		t.Error("the plant width is a literal in main.js: it belongs in rules.json (R3)")
	}
	_ = r
}

// R4: the desk name is the tab name when named, else the pane name, else the program name.
// Never the tab index. The terminal title is the second line, with a hover.
func TestR4DeskName(t *testing.T) {
	src := readFile(t, "main.js")
	body := topBody(t, src, "function deskName(")
	named := strings.Index(body, ".named")
	pane := strings.Index(body, "pane_name")
	prog := strings.Index(body, "program")
	if named < 0 || pane < 0 || prog < 0 || !(named < pane && pane < prog) {
		t.Errorf("deskName must test tab.named, then pane_name, then program (got %d, %d, %d) (R4)", named, pane, prog)
	}
	if strings.Contains(body, "tab_name") || strings.Contains(body, "tab_index") {
		t.Error("deskName uses the tab index or the plain tab_name: a tab nobody named shows its position (R4)")
	}
	desk := fnBody(t, src, "  renderDesk(")
	if !strings.Contains(desk, "deskName(") || !strings.Contains(desk, "d.title") {
		t.Error("renderDesk must show deskName and the terminal title on a second line (R4)")
	}
	if !strings.Contains(desk, ".tooltip(d.title)") {
		t.Error("the title line needs a hover text (R4, rule 12)")
	}
}

// R5: "1 desk", "2 desks"; with a waiting agent "1 desk, 1 needs you".
func TestR5SingularDesk(t *testing.T) {
	r := loadRules(t)
	if r.Words["room_desk"] != "desk" || r.Words["room_desks"] != "desks" {
		t.Errorf("words room_desk/room_desks = %q/%q, want desk/desks (R5)", r.Words["room_desk"], r.Words["room_desks"])
	}
	room := fnBody(t, readFile(t, "main.js"), "  renderRoom(")
	if !strings.Contains(room, "words.room_desk") || !strings.Contains(room, "=== 1") {
		t.Error("renderRoom must pick the singular word for one desk (R5)")
	}
	if strings.Contains(room, "room.desks.length") && !strings.Contains(room, "realDesks") {
		t.Error("an empty desk is not a desk: the count skips the no terminal desk (R5)")
	}
}

// R6: the word is "needs you", colours follow Herdr from the token file, the bubble is red.
func TestR6NeedsYouColours(t *testing.T) {
	r := loadRules(t)
	tokens := readFile(t, "../../tokens/znd.json")
	want := map[string]string{"blocked": "state_needs_you", "working": "state_working", "done": "state_done", "idle": "state_idle"}
	for st, tok := range want {
		if r.States[st].Colour != tok {
			t.Errorf("state %s colour token = %q, want %q (R6)", st, r.States[st].Colour, tok)
		}
		if !strings.Contains(tokens, `"`+tok+`"`) {
			t.Errorf("tokens/znd.json lacks %q (R6)", tok)
		}
	}
	for tok, theme := range map[string]string{"state_needs_you": "blocked", "state_done": "done", "state_working": "working", "state_idle": "idle"} {
		if !regexp.MustCompile(`"` + tok + `"\s*:\s*"` + theme + `"`).MatchString(tokens) {
			t.Errorf("token %s must name the Herdr colour %q (R6)", tok, theme)
		}
	}
	if r.Words["need_you"] == "" || r.States["blocked"].Word != "needs you" {
		t.Error(`the state word on screen is "needs you" (R6)`)
	}
	f, err := os.Open("sprites/bubble.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	b := im.Bounds()
	red, other := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			rr, gg, bb, a := im.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			if rr > 2*gg && rr > 2*bb && rr > 0x8000 {
				red++
			} else if gg > bb && rr > gg {
				other++
			}
		}
	}
	if red < 120 || other > red/4 {
		t.Errorf("bubble.png has %d red and %d amber-like pixels: the bubble is red (R6)", red, other)
	}
}

// R7: a desk matches its wait item by process id. Both candidates are tried, the project
// fallback stays.
func TestR7PidCandidates(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  pidsOf(")
	for _, need := range []string{"foreground", ".pid"} {
		if !strings.Contains(body, need) {
			t.Errorf("pidsOf lacks %q: try foreground.pid and terminals().pid (R7)", need)
		}
	}
	q := fnBody(t, src, "  renderQuestion(")
	if !strings.Contains(q, "matchPid(") || !strings.Contains(q, "pickQuestion(") {
		t.Error("renderQuestion must match by pid and keep the project fallback (R7)")
	}
	if !strings.Contains(fnBody(t, src, "  matchPid("), "rules.agentview_prefix") {
		t.Error("matchPid must test the agentview id prefix from rules.json (R7)")
	}
}
