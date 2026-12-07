package stationatlas

// Run DA, turn DA.20 (plan C:\ZND\10_holding\04_assets\2026-12-07_da_stage_plan.md, section 9, tests S1
// to S3 and the manifest rules): the cutter stage_cut.py writes the parts of the scene "building-site"
// from the hub drawing Scene-Site.svg. No Python runs here. The drawing, its map and the numbering file
// the cutter wrote are read as data; the parts are read as files.

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	stageSrcDir   = "stage_src"
	stageSceneDir = "../../herdr-app/scenes/building-site"
)

// svgTopLevel lists the tags of the top-level elements after <defs>, in order. The metadata block
// (the provenance record of the drawing) and title or desc are not elements of the map.
func svgTopLevel(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	depth := 0
	var tags []string
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch e := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 2 {
				switch e.Name.Local {
				case "defs", "metadata", "title", "desc":
				default:
					tags = append(tags, e.Name.Local)
				}
			}
		case xml.EndElement:
			depth--
		}
	}
	return tags
}

// S1: the numbering of the drawing is the numbering of its map, and the numbering file the cutter
// wrote says the same. The cut list names elements by these numbers.
func TestStageNumberingMatchesTheMap(t *testing.T) {
	tags := svgTopLevel(t, filepath.Join(stageSrcDir, "Scene-Site.svg"))
	mb, err := os.ReadFile(filepath.Join(stageSrcDir, "Scene-Site.map.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mp struct {
		Elements []struct {
			I   string `json:"i"`
			Tag string `json:"tag"`
		} `json:"elements"`
	}
	if err := json.Unmarshal(mb, &mp); err != nil {
		t.Fatal(err)
	}
	top := map[int]string{}
	for _, e := range mp.Elements {
		if strings.Contains(e.I, ".") {
			continue
		}
		n, err := strconv.Atoi(e.I)
		if err != nil {
			t.Fatalf("map index %q", e.I)
		}
		top[n] = e.Tag
	}
	if len(top) != 618 || len(tags) != 618 {
		t.Fatalf("top-level elements: map %d, svg %d, want 618 each", len(top), len(tags))
	}
	for i, tag := range tags {
		if top[i+1] != tag {
			t.Fatalf("element %d: svg says %s, map says %s", i+1, tag, top[i+1])
		}
	}
	nb, err := os.ReadFile(filepath.Join(stageSrcDir, "numbering.txt"))
	if err != nil {
		t.Fatalf("run python -B stage_cut.py --check: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(nb), "\n"), "\n")
	if len(lines) != 618 {
		t.Fatalf("numbering.txt has %d lines, want 618", len(lines))
	}
	for i, l := range lines {
		if want := fmt.Sprintf("%d\t%s", i+1, tags[i]); l != want {
			t.Fatalf("numbering.txt line %d is %q, want %q", i+1, l, want)
		}
	}
}

type stagePart struct {
	File string `json:"file"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	Mask bool   `json:"mask"`
}

func readStage(t *testing.T) (map[string]any, map[string]stagePart) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(stageSceneDir, "stage.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatalf("stage.json: %v", err)
	}
	var typed struct {
		Parts map[string]stagePart `json:"parts"`
	}
	if err := json.Unmarshal(b, &typed); err != nil {
		t.Fatal(err)
	}
	return raw, typed.Parts
}

// stageRefs walks stage.json and returns every part name it uses: the value of any key "part", each
// name in "frames", the key "figure_working", and every string under "figures".
func stageRefs(v any, key string, inFigures bool, out map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			stageRefs(c, k, inFigures || k == "figures", out)
		}
	case []any:
		for _, c := range x {
			stageRefs(c, key, inFigures, out)
		}
	case string:
		if key == "part" || key == "frames" || key == "figure_working" || (inFigures && key != "tint") {
			out[x] = true
		}
	}
}

// S2: every part stage.json names is in its parts table and on disk, every file in parts\ is in the
// table, every part uses the view box "0 0 w h" of its entry, and nothing in the table goes unused.
func TestStageManifestMatchesTheFiles(t *testing.T) {
	raw, parts := readStage(t)
	if raw["schema"] != float64(0) || raw["kind"] != "stage" || raw["name"] != "building-site" {
		t.Fatalf("stage.json head: schema %v kind %v name %v", raw["schema"], raw["kind"], raw["name"])
	}
	design, _ := raw["design"].(map[string]any)
	if design["w"] != float64(1360) || design["h"] != float64(700) {
		t.Fatalf("design is %v, want 1360 by 700", design)
	}
	// The plan text says 37; its own tables list 36 (15 layers, 5 unit parts, 10 figures, 6 signal,
	// meter and No.Far parts).
	if len(parts) != 36 {
		t.Errorf("the parts table has %d entries, the plan tables list 36", len(parts))
	}
	refs := map[string]bool{}
	stageRefs(raw, "", false, refs)
	delete(refs, "stage")
	for name := range refs {
		if _, ok := parts[name]; !ok {
			t.Errorf("stage.json names the part %q, which is not in the parts table", name)
		}
	}
	for name := range parts {
		if !refs[name] {
			t.Errorf("the part %q is in the table and stage.json never uses it", name)
		}
	}
	vb := regexp.MustCompile(`viewBox="0 0 ([0-9.]+) ([0-9.]+)"`)
	named := map[string]bool{}
	for name, p := range parts {
		if p.File != "parts/"+name+".svg" {
			t.Errorf("%s: file is %q", name, p.File)
		}
		named[filepath.Base(p.File)] = true
		b, err := os.ReadFile(filepath.Join(stageSceneDir, filepath.FromSlash(p.File)))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		m := vb.FindSubmatch(b)
		if m == nil {
			t.Errorf("%s: no viewBox \"0 0 w h\"", name)
			continue
		}
		w, _ := strconv.ParseFloat(string(m[1]), 64)
		h, _ := strconv.ParseFloat(string(m[2]), 64)
		if int(w) != p.W || int(h) != p.H || p.W <= 0 || p.H <= 0 {
			t.Errorf("%s: view box %vx%v, table %dx%d", name, w, h, p.W, p.H)
		}
	}
	entries, err := os.ReadDir(filepath.Join(stageSceneDir, "parts"))
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		files = append(files, e.Name())
		if !named[e.Name()] {
			t.Errorf("parts\\%s is on disk and not in the table", e.Name())
		}
	}
	sort.Strings(files)
	if len(files) != len(parts) {
		t.Errorf("%d files, %d table entries", len(files), len(parts))
	}
}

// Every layer, module and figure box in stage.json is the size of its part, so the engine never
// stretches a part.
func TestStageBoxesAreTheSizeOfTheirParts(t *testing.T) {
	raw, parts := readStage(t)
	var walk func(v any, path string)
	walk = func(v any, path string) {
		switch x := v.(type) {
		case map[string]any:
			if name, ok := x["part"].(string); ok {
				p, found := parts[name]
				w, hasW := x["w"].(float64)
				h, hasH := x["h"].(float64)
				if found && hasW && hasH && (int(w) != p.W || int(h) != p.H) {
					t.Errorf("%s: part %s is %dx%d, the box says %vx%v", path, name, p.W, p.H, w, h)
				}
			}
			for k, c := range x {
				walk(c, path+"."+k)
			}
		case []any:
			for i, c := range x {
				walk(c, fmt.Sprintf("%s[%d]", path, i))
			}
		}
	}
	walk(raw, "stage")
}

// S3: no part holds a <text> element. Every label of a stage scene is live text.
func TestStagePartsHoldNoText(t *testing.T) {
	var files []string
	entries, err := os.ReadDir(filepath.Join(stageSceneDir, "parts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		files = append(files, filepath.Join(stageSceneDir, "parts", e.Name()))
	}
	files = append(files, filepath.Join(stageSceneDir, "preview.svg"))
	if len(files) < 2 {
		t.Fatal("no part files")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte("<text")) {
			t.Errorf("%s holds a <text> element", f)
		}
		for _, c := range b {
			if c > 126 {
				t.Errorf("%s holds a non-ASCII byte", f)
				break
			}
		}
	}
}

// The three demo casts of the plan (section 5): artboard has 3 working, 1 needs you and 1 idle in five
// units; one has one unit with one agent; seven has seven units, fourteen agents, 7 working, 3 needs
// you, 2 done, 2 idle, and unit A has five agents so its fourth slot reads "+2". Bubble texts fit the
// cut of 22 characters.
func TestStageDemoCastsMatchThePlan(t *testing.T) {
	raw, _ := readStage(t)
	demo, _ := raw["demo"].(map[string]any)
	count := func(cast string) (map[string]int, int, []any) {
		c, _ := demo[cast].(map[string]any)
		units, _ := c["units"].([]any)
		by := map[string]int{}
		n := 0
		for _, u := range units {
			for _, a := range u.(map[string]any)["agents"].([]any) {
				ag := a.(map[string]any)
				by[ag["state"].(string)]++
				n++
				if txt := ag["text"].(string); len(txt) > 22 || txt == "" {
					t.Errorf("%s: bubble text %q is empty or over 22 characters", cast, txt)
				}
			}
		}
		return by, n, units
	}
	by, n, units := count("artboard")
	if len(units) != 5 || n != 5 || by["working"] != 3 || by["needs_you"] != 1 || by["idle"] != 1 {
		t.Errorf("artboard: %d units, %d agents, %v", len(units), n, by)
	}
	by, n, units = count("one")
	if len(units) != 1 || n != 1 || by["working"] != 1 {
		t.Errorf("one: %d units, %d agents, %v", len(units), n, by)
	}
	by, n, units = count("seven")
	if len(units) != 7 || n != 14 || by["working"] != 7 || by["needs_you"] != 3 || by["done"] != 2 || by["idle"] != 2 {
		t.Errorf("seven: %d units, %d agents, %v", len(units), n, by)
	}
	if a, _ := units[0].(map[string]any)["agents"].([]any); len(a) != 5 {
		t.Errorf("seven: unit A has %d agents, want 5 (slot 4 reads +2)", len(a))
	}
}
