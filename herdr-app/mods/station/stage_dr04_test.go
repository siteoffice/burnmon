package station

// Run DR, turn DR.04 (plan C:\ZND\10_holding\04_assets\2026-12-08_dr_plan.md, section 5, tests T3, T12 and
// T13): the orbital yard. F1 the wings, F4 the astronaut, F5 the connectors. No renderer runs: the part
// files are read as SVG source and stage.json as data.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The parts whose file changed in turn DR.04. Herdr keeps a loaded picture until it restarts, so a changed
// part gets a new file name (rule Q4). The old files stay on disk, named by nothing.
var drOrbFiles = map[string]string{
	"back": "back_c.svg", "wing_space": "wing_space_c.svg", "module": "module_c.svg", "module_empty": "module_empty_c.svg",
	"fig_tablet": "fig_tablet_c.svg", "fig_torch_a": "fig_torch_a_c.svg", "fig_torch_b": "fig_torch_b_c.svg",
	"fig_flag": "fig_flag_c.svg", "fig_done": "fig_done_c.svg", "fig_drink": "fig_drink_c.svg", "fig_empty": "fig_empty_c.svg",
	"mask_band": "mask_band_c.svg", "mask_chest": "mask_chest_c.svg", "mask_flag": "mask_flag_c.svg", "mask_tick": "mask_tick_c.svg",
	"mask_glow_needs": "mask_glow_needs_c.svg", "glow_pool": "glow_pool_c.svg", "glow_torch_a": "glow_torch_a_c.svg", "glow_torch_b": "glow_torch_b_c.svg",
}

// orbFile is the file name of a part of the orbital yard, orbPart its source.
func orbFile(name string) string {
	if f, ok := drOrbFiles[name]; ok {
		return f
	}
	return name + ".svg"
}

func orbPart(t *testing.T, name string) string {
	t.Helper()
	return readFile(t, orbScene+"/parts/"+orbFile(name))
}

type orbGlow struct {
	id             string
	cx, cy, rx, ry float64
	fade           float64
}

// orbGlows: every circle and ellipse filled by a radial gradient, with how far its paint reaches. The planet
// and its atmosphere are bodies, not glows: they are checked by their chord at the bottom edge.
func orbGlows(t *testing.T, svg string) []orbGlow {
	t.Helper()
	var out []orbGlow
	re := regexp.MustCompile(`<(circle|ellipse) ([^>]*?)fill="url\(#([^)]+)\)"`)
	for _, m := range re.FindAllStringSubmatch(svg, -1) {
		if !strings.Contains(svg, `<radialGradient id="`+m[3]+`"`) {
			continue
		}
		stops, _ := drGradient(t, svg, m[3])
		g := orbGlow{id: m[3], cx: drAttr(m[2], "cx"), cy: drAttr(m[2], "cy"), fade: drFade(stops)}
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

// F1: nothing that glows or is stroked is cut by a side edge of the backdrop. Its paint ends 40 px inside,
// so the plain space of the wing meets the backdrop with no seam, on the left and on the right.
func TestDR04NothingIsCutAtTheBackdropEdge(t *testing.T) {
	back := orbPart(t, "back")
	for _, g := range orbGlows(t, back) {
		if g.id == "d-planet" || g.id == "d-atm" {
			// the chord of the disc at the bottom edge (y 700) lies inside the backdrop
			half := math.Sqrt(g.rx*g.rx - (g.cy-700)*(g.cy-700))
			if g.cx-half < 40 || g.cx+half > 1320 {
				t.Errorf("%s: the disc is %.0f to %.0f wide at y 700, want 40 to 1320", g.id, g.cx-half, g.cx+half)
			}
			continue
		}
		if g.fade == 0 {
			t.Errorf("a glow at %.0f,%.0f never fades to zero", g.cx, g.cy)
			continue
		}
		if l, r := g.cx-g.rx*g.fade, g.cx+g.rx*g.fade; l < 40 || r > 1320 {
			t.Errorf("%s at %.0f,%.0f reaches x %.0f to %.0f, want 40 to 1320", g.id, g.cx, g.cy, l, r)
		}
	}
	// every stroked path (the sun rays) stays inside too
	for _, m := range regexp.MustCompile(`<path d="([MLHV][^"]*)" stroke=`).FindAllStringSubmatch(back, -1) {
		toks := regexp.MustCompile(`[MLHV]|-?[0-9.]+`).FindAllString(m[1], -1)
		cmd := ""
		n := 0
		for _, tk := range toks {
			if strings.ContainsAny(tk, "MLHV") {
				cmd, n = tk, 0
				continue
			}
			v := drNum(tk, 0)
			isX := cmd == "H" || ((cmd == "M" || cmd == "L") && n%2 == 0)
			n++
			if isX && (v < 40 || v > 1320) {
				t.Errorf("a stroked path %q reaches x %.0f, want 40 to 1320", m[1], v)
			}
		}
	}
}

// F1: the wing is the space of the backdrop: the same ground colour, no glow, no stroke.
func TestDR04WingIsTheSpaceOfTheBackdrop(t *testing.T) {
	ground := regexp.MustCompile(`<rect width="(\d+)" height="700" fill="(#[0-9a-fA-F]{6})"/>`)
	b := ground.FindStringSubmatch(orbPart(t, "back"))
	w := ground.FindStringSubmatch(orbPart(t, "wing_space"))
	if b == nil || w == nil || b[1] != "1360" || w[1] != "320" || !strings.EqualFold(b[2], w[2]) {
		t.Fatalf("ground of the backdrop %v and of the wing %v, want the same colour", b, w)
	}
	wing := orbPart(t, "wing_space")
	if len(orbGlows(t, wing)) != 0 || strings.Contains(wing, "stroke=") || strings.Contains(wing, "<radialGradient") {
		t.Error("the wing carries a glow or a stroke: it shows as a patch beside the backdrop")
	}
}

type orbGeo struct {
	Units struct {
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
		Label struct{ X, Dy, H float64 }
		Chip  struct{ X, Dy, W, H float64 }
		Link  *struct {
			Part         string
			Dx, Dy, W, H float64
		} `json:"link"`
	}
	Slots struct {
		W      float64
		FootDy float64 `json:"foot_dy"`
		List   []struct{ Dx float64 }
	}
	Figs struct {
		Box struct {
			W, H   float64
			FeetDy float64 `json:"feet_dy"`
		} `json:"box"`
	} `json:"figures"`
	Sign struct{ Dy, CordDy, H, MaxW float64 }
}

func orbGeoLoad(t *testing.T) orbGeo {
	t.Helper()
	var g orbGeo
	if err := json.Unmarshal([]byte(readFile(t, orbScene+"/stage.json")), &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func orbRectH(t *testing.T, svg, fill string) float64 {
	t.Helper()
	m := regexp.MustCompile(`<rect x="[0-9.]+" y="[0-9.]+" width="[0-9.]+" height="([0-9.]+)"[^>]*fill="` + regexp.QuoteMeta(fill) + `"`).FindStringSubmatch(svg)
	if m == nil {
		t.Fatalf("no rect with the fill %s", fill)
	}
	return drNum(m[1], 0)
}

// T12 (F4): a module is 124 high like a floor of the building site, the cabin fills it, the places stand at
// x 590, 710, 830 and 950, and the astronaut is at least 60 of 100 parts of the cabin height.
func TestDR04AstronautFillsTheCabin(t *testing.T) {
	g := orbGeoLoad(t)
	if g.Units.Step != 124 || g.Units.Module.H != 124 || g.Units.Module.Dy != -124 || g.Units.Empty.H != 124 || g.Units.Empty.Dy != -124 {
		t.Errorf("step %v, module %+v, frame %+v: want 124 everywhere", g.Units.Step, g.Units.Module, g.Units.Empty)
	}
	for i, want := range []float64{590, 710, 830, 950} {
		if cx := g.Units.Origin.X + g.Slots.List[i].Dx + g.Slots.W/2; cx != want {
			t.Errorf("place %d stands at x %.0f, want %.0f", i+1, cx, want)
		}
	}
	module := orbPart(t, "module")
	cabin := orbRectH(t, module, "url(#d-cabin)")
	ink := g.Figs.Box.FeetDy - 1 // the helmet band starts about one pixel under the top of the part
	ratio := ink / cabin
	t.Logf("cabin %.0f high, astronaut %.0f high, ratio %.2f", cabin, ink, ratio)
	if ratio < 0.6 {
		t.Errorf("the astronaut is %.0f of a cabin of %.0f (%.2f), want 0.60 or more", ink, cabin, ratio)
	}
	// the figure stands on the cabin floor and the sign hangs above its head, inside the cabin
	T := -g.Units.Step // the module top, relative to its base
	cabinTop, cabinBottom := T+8, T+8+cabin
	if feet := -g.Slots.FootDy - (g.Figs.Box.H - g.Figs.Box.FeetDy); math.Abs(feet-(cabinBottom-2)) > 0.01 {
		t.Errorf("feet at %.0f, the cabin floor is at %.0f", feet, cabinBottom)
	}
	signTop, signBottom := T+g.Sign.Dy, T+g.Sign.Dy+g.Sign.H
	figTop := -g.Slots.FootDy - g.Figs.Box.H
	if signTop < cabinTop || signBottom > figTop {
		t.Errorf("sign %.0f to %.0f, figure box top %.0f, cabin top %.0f: the sign must hang inside the cabin over the head", signTop, signBottom, figTop, cabinTop)
	}
	// the name plate lies on the hull band under the cabin
	if py := g.Units.Label.Dy; py < cabinBottom+2 || py+g.Units.Label.H > T+118 {
		t.Errorf("name plate %.0f to %.0f, the hull band is %.0f to %.0f", py, py+g.Units.Label.H, cabinBottom+2, T+118)
	}
	for _, name := range []string{"fig_tablet", "fig_flag", "mask_band", "glow_pool", "fig_empty"} {
		if want := `viewBox="0 0 116 62"`; !strings.Contains(orbPart(t, name), want) {
			t.Errorf("%s: no %s", name, want)
		}
	}
}

// T13 (F5): a connector is drawn only between two modules that both exist. The part is no longer drawn by the
// module, and the engine draws one link per seam: none with one module, three with four.
func TestDR04LinksOnlyBetweenTwoModules(t *testing.T) {
	g := orbGeoLoad(t)
	if g.Units.Link == nil || g.Units.Link.Part != "link" || g.Units.Link.W != 180 || g.Units.Link.H != 22 {
		t.Fatalf("units.link = %+v, want the part link of 180 by 22", g.Units.Link)
	}
	for _, name := range []string{"module", "module_empty"} {
		src := orbPart(t, name)
		if strings.Contains(src, `y="100" width="40"`) || strings.Contains(src, `x="700"`) && strings.Contains(src, `width="40"`) {
			t.Errorf("%s still draws a connector", name)
		}
	}
	// the seam: the lower module top equals the upper base, and the link spans it
	if l := g.Units.Link; l.Dy >= 0 || l.Dy+l.H <= 0 {
		t.Errorf("link dy %.0f, h %.0f does not span the seam at the base of the upper module", l.Dy, l.H)
	}
	src := stageSrc(t)
	build := fnBodyFn(t, src, "function stageBuild(")
	if !strings.Contains(build, "SU.link") || !strings.Contains(build, "f.i > 0") {
		t.Error("stageBuild does not draw SU.link between floor i and floor i - 1")
	}
	st, _ := dn12Load(t)
	for cast, want := range map[string]int{"one": 0, "artboard": 3, "seven": 3} {
		floors, _ := dn3Build(st, cast)
		links := 0
		for _, f := range floors {
			if f.base != st.Units.Origin.Y { // the lowest module has no module under it
				links++
			}
		}
		if links != want {
			t.Errorf("cast %s: %d modules, %d links, want %d", cast, len(floors), links, want)
		}
	}
}

// Q4: the scene names the new files, the part table and the disk agree, and the old files stay.
func TestDR04ManifestNamesTheNewFiles(t *testing.T) {
	st := orbLoad(t)
	for name, file := range drOrbFiles {
		if st.Parts[name].File != "parts/"+file {
			t.Errorf("part %q: file %q, want parts/%s", name, st.Parts[name].File, file)
		}
		if _, err := os.Stat(filepath.FromSlash(orbScene + "/parts/" + file)); err != nil {
			t.Errorf("parts/%s: %v", file, err)
		}
		old := name + ".svg"
		for _, p := range st.Parts {
			if p.File == "parts/"+old {
				t.Errorf("stage.json still names the retired file %s", old)
			}
		}
	}
	if st.Parts["link"].File != "parts/link.svg" {
		t.Errorf("part link: %+v", st.Parts["link"])
	}
}
