package station

// Run DN, turn DN.11 (plan C:\ZND\10_holding\04_assets\2026-12-07_dn_orbit_plan.md, sections 4 to 6,
// tests T1 to T6): the parts and the files of the scene "orbital-yard". No JavaScript runs: the scene
// files are read as data.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const orbScene = "../../scenes/orbital-yard"

// The 30 parts (the 29 of the plan, section 4, and the link of run DR), with the size of their view box.
// Run DR changed the box of the modules (124 high) and of the astronaut parts (116 by 62, scaled 1.25).
var orbParts = map[string][2]int{
	"back": {1360, 700}, "wing_space": {320, 700}, "mast": {276, 512}, "shuttle": {236, 120},
	"module": {532, 124}, "module_empty": {520, 124}, "link": {180, 22}, "pod": {154, 128},
	"fig_tablet": {116, 62}, "fig_torch_a": {116, 62}, "fig_torch_b": {116, 62}, "fig_flag": {116, 62},
	"fig_done": {116, 62}, "fig_drink": {116, 62}, "fig_empty": {116, 62},
	"mask_band": {116, 62}, "mask_chest": {116, 62}, "mask_flag": {116, 62}, "mask_tick": {116, 62},
	"glow_pool": {116, 62}, "mask_glow_needs": {116, 62}, "glow_torch_a": {116, 62}, "glow_torch_b": {116, 62},
	"beacon_off": {40, 40}, "beacon_on": {40, 40}, "mask_beacon_glow": {300, 240}, "mask_beacon_bulb": {40, 40},
	"meter": {196, 96}, "nofar_a": {240, 80}, "nofar_b": {240, 80},
}

var orbMasks = []string{"mask_band", "mask_chest", "mask_flag", "mask_tick", "mask_glow_needs", "mask_beacon_glow", "mask_beacon_bulb"}

type orbStage struct {
	Schema int                        `json:"schema"`
	Kind   string                     `json:"kind"`
	Name   string                     `json:"name"`
	Title  string                     `json:"title"`
	Design map[string]int             `json:"design"`
	Sets   map[string]string          `json:"sets"`
	Light  map[string]string          `json:"light"`
	Style  map[string]json.RawMessage `json:"style"`
	Layers []struct {
		Part string `json:"part"`
	} `json:"layers"`
	Parts map[string]struct {
		File string `json:"file"`
		W    int    `json:"w"`
		H    int    `json:"h"`
		Mask bool   `json:"mask"`
	} `json:"parts"`
	Tints []struct {
		Part string `json:"part"`
		Tint string `json:"tint"`
	} `json:"tints"`
	Units map[string]json.RawMessage `json:"units"`
	Slots map[string]json.RawMessage `json:"slots"`
	Figs  map[string]json.RawMessage `json:"figures"`
	Demo  map[string]json.RawMessage `json:"demo"`
}

func orbLoad(t *testing.T) orbStage {
	t.Helper()
	var st orbStage
	if err := json.Unmarshal([]byte(readFile(t, orbScene+"/stage.json")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

func orbFiles(t *testing.T) []string {
	t.Helper()
	ents, err := os.ReadDir(filepath.FromSlash(orbScene + "/parts"))
	if err != nil {
		t.Fatalf("parts: %v", err)
	}
	var out []string
	retired := map[string]bool{} // files that run DR replaced (rule Q4): left on disk, named by nothing
	for name := range drOrbFiles {
		retired[name+".svg"] = true
	}
	for _, e := range ents {
		if !retired[e.Name()] {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// T1: every part named in stage.json exists under parts, no other file is there, its view box and its file
// size equal w and h of stage.json, and it holds no text, font, picture, style, script, filter or link.
func TestDN11EveryPartExistsWithItsBox(t *testing.T) {
	st := orbLoad(t)
	if len(st.Parts) != len(orbParts) {
		t.Errorf("stage.json names %d parts, the plan has %d", len(st.Parts), len(orbParts))
	}
	ns := regexp.MustCompile(`xmlns="http://www\.w3\.org/2000/svg"`)
	vb := regexp.MustCompile(`<svg [^>]*viewBox="(-?[0-9.]+) (-?[0-9.]+) ([0-9.]+) ([0-9.]+)"[^>]*width="([0-9.]+)" height="([0-9.]+)"`)
	var want []string
	for name, size := range orbParts {
		p, ok := st.Parts[name]
		if !ok {
			t.Errorf("stage.json lacks the part %q", name)
			continue
		}
		if p.File != "parts/"+orbFile(name) || p.W != size[0] || p.H != size[1] {
			t.Errorf("part %q: %+v, want parts/%s %dx%d", name, p, orbFile(name), size[0], size[1])
		}
		want = append(want, orbFile(name))
		src := orbPart(t, name)
		m := vb.FindStringSubmatch(src)
		if m == nil {
			t.Errorf("parts/%s.svg has no view box with a width and a height", name)
		} else {
			vw, _ := strconv.Atoi(m[3])
			vh, _ := strconv.Atoi(m[4])
			fw, _ := strconv.Atoi(m[5])
			fh, _ := strconv.Atoi(m[6])
			if vw != size[0] || vh != size[1] || fw != size[0] || fh != size[1] {
				t.Errorf("parts/%s.svg: view box %dx%d, size %dx%d, want %dx%d", name, vw, vh, fw, fh, size[0], size[1])
			}
		}
		src = ns.ReplaceAllString(src, "")
		for _, ban := range []string{"<text", "<tspan", "font", "http", "@import", "<image", "<style", "<script", "href", "<filter", "filter="} {
			if strings.Contains(src, ban) {
				t.Errorf("parts/%s.svg holds %q", name, ban)
			}
		}
	}
	sort.Strings(want)
	if got := orbFiles(t); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("parts holds %v, want %v", got, want)
	}
	if strings.Contains(readFile(t, orbScene+"/preview.svg"), "<text") {
		t.Error("preview.svg holds a text element")
	}
	// every part the stage uses is a named part
	for _, l := range st.Layers {
		if _, ok := st.Parts[l.Part]; !ok {
			t.Errorf("layer part %q is not in parts", l.Part)
		}
	}
	for _, tt := range st.Tints {
		if _, ok := st.Parts[tt.Part]; !ok {
			t.Errorf("tint part %q is not in parts", tt.Part)
		}
	}
	used := regexp.MustCompile(`"(?:part|hat)":\s*"([a-z_]+)"|"(?:frames|masks)":\s*\[(\s*"[a-z_]+"(?:\s*,\s*"[a-z_]+")*\s*)\]`)
	for _, m := range used.FindAllStringSubmatch(readFile(t, orbScene+"/stage.json"), -1) {
		var names []string
		if m[1] != "" {
			names = append(names, m[1])
		}
		for _, q := range regexp.MustCompile(`"([a-z_]+)"`).FindAllStringSubmatch(m[2], -1) {
			names = append(names, q[1])
		}
		for _, n := range names {
			if _, ok := st.Parts[n]; !ok {
				t.Errorf("stage.json uses the part %q that is not in parts", n)
			}
		}
	}
	// the mask parts draw white only (rule N5); the engine tints them with a state token
	attr := regexp.MustCompile(`(?:fill|stroke|stop-color)="([^"]*)"`)
	for _, name := range orbMasks {
		if !st.Parts[name].Mask {
			t.Errorf("stage.json part %q lacks mask true", name)
		}
		for _, m := range attr.FindAllStringSubmatch(orbPart(t, name), -1) {
			v := strings.ToUpper(m[1])
			if v != "#FFFFFF" && v != "NONE" && !strings.HasPrefix(v, "URL(#") {
				t.Errorf("parts/%s.svg paints %q: a mask is white", name, m[1])
			}
		}
	}
	for name, p := range st.Parts {
		isMask := false
		for _, m := range orbMasks {
			isMask = isMask || m == name
		}
		if p.Mask != isMask {
			t.Errorf("part %q: mask %v, want %v", name, p.Mask, isMask)
		}
	}
}

// T2: scene.json, with the title of the run file and a credit for the script that drew the parts.
func TestDN11SceneFolder(t *testing.T) {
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
	if err := json.Unmarshal([]byte(readFile(t, orbScene+"/scene.json")), &sc); err != nil {
		t.Fatal(err)
	}
	if sc.Schema != 0 || sc.Name != "orbital-yard" || sc.Kind != "stage" || sc.Title != "Orbital yard" {
		t.Errorf("scene.json: %+v", sc)
	}
	if sc.Stage != "stage.json" || sc.Preview != "preview.svg" {
		t.Errorf("scene.json stage %q preview %q", sc.Stage, sc.Preview)
	}
	if len(sc.Credits) == 0 || !strings.Contains(sc.Credits[0].Source, "tools/station_atlas/orbit_art.py") || sc.Credits[0].Licence != "CC0" {
		t.Errorf("scene.json credits: %+v", sc.Credits)
	}
}

// T3: the stage file carries the keys stageValid names, has no sets and no light (one look, space), and
// holds the paint of its signs and texts under style.day.
func TestDN11StageKeys(t *testing.T) {
	st := orbLoad(t)
	if st.Schema != 0 || st.Kind != "stage" || st.Name != "orbital-yard" || st.Title != "Orbital yard" {
		t.Errorf("stage.json head: %d %q %q %q", st.Schema, st.Kind, st.Name, st.Title)
	}
	if st.Design["w"] != 1360 || st.Design["h"] != 700 {
		t.Errorf("design %v", st.Design)
	}
	if len(st.Sets) != 0 || len(st.Light) != 0 {
		t.Errorf("a scene with one look has no sets and no light: %v %v", st.Sets, st.Light)
	}
	if _, ok := st.Style["day"]; !ok {
		t.Error("stage.json lacks style.day")
	}
	if len(st.Layers) == 0 || len(st.Units) == 0 || len(st.Slots) == 0 || len(st.Figs) == 0 {
		t.Error("stage.json lacks layers, units, slots or figures")
	}
	if _, ok := st.Demo["artboard"]; !ok {
		t.Error("stage.json lacks demo.artboard")
	}
	// the one front key: an empty list, so the hits go last (plan O2)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(readFile(t, orbScene+"/stage.json")), &raw); err != nil {
		t.Fatal(err)
	}
	if f, ok := raw["front"]; !ok || strings.TrimSpace(string(f)) != "[]" {
		t.Errorf(`stage.json "front" must be an empty list, got %s`, string(f))
	}
}

// T4: one pose per state (rule N6): every figure part differs from every other, and helmet and chest are
// one place for every state: the band and the chest stripe are the same two mask files for each state.
func TestDN11OnePosePerStateAndOneMaskPlace(t *testing.T) {
	figs := []string{"fig_tablet", "fig_torch_a", "fig_torch_b", "fig_flag", "fig_done", "fig_drink", "fig_empty"}
	seen := map[string]string{}
	for _, f := range figs {
		src := orbPart(t, f)
		if other, dup := seen[src]; dup {
			t.Errorf("%s and %s are the same drawing", f, other)
		}
		seen[src] = f
	}
	st := orbLoad(t)
	var hat string
	if err := json.Unmarshal(st.Figs["hat"], &hat); err != nil || hat != "mask_band" {
		t.Errorf("figures.hat %q, want mask_band", hat)
	}
	for _, s := range []string{"working", "needs_you", "done", "idle"} {
		raw := string(st.Figs[s])
		if !strings.Contains(raw, `"mask_chest"`) {
			t.Errorf("figures.%s lacks the chest mask", s)
		}
	}
	if strings.Contains(string(st.Figs["empty"]), "mask_") {
		t.Error("figures.empty has a mask: an empty tether has no astronaut")
	}
	if strings.Contains(string(st.Figs["needs_you"]), "mask_tick") || strings.Contains(string(st.Figs["done"]), "mask_flag") {
		t.Error("the flag mask belongs to needs_you only and the tick mask to done only")
	}
}

// T5: the demo casts. artboard has 5 units and 5 agents, one has 1 and 1, seven has 7 units and 14 agents
// (a terminal in the state empty has no agent: the cast holds a fifteenth entry for it), and seven and one
// are the casts of building-site-v2 word for word.
func TestDN11DemoCasts(t *testing.T) {
	st := orbLoad(t)
	count := func(raw json.RawMessage) (int, int) {
		var c struct {
			Units []struct {
				Agents []struct {
					State string `json:"state"`
				} `json:"agents"`
			} `json:"units"`
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, u := range c.Units {
			for _, a := range u.Agents {
				if a.State != "empty" {
					n++
				}
			}
		}
		return len(c.Units), n
	}
	for name, want := range map[string][2]int{"artboard": {5, 5}, "one": {1, 1}, "seven": {7, 14}} {
		raw, ok := st.Demo[name]
		if !ok {
			t.Errorf("demo lacks the cast %q", name)
			continue
		}
		u, a := count(raw)
		if u != want[0] || a != want[1] {
			t.Errorf("cast %s: %d units and %d agents, want %d and %d", name, u, a, want[0], want[1])
		}
	}
	var site orbStage
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/building-site-v2/stage.json")), &site); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "seven"} {
		var a, b interface{}
		if err := json.Unmarshal(st.Demo[name], &a); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(site.Demo[name], &b); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, b) {
			t.Errorf("the cast %s differs from the cast of building-site-v2", name)
		}
	}
	// the artboard of the drawing: the dashed module is the fourth unit and HOLDING the fifth
	var ab struct {
		Units []struct {
			Name   string            `json:"name"`
			Agents []json.RawMessage `json:"agents"`
		} `json:"units"`
	}
	if err := json.Unmarshal(st.Demo["artboard"], &ab); err != nil {
		t.Fatal(err)
	}
	if len(ab.Units) == 5 && (ab.Units[3].Name != "SITEOFFICE" || len(ab.Units[3].Agents) != 0 || ab.Units[4].Name != "HOLDING") {
		t.Errorf("artboard units: %+v", ab.Units)
	}
}

// T6: the scene was not listed before the listing gate; DN.14 passed it and listed it (see
// TestDN14ListedAfterTheBuildingSite in stage_dn14_test.go).
