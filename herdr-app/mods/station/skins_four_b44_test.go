package station

// Run B44, turn B44.2 (spec 2026-12-13-herdr-skins-four): the skins blueprint, hi-vis, orbit and comic.
// No JavaScript runs here: theme files, the token file and rules.json are read as data, main.js as source.

import (
	"encoding/json"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var b44Skins = []string{"znd-dark", "znd-light", "arcade", "afterhours", "blueprint", "hi-vis", "orbit", "comic"}

type b44Theme struct {
	Background string            `json:"background"`
	Foreground string            `json:"foreground"`
	Selection  string            `json:"selection"`
	Cursor     string            `json:"cursor"`
	Ansi       []string          `json:"ansi"`
	Colors     map[string]string `json:"colors"`
}

func b44Load(t *testing.T, name string) (b44Theme, map[string]json.RawMessage) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "themes", name+".json"))
	if err != nil {
		t.Fatalf("theme %s: %v", name, err)
	}
	var th b44Theme
	if err := json.Unmarshal(b, &th); err != nil {
		t.Fatalf("theme %s: %v", name, err)
	}
	var top map[string]json.RawMessage
	_ = json.Unmarshal(b, &top)
	return th, top
}

func b44Keys[V any](m map[string]V) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	sort.Strings(k)
	return k
}

// Every theme file carries every key of afterhours.json.
func TestB44ThemeKeySets(t *testing.T) {
	ref, refTop := b44Load(t, "afterhours")
	for _, name := range b44Skins {
		th, top := b44Load(t, name)
		if strings.Join(b44Keys(top), ",") != strings.Join(b44Keys(refTop), ",") {
			t.Errorf("%s top keys = %v, want %v", name, b44Keys(top), b44Keys(refTop))
		}
		if strings.Join(b44Keys(th.Colors), ",") != strings.Join(b44Keys(ref.Colors), ",") {
			t.Errorf("%s colors keys = %v, want %v", name, b44Keys(th.Colors), b44Keys(ref.Colors))
		}
		if len(th.Ansi) != 16 {
			t.Errorf("%s has %d ansi colours, want 16", name, len(th.Ansi))
		}
	}
}

var hexRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func b44Lum(t *testing.T, hex string) float64 {
	t.Helper()
	if !hexRe.MatchString(hex) {
		t.Fatalf("not a #rrggbb colour: %q", hex)
	}
	ch := func(s string) float64 {
		v, _ := strconv.ParseUint(s, 16, 8)
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(hex[1:3]) + 0.7152*ch(hex[3:5]) + 0.0722*ch(hex[5:7])
}

func b44Contrast(t *testing.T, a, b string) float64 {
	la, lb := b44Lum(t, a), b44Lum(t, b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Item 6: body text 7:1, secondary text and the four state words 4.5:1, on the grounds the cards sit on.
func TestB44Contrast(t *testing.T) {
	for _, name := range b44Skins {
		th, _ := b44Load(t, name)
		grounds := map[string]string{"background": th.Background, "canvas": th.Colors["canvas"], "surface": th.Colors["surface"]}
		if name == "blueprint" || name == "hi-vis" || name == "orbit" || name == "comic" {
			// The four new skins also pass on the row grounds (blind check B44.3); the older four predate this run.
			for _, k := range []string{"chrome", "popover", "raised", "hover", "selected"} {
				grounds[k] = th.Colors[k]
			}
		}
		for gn, g := range grounds {
			if c := b44Contrast(t, th.Foreground, g); c < 7 {
				t.Errorf("%s: foreground on %s = %.2f, want >= 7", name, gn, c)
			}
			for _, k := range []string{"muted", "blocked", "working", "done", "idle"} {
				if c := b44Contrast(t, th.Colors[k], g); c < 4.5 {
					t.Errorf("%s: %s on %s = %.2f, want >= 4.5", name, k, gn, c)
				}
			}
		}
	}
}

// Item 2: a state colour is never the accent colour, and the four state colours differ from each other.
func TestB44StateColoursNeverAccent(t *testing.T) {
	for _, name := range []string{"blueprint", "hi-vis", "orbit", "comic"} {
		th, _ := b44Load(t, name)
		seen := map[string]string{}
		for _, k := range []string{"blocked", "working", "done", "idle"} {
			v := strings.ToLower(th.Colors[k])
			if v == strings.ToLower(th.Colors["accent"]) || v == strings.ToLower(th.Colors["solid"]) {
				t.Errorf("%s: state %s equals the accent", name, k)
			}
			if o, dup := seen[v]; dup {
				t.Errorf("%s: state %s equals state %s", name, k, o)
			}
			seen[v] = k
		}
	}
}

type b44Tokens struct {
	Skins map[string]struct {
		Label      string          `json:"label"`
		Radius     float64         `json:"radius"`
		Background json.RawMessage `json:"background"`
	} `json:"skins"`
}

func b44TokenFile(t *testing.T) b44Tokens {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "tokens", "znd.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f b44Tokens
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// Item 3: skin_znd_first holds eight names in order, and every one has its entry in the token file.
func TestB44SkinZndFirstAndTokens(t *testing.T) {
	r := loadSK2Rules(t)
	if strings.Join(r.SkinZndFirst, ",") != strings.Join(b44Skins, ",") {
		t.Errorf("skin_znd_first = %v, want %v", r.SkinZndFirst, b44Skins)
	}
	f := b44TokenFile(t)
	for name, label := range map[string]string{"blueprint": "blueprint", "hi-vis": "hi-vis", "orbit": "orbit", "comic": "comic"} {
		e, ok := f.Skins[name]
		if !ok {
			t.Errorf("token skins lacks %s", name)
			continue
		}
		want := 9.0
		if name == "comic" {
			want = 0
		}
		if e.Label != label || e.Radius != want {
			t.Errorf("token skin %s = label %q radius %v, want %q and %v", name, e.Label, e.Radius, label, want)
		}
	}
}

// Item 5: a background is a gradient of two colours of the skin's own theme, or an image under skins\<name>\.
func TestB44Backgrounds(t *testing.T) {
	f := b44TokenFile(t)
	for _, name := range []string{"blueprint", "hi-vis", "orbit", "comic"} {
		raw := f.Skins[name].Background
		if len(raw) == 0 {
			t.Errorf("skin %s has no background", name)
			continue
		}
		var bg struct {
			Gradient []string `json:"gradient"`
			Angle    float64  `json:"angle"`
			Image    string   `json:"image"`
			Fit      string   `json:"fit"`
		}
		if err := json.Unmarshal(raw, &bg); err != nil {
			t.Errorf("skin %s background: %v", name, err)
			continue
		}
		th, _ := b44Load(t, name)
		if name == "hi-vis" {
			if len(bg.Gradient) != 2 || bg.Image != "" {
				t.Errorf("hi-vis wants a two-colour gradient, got %+v", bg)
				continue
			}
			own := map[string]bool{}
			for _, c := range th.Colors {
				own[strings.ToLower(c)] = true
			}
			for _, c := range bg.Gradient {
				if !own[strings.ToLower(c)] {
					t.Errorf("hi-vis gradient colour %s is not a colour of its theme", c)
				}
			}
			continue
		}
		want := "skins/" + name + "/"
		if !strings.HasPrefix(bg.Image, want) || bg.Fit != "cover" || len(bg.Gradient) != 0 {
			t.Errorf("skin %s background = %+v, want an image under %s with fit cover", name, bg, want)
			continue
		}
		fh, err := os.Open(filepath.Join("..", "..", filepath.FromSlash(bg.Image)))
		if err != nil {
			t.Errorf("skin %s image: %v", name, err)
			continue
		}
		cfg, err := png.DecodeConfig(fh)
		fh.Close()
		if err != nil || cfg.Width < 64 || cfg.Height < 64 {
			t.Errorf("skin %s image is not a PNG of at least 64 px: %v %+v", name, err, cfg)
		}
	}
	for _, name := range []string{"znd-dark", "znd-light", "arcade", "afterhours"} {
		if len(f.Skins[name].Background) != 0 {
			t.Errorf("skin %s has a background; only the four new skins get one", name)
		}
	}
}

type b44Card struct {
	Name, Label string
}

// themeCardsModel is themeCards of main.js: the ZND skins first in the order of first, then the others by name;
// a Herdr theme whose name is also a ZND label reads "<name> (Herdr)".
func themeCardsModel(names []string, first []string, labels map[string]string) []b44Card {
	rank := map[string]int{}
	var zl []string
	for i, n := range first {
		rank[n] = i + 1
		l := labels[n]
		if l == "" {
			l = n
		}
		zl = append(zl, l)
	}
	var zs, rest []string
	for _, n := range names {
		if rank[n] > 0 {
			zs = append(zs, n)
		} else {
			rest = append(rest, n)
		}
	}
	sort.SliceStable(zs, func(i, j int) bool { return rank[zs[i]] < rank[zs[j]] })
	sort.Strings(rest)
	var out []b44Card
	for _, n := range zs {
		l := labels[n]
		if l == "" {
			l = n
		}
		out = append(out, b44Card{n, l})
	}
	for _, n := range rest {
		l := n
		for _, z := range zl {
			if z == n {
				l = n + " (Herdr)"
			}
		}
		out = append(out, b44Card{n, l})
	}
	return out
}

// Item 4: eight ZND skins first, then Herdr's themes by name, the clash labelled.
func TestB44ThemeCardsOrderAndClash(t *testing.T) {
	r := loadSK2Rules(t)
	f := b44TokenFile(t)
	labels := map[string]string{}
	for k, v := range f.Skins {
		labels[k] = v.Label
	}
	names := []string{"paper", "orbit", "ink", "znd-dark", "comic", "graphite", "afterhours", "hi-vis", "blueprint", "arcade", "znd-light", "night"}
	var got []string
	for _, c := range themeCardsModel(names, r.SkinZndFirst, labels) {
		got = append(got, c.Label)
	}
	want := "night,paper,arcade,afterhours,blueprint,hi-vis,orbit,comic,graphite,ink,night (Herdr),paper (Herdr)"
	// "night" and "paper" are labels of znd-dark and znd-light; the Herdr themes of those names carry the clash label.
	if g := strings.Join(got, ","); g != want {
		t.Errorf("order = %s, want %s", g, want)
	}
	src := readFile(t, "main.js")
	body := fnBody(t, src, "function themeCards(")
	for _, need := range []string{"rank[a.name] - rank[b.name]", "localeCompare", `" (Herdr)"`} {
		if !strings.Contains(body, need) {
			t.Errorf("themeCards lacks %q", need)
		}
	}
}

// Item 5, plumbing: a pick sets the skin's background on the root node of the layout, a pick of a skin
// without one writes the theme canvas colour back. main.js holds no colour value (TestSkinPickerSource).
func TestB44PickSkinBackground(t *testing.T) {
	src := readFile(t, "main.js")
	pick := fnBody(t, src, "  async pickSkin(")
	for _, need := range []string{"applySkinBackground(", "this.skinCurrent = name"} {
		if !strings.Contains(pick, need) {
			t.Errorf("pickSkin lacks %q", need)
		}
	}
	bg := fnBody(t, src, "  applySkinBackground(")
	for _, need := range []string{"layout()", `run("layout.set"`, "background", "entry.background", `"canvas"`, "checking()"} {
		if !strings.Contains(bg, need) {
			t.Errorf("applySkinBackground lacks %q", need)
		}
	}
	if !strings.Contains(src, "layout,") && !strings.Contains(src, " layout,") && !strings.Contains(src, ", layout ") {
		t.Error("main.js does not import layout from herdr")
	}
}
