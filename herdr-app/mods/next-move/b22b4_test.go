package nextmove

// Run B22b, turn B22b.4 (findings F2 and F4 of the blind check): the rail toggle runs in node with a
// fake herdr module, so the presses are proven by behaviour, not by source strings. Node is started
// from go test as internal\report\rule20_test.go does; the test skips when node is missing.

import (
	"burnmon/internal/testexec"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// method returns the source of one class method, from its signature to the closing brace line.
func method(t *testing.T, src, sig string) string {
	t.Helper()
	return fnBody(t, src, "  "+sig, "\n  }\n") + "\n  }\n"
}

// runRail runs the scenario body in node against the real rail methods of main.js and returns the log
// of herdr calls and the final shared values.
func runRail(t *testing.T, scenario string) (calls []string, state map[string]string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	src := readFile(t, "main.js")
	var methods strings.Builder
	for _, sig := range []string{"showCentre(child) {", "showPanel(panel, child) {", "pressRail(e, cx) {",
		"toggleView(own, open) {", "backView(own) {", "keptView(own) {", "restorePanel() {"} {
		methods.WriteString(method(t, src, sig))
	}
	js := `const store = {}; const calls = [];
const shared = (k) => store[k]; const setShared = (k, v) => { store[k] = v; };
const run = (name, a) => { calls.push(name + " " + a.stack + "=" + a.child); };
const focusTerminal = () => { calls.push("focus"); };
const OPEN_SETTINGS_SLOT = "znd.settings.open";
const cx = { notify() {} };
class T {
` + methods.String() + `}
const t = new T();
const BURN = { id: "burn", centre: "burn", child: "panel-burn" };
const RULES = { id: "rules", child: "panel-soon" };
const WORLD = { id: "world", act: "world" };
const THEME = { id: "theme", act: "theme" };
const SETTINGS = { id: "settings", act: "settings" };
const press = (e) => t.pressRail(e, cx);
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

func lastCall(calls []string) string {
	if len(calls) == 0 {
		return ""
	}
	return calls[len(calls)-1]
}

// Burn: panel, full view, then back to the panel and the view before the full view (three presses).
func TestB22b4BurnThreePressesRun(t *testing.T) {
	calls, st := runRail(t, `press(BURN); press(BURN); press(BURN);`)
	if st["znd.panel"] != "burn" || st["znd.view"] != "terminals" {
		t.Errorf("after three presses panel=%q view=%q, want burn and terminals", st["znd.panel"], st["znd.view"])
	}
	want := []string{"layout.select body=cockpit", "layout.select panels=panel-burn", "layout.select centre=burn",
		"layout.select body=cockpit", "layout.select centre=terminals", "focus"}
	if got := strings.Join(calls, ";"); got != strings.Join(want, ";") {
		t.Errorf("calls\n got %v\nwant %v", calls, want)
	}
}

// Burn opened from the strip of the Burn mod (it sets znd.view to burn and keeps the view before it):
// the next rail press goes back to that view.
func TestB22b4BurnAfterStripOpen(t *testing.T) {
	calls, st := runRail(t, `press(BURN); setShared("znd.view.before", "settings"); setShared("znd.view", "burn"); press(BURN);`)
	if st["znd.view"] != "settings" || lastCall(calls) != "layout.select centre=settings" {
		t.Errorf("view=%q last=%q, want settings", st["znd.view"], lastCall(calls))
	}
}

// Theme and Settings: first press their view, second press back to the view before it.
func TestB22b4ThemeSettingsTwoPresses(t *testing.T) {
	for _, c := range []struct{ name, entry, view string }{{"theme", "THEME", "themes"}, {"settings", "SETTINGS", "settings"}} {
		calls, st := runRail(t, `press(`+c.entry+`); if (store["znd.view"] !== "`+c.view+`") throw new Error("first press"); press(`+c.entry+`);`)
		if st["znd.view"] != "terminals" || lastCall(calls) != "focus" {
			t.Errorf("%s: view=%q last=%q after two presses, want terminals", c.name, st["znd.view"], lastCall(calls))
		}
	}
	// From Settings, a press on Theme keeps Settings; a second Theme press goes back to Settings.
	_, st := runRail(t, `press(SETTINGS); press(THEME); press(THEME);`)
	if st["znd.view"] != "settings" {
		t.Errorf("Settings, Theme, Theme: view=%q, want settings", st["znd.view"])
	}
}

// World (run B48, repair of finding 1): first press the world panel in the dock only, second press the world
// view in the centre, third press back to the view before it and the panel before it.
func TestB22b4WorldTwoPresses(t *testing.T) {
	calls, st := runRail(t, `press(SETTINGS); press(WORLD); if (store["znd.view"] !== "settings") throw new Error("first press moved the centre"); press(WORLD); if (store["znd.view"] !== "world") throw new Error("second press"); press(WORLD);`)
	// Back ends with the dock panel put back (run B42, finding F1).
	if st["znd.view"] != "settings" || lastCall(calls) != "layout.select panels=panel-waits" {
		t.Errorf("view=%q last=%q, want back to settings", st["znd.view"], lastCall(calls))
	}
	if st["znd.world.dock"] != "" {
		t.Errorf("znd.world.dock=%q after back, want empty", st["znd.world.dock"])
	}
}

// The first World press shows the dock world and leaves the centre alone.
func TestB48WorldFirstPressIsDockOnly(t *testing.T) {
	calls, st := runRail(t, `press(WORLD);`)
	if got := strings.Join(calls, ";"); got != "layout.select body=cockpit;layout.select panels=panel-world" {
		t.Errorf("first press calls %q", got)
	}
	if st["znd.world.dock"] != "1" || st["znd.view"] != undefinedView {
		t.Errorf("dock=%q view=%q, want 1 and no view change", st["znd.world.dock"], st["znd.view"])
	}
	// Another panel in the dock ends the dock world, so the next World press is a first press again.
	calls, _ = runRail(t, `press(WORLD); press(RULES); press(WORLD);`)
	if got := strings.Join(calls[len(calls)-2:], ";"); got != "layout.select body=cockpit;layout.select panels=panel-world" {
		t.Errorf("World after another panel: %q", got)
	}
}

// F2 (run B42): World is a centre child, so the banner opening a panel changes the dock only. The view stays
// the world view, and the next World press goes back to the view kept before it.
func TestB22b4BannerPanelBesideWorldView(t *testing.T) {
	_, st := runRail(t, `press(SETTINGS); press(WORLD); press(WORLD); t.showPanel("waits", "panel-waits");`)
	if st["znd.view"] != "world" {
		t.Errorf("after the banner press view=%q, want the world view to keep showing", st["znd.view"])
	}
	calls, st := runRail(t, `press(SETTINGS); press(WORLD); press(WORLD); t.showPanel("waits", "panel-waits"); press(WORLD);`)
	if st["znd.view"] != "settings" || lastCall(calls) != "layout.select panels=panel-waits" {
		t.Errorf("view=%q last=%q, want back to settings", st["znd.view"], lastCall(calls))
	}
}

// F2: Station sets znd.view to station inside the world view; a back from there never selects a child
// that the layout lacks.
func TestB22b4KeptStationViewReadsTerminals(t *testing.T) {
	calls, st := runRail(t, `setShared("znd.view.before", "station"); setShared("znd.view", "world"); press(WORLD);`)
	if st["znd.view"] != "terminals" || lastCall(calls) != "focus" {
		t.Errorf("view=%q last=%q, want terminals", st["znd.view"], lastCall(calls))
	}
}

// A panel with no centre field: a second press only shows the same panel again.
func TestB22b4PanelWithoutCentre(t *testing.T) {
	calls, st := runRail(t, `press(RULES); press(RULES);`)
	if st["znd.view"] != undefinedView || st["znd.panel"] != "rules" {
		t.Errorf("view=%q panel=%q, want no view change", st["znd.view"], st["znd.panel"])
	}
	for _, c := range calls {
		if strings.Contains(c, "centre=") {
			t.Errorf("a panel with no centre field changed the centre: %v", calls)
		}
	}
}

const undefinedView = ""

// F2: the Burn strip keeps the view before the full Burn view, so a Burn press goes back to it.
func TestB22b4BurnStripKeepsViewBefore(t *testing.T) {
	src := readFile(t, "../burn/main.js")
	open := fnBody(t, src, "    const open = () => {", "\n    };")
	for _, need := range []string{`shared("znd.view")`, `setShared("znd.view.before"`, `"burn"`} {
		if !strings.Contains(open, need) {
			t.Errorf("the Burn strip open() lacks %q", need)
		}
	}
}
