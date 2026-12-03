package uistyle

import (
	"strings"
	"testing"
)

// RU.1 (RT-F1): the contrast test of RT.1 listed button classes by hand and missed 13. This
// test finds every button look in the CSS of the three pages itself (hover_cascade_test.go)
// and checks its text on its fill at rest, hovered and pressed, in both themes, at 4.5 to 1
// (rule 19). A translucent or missing fill is drawn over each surface the app puts buttons on.
// The shared block (buttons.css) joins the cascade, so what it does to a hover shows here.
func TestEveryButtonLookContrast(t *testing.T) {
	apps := []struct {
		name, path, dark, light string
		surfaces                []string // tokens a button with no fill of its own sits on
		text                    string   // the page text token, used when a button sets no colour
	}{
		{"Control Centre", "../../cmd/controlcentre/page.html", `:root[data-theme="dark"]`, ":root", []string{"--surface", "--surface2"}, "--text"},
		{"BurnMon", "../report/template.html", ":root", `:root[data-theme="light"]`, []string{"--bg", "--merc-l"}, "--ink"},
		{"BurnMon Dev", "../../cmd/burnmon-dev/page.html", ":root", `:root[data-theme="light"]`, []string{"--panel", "--hdr"}, "--txt"},
	}
	for _, app := range apps {
		t.Run(app.name, func(t *testing.T) {
			page := readPage(t, app.path)
			order := 0
			rules := parseSheet(commentRe.ReplaceAllString(Buttons, ""), &order)
			shared := len(rules)
			rules = append(rules, parseSheet(styleText(page), &order)...)
			looks := looksOf(rules, buttonClasses(page))
			if len(looks) < 3 {
				t.Fatalf("found %d button looks in %s, the reader is broken", len(looks), app.path)
			}

			base := tokens(blocksOf(t, page, ":root"))
			themes := map[string]map[string]string{"dark": {}, "light": {}}
			for _, th := range themes {
				for k, v := range base {
					th[k] = v
				}
			}
			over, sel := "dark", app.dark
			if app.dark == ":root" {
				over, sel = "light", app.light
			}
			for k, v := range tokens(blocksOf(t, page, sel)) {
				themes[over][k] = v
			}

			judged, notJudged := 0, 0
			for _, l := range looks {
				for theme, theTok := range themes {
					for _, state := range []string{"rest", "hover", "pressed"} {
						// A look no rule of the page colours (neither text nor fill) is drawn by the
						// browser's own button style: this test cannot read that, so it is not judged.
						if _, ok := pick(rules[shared:], l, "rest", "color", "background", "background-color"); !ok {
							notJudged++
							continue
						}
						tok := customProps(rules, l, state, theTok)
						fg, ok := pick(rules, l, state, "color")
						if !ok || fg == "inherit" || fg == "currentColor" {
							fg = "var(" + app.text + ")"
						}
						bg, ok := pick(rules, l, state, "background-color", "background")
						if ok {
							if strings.Contains(bg, "gradient") || strings.Contains(bg, "url(") {
								notJudged++
								continue
							}
							bg = splitTop(bg, ' ')[0]
						}
						text, err1 := colorOf(fg, tok, 0)
						fill, err2 := colorOf(bg, tok, 0)
						if err1 != nil || err2 != nil {
							t.Errorf("%s %s, %s theme, %s: colour not read (text %q: %v; fill %q: %v)", app.name, l.name(), theme, state, fg, err1, bg, err2)
							continue
						}
						judged++
						for _, s := range app.surfaces {
							surf, err := colorOf("var("+s+")", tok, 0)
							if err != nil {
								t.Fatalf("surface %s: %v", s, err)
							}
							f := flatten(fill, surf.c)
							r := ratio(flatten(text, f), f)
							if r < 4.5 {
								t.Errorf("%s %s, %s theme, %s: text %s on fill %s over %s is %.2f:1, want at least 4.5:1", app.name, l.name(), theme, state, fg, bg, s, r)
							}
						}
					}
				}
			}
			t.Logf("%s: %d button looks, %d state checks judged, %d not judged", app.name, len(looks), judged, notJudged)
		})
	}
}
