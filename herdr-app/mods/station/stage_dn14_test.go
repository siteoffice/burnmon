package station

// Run DN, turn DN.14 (repair of the orbital yard after the diff DN.13, then its listing gate). No
// JavaScript runs: the part files and stage.json are read as data.

import (
	"encoding/json"
	"image/png"
	"os"
	"regexp"
	"strings"
	"testing"
)

// P6: the chest stripe of every astronaut shows the state. Nothing under the figure may paint the stripe place:
// the pack behind the torso has the same hole as the torso, so the mask under the figure shows through.
func TestDN14ChestStripeShowsTheState(t *testing.T) {
	hole := "M44 27 h8 a2 2 0 0 1 0 4 h-8 a2 2 0 0 1 0 -4 z"
	for _, p := range []string{"fig_tablet", "fig_torch_a", "fig_torch_b", "fig_flag", "fig_done", "fig_drink"} {
		src := readFile(t, orbScene+"/parts/"+p+".svg")
		if strings.Count(src, hole) < 2 {
			t.Errorf("%s: the stripe hole is in the torso only (%d), the pack behind it hides the mask", p, strings.Count(src, hole))
		}
		if strings.Contains(src, `<rect x="34" y="18" width="28" height="18"`) {
			t.Errorf("%s: the solid pack rect still paints over the chest mask", p)
		}
	}
}

// P3: the connectors that join two modules hang under the module, so the highest built module has nothing
// that sticks up into empty space. The part box starts at the hull top.
func TestDN14NubsUnderTheModule(t *testing.T) {
	var s struct {
		Units struct {
			Module struct{ Dx, Dy, W, H float64 }
		}
	}
	if err := json.Unmarshal([]byte(readFile(t, orbScene+"/stage.json")), &s); err != nil {
		t.Fatal(err)
	}
	if m := s.Units.Module; m.Dy != -100 || m.H != 110 || m.W != 532 {
		t.Errorf("units.module = %+v, want dy -100, w 532, h 110 (hull top at the box top)", m)
	}
	src := readFile(t, orbScene+"/parts/module.svg")
	if strings.Contains(src, `y="-10"`) {
		t.Error("module.svg still has a connector above the hull")
	}
	for _, x := range []string{"700", "840"} {
		if !strings.Contains(src, `<rect x="`+x+`" y="100" width="40" height="10"`) {
			t.Errorf("module.svg has no connector under the hull at x %s", x)
		}
	}
}

// P4: the long sun ray fades out, so with few modules it does not end in a hard stop in the open.
func TestDN14SunRayFades(t *testing.T) {
	src := readFile(t, orbScene+"/parts/back.svg")
	m := regexp.MustCompile(`<linearGradient id="d-ray"[^>]*>(.*?)</linearGradient>`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("back.svg has no gradient d-ray")
	}
	if !strings.Contains(m[1], `stop-opacity="0"`) {
		t.Errorf("d-ray does not fade to nothing: %s", m[1])
	}
	if !strings.Contains(src, `stroke="url(#d-ray)"`) {
		t.Error("the sun ray does not use d-ray")
	}
}

// The listing gate holds (DN.14): the picker lists "Orbital yard" right after the building site, with a 16:9
// preview.png, and the card reads Orbital yard.
func TestDN14ListedAfterTheBuildingSite(t *testing.T) {
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/index.json")), &idx); err != nil {
		t.Fatal(err)
	}
	if len(idx.Scenes) < 2 || idx.Scenes[0] != "building-site-v2" || idx.Scenes[1] != "orbital-yard" {
		t.Errorf("index.json = %v, want building-site-v2 then orbital-yard", idx.Scenes)
	}
	if !strings.Contains(readFile(t, orbScene+"/scene.json"), `"title": "Orbital yard"`) {
		t.Error("the card of orbital-yard must read Orbital yard")
	}
	f, err := os.Open(orbScene + "/preview.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if b := im.Bounds(); b.Dx()*9 != b.Dy()*16 {
		t.Errorf("preview.png is %dx%d, want 16:9", b.Dx(), b.Dy())
	}
}
