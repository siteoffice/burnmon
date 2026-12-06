// Package skin reads a Herdr theme file and exports its colours. A skin is one Herdr theme
// file (themes\<name>.json in the Herdr app home); znd skin --json prints its colours by
// Herdr colour name, so BurnMon Dev and the Control Centre can take the same look. The
// package starts no program and makes no network call.
package skin

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

var (
	hexColour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	skinName  = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
)

// Theme is the content of a Herdr theme file: terminal colours and the panel overrides.
type Theme struct {
	Background string            `json:"background"`
	Foreground string            `json:"foreground"`
	Selection  string            `json:"selection"`
	Cursor     string            `json:"cursor"`
	Ansi       []string          `json:"ansi"`
	Colors     map[string]string `json:"colors"`
}

// ParseTheme reads a theme file and refuses what Herdr would refuse: a missing or malformed
// colour, or an ansi list that is not 16 long.
func ParseTheme(b []byte) (Theme, error) {
	var t Theme
	if err := json.Unmarshal(b, &t); err != nil {
		return t, fmt.Errorf("not valid JSON: %w", err)
	}
	for name, v := range map[string]string{"background": t.Background, "foreground": t.Foreground, "selection": t.Selection} {
		if !hexColour.MatchString(v) {
			return t, fmt.Errorf("%s must be #rrggbb, got %q", name, v)
		}
	}
	if t.Cursor != "" && !hexColour.MatchString(t.Cursor) {
		return t, fmt.Errorf("cursor must be #rrggbb, got %q", t.Cursor)
	}
	if len(t.Ansi) != 16 {
		return t, fmt.Errorf("ansi must hold 16 colours, got %d", len(t.Ansi))
	}
	for i, v := range t.Ansi {
		if !hexColour.MatchString(v) {
			return t, fmt.Errorf("ansi[%d] must be #rrggbb, got %q", i, v)
		}
	}
	for k, v := range t.Colors {
		if !hexColour.MatchString(v) {
			return t, fmt.Errorf("colors.%s must be #rrggbb, got %q", k, v)
		}
	}
	return t, nil
}

// Resolved returns every colour of the file by its Herdr colour name: the terminal colours,
// ansi0 to ansi15, and the panel colours the file names in colors.
func (t Theme) Resolved() map[string]string {
	out := map[string]string{"background": t.Background, "foreground": t.Foreground, "selection": t.Selection}
	if t.Cursor != "" {
		out["cursor"] = t.Cursor
	}
	for i, v := range t.Ansi {
		out["ansi"+strconv.Itoa(i)] = v
	}
	for k, v := range t.Colors {
		out[k] = v
	}
	return out
}

// Light reports whether the background is light.
func (t Theme) Light() bool { return luminance(t.Background) > 0.4 }

func rgb(hex string) (r, g, b float64) {
	if !hexColour.MatchString(hex) {
		return 0, 0, 0
	}
	n, _ := strconv.ParseUint(hex[1:], 16, 32)
	return float64(n>>16&255) / 255, float64(n>>8&255) / 255, float64(n&255) / 255
}

func lin(c float64) float64 {
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func luminance(hex string) float64 {
	r, g, b := rgb(hex)
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// Contrast is the WCAG 2 contrast ratio of two #rrggbb colours, 1 to 21.
func Contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Hue is the HSL hue of a colour in degrees, 0 to 360.
func Hue(hex string) float64 {
	r, g, b := rgb(hex)
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := mx - mn
	if d == 0 {
		return 0
	}
	var h float64
	switch mx {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h
}

// Saturation is the HSL saturation of a colour, 0 to 1.
func Saturation(hex string) float64 {
	r, g, b := rgb(hex)
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l := (mx + mn) / 2
	if mx == mn || l == 0 || l == 1 {
		return 0
	}
	return (mx - mn) / (1 - math.Abs(2*l-1))
}

// Export is what znd skin --json prints.
type Export struct {
	Name   string            `json:"name"`
	Source string            `json:"source"` // theme-file, skin-current or missing
	Light  bool              `json:"light"`
	Colors map[string]string `json:"colors"`
	Note   string            `json:"note,omitempty"`
}

type current struct {
	Name   string            `json:"name"`
	Light  bool              `json:"light"`
	Colors map[string]string `json:"colors"`
}

// Read exports the skin name from the Herdr app home: the theme file themes\<name>.json
// first, then skin-current.json when it names the same skin (the file the Station mod
// writes for a preset that has no file). A skin that is in neither gives source "missing"
// and a note in plain words. A name that is not a plain skin name reads nothing.
func Read(appHome, name string) Export {
	e := Export{Name: name, Source: "missing", Colors: map[string]string{}}
	if skinName.MatchString(name) {
		file := filepath.Join(appHome, "themes", name+".json")
		if b, err := os.ReadFile(file); err == nil {
			t, perr := ParseTheme(b)
			if perr != nil {
				e.Note = "The theme file " + file + " cannot be used: " + perr.Error() + ". Fix the file or pick another skin in Herdr."
				return e
			}
			return Export{Name: name, Source: "theme-file", Light: t.Light(), Colors: t.Resolved()}
		}
		if b, err := os.ReadFile(filepath.Join(appHome, "skin-current.json")); err == nil {
			var c current
			if json.Unmarshal(b, &c) == nil && c.Name == name && len(c.Colors) > 0 {
				return Export{Name: name, Source: "skin-current", Light: c.Light, Colors: c.Colors}
			}
		}
	}
	e.Note = "Skin " + name + " has no theme file " + filepath.Join(appHome, "themes", name+".json") +
		" and no skin-current.json for it. Pick a skin in Herdr (dock button Theme), or copy the themes folder to the Herdr app home."
	return e
}
