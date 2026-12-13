package skin

// Run DR, turn DR.07 (run file 2026-12-08, section 5): the skin arcade, finding S3 of the cockpit
// diff (the fill of the main button per skin) and the corner radius each skin sets in the token
// file. Data checks only.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type tokenSkin struct {
	Label  string `json:"label"`
	Radius *int   `json:"radius"`
}

type tokenFile struct {
	RadiusRef int                  `json:"radius_ref"`
	Skins     map[string]tokenSkin `json:"skins"`
}

func loadTokenFile(t *testing.T) tokenFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "herdr-app", "tokens", "znd.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f tokenFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// S3: in night, paper and arcade the main button fill is a saturated colour with readable text on it.
func TestMainButtonFillIsSaturatedInEverySkin(t *testing.T) {
	for _, n := range []string{"znd-dark", "znd-light", "arcade"} {
		c := load(t, n).Resolved()
		if s := Saturation(c["solid"]); s < 0.5 {
			t.Errorf("%s: main button fill %s has saturation %.2f, want at least 0.5", n, c["solid"], s)
		}
		if r := Contrast(c["solid_foreground"], c["solid"]); r < 4.5 {
			t.Errorf("%s: text on the main button is %.2f to 1, want at least 4.5", n, r)
		}
		if c["solid"] == c["surface"] || c["solid"] == c["background"] {
			t.Errorf("%s: the main button fill equals the ground", n)
		}
	}
}

// Skin-Arcade.png: a black ground, an amber main button, a green signal.
func TestArcadeSkinLook(t *testing.T) {
	c := load(t, "arcade").Resolved()
	if c["background"] != "#000000" {
		t.Errorf("arcade background = %s, want black", c["background"])
	}
	if h := Hue(c["solid"]); h < 30 || h > 50 {
		t.Errorf("arcade main button hue %.0f is not amber", h)
	}
	if h := Hue(c["accent"]); h < 100 || h > 140 {
		t.Errorf("arcade accent hue %.0f is not green", h)
	}
}

// The corner radius is a token each skin sets: night 9, paper 9, arcade 0. The picker and the burn
// line name the skins night, paper and arcade; the stock Herdr skins keep their own names.
func TestTokenFileSkinTable(t *testing.T) {
	f := loadTokenFile(t)
	if f.RadiusRef != 9 {
		t.Errorf("radius_ref = %d, want 9 (the radius of the shared style block)", f.RadiusRef)
	}
	want := map[string]struct {
		label  string
		radius int
	}{"znd-dark": {"night", 9}, "znd-light": {"paper", 9}, "arcade": {"arcade", 0}, "afterhours": {"afterhours", 9}}
	for k, w := range want {
		e, ok := f.Skins[k]
		if !ok {
			t.Errorf("skins.%s is missing", k)
			continue
		}
		if e.Label != w.label {
			t.Errorf("skins.%s label = %q, want %q", k, e.Label, w.label)
		}
		if e.Radius == nil || *e.Radius != w.radius {
			t.Errorf("skins.%s radius = %v, want %d", k, e.Radius, w.radius)
		}
	}
	if len(f.Skins) != len(want)+4 { // run B44 adds blueprint, hi-vis, orbit and comic (checked in herdr-app/mods/station)
		t.Errorf("skins table has %d entries, want %d: the stock skins keep their names and the base radius", len(f.Skins), len(want)+4)
	}
}
