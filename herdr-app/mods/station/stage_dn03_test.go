package station

// Run DN, turn DN.03 (plan C:\ZND\10_holding\04_assets\2026-12-07_dn_plan.md, sections 2, 4 and 5, tests T6
// to T11): part sets picked by the light, signs that hang, the unit name on the beam, the cut at 14 with a
// mark and the chip "+N", for the scene building-site-v2. No JavaScript runs: main.js is read as source,
// stage.json as data, and the pure rules are mirrored in Go as in stage_da21_test.go.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type dn3Paint struct {
	Fill, Line, Text, Plate string
	LineW                   float64 `json:"line_w"`
	LineNeedsTok            string  `json:"line_needs_tok"`
	Radius, H, Px, Per      float64
	Pad                     float64
	MinW                    float64 `json:"min_w"`
	Upper                   bool
	Hang                    string
	HangCol                 string `json:"hang_col"`
}

type dn3Stage struct {
	Sets  map[string]string `json:"sets"`
	Light struct{ By string }
	Parts map[string]json.RawMessage
	Units struct {
		Max    int
		Step   float64
		Origin struct{ X, Y float64 }
		Module struct {
			Part         string
			Dx, Dy, W, H float64
		}
		ModuleByIndex map[string]struct{ Part string } `json:"module_by_index"`
		Roof          struct {
			Part         string
			Dx, Dy, W, H float64
		}
		Label struct {
			On        string
			X, Dy, H  float64
			Pad       float64
		}
		LabelEmpty struct {
			Cx, Dy, H float64
			Words     string
		} `json:"label_empty"`
		Chip struct {
			X, Dy, W, H float64
			Words       string
		}
		More struct {
			Spots []struct {
				X, Y, W, H float64
				Clears     []string
			}
			Label struct {
				On   string
				Cx   float64
				H    float64
			}
			Slot struct {
				Dx    float64
				FootY float64 `json:"foot_y"`
			}
			WordsFree string `json:"words_free"`
			WordsMore string `json:"words_more"`
		}
	}
	Slots struct {
		Count  int
		W      float64
		FootDy float64 `json:"foot_dy"`
		List   []struct{ Dx float64 }
	}
	Sign struct {
		Mode         string
		Dy, H        float64
		MaxW         float64 `json:"max_w"`
		Cut          int
		Mark         string
		Generic      []string
		FillNeedsYou string `json:"fill_needs_you"`
		TextNeedsYou string `json:"text_needs_you"`
		Hut          struct {
			Y       float64
			Pointer bool
		}
	}
	Style map[string]struct {
		Sign       dn3Paint
		Label      dn3Paint
		LabelEmpty dn3Paint `json:"label_empty"`
		Chip       dn3Paint
		HutLabel   dn3Paint `json:"hut_label"`
	}
	Demo map[string]struct {
		Order string
		Units []struct {
			Name   string
			Agents []struct {
				Slot        int
				State, Text string
			}
		}
	}
}

func dn3Load(t *testing.T) dn3Stage {
	t.Helper()
	var st dn3Stage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

// ---- Go mirrors of the pure rules ----

// dn3Light mirrors stagePickLight: the slot wins when it holds day or night, then the setting, then auto
// takes the light of the life key the scene names (night). A scene with no sets has one look, day.
func dn3Light(hasSets bool, slot, setting string, night bool) string {
	if !hasSets {
		return "day"
	}
	if slot == "day" || slot == "night" {
		return slot
	}
	if setting == "day" || setting == "night" {
		return setting
	}
	if night {
		return "night"
	}
	return "day"
}

// dn3Cut mirrors stageCut: up to cut characters stay; more become the first cut-1 and the mark.
func dn3Cut(text string, cut int, mark string) string {
	r := []rune(text)
	if len(r) <= cut {
		return text
	}
	return string(r[:cut-1]) + mark
}

type dn3Sign struct {
	txt        string
	x, y, w, h float64
}

// dn3SignBox mirrors stageSign: centred on cx, the top dy under the beam line, the height of the style
// with the centre kept, the width from the text and the style's own numbers.
func dn3SignBox(S dn3Stage, P dn3Paint, text string, cx, top float64) dn3Sign {
	t := dn3Cut(text, S.Sign.Cut, S.Sign.Mark)
	if P.Upper {
		t = strings.ToUpper(t)
	}
	w := math.Min(S.Sign.MaxW, math.Max(P.MinW, math.Floor(float64(len([]rune(t)))*P.Per+P.Pad)))
	return dn3Sign{txt: t, x: cx - w/2, y: top + S.Sign.Dy + (S.Sign.H-P.H)/2, w: w, h: P.H}
}

type dn3Floor struct {
	name   string
	base   float64
	empty  bool
	shown  []dn3Agent
	hidden int
}
type dn3Agent struct {
	state, text string
	place       int
}
type dn3Hut struct {
	name  string
	spot  int
	agent *dn3Agent
}

// dn3Pick mirrors pickVisible with the chip: every place stays a figure and the rest is "+N". The desks
// that need you take the places first, the others follow in order, the shown ones keep their order.
func dn3Pick(agents []dn3Agent, max int) (shown []dn3Agent, hidden int) {
	if len(agents) <= max {
		return agents, 0
	}
	keep := map[int]bool{}
	n := 0
	for i, a := range agents {
		if a.state == "needs_you" && n < max {
			keep[i] = true
			n++
		}
	}
	for i := range agents {
		if !keep[i] && n < max {
			keep[i] = true
			n++
		}
	}
	for i, a := range agents {
		if keep[i] {
			shown = append(shown, a)
		}
	}
	return shown, len(agents) - len(shown)
}

// dn3Build mirrors the placing of stageUnits and the agent slots of stageBuild for one cast.
func dn3Build(S dn3Stage, cast string) (floors []dn3Floor, huts []dn3Hut) {
	c := S.Demo[cast]
	type unit struct {
		name   string
		agents []dn3Agent
	}
	var list []unit
	for _, u := range c.Units {
		x := unit{name: u.Name}
		for _, a := range u.Agents {
			if a.State == "empty" {
				continue // a terminal with no agent (DN.04, E18)
			}
			x.agents = append(x.agents, dn3Agent{state: a.State, text: a.Text, place: a.Slot})
		}
		list = append(list, x)
	}
	if c.Order != "as_listed" {
		var a, b []unit
		for _, u := range list {
			if len(u.agents) > 0 {
				a = append(a, u)
			} else {
				b = append(b, u)
			}
		}
		list = append(a, b...)
	}
	for i, u := range list {
		if i < S.Units.Max {
			f := dn3Floor{name: u.name, base: S.Units.Origin.Y - S.Units.Step*float64(i), empty: len(u.agents) == 0}
			if !f.empty {
				shown, hidden := dn3Pick(u.agents, S.Slots.Count)
				f.hidden = hidden
				for j, a := range shown {
					k := j
					if hidden == 0 && a.place > 0 {
						k = a.place - 1
					}
					if k > S.Slots.Count-1 {
						k = S.Slots.Count - 1
					}
					a.place = k
					f.shown = append(f.shown, a)
				}
			}
			floors = append(floors, f)
			continue
		}
		k := i - S.Units.Max
		if k >= len(S.Units.More.Spots) {
			break
		}
		h := dn3Hut{name: u.name, spot: k}
		if len(u.agents) > 0 {
			a := u.agents[0]
			h.agent = &a
		}
		huts = append(huts, h)
	}
	return
}

// ---- T6: the light pick ----

func TestDN03LightPickMirror(t *testing.T) {
	cases := []struct {
		sets                  bool
		slot, setting, expect string
		night                 bool
	}{
		{true, "night", "day", "night", false},
		{true, "day", "night", "day", true},
		{true, "auto", "night", "night", false},
		{true, "", "day", "day", true},
		{true, "", "auto", "night", true},
		{true, "", "auto", "day", false},
		{true, "junk", "junk", "day", false},
		{false, "night", "night", "day", true},
	}
	for _, c := range cases {
		if got := dn3Light(c.sets, c.slot, c.setting, c.night); got != c.expect {
			t.Errorf("light(sets %v, slot %q, setting %q, night %v) = %q, want %q", c.sets, c.slot, c.setting, c.night, got, c.expect)
		}
	}
}

func TestDN03LightPickInSource(t *testing.T) {
	src := readFile(t, "main.js")
	pick := fnBodyFn(t, src, "function stagePickLight(")
	for _, w := range []string{"S.sets", "S.light", `"day"`, `"night"`, "keys.indexOf("} {
		if !strings.Contains(pick, w) {
			t.Errorf("stagePickLight does not use %s", w)
		}
	}
	// the slot is the shared value of the plan; a probe pane prop writes it; the picked light reaches the
	// part files and the build cache
	if !strings.Contains(src, `const LIGHT_SLOT = "znd.scene.light"`) {
		t.Error("main.js lacks the shared slot znd.scene.light")
	}
	init := fnBody(t, src, "  init(initProps, cx) {")
	if !strings.Contains(init, "setShared(LIGHT_SLOT") || !strings.Contains(init, `"auto"`) {
		t.Error("the prop light does not write the shared slot (day, night or auto)")
	}
	render := fnBody(t, src, "  renderStage() {")
	if !strings.Contains(render, "stagePickLight(") || !strings.Contains(render, "shared(LIGHT_SLOT)") || !strings.Contains(render, "this.sceneLight") {
		t.Error("renderStage does not pick the light from the slot, the setting and the life keys")
	}
	if !strings.Contains(render, "this.stageLight") || !strings.Contains(render, "light: ") {
		t.Error("renderStage does not hand the light to the build and to the part files")
	}
	if !strings.Contains(render, "this.stageLight,") && !strings.Contains(render, "this.stageLight]") {
		t.Error("the build cache key does not hold the light")
	}
	skin := fnBody(t, src, "  async readSkinSettings() {")
	if !strings.Contains(skin, `e.key === "scene_light"`) || !strings.Contains(skin, "light:") {
		t.Error("readSkinSettings does not read the settings key scene_light in the same call")
	}
	if !strings.Contains(src, "async readSceneLight()") || !strings.Contains(src, "this.sceneLight") {
		t.Error("main.js has no readSceneLight (the setting is read once per scene load and at most once a minute)")
	}
}

// A scene with no sets keeps its file paths; one with sets reads the folder of the light.
func TestDN03PartFileByLight(t *testing.T) {
	st := dn3Load(t)
	if st.Sets["day"] != "parts/day" || st.Sets["night"] != "parts/night" {
		t.Errorf("sets = %v", st.Sets)
	}
	if st.Light.By != "night" {
		t.Errorf("light.by = %q, want night", st.Light.By)
	}
	src := fnBodyFn(t, readFile(t, "main.js"), "function stagePartFile(")
	if !strings.Contains(src, "String(p.file)") || !strings.Contains(src, "sets.day") {
		t.Error("stagePartFile lost the no-sets path or the day fallback")
	}
	// the old scene has no sets key, so it keeps its paths (N4)
	var old map[string]json.RawMessage
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/stage.json")), &old); err != nil {
		t.Fatal(err)
	}
	if _, ok := old["sets"]; ok {
		t.Error("the old scene building-site must not get a sets key")
	}
}

// ---- the stage file of the new scene ----

func TestDN03StageFileValid(t *testing.T) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"schema", "kind", "design", "parts", "layers", "units", "slots", "figures", "demo", "sets", "light", "style", "sign", "signal", "meter", "nofar", "topbar", "legend"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("stage.json lacks %q", k)
		}
	}
	st := dn3Load(t)
	// every part the file names is a part, and the casts of the plan are data
	names := []string{st.Units.Module.Part, st.Units.Roof.Part}
	for _, v := range st.Units.ModuleByIndex {
		names = append(names, v.Part)
	}
	for _, n := range names {
		if _, ok := st.Parts[n]; !ok {
			t.Errorf("a floor part %q is not in parts", n)
		}
	}
	for _, c := range []string{"artboard", "one", "seven"} {
		if _, ok := st.Demo[c]; !ok {
			t.Errorf("demo lacks the cast %q", c)
		}
	}
	// the old scene still carries its own keys (N4): nothing of the new format leaks into it
	oldRaw := readFile(t, "../../scenes/building-site/stage.json")
	for _, k := range []string{`"sign"`, `"style"`, `"module_by_index"`} {
		if strings.Contains(oldRaw, k) {
			t.Errorf("building-site/stage.json carries the new key %s", k)
		}
	}
	// both set folders hold every part named in stage.json
	for set, dir := range st.Sets {
		for name := range st.Parts {
			var p struct{ File string }
			if err := json.Unmarshal(st.Parts[name], &p); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.FromSlash(dnScene + "/" + dir + "/" + p.File)); err != nil {
				t.Errorf("set %s: part %s: %v", set, name, err)
			}
		}
	}
}

// ---- T7: signs hang ----

func TestDN03SignsHangClearOfFigures(t *testing.T) {
	S := dn3Load(t)
	if S.Sign.Mode != "hang" || S.Sign.Dy != 2 || S.Sign.H != 22 || S.Sign.MaxW != 118 || S.Sign.Cut != 14 {
		t.Fatalf("sign = %+v, want mode hang, dy 2, h 22, max_w 118, cut 14", S.Sign)
	}
	for _, cast := range []string{"artboard", "one", "seven"} {
		for _, light := range []string{"day", "night"} {
			P := S.Style[light].Sign
			floors, huts := dn3Build(S, cast)
			if len(floors) == 0 {
				t.Fatalf("cast %s: no floors", cast)
			}
			for _, f := range floors {
				top := f.base - S.Units.Step
				var prev *dn3Sign
				for _, a := range f.shown {
					cx := S.Units.Origin.X + S.Units.Module.Dx + S.Slots.List[a.place].Dx + S.Slots.W/2
					b := dn3SignBox(S, P, a.text, cx, top)
					who := cast + "/" + light + "/" + f.name
					if b.y < top || b.y+b.h > top+26 {
						t.Errorf("%s: sign %q spans %.1f to %.1f, want inside floor top %.0f to +26", who, b.txt, b.y, b.y+b.h, top)
					}
					if b.y+b.h > top+28 {
						t.Errorf("%s: sign %q reaches %.1f, the head top is at floor top + 28", who, b.txt, b.y+b.h-top)
					}
					if math.Abs(b.x+b.w/2-cx) > 0.01 {
						t.Errorf("%s: sign %q is not centred on its place", who, b.txt)
					}
					if b.w > 118 {
						t.Errorf("%s: sign %q is %.0f wide", who, b.txt, b.w)
					}
					if prev != nil && b.x < prev.x+prev.w {
						t.Errorf("%s: sign %q meets the sign before it", who, b.txt)
					}
					cp := b
					prev = &cp
					if f.name == "" {
						t.Error("floor with no name")
					}
				}
			}
			// a hut agent: the same sign at the hut y, with a pointer, centred on the hut place
			for _, h := range huts {
				if h.agent == nil {
					continue
				}
				if !S.Sign.Hut.Pointer || S.Sign.Hut.Y != 480 {
					t.Errorf("sign.hut = %+v, want y 480 with a pointer", S.Sign.Hut)
				}
				sp := S.Units.More.Spots[h.spot]
				cx := sp.X + S.Units.More.Slot.Dx
				b := dn3SignBox(S, P, h.agent.text, cx, S.Sign.Hut.Y-S.Sign.Dy)
				if b.y+b.h > S.Units.More.Slot.FootY-84 {
					t.Errorf("%s/%s: hut sign %q reaches %.0f, into the figure", cast, light, b.txt, b.y+b.h)
				}
			}
		}
	}
}

func TestDN03SignsInSource(t *testing.T) {
	src := stageSrc(t)
	sign := fnBodyFn(t, src, "function stageSign(")
	for _, w := range []string{"S.sign", "cx - w / 2", "G.dy", "G.max_w", "stageCut("} {
		if !strings.Contains(sign, w) {
			t.Errorf("stageSign does not use %s", w)
		}
	}
	build := fnBodyFn(t, src, "function stageBuild(")
	if !strings.Contains(build, `S.sign.mode === "hang"`) || !strings.Contains(build, "stageSign(") {
		t.Error("stageBuild has no hang branch that builds signs with stageSign")
	}
	if !strings.Contains(build, "ctx.light") || !strings.Contains(build, "S.style") {
		t.Error("stageBuild does not read the paint of the light from S.style")
	}
	if !strings.Contains(build, "L.set") {
		t.Error("a layer with a set key is not skipped in the other light")
	}
	text := fnBodyFn(t, src, "function stageBubbleText(")
	if !strings.Contains(text, "S.sign") || !strings.Contains(text, "stageCut(") {
		t.Error("stageBubbleText does not cut a title with the sign rule")
	}
	// the renderer knows the plate item the signs, chips and name plates are made of
	cls := readFile(t, "main.js")
	if !strings.Contains(fnBody(t, cls, "  placeItem(it, s) {"), `case "plate"`) {
		t.Error("placeItem has no case plate")
	}
}

// ---- T8: the cut ----

func TestDN03Cut(t *testing.T) {
	if got := dn3Cut("0123456789abcd", 14, "\u2026"); got != "0123456789abcd" {
		t.Errorf("14 characters = %q, want unchanged", got)
	}
	got := dn3Cut("0123456789abcde", 14, "\u2026")
	if got != "0123456789abc\u2026" || len([]rune(got)) != 14 {
		t.Errorf("15 characters = %q, want 13 characters and the mark", got)
	}
	S := dn3Load(t)
	if S.Sign.Mark != "\u2026" {
		t.Errorf("sign.mark = %q", S.Sign.Mark)
	}
	if raw := readFile(t, dnScene+"/stage.json"); !strings.Contains(raw, `\u2026`) {
		t.Error("the mark must be written as \\u2026 so stage.json stays ASCII")
	}
	for i, b := range []byte(readFile(t, dnScene+"/stage.json")) {
		if b > 127 {
			t.Fatalf("stage.json has a non-ASCII byte at %d", i)
		}
	}
	fn := fnBodyFn(t, readFile(t, "main.js"), "function stageCut(")
	if !strings.Contains(fn, "cut - 1") {
		t.Error("stageCut does not keep cut - 1 characters before the mark")
	}
	// the long demo title of the cast seven is cut in its sign
	P := S.Style["day"].Sign
	if b := dn3SignBox(S, P, "reads the long spec file", 710, 100); b.txt != "reads the lon\u2026" {
		t.Errorf("long title = %q", b.txt)
	}
}

// ---- T9: the unit name on the beam ----

func TestDN03UnitNameOnTheBeam(t *testing.T) {
	S := dn3Load(t)
	L := S.Units.Label
	if L.On != "beam" || L.X != 530 || L.Dy != -18 || L.H != 18 || L.Pad != 9 {
		t.Fatalf("units.label = %+v, want on beam, x 530, dy -18, h 18, pad 9", L)
	}
	for i := 0; i < 4; i++ {
		base := S.Units.Origin.Y - S.Units.Step*float64(i)
		top := base - S.Units.Step
		if y := base + L.Dy; y != top+106 {
			t.Errorf("floor %d: the name stands at y %.0f, want floor top + 106 = %.0f", i, y, top+106)
		}
	}
	if d := S.Style["day"].Label; d.Plate == "" || d.Text == "" {
		t.Errorf("the day name is a dark plate with light text, got %+v", d)
	}
	if n := S.Style["night"].Label; n.Plate != "" || n.Text == "" {
		t.Errorf("the night name is text on the beam with no plate, got %+v", n)
	}
	if S.Units.LabelEmpty.Words != "{name}, not built" {
		t.Errorf("label_empty.words = %q", S.Units.LabelEmpty.Words)
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(build, `SU.label.on === "beam"`) || !strings.Contains(build, "SU.label.x") {
		t.Error("stageBuild does not put the name on the beam at units.label.x")
	}
	// the module of the street floor is its own part and the highest built floor carries the roof
	if S.Units.ModuleByIndex["0"].Part != "floor_ground" || S.Units.Roof.Part != "roof" {
		t.Errorf("module_by_index = %v, roof = %q", S.Units.ModuleByIndex, S.Units.Roof.Part)
	}
	if !strings.Contains(build, "SU.module_by_index") || !strings.Contains(build, "SU.roof") {
		t.Error("stageBuild does not use module_by_index and roof")
	}
}

// ---- T10: the chip ----

func TestDN03ChipPlusN(t *testing.T) {
	S := dn3Load(t)
	if S.Units.Chip.X != 1000 || S.Units.Chip.Dy != -62 || S.Units.Chip.Words != "+{n}" {
		t.Fatalf("units.chip = %+v, want x 1000, dy -62, words +{n}", S.Units.Chip)
	}
	floors, _ := dn3Build(S, "seven")
	var g *dn3Floor
	for i := range floors {
		if floors[i].name == "GROUNDWORK" {
			g = &floors[i]
		}
	}
	if g == nil {
		t.Fatal("cast seven has no floor GROUNDWORK")
	}
	if len(g.shown) != 4 || g.hidden != 2 {
		t.Errorf("six agents show %d figures and +%d, want 4 and +2", len(g.shown), g.hidden)
	}
	if y := g.base + S.Units.Chip.Dy; y != g.base-S.Units.Step+62 {
		t.Errorf("chip y = %.0f, want floor top + 62", y)
	}
	// the agent that needs you keeps a place
	seen := false
	for _, a := range g.shown {
		if a.state == "needs_you" {
			seen = true
		}
	}
	if !seen {
		t.Error("the agent that needs you lost its place to the chip")
	}
	// four agents or fewer: no chip
	for _, f := range floors {
		if f.hidden > 0 && f.name != "GROUNDWORK" {
			t.Errorf("floor %s shows a chip with %d agents", f.name, len(f.shown))
		}
	}
	pv := fnBodyFn(t, readFile(t, "main.js"), "function pickVisible(")
	if !strings.Contains(pv, "full") {
		t.Error("pickVisible has no mode where every place stays a figure")
	}
	if !strings.Contains(fnBodyFn(t, stageSrc(t), "function stageBuild("), "SU.chip") {
		t.Error("stageBuild does not draw units.chip")
	}
}

// ---- T11: no scene name and no colour value in the engine ----

var dn3Hex = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)

func TestDN03NoSceneNameNoColourInTheEngine(t *testing.T) {
	src := stageSrc(t)
	if strings.Contains(src, "building-site") {
		t.Error("the stage section names a scene")
	}
	for _, fn := range []string{"function stagePickLight(", "function stageCut(", "function stageSign(", "function stageBuild("} {
		body := fnBodyFn(t, src, fn)
		if m := dn3Hex.FindString(body); m != "" {
			t.Errorf("%s holds the colour value %s: colours come from style (N5)", fn, m)
		}
	}
	whole := readFile(t, "main.js")
	if strings.Contains(whole, "building-site-v2") {
		t.Error("main.js names the scene building-site-v2")
	}
	place := fnBody(t, whole, "  placeItem(it, s) {")
	if m := dn3Hex.FindString(place); m != "" {
		t.Errorf("placeItem holds the colour value %s", m)
	}
	// the colours of a look are scene data, never tokens that the theme could change under the art
	S := dn3Load(t)
	for light, st := range S.Style {
		if !dn3Hex.MatchString(st.Sign.Fill) || !dn3Hex.MatchString(st.Sign.Text) {
			t.Errorf("style %s: the sign paint is not in the scene data", light)
		}
	}
}
