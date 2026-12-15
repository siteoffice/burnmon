package station

// Run B45, turn B45.2: the stage scenes cat-cafe and comic-book (spec C:\ZND\10_holding\05_docs\superpowers\specs\
// 2026-12-13-herdr-world-views-eight.md, section New tests). Per scene: every part named in stage.json exists in
// both sets, no part holds a text element, the two sets agree on every box, the art script's --check matches the
// files, the three casts leave no sign overlapping another, index.json lists the scene and the previews exist.
// No JavaScript runs: stage.json is data and the pure rules are mirrored in Go (stage_dn03_test.go).

import (
	"encoding/json"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

var wv45Scenes = []struct{ name, script, title string }{
	{"cat-cafe", "cat_cafe_art.py", "Cat cafe"},
	{"comic-book", "comic_book_art.py", "Comic book"},
	{"day-city", "day_city_art.py", "Day city"},
	{"metro", "metro_art.py", "ZND lines"},
	{"neon-hub", "neon_hub_art.py", "Neon hub"},
	{"pixel-office", "pixel_office_art.py", "Pixel office"},
	{"pixel-station", "pixel_station_art.py", "Pixel station"},
	{"warm-office", "warm_office_art.py", "Warm office"},
}

func wv45Load(t *testing.T, name string) dn3Stage {
	t.Helper()
	var st dn3Stage
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/"+name+"/stage.json")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

var wv45ViewBox = regexp.MustCompile(`^<svg [^>]*viewBox="([^"]+)" width="(\d+)" height="(\d+)"`)

// Every part named anywhere in stage.json is a part, both sets hold its file, and the two files have one box.
func TestWV45PartsInBothSetsWithOneBox(t *testing.T) {
	for _, sc := range wv45Scenes {
		raw := readFile(t, "../../scenes/"+sc.name+"/stage.json")
		var doc map[string]any
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			t.Fatal(err)
		}
		st := wv45Load(t, sc.name)
		if st.Sets["day"] != "parts/day" || st.Sets["night"] != "parts/night" || st.Light.By != "night" {
			t.Errorf("%s: sets %v, light %v", sc.name, st.Sets, st.Light)
		}
		// every "part" value of the file is a key of parts
		var walk func(v any)
		walk = func(v any) {
			switch x := v.(type) {
			case map[string]any:
				if p, ok := x["part"].(string); ok {
					if _, ok := st.Parts[p]; !ok {
						t.Errorf("%s: a key part names %q, which is not in parts", sc.name, p)
					}
				}
				for k, e := range x {
					if k == "parts" {
						continue
					}
					// a list of part names: the frames of a figure and its masks
					if list, ok := e.([]any); ok && (k == "frames" || k == "masks") {
						for _, n := range list {
							if name, ok := n.(string); ok {
								if _, ok := st.Parts[name]; !ok {
									t.Errorf("%s: %s names %q, which is not in parts", sc.name, k, name)
								}
							}
						}
					}
					walk(e)
				}
			case []any:
				for _, e := range x {
					walk(e)
				}
			}
		}
		walk(doc)
		for name, rawPart := range st.Parts {
			var p struct {
				File string
				W, H int
			}
			if err := json.Unmarshal(rawPart, &p); err != nil {
				t.Fatal(err)
			}
			boxes := map[string]string{}
			for set, dir := range st.Sets {
				f := "../../scenes/" + sc.name + "/" + dir + "/" + p.File
				b, err := os.ReadFile(filepath.FromSlash(f))
				if err != nil {
					t.Errorf("%s: set %s: part %s: %v", sc.name, set, name, err)
					continue
				}
				m := wv45ViewBox.FindStringSubmatch(string(b))
				if m == nil {
					t.Errorf("%s/%s/%s: no viewBox, width and height", sc.name, set, p.File)
					continue
				}
				boxes[set] = m[1]
				if m[2] != strconv.Itoa(p.W) || m[3] != strconv.Itoa(p.H) {
					t.Errorf("%s/%s/%s: file is %sx%s, stage.json says %dx%d", sc.name, set, p.File, m[2], m[3], p.W, p.H)
				}
			}
			if boxes["day"] != boxes["night"] {
				t.Errorf("%s: part %s moves between the sets: day box %q, night box %q", sc.name, name, boxes["day"], boxes["night"])
			}
		}
	}
}

// No part and no preview holds a text element; stage.json and scene.json stay ASCII.
func TestWV45NoTextElementAndAscii(t *testing.T) {
	for _, sc := range wv45Scenes {
		root := "../../scenes/" + sc.name
		var files []string
		for _, set := range []string{"day", "night"} {
			ents, err := os.ReadDir(root + "/parts/" + set)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range ents {
				files = append(files, root+"/parts/"+set+"/"+e.Name())
			}
		}
		files = append(files, root+"/preview.svg", root+"/stage.json", root+"/scene.json")
		for _, f := range files {
			b, err := os.ReadFile(filepath.FromSlash(f))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), "<text") {
				t.Errorf("%s holds a text element", f)
			}
			for i, c := range b {
				if c > 127 {
					t.Errorf("%s has a non-ASCII byte at %d", f, i)
					break
				}
			}
		}
	}
}

// The art script's --check matches the files on disk (a hand edit of a part fails here).
func TestWV45ArtScriptCheck(t *testing.T) {
	py, err := exec.LookPath("python")
	if err != nil {
		if py, err = exec.LookPath("python3"); err != nil {
			t.Skip("python is not installed")
		}
	}
	for _, sc := range wv45Scenes {
		script, _ := filepath.Abs("../../../tools/station_atlas/" + sc.script)
		out, err := testexec.Command(py, "-B", script, "--check").CombinedOutput()
		if err != nil {
			t.Errorf("%s --check: %v\n%s", sc.script, err, out)
		}
	}
}

// index.json lists the scene after the four that came first, scene.json names the card, the previews exist.
func TestWV45ListedAndPreviews(t *testing.T) {
	var idx struct {
		Scenes []string `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../scenes/index.json")), &idx); err != nil {
		t.Fatal(err)
	}
	pos := map[string]int{}
	for i, n := range idx.Scenes {
		pos[n] = i
	}
	if pos["cat-cafe"] < 4 || pos["comic-book"] != pos["cat-cafe"]+1 || pos["day-city"] != pos["cat-cafe"]+2 || pos["metro"] != pos["cat-cafe"]+3 ||
		pos["neon-hub"] != pos["cat-cafe"]+4 || pos["pixel-office"] != pos["cat-cafe"]+5 ||
		pos["pixel-station"] != pos["cat-cafe"]+6 || pos["warm-office"] != pos["cat-cafe"]+7 {
		t.Errorf("index.json = %v: want cat-cafe, comic-book, day-city, metro, neon-hub, pixel-office, pixel-station and warm-office after the first four, in that order", idx.Scenes)
	}
	for _, sc := range wv45Scenes {
		if _, ok := pos[sc.name]; !ok {
			t.Errorf("index.json does not list %s", sc.name)
		}
		var meta struct {
			Schema  int
			Name    string
			Kind    string
			Title   string
			Blurb   string
			Preview string
			Stage   string
			Credits []struct{ Source, Licence string }
		}
		if err := json.Unmarshal([]byte(readFile(t, "../../scenes/"+sc.name+"/scene.json")), &meta); err != nil {
			t.Fatal(err)
		}
		if meta.Schema != 0 || meta.Kind != "stage" || meta.Name != sc.name || meta.Title != sc.title || meta.Stage != "stage.json" {
			t.Errorf("%s: scene.json = %+v", sc.name, meta)
		}
		if len(meta.Blurb) == 0 || len(meta.Blurb) > 70 {
			t.Errorf("%s: blurb is %d characters, want 1 to 70", sc.name, len(meta.Blurb))
		}
		if len(meta.Credits) != 1 || meta.Credits[0].Licence != "CC0" || meta.Credits[0].Source != "drawn for ZND by tools/station_atlas/"+sc.script {
			t.Errorf("%s: credits = %+v", sc.name, meta.Credits)
		}
		if _, err := os.Stat("../../scenes/" + sc.name + "/preview.svg"); err != nil {
			t.Errorf("%s: %v", sc.name, err)
		}
		f, err := os.Open("../../scenes/" + sc.name + "/preview.png")
		if err != nil {
			t.Errorf("%s: %v", sc.name, err)
			continue
		}
		cfg, err := png.DecodeConfig(f)
		f.Close()
		if err != nil || cfg.Width*9 != cfg.Height*16 {
			t.Errorf("%s: preview.png is %dx%d (%v), want 16:9", sc.name, cfg.Width, cfg.Height, err)
		}
	}
}

// The three casts, day and night: every sign sits inside its floor, is centred on its place and meets no
// other sign; a hut sign stays clear of its figure; with seven agents nothing overlaps (box test of DN.03).
func TestWV45CastsLeaveNoSignOverlapping(t *testing.T) {
	for _, sc := range wv45Scenes {
		S := wv45Load(t, sc.name)
		if S.Sign.Mode != "hang" || S.Sign.Dy != 2 || S.Sign.H != 22 || S.Sign.MaxW != 118 || S.Sign.Cut != 14 {
			t.Fatalf("%s: sign = %+v", sc.name, S.Sign)
		}
		for _, cast := range []string{"artboard", "one", "seven"} {
			if _, ok := S.Demo[cast]; !ok {
				t.Fatalf("%s: demo lacks the cast %q", sc.name, cast)
			}
			for _, light := range []string{"day", "night"} {
				P := S.Style[light].Sign
				floors, huts := dn3Build(S, cast)
				if len(floors) == 0 {
					t.Fatalf("%s cast %s: no floors", sc.name, cast)
				}
				for _, f := range floors {
					top := f.base - S.Units.Step
					var prev *dn3Sign
					for _, a := range f.shown {
						cx := S.Units.Origin.X + S.Units.Module.Dx + S.Slots.List[a.place].Dx + S.Slots.W/2
						b := dn3SignBox(S, P, a.text, cx, top)
						who := sc.name + "/" + cast + "/" + light + "/" + f.name
						if b.y < top || b.y+b.h > top+26 {
							t.Errorf("%s: sign %q spans %.1f to %.1f, want inside floor top %.0f to +26", who, b.txt, b.y, b.y+b.h, top)
						}
						if prev != nil && b.x < prev.x+prev.w {
							t.Errorf("%s: sign %q meets the sign before it", who, b.txt)
						}
						cp := b
						prev = &cp
					}
				}
				for _, h := range huts {
					if h.agent == nil {
						continue
					}
					sp := S.Units.More.Spots[h.spot]
					b := dn3SignBox(S, P, h.agent.text, sp.X+S.Units.More.Slot.Dx, S.Sign.Hut.Y-S.Sign.Dy)
					if b.y+b.h > S.Units.More.Slot.FootY-84 {
						t.Errorf("%s/%s/%s: hut sign %q reaches %.0f, into the figure", sc.name, cast, light, b.txt, b.y+b.h)
					}
				}
			}
		}
	}
}

// The part set of the shared frame: floors by place, roof, chip, unit label and the slots are the ones of the
// building site, so a unit, a label and a sign stand where the engine and the other tests expect them.
func TestWV45SharedFrame(t *testing.T) {
	for _, sc := range wv45Scenes {
		S := wv45Load(t, sc.name)
		if S.Units.Origin.X != 498 || S.Units.Origin.Y != 600 || S.Units.Step != 124 || S.Units.Max != 4 {
			t.Errorf("%s: units = %+v", sc.name, S.Units)
		}
		if S.Units.Label.On != "beam" || S.Units.Label.X != 530 || S.Units.Label.Dy != -18 || S.Units.Label.H != 18 {
			t.Errorf("%s: units.label = %+v", sc.name, S.Units.Label)
		}
		if S.Units.Chip.X != 1000 || S.Units.Chip.Dy != -62 || S.Units.Chip.Words != "+{n}" {
			t.Errorf("%s: units.chip = %+v", sc.name, S.Units.Chip)
		}
		if S.Slots.Count != 4 || S.Slots.W != 120 || len(S.Slots.List) != 4 || S.Slots.List[0].Dx != 32 || S.Slots.List[3].Dx != 392 {
			t.Errorf("%s: slots = %+v", sc.name, S.Slots)
		}
		if len(S.Units.More.Spots) != 3 {
			t.Errorf("%s: %d hut spots, want 3", sc.name, len(S.Units.More.Spots))
		}
		// the three paints of one cast: the ground floor has its own part
		if S.Units.ModuleByIndex["0"].Part != "floor_ground" {
			t.Errorf("%s: module_by_index = %v", sc.name, S.Units.ModuleByIndex)
		}
		var raw struct {
			Nofar struct{ Lines []string }
			Texts []struct{ Source, Words, Set string }
		}
		if err := json.Unmarshal([]byte(readFile(t, "../../scenes/"+sc.name+"/stage.json")), &raw); err != nil {
			t.Fatal(err)
		}
		if len(raw.Nofar.Lines) != 5 {
			t.Errorf("%s: No.Far has %d lines, want 5", sc.name, len(raw.Nofar.Lines))
		}
		legends := map[string]bool{}
		for _, x := range raw.Texts {
			if x.Source == "legend" {
				legends[x.Set] = true
			}
		}
		if !legends["day"] || !legends["night"] {
			t.Errorf("%s: the legend is not a live text in both looks", sc.name)
		}
	}
}
