package station

// Run DR, turn DR.02 (plan C:\ZND\10_holding\04_assets\2026-12-08_dr_plan.md, section 5, tests T3 to
// T6): the art of the scene "building-site-v2", read as SVG source. No renderer runs. F1 the wings,
// F2 the night backlight, F3 the wet ground.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The parts whose file changed in turn DR.02. Herdr keeps a loaded picture until it restarts, so a
// changed part gets a new file name (rule Q4). The old files stay on disk, named by nothing.
var drFiles = map[string]string{
	"back": "back_r.svg", "wing_sky": "wing_sky_r.svg", "wing_street": "wing_street_r.svg",
	"crane": "crane_r.svg", "front_wet": "front_wet_f.svg", "front_rain": "front_rain_r.svg",
	"back_glow": "back_glow.svg", "front_props": "front_props_e.svg", "seam_street": "seam_street_o.svg", // DR.06
}

// The files the scene no longer names (replaced by the row above). Left in place: nothing is deleted.
var drRetired = []string{"back.svg", "wing_sky.svg", "wing_street.svg", "crane.svg", "front_wet.svg", "front_rain.svg", "front_props.svg", "seam_street.svg"}

func drPart(t *testing.T, set, name string) string {
	t.Helper()
	f, ok := drFiles[name]
	if !ok {
		f = name + ".svg"
	}
	return readFile(t, dnScene+"/parts/"+set+"/"+f)
}

type drStop struct{ off, alpha float64 }

func drNum(s string, def float64) float64 {
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

// drGradient returns the stops of the gradient with this id, and its element source.
func drGradient(t *testing.T, svg, id string) ([]drStop, string) {
	t.Helper()
	re := regexp.MustCompile(`<(?:radial|linear)Gradient id="` + regexp.QuoteMeta(id) + `"([^>]*)>(.*?)</(?:radial|linear)Gradient>`)
	m := re.FindStringSubmatch(svg)
	if m == nil {
		t.Fatalf("no gradient %q", id)
	}
	var out []drStop
	for _, s := range regexp.MustCompile(`<stop offset="([^"]*)" stop-color="[^"]*"(?: stop-opacity="([^"]*)")?/>`).FindAllStringSubmatch(m[2], -1) {
		out = append(out, drStop{drNum(s[1], 0), drNum(s[2], 1)})
	}
	return out, m[1]
}

func drAttr(attrs, name string) float64 {
	m := regexp.MustCompile(`\b` + name + `="([^"]*)"`).FindStringSubmatch(attrs)
	if m == nil {
		return math.NaN()
	}
	return drNum(m[1], math.NaN())
}

// drFade: the fraction of the radius at which a radial gradient reaches zero opacity, 0 when it never does.
func drFade(stops []drStop) float64 {
	for _, s := range stops {
		if s.alpha == 0 {
			return s.off
		}
	}
	return 0
}

type drGlow struct{ cx, cy, rx, ry, fade float64 }

// drGlows: every circle and ellipse that is filled by a radial gradient, with how far its paint reaches.
func drGlows(t *testing.T, svg string) []drGlow {
	t.Helper()
	var out []drGlow
	re := regexp.MustCompile(`<(circle|ellipse) ([^>]*?)fill="url\(#([^)]+)\)"`)
	for _, m := range re.FindAllStringSubmatch(svg, -1) {
		if !strings.Contains(svg, `<radialGradient id="`+m[3]+`"`) {
			continue
		}
		stops, _ := drGradient(t, svg, m[3])
		g := drGlow{cx: drAttr(m[2], "cx"), cy: drAttr(m[2], "cy"), fade: drFade(stops)}
		if m[1] == "circle" {
			g.rx = drAttr(m[2], "r")
			g.ry = g.rx
		} else {
			g.rx, g.ry = drAttr(m[2], "rx"), drAttr(m[2], "ry")
		}
		out = append(out, g)
	}
	return out
}

// F1: nothing that glows is cut by the edge of the backdrop. Its paint ends at least 40 px inside.
func TestDR02NoGlowReachesTheBackdropEdge(t *testing.T) {
	for _, set := range []string{"day", "night"} {
		for _, name := range []string{"back", "back_glow"} {
			svg := drPart(t, set, name)
			for _, g := range drGlows(t, svg) {
				if g.fade == 0 {
					t.Errorf("%s %s: a glow at %.0f,%.0f never fades to zero", set, name, g.cx, g.cy)
					continue
				}
				if l, r := g.cx-g.rx*g.fade, g.cx+g.rx*g.fade; l < 40 || r > 1320 {
					t.Errorf("%s %s: a glow at %.0f,%.0f reaches x %.0f to %.0f, want 40 to 1320", set, name, g.cx, g.cy, l, r)
				}
			}
		}
	}
	// The day rays end at opacity zero on the right, the cast shadow of the building fades before the edge.
	day := drPart(t, "day", "back")
	if strings.Contains(day, `fill="#1c1030" opacity=".35"`) {
		t.Error("day back: the shadow polygon is still a solid fill with a hard edge at x 1360")
	}
	if !strings.Contains(day, `fill="url(#a-shade)"`) {
		t.Error("day back: the shadow does not use the fading gradient a-shade")
	}
	stops, attrs := drGradient(t, day, "a-shade")
	if len(stops) < 2 || stops[len(stops)-1].alpha != 0 || drAttr(attrs, "x2") > 1360 {
		t.Errorf("a-shade: stops %v attrs %q, want the last stop at opacity 0 and x2 at most 1360", stops, attrs)
	}
}

// drSkyline walks the path of the skyline (M0 600 V.. h.. v.. H.. V600 z) and returns its height at x 0 and at x 1360.
func drSkyline(t *testing.T, svg string) (string, float64, float64) {
	t.Helper()
	m := regexp.MustCompile(`<path d="(M0 600 V[^"]*)" fill="(#[0-9a-fA-F]{6})"`).FindStringSubmatch(svg)
	if m == nil {
		t.Fatal("no skyline path (M0 600 V...)")
	}
	var x, y float64
	left, right := math.NaN(), math.NaN()
	toks := regexp.MustCompile(`[MVHhvz]|-?[0-9.]+`).FindAllString(m[1], -1)
	for i := 0; i < len(toks); i++ {
		c := toks[i]
		if c == "z" {
			break
		}
		n := func() float64 { i++; return drNum(toks[i], 0) }
		switch c {
		case "M":
			x, y = n(), n()
		case "V":
			y = n()
			if math.IsNaN(left) {
				left = y
			}
		case "v":
			y += n()
		case "H":
			x = n()
		case "h":
			x += n()
		}
		if x == 1360 && math.IsNaN(right) {
			right = y
		}
	}
	return m[2], left, right
}

// F1: the skyline of the backdrop meets the wing. It stands at one height on both edges, and the wing
// carries a band of the same colour from that height down to the street.
func TestDR02SkylineMeetsTheWing(t *testing.T) {
	for _, set := range []string{"day", "night"} {
		col, left, right := drSkyline(t, drPart(t, set, "back"))
		if left != right {
			t.Errorf("%s: the skyline is %.0f high at x 0 and %.0f at x 1360; one wing serves both sides", set, left, right)
		}
		wing := drPart(t, set, "wing_sky")
		re := regexp.MustCompile(`<rect y="([0-9.]+)" width="320" height="([0-9.]+)" fill="(#[0-9a-fA-F]{6})"/>`)
		ok := false
		for _, m := range re.FindAllStringSubmatch(wing, -1) {
			y, h := drNum(m[1], 0), drNum(m[2], 0)
			if y == left && y+h == 600 && strings.EqualFold(m[3], col) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%s wing_sky: no band of %s from y %.0f to 600 across the wing", set, col, left)
		}
	}
}

// F1: the sky of a wing is the sky of the backdrop in the same user space (same stops, same span).
func TestDR02WingSkyIsTheSkyOfTheBackdrop(t *testing.T) {
	cases := []struct {
		set, back, wing string
		y1, y2          float64
	}{{"day", "a-sky", "a-sky-w", 0, 700}, {"night", "c-sky", "c-sky-w", 40, 660}}
	for _, c := range cases {
		bs, _ := drGradient(t, drPart(t, c.set, "back"), c.back)
		ws, attrs := drGradient(t, drPart(t, c.set, "wing_sky"), c.wing)
		if len(bs) == 0 || len(bs) != len(ws) {
			t.Fatalf("%s: stops %v against %v", c.set, bs, ws)
		}
		for i := range bs {
			if bs[i] != ws[i] {
				t.Errorf("%s: stop %d is %v in the backdrop and %v in the wing", c.set, i, bs[i], ws[i])
			}
		}
		if drAttr(attrs, "y1") != c.y1 || drAttr(attrs, "y2") != c.y2 {
			t.Errorf("%s: the wing sky spans %v to %v, want %v to %v", c.set, drAttr(attrs, "y1"), drAttr(attrs, "y2"), c.y1, c.y2)
		}
	}
}

// F1: at night the vignette darkens the edge of the backdrop, so the wing carries the same darkness.
func drVignetteAlpha(y float64) float64 {
	dx := 0.5 / 0.75
	dy := (y - 350) / 620 / 0.75
	a := 0.85 * (math.Sqrt(dx*dx+dy*dy) - 0.55) / 0.45
	return math.Max(0, math.Min(0.85, a))
}

func TestDR02NightWingCarriesTheVignetteOfTheEdge(t *testing.T) {
	for _, name := range []string{"wing_sky", "wing_street"} {
		svg := drPart(t, "night", name)
		if !strings.Contains(svg, `fill="url(#w-vig)"`) {
			t.Errorf("night %s: no overlay with the gradient w-vig", name)
			continue
		}
		stops, attrs := drGradient(t, svg, "w-vig")
		if drAttr(attrs, "y1") != 40 || drAttr(attrs, "y2") != 660 || len(stops) < 5 {
			t.Errorf("night %s: w-vig spans %v to %v with %d stops, want 40 to 660 and 5 or more", name, drAttr(attrs, "y1"), drAttr(attrs, "y2"), len(stops))
		}
		for _, s := range stops {
			if want := drVignetteAlpha(40 + 620*s.off); math.Abs(s.alpha-want) > 0.02 {
				t.Errorf("night %s: at offset %.2f the overlay is %.3f, the vignette at the edge is %.3f", name, s.off, s.alpha, want)
			}
		}
	}
	// The rain ellipses do not touch the edge either.
	for _, m := range regexp.MustCompile(`<ellipse cx="([0-9.]+)" cy="[0-9.]+" rx="([0-9.]+)"`).FindAllStringSubmatch(drPart(t, "night", "front_rain"), -1) {
		cx, rx := drNum(m[1], 0), drNum(m[2], 0)
		if cx-rx < 20 || cx+rx > 1340 {
			t.Errorf("night front_rain: an ellipse reaches x %.0f to %.0f", cx-rx, cx+rx)
		}
	}
}

// F2: the night backlight is a part of its own, drawn after the backdrop and under the crane and the
// floors. About 600 wide at full strength, fading to nothing before the stage edge (F1).
func TestDR02NightBacklightPart(t *testing.T) {
	st := dnLoadStage(t)
	p, ok := st.Parts["back_glow"]
	if !ok || p.File != "back_glow.svg" || p.Mask {
		t.Fatalf("stage.json part back_glow: %+v", p)
	}
	var layers struct {
		Layers []struct {
			Part string `json:"part"`
			Set  string `json:"set"`
		} `json:"layers"`
	}
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &layers); err != nil {
		t.Fatal(err)
	}
	at := map[string]int{}
	for i, l := range layers.Layers {
		at[l.Part] = i
		if l.Part == "back_glow" && l.Set != "night" {
			t.Errorf("layer back_glow has set %q, want night", l.Set)
		}
	}
	if g, ok := at["back_glow"]; !ok || g != at["back"]+1 || g > at["crane"] {
		t.Errorf("layer order %v: back_glow must follow back and come before the crane", at)
	}
	night := drPart(t, "night", "back_glow")
	gl := drGlows(t, night)
	if len(gl) != 1 {
		t.Fatalf("night back_glow holds %d glows, want 1", len(gl))
	}
	g := gl[0]
	stops, _ := drGradient(t, night, regexp.MustCompile(`fill="url\(#([^)]+)\)"`).FindStringSubmatch(night)[1])
	strong := 0.0
	for _, s := range stops {
		if s.alpha >= 0.30 && s.off*g.rx > strong {
			strong = s.off * g.rx
		}
	}
	if 2*strong < 600 {
		t.Errorf("the glow is at 0.30 or more over %.0f px, want 600", 2*strong)
	}
	if g.cy < 380 || g.cy > 560 || g.cx != 780 {
		t.Errorf("glow centre %.0f,%.0f, want x 780 and y low behind the building (380 to 560)", g.cx, g.cy)
	}
	if l, r := g.cx-g.rx*g.fade, g.cx+g.rx*g.fade; l < 40 || r > 1320 {
		t.Errorf("the glow reaches x %.0f to %.0f", l, r)
	}
	if strings.Contains(drPart(t, "day", "back_glow"), "<circle") {
		t.Error("day back_glow draws a glow; the day set has none")
	}
}

// F2: the glow cannot reach the crane, so its mast and jib carry a thin amber rim at night, as the beams do.
func TestDR02NightCraneHasTheRim(t *testing.T) {
	rim := regexp.MustCompile(`stroke="#ffb066" stroke-width="1\.4"`)
	if n := len(rim.FindAllString(drPart(t, "night", "crane"), -1)); n != 2 {
		t.Errorf("night crane: %d rim lines, want 2 (mast edge, jib top)", n)
	}
	if rim.MatchString(drPart(t, "day", "crane")) {
		t.Error("day crane has a rim line")
	}
}

// F3: the wet ground has no hard block. One rect (the ground), and the reflections are ellipses whose
// paint fades to zero on every side.
func TestDR02WetGroundHasNoHardBlock(t *testing.T) {
	svg := drPart(t, "night", "front_wet")
	if n := strings.Count(svg, "<rect"); n != 1 {
		t.Errorf("front_wet draws %d rects, want only the ground", n)
	}
	if !strings.Contains(svg, `<rect y="600" width="1360" height="60" fill="#030a0f"/>`) {
		t.Error("front_wet lost its ground rect")
	}
	gl := drGlows(t, svg)
	if len(gl) < 4 {
		t.Fatalf("front_wet draws %d reflections, want 3 brown and 1 red", len(gl))
	}
	for _, g := range gl {
		if g.fade != 1 {
			t.Errorf("a reflection at %.0f fades to zero at %.2f of its radius, want the full radius", g.cx, g.fade)
		}
		if g.cy != 600 {
			t.Errorf("a reflection hangs from y %.0f, want the street edge 600", g.cy)
		}
	}
}

// Q4: the scene names the new files, and the part table and the disk agree. The retired files stay.
func TestDR02ManifestNamesTheNewFiles(t *testing.T) {
	st := dnLoadStage(t)
	for name, file := range drFiles {
		if st.Parts[name].File != file {
			t.Errorf("part %q: file %q, want %q", name, st.Parts[name].File, file)
		}
		for _, set := range []string{"day", "night"} {
			if _, err := os.Stat(filepath.FromSlash(dnScene + "/parts/" + set + "/" + file)); err != nil {
				t.Errorf("parts/%s/%s: %v", set, file, err)
			}
		}
	}
	for _, f := range drRetired {
		for _, p := range st.Parts {
			if p.File == f {
				t.Errorf("stage.json still names the retired file %s", f)
			}
		}
	}
}
