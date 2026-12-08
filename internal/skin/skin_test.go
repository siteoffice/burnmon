package skin

// Chain A3, turn SK.2: the three ZND skins are Herdr theme files. A test reads each file and
// proves the contrast of text, muted text, the accent and the four state colours (skins spec
// 2026-12-06, scope 1), and the export that znd skin --json prints (scope 5).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const themesDir = "../../herdr-app/themes"

var shipped = []string{"znd-dark", "znd-light", "afterhours", "arcade"}

func load(t *testing.T, name string) Theme {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(themesDir, name+".json"))
	if err != nil {
		t.Fatalf("theme file %s: %v", name, err)
	}
	th, err := ParseTheme(b)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return th
}

func TestShippedThemesParse(t *testing.T) {
	for _, n := range shipped {
		th := load(t, n)
		if len(th.Ansi) != 16 {
			t.Errorf("%s: %d ansi colours, want 16", n, len(th.Ansi))
		}
	}
	if !load(t, "znd-light").Light() || load(t, "znd-dark").Light() || load(t, "afterhours").Light() || load(t, "arcade").Light() {
		t.Error("only znd-light is a light theme")
	}
}

// Every colour a mod or an app reads is named in the file, so no reader has to derive one.
func TestShippedThemesNameEveryColour(t *testing.T) {
	want := []string{"background", "foreground", "selection", "surface", "canvas", "chrome", "popover", "raised",
		"hover", "selected", "border", "input", "muted", "dim", "accent", "accent_foreground", "solid",
		"solid_foreground", "working", "blocked", "done", "idle", "unknown", "ansi0", "ansi15"}
	for _, n := range shipped {
		got := load(t, n).Resolved()
		for _, k := range want {
			if got[k] == "" {
				t.Errorf("%s names no colour %s", n, k)
			}
		}
	}
}

func TestShippedThemesContrast(t *testing.T) {
	type pair struct{ fg, bg string }
	pairs := []pair{
		{"foreground", "surface"}, {"foreground", "background"}, {"muted", "surface"}, {"muted", "background"},
		{"accent", "surface"}, {"accent", "background"}, {"accent_foreground", "accent"}, {"solid_foreground", "solid"},
		{"blocked", "surface"}, {"working", "surface"}, {"done", "surface"}, {"idle", "surface"},
		{"blocked", "background"}, {"working", "background"}, {"done", "background"}, {"idle", "background"},
	}
	for _, n := range shipped {
		c := load(t, n).Resolved()
		for _, p := range pairs {
			if r := Contrast(c[p.fg], c[p.bg]); r < 4.5 {
				t.Errorf("%s: %s on %s is %.2f to 1, want at least 4.5", n, p.fg, p.bg, r)
			}
		}
	}
}

// The four states keep Herdr's meaning: red needs you, amber working, blue done, grey idle.
func TestStateColoursKeepTheirHue(t *testing.T) {
	for _, n := range shipped {
		c := load(t, n).Resolved()
		if h := Hue(c["blocked"]); h > 20 && h < 340 {
			t.Errorf("%s: blocked hue %.0f is not red", n, h)
		}
		if h := Hue(c["working"]); h < 30 || h > 50 {
			t.Errorf("%s: working hue %.0f is not amber", n, h)
		}
		if h := Hue(c["done"]); h < 200 || h > 230 {
			t.Errorf("%s: done hue %.0f is not blue", n, h)
		}
		if s := Saturation(c["idle"]); s > 0.25 {
			t.Errorf("%s: idle saturation %.2f is not grey", n, s)
		}
		if c["ansi1"] != c["blocked"] || c["ansi3"] != c["working"] || c["ansi4"] != c["done"] {
			t.Errorf("%s: ansi1, ansi3 and ansi4 must equal blocked, working and done", n)
		}
	}
}

func TestParseThemeRefusesBadFiles(t *testing.T) {
	good := `{"background":"#000000","foreground":"#ffffff","selection":"#111111","ansi":["#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#000000","#ffffff"]}`
	if _, err := ParseTheme([]byte(good)); err != nil {
		t.Fatalf("good theme: %v", err)
	}
	for name, bad := range map[string]string{
		"not json":     `{`,
		"bad colour":   strings.Replace(good, `"#111111"`, `"red"`, 1),
		"short ansi":   strings.Replace(good, `"#000000","#ffffff"]`, `"#ffffff"]`, 1),
		"no ground":    strings.Replace(good, `"background":"#000000",`, "", 1),
		"bad override": strings.Replace(good, `"ansi"`, `"colors":{"accent":"blue"},"ansi"`, 1),
	} {
		if _, err := ParseTheme([]byte(bad)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestContrastKnownValues(t *testing.T) {
	if r := Contrast("#000000", "#ffffff"); r < 20.9 || r > 21.1 {
		t.Errorf("black on white = %.2f, want 21", r)
	}
	if r := Contrast("#777777", "#777777"); r != 1 {
		t.Errorf("same colour = %.2f, want 1", r)
	}
}

func writeHome(t *testing.T, files map[string]string) string {
	t.Helper()
	home := t.TempDir()
	for rel, text := range files {
		p := filepath.Join(home, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func themeText(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(themesDir, name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReadFromThemeFile(t *testing.T) {
	home := writeHome(t, map[string]string{"themes/znd-light.json": themeText(t, "znd-light")})
	e := Read(home, "znd-light")
	if e.Name != "znd-light" || e.Source != "theme-file" || !e.Light || e.Note != "" {
		t.Fatalf("export = %+v", e)
	}
	if e.Colors["accent"] != "#0B6B5B" || e.Colors["surface"] != "#FFFFFF" {
		t.Errorf("colours = %v", e.Colors)
	}
}

// A preset Herdr ships has no file; the mod writes its colours to skin-current.json.
func TestReadFromSkinCurrent(t *testing.T) {
	home := writeHome(t, map[string]string{"skin-current.json": `{"name":"graphite","light":false,"colors":{"accent":"#a7b4c6","surface":"#202020"}}`})
	e := Read(home, "graphite")
	if e.Source != "skin-current" || e.Light || e.Colors["accent"] != "#a7b4c6" || e.Note != "" {
		t.Fatalf("export = %+v", e)
	}
	// Another name in skin-current.json is not this skin.
	e = Read(home, "ink")
	if e.Source != "missing" || len(e.Colors) != 0 {
		t.Fatalf("a skin-current for another name was used: %+v", e)
	}
}

func TestReadMissingNamesTheFileInPlainWords(t *testing.T) {
	home := t.TempDir()
	e := Read(home, "moss")
	if e.Source != "missing" || e.Name != "moss" {
		t.Fatalf("export = %+v", e)
	}
	for _, want := range []string{"moss", filepath.Join(home, "themes", "moss.json"), "skin-current.json", "Herdr"} {
		if !strings.Contains(e.Note, want) {
			t.Errorf("note %q lacks %q", e.Note, want)
		}
	}
	if strings.ContainsRune(e.Note, 0x2014) {
		t.Error("note holds an em dash")
	}
}

func TestReadRefusesAPathInTheName(t *testing.T) {
	home := writeHome(t, map[string]string{"secret.json": `{}`})
	for _, n := range []string{"../secret", "a/b", ""} {
		if e := Read(home, n); e.Source != "missing" {
			t.Errorf("name %q read a file: %+v", n, e)
		}
	}
}

func TestExportMarshalsColoursAsObject(t *testing.T) {
	b, _ := json.Marshal(Read(t.TempDir(), "x"))
	if !regexp.MustCompile(`"colors":\{\}`).Match(b) {
		t.Errorf("a missing skin marshals as %s, want colors as an empty object", b)
	}
}

func TestSkinCurrentFormatFromThemes(t *testing.T) {
	// The mod writes {name, light, colors}; Read accepts exactly that.
	th := load(t, "afterhours")
	text, _ := json.Marshal(map[string]any{"name": "afterhours", "light": th.Light(), "colors": th.Resolved()})
	home := writeHome(t, map[string]string{"skin-current.json": string(text)})
	e := Read(home, "afterhours")
	if e.Source != "skin-current" || e.Colors["blocked"] != th.Resolved()["blocked"] {
		t.Errorf("export = %+v", e)
	}
}
