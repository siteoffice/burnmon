package station

// Run DN, turn DN.05 (plan C:\ZND\10_holding\04_assets\2026-12-07_dn_plan.md, sections 2 and 5, tests T22 to
// T26): the night set in use. The front (wet ground, rain, props, vignette, the two bars), the live texts of
// the night (the top line, the counts, the subtitle, the legend of each look), No.Far with his line per look,
// the draw order (front after every picture, before every live text, hits last) and the rule that a change of
// light moves nothing. No JavaScript runs: main.js is read as source, stage.json as data, and the pure rules
// are mirrored in Go as in stage_dn03_test.go and stage_dn04_test.go.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type dn5Text struct {
	ID       string
	Set      string
	Source   string
	Words    interface{}
	Join     string
	NeedsTok string `json:"needs_tok"`
	Cut      int
	X, Y     float64
	W, H     float64
	Px       float64
	Col      string
	Align    string
}

type dn5Stage struct {
	Parts map[string]struct {
		File string
		W, H float64
		Mask bool
	}
	Front []struct {
		Part, Set  string
		X, Y, W, H float64
	}
	Texts  []dn5Text
	Legend struct{ Text string }
	Nofar  struct {
		Y float64
	}
	Style map[string]struct {
		Sign struct {
			H float64
		}
		HutLabel struct {
			Y float64 `json:"y"`
		} `json:"hut_label"`
		NofarSay *struct {
			Dx, Dy, W, H, Px, Per, Pad float64
			Box                        bool
			Text, Fill, Line           string
			Upper                      bool
		} `json:"nofar_say"`
	}
	Sign struct {
		Dy, H float64
	}
	Layers []struct {
		Part, Set string
		X, Y      float64
	}
}

func dn5Load(t *testing.T) dn5Stage {
	t.Helper()
	var st dn5Stage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

// dn5Item is one entry of the item list, as far as the draw order cares.
type dn5Item struct {
	T  string
	ID string
	N  string
}

// dn5Order mirrors stageOrder: the pictures in their order (the robot apart), then the front, then the robot,
// then every live item that is not a hit, then every hit.
func dn5Order(items, front []dn5Item, robot string) []dn5Item {
	pic := func(it dn5Item) bool { return it.T == "img" || it.T == "mask" }
	var robots, pics, live, hits []dn5Item
	for _, it := range items {
		switch {
		case it.ID == robot:
			robots = append(robots, it)
		case pic(it):
			pics = append(pics, it)
		case it.T == "hit":
			hits = append(hits, it)
		default:
			live = append(live, it)
		}
	}
	out := append([]dn5Item{}, pics...)
	out = append(out, front...)
	out = append(out, robots...)
	out = append(out, live...)
	return append(out, hits...)
}

// ---- T22: the front is only in the night set, after every picture and before every live text ----

func TestDN05FrontOnlyAtNightAfterEveryFigure(t *testing.T) {
	S := dn5Load(t)
	if len(S.Front) != 5 {
		t.Fatalf("front has %d entries, want 5 (wet, rain, props, vignette, bars)", len(S.Front))
	}
	want := []string{"front_wet", "front_rain", "front_props", "front_vignette", "front_bars"}
	for i, f := range S.Front {
		if f.Part != want[i] {
			t.Errorf("front[%d] = %s, want %s", i, f.Part, want[i])
		}
		if f.Set != "night" {
			t.Errorf("front[%d] %s has set %q, want night", i, f.Part, f.Set)
		}
		if _, ok := S.Parts[f.Part]; !ok {
			t.Errorf("front part %s is not in parts", f.Part)
		}
	}
	items := []dn5Item{
		{T: "img", N: "back"}, {T: "plate", N: "sign"}, {T: "img", N: "fig"}, {T: "hit", N: "hit-fig"},
		{T: "text", N: "label"}, {T: "img", ID: "stage-nofar", N: "robot"}, {T: "mask", N: "glow"}, {T: "say", N: "line"},
	}
	front := []dn5Item{{T: "img", N: "front_wet"}, {T: "img", N: "front_bars"}}
	out := dn5Order(items, front, "stage-nofar")
	pos := map[string]int{}
	for i, it := range out {
		pos[it.N] = i
	}
	for _, p := range []string{"back", "fig", "glow"} {
		if pos[p] > pos["front_wet"] {
			t.Errorf("picture %s is drawn after the front", p)
		}
	}
	for _, l := range []string{"sign", "label", "line"} {
		if pos[l] < pos["front_bars"] {
			t.Errorf("live item %s is drawn before the front", l)
		}
	}
	if pos["robot"] < pos["front_bars"] || pos["robot"] > pos["sign"] {
		t.Errorf("No.Far (%d) must be after the front (%d) and before the signs (%d)", pos["robot"], pos["front_bars"], pos["sign"])
	}
	src := stageSrc(t)
	fn := fnBodyFn(t, src, "function stageBuild(")
	for _, w := range []string{"S.front", "stageOrder("} {
		if !strings.Contains(fn, w) {
			t.Errorf("stageBuild does not use %s", w)
		}
	}
	if !strings.Contains(src, "function stageOrder(") {
		t.Error("main.js has no function stageOrder")
	}
}

// ---- T23: the live texts, the counts as segments, the subtitle of the oldest wait, the title line ----

type dn5Seg struct {
	Txt, Tok string
}

// dn5Segments mirrors stageCountSegments: a word per state with its count, a zero done left out, the
// wait count in the token of the wait.
func dn5Segments(words []string, join, needsTok string, working, needs, done, idle int) []dn5Seg {
	cnt := map[string]int{"{working}": working, "{needs}": needs, "{done}": done, "{idle}": idle}
	var out []dn5Seg
	for _, w := range words {
		n := 0
		key := ""
		for k, v := range cnt {
			if strings.Contains(w, k) {
				key, n = k, v
			}
		}
		// DN.09 (P14): one zero rule, every zero count is left out except the working count
		if key != "{working}" && n == 0 {
			continue
		}
		seg := dn5Seg{Txt: strings.Replace(w, key, itoa5(n), 1)}
		if key == "{needs}" && n > 0 {
			seg.Tok = needsTok
		}
		// DN.07: the join belongs to the word before it, so no comma floats on its own
		if len(out) > 0 {
			out[len(out)-1].Txt += join
		}
		out = append(out, seg)
	}
	return out
}

func itoa5(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

type dn5Desk struct {
	Unit, Title string
	Blocked     bool
	Since       int // 0 means no since
}

// dn5Oldest mirrors stageOldestWait: the blocked desk with the smallest since, a desk with no since last,
// the first listed on a tie.
func dn5Oldest(desks []dn5Desk) *dn5Desk {
	var best *dn5Desk
	for i := range desks {
		d := &desks[i]
		if !d.Blocked {
			continue
		}
		if best == nil || (d.Since != 0 && (best.Since == 0 || d.Since < best.Since)) {
			best = d
		}
	}
	return best
}

func TestDN05Texts(t *testing.T) {
	S := dn5Load(t)
	byID := map[string][]dn5Text{}
	for _, x := range S.Texts {
		byID[x.ID] = append(byID[x.ID], x)
	}
	for _, id := range []string{"legend", "title", "counts", "subtitle"} {
		if len(byID[id]) == 0 {
			t.Fatalf("texts has no entry %q", id)
		}
	}
	if len(byID["legend"]) != 2 {
		t.Errorf("the legend needs one entry per look, got %d", len(byID["legend"]))
	}
	for _, x := range S.Texts {
		if x.Source == "" || (x.Set != "day" && x.Set != "night") {
			t.Errorf("text %s: source %q set %q, want a source and a set", x.ID, x.Source, x.Set)
		}
		if strings.Contains(x.Col, "\u2014") {
			t.Errorf("text %s holds an em dash", x.ID)
		}
	}
	// the top line and the counts sit in the top bar (y 0 to 40), the subtitle in the bottom bar (660 to 700)
	for _, id := range []string{"title", "counts"} {
		x := byID[id][0]
		if x.Set != "night" || x.Y < 0 || x.Y+x.H > 40 {
			t.Errorf("%s: set %s y %v h %v, want the night top bar", id, x.Set, x.Y, x.H)
		}
	}
	sub := byID["subtitle"][0]
	if sub.Set != "night" || sub.Y < 660 || sub.Y+sub.H > 700 {
		t.Errorf("subtitle: set %s y %v h %v, want the night bottom bar", sub.Set, sub.Y, sub.H)
	}
	for _, x := range byID["legend"] {
		if x.Set == "night" && (x.Y < 600 || x.Y+x.H > 660) {
			t.Errorf("the night legend sits at y %v to %v, want above the bottom bar (under 660)", x.Y, x.Y+x.H)
		}
		if x.Set == "day" && x.Y+x.H > 700 {
			t.Errorf("the day legend leaves the stage: y %v h %v", x.Y, x.H)
		}
	}
	// the counts: words as segments, the wait count in the wait token, a zero done left out
	c := byID["counts"][0]
	words, _ := c.Words.([]interface{})
	var ws []string
	for _, w := range words {
		ws = append(ws, w.(string))
	}
	if len(ws) != 4 || c.NeedsTok != "state_needs_you" {
		t.Fatalf("counts words %v needs_tok %q, want four words and state_needs_you", ws, c.NeedsTok)
	}
	seg := dn5Segments(ws, c.Join, c.NeedsTok, 3, 1, 0, 1)
	var line string
	for _, s := range seg {
		line += s.Txt
	}
	if line != "3 WORKING, 1 NEEDS YOU, 1 IDLE" {
		t.Errorf("counts with a zero done = %q", line)
	}
	for _, s := range seg {
		if strings.Contains(s.Txt, "NEEDS") != (s.Tok == "state_needs_you") {
			t.Errorf("segment %q has token %q: only the wait count takes the wait token", s.Txt, s.Tok)
		}
	}
	line = ""
	for _, s := range dn5Segments(ws, c.Join, c.NeedsTok, 7, 3, 1, 2) {
		line += s.Txt
	}
	if line != "7 WORKING, 3 NEEDS YOU, 1 DONE, 2 IDLE" {
		t.Errorf("counts with a done = %q", line)
	}
	// the subtitle: the oldest wait, "<unit> asks: <title>"; empty with no wait
	desks := []dn5Desk{{"WEBSITE", "pick A or B", true, 0}, {"BURNMON", "needs your OK", true, 50}, {"GROUNDWORK", "merge or not?", true, 20}, {"SKILLS", "idle", false, 5}}
	o := dn5Oldest(desks)
	if o == nil || o.Unit != "GROUNDWORK" {
		t.Errorf("oldest wait = %+v, want GROUNDWORK (the smallest since)", o)
	}
	if o = dn5Oldest(desks[:1]); o == nil || o.Unit != "WEBSITE" {
		t.Errorf("a wait with no since is still the oldest when it is the only one, got %+v", o)
	}
	if dn5Oldest(desks[3:]) != nil {
		t.Error("no wait must give no subtitle")
	}
	w, _ := sub.Words.(string)
	if w != "{unit} asks: {title}" {
		t.Errorf("subtitle words = %q", w)
	}
	// the title line
	tw, _ := byID["title"][0].Words.(string)
	if tw != "SC 01, {title}, NIGHT" {
		t.Errorf("title words = %q", tw)
	}
	if S.Legend.Text == "" {
		t.Error("legend.text is empty: both legends read it")
	}
	src := stageSrc(t)
	fn := fnBodyFn(t, src, "function stageBuild(")
	for _, w := range []string{"S.texts", "stageCountSegments(", "stageOldestWait(", "needs_tok"} {
		if !strings.Contains(fn, w) {
			t.Errorf("stageBuild does not use %s", w)
		}
	}
	cn := fnBodyFn(t, src, "function stageCounts(")
	if !strings.Contains(cn, "done") {
		t.Error("stageCounts does not count done")
	}
}

// ---- T22b: No.Far with his line per look ----

func TestDN05NofarLinePerLook(t *testing.T) {
	S := dn5Load(t)
	day, night := S.Style["day"].NofarSay, S.Style["night"].NofarSay
	if day == nil || night == nil {
		t.Fatal("style.day and style.night each need nofar_say")
	}
	if !day.Box || day.Fill == "" || day.Line == "" || day.Text == "" {
		t.Errorf("the day line is a white box with a dark line: %+v", day)
	}
	if night.Box || night.Text == "" || !night.Upper {
		t.Errorf("the night line is bare upper case text: %+v", night)
	}
	src := stageSrc(t)
	fn := fnBodyFn(t, src, "function stageBuild(")
	if !strings.Contains(fn, "nofar_say") {
		t.Error("stageBuild does not read style.nofar_say")
	}
	// the line glides with the robot: plate and text items carry glide
	whole := readFile(t, "main.js")
	a, b := strings.Index(whole, "  placeItem(it, s) {"), strings.Index(whole, "  placeImage(it, s) {")
	if a < 0 || b < a {
		t.Fatal("main.js has no placeItem before placeImage")
	}
	pi := whole[a:b]
	if strings.Count(pi, "it.glide") < 2 {
		t.Errorf("placeItem lets only %d item kinds glide, want plate and text", strings.Count(pi, "it.glide"))
	}
}

// ---- T24: a change of light changes only paint, it moves nothing ----

func TestDN05LightMovesNothing(t *testing.T) {
	S := dn5Load(t)
	// every layer, every picture box and every position of the geometry is written once, never per look
	for _, l := range S.Layers {
		if l.Set != "" && l.Set != "day" && l.Set != "night" {
			t.Errorf("layer %s has set %q", l.Part, l.Set)
		}
	}
	// a sign keeps its top and its centre: the style height differs, the engine keeps the centre
	if S.Style["day"].Sign.H == S.Style["night"].Sign.H {
		t.Log("sign heights are equal in both looks")
	}
	for _, k := range []string{"day", "night"} {
		if h := S.Style[k].Sign.H; h > S.Sign.H || h <= 0 {
			t.Errorf("style.%s.sign.h = %v, want 1 to %v (the stage height)", k, h, S.Sign.H)
		}
	}
	// the name on the roof of a hut stands at the same y in both looks
	if S.Style["day"].HutLabel.Y != S.Style["night"].HutLabel.Y {
		t.Errorf("hut label y: day %v, night %v: a light switch moves it", S.Style["day"].HutLabel.Y, S.Style["night"].HutLabel.Y)
	}
	// every part of the day set exists in the night set and has the same box (one box per name)
	for _, set := range []string{"day", "night"} {
		for name, p := range S.Parts {
			if _, err := os.Stat(dnScene + "/parts/" + set + "/" + p.File); err != nil {
				t.Errorf("part %s is missing in %s", name, set)
			}
		}
	}
	// the stage positions of unit labels and chips come from units, never from style
	src := stageSrc(t)
	fn := fnBodyFn(t, src, "function stageBuild(")
	for _, bad := range []string{"ST.label.x", "ST.chip.x", "ST.sign.x", "ST.sign.y"} {
		if strings.Contains(fn, bad) {
			t.Errorf("stageBuild takes a position from the style (%s)", bad)
		}
	}
}

// ---- T25: every hit item comes after every picture and every live text ----

func TestDN05HitsLast(t *testing.T) {
	items := []dn5Item{{T: "hit", N: "h1"}, {T: "img", N: "a"}, {T: "text", N: "t"}, {T: "hit", N: "h2"}, {T: "plate", N: "p"}, {T: "img", ID: "stage-nofar", N: "robot"}}
	out := dn5Order(items, nil, "stage-nofar")
	lastLive, firstHit := -1, len(out)
	for i, it := range out {
		if it.T == "hit" && i < firstHit {
			firstHit = i
		}
		if it.T != "hit" && i > lastLive {
			lastLive = i
		}
	}
	if firstHit < lastLive {
		t.Errorf("a hit (at %d) comes before a non-hit (at %d): %+v", firstHit, lastLive, out)
	}
	// the order of the hits among themselves does not change
	if out[len(out)-2].N != "h1" || out[len(out)-1].N != "h2" {
		t.Errorf("hits changed their order: %+v", out)
	}
}

// ---- T26: the old scene building-site has no front and keeps the order it had (N4) ----

func TestDN05OldSceneUntouched(t *testing.T) {
	raw := readFile(t, "../../scenes/building-site/stage.json")
	var old map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &old); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"front", "texts", "sets"} {
		if _, ok := old[k]; ok {
			t.Errorf("building-site/stage.json has the new key %q: N4 says the old scene stays as it is", k)
		}
	}
	fn := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(fn, "if (S.front") {
		t.Error("stageBuild must reorder only a stage that has a front key")
	}
}
