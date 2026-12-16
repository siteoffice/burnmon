package nextmove

// Run B22, turn B22.2 (part B of
// C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-08-herdr-panels-in-the-cockpit.md): the rail of
// eleven panels, a low window that scrolls the rail, the optional rail field centre for the second
// press, and the two grid numbers with the snap helper. Data and source checks only: no JavaScript
// is run (rule A-L6).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type b22Rail struct {
	ID     string `json:"id"`
	Centre string `json:"centre"`
}

func b22Entries(t *testing.T) []b22Rail {
	t.Helper()
	var r struct {
		Rail []b22Rail `json:"rail"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r.Rail
}

// No file of the Herdr app names the rail id hooks any more: the entry is Rules.
func TestB22NoHooksIdLeft(t *testing.T) {
	err := filepath.Walk(root+"/herdr-app", func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !(strings.HasSuffix(p, ".json") || strings.HasSuffix(p, ".js") || strings.HasSuffix(p, ".md")) {
			return err
		}
		if strings.Contains(p, "gpui-kit") {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		// Any quoted "hooks" or an unquoted key hooks: fails, whatever the quote or the spacing.
		for _, bad := range []string{`"hooks"`, `'hooks'`, "`hooks`", "hooks:"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s still names the rail id hooks (%s)", p, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The low window: entries keep their size and the work section scrolls inside the rail, vertical only (the fixed group stays, run B37).
func TestB22RailScrollsVertically(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  renderRail(cx) {", "\n  // renderSoon")
	for _, need := range []string{"min_h(re.min_h)", "flex_none()", "overflow_y_scrollbar()", "v_flex()"} {
		if !strings.Contains(body, need) {
			t.Errorf("renderRail lacks %q", need)
		}
	}
	for _, bad := range []string{"overflow_scroll", "overflow_x_", "overflow_hidden", "max_h("} {
		if strings.Contains(body, bad) {
			t.Errorf("renderRail holds %q: entries must keep 44 px and only the list scrolls", bad)
		}
	}
	if !strings.Contains(src, "Eleven panel entries") {
		t.Error("the renderRail comment still says nine panel entries")
	}
	// The kit keys a scroll area by its id, so the offset holds when a conditional child appears.
	if !strings.Contains(body, `.id("rail-list")`) {
		t.Error(`the scroll list of renderRail has no .id("rail-list")`)
	}
}

// The two grid numbers stay on load, so snapRows(this.grid, h) reads real numbers, not NaN.
func TestB22GridKeptOnLoad(t *testing.T) {
	src := readFile(t, "main.js")
	load := fnBody(t, src, "  async loadStatic() {", "\n  }\n")
	for _, need := range []string{"this.grid = {", "tf.grid_row", "tf.grid_gap"} {
		if !strings.Contains(load, need) {
			t.Errorf("loadStatic lacks %q", need)
		}
	}
	if !strings.Contains(src, "this.grid = {};") {
		t.Error("the constructor does not start this.grid as an empty object")
	}
}

// The field centre: only Burn sets it, and it names a child of the stack centre in the layout.
func TestB22CentreField(t *testing.T) {
	var lay map[string]any
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/layouts/groundwork.json")), &lay); err != nil {
		t.Fatal(err)
	}
	kids := map[string]bool{}
	var walk func(n any, inCentre bool)
	walk = func(n any, inCentre bool) {
		m, ok := n.(map[string]any)
		if !ok {
			return
		}
		if inCentre {
			if id, _ := m["id"].(string); id != "" {
				kids[id] = true
			}
			return
		}
		if m["id"] == "centre" {
			if cs, ok := m["children"].([]any); ok {
				for _, c := range cs {
					walk(c, true)
				}
			}
			return
		}
		if cs, ok := m["children"].([]any); ok {
			for _, c := range cs {
				walk(c, false)
			}
		}
		if c, ok := m["root"]; ok {
			walk(c, false)
		}
	}
	walk(lay, false)
	if len(kids) == 0 {
		t.Fatal("found no children of the stack centre in groundwork.json")
	}
	set := 0
	for _, e := range b22Entries(t) {
		if e.Centre == "" {
			continue
		}
		set++
		// The rail entry pass opens the centre child hub-pass (the mod folder and the view carry that name).
		want := e.ID
		if e.ID == "pass" {
			want = "hub-pass"
		}
		if (e.ID != "waits" && e.ID != "burn" && e.ID != "git" && e.ID != "rules" && e.ID != "skills" && e.ID != "machine" && e.ID != "files" && e.ID != "browser" && e.ID != "review" && e.ID != "plan" && e.ID != "pass" && e.ID != "run") || e.Centre != want {
			t.Errorf("rail %q sets centre %q: only waits (run B27), burn (run B22), git (run B5), rules (run B6), skills (run B7), machine (run B8), files (run B10), browser (run B52), review (run B11), plan (run B12), pass (run B13) and run (run B9) set it", e.ID, e.Centre)
		}
		if !kids[e.Centre] {
			t.Errorf("rail %q centre %q is not a child of the stack centre", e.ID, e.Centre)
		}
	}
	if set != 12 {
		t.Errorf("%d rail entries set centre, want 12 (waits, burn, git, rules, skills, machine, files, browser, review, plan, pass and run)", set)
	}
}

// pressRail: the second press reads the field, and the Soon panel never opens a centre view.
func TestB22PressRailSecondPress(t *testing.T) {
	src := readFile(t, "main.js")
	press := fnBody(t, src, "  pressRail(e, cx) {", "\n  }\n")
	for _, need := range []string{"e.centre", `shared("znd.panel") === e.id`} {
		if !strings.Contains(press, need) {
			t.Errorf("pressRail lacks %q", need)
		}
	}
	if strings.Contains(press, `showCentre("burn")`) || strings.Contains(press, `e.id === "burn"`) {
		t.Error("pressRail still names burn in the second-press branch")
	}
	if !strings.Contains(press, "this.showCentre(e.centre)") {
		t.Error("the second press must open this.showCentre(e.centre)")
	}
	soon := fnBody(t, src, "  renderSoon(cx) {", "\n  }\n")
	if strings.Contains(soon, "showCentre") {
		t.Error("the Soon panel must never open a centre view")
	}
}

// The two grid numbers sit once in the token file (rule 16).
func TestB22GridNumbers(t *testing.T) {
	var tok struct {
		GridRow int `json:"grid_row"`
		GridGap int `json:"grid_gap"`
	}
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/tokens/znd.json")), &tok); err != nil {
		t.Fatal(err)
	}
	if tok.GridRow != 22 || tok.GridGap != 8 {
		t.Errorf("grid_row = %d, grid_gap = %d, want 22 and 8", tok.GridRow, tok.GridGap)
	}
}

// snapRowsMirror is the Go copy of snapRows in main.js: a height rounds up to whole rows, and n rows
// are n*row + (n-1)*gap high (chosen by lane A, for the gate).
func snapRowsMirror(row, gap, h int) int {
	if h <= 0 {
		return 0
	}
	n := 1
	for n*row+(n-1)*gap < h {
		n++
	}
	return n*row + (n-1)*gap
}

func TestB22SnapRowsFixedHeights(t *testing.T) {
	cases := []struct{ in, want int }{{1, 22}, {22, 22}, {23, 52}, {52, 52}, {53, 82}, {82, 82}, {100, 112}, {0, 0}}
	for _, c := range cases {
		if got := snapRowsMirror(22, 8, c.in); got != c.want {
			t.Errorf("snap %d = %d, want %d", c.in, got, c.want)
		}
	}
	src := readFile(t, "main.js")
	fn := fnBody(t, src, "function snapRows(", "\n}\n")
	for _, need := range []string{"grid_row", "grid_gap", "Math.ceil"} {
		if !strings.Contains(fn, need) {
			t.Errorf("snapRows lacks %q", need)
		}
	}
}
