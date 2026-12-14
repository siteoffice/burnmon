package modrender

// Run B44, item (a): every Herdr mod builds every view in each of the five states without the host refusing
// it. The driver (testdata/driver.js) loads each main.js in node with a stub of the host kit that throws on
// a size or number argument that is not a finite number, and on an element added to a parent twice. This is
// the check that would have caught the Theme and World crashes of the A6r build.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

var states = []string{"empty", "loading", "partial", "error", "full"}

type renderCase struct {
	Bare   bool              `json:"bare,omitempty"`
	Live   bool              `json:"live,omitempty"`
	Scene  string            `json:"scene,omitempty"`
	Shared map[string]string `json:"shared,omitempty"`
	View   string            `json:"view"`
	State  string            `json:"state"`
}

type renderResult struct {
	Marks    int    `json:"marks"`
	Scene    string `json:"scene"`
	Elements int    `json:"elements"`
	View     string `json:"view"`
	State    string `json:"state"`
	Error    string `json:"error"`
}

func appHome(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "herdr-app"))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(p)
}

// layoutViews returns, per mod, the views the groundwork layout gives it, plus the views that only open
// through a switch (not placed in a layout block).
func layoutViews(t *testing.T, home string) map[string][]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, "layouts", "groundwork.json"))
	if err != nil {
		t.Fatal(err)
	}
	var root any
	if err := json.Unmarshal(b, &root); err != nil {
		t.Fatal(err)
	}
	set := map[string]map[string]bool{}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if c, ok := x["content"].(map[string]any); ok {
				if m, ok := c["mod"].(string); ok {
					if set[m] == nil {
						set[m] = map[string]bool{}
					}
					view := ""
					if p, ok := c["props"].(map[string]any); ok {
						view, _ = p["view"].(string)
					}
					set[m][view] = true
				}
			}
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(root)
	set["station"]["parts"] = true
	set["station"]["themes"] = true
	set["station"]["skins"] = true
	out := map[string][]string{}
	for m, vs := range set {
		for v := range vs {
			out[m] = append(out[m], v)
		}
		sort.Strings(out[m])
	}
	return out
}

func TestEveryModBuildsEveryViewInEveryState(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	home := appHome(t)
	driver, _ := filepath.Abs(filepath.Join("testdata", "driver.js"))
	fixtures, _ := filepath.Abs(filepath.Join("testdata", "fixtures.json"))
	views := layoutViews(t, home)
	mods := make([]string, 0, len(views))
	for m := range views {
		if _, err := os.Stat(filepath.Join(home, "mods", m, "main.js")); err == nil {
			mods = append(mods, m)
		}
	}
	sort.Strings(mods)
	if len(mods) < 11 {
		t.Fatalf("only %d mods found in the layout: %v", len(mods), mods)
	}
	for _, m := range mods {
		var cases []renderCase
		for _, v := range views[m] {
			for _, s := range states {
				cases = append(cases, renderCase{View: v, State: s}, renderCase{View: v, State: s, Live: true, Shared: shows(m, v, views[m])})
				if m == "station" && v == "floor" {
					for _, sc := range scenes(t, home) {
						cases = append(cases, renderCase{View: v, State: s, Scene: sc})
						cases = append(cases, renderCase{View: v, State: s, Scene: sc, Shared: map[string]string{"znd.scene.demo": "on {now}", "znd.station.selected": "s1/t1/p1"}})
						cases = append(cases, renderCase{View: v, State: s, Scene: sc, Shared: map[string]string{"znd.scene.demo": "on {now} artboard", "znd.scene.light": "night"}})
						// the three demo casts in both looks (run B45): the state is one of the five, the cast is what is drawn
						if s == states[0] {
							for _, cast := range []string{"artboard", "one", "seven"} {
								for _, light := range []string{"day", "night"} {
									cases = append(cases, renderCase{View: v, State: s, Scene: sc, Shared: map[string]string{"znd.scene.demo": "on {now} " + cast, "znd.scene.light": light}})
								}
							}
						}
					}
				}
			}
		}
		cj, _ := json.Marshal(cases)
		caseFile := filepath.Join(t.TempDir(), "cases-"+m+".json")
		if err := os.WriteFile(caseFile, cj, 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := testexec.Command(node, driver, home, m, "@"+caseFile, fixtures).CombinedOutput()
		if err != nil {
			t.Errorf("%s: node: %v\n%s", m, err, out)
			continue
		}
		seen := 0
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			var r renderResult
			if json.Unmarshal([]byte(line), &r) != nil {
				t.Errorf("%s: not a result line: %s", m, line)
				continue
			}
			seen++
			if r.Error != "" {
				t.Errorf("%s view %q scene %q state %s: %s", m, r.View, r.Scene, r.State, r.Error)
			}
		}
		if seen != len(cases) {
			t.Errorf("%s: %d of %d cases reported", m, seen, len(cases))
		}
	}
}

// scenes lists the scene folders of the app home, so the World view is built once per scene.
func scenes(t *testing.T, home string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "scenes"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

// shows names the shared keys that make a mod show the view: the full view while znd.view is its name, the
// compact panel while znd.panel is its full view's name. A live case then reads and draws the fixture rows.
func shows(mod, view string, all []string) map[string]string {
	full := ""
	for _, v := range all {
		if v != "" && v != "panel" && v != "line" {
			full = v
			break
		}
	}
	if mod == "station" || full == "" {
		return nil
	}
	if view == "panel" || view == "line" {
		return map[string]string{"znd.view": "terminals", "znd.panel": full}
	}
	return map[string]string{"znd.view": view}
}

// TestFixtureRowsReachTheViews proves that the fixture data is drawn: a word of each fixture shows in the text of
// the view after the read ran. Without this a mod that stops reading its data would still pass the render check
// on an empty view (blind check B44.3, finding F2).
func TestFixtureRowsReachTheViews(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	home := appHome(t)
	driver, _ := filepath.Abs(filepath.Join("testdata", "driver.js"))
	fixtures, _ := filepath.Abs(filepath.Join("testdata", "fixtures.json"))
	want := []struct{ mod, view, word string }{
		{"burn", "burn", "project-a"},
		{"hub-pass", "hub-pass", "Second brief headline"},
		{"machine", "machine", "139"},
		{"plan", "plan", "A planned item"},
		{"rules", "rules", "Never do the first thing."},
		{"run", "run", "First spec"},
		{"skills", "skills", "skill-one"},
		{"znd-files", "files", "out.md"},
	}
	for _, w := range want {
		cj, _ := json.Marshal([]renderCase{{View: w.view, State: "full", Live: true, Shared: map[string]string{"znd.view": w.view}}})
		cmd := testexec.Command(node, driver, home, w.mod, string(cj), fixtures)
		cmd.Env = append(os.Environ(), "MODRENDER_TEXT=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("%s: node: %v\n%s", w.mod, err, out)
			continue
		}
		if !strings.Contains(string(out), w.word) {
			t.Errorf("%s view %s: the fixture word %q is not drawn", w.mod, w.view, w.word)
		}
	}
}
