package burn

// Decision F1 of 2026-12-08: the burn line button "World" toggles. Pressed while the world view is
// not showing it opens the world view; pressed while it shows it goes back to the view before it,
// through the one slot znd.view.before and the rule of next-move (toggleView, keptView, backView).
// node runs the real methods with a fake herdr module, as next-move\b22b4_test.go does; the tests
// skip when node is missing.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// worldMethod returns one class method of a main.js, from its signature to its closing brace line.
func worldMethod(t *testing.T, src, sig string) string {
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

// runWorld runs the scenario in node against the real methods of the Burn mod and returns the log of
// herdr calls and the final shared values.
func runWorld(t *testing.T, scenario string) (calls []string, state map[string]string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var methods strings.Builder
	for _, sig := range []string{"showWorld() {", "pressWorld() {", "toggleView(own, open) {", "keptView(own) {", "backView(own) {", "restorePanel() {"} {
		methods.WriteString(worldMethod(t, src, sig))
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

func lastWorldCall(calls []string) string {
	if len(calls) == 0 {
		return ""
	}
	return calls[len(calls)-1]
}

// A first press opens the world view exactly as the button did before.
func TestWorldButtonFirstPressOpens(t *testing.T) {
	calls, st := runWorld(t, `t.pressWorld();`)
	if st["znd.view"] != "world" || strings.Join(calls, ";") != "layout.select body=cockpit;layout.select centre=world;layout.select panels=panel-world" {
		t.Errorf("view=%q calls=%v, want world: the cockpit, the centre child world and the world panel", st["znd.view"], calls)
	}
}

// From Terminals: World twice returns to Terminals and puts the keyboard in a terminal.
func TestWorldButtonTwiceFromTerminals(t *testing.T) {
	calls, st := runWorld(t, `t.pressWorld(); t.pressWorld();`)
	want := "layout.select body=cockpit;layout.select centre=world;layout.select panels=panel-world;layout.select body=cockpit;layout.select centre=terminals;layout.select panels=panel-waits;focus"
	if st["znd.view"] != "terminals" || strings.Join(calls, ";") != want {
		t.Errorf("view=%q calls=%v, want terminals and %s", st["znd.view"], calls, want)
	}
}

// From the full Burn view: World twice returns to the full Burn view.
func TestWorldButtonTwiceFromFullBurnView(t *testing.T) {
	calls, st := runWorld(t, `setShared("znd.view", "burn"); t.pressWorld(); t.pressWorld();`)
	// Back puts the dock panel back after the centre child (run B42, repair of finding F1).
	if st["znd.view"] != "burn" || lastWorldCall(calls) != "layout.select panels=panel-waits" || !strings.Contains(strings.Join(calls, ";"), "layout.select centre=burn") {
		t.Errorf("view=%q last=%q, want burn", st["znd.view"], lastWorldCall(calls))
	}
	if st["znd.view.before"] != "burn" {
		t.Errorf("the slot holds %q, want burn", st["znd.view.before"])
	}
}

// An empty slot or one that holds the world view itself reads Terminals.
func TestWorldButtonBackWithoutKeptView(t *testing.T) {
	for _, pre := range []string{``, `setShared("znd.view.before", "world");`} {
		calls, st := runWorld(t, pre+`setShared("znd.view", "world"); t.pressWorld();`)
		if st["znd.view"] != "terminals" || lastWorldCall(calls) != "focus" {
			t.Errorf("%q: view=%q last=%q, want terminals", pre, st["znd.view"], lastWorldCall(calls))
		}
	}
}

// The label reads "World" (the key stays world_view) and the button shows its pressed look while the
// world view shows.
func TestWorldButtonLabelAndPressedLook(t *testing.T) {
	r := loadDA05(t)
	if r.Words.WorldView != "World" {
		t.Errorf("world_view = %q, want World", r.Words.WorldView)
	}
	src := readFile(t, "main.js")
	line := fnSlice(t, src, "  renderLine(cx) {", "\n  // renderStrip is")
	at := strings.Index(line, `this.button("line-world"`)
	if at < 0 {
		t.Fatal("renderLine has no line-world button")
	}
	btn := line[at:]
	for _, need := range []string{"w.world_view", "this.pressWorld()", `shared("znd.view") === "world"`, `this.tok("surface_selected")`} {
		if !strings.Contains(btn, need) {
			t.Errorf("the World button lacks %q", need)
		}
	}
}

// One rule, not three: the three methods of the rule are the same text as in next-move.
func TestWorldButtonUsesTheRailRule(t *testing.T) {
	mine := readFile(t, "main.js")
	rail := readFile(t, "../next-move/main.js")
	for _, sig := range []string{"toggleView(own, open) {", "keptView(own) {", "backView(own) {", "restorePanel() {"} {
		if a, b := worldMethod(t, mine, sig), worldMethod(t, rail, sig); a != b {
			t.Errorf("%s differs from next-move\nburn:\n%s\nnext-move:\n%s", sig, a, b)
		}
	}
}
