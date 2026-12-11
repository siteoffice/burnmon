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
				cases = append(cases, renderCase{View: v, State: s})
				if m == "station" && v == "floor" {
					for _, sc := range scenes(t, home) {
						cases = append(cases, renderCase{View: v, State: s, Scene: sc})
						cases = append(cases, renderCase{View: v, State: s, Scene: sc, Shared: map[string]string{"znd.scene.demo": "on {now}", "znd.station.selected": "s1/t1/p1"}})
						cases = append(cases, renderCase{View: v, State: s, Scene: sc, Shared: map[string]string{"znd.scene.demo": "on {now} artboard", "znd.scene.light": "night"}})
					}
				}
			}
		}
		cj, _ := json.Marshal(cases)
		out, err := testexec.Command(node, driver, home, m, string(cj), fixtures).CombinedOutput()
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
