package station

// Chain A3, turn SK.2: the Skins section of the picker (skins spec 2026-12-06, scope 4) and the
// token names of gate 3 (scope 2). No JavaScript runs here: rules.json and the token file are
// read as data, main.js as source. The Go model below mirrors skinCards of main.js.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type sk2Rules struct {
	SkinSetArgv  []string          `json:"skin_set_argv"`
	SkinZndFirst []string          `json:"skin_znd_first"`
	SkinSwatch   []string          `json:"skin_swatch"`
	Writes       []string          `json:"writes"`
	Words        map[string]string `json:"words"`
}

func loadSK2Rules(t *testing.T) sk2Rules {
	t.Helper()
	var r sk2Rules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatalf("rules.json: %v", err)
	}
	return r
}

type skinTheme struct {
	Name   string
	Light  bool
	Colors map[string]string
}

type skinCard struct {
	Name    string
	Current bool
	Light   bool
	Swatch  []string
}

// skinCardsModel is skinCards of main.js: the ZND skins first in the order of first, then the
// other themes by name; a swatch holds the colours of the theme's own, in the order of keys.
func skinCardsModel(list []skinTheme, current string, first, keys []string) []skinCard {
	rank := map[string]int{}
	for i, n := range first {
		rank[n] = i + 1
	}
	sorted := append([]skinTheme(nil), list...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := rank[sorted[i].Name], rank[sorted[j].Name]
		switch {
		case a > 0 && b > 0:
			return a < b
		case a > 0:
			return true
		case b > 0:
			return false
		}
		return sorted[i].Name < sorted[j].Name
	})
	var out []skinCard
	for _, th := range sorted {
		c := skinCard{Name: th.Name, Current: th.Name == current, Light: th.Light}
		for _, k := range keys {
			c.Swatch = append(c.Swatch, th.Colors[k])
		}
		out = append(out, c)
	}
	return out
}

func TestSkinCardsOrderAndMark(t *testing.T) {
	r := loadSK2Rules(t)
	list := []skinTheme{
		{Name: "paper", Light: true, Colors: map[string]string{"surface": "#fff"}},
		{Name: "afterhours"}, {Name: "graphite"}, {Name: "znd-light", Light: true}, {Name: "ink"}, {Name: "znd-dark"},
	}
	cards := skinCardsModel(list, "ink", r.SkinZndFirst, r.SkinSwatch)
	var names []string
	for _, c := range cards {
		names = append(names, c.Name)
	}
	if got := strings.Join(names, ","); got != "znd-dark,znd-light,afterhours,graphite,ink,paper" {
		t.Errorf("order = %s", got)
	}
	for _, c := range cards {
		if c.Current != (c.Name == "ink") {
			t.Errorf("card %s current = %v", c.Name, c.Current)
		}
		if len(c.Swatch) != len(r.SkinSwatch) {
			t.Errorf("card %s swatch has %d colours, want %d", c.Name, len(c.Swatch), len(r.SkinSwatch))
		}
	}
}

func TestSkinRulesAndWords(t *testing.T) {
	r := loadSK2Rules(t)
	if strings.Join(r.SkinSetArgv, " ") != "settings set skin {name} --yes" {
		t.Errorf("skin_set_argv = %v", r.SkinSetArgv)
	}
	if strings.Join(r.SkinZndFirst, ",") != "znd-dark,znd-light,arcade,afterhours,blueprint,hi-vis,orbit,comic" {
		t.Errorf("skin_znd_first = %v", r.SkinZndFirst)
	}
	if strings.Join(r.SkinSwatch, ",") != "surface,foreground,accent,blocked,working,done,idle" {
		t.Errorf("skin_swatch = %v (surface, text, accent and the four states)", r.SkinSwatch)
	}
	// Run SE, E8: the second write is the appearance key of settings.json (see place_se6_test.go).
	if strings.Join(r.Writes, ",") != "herdr-app/skin-current.json,herdr-app/settings.json (the appearance key only)" {
		t.Errorf("writes = %v, want the file of row K3 and the appearance key", r.Writes)
	}
	for _, w := range []string{"skins_title", "skin_light", "skin_dark", "skin_herdr_keeps", "skin_not_saved", "skin_current", "skin_unreadable"} {
		if r.Words[w] == "" {
			t.Errorf("rules.json words.%s is missing", w)
		}
	}
	if r.Words["skin_herdr_keeps"] != "Herdr keeps its own theme (Settings)" {
		t.Errorf("skin_herdr_keeps = %q", r.Words["skin_herdr_keeps"])
	}
	// SK.4 F1 and run SE E8: Herdr shows a light theme only under a light appearance, so the pick sets it.
	if r.Words["skin_light_note"] != "A light skin sets Herdr's appearance to light, a dark skin to dark." {
		t.Errorf("skin_light_note = %q", r.Words["skin_light_note"])
	}
	if !strings.Contains(fnBody(t, readFile(t, "main.js"), "  renderSkins("), "skin_light_note") {
		t.Error("renderSkins does not show skin_light_note")
	}
	if _, ok := r.Words["skins_later"]; ok {
		t.Error("words.skins_later is still there: the Skins section is built")
	}
	for k, v := range r.Words {
		if strings.HasPrefix(k, "skin") && !isASCIIText(v) {
			t.Errorf("words.%s is not ASCII", k)
		}
	}
}

func TestSkinPickerSource(t *testing.T) {
	src := readFile(t, "main.js")
	for _, need := range []string{"function skinCards(", "async pickSkin(", "renderSkins(", "themes()", "theme_follow_herdr", "skin-current.json", `"app.theme"`} {
		if !strings.Contains(src, need) {
			t.Errorf("main.js lacks %q", need)
		}
	}
	pick := fnBody(t, src, "  async pickSkin(")
	for _, need := range []string{"skin_set_argv", "zndRun(", `run("app.theme"`, "opt_out", "skin_not_saved"} {
		if !strings.Contains(pick, need) {
			t.Errorf("pickSkin lacks %q", need)
		}
	}
	if strings.Contains(pick, "confirm") {
		t.Error("the skin picker asks no confirm: a look is undone with one more click")
	}
	view := fnBody(t, src, "  renderThemes(")
	if !strings.Contains(view, "miniCockpit(") || strings.Contains(view, "skins_later") {
		t.Error("renderThemes must draw the skin cards as miniature cockpits (run B42) and no longer say 'comes with the skins run'")
	}
	skins := fnBody(t, src, "  renderSkins(")
	for _, need := range []string{"skin_herdr_keeps", "skin_current", "skin_light", "skin_dark", "tooltip(", "on_click", `"enter"`, "swatch"} {
		if !strings.Contains(skins, need) {
			t.Errorf("renderSkins lacks %q (swatch, light or dark word, current mark, opt out line, hover, click and Enter)", need)
		}
	}
	// The mod writes skin-current.json (row K3) and, since run SE E8, the appearance key: two calls.
	if n := strings.Count(src, "writeTextFile("); n != 2 {
		t.Errorf("main.js calls writeTextFile %d times, want exactly 2", n)
	}
	w := fnBody(t, src, "  async writeSkinCurrent(")
	if !strings.Contains(w, "skin-current.json") || !strings.Contains(w, "checking()") {
		t.Error("writeSkinCurrent must write skin-current.json and not run while herdr-app check loads the mod")
	}
	if regexp.MustCompile(`#[0-9a-fA-F]{6}\b`).MatchString(src) {
		t.Error("main.js holds a colour value")
	}
}

// After a restart Herdr shows its own saved theme, not the pick. The mod applies the saved
// skin once, only when znd.json holds a pick (set), follow is on and the theme exists.
func TestSkinReapplyAtStart(t *testing.T) {
	src := readFile(t, "main.js")
	body := fnBody(t, src, "  async reapplySkin(")
	for _, need := range []string{"checking()", "entry.set", "opt_out", `run("app.theme"`, "settings()"} {
		if !strings.Contains(body, need) {
			t.Errorf("reapplySkin lacks %q", need)
		}
	}
	if !strings.Contains(fnBody(t, src, "  init("), "reapplySkin(") {
		t.Error("init does not call reapplySkin")
	}
}

// Scope 2: the token file names the four states of gate 3 and keeps every name a mod used.
func TestTokenFileStateNames(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "tokens", "znd.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Tokens map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"state_needs_you": "blocked", "state_working": "working", "state_done": "done", "state_idle": "idle"}
	for k, v := range want {
		if f.Tokens[k] != v {
			t.Errorf("token %s = %q, want %q", k, f.Tokens[k], v)
		}
	}
	for _, k := range []string{"text", "text_muted", "text_dim", "surface", "surface_raised", "surface_hover", "surface_selected",
		"line", "accent", "accent_text", "button", "button_text", "group_blocked", "group_your_turn", "group_done", "warn", "state_waiting"} {
		if f.Tokens[k] == "" {
			t.Errorf("token %s is gone", k)
		}
	}
}

// With no pick in znd.json (or an older znd), the card of the theme Herdr shows is marked.
func TestSkinCurrentFallsBackToHerdrTheme(t *testing.T) {
	body := fnBody(t, readFile(t, "main.js"), "  async loadSkins(")
	if !strings.Contains(body, "s.set") || !strings.Contains(body, "settings()") {
		t.Error("loadSkins must mark the theme Herdr shows when znd.json holds no pick")
	}
}
