package rulespanel

// Run B27, turn B27.2, scope steps 1 to 4: one full-view layout in every mod (a head row, a body with a
// list left and a detail right, a foot strip across the full width), copied as one text with this drift
// test; the rail gives every built entry two levels; the list and the detail scroll inside themselves.

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// fullViewMods are the mods whose full view uses fullLayout. A mod cannot import another mod, so each holds a
// copy of the function.
var fullViewMods = []string{"next-move", "burn", "git", "znd-files", "skills", "rules", "machine", "hub-pass", "plan", "run"}

func TestFullLayoutIsTheSameInEveryMod(t *testing.T) {
	var first string
	for _, m := range fullViewMods {
		f := fnSource(t, readFile(t, "../"+m+"/main.js"), "fullLayout")
		if first == "" {
			first = f
			continue
		}
		if f != first {
			t.Errorf("fullLayout in %s differs from the one in %s", m, fullViewMods[0])
		}
	}
}

// The viewer helper drift test of B26 lists three mods; every mod that holds viewerSteps is checked here
// (finding of row R2: git, hub-pass, machine, plan, znd-files and skills held copies it never compared).
func TestViewerHelperIsTheSameInEveryModThatHoldsIt(t *testing.T) {
	var first, firstMod string
	for _, m := range []string{"rules", "znd-settings", "next-move", "git", "hub-pass", "machine", "plan", "run", "znd-files", "skills", "burn"} {
		src := readFile(t, "../"+m+"/main.js")
		if !strings.Contains(src, "function viewerSteps(") {
			continue
		}
		f := fnSource(t, src, "viewerSteps")
		if first == "" {
			first, firstMod = f, m
			continue
		}
		if f != first {
			t.Errorf("viewerSteps in %s differs from the one in %s", m, firstMod)
		}
	}
}

// fullLayoutJS runs fullLayout against recording builders, so the order of the parts and the calls that make
// them scroll are measured on the real function text.
func fullLayoutJS(t *testing.T) map[string]interface{} {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "../next-move/main.js")
	fn := fnSource(t, src, "moreBelow") + "\n" + fnSource(t, src, "fullLayout")
	js := `
function mk(kind) {
  const el = { kind: kind, calls: [], kids: [] };
  const p = new Proxy(el, { get(t, name) {
    if (name in t) return t[name];
    return (...args) => { t.calls.push([String(name), ...args]); if (name === "child") t.kids.push(args[0]); if (name === "children") t.kids.push(...args[0]); return p; };
  } });
  return p;
}
const ui = { v_flex: () => mk("v"), h_flex: () => mk("h"), div: () => mk("div"), tok: (n) => "tok:" + n };
` + fn + `
const grid = { row: 22, gap: 8 };
const full = fullLayout(ui, grid, { id: "x", head: [mk("h")], list: [mk("div")], detail: [mk("div")], foot: [], footEmpty: mk("div"), footRows: 6, listPx: 232 });
const find = (el, id) => { if (el.calls.some((c) => c[0] === "id" && c[1] === id)) return el; for (const k of el.kids) { const r = find(k, id); if (r) return r; } return null; };
const names = (el) => el.kids.map((k) => (k.calls.find((c) => c[0] === "id") || [])[1]);
const call = (el, n) => el.calls.filter((c) => c[0] === n).map((c) => c.slice(1));
const body = find(full, "x-body"), list = find(full, "x-list"), detail = find(full, "x-detail"), foot = find(full, "x-foot");
console.log(JSON.stringify({
  order: names(full),
  listScroll: call(list, "overflow_y_scrollbar").length, detailScroll: call(detail, "overflow_y_scrollbar").length,
  footH: call(foot, "h")[0], footKids: foot.kids.length, listW: call(find(full, "x-listcol"), "w")[0],
  bodyOrder: names(body), pageScroll: call(full, "overflow_scrollbar").length + call(full, "overflow_y_scrollbar").length,
  headH: call(find(full, "x-head"), "h")[0], headPx: call(find(full, "x-head"), "px")[0], headGap: call(find(full, "x-head"), "gap")[0],
  bodyPx: call(body, "px")[0], bodyGap: call(body, "gap")[0], listGap: call(list, "gap"), detailGap: call(detail, "gap")[0],
  footPx: call(foot, "px")[0], footPy: call(foot, "py"), footGap: call(foot, "gap"),
}));`
	res, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, res)
	}
	line := strings.TrimSpace(string(res))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("node output %q: %v", res, err)
	}
	return m
}

func TestFullLayoutHasHeadBodyFootInThatOrderAndScrollsInside(t *testing.T) {
	m := fullLayoutJS(t)
	order, _ := m["order"].([]interface{})
	if len(order) != 3 || order[0] != "x-head" || order[1] != "x-body" || order[2] != "x-foot" {
		t.Errorf("parts in order %v, want x-head, x-body, x-foot", order)
	}
	bo, _ := m["bodyOrder"].([]interface{})
	if len(bo) != 2 || bo[0] != "x-listcol" || bo[1] != "x-detail" {
		t.Errorf("body holds %v, want the list left and the detail right", bo)
	}
	if m["listScroll"].(float64) != 1 || m["detailScroll"].(float64) != 1 {
		t.Errorf("the list and the detail each scroll both ways inside themselves: %v", m)
	}
	if m["pageScroll"].(float64) != 0 {
		t.Error("the page itself never scrolls")
	}
	if h, _ := m["footH"].([]interface{}); len(h) != 1 || h[0].(float64) != 132 {
		t.Errorf("the foot strip is 6 grid rows of 22 px = 132, got %v", m["footH"])
	}
	if m["footKids"].(float64) != 1 {
		t.Errorf("an empty foot strip holds one muted line, got %v children", m["footKids"])
	}
	if w, _ := m["listW"].([]interface{}); len(w) != 1 || w[0].(float64) != 232 {
		t.Errorf("list column width %v, want 232 (the detail takes the rest)", m["listW"])
	}
}

// Every rail entry with a mod has a compact child and a centre view, except World, Theme and Settings (Run joined in run B9).
func TestRailGivesEveryBuiltEntryTwoLevels(t *testing.T) {
	var rules struct {
		Rail []struct {
			ID     string `json:"id"`
			Mod    string `json:"mod"`
			Child  string `json:"child"`
			Centre string `json:"centre"`
		} `json:"rail"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../next-move/rules.json")), &rules); err != nil {
		t.Fatal(err)
	}
	exempt := map[string]bool{"world": true, "theme": true, "settings": true, "divider": true}
	built := 0
	for _, e := range rules.Rail {
		if exempt[e.ID] {
			continue
		}
		built++
		e := e
		t.Run(e.ID, func(t *testing.T) {
			if e.Mod == "" || e.Centre == "" {
				t.Errorf("rail entry %s needs a mod and a centre: %+v", e.ID, e)
			}
			if e.Child == "" {
				t.Errorf("rail entry %s needs a compact child: %+v", e.ID, e)
			}
		})
	}
	if built != 12 {
		t.Errorf("want 12 built entries (waits, run, review, git, burn, files, browser, skills, rules, machine, plan, pass), got %d", built)
	}
}

// Run B27, turn B27.4, blind check F3 (rule 21): the layout's own numbers sit on the 22 and 8 grid. The head row is
// one grid pitch (a row and a gap, 30), every padding and gap is the grid gap (8) or none, and the foot strip is
// whole rows of 22 with no vertical padding of its own. Measured on the real function text.
func TestFullLayoutIsOnTheGrid(t *testing.T) {
	m := fullLayoutJS(t)
	// A call is recorded as a list of argument lists; first digs out the first number, or reports none.
	var first func(v interface{}) (float64, bool)
	first = func(v interface{}) (float64, bool) {
		switch x := v.(type) {
		case float64:
			return x, true
		case []interface{}:
			if len(x) > 0 {
				return first(x[0])
			}
		}
		return 0, false
	}
	if got, ok := first(m["headH"]); !ok || got != 30 {
		t.Errorf("head row height %v, want 30 (one grid row and one gap)", m["headH"])
	}
	for _, k := range []string{"headPx", "headGap", "bodyPx", "bodyGap", "footPx"} {
		if got, ok := first(m[k]); !ok || got != 8 {
			t.Errorf("%s = %v, want the grid gap 8", k, m[k])
		}
	}
	if got, ok := first(m["listGap"]); !ok || got != 8 {
		t.Errorf("listGap = %v, want the grid gap 8 (rows of 22 px, pitch 30)", m["listGap"])
	}
	for _, k := range []string{"detailGap", "footPy", "footGap"} {
		if got, ok := first(m[k]); ok && got != 0 {
			t.Errorf("%s = %v, want none or 0 (rows sit on the grid, no 2 or 4 px gaps)", k, m[k])
		}
	}
}

// Run B36: no rules.json holds row_px any more; the token file holds one grid row (22) and one gap (8), so a list
// pitch is a whole grid row (30).
func TestEveryFullViewModRowIsAWholeGridRow(t *testing.T) {
	var l struct {
		Layout map[string]interface{} `json:"layout"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "../../tokens/znd.json")), &l); err != nil {
		t.Fatal(err)
	}
	if int(l.Layout["grid_row"].(float64))+int(l.Layout["grid_gap"].(float64)) != 30 {
		t.Errorf("row pitch is not 30: %v", l.Layout)
	}
	for _, m := range fullViewMods {
		if strings.Contains(readFile(t, "../"+m+"/rules.json"), `"row_px"`) {
			t.Errorf("%s keeps row_px in rules.json", m)
		}
	}
}

// Spec scope step 2: no view puts an action hint at the top of its detail or under its list. The words of an
// empty detail name the state ("No brief selected"); the action hint lives in the foot strip (foot_empty).
func TestNoActionHintInAnEmptyDetail(t *testing.T) {
	cases := []struct{ mod, key string }{
		{"next-move", "pick_wait"}, {"git", "no_repo_selected"}, {"znd-files", "select_file"}, {"machine", "no_pick"},
		{"hub-pass", "select_brief"}, {"plan", "select_date"}, {"run", "no_row"},
	}
	for _, c := range cases {
		var rj map[string]json.RawMessage
		if err := json.Unmarshal([]byte(readFile(t, "../"+c.mod+"/rules.json")), &rj); err != nil {
			t.Fatalf("%s rules.json: %v", c.mod, err)
		}
		var text string
		if w := rj["words"]; w != nil {
			var words map[string]string
			json.Unmarshal(w, &words)
			text = words[c.key]
		}
		if text == "" {
			if raw := rj[c.key]; raw != nil {
				json.Unmarshal(raw, &text)
			}
		}
		if text == "" {
			t.Errorf("%s: no words for %s", c.mod, c.key)
			continue
		}
		for _, verb := range []string{"Pick", "Select", "Click", "Press"} {
			if strings.HasPrefix(text, verb) {
				t.Errorf("%s.%s reads %q: an empty detail names the state, the action hint goes in the foot strip", c.mod, c.key, text)
			}
		}
	}
}
