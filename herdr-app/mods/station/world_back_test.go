package station

// Decision F1 of 2026-12-08: the Back button of the world view (the top bar of a stage scene, the Back
// row of the other scenes, Escape and the mouse back button all call goBack) returns to where you were,
// through the one slot znd.view.before and the rule of next-move (keptView, backView), with Terminals
// when the slot is empty or holds the world view itself. node runs the real methods with a fake herdr
// module, as next-move\b22b4_test.go does; the tests skip when node is missing.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// backMethod returns one class method of a main.js, from its signature to its closing brace line.
func backMethod(t *testing.T, src, sig string) string {
	t.Helper()
	i := strings.Index(src, "  "+sig)
	if i < 0 {
		t.Fatalf("main.js has no %q", sig)
	}
	j := strings.Index(src[i:], "\n  }\n")
	if j < 0 {
		t.Fatalf("main.js has no end of %q", sig)
	}
	return src[i : i+j] + "\n  }\n"
}

// runBack runs the scenario in node against the real goBack, backView and keptView of the Station mod.
func runBack(t *testing.T, scenario string) (calls []string, state map[string]string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var methods strings.Builder
	for _, sig := range []string{"goBack() {", "resetScene() {", "restorePanel() {", "backView(own) {", "keptView(own) {"} {
		methods.WriteString(backMethod(t, src, sig))
	}
	js := `const store = {}; const calls = [];
const shared = (k) => store[k]; const setShared = (k, v) => { store[k] = v; };
const run = (name, a) => { calls.push(name + " " + a.stack + "=" + a.child); };
const focusTerminal = () => { calls.push("focus"); };
class T {
` + methods.String() + `}
const t = new T();
` + scenario + `
console.log(JSON.stringify({ calls: calls, store: store }));`
	out, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var res struct {
		Calls []string
		Store map[string]interface{}
	}
	line := strings.TrimSpace(string(out))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	state = map[string]string{}
	for k, v := range res.Store {
		if s, ok := v.(string); ok {
			state[k] = s
		}
	}
	return res.Calls, state
}

// Back from the world view goes to the view kept before it.
func TestWorldBackReturnsToKeptView(t *testing.T) {
	for _, view := range []string{"burn", "settings"} {
		calls, st := runBack(t, `setShared("znd.view", "world"); setShared("znd.view.before", "`+view+`"); t.goBack();`)
		// The dock panel comes back with the view (run B42, finding F1).
		want := "layout.select body=cockpit;layout.select centre=" + view + ";layout.select panels=panel-waits"
		if st["znd.view"] != view || strings.Join(calls, ";") != want {
			t.Errorf("%s: view=%q calls=%v, want %s", view, st["znd.view"], calls, want)
		}
	}
}

// With an empty slot, or one that holds the world view itself, Back lands in Terminals with the keyboard
// in a terminal.
func TestWorldBackWithoutKeptViewIsTerminals(t *testing.T) {
	for _, pre := range []string{``, `setShared("znd.view.before", "world");`, `setShared("znd.view.before", "station");`} {
		calls, st := runBack(t, pre+`setShared("znd.view", "world"); t.goBack();`)
		want := "layout.select body=cockpit;layout.select centre=terminals;layout.select panels=panel-waits;focus"
		if st["znd.view"] != "terminals" || strings.Join(calls, ";") != want {
			t.Errorf("%q: view=%q calls=%v, want terminals and %s", pre, st["znd.view"], calls, want)
		}
	}
}

// The label reads "Back" in the three stage scenes and in the Station default.
func TestWorldBackLabelsRead_Back(t *testing.T) {
	for _, scene := range []string{"building-site", "building-site-v2", "orbital-yard"} {
		b, err := os.ReadFile(filepath.FromSlash("../../scenes/" + scene + "/stage.json"))
		if err != nil {
			t.Fatal(err)
		}
		var d struct {
			Topbar struct {
				Back string `json:"back"`
			} `json:"topbar"`
		}
		if err := json.Unmarshal(b, &d); err != nil {
			t.Fatalf("%s: %v", scene, err)
		}
		if d.Topbar.Back != "Back" {
			t.Errorf("%s topbar.back = %q, want Back", scene, d.Topbar.Back)
		}
	}
	var r struct {
		Words struct {
			Back string `json:"back"`
		} `json:"words"`
	}
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.Words.Back != "Back" {
		t.Errorf("station words.back = %q, want Back", r.Words.Back)
	}
}

// One rule, not three: keptView and backView are the same text as in next-move.
func TestWorldBackUsesTheRailRule(t *testing.T) {
	mine := readFile(t, "main.js")
	rail := readFile(t, "../next-move/main.js")
	for _, sig := range []string{"keptView(own) {", "backView(own) {", "restorePanel() {"} {
		if a, b := backMethod(t, mine, sig), backMethod(t, rail, sig); a != b {
			t.Errorf("%s differs from next-move\nstation:\n%s\nnext-move:\n%s", sig, a, b)
		}
	}
}
