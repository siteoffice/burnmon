package station

// Run DN, turn DN.04, second part (plan sections 2 and 5, tests T17 to T19 and the extras of E8): the lamp
// on the crane, the meter board, the huts with the truck rule and the extras of the ground floor.

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

type dn4bMeter struct {
	X, W     float64
	LabelY   float64 `json:"label_y"`
	LabelPx  float64 `json:"label_px"`
	ValueY   float64 `json:"value_y"`
	ValuePx  float64 `json:"value_px"`
	SubY     float64 `json:"sub_y"`
	SubPx    float64 `json:"sub_px"`
	LabelCol string  `json:"label_col"`
	ValueCol string  `json:"value_col"`
	SubCol   string  `json:"sub_col"`
	Board    struct{ X, Y, W, H float64 }
}

type dn4bStage struct {
	Units struct {
		Extras []struct {
			Unit         int
			Part, Set    string
			FreeSlot     int `json:"free_slot"`
			Dx, Dy, W, H float64
		}
	}
	Signal struct {
		Off struct{ Part string }
		On  struct {
			Masks []struct{ Part, Tint string }
			Over  struct{ Part string }
		}
		Text struct {
			Words    string
			Tok      string
			PlateTok string `json:"plate_tok"`
			PlateTxt string `json:"plate_text"`
		}
	}
	Meter struct {
		Part, None string
		SubWords   string `json:"sub_words"`
	}
	Style map[string]struct {
		LampText struct {
			X, Y, W, H, Px float64
			Plate, Upper   bool
		} `json:"lamp_text"`
		Meter dn4bMeter
	}
}

func dn4bLoad(t *testing.T) dn4bStage {
	t.Helper()
	var st dn4bStage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

// ---- T17: the lamp ----

func dn4Lamp(words string, upper bool, needs int) string {
	if needs == 0 {
		return ""
	}
	t := strings.Replace(words, "{n}", string(rune('0'+needs)), 1)
	if upper {
		t = strings.ToUpper(t)
	}
	return t
}

func TestDN04LampOffAndOn(t *testing.T) {
	S := dn4bLoad(t)
	if S.Signal.Off.Part != "lamp_off" || S.Signal.On.Over.Part != "lamp_on" || len(S.Signal.On.Masks) != 2 {
		t.Fatalf("signal = %+v", S.Signal)
	}
	for _, m := range S.Signal.On.Masks {
		if m.Tint != "state_needs_you" {
			t.Errorf("lamp mask %s is tinted %q, want state_needs_you", m.Part, m.Tint)
		}
	}
	if S.Signal.Text.Words != "{n} needs you" || S.Signal.Text.Tok != "state_needs_you" {
		t.Errorf("signal.text = %+v", S.Signal.Text)
	}
	if got := dn4Lamp(S.Signal.Text.Words, false, 0); got != "" {
		t.Errorf("lamp off says %q, want no text", got)
	}
	if got := dn4Lamp(S.Signal.Text.Words, false, 2); got != "2 needs you" {
		t.Errorf("lamp on by day says %q", got)
	}
	if got := dn4Lamp(S.Signal.Text.Words, S.Style["night"].LampText.Upper, 3); got != "3 NEEDS YOU" {
		t.Errorf("lamp on at night says %q", got)
	}
	if !S.Style["day"].LampText.Plate || S.Style["night"].LampText.Plate {
		t.Error("the day lamp text stands on a plate, the night text does not")
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	for _, w := range []string{"G.on.masks", "G.on.over", "G.off", "ST.lamp_text", "c.needs > 0"} {
		if !strings.Contains(build, w) {
			t.Errorf("stageBuild does not use %s for the lamp", w)
		}
	}
}

// ---- T18: the meter, text inside the board ----

func TestDN04MeterInsideTheBoard(t *testing.T) {
	S := dn4bLoad(t)
	if S.Meter.None != "not measured" || S.Meter.SubWords != "5 h and week: not measured" {
		t.Errorf("meter words = %+v", S.Meter)
	}
	for _, light := range []string{"day", "night"} {
		M := S.Style[light].Meter
		B := M.Board
		if B.W == 0 || M.LabelCol == "" || M.ValueCol == "" || M.SubCol == "" {
			t.Errorf("%s: meter style lacks a board or a colour: %+v", light, M)
			continue
		}
		if M.X < B.X || M.X+M.W > B.X+B.W {
			t.Errorf("%s: the texts (x %.0f to %.0f) leave the board (x %.0f to %.0f)", light, M.X, M.X+M.W, B.X, B.X+B.W)
		}
		lh := func(px float64) float64 { return math.Max(9, math.Floor(px)) * 1.3 }
		valueH := lh(M.ValuePx)
		if M.LabelY < B.Y || M.LabelY+lh(M.LabelPx) > M.ValueY || M.ValueY+valueH > M.SubY {
			t.Errorf("%s: label, value and line overlap or leave the board", light)
		}
		// the line under the figure: two lines of "5 h and week: not measured" fit in the board
		if end := M.SubY + 2*lh(M.SubPx); end > B.Y+B.H {
			t.Errorf("%s: the two lines of the sub text end at %.1f, the board ends at %.1f", light, end, B.Y+B.H)
		}
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	// the value "not measured" (12 characters) must fit the board width at the size the engine picks
	for _, light := range []string{"day", "night"} {
		M := S.Style[light].Meter
		px := math.Min(M.ValuePx, math.Floor((M.W-4)/(float64(len(S.Meter.None))*0.6)))
		if float64(len(S.Meter.None))*px*0.6 > M.W {
			t.Errorf("%s: %q at %.0f px is wider than the board text width %.0f", light, S.Meter.None, px, M.W)
		}
	}
	for _, w := range []string{"valueText.length * 0.6", "ST.meter", "board.y + ST.meter.board.h", "label_col", "value_col", "sub_col"} {
		if !strings.Contains(build, w) {
			t.Errorf("stageBuild does not use %s for the meter", w)
		}
	}
}

// ---- T19: huts and the truck ----

func TestDN04HutsAndTheTruck(t *testing.T) {
	S := dn3Load(t)
	spots := S.Units.More.Spots
	if len(spots) != 3 || spots[0].X+33 != 330 || spots[1].X+33 != 170 || spots[2].X+33 != 10 {
		t.Fatalf("hut spots = %+v, want huts at x 330, 170 and 10", spots)
	}
	if len(spots[0].Clears) != 0 || len(spots[1].Clears) != 1 || spots[1].Clears[0] != "truck" || len(spots[2].Clears) != 0 {
		t.Errorf("the truck leaves with the second hut: clears = %v %v %v", spots[0].Clears, spots[1].Clears, spots[2].Clears)
	}
	if S.Units.More.Slot.Dx != 161 || S.Units.More.Slot.FootY != 598 || S.Units.More.WordsFree != "" || S.Units.More.WordsMore != "+{n} more units" {
		t.Errorf("hut slot or words: %+v", S.Units.More)
	}
	// the cast seven: four floors and three huts, the last hut a unit with no agent
	_, huts := dn3Build(S, "seven")
	if len(huts) != 3 {
		t.Fatalf("cast seven has %d huts, want 3", len(huts))
	}
	if huts[0].agent == nil || huts[1].agent == nil || huts[2].agent != nil {
		t.Errorf("huts of seven: agents %v %v %v, the third unit has none", huts[0].agent, huts[1].agent, huts[2].agent)
	}
	// four units or fewer: no hut
	if _, h := dn3Build(S, "artboard"); len(h) != 1 || h[0].name != "HOLDING" {
		t.Errorf("artboard: huts %+v, want the fifth unit HOLDING in the first hut", h)
	}
	if _, h := dn3Build(S, "one"); len(h) != 0 {
		t.Errorf("one: %d huts, want none", len(h))
	}
	// nine units: the last hut reads "+3 more units" (4 floors, 2 huts with a unit, 3 units in the last)
	if got := dn4More(9, 4, 3); got != 3 {
		t.Errorf("nine units: +%d more, want +3", got)
	}
	if got := dn4More(8, 4, 3); got != 2 || dn4More(7, 4, 3) != 0 {
		t.Errorf("eight units give +%d, seven give +%d", got, dn4More(7, 4, 3))
	}
	src := stageSrc(t)
	units := fnBodyFn(t, src, "function stageUnits(")
	for _, w := range []string{"clears[id]", "overflow", "list.length - (U.max + spots.length - 1)"} {
		if !strings.Contains(units, w) {
			t.Errorf("stageUnits does not use %s", w)
		}
	}
	build := fnBodyFn(t, src, "function stageBuild(")
	for _, w := range []string{"stageHutDesk(", "if (!h && (k > 0 || hang)) return;"} {
		if !strings.Contains(build, w) {
			t.Errorf("stageBuild lacks %s: a hut unit with no agent shows the empty figure, a free spot draws nothing", w)
		}
	}
}

// dn4More mirrors the count of the last hut: with more units than floors and spots the last spot reads
// "+N more units" (N = units minus the floors and the spots before it); else 0.
func dn4More(units, floors, spots int) int {
	if units <= floors+spots {
		return 0
	}
	return units - (floors + spots - 1)
}

// ---- E8: the extras of the ground floor appear only while their place is free ----

func TestDN04ExtrasWhilePlaceIsFree(t *testing.T) {
	S := dn4bLoad(t)
	d := dn3Load(t)
	if len(S.Units.Extras) != 2 {
		t.Fatalf("extras = %+v", S.Units.Extras)
	}
	free := func(cast string, slot int) bool {
		floors, _ := dn3Build(d, cast)
		for _, a := range floors[0].shown {
			if a.place == slot-1 {
				return false
			}
		}
		return true
	}
	box, bricks := S.Units.Extras[0], S.Units.Extras[1]
	if box.Part != "site_box" || box.Set != "day" || box.FreeSlot != 1 || bricks.Part != "bricks" || bricks.FreeSlot != 4 {
		t.Errorf("extras = %+v", S.Units.Extras)
	}
	if !free("artboard", box.FreeSlot) || !free("artboard", bricks.FreeSlot) {
		t.Error("artboard: the ground floor has one agent in place 2, both extras show")
	}
	if free("seven", box.FreeSlot) || free("seven", bricks.FreeSlot) {
		t.Error("seven: the ground floor has four figures, no extra shows")
	}
	if int(box.Dx) != 48 || int(box.Dy) != -48 || int(bricks.Dx) != 428 || int(bricks.Dy) != -54 {
		t.Errorf("extra boxes moved: %+v", S.Units.Extras)
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	for _, w := range []string{"e.free_slot", "e.set", "stageFloorPlaces("} {
		if !strings.Contains(build, w) {
			t.Errorf("stageBuild does not use %s for the extras", w)
		}
	}
}
