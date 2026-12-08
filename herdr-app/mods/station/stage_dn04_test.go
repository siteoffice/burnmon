package station

// Run DN, turn DN.04 (plan C:\ZND\10_holding\04_assets\2026-12-07_dn_plan.md, sections 2 and 5, tests T12 to
// T21): the figures of the building site (two working figures picked by a stable hash, the welder on two
// frames, hats and flags as masks under the figure, the glow under a figure), the girder, the hit boxes and
// the casts as data. No JavaScript runs: main.js is read as source, stage.json as data, and the pure rules
// are mirrored in Go as in stage_dn03_test.go. The lamp, the meter, the huts and the extras are in
// stage_dn04b_test.go.

import (
	"encoding/json"
	"strings"
	"testing"
)

type dn4Frames struct {
	Frames []string
	Masks  []string
	Glow   *struct {
		Frames       []string
		Dx, Dy, W, H float64
	}
}

type dn4Stage struct {
	Layers []struct {
		ID     string
		Part   string
		When   string
		Frames []string
	}
	Slots struct {
		Glow map[string]struct {
			Part, Set, Tint string
			Dx, Dy, W, H    float64
		}
	}
	Figures struct {
		Box struct {
			W, H   float64
			FeetDy float64 `json:"feet_dy"`
		}
		Hit        struct{ W, H float64 }
		Hat        string
		MasksUnder bool `json:"masks_under"`
		Tint       map[string]string
		Working    []dn4Frames
		NeedsYou   dn4Frames `json:"needs_you"`
		Done       dn4Frames
		Idle       dn4Frames
		Empty      dn4Frames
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

func dn4Load(t *testing.T) dn4Stage {
	t.Helper()
	var st dn4Stage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

// dn4FigureIndex mirrors figureIndex: a stable pick from the terminal address.
func dn4FigureIndex(address string, n int) int {
	var h uint32
	for _, c := range []rune(address) {
		h = h*31 + uint32(c)
	}
	if n > 0 {
		return int(h % uint32(n))
	}
	return 0
}

// ---- T12: a stable hash picks one of the two working figures ----

func TestDN04WorkingVariantIsStable(t *testing.T) {
	S := dn4Load(t)
	if len(S.Figures.Working) != 2 || len(S.Figures.Working[0].Frames) != 1 || len(S.Figures.Working[1].Frames) != 2 {
		t.Fatalf("figures.working = %+v, want the worker (1 frame) and the welder (2 frames)", S.Figures.Working)
	}
	seen := map[int]bool{}
	for i := 0; i < 24; i++ {
		a := "w:1:" + string(rune('a'+i))
		first := dn4FigureIndex(a, 2)
		for k := 0; k < 5; k++ {
			if dn4FigureIndex(a, 2) != first {
				t.Fatalf("address %q picked another figure on the same input", a)
			}
		}
		seen[first] = true
	}
	if !seen[0] || !seen[1] {
		t.Errorf("24 addresses never picked both figures: %v", seen)
	}
	src := stageSrc(t)
	fn := fnBodyFn(t, src, "function stageFigureSet(")
	for _, w := range []string{"figureIndex(d.address", "F.working", "d.variant"} {
		if !strings.Contains(fn, w) {
			t.Errorf("stageFigureSet does not use %s", w)
		}
	}
	for _, f := range []string{"function stageFigureSet(", "function stageBuild("} {
		if strings.Contains(fnBodyFn(t, src, f), "Math.random") {
			t.Errorf("%s uses Math.random: the pick must be stable", f)
		}
	}
}

// ---- T13: the welder shows frame a on an even tick and frame b on an odd one; the glow follows ----

func dn4Frame(frames []string, tick int) string { return frames[tick%len(frames)] }

func TestDN04WelderFramesFollowTheTick(t *testing.T) {
	S := dn4Load(t)
	w := S.Figures.Working[1]
	if w.Glow == nil || len(w.Glow.Frames) != 2 {
		t.Fatalf("the welder has no glow with two frames: %+v", w)
	}
	for tick := 0; tick < 6; tick++ {
		fig, glow := dn4Frame(w.Frames, tick), dn4Frame(w.Glow.Frames, tick)
		wantFig, wantGlow := "fig_weld_a", "glow_weld_a"
		if tick%2 == 1 {
			wantFig, wantGlow = "fig_weld_b", "glow_weld_b"
		}
		if fig != wantFig || glow != wantGlow {
			t.Errorf("tick %d: figure %s glow %s, want %s and %s", tick, fig, glow, wantFig, wantGlow)
		}
	}
	fn := fnBodyFn(t, stageSrc(t), "function stageFigureSet(")
	if !strings.Contains(fn, "tick % ") || !strings.Contains(fn, "glow.frames") {
		t.Error("stageFigureSet does not step the figure and its glow on the data tick")
	}
}

// ---- T14: masks come before their figure; the hat takes the colour of the state ----

func TestDN04MasksUnderTheFigure(t *testing.T) {
	S := dn4Load(t)
	F := S.Figures
	if F.Hat != "mask_hat" || !F.MasksUnder {
		t.Fatalf("figures.hat = %q, masks_under = %v", F.Hat, F.MasksUnder)
	}
	want := map[string]string{"working": "state_working", "needs_you": "state_needs_you", "done": "state_done", "idle": "state_idle"}
	for k, v := range want {
		if F.Tint[k] != v {
			t.Errorf("figures.tint[%s] = %q, want the token %s", k, F.Tint[k], v)
		}
	}
	if len(F.NeedsYou.Masks) != 1 || F.NeedsYou.Masks[0] != "mask_flag" || len(F.Done.Masks) != 1 || F.Done.Masks[0] != "mask_tick" {
		t.Errorf("flag and tick masks: needs_you %v, done %v", F.NeedsYou.Masks, F.Done.Masks)
	}
	if len(F.Idle.Masks) != 0 || len(F.Empty.Masks) != 0 {
		t.Error("idle and empty carry no extra mask")
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	agent := build[strings.Index(build, "const agent = "):]
	m := strings.Index(agent, "f.masks")
	f := strings.Index(agent, "img(f.part")
	if m < 0 || f < 0 || m > f {
		t.Errorf("in agent() the masks (%d) must be drawn before the figure (%d)", m, f)
	}
	set := fnBodyFn(t, stageSrc(t), "function stageFigureSet(")
	if !strings.Contains(set, "F.hat") || !strings.Contains(set, "F.tint") {
		t.Error("stageFigureSet does not tint the hat by the state token")
	}
	if strings.Contains(set, "mask_") {
		t.Error("stageFigureSet names a part: parts come from the stage file")
	}
}

// ---- T15: glows come before the first figure; the warm pool is only in the night set ----

func TestDN04GlowsBeforeTheFirstFigure(t *testing.T) {
	S := dn4Load(t)
	all, needs := S.Slots.Glow["all"], S.Slots.Glow["needs_you"]
	if all.Part != "glow_pool" || all.Set != "night" {
		t.Errorf("slots.glow.all = %+v, want glow_pool in the night set only", all)
	}
	if needs.Part != "mask_glow_needs" || needs.Tint != "state_needs_you" {
		t.Errorf("slots.glow.needs_you = %+v, want mask_glow_needs tinted state_needs_you", needs)
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	for _, w := range []string{"glowAt", "items.splice(glowAt", "glows.push"} {
		if !strings.Contains(build, w) {
			t.Errorf("stageBuild lacks %s: glows are collected and put before the first figure", w)
		}
	}
	if !strings.Contains(build, ".set === light") {
		t.Error("stageBuild does not skip a glow of the other set")
	}
}

// ---- T16: the girder steps its frames only while any agent works ----

func TestDN04GirderOnlyWhileWorking(t *testing.T) {
	S := dn4Load(t)
	found := false
	for _, L := range S.Layers {
		if L.ID == "girder" {
			found = true
			if L.When != "any_working" || len(L.Frames) != 2 || L.Frames[0] != "girder_a" || L.Frames[1] != "girder_b" {
				t.Errorf("girder layer = %+v", L)
			}
		}
	}
	if !found {
		t.Fatal("no girder layer")
	}
	// mirror of the layer rule: key on steps the frames, key off holds frame 0
	pick := func(on bool, tick int) string {
		f := []string{"girder_a", "girder_b"}
		if on {
			return f[tick%2]
		}
		return f[0]
	}
	if pick(false, 1) != "girder_a" || pick(false, 2) != "girder_a" || pick(true, 1) != "girder_b" || pick(true, 2) != "girder_a" {
		t.Error("girder frame rule")
	}
	build := fnBodyFn(t, stageSrc(t), "function stageBuild(")
	if !strings.Contains(build, "L.frames[ctx.tick % L.frames.length] : L.frames[0]") {
		t.Error("stageBuild lost the girder rule: frames step only while the life key is on")
	}
}

// ---- T20: the casts ----

func TestDN04Casts(t *testing.T) {
	S := dn4Load(t)
	count := func(c string) (units, agents int) {
		for _, u := range S.Demo[c].Units {
			units++
			for _, a := range u.Agents {
				if a.State != "empty" {
					agents++
				}
			}
		}
		return
	}
	if u, a := count("one"); u != 1 || a != 1 {
		t.Errorf("cast one: %d units, %d agents, want 1 and 1", u, a)
	}
	if u, a := count("seven"); u != 7 || a != 14 {
		t.Errorf("cast seven: %d units, %d agents, want 7 and 14", u, a)
	}
	if u, a := count("artboard"); u != 5 || a != 5 {
		t.Errorf("cast artboard: %d units, %d agents, want 5 and 5", u, a)
	}
	demo := fnBody(t, readFile(t, "main.js"), "  stageDemoCast(name) {")
	if !strings.Contains(demo, `"empty"`) || !strings.Contains(demo, "? null : {}") {
		t.Error("stageDemoCast does not turn the state empty into a desk with no agent")
	}
}

// ---- T21: the hit boxes of neighbour figures do not overlap ----

func TestDN04HitBoxes(t *testing.T) {
	S := dn4Load(t)
	if S.Figures.Hit.W != 48 || S.Figures.Hit.H != 80 {
		t.Fatalf("figures.hit = %+v, want 48 by 80", S.Figures.Hit)
	}
	dn := dn3Load(t)
	for _, cast := range []string{"artboard", "one", "seven"} {
		floors, _ := dn3Build(dn, cast)
		for _, f := range floors {
			top := f.base - dn.Units.Step
			for i, a := range f.shown {
				cx := dn.Units.Origin.X + dn.Units.Module.Dx + dn.Slots.List[a.place].Dx + dn.Slots.W/2
				x0, x1 := cx-S.Figures.Hit.W/2, cx+S.Figures.Hit.W/2
				for _, b := range f.shown[i+1:] {
					cx2 := dn.Units.Origin.X + dn.Units.Module.Dx + dn.Slots.List[b.place].Dx + dn.Slots.W/2
					if cx2-S.Figures.Hit.W/2 < x1 && cx2+S.Figures.Hit.W/2 > x0 {
						t.Errorf("%s/%s: two hit boxes overlap", cast, f.name)
					}
				}
				// the hit box stands under the sign of its agent: sign bottom is floor top + 26, hit top is below it
				if hitTop := top + 106 - S.Figures.Hit.H + 2; hitTop < top+26 {
					t.Errorf("%s/%s: the hit box (top %.0f) reaches up into the sign (bottom %.0f)", cast, f.name, hitTop, top+26)
				}
			}
		}
	}
	if !strings.Contains(fnBodyFn(t, stageSrc(t), "function stageBuild("), "F.hit") {
		t.Error("stageBuild does not size the hit area of a figure by figures.hit")
	}
}
