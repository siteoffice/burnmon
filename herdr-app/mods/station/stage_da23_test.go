package station

// Run DA2, turn DA.23 (repair of the findings B1 to B7 and P3, P6, P7 of
// C:\ZND\10_holding\04_assets\2026-12-07_da_site_diff.md). No JavaScript runs: main.js is read as source and
// stage.json as data, as in stage_da21_test.go.

import (
	"encoding/json"
	"strings"
	"testing"
)

type stage23 struct {
	Layers []struct {
		Part  string
		Front bool
	}
	Units struct {
		Label struct {
			Dy, H float64
		}
		More struct {
			Slot struct {
				BubbleDy float64 `json:"bubble_dy"`
			}
		}
	}
	Bubble struct {
		Pointer float64
		H       float64
	}
	Signal struct {
		Text struct{ X float64 }
	}
	Meter struct {
		SubWords string `json:"sub_words"`
	}
	Legend struct {
		Bg string
	}
}

func load23(t *testing.T) stage23 {
	t.Helper()
	var s stage23
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// B1, B5, B7: a text box never ends up smaller than the text at the smallest size, in a small zone.
func TestStageTextBoxGrowsAtSmallScale(t *testing.T) {
	js := stageSrc(t)
	if !strings.Contains(js, "const grow = ") {
		t.Fatal("stageBuild has no grow helper for the text boxes")
	}
	grow := js[strings.Index(js, "const grow = "):]
	grow = grow[:strings.Index(grow, "};")]
	for _, need := range []string{"STAGE_MIN_PX", "o.bold", "o.left", "o.pad"} {
		if !strings.Contains(grow, need) {
			t.Errorf("grow does not use %s", need)
		}
	}
	// every live text goes through grow: the txt helper, the label, the legend, the meter lines
	txt := js[strings.Index(js, "const txt = "):]
	txt = txt[:strings.Index(txt, "\n")]
	if !strings.Contains(txt, "grow(") {
		t.Error("the txt helper does not grow its box")
	}
	label := js[strings.Index(js, "const label = "):]
	label = label[:strings.Index(label, "\n  };")]
	if !strings.Contains(label, "grow(") {
		t.Error("the unit label does not grow its chip and its hit area")
	}
	// the host draws a padding for a text with a pad
	src := readFile(t, "main.js")
	if !strings.Contains(fnBody(t, src, "  placeItem(it, s) {"), "it.pad") {
		t.Error("placeItem does not draw the pad of a stage text")
	}
}

// B2: figures first, then every bubble, so a bubble is never under a figure of the floor above.
func TestStageBubblesDrawnAfterFigures(t *testing.T) {
	js := stageSrc(t)
	at := strings.Index(js, "// bubbles on top")
	if at < 0 {
		t.Fatal("no '// bubbles on top' section in stageBuild")
	}
	if !strings.Contains(js[at:], "for (const b of bubbles)") {
		t.Error("the bubbles are not drawn from the kept list")
	}
	figs := strings.Index(js, "SU.more.spots.forEach((sp, k) => {\n    const h = hutAt[k]")
	if figs < 0 || at < figs {
		t.Error("the bubbles are drawn before the last figure")
	}
	// turn DA.25: no unconditional lift of every second neighbour; the resolver lifts a bubble only when
	// it meets a figure, a label or another bubble
	if strings.Contains(js, "run % 2") || !strings.Contains(js, "const cands = []") {
		t.Error("the bubble lift is not left to the resolver")
	}
	if strings.Contains(js, "SL.list[k].bubble_dy") {
		t.Error("the fixed lift per slot is still used")
	}
}

// B3: the unit label sits above the head of a figure that holds a card (the card of needs_you, 89 px high
// in a floor 110 high), and a working figure's bubble (64 px + pointer + bubble) clears the label too.
func TestStageLabelClearsCardAndBubble(t *testing.T) {
	s := load23(t)
	if s.Units.Label.Dy+s.Units.Label.H > 110-89 {
		t.Errorf("label bottom %.0f is lower than the top of a needs_you figure (%d)", s.Units.Label.Dy+s.Units.Label.H, 110-89)
	}
	if bubbleTop := 110 - 64 - s.Bubble.Pointer - s.Bubble.H; s.Units.Label.Dy+s.Units.Label.H > bubbleTop {
		t.Errorf("label bottom %.0f is under the bubble of a working figure (top %.0f)", s.Units.Label.Dy+s.Units.Label.H, bubbleTop)
	}
	// a bubble that still meets the label in x moves right of it, and its pointer follows
	js := stageSrc(t)
	if !strings.Contains(js, "labelBox") || !strings.Contains(js, "bx = Math.max(") {
		t.Error("a bubble over a label is not moved clear of it")
	}
}

// B4: the figure in a hut has its bubble above the roof, so it never covers the hut's label.
func TestStageHutBubbleAboveRoof(t *testing.T) {
	s := load23(t)
	if s.Units.More.Slot.BubbleDy > -40 {
		t.Errorf("hut bubble_dy %.0f: the pointer must end above the roof (45 px above the floor of the hut)", s.Units.More.Slot.BubbleDy)
	}
}

// B6: the brick pile is a front layer, drawn after the floors.
func TestStageBricksInFront(t *testing.T) {
	s := load23(t)
	found := false
	for _, l := range s.Layers {
		if l.Part == "bricks" {
			found = true
			if !l.Front {
				t.Error("the bricks layer is not marked front")
			}
		} else if l.Front {
			t.Errorf("layer %s is marked front", l.Part)
		}
	}
	if !found {
		t.Fatal("no bricks layer")
	}
	js := stageSrc(t)
	if !strings.Contains(js, "L.front") {
		t.Error("stageBuild does not tell the front layers from the others")
	}
	if strings.Index(js, "// the front layers") < strings.Index(js, "// the floors, their extras") {
		t.Error("the front layers are drawn before the floors")
	}
}

// B7: the legend has a clear band behind it.
func TestStageLegendHasBand(t *testing.T) {
	if load23(t).Legend.Bg == "" {
		t.Error("the legend has no bg token")
	}
	js := stageSrc(t)
	if !strings.Contains(js, "LG.bg") {
		t.Error("stageBuild does not draw the legend band")
	}
}

// P3 (rule 15): the meter says what the burn line says; P7: the lamp text starts right of the glow.
func TestStageMeterWordsAndLampText(t *testing.T) {
	s := load23(t)
	burn := readFile(t, "../burn/rules.json")
	var b struct {
		Words map[string]string `json:"words"`
	}
	_ = json.Unmarshal([]byte(burn), &b)
	want := "5 h and week: not measured"
	if !strings.Contains(burn, `"`+want+`"`) {
		t.Fatalf("the burn mod no longer says %q", want)
	}
	if s.Meter.SubWords != want {
		t.Errorf("meter sub_words %q, the burn line says %q", s.Meter.SubWords, want)
	}
	// the glow part ends at x 992+128, the lamp base at 1036+36
	if s.Signal.Text.X < 1096 {
		t.Errorf("lamp text x %.0f touches the lamp", s.Signal.Text.X)
	}
}

// P6: a bubble is as wide as its text needs, never wider than the design width.
func TestStageBubbleWidthFollowsText(t *testing.T) {
	js := stageSrc(t)
	if !strings.Contains(js, "bubbleW(") {
		t.Error("stageBuild has no bubbleW")
	}
}

// B5: a meter line wider than the board at the smallest type is split into two lines at the space nearest
// the middle, so it never spills past the board.
func TestStageMeterSubSplitsInTwoLines(t *testing.T) {
	js := stageSrc(t)
	if !strings.Contains(js, "function stageSplit(") {
		t.Fatal("no stageSplit function")
	}
	body := fnBodyFn(t, js, "function stageSplit(")
	for _, need := range []string{"indexOf(\" \"", "Math.abs("} {
		if !strings.Contains(body, need) {
			t.Errorf("stageSplit lacks %q", need)
		}
	}
	build := fnBodyFn(t, js, "function stageBuild(")
	if !strings.Contains(build, "stageSplit(") || !strings.Contains(build, "M.sub.w") {
		t.Error("the meter sub line does not split when it is wider than the board")
	}
}

// B5: the meter lines that do not fit the board (64 px high) at the smallest type are left out, and the
// value carries them all as hover text (rule 12).
func TestStageMeterKeepsInsideBoard(t *testing.T) {
	var m struct {
		Meter struct {
			BoardH float64 `json:"board_h"`
		}
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site/stage.json")), &m); err != nil {
		t.Fatal(err)
	}
	if m.Meter.BoardH != 64 {
		t.Errorf("meter board_h %.0f, the board part is 64 high", m.Meter.BoardH)
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	for _, need := range []string{"M.board_h", "tip: subText", "meterTip"} {
		if !strings.Contains(build, need) {
			t.Errorf("stageBuild lacks %q", need)
		}
	}
}

// B2: two bubbles never overlap. After the lift of a neighbour, a bubble that still meets an earlier one
// moves right of it when its pointer stays inside the bubble, else above it.
func TestStageBubblesNeverOverlap(t *testing.T) {
	js := stageSrc(t)
	at := strings.Index(js, "// bubbles on top")
	if at < 0 {
		t.Fatal("no '// bubbles on top' section")
	}
	sec := js[at:]
	sec = sec[:strings.Index(sec, "// the signal")]
	for _, need := range []string{"placed", "b.cx", "p.bx + p.bw", "p.by - b.bh"} {
		if !strings.Contains(sec, need) {
			t.Errorf("the bubble section lacks %q", need)
		}
	}
}
