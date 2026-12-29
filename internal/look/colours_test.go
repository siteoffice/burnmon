package look

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// hexRatio is the WCAG contrast of two #RRGGBB colours.
func hexRatio(t *testing.T, a, b string) float64 {
	t.Helper()
	lum := func(c string) float64 {
		var sum float64
		for i, w := range []float64{0.2126, 0.7152, 0.0722} {
			v, err := strconv.ParseUint(c[1+2*i:3+2*i], 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			x := float64(v) / 255
			if x <= 0.04045 {
				x /= 12.92
			} else {
				x = math.Pow((x+0.055)/1.055, 2.4)
			}
			sum += w * x
		}
		return sum
	}
	la, lb := lum(a), lum(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// Five chart colours beside the state colours: enough for a shape on a pane in
// both themes, and the violet of tokens enough for text.
func TestChartColours(t *testing.T) {
	block := func(sel string) map[string]string {
		t.Helper()
		i := strings.Index(CSS, sel+"{")
		if i < 0 {
			t.Fatalf("no %s rule", sel)
		}
		rule := CSS[i:]
		rule = rule[:strings.Index(rule, "}")]
		out := map[string]string{}
		for _, m := range regexp.MustCompile(`--(c[1-5]|tok):\s*(#[0-9A-Fa-f]{6})`).FindAllStringSubmatch(rule, -1) {
			out[m[1]] = strings.ToUpper(m[2])
		}
		return out
	}
	for _, theme := range []struct {
		sel, pane string
		want      map[string]string
	}{
		{".kit", "#131E32", map[string]string{"c1": "#18A6BC", "c2": "#73912B", "c3": "#C2408A", "c4": "#A8623A", "c5": "#7C5CE0", "tok": "#A892FF"}},
		{".kit[data-t=light]", "#FAFCFF", map[string]string{"c1": "#0089A3", "c2": "#5F7A1C", "c3": "#B0307A", "c4": "#8F4E28", "c5": "#6B46C9", "tok": "#6B46C9"}},
	} {
		got := block(theme.sel)
		for name, want := range theme.want {
			if got[name] != want {
				t.Errorf("%s --%s = %q, want %s", theme.sel, name, got[name], want)
				continue
			}
			least := 3.0
			if name == "tok" {
				least = 4.5
			}
			if r := hexRatio(t, want, theme.pane); r < least {
				t.Errorf("%s --%s: contrast %.2f, want %.1f", theme.sel, name, r, least)
			}
		}
	}
}
