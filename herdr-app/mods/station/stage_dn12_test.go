package station

// Run DN, turn DN.12 (plan C:\ZND\10_holding\04_assets\2026-12-07_dn_orbit_plan.md, sections 3 and 6, tests
// T7 to T16): the scene "orbital-yard" in the engine. No JavaScript runs: main.js is read as source, the
// stage file as data, and the pure rules are mirrored in Go as in stage_dn03_test.go (dn3Build, dn3SignBox).

import (
	"encoding/json"
	"math"
	"regexp"
	"strings"
	"testing"
)

type dn12Extra struct {
	Sign struct {
		CordDy *float64 `json:"cord_dy"`
		Hut    struct{ Y float64 }
	}
	Front []json.RawMessage
	Figs  struct {
		Box  struct{ W, H, FeetDy float64 } `json:"box"`
		Hat  string
		Tint map[string]string
	} `json:"figures"`
	Signal struct {
		Off struct{ Part string }
		On  struct {
			Masks []struct{ Part, Tint string }
			Over  struct{ Part string }
		}
		Text struct{ Words string }
	}
	Meter struct {
		Label    string
		SubWords string `json:"sub_words"`
		None     string
	} `json:"meter"`
	Nofar struct {
		Y, X0, X1, Step, W, H float64
		Say                   struct{ Dy, W, H float64 }
	}
	Style map[string]struct {
		Meter struct {
			X, W    float64
			Board   struct{ X, Y, W, H float64 }
			LabelY  float64 `json:"label_y"`
			LabelPx float64 `json:"label_px"`
			ValueY  float64 `json:"value_y"`
			ValuePx float64 `json:"value_px"`
			SubY    float64 `json:"sub_y"`
			SubPx   float64 `json:"sub_px"`
		}
		NofarSay struct {
			Dx, Dy, W, H, Px, Per, Pad float64
		} `json:"nofar_say"`
		HutLabel struct{ Y, Per float64 } `json:"hut_label"`
	}
}

func dn12Load(t *testing.T) (dn3Stage, dn12Extra) {
	t.Helper()
	raw := readFile(t, orbScene+"/stage.json")
	var s dn3Stage
	var x dn12Extra
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(raw), &x); err != nil {
		t.Fatal(err)
	}
	return s, x
}

// dn12Cord mirrors the cord of signAt: with sign.cord_dy it starts that far under the beam line and ends
// at the top of the sign; without the key it is the 2 or 3 px tick at the beam line (today's cords).
func dn12Cord(cordDy *float64, top, signY float64, two bool) (y, h float64) {
	if cordDy == nil {
		if two {
			return top, 2
		}
		return top, 3
	}
	y = top + *cordDy
	return y, math.Max(1, signY-y)
}

// T7: sign.cord_dy moves the cords to the cabin rim; no key keeps the cords of building-site-v2.
func TestDN12CordDy(t *testing.T) {
	_, x := dn12Load(t)
	if x.Sign.CordDy == nil || *x.Sign.CordDy != 7 {
		t.Fatalf("orbital-yard sign.cord_dy = %v, want 7", x.Sign.CordDy)
	}
	// the cabin rim is the top of the module plus 7 (run DR: the beam line is the module top, step 124); the
	// sign top is the beam line plus dy (9)
	s, _ := dn12Load(t)
	top := s.Units.Origin.Y - s.Units.Step*0 - s.Units.Step // beam line of the lowest module
	y, h := dn12Cord(x.Sign.CordDy, top, top+s.Sign.Dy, true)
	if y != top+7 || y+h != top+s.Sign.Dy {
		t.Errorf("cord runs %.0f to %.0f, want %.0f to %.0f", y, y+h, top+7, top+s.Sign.Dy)
	}
	if y0, h0 := dn12Cord(nil, 100, 102, true); y0 != 100 || h0 != 2 {
		t.Errorf("no key, two ticks: y %.0f h %.0f, want 100 and 2", y0, h0)
	}
	if y0, h0 := dn12Cord(nil, 100, 102, false); y0 != 100 || h0 != 3 {
		t.Errorf("no key, one tick: y %.0f h %.0f, want 100 and 3", y0, h0)
	}
	// the building site does not carry the key
	if strings.Contains(readFile(t, dnScene+"/stage.json"), "cord_dy") {
		t.Error("building-site-v2 must keep today's cords (no cord_dy)")
	}
	sign := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(sign, "G.cord_dy") {
		t.Error("signAt does not read sign.cord_dy")
	}
}

// T8: for every cast, the signs, the figures and the name plates of a module stay in their bands.
func TestDN12ModuleGeometry(t *testing.T) {
	s, x := dn12Load(t)
	P := s.Style["day"].Sign
	LP := x.Style["day"]
	_ = LP
	for _, cast := range []string{"artboard", "one", "seven"} {
		floors, _ := dn3Build(s, cast)
		for _, f := range floors {
			who := cast + "/" + f.name
			T := f.base - s.Units.Step // run DR (F4): a module is 124 high, the cabin lies at T+8 to T+90, x 540 to 1020
			if f.empty {
				continue
			}
			var prev *dn3Sign
			var figs [][4]float64
			for _, a := range f.shown {
				cx := s.Units.Origin.X + s.Units.Module.Dx + s.Slots.List[a.place].Dx + s.Slots.W/2
				figs = append(figs, [4]float64{cx - x.Figs.Box.W/2, f.base - s.Slots.FootDy - x.Figs.Box.H, x.Figs.Box.W, x.Figs.Box.H})
				b := dn3SignBox(s, P, a.text, cx, f.base-s.Units.Step)
				if b.x < 540 || b.x+b.w > 1020 || b.y < T+8 || b.y+b.h > T+90 {
					t.Errorf("%s: sign %q at %.0f,%.0f %.0fx%.0f lies outside the cabin", who, b.txt, b.x, b.y, b.w, b.h)
				}
				if b.w > 100 {
					t.Errorf("%s: sign %q is %.0f wide, want 100 at most", who, b.txt, b.w)
				}
				if prev != nil && b.x < prev.x+prev.w+6-0.01 {
					t.Errorf("%s: sign %q is closer than 6 to the sign before it", who, b.txt)
				}
				for _, fb := range figs {
					if b.x < fb[0]+fb[2] && b.x+b.w > fb[0] && b.y < fb[1]+fb[3] && b.y+b.h > fb[1] {
						t.Errorf("%s: sign %q meets a figure box %v", who, b.txt, fb)
					}
				}
				cp := b
				prev = &cp
			}
			for _, fb := range figs {
				// the box has clear margins; the widest pose reaches 40 px left and 58 px right of its centre
				if cx := fb[0] + fb[2]/2; cx-40 < 540 || cx+58 > 1020 || fb[1] < T+8 || fb[1]+fb[3] > T+90 {
					t.Errorf("%s: figure box %v lies outside the cabin", who, fb)
				}
			}
			// the name plate lies in the hull band under the cabin window, clear of every figure box
			ny := f.base + s.Units.Label.Dy
			if ny < T+92 || ny+s.Units.Label.H > T+118 {
				t.Errorf("%s: name plate y %.0f to %.0f lies outside the hull band %.0f to %.0f", who, ny, ny+s.Units.Label.H, T+92, T+118)
			}
			for _, fb := range figs {
				if ny < fb[1]+fb[3] {
					t.Errorf("%s: name plate meets the figure box %v", who, fb)
				}
			}
			// the chip sits at the right end of the cabin, under the signs and above the arm of the last figure
			if f.hidden > 0 {
				c := s.Units.Chip
				if c.X < 990 || c.X+c.W > 1020 || f.base+c.Dy < T+26 || f.base+c.Dy+c.H > T+56 {
					t.Errorf("%s: chip %+v lies outside its corner of the cabin", who, c)
				}
			}
		}
	}
}

// T9: the cut at 14 holds for the narrower sign of this scene.
func TestDN12SignCut(t *testing.T) {
	s, _ := dn12Load(t)
	P := s.Style["day"].Sign
	b := dn3SignBox(s, P, "01234567890123", 725, 330)
	if b.txt != "01234567890123" || b.w > 104 {
		t.Errorf("14 characters: %q, %.0f wide", b.txt, b.w)
	}
	b = dn3SignBox(s, P, "012345678901234", 725, 330)
	if b.txt != "0123456789012\u2026" || b.w > 104 {
		t.Errorf("15 characters: %q, %.0f wide", b.txt, b.w)
	}
}

// T10: pods. Five units give one pod and the shuttle; six clear the shuttle; eight give "+2 more units".
func TestDN12Pods(t *testing.T) {
	s, x := dn12Load(t)
	spots := s.Units.More.Spots
	if len(spots) != 3 {
		t.Fatalf("pods: %d spots, want 3", len(spots))
	}
	if len(spots[1].Clears) != 1 || spots[1].Clears[0] != "shuttle" || len(spots[0].Clears) != 0 {
		t.Errorf("the second pod must clear the shuttle and the first must not: %+v", spots)
	}
	for i, sp := range spots {
		if i > 0 && math.Abs(spots[i-1].X-sp.X-150) > 0.01 {
			t.Errorf("pod %d is not at pitch 150", i)
		}
		cx := sp.X + s.Units.More.Slot.Dx
		b := dn3SignBox(s, s.Style["day"].Sign, "01234567890123", cx, x.Sign.Hut.Y-s.Sign.Dy)
		if b.y < 400 || b.y+b.h+10 > sp.Y+4 || b.y != x.Sign.Hut.Y {
			t.Errorf("pod %d: sign y %.0f to %.0f (pointer to %.0f), want it over the disc top %.0f", i, b.y, b.y+b.h, b.y+b.h+10, sp.Y+4)
		}
		// the name stands under the pod, at most 148 wide, and meets no neighbour
		w := 18*x.Style["day"].HutLabel.Per + 18
		if w > 148.01 {
			t.Errorf("pod %d name is %.1f wide", i, w)
		}
		if x.Style["day"].HutLabel.Y < s.Units.More.Slot.FootY+30 {
			t.Errorf("pod name y %.0f is not under the pod figure", x.Style["day"].HutLabel.Y)
		}
	}
	if s.Units.More.WordsMore != "+{n} more units" {
		t.Errorf("words_more = %q", s.Units.More.WordsMore)
	}
	// five units: one pod; the cast seven: three pods and four modules
	if _, huts := dn3Build(s, "artboard"); len(huts) != 1 {
		t.Errorf("artboard: %d pods, want 1", len(huts))
	}
	if fl, huts := dn3Build(s, "seven"); len(huts) != 3 || len(fl) != 4 {
		t.Errorf("seven: %d modules and %d pods, want 4 and 3", len(fl), len(huts))
	}
	if _, huts := dn3Build(s, "one"); len(huts) != 0 {
		t.Errorf("one: %d pods, want 0", len(huts))
	}
}

// T11: the masks. The band and the chest ride every state but empty; the flag and the tick only their state.
func TestDN12Masks(t *testing.T) {
	_, x := dn12Load(t)
	if x.Figs.Hat != "mask_band" {
		t.Errorf("figures.hat = %q, want mask_band", x.Figs.Hat)
	}
	var f map[string]json.RawMessage
	var raw struct {
		Figures map[string]json.RawMessage `json:"figures"`
	}
	if err := json.Unmarshal([]byte(readFile(t, orbScene+"/stage.json")), &raw); err != nil {
		t.Fatal(err)
	}
	f = raw.Figures
	type fig struct {
		Frames []string
		Masks  []string
	}
	has := func(m []string, n string) bool {
		for _, v := range m {
			if v == n {
				return true
			}
		}
		return false
	}
	for _, st := range []string{"needs_you", "done", "idle"} {
		var g fig
		if err := json.Unmarshal(f[st], &g); err != nil {
			t.Fatal(err)
		}
		if !has(g.Masks, "mask_chest") {
			t.Errorf("%s lacks mask_chest", st)
		}
		if has(g.Masks, "mask_flag") != (st == "needs_you") || has(g.Masks, "mask_tick") != (st == "done") {
			t.Errorf("%s has the wrong flag or tick mask: %v", st, g.Masks)
		}
	}
	var work []fig
	if err := json.Unmarshal(f["working"], &work); err != nil || len(work) != 2 {
		t.Fatalf("working variants: %v %v", len(work), err)
	}
	for _, v := range work {
		if !has(v.Masks, "mask_chest") || has(v.Masks, "mask_flag") || has(v.Masks, "mask_tick") {
			t.Errorf("a working variant has masks %v", v.Masks)
		}
	}
	var empty fig
	if err := json.Unmarshal(f["empty"], &empty); err != nil || len(empty.Masks) != 0 {
		t.Errorf("empty has masks: %v %v", empty.Masks, err)
	}
	for k, want := range map[string]string{"working": "state_working", "needs_you": "state_needs_you", "done": "state_done", "idle": "state_idle"} {
		if x.Figs.Tint[k] != want {
			t.Errorf("tint %s = %q, want %s", k, x.Figs.Tint[k], want)
		}
	}
}

// T12: an empty front list is set, and the engine then puts the hits last.
func TestDN12HitsLast(t *testing.T) {
	_, x := dn12Load(t)
	if x.Front == nil || len(x.Front) != 0 {
		t.Errorf("front = %v, want an empty list that is set", x.Front)
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(build, "if (S.front) {") || !strings.Contains(build, "stageOrder(items, front") {
		t.Error("stageBuild does not order the items when the stage has a front key")
	}
	order := fnBodyFn(t, stageSrc(t), "function stageOrder(")
	if !strings.Contains(order, `it.t === "hit"`) {
		t.Error("stageOrder does not put the hits last")
	}
}

// T13: No.Far's box and his line stay left of the modules and above the pod signs at every stop.
func TestDN12NoFar(t *testing.T) {
	s, x := dn12Load(t)
	N := x.Nofar
	NS := x.Style["day"].NofarSay
	stops := int(math.Floor((N.X1-N.X0)/N.Step)) + 1
	if stops != 7 {
		t.Errorf("stops = %d, want 7", stops)
	}
	for i := 0; i < stops; i++ {
		nx := N.X0 + float64(i)*N.Step
		lw := math.Min(NS.W, float64(len("nothing to sweep"))*NS.Per+NS.Pad)
		right := nx + NS.Dx + lw
		if right > s.Units.Origin.X {
			t.Errorf("stop %d: his line reaches x %.0f, the modules start at %.0f", i, right, s.Units.Origin.X)
		}
		if nx+N.W > s.Units.Origin.X+N.W && nx > s.Units.Origin.X {
			t.Errorf("stop %d: his box passes the modules", i)
		}
		if N.Y+N.H > x.Sign.Hut.Y {
			t.Errorf("his lane ends at y %.0f, the pod signs start at %.0f", N.Y+N.H, x.Sign.Hut.Y)
		}
	}
	if NS.Dx+NS.W > N.W {
		t.Errorf("his line box (dx %.0f, w %.0f) leaves his box of %.0f", NS.Dx, NS.W, N.W)
	}
}

// T14: the beacon draws off (no text) or on (two masks, the lit part, the plate "N needs you").
func TestDN12Beacon(t *testing.T) {
	_, x := dn12Load(t)
	if x.Signal.Off.Part != "beacon_off" || x.Signal.On.Over.Part != "beacon_on" || x.Signal.Text.Words != "{n} needs you" {
		t.Errorf("signal = %+v", x.Signal)
	}
	if len(x.Signal.On.Masks) != 2 {
		t.Fatalf("beacon masks = %+v", x.Signal.On.Masks)
	}
	for _, m := range x.Signal.On.Masks {
		if m.Tint != "state_needs_you" {
			t.Errorf("beacon mask %s tint %q", m.Part, m.Tint)
		}
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(build, "if (c.needs > 0) {") || !strings.Contains(build, "G.on.masks") || !strings.Contains(build, "G.off.part") {
		t.Error("stageBuild does not switch the beacon on the count of waits")
	}
	s, _ := dn12Load(t)
	if _, n := dn12Waits(s, "artboard"); n != 1 {
		t.Errorf("artboard: %d waits, want 1", n)
	}
	if _, n := dn12Waits(s, "one"); n != 0 {
		t.Errorf("one: %d waits, want 0 (beacon dark)", n)
	}
	if _, n := dn12Waits(s, "seven"); n != 3 {
		t.Errorf("seven: %d waits, want 3", n)
	}
}

func dn12Waits(s dn3Stage, cast string) (agents, waits int) {
	for _, u := range s.Demo[cast].Units {
		for _, a := range u.Agents {
			if a.State == "empty" {
				continue
			}
			agents++
			if a.State == "needs_you" {
				waits++
			}
		}
	}
	return
}

// T15: the three meter lines lie inside the board for the cast value and for "not measured", one or two lines.
func TestDN12Meter(t *testing.T) {
	_, x := dn12Load(t)
	PM := x.Style["day"].Meter
	if x.Meter.Label != "YARD METER" || x.Meter.None != "not measured" || x.Meter.SubWords != "5 h and week: not measured" {
		t.Errorf("meter words = %+v", x.Meter)
	}
	lineH := func(px float64) float64 { return math.Max(9, math.Floor(px)) * 1.3 }
	for _, v := range []string{"EUR 8.21/h", "not measured"} {
		px := math.Min(PM.ValuePx, math.Floor((PM.W-4)/(float64(len(v))*0.6)))
		if px < 9 || float64(len(v))*px*0.6 > PM.W {
			t.Errorf("value %q at %.0f px does not fit %.0f wide", v, px, PM.W)
		}
	}
	if PM.LabelY+lineH(PM.LabelPx) > PM.ValueY {
		t.Errorf("the label meets the value")
	}
	subTop := math.Max(PM.SubY, PM.ValueY+lineH(PM.ValuePx))
	if subTop+lineH(PM.SubPx) > PM.Board.Y+PM.Board.H {
		t.Errorf("one sub line ends at %.1f, past the board bottom %.0f", subTop+lineH(PM.SubPx), PM.Board.Y+PM.Board.H)
	}
	if PM.X < PM.Board.X || PM.X+PM.W > PM.Board.X+PM.Board.W {
		t.Errorf("the meter texts (x %.0f, w %.0f) leave the board %+v", PM.X, PM.W, PM.Board)
	}
}

var dn12Hex = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)

// T16: main.js names no scene and no part of this scene, and the engine holds no colour value.
func TestDN12NoSceneNameInTheEngine(t *testing.T) {
	src := readFile(t, "main.js")
	for _, w := range []string{"orbital-yard", "orbital", "astronaut", "beacon", "shuttle"} {
		for i, ln := range strings.Split(src, "\n") {
			if strings.Contains(strings.ToLower(ln), w) && !strings.HasPrefix(strings.TrimSpace(ln), "//") && !strings.Contains(ln, "// ") {
				t.Errorf("main.js line %d names %q outside a comment: %s", i+1, w, strings.TrimSpace(ln))
			}
		}
	}
	for _, fn := range []string{"function stageSign(", "function stageBuild(", "function stageOrder("} {
		if m := dn12Hex.FindString(fnBodyFn(t, stageSrc(t), fn)); m != "" {
			t.Errorf("%s holds the colour value %s", fn, m)
		}
	}
}
