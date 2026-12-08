package station

// Run DN, turn DN.02 (plan C:\ZND\10_holding\04_assets\2026-12-07_dn_plan.md, sections 3 and 5, tests T1
// to T5): the part sets of the scene "building-site-v2" and the part resolver of the Station mod. No
// JavaScript runs: main.js and the scene files are read as source and data.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const dnScene = "../../scenes/building-site-v2"

// The 41 parts of the plan (section 3), with the size of their view box. The boxes are the union of
// both looks, so a switch of the light moves no part. Where the plan's number did not hold the drawing,
// the row says so: figures and their masks are 86 high (the hat dome reaches 82 above the feet), nofar
// is 84 high (the antenna stroke), girder is 56 high (the night girder hangs lower).
var dnParts = map[string][2]int{
	"back": {1360, 700}, "wing_sky": {320, 600}, "wing_street": {320, 100}, "crane": {640, 604},
	"cones": {62, 38}, "truck": {278, 96}, "girder_a": {136, 56}, "girder_b": {136, 56},
	"floor": {584, 128}, "floor_ground": {584, 128}, "roof": {578, 22}, "frame": {524, 110},
	"site_box": {50, 32}, "bricks": {102, 40}, "hut": {141, 124},
	"fig_work": {132, 86}, "fig_weld_a": {132, 86}, "fig_weld_b": {132, 86}, "fig_needs": {132, 86},
	"fig_done": {132, 86}, "fig_idle": {132, 86}, "fig_empty": {132, 86},
	"mask_hat": {132, 86}, "mask_flag": {132, 86}, "mask_tick": {132, 86},
	"glow_pool": {140, 140}, "mask_glow_needs": {124, 124}, "glow_weld_a": {380, 168}, "glow_weld_b": {380, 168},
	"lamp_off": {48, 144}, "lamp_on": {48, 144}, "mask_lamp_glow": {571, 260}, "mask_lamp_bulb": {48, 144},
	"meter": {180, 216}, "nofar_a": {252, 84}, "nofar_b": {252, 84},
	"front_wet": {1360, 60}, "front_rain": {1360, 620}, "front_props": {1360, 140},
	"front_vignette": {1360, 620}, "front_bars": {1360, 700},
	"back_glow": {880, 670}, // DR.02, the night backlight
	"seam_street": {9, 100}, // DR.06, fills the gap between the left street wing and the backdrop
}

// dnFile is the file of a part: its name, or the new name turn DR.02 gave it (rule Q4).
func dnFile(name string) string {
	if f, ok := drFiles[name]; ok {
		return f
	}
	return name + ".svg"
}

var dnMasks = []string{"mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"}

type dnStage struct {
	Schema int               `json:"schema"`
	Kind   string            `json:"kind"`
	Name   string            `json:"name"`
	Title  string            `json:"title"`
	Sets   map[string]string `json:"sets"`
	Parts  map[string]struct {
		File string `json:"file"`
		W    int    `json:"w"`
		H    int    `json:"h"`
		Mask bool   `json:"mask"`
	} `json:"parts"`
}

func dnLoadStage(t *testing.T) dnStage {
	t.Helper()
	var st dnStage
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/stage.json")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

func dnFiles(t *testing.T, set string) []string {
	t.Helper()
	ents, err := os.ReadDir(filepath.FromSlash(dnScene + "/parts/" + set))
	if err != nil {
		t.Fatalf("parts/%s: %v", set, err)
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}

// T1: every part named in stage.json exists in the day set and in the night set under the same file name,
// no other file is there, and the names are the 41 of the plan.
func TestDN02EveryPartExistsInBothSets(t *testing.T) {
	st := dnLoadStage(t)
	if len(st.Parts) != len(dnParts) {
		t.Errorf("stage.json names %d parts, the plan has %d", len(st.Parts), len(dnParts))
	}
	var want []string
	for name := range dnParts {
		p, ok := st.Parts[name]
		if !ok {
			t.Errorf("stage.json lacks the part %q", name)
			continue
		}
		if p.File != dnFile(name) {
			t.Errorf("part %q: file %q, want %q", name, p.File, dnFile(name))
		}
		want = append(want, dnFile(name))
	}
	// The files turn DR.02 replaced stay on disk (nothing is deleted), named by nothing.
	want = append(want, drRetired...)
	sort.Strings(want)
	for _, set := range []string{"day", "night"} {
		if got := dnFiles(t, set); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("parts/%s holds %v, want %v", set, got, want)
		}
	}
	if st.Sets["day"] != "parts/day" || st.Sets["night"] != "parts/night" {
		t.Errorf("stage.json sets: %v", st.Sets)
	}
}

// T2: no part holds a text element, a font, a picture, a style block or a link.
func TestDN02NoPartHoldsTextOrLinks(t *testing.T) {
	ns := regexp.MustCompile(`xmlns="http://www\.w3\.org/2000/svg"`)
	for _, set := range []string{"day", "night"} {
		for _, f := range dnFiles(t, set) {
			src := readFile(t, dnScene+"/parts/"+set+"/"+f)
			src = ns.ReplaceAllString(src, "")
			for _, ban := range []string{"<text", "<tspan", "font", "http", "@import", "<image", "<style", "<script", "href"} {
				if strings.Contains(src, ban) {
					t.Errorf("parts/%s/%s holds %q", set, f, ban)
				}
			}
		}
	}
}

var dnViewBox = regexp.MustCompile(`<svg [^>]*viewBox="(-?[0-9.]+) (-?[0-9.]+) ([0-9.]+) ([0-9.]+)"[^>]*width="([0-9.]+)" height="([0-9.]+)"`)

// T3: the view box of every part has the width and height of stage.json, in both sets, and the file
// width and height are the same numbers.
func TestDN02ViewBoxesEqualStageJSON(t *testing.T) {
	st := dnLoadStage(t)
	for name, size := range dnParts {
		p := st.Parts[name]
		if p.W != size[0] || p.H != size[1] {
			t.Errorf("stage.json part %q is %d by %d, the plan table says %d by %d", name, p.W, p.H, size[0], size[1])
		}
		for _, set := range []string{"day", "night"} {
			m := dnViewBox.FindStringSubmatch(readFile(t, dnScene+"/parts/"+set+"/"+dnFile(name)))
			if m == nil {
				t.Errorf("parts/%s/%s has no view box with a width and a height", set, dnFile(name))
				continue
			}
			vw, _ := strconv.Atoi(m[3])
			vh, _ := strconv.Atoi(m[4])
			fw, _ := strconv.Atoi(m[5])
			fh, _ := strconv.Atoi(m[6])
			if vw != p.W || vh != p.H || fw != p.W || fh != p.H {
				t.Errorf("parts/%s/%s.svg: view box %dx%d, size %dx%d, stage.json %dx%d", set, name, vw, vh, fw, fh, p.W, p.H)
			}
		}
	}
}

// T4: a mask part draws one colour only (white): every fill, stroke and stop colour is white, none or a
// gradient. The state token tints it in the engine (rule N5).
func TestDN02MasksAreWhite(t *testing.T) {
	st := dnLoadStage(t)
	attr := regexp.MustCompile(`(?:fill|stroke|stop-color)="([^"]*)"`)
	for _, name := range dnMasks {
		if !st.Parts[name].Mask {
			t.Errorf("stage.json part %q lacks mask true", name)
		}
		for _, set := range []string{"day", "night"} {
			src := readFile(t, dnScene+"/parts/"+set+"/"+name+".svg")
			for _, m := range attr.FindAllStringSubmatch(src, -1) {
				v := strings.ToUpper(m[1])
				if v != "#FFFFFF" && v != "NONE" && !strings.HasPrefix(v, "URL(#") {
					t.Errorf("parts/%s/%s.svg paints %q: a mask is white", set, name, m[1])
				}
			}
		}
	}
	for name, p := range st.Parts {
		isMask := false
		for _, m := range dnMasks {
			isMask = isMask || m == name
		}
		if p.Mask != isMask {
			t.Errorf("part %q: mask %v, want %v", name, p.Mask, isMask)
		}
	}
}

// T5: the part resolver. A scene with sets reads a file through the folder of the light; a scene with no
// sets keeps its own path. Every reader of a part file (picture, mask, view "parts") goes through it,
// and the view "parts" takes the prop light.
func TestDN02PartResolverInSource(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "function stagePartFile(")
	for _, need := range []string{".sets", "p.file"} {
		if !strings.Contains(body, need) {
			t.Errorf("stagePartFile lacks %q", need)
		}
	}
	for _, head := range []string{"  placeImage(", "  placeItem(", "  renderParts("} {
		if !strings.Contains(fnBody(t, src, head), "stagePartFile(") {
			t.Errorf("%s does not resolve its part file through stagePartFile", strings.TrimSpace(head))
		}
	}
	if !strings.Contains(src, "given.light") || !strings.Contains(fnBody(t, src, "  renderParts("), "this.propLight") {
		t.Error(`the view "parts" does not take the prop light`)
	}
}

// The same rule in Go, for the cases: sets and a light, sets and an unknown light (the day set), no sets.
func dnPartFile(sets map[string]string, light, file string) string {
	if len(sets) == 0 {
		return file
	}
	dir, ok := sets[light]
	if !ok {
		dir = sets["day"]
	}
	return dir + "/" + file
}

func TestDN02PartResolverCases(t *testing.T) {
	sets := map[string]string{"day": "parts/day", "night": "parts/night"}
	cases := []struct{ light, file, want string }{
		{"day", "back.svg", "parts/day/back.svg"},
		{"night", "back.svg", "parts/night/back.svg"},
		{"", "back.svg", "parts/day/back.svg"},
		{"dusk", "back.svg", "parts/day/back.svg"},
	}
	for _, c := range cases {
		if got := dnPartFile(sets, c.light, c.file); got != c.want {
			t.Errorf("light %q: %s, want %s", c.light, got, c.want)
		}
	}
	if got := dnPartFile(nil, "night", "parts/sky.svg"); got != "parts/sky.svg" {
		t.Errorf("no sets: %s", got)
	}
}

// The scene folder: a stage scene named building-site-v2 with the title of the run file, a preview, a
// credit, and not listed before the listing gate (turn DN.09). The old scene building-site is untouched
// (rule N4).
func TestDN02SceneFolder(t *testing.T) {
	var sc struct {
		Schema  int    `json:"schema"`
		Name    string `json:"name"`
		Kind    string `json:"kind"`
		Title   string `json:"title"`
		Stage   string `json:"stage"`
		Preview string `json:"preview"`
		Credits []struct {
			Source  string `json:"source"`
			Licence string `json:"licence"`
		} `json:"credits"`
	}
	if err := json.Unmarshal([]byte(readFile(t, dnScene+"/scene.json")), &sc); err != nil {
		t.Fatal(err)
	}
	if sc.Schema != 0 || sc.Name != "building-site-v2" || sc.Kind != "stage" || sc.Title != "Building site" {
		t.Errorf("scene.json: %+v", sc)
	}
	if sc.Stage != "stage.json" || sc.Preview != "preview.svg" {
		t.Errorf("scene.json stage %q preview %q", sc.Stage, sc.Preview)
	}
	if len(sc.Credits) == 0 || !strings.Contains(sc.Credits[0].Source, "site_art.py") || sc.Credits[0].Licence == "" {
		t.Errorf("scene.json credits: %+v", sc.Credits)
	}
	if strings.Contains(readFile(t, dnScene+"/preview.svg"), "<text") {
		t.Error("preview.svg holds a text element")
	}
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/index.json")), &idx); err != nil {
		t.Fatal(err)
	}
	// DN.09: the gate holds, the scene is listed (TestDN09ListedFirstAndDefault).
}
