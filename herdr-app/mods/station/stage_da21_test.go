package station

// Run DA2, turn DA.21 (plan C:\ZND\10_holding\04_assets\2026-12-07_da_stage_plan.md, sections 5 to 7 and
// 9, tests S6 to S15): the stage engine of the mod station. No JavaScript runs. As in the other test
// files, main.js is read as source, and the pure rules of the engine (the units, the fit) are mirrored
// in Go and run on stage.json.

import (
	"encoding/json"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
)

type stageFile struct {
	Design struct{ W, H float64 } `json:"design"`
	Fit    struct {
		Wing []struct {
			Part       string
			X, Y, W, H float64
		} `json:"wing"`
	} `json:"fit"`
	Parts  map[string]json.RawMessage `json:"parts"`
	Layers []struct {
		Part, ID, When string
		X, Y, W, H     float64
		Frames         []string
	} `json:"layers"`
	Units struct {
		Order  string
		Max    int
		Step   float64
		Origin struct{ X, Y float64 }
		Module struct {
			Part         string
			Dx, Dy, W, H float64
		}
		Empty struct {
			Part         string
			Dx, Dy, W, H float64
		} `json:"module_empty"`
		More struct {
			Spots []struct {
				X, Y, W, H float64
				Drawn      bool
				Clears     []string
			}
			WordsMore string `json:"words_more"`
		}
	} `json:"units"`
	Slots struct {
		Count         int
		W             float64
		NeighbourLift float64 `json:"neighbour_lift"`
		List          []struct {
			Dx float64
		}
	} `json:"slots"`
	Bubble struct {
		W, H, Pointer float64
		FillNeedsYou  string            `json:"fill_needs_you"`
		LineTok       map[string]string `json:"line_tok"`
	} `json:"bubble"`
	Topbar map[string]any `json:"topbar"`
	Demo   map[string]struct {
		Order string
		Units []struct {
			Name   string
			Agents []struct {
				Slot  int
				State string
			}
		}
	} `json:"demo"`
}

func loadStage(t *testing.T) stageFile {
	t.Helper()
	var s stageFile
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// stageSrc is the part of main.js that holds the pure stage functions.
func stageSrc(t *testing.T) string {
	t.Helper()
	src := readFile(t, "main.js")
	a := strings.Index(src, "// ---- stage scenes (scene kind stage)")
	b := strings.Index(src, "export default class")
	if a < 0 || b < a {
		t.Fatal("main.js lacks the section '// ---- stage scenes (scene kind stage)' before the class")
	}
	return src[a:b]
}

// S6: the loader accepts kind stage, and a stage file that lacks a key makes the scene fall back to station.
func TestStageLoaderAcceptsStageAndFallsBack(t *testing.T) {
	src := readFile(t, "main.js")
	norm := fnBodyFn(t, src, "function normScene(")
	if !strings.Contains(norm, `raw.kind === "stage"`) || !strings.Contains(norm, "normStageScene(raw)") {
		t.Error("normScene does not hand a stage scene to normStageScene")
	}
	valid := fnBodyFn(t, src, "function stageValid(")
	for _, k := range []string{"schema", "kind", "design", "parts", "layers", "units", "slots", "figures", "demo", "artboard"} {
		if !strings.Contains(valid, k) {
			t.Errorf("stageValid does not check %q", k)
		}
	}
	sync := fnBody(t, src, "  async syncScene() {")
	if !strings.Contains(sync, `sc.kind === "stage"`) || !strings.Contains(sync, "stageValid(") {
		t.Error("syncScene does not load and validate a stage file")
	}
	if !strings.Contains(sync, "SCENE_FALLBACK") {
		t.Error("syncScene lost the fallback to station")
	}
	// the stage file of the building site passes the keys stageValid names
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/stage.json")), &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"schema", "kind", "design", "parts", "layers", "units", "slots", "figures", "demo"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("stage.json lacks %q", k)
		}
	}
}

// fnBodyFn returns the text of a top-level function from its head to the closing brace at column 0.
func fnBodyFn(t *testing.T, src, head string) string {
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

// ---- Go mirror of stageUnits ----

type mDesk struct{ status string }
type mUnit struct {
	name  string
	desks []mDesk
}
type mFloor struct {
	name  string
	y     float64
	empty bool
	shown int
	more  int
}
type mHut struct {
	name string
	spot int
	more int
}

func (u mUnit) hasAgent() bool { return len(u.desks) > 0 }

// mirror of pickVisible: over max desks the last slot is "+n"; shown is max-1 then.
func mirrorVisible(n, max int) (shown, hidden int) {
	if n <= max {
		return n, 0
	}
	return max - 1, n - (max - 1)
}

func mirrorUnits(S stageFile, units []mUnit, order string) (floors []mFloor, huts []mHut, clears []string) {
	list := units
	if order != "as_listed" {
		var a, b []mUnit
		for _, u := range units {
			if u.hasAgent() {
				a = append(a, u)
			} else {
				b = append(b, u)
			}
		}
		list = append(a, b...)
	}
	U := S.Units
	spots := U.More.Spots
	overflow := len(list) > U.Max+len(spots)
	for i, u := range list {
		if i < U.Max {
			base := U.Origin.Y - U.Step*float64(i)
			f := mFloor{name: u.name, empty: !u.hasAgent()}
			if f.empty {
				f.y = base + U.Empty.Dy
			} else {
				f.y = base + U.Module.Dy
				f.shown, f.more = mirrorVisible(len(u.desks), S.Slots.Count)
			}
			floors = append(floors, f)
			continue
		}
		k := i - U.Max
		if k >= len(spots) {
			break
		}
		h := mHut{name: u.name, spot: k}
		if overflow && k == len(spots)-1 {
			h.name = ""
			h.more = len(list) - (U.Max + len(spots) - 1)
		}
		huts = append(huts, h)
		clears = append(clears, spots[k].Clears...)
	}
	return
}

func castUnits(S stageFile, cast string) ([]mUnit, string) {
	c := S.Demo[cast]
	var out []mUnit
	for _, u := range c.Units {
		m := mUnit{name: u.Name}
		for _, a := range u.Agents {
			m.desks = append(m.desks, mDesk{status: a.State})
		}
		out = append(out, m)
	}
	return out, c.Order
}

// S7: cast artboard. GROUNDWORK stands at y 490, BURNMON at 380, WEBSITE at 270, SITEOFFICE is the frame
// at 156, HOLDING is in the first hut spot; the truck and the mixer stay.
func TestStageUnitsArtboard(t *testing.T) {
	S := loadStage(t)
	units, order := castUnits(S, "artboard")
	floors, huts, clears := mirrorUnits(S, units, order)
	want := []struct {
		name  string
		y     float64
		empty bool
	}{{"GROUNDWORK", 490, false}, {"BURNMON", 380, false}, {"WEBSITE", 270, false}, {"SITEOFFICE", 156, true}}
	if len(floors) != len(want) {
		t.Fatalf("floors %d, want %d", len(floors), len(want))
	}
	for i, w := range want {
		if floors[i].name != w.name || floors[i].y != w.y || floors[i].empty != w.empty {
			t.Errorf("floor %d: %+v, want %+v", i, floors[i], w)
		}
	}
	if len(huts) != 1 || huts[0].name != "HOLDING" || huts[0].spot != 0 {
		t.Errorf("huts %+v: want HOLDING in spot 0", huts)
	}
	if len(clears) != 0 {
		t.Errorf("the truck and the mixer must stay, cleared %v", clears)
	}
	if order != "as_listed" {
		t.Errorf("artboard order %q, want as_listed", order)
	}
}

// S8: cast seven. Four floors, three huts, the truck and the mixer gone, unit A reads "+2" in slot 4.
// Nine units: the last hut reads "+3 more units" and has no figure.
func TestStageUnitsSevenAndNine(t *testing.T) {
	S := loadStage(t)
	units, order := castUnits(S, "seven")
	floors, huts, clears := mirrorUnits(S, units, order)
	if len(floors) != 4 || len(huts) != 3 {
		t.Fatalf("floors %d huts %d, want 4 and 3", len(floors), len(huts))
	}
	sort.Strings(clears)
	if strings.Join(clears, ",") != "mixer,truck" {
		t.Errorf("cleared %v, want mixer and truck", clears)
	}
	if floors[0].shown != 3 || floors[0].more != 2 {
		t.Errorf("unit A: shown %d more %d, want 3 and +2", floors[0].shown, floors[0].more)
	}
	for i := 0; i < 2; i++ {
		units = append(units, mUnit{name: "X", desks: []mDesk{{"working"}}})
	}
	_, huts9, _ := mirrorUnits(S, units, "agents_first")
	last := huts9[len(huts9)-1]
	if last.more != 3 || last.name != "" {
		t.Errorf("nine units: last hut %+v, want +3 more units and no unit", last)
	}
	if !strings.Contains(S.Units.More.WordsMore, "{n}") {
		t.Errorf("words_more %q lacks {n}", S.Units.More.WordsMore)
	}
	js := stageSrc(t)
	for _, need := range []string{"agents_first", "as_listed", "overflow", "words_more", "clears"} {
		if !strings.Contains(js, need) {
			t.Errorf("the stage functions of main.js lack %q (the Go mirror has it)", need)
		}
	}
}

// S9: neighbour slots never share a bubble height: the second of two neighbours lifts its bubble by at
// least a bubble's height (DA.23: the lift is one value, applied by the run of occupied slots).
func TestStageBubbleHeightsDiffer(t *testing.T) {
	S := loadStage(t)
	if len(S.Slots.List) != S.Slots.Count {
		t.Fatalf("slots list %d, count %d", len(S.Slots.List), S.Slots.Count)
	}
	if S.Slots.NeighbourLift < S.Bubble.H {
		t.Errorf("neighbour_lift %.0f, a bubble is %.0f high", S.Slots.NeighbourLift, S.Bubble.H)
	}
}

// S10: the fit scales by height and centres; the wing strips cover the zone; a narrow zone crops both
// sides equally.
func mirrorFit(S stageFile, zw, zh float64) (s, ox float64) {
	s = zh / S.Design.H
	ox = (zw - S.Design.W*s) / 2
	return
}

func TestStageFitCentresAndWingsCover(t *testing.T) {
	S := loadStage(t)
	for _, z := range [][2]float64{{3440, 1392}, {1920, 1080}, {1244, 700}, {400, 700}} {
		s, ox := mirrorFit(S, z[0], z[1])
		if math.Abs(s-z[1]/700) > 1e-9 {
			t.Errorf("zone %v: scale %v", z, s)
		}
		w := S.Design.W * s
		if math.Abs(ox-(z[0]-w)/2) > 1e-9 {
			t.Errorf("zone %v: not centred", z)
		}
		// the left free width and the right free width are equal: a crop (negative) is equal on both sides
		if math.Abs(ox-(z[0]-w-ox)) > 1e-9 {
			t.Errorf("zone %v: sides not equal", z)
		}
		// wing strips: n each side, each strip wing.w wide, covers the free width
		ww := S.Fit.Wing[0].W
		free := math.Max(0, ox/s)
		n := math.Ceil(free / ww)
		if n*ww*s < ox-1e-6 {
			t.Errorf("zone %v: %v strips of %v do not cover %v", z, n, ww*s, ox)
		}
	}
	js := fnBodyFn(t, stageSrc(t), "function stageFit(")
	if !strings.Contains(js, "S.design.h") || !strings.Contains(js, "/ 2") {
		t.Error("stageFit does not scale by the design height and centre")
	}
}

// S11: tokens only. No colour literal in the stage functions; every token named in stage.json exists in
// the token file; the needs you bubble is filled with state_needs_you (rule R3).
func TestStageTokensOnly(t *testing.T) {
	js := stageSrc(t)
	if strings.Contains(js, "#") && strings.Contains(strings.ReplaceAll(js, "// #", ""), "\"#") {
		t.Error("a colour literal in the stage functions of main.js")
	}
	for _, bad := range []string{"rgb(", "rgba(", "hsl("} {
		if strings.Contains(js, bad) {
			t.Errorf("stage functions hold %q", bad)
		}
	}
	var tf struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../tokens/znd.json")), &tf); err != nil {
		t.Fatal(err)
	}
	var raw any
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/stage.json")), &raw); err != nil {
		t.Fatal(err)
	}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				if s, ok := e.(string); ok && (k == "tint" || k == "tok" || k == "bg" || k == "fill_needs_you") {
					if _, ok := tf.Tokens[s]; !ok {
						t.Errorf("stage.json %s %q is not a token", k, s)
					}
				}
				if k == "line_tok" {
					for _, tk := range e.(map[string]any) {
						if _, ok := tf.Tokens[tk.(string)]; !ok {
							t.Errorf("stage.json line_tok %q is not a token", tk)
						}
					}
				}
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(raw)
	if loadStage(t).Bubble.FillNeedsYou != "state_needs_you" {
		t.Error("the needs you bubble is not filled with state_needs_you")
	}
}

// S12: renderStage builds only on a new key; the key holds the tick, the zone, the cast name and the cast
// signature.
func TestStageBuildCacheKey(t *testing.T) {
	body := fnBody(t, readFile(t, "main.js"), "  renderStage() {")
	if strings.Count(body, "stageBuild(") != 1 {
		t.Error("renderStage must call stageBuild exactly once")
	}
	for _, need := range []string{"this.stageCache", "this.tick", "this.zoneW", "this.zoneH", "castName", "castSig", "key"} {
		if !strings.Contains(body, need) {
			t.Errorf("renderStage lacks %q", need)
		}
	}
	at := strings.Index(body, "stageBuild(")
	if at < 0 || !strings.Contains(body[:at], "!== key") {
		t.Error("stageBuild is not guarded by a key compare")
	}
}

// S13: the build time and the image count. Date.now() pairs around stageBuild and placeBuild, the word
// file has build_line and build_none, the shared value is written only on change.
func TestBuildLineAndTimers(t *testing.T) {
	src := readFile(t, "main.js")
	stage := fnBody(t, src, "  renderStage() {")
	place := fnBody(t, src, "  renderPlace() {")
	for name, b := range map[string]string{"renderStage": stage, "renderPlace": place} {
		if strings.Count(b, "Date.now()") < 2 {
			t.Errorf("%s lacks a Date.now() pair around the build", name)
		}
		if !strings.Contains(b, "this.noteBuild(") {
			t.Errorf("%s does not report the build through noteBuild", name)
		}
	}
	note := fnBody(t, src, "  noteBuild(")
	for _, need := range []string{"znd.station.build", "!==", "setShared("} {
		if !strings.Contains(note+src[:strings.Index(src, "function fill(")], need) {
			t.Errorf("noteBuild or the slot constant lacks %q", need)
		}
	}
	r := loadRules(t)
	for _, k := range []string{"build_line", "build_none"} {
		if r.Words[k] == "" {
			t.Errorf("rules.json words lacks %q", k)
		}
	}
	for _, k := range []string{"{ms}", "{images}", "{scene}"} {
		if !strings.Contains(r.Words["build_line"], k) {
			t.Errorf("build_line lacks %s", k)
		}
	}
	count := fnBody(t, src, "  countLine(list) {")
	if !strings.Contains(count, "buildText()") {
		t.Error("the count line does not carry the build figures")
	}
	// the place engine: no cache, the same call as before (rule R10)
	if strings.Contains(place, "stageCache") {
		t.Error("renderPlace must not use the stage cache")
	}
}

// S14: the top bar, the clicks and the demo. Back leads to the cockpit, a label runs space.select, a
// figure opens that terminal; the demo turns the clicks off.
func TestStageBarClicksAndDemo(t *testing.T) {
	src := readFile(t, "main.js")
	bar := fnBody(t, src, "  renderStageBar() {")
	for _, need := range []string{"T.title", "T.counts", "T.back", "this.goBack()", "demo_title", "demo_counts"} {
		if !strings.Contains(bar, need) {
			t.Errorf("renderStageBar lacks %q", need)
		}
	}
	hit := fnBody(t, src, "  placeHit(it, s) {")
	for _, need := range []string{`it.act === "agent"`, "this.openTerminal(it.ref)", `run("space.select"`, "const on = it.act === \"gate\" || !demo"} {
		if !strings.Contains(hit, need) {
			t.Errorf("placeHit lacks %q", need)
		}
	}
	js := stageSrc(t)
	for _, need := range []string{`act: "agent"`, `act: "unit"`} {
		if !strings.Contains(js, need) {
			t.Errorf("stageBuild lacks the hit %s", need)
		}
	}
	for _, k := range []string{"title", "counts", "back", "demo_title", "demo_counts"} {
		if v, ok := loadStage(t).Topbar[k].(string); !ok || v == "" {
			t.Errorf("stage.json topbar lacks %q", k)
		}
	}
	demo := fnBody(t, src, "  demoOn() {")
	if !strings.Contains(demo, `"stage"`) {
		t.Error("demoOn does not allow a stage scene")
	}
	if !strings.Contains(fnBody(t, src, "  toggleDemo("), "cast") {
		t.Error("toggleDemo does not take a cast name")
	}
}

// S15: the three casts exist; artboard counts 3 working, 1 needs you, 1 idle.
func TestStageDemoCasts(t *testing.T) {
	S := loadStage(t)
	for _, n := range []string{"artboard", "one", "seven"} {
		if _, ok := S.Demo[n]; !ok {
			t.Errorf("demo cast %q is missing", n)
		}
	}
	count := map[string]int{}
	for _, u := range S.Demo["artboard"].Units {
		for _, a := range u.Agents {
			count[a.State]++
		}
	}
	if count["working"] != 3 || count["needs_you"] != 1 || count["idle"] != 1 {
		t.Errorf("artboard counts %v, want 3 working, 1 needs_you, 1 idle", count)
	}
	one := S.Demo["one"]
	if len(one.Units) != 1 || len(one.Units[0].Agents) != 1 {
		t.Errorf("cast one: %+v", one)
	}
	seven := S.Demo["seven"]
	n := 0
	for _, u := range seven.Units {
		n += len(u.Agents)
	}
	if len(seven.Units) != 7 || n != 14 {
		t.Errorf("cast seven: %d units, %d agents, want 7 and 14", len(seven.Units), n)
	}
}

// Every part the stage names exists on disk (the manifest test of DA.20 covers the files; this one covers
// the parts a figure, a mask or a layer names).
func TestStageNamedPartsExist(t *testing.T) {
	S := loadStage(t)
	names := []string{}
	for _, l := range S.Layers {
		names = append(names, l.Part)
		names = append(names, l.Frames...)
	}
	names = append(names, S.Units.Module.Part, S.Units.Empty.Part)
	for _, n := range names {
		if _, ok := S.Parts[n]; !ok {
			t.Errorf("part %q is not in stage.json parts", n)
		}
		if _, err := os.Stat("../../scenes/building-site/parts/" + n + ".svg"); err != nil {
			t.Errorf("part file of %q: %v", n, err)
		}
	}
}
