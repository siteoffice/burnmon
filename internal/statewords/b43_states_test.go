package statewords

// Run B43, repair A6r, item (h): Plan, World, Theme and Settings draw the five states of the chrome pattern (rule 20):
// loading names its source, partial says what was read and what is not measured, error names what is missing and what
// to do, empty has its own sentence. Each sentence is in the word file and a render path calls the state function.

import (
	"encoding/json"
	"strings"
	"testing"
)

// modFn returns the source of one top-level function of a mod.
func modFn(t *testing.T, mod, name string) string {
	t.Helper()
	src := modSource(t, mod)
	i := strings.Index(src, "\nfunction "+name+"(")
	if i < 0 {
		t.Fatalf("%s has no function %s", mod, name)
	}
	j := strings.Index(src[i+1:], "\n}\n")
	if j < 0 {
		t.Fatalf("function %s does not end", name)
	}
	return src[i : i+1+j+3]
}

func viewWordsOf(t *testing.T, mod string) map[string]string {
	t.Helper()
	var r struct {
		ViewWords map[string]string `json:"view_words"`
		Words     map[string]string `json:"words"`
	}
	if err := json.Unmarshal(appFile(t, "mods/"+mod+"/rules.json"), &r); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for k, v := range r.Words {
		out[k] = v
	}
	for k, v := range r.ViewWords {
		out[k] = v
	}
	return out
}

func stateRun(t *testing.T, mod, fn, rulesExpr, expr string, out any) {
	t.Helper()
	nodeJSON(t, []string{"const rules = " + rulesExpr + ";", modFn(t, mod, "fill"), modFn(t, mod, fn)}, expr, out)
}

func rulesFile(t *testing.T, mod string) string { return string(appFile(t, "mods/"+mod+"/rules.json")) }

type stateOut struct {
	State string `json:"state"`
	Text  string `json:"text"`
	Todo  string `json:"todo"`
}

func TestPlanDrawsTheFiveStates(t *testing.T) {
	w := viewWordsOf(t, "plan")
	for _, k := range []string{"loading", "partial", "error", "error_todo", "empty"} {
		if strings.TrimSpace(w[k]) == "" {
			t.Errorf("plan view_words lacks %s", k)
		}
	}
	if !strings.Contains(w["loading"], "{source}") {
		t.Errorf("plan loading must name its source: %q", w["loading"])
	}
	var got []stateOut
	stateRun(t, "plan", "planState", rulesFile(t, "plan"), `[
 planState(rules, { waiting: true, err: "", doc: false, root: null, weeksNote: "" }),
 planState(rules, { waiting: false, err: "znd not found; install it from the catalog", doc: false, root: null, weeksNote: "" }),
 planState(rules, { waiting: false, err: "znd did not answer in 20 s", doc: true, root: { has_plan: true }, weeksNote: "" }),
 planState(rules, { waiting: false, err: "", doc: true, root: { has_plan: false }, weeksNote: "" }),
 planState(rules, { waiting: false, err: "", doc: true, root: { has_plan: true }, weeksNote: "plan_weeks is 9" }),
 planState(rules, { waiting: false, err: "", doc: true, root: { has_plan: true }, weeksNote: "" })]`, &got)
	want := []string{"loading", "error", "partial", "empty", "partial", "full"}
	for i, s := range want {
		if got[i].State != s {
			t.Errorf("plan case %d: state %q, want %q", i, got[i].State, s)
		}
	}
	if got[0].Text != "reading znd plan" || got[1].Text != w["error"] || got[1].Todo != w["error_todo"] || got[2].Text != w["partial"] || got[3].Text != w["empty"] || got[5].Text != "" {
		t.Errorf("plan sentences: %+v", got)
	}
	if n := strings.Count(modSource(t, "plan"), "planState(r,"); n < 2 {
		t.Errorf("plan draws planState in %d render paths, want the compact and the full view", n)
	}
}

func TestWorldAndThemeDrawTheFiveStates(t *testing.T) {
	w := viewWordsOf(t, "station")
	for _, k := range []string{"loading", "world_partial", "world_error", "world_error_todo", "world_empty", "theme_partial", "theme_error", "theme_error_todo", "theme_empty"} {
		if strings.TrimSpace(w[k]) == "" {
			t.Errorf("station words lack %s", k)
		}
	}
	if !strings.Contains(w["loading"], "{source}") {
		t.Errorf("station loading must name its source: %q", w["loading"])
	}
	var world []stateOut
	stateRun(t, "station", "worldState", rulesFile(t, "station"), `[
 worldState(rules, { loaded: false, reject: "", slow: "", spaces: 2 }),
 worldState(rules, { loaded: true, reject: "znd not found", slow: "", spaces: 2 }),
 worldState(rules, { loaded: true, reject: "", slow: "znd is slow, 12 s", spaces: 2 }),
 worldState(rules, { loaded: true, reject: "", slow: "", spaces: 0 }),
 worldState(rules, { loaded: true, reject: "", slow: "", spaces: 2 })]`, &world)
	for i, s := range []string{"loading", "error", "partial", "empty", "full"} {
		if world[i].State != s {
			t.Errorf("world case %d: state %q, want %q", i, world[i].State, s)
		}
	}
	if world[0].Text != "reading Foreman" || world[1].Text != w["world_error"] || world[1].Todo != w["world_error_todo"] || world[2].Text != w["world_partial"] || world[3].Text != w["world_empty"] {
		t.Errorf("world sentences: %+v", world)
	}
	var theme []stateOut
	stateRun(t, "station", "themeState", rulesFile(t, "station"), `[
 themeState(rules, { partsLoaded: false, unreadable: 0, scenes: 0 }),
 themeState(rules, { partsLoaded: true, unreadable: 2, scenes: 0 }),
 themeState(rules, { partsLoaded: true, unreadable: 1, scenes: 3 }),
 themeState(rules, { partsLoaded: true, unreadable: 0, scenes: 0 }),
 themeState(rules, { partsLoaded: true, unreadable: 0, scenes: 4 })]`, &theme)
	for i, s := range []string{"loading", "error", "partial", "empty", "full"} {
		if theme[i].State != s {
			t.Errorf("theme case %d: state %q, want %q", i, theme[i].State, s)
		}
	}
	if theme[0].Text != "reading the scene files" || theme[1].Text != w["theme_error"] || theme[1].Todo != w["theme_error_todo"] || theme[2].Text != w["theme_partial"] || theme[3].Text != w["theme_empty"] {
		t.Errorf("theme sentences: %+v", theme)
	}
	src := modSource(t, "station")
	if strings.Count(src, "worldState(this.rules") < 1 || strings.Count(src, "themeState(this.rules") < 1 {
		t.Error("the Station draws neither worldState nor themeState")
	}
	if strings.Contains(src, `.child("Loading")`) {
		t.Error("the Station still draws the bare word Loading")
	}
}

func TestSettingsDrawsTheFiveStates(t *testing.T) {
	w := viewWordsOf(t, "znd-settings")
	for _, k := range []string{"loading", "partial", "error", "error_todo", "empty"} {
		if strings.TrimSpace(w[k]) == "" {
			t.Errorf("settings view_words lacks %s", k)
		}
	}
	if !strings.Contains(w["loading"], "{source}") {
		t.Errorf("settings loading must name its source: %q", w["loading"])
	}
	var got []stateOut
	stateRun(t, "znd-settings", "settingsState", rulesFile(t, "znd-settings"), `[
 settingsState(rules, { loaded: false, err: false, settings: null, versionsRead: false }),
 settingsState(rules, { loaded: true, err: true, settings: null, versionsRead: true }),
 settingsState(rules, { loaded: true, err: false, settings: [{ key: "a" }], versionsRead: false }),
 settingsState(rules, { loaded: true, err: false, settings: [], versionsRead: true }),
 settingsState(rules, { loaded: true, err: false, settings: [{ key: "a" }], versionsRead: true })]`, &got)
	for i, s := range []string{"loading", "error", "partial", "empty", "full"} {
		if got[i].State != s {
			t.Errorf("settings case %d: state %q, want %q", i, got[i].State, s)
		}
	}
	if got[0].Text != "reading znd settings" || got[1].Text != w["error"] || got[1].Todo != w["error_todo"] || got[2].Text != w["partial"] || got[3].Text != w["empty"] {
		t.Errorf("settings sentences: %+v", got)
	}
	src := modSource(t, "znd-settings")
	if !strings.Contains(src, "settingsState(r,") {
		t.Error("the Settings render path does not call settingsState")
	}
	if strings.Contains(src, `.child("reading settings")`) || strings.Contains(src, "r.words.loading") {
		t.Error("Settings still draws its old loading word")
	}
	if _, ok := viewWordsOf(t, "znd-settings")["loading"]; !ok || strings.Contains(viewWordsOf(t, "znd-settings")["loading"], "Loading") {
		t.Error(`settings loading still says "Loading"`)
	}
}
