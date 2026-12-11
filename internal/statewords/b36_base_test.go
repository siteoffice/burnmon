package statewords

// Run B36, design base: the new words, the word test over every mod's rules.json, and the token file test.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestB36NewWords(t *testing.T) {
	for _, w := range []string{"not built", "built", "not measured", "unknown", "reading", "in use"} {
		if Words[w] != w || Word(w) != w {
			t.Errorf("word %q missing from the word file", w)
		}
	}
	if MoreBelow(3) != "3 more below" || !strings.Contains(MoreBelowPattern, "{n}") {
		t.Errorf("count row %q", MoreBelow(3))
	}
}

func herdrApp(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "herdr-app")
}

// allWords is every word the word file holds, from every map.
func allWords() map[string]bool {
	out := map[string]bool{}
	for _, m := range []map[string]string{Words, RuleWords, SkillWords, MachineWords, FileWords, LayerWords, HubWords, PlanWords, BurnWords, AgentWords, ViewWords} {
		for k, v := range m {
			out[k] = true
			out[v] = true
		}
	}
	return out
}

// The four block names of rule 15: a value in them is a word a person reads as a state.
var stateBlocks = []string{"state_words", "agent_words", "unit_words", "verdict_words"}

func collectBlocks(v interface{}, found map[string][]string) {
	switch x := v.(type) {
	case map[string]interface{}:
		for k, val := range x {
			for _, b := range stateBlocks {
				if k == b {
					if m, ok := val.(map[string]interface{}); ok {
						for _, w := range m {
							if s, ok := w.(string); ok {
								found[k] = append(found[k], s)
							}
						}
					}
				}
			}
			collectBlocks(val, found)
		}
	case []interface{}:
		for _, e := range x {
			collectBlocks(e, found)
		}
	}
}

// Every state word in a mod's rules.json is a word of the word file, or a state name the mods map to a
// shown word already (state_words maps code state names to shown words; the shown word counts).
func TestEveryStateWordInRulesJSONIsInTheWordFile(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(herdrApp(t), "mods", "*", "rules.json"))
	if len(files) == 0 {
		t.Fatal("no rules.json found")
	}
	have := allWords()
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc interface{}
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		found := map[string][]string{}
		collectBlocks(doc, found)
		for block, words := range found {
			for _, w := range words {
				if !have[w] && !stateNamesOfMods[w] {
					t.Errorf("%s: %s holds %q, which is not in the word file", f, block, w)
				}
			}
		}
	}
}

// stateNamesOfMods are the words the mods show for the states of an agent or a unit that the code names itself
// (the snapshot names). The word file holds the words of a person waiting and the new run words; the activity
// words of an agent come from the vendor trail. They are not renamed in run B36.
var stateNamesOfMods = map[string]bool{
	"waiting": true, "arriving": true, "fetching": true, "planning": true, "coding": true, "running": true,
	"thinking": true, "delegating": true, "compacting": true, "dormant": true, "working": true, "done": true,
	"idle": true, "needs you": true, "blocked": true,
}

type tokenFile struct {
	GridRow int `json:"grid_row"`
	GridGap int `json:"grid_gap"`
	Layout  struct {
		GridRow    int `json:"grid_row"`
		GridGap    int `json:"grid_gap"`
		Units      int `json:"units"`
		UnitsFold  int `json:"units_folded"`
		Rail       int `json:"rail"`
		RailIcons  int `json:"rail_icons_only"`
		Dock       int `json:"dock"`
		Banner     int `json:"banner"`
		BurnLine   int `json:"burn_line"`
		Scrollbar  int `json:"scrollbar"`
		ButtonH    int `json:"button_h"`
		ButtonMinW int `json:"button_min_w"`
		ButtonText int `json:"button_text"`
		RadiusSm   int `json:"radius_sm"`
		RadiusCard int `json:"radius_card"`
		ListColumn []struct {
			Below int `json:"below"`
			Px    int `json:"px"`
		} `json:"list_column"`
	} `json:"layout"`
	Zoom struct {
		Min, Max, Step int
	} `json:"zoom"`
	Breakpoints struct {
		Fold int `json:"fold"`
	} `json:"breakpoints"`
	Fonts map[string][]string `json:"fonts"`
}

func TestTokenFileHoldsLayoutFontsAndZoom(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(herdrApp(t), "tokens", "znd.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tf tokenFile
	if err := json.Unmarshal(b, &tf); err != nil {
		t.Fatal(err)
	}
	l := tf.Layout
	want := map[string][2]int{
		"grid_row": {l.GridRow, 22}, "grid_gap": {l.GridGap, 8}, "units": {l.Units, 190}, "units_folded": {l.UnitsFold, 48},
		"rail": {l.Rail, 72}, "rail_icons_only": {l.RailIcons, 48}, "dock": {l.Dock, 400}, "banner": {l.Banner, 64},
		"burn_line": {l.BurnLine, 36}, "scrollbar": {l.Scrollbar, 6}, "button_h": {l.ButtonH, 24},
		"button_min_w": {l.ButtonMinW, 72}, "button_text": {l.ButtonText, 12}, "radius_sm": {l.RadiusSm, 5}, "radius_card": {l.RadiusCard, 9},
		"breakpoints.fold": {tf.Breakpoints.Fold, 1400},
	}
	for k, v := range want {
		if v[0] != v[1] {
			t.Errorf("%s = %d, want %d", k, v[0], v[1])
		}
	}
	if tf.GridRow != l.GridRow || tf.GridGap != l.GridGap {
		t.Error("the top-level grid_row and grid_gap must equal the layout block")
	}
	if len(l.ListColumn) != 3 || l.ListColumn[0].Px != 232 || l.ListColumn[0].Below != 1400 || l.ListColumn[1].Px != 300 ||
		l.ListColumn[1].Below != 1728 || l.ListColumn[2].Px != 360 {
		t.Errorf("list column %+v", l.ListColumn)
	}
	if tf.Zoom.Min != 80 || tf.Zoom.Max != 150 || tf.Zoom.Step != 10 {
		t.Errorf("zoom %+v", tf.Zoom)
	}
	if f := tf.Fonts["ui"]; len(f) != 2 || f[0] != "IBM Plex Sans" || f[1] != "Segoe UI" {
		t.Errorf("fonts.ui %v", f)
	}
	if f := tf.Fonts["condensed"]; len(f) != 3 || f[0] != "IBM Plex Sans Condensed" {
		t.Errorf("fonts.condensed %v", f)
	}
	if f := tf.Fonts["mono"]; len(f) != 2 || f[0] != "JetBrains Mono" || f[1] != "Consolas" {
		t.Errorf("fonts.mono %v", f)
	}
	// No colour value enters the layout, zoom, breakpoint and font blocks.
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(b, &raw)
	colour := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(|oklch\(|hsla?\(`)
	for _, k := range []string{"layout", "zoom", "breakpoints", "fonts"} {
		if colour.Match(raw[k]) {
			t.Errorf("block %s holds a colour value", k)
		}
	}
}

// No rules.json keeps row_px, detail_px or a button or chip height (rule 16: one source).
func TestRulesJSONKeepNoSizesOfTheTokenFile(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(herdrApp(t), "mods", "*", "rules.json"))
	bad := regexp.MustCompile(`"(row_px|detail_px|button_px|chips_px|font_mono|font_ui)"`)
	height := regexp.MustCompile(`"(button|chip|button_main|button_other)"\s*:\s*\{[^}]*"(h|min_h|radius)"`)
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if m := bad.FindString(string(b)); m != "" {
			t.Errorf("%s keeps %s", f, m)
		}
		if m := height.FindString(string(b)); m != "" {
			t.Errorf("%s keeps a button or chip size: %s", f, m)
		}
	}
}

// No file under herdr-app names Inter or Space Grotesk.
func TestNoInterOrSpaceGroteskInHerdrApp(t *testing.T) {
	re := regexp.MustCompile(`\bInter\b|Space Grotesk`)
	skip := map[string]bool{".png": true, ".svg": true, ".webp": true, ".woff": true, ".woff2": true, ".ttf": true, ".bin": true, ".ico": true}
	_ = filepath.Walk(herdrApp(t), func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || skip[strings.ToLower(filepath.Ext(p))] || info.Size() > 4<<20 {
			return nil
		}
		if strings.HasSuffix(p, "gpui-kit.d.ts") || strings.HasSuffix(p, "b36_base_test.go") {
			return nil
		}
		b, _ := os.ReadFile(p)
		if re.Match(b) {
			t.Errorf("%s names Inter or Space Grotesk", p)
		}
		return nil
	})
}
