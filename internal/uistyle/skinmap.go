package uistyle

import (
	"fmt"
	"strconv"
	"strings"

	"burnmon/internal/skin"
)

// Mapping reads one CSS variable of a page from the first Herdr colour name in From that the
// skin names. Alpha, when set, makes the value rgba(r,g,b,Alpha) (the soft fills of a page).
type Mapping struct {
	Var   string
	From  []string
	Alpha float64
}

// AppMap is the skin map of one page: the variables a skin sets, the variables that stay as the
// page draws them, and the key of znd.json that opts the app out. TestSkinMapCoversEveryVariable
// keeps Maps and Stays equal to the variables the page declares.
type AppMap struct {
	App           string
	FollowSetting string
	Maps          []Mapping
	Stays         []string
}

// Dev is the map of BurnMon Dev. Amber is the page's accent, so it reads the skin accent; the
// harness hues (green, cyan, magenta) have no Herdr name and stay.
var Dev = AppMap{
	App:           "BurnMon Dev",
	FollowSetting: "theme_follow_burnmon_dev",
	Maps: []Mapping{
		{Var: "--bg", From: []string{"background"}},
		{Var: "--panel", From: []string{"surface"}},
		{Var: "--panel2", From: []string{"raised", "hover"}},
		{Var: "--panel3", From: []string{"chrome", "canvas"}},
		{Var: "--hdr", From: []string{"chrome", "canvas"}},
		{Var: "--bd", From: []string{"border"}},
		{Var: "--bd2", From: []string{"dim"}},
		{Var: "--amber", From: []string{"accent"}},
		{Var: "--amber2", From: []string{"accent"}},
		{Var: "--txt", From: []string{"foreground"}},
		{Var: "--strong", From: []string{"foreground"}},
		{Var: "--dim", From: []string{"muted"}},
		{Var: "--red", From: []string{"blocked"}},
		{Var: "--yel", From: []string{"working"}},
		{Var: "--blu", From: []string{"done"}},
	},
	Stays: []string{"--grn", "--cyn", "--mag", "--mag-dim", "--track", "--dim-btn", "--bm-hover-bg",
		"--bm-fill-hover", "--bm-fill-press", "--sb", "--sb-hover", "--scrim", "--mono"},
}

// Centre is the map of the Control Centre.
var Centre = AppMap{
	App:           "Control Centre",
	FollowSetting: "theme_follow_control_centre",
	Maps: []Mapping{
		{Var: "--bg", From: []string{"background"}},
		{Var: "--surface", From: []string{"surface"}},
		{Var: "--surface2", From: []string{"chrome", "canvas"}},
		{Var: "--desk", From: []string{"canvas", "background"}},
		{Var: "--text", From: []string{"foreground"}},
		{Var: "--muted", From: []string{"muted"}},
		{Var: "--accent", From: []string{"accent"}},
		{Var: "--accent-fill", From: []string{"accent"}, Alpha: 0.12},
		{Var: "--line", From: []string{"border"}},
		{Var: "--line-soft", From: []string{"hover", "border"}},
		{Var: "--amber", From: []string{"working"}},
		{Var: "--amber-fill", From: []string{"working"}, Alpha: 0.12},
		{Var: "--red", From: []string{"blocked"}},
		{Var: "--st-working", From: []string{"working"}},
		{Var: "--st-blocked", From: []string{"blocked"}},
		{Var: "--st-done", From: []string{"done"}},
		{Var: "--st-idle", From: []string{"idle"}},
	},
	Stays: []string{"--font", "--display", "--mono", "--bm-edge", "--bm-hover-bg", "--bm-press-bg",
		"--bm-press-edge", "--bm-seg-hover-bg", "--bm-fill-hover", "--bm-fill-press"},
}

// CSS is the rule that gives a page the colours of a skin: one selector that outranks the page's
// own :root blocks, so it wins in the light and the dark mode alike. A skin that names none of the
// mapped colours gives "", and the page keeps its own look.
func (m AppMap) CSS(e skin.Export) string {
	var decl []string
	for _, x := range m.Maps {
		for _, from := range x.From {
			hex, ok := e.Colors[from]
			if !ok || len(hex) != 7 || hex[0] != '#' {
				continue
			}
			val := hex
			if x.Alpha > 0 {
				n, err := strconv.ParseUint(hex[1:], 16, 32)
				if err != nil {
					continue
				}
				val = fmt.Sprintf("rgba(%d,%d,%d,%s)", n>>16&255, n>>8&255, n&255, strconv.FormatFloat(x.Alpha, 'f', -1, 64))
			}
			decl = append(decl, x.Var+":"+val)
			break
		}
	}
	if len(decl) == 0 {
		return ""
	}
	mode := "dark"
	if e.Light {
		mode = "light"
	}
	return "html:root:root:root{" + strings.Join(decl, ";") + ";color-scheme:" + mode + "}"
}
