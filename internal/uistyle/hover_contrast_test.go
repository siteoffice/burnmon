package uistyle

import (
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// RQ.1 (K1, K2): a hovered or pressed filled button keeps its own text colour, so its fill
// must stay readable under that text. The shared block sets the hover and pressed fill from
// --bm-fill-hover and --bm-fill-press, which a filled button defines in its own rule (a mix
// of its fill with the page text colour: one shade darker in a light theme, lighter in a
// dark theme). These tests read each app's own page, resolve its colour tokens per theme
// and check the text against the hover and pressed fill at 4.5 to 1 (rule 19).

type rgb [3]float64

func hexRGB(t *testing.T, s string) rgb {
	t.Helper()
	if len(s) == 4 && s[0] == '#' { // #rgb
		s = "#" + strings.Repeat(string(s[1]), 2) + strings.Repeat(string(s[2]), 2) + strings.Repeat(string(s[3]), 2)
	}
	if len(s) != 7 || s[0] != '#' {
		t.Fatalf("not a #rrggbb colour: %q", s)
	}
	var out rgb
	for i := range out {
		v, err := strconv.ParseUint(s[1+2*i:3+2*i], 16, 8)
		if err != nil {
			t.Fatalf("bad hex %q: %v", s, err)
		}
		out[i] = float64(v)
	}
	return out
}

func lum(c rgb) float64 {
	ch := func(v float64) float64 {
		v /= 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c[0]) + 0.7152*ch(c[1]) + 0.0722*ch(c[2])
}

func ratio(a, b rgb) float64 {
	la, lb := lum(a), lum(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// splitTop splits s at sep outside any parentheses.
func splitTop(s string, sep byte) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case sep:
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(s[start:]))
}

// resolve evaluates #rrggbb, var(--name) and color-mix(in srgb, A p%, B) against tok.
func resolve(t *testing.T, expr string, tok map[string]string) rgb {
	t.Helper()
	expr = strings.TrimSpace(expr)
	switch {
	case strings.HasPrefix(expr, "#"):
		return hexRGB(t, expr)
	case strings.HasPrefix(expr, "var("):
		args := splitTop(expr[len("var("):len(expr)-1], ',')
		v, ok := tok[strings.TrimPrefix(args[0], "--")]
		if !ok {
			if len(args) < 2 { // no fallback: the real page would draw nothing
				t.Fatalf("token %s is not defined in the theme", args[0])
			}
			return resolve(t, strings.Join(args[1:], ","), tok)
		}
		return resolve(t, v, tok)
	case strings.HasPrefix(expr, "color-mix("):
		args := splitTop(expr[len("color-mix("):len(expr)-1], ',')
		if len(args) != 3 || args[0] != "in srgb" {
			t.Fatalf("unsupported color-mix: %q", expr)
		}
		a := args[1]
		i := strings.LastIndexByte(a, ' ')
		if i < 0 || !strings.HasSuffix(a, "%") {
			t.Fatalf("color-mix needs a percent on the first colour: %q", expr)
		}
		p, err := strconv.ParseFloat(strings.TrimSuffix(a[i+1:], "%"), 64)
		if err != nil {
			t.Fatalf("bad percent in %q", expr)
		}
		p /= 100
		ca, cb := resolve(t, a[:i], tok), resolve(t, args[2], tok)
		var out rgb
		for k := range out {
			out[k] = p*ca[k] + (1-p)*cb[k]
		}
		return out
	}
	t.Fatalf("unsupported colour expression: %q", expr)
	return rgb{}
}

func tokens(block string) map[string]string {
	tok := map[string]string{}
	for _, m := range regexp.MustCompile(`--([\w-]+)\s*:\s*([^;}]+)`).FindAllStringSubmatch(block, -1) {
		tok[m[1]] = strings.TrimSpace(m[2])
	}
	return tok
}

func readPage(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func block(t *testing.T, page, selector string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(selector) + `\s*\{([^}]*)\}`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no %s block in the page", selector)
	}
	return m[1]
}

// blocksOf joins the bodies of every rule whose selector is exactly sel (a page may carry
// several :root blocks).
func blocksOf(t *testing.T, page, sel string) string {
	t.Helper()
	ms := regexp.MustCompile(`(?m)^\s*`+regexp.QuoteMeta(sel)+`\s*\{([^}]*)\}`).FindAllStringSubmatch(page, -1)
	if ms == nil {
		t.Fatalf("no %s block in the page", sel)
	}
	var b strings.Builder
	for _, m := range ms {
		b.WriteString(m[1])
		b.WriteString(";")
	}
	return b.String()
}

func decl(body, name string) (string, bool) {
	m := regexp.MustCompile(`(?:^|[;\s])` + regexp.QuoteMeta(name) + `\s*:\s*([^;}]+)`).FindStringSubmatch(body)
	if m == nil {
		return "", false
	}
	return strings.TrimSpace(m[1]), true
}

// TestSharedHoverKeepsTextColour: the generic hover and pressed rules set no text colour and
// take a filled button's own fill from --bm-fill-hover and --bm-fill-press.
func TestSharedHoverKeepsTextColour(t *testing.T) {
	for _, pseudo := range []string{":hover", ":active"} {
		m := regexp.MustCompile(`\):` + strings.TrimPrefix(pseudo, ":") + `:not[^{]*\{([^}]*)\}`).FindStringSubmatch(Buttons)
		if m == nil {
			t.Fatalf("no generic %s rule in the shared block", pseudo)
		}
		if _, has := decl(m[1], "color"); has {
			t.Errorf("the generic %s rule sets a text colour: %q", pseudo, m[1])
		}
		want := "--bm-fill-" + map[string]string{":hover": "hover", ":active": "press"}[pseudo]
		if !strings.Contains(m[1], "var("+want+",") {
			t.Errorf("the generic %s rule does not read %s: %q", pseudo, want, m[1])
		}
	}
}

// TestFilledButtonContrastPerApp: per app and per theme, the text of every filled button
// holds 4.5 to 1 on its fill at rest, hovered and pressed.
func TestFilledButtonContrastPerApp(t *testing.T) {
	apps := []struct {
		name, path, dark, light string
		filled                  []string // line-start selectors of the filled button rules
	}{
		{"Control Centre", "../../cmd/controlcentre/page.html", `:root[data-theme="dark"]`, ":root", []string{"button.primary"}},
		{"BurnMon", "../report/template.html", ":root", `:root[data-theme="light"]`, []string{"button.act"}},
		{"BurnMon Dev", "../../cmd/burnmon-dev/page.html", ":root", `:root[data-theme="light"]`, []string{".plaintoggle.on"}},
	}
	for _, app := range apps {
		t.Run(app.name, func(t *testing.T) {
			page := readPage(t, app.path)
			// The first :root block of a page is its base palette; a page may also
			// carry a second :root block that only maps the --bm-* names.
			base := block(t, page, ":root")
			themes := map[string]map[string]string{}
			if app.dark == ":root" {
				themes["dark"] = tokens(base)
				themes["light"] = tokens(base)
				for k, v := range tokens(block(t, page, app.light)) {
					themes["light"][k] = v
				}
			} else {
				themes["light"] = tokens(base)
				themes["dark"] = tokens(base)
				for k, v := range tokens(block(t, page, app.dark)) {
					themes["dark"][k] = v
				}
			}
			for _, sel := range app.filled {
				body := block(t, page, sel)
				bg, ok1 := decl(body, "background")
				fg, ok2 := decl(body, "color")
				if !ok1 || !ok2 {
					t.Fatalf("%s: the rule has no background or no color: %q", sel, body)
				}
				states := map[string]string{"rest": bg}
				for name, prop := range map[string]string{"hover": "--bm-fill-hover", "pressed": "--bm-fill-press"} {
					v, ok := decl(body, prop)
					if !ok {
						t.Errorf("%s: the rule does not define %s, so the shared %s fill would hide its text", sel, prop, name)
						continue
					}
					states[name] = v
				}
				for theme, tok := range themes {
					text := resolve(t, fg, tok)
					for state, fill := range states {
						r := ratio(text, resolve(t, fill, tok))
						t.Logf("%s %s %s %s: %.2f:1", app.name, sel, theme, state, r)
						if r < 4.5 {
							t.Errorf("%s %s, %s theme, %s: text on fill is %.2f:1, want at least 4.5:1", app.name, sel, theme, state, r)
						}
					}
				}
			}
		})
	}
}

