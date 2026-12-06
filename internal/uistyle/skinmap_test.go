package uistyle

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"burnmon/internal/skin"
)

// Skins spec scope 6: one table maps Herdr colour names to the CSS variables of each page.
// Every variable a page declares is either mapped or named as one that stays.

const themesDir = "../../herdr-app/themes"

var declaredVar = regexp.MustCompile(`--([a-z][a-z0-9-]*)\s*:`)

func pageVars(t *testing.T, path string) []string {
	t.Helper()
	page := readPage(t, path)
	seen := map[string]bool{}
	for _, m := range declaredVar.FindAllStringSubmatch(page, -1) {
		seen[m[1]] = true
	}
	var out []string
	for k := range seen {
		out = append(out, "--"+k)
	}
	sort.Strings(out)
	return out
}

func inList(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func mapped(m AppMap, v string) bool {
	for _, x := range m.Maps {
		if x.Var == v {
			return true
		}
	}
	return false
}

func TestSkinMapCoversEveryVariable(t *testing.T) {
	apps := []struct {
		m    AppMap
		page string
	}{
		{Dev, "../../cmd/burnmon-dev/page.html"},
		{Centre, "../../cmd/controlcentre/page.html"},
	}
	for _, a := range apps {
		t.Run(a.m.App, func(t *testing.T) {
			declared := pageVars(t, a.page)
			for _, v := range declared {
				switch {
				case mapped(a.m, v) && inList(a.m.Stays, v):
					t.Errorf("%s is both mapped and listed as staying", v)
				case !mapped(a.m, v) && !inList(a.m.Stays, v):
					t.Errorf("%s is declared by the page but neither mapped nor named as staying", v)
				}
			}
			for _, x := range a.m.Maps {
				if !inList(declared, x.Var) {
					t.Errorf("the map names %s, which the page does not declare", x.Var)
				}
				if len(x.From) == 0 {
					t.Errorf("%s has no Herdr colour to read", x.Var)
				}
			}
			for _, v := range a.m.Stays {
				if !inList(declared, v) {
					t.Errorf("Stays names %s, which the page does not declare", v)
				}
			}
		})
	}
}

func loadThemeExport(t *testing.T, file string) skin.Export {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	th, err := skin.ParseTheme(b)
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	name := strings.TrimSuffix(filepath.Base(file), ".json")
	return skin.Export{Name: name, Source: "theme-file", Light: th.Light(), Colors: th.Resolved()}
}

func TestSkinCSSMapsTheColours(t *testing.T) {
	e := loadThemeExport(t, filepath.Join(themesDir, "znd-dark.json"))
	dev, cc := Dev.CSS(e), Centre.CSS(e)
	for _, want := range []string{"--bg:#0A1422", "--panel:#112038", "--txt:#EAF1F8", "--amber:#3EDCB0", "--red:#FF6B6B"} {
		if !strings.Contains(dev, want) {
			t.Errorf("BurnMon Dev CSS lacks %s: %s", want, dev)
		}
	}
	for _, want := range []string{"--bg:#0A1422", "--surface:#112038", "--text:#EAF1F8", "--accent:#3EDCB0", "--red:#FF6B6B", "--accent-fill:rgba(62,220,176,"} {
		if !strings.Contains(cc, want) {
			t.Errorf("Control Centre CSS lacks %s: %s", want, cc)
		}
	}
	if !strings.Contains(dev, "color-scheme:dark") || !strings.Contains(Centre.CSS(loadThemeExport(t, filepath.Join(themesDir, "znd-light.json"))), "color-scheme:light") {
		t.Error("the CSS does not set color-scheme from the skin")
	}
	if Dev.CSS(skin.Export{Colors: map[string]string{}}) != "" {
		t.Error("a skin with no colours must give no CSS, so the app keeps its own look")
	}
}

// Every shipped skin keeps the text, muted text, accent and state colours of each app at 4.5 to 1
// on the panel the app draws them on, and the filled button at rest, hovered and pressed.
func TestEveryShippedSkinKeepsContrast(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(themesDir, "*.json"))
	if len(files) < 3 {
		t.Fatalf("expected the three ZND skins in %s, found %d files", themesDir, len(files))
	}
	apps := []struct {
		m              AppMap
		page, otherSel string // otherSel: the block that turns the base palette into the other mode
		baseLight      bool
		pairs          [][3]interface{} // fg var, bg var, minimum
		filled         string
		fillFg, fillBg string
	}{
		{Dev, "../../cmd/burnmon-dev/page.html", `:root[data-theme="light"]`, false,
			[][3]interface{}{{"txt", "bg", 4.5}, {"txt", "panel", 4.5}, {"dim", "panel", 4.5}, {"dim", "bg", 4.5}, {"amber", "panel", 4.5},
				{"red", "panel", 4.5}, {"blu", "panel", 4.5}, {"yel", "panel", 4.5}, {"bd2", "panel", 3.0}},
			".plaintoggle.on", "bg", "amber"},
		{Centre, "../../cmd/controlcentre/page.html", `:root[data-theme="dark"]`, true,
			[][3]interface{}{{"text", "bg", 4.5}, {"text", "surface", 4.5}, {"muted", "surface", 4.5}, {"muted", "bg", 4.5},
				{"accent", "surface", 4.5}, {"red", "surface", 4.5}, {"amber", "surface", 4.5}},
			"button.primary", "surface", "accent"},
	}
	for _, file := range files {
		e := loadThemeExport(t, file)
		for _, a := range apps {
			t.Run(e.Name+"/"+a.m.App, func(t *testing.T) {
				page := readPage(t, a.page)
				tok := map[string]string{}
				for k, v := range tokens(block(t, page, ":root")) {
					tok[k] = v
				}
				if e.Light != a.baseLight { // the skin's mode is the page's other mode
					for k, v := range tokens(block(t, page, a.otherSel)) {
						tok[k] = v
					}
				}
				for k, v := range tokens(a.m.CSS(e)) {
					tok[k] = v
				}
				for _, p := range a.pairs {
					fg, bg, min := p[0].(string), p[1].(string), p[2].(float64)
					r := ratio(resolve(t, "var(--"+fg+")", tok), resolve(t, "var(--"+bg+")", tok))
					if r < min {
						t.Errorf("%s on %s is %.2f:1, want at least %.1f:1", fg, bg, r, min)
					}
				}
				body := block(t, page, a.filled)
				hover, _ := decl(body, "--bm-fill-hover")
				press, _ := decl(body, "--bm-fill-press")
				text := resolve(t, "var(--"+a.fillFg+")", tok)
				for state, fill := range map[string]string{"rest": "var(--" + a.fillBg + ")", "hover": hover, "pressed": press} {
					if r := ratio(text, resolve(t, fill, tok)); r < 4.5 {
						t.Errorf("filled button %s: text on fill is %.2f:1, want at least 4.5:1", state, r)
					}
				}
			})
		}
	}
}
