package report

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func rendered(t *testing.T, app bool) string {
	t.Helper()
	render := Render
	if app {
		render = RenderApp
	}
	page, err := render([]byte(`{"surface_labels":{},"agent_labels":{},"sessions":[],"months":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func TestEveryFunctionHasAPlace(t *testing.T) {
	page := rendered(t, false)
	// The ids of section 3 of the plan of run S.
	// The frame makes its own parts at run time, with the ids frameboot.js gives.
	for _, want := range []string{"theme:'btn_theme'", "back:'tab_back'", "menu:'rail'", "f.foot.id = 'foot'"} {
		if !strings.Contains(bootJS, want) {
			t.Errorf("frameboot.js lacks %q", want)
		}
	}
	ids := []string{"stamp", "subtitle", "ch_now", "now_cards", "t_vendorstrip",
		"vs_credits_left", "now_ticker", "turn_drawer_overlay", "turn_drawer_close", "ch_forecast", "now_forecast",
		"h_period", "h_range", "h_vendor", "h_owner", "h_client", "h_totals", "ch_history", "t_history",
		"t_history_unattended", "t_history_clients", "f_q", "t_sessions", "t_prices", "refresh_info",
		"street", "last", "st_strip", "st_why", "st_stand", "lw_graph", "lw_tools"}
	for _, id := range ids {
		if n := strings.Count(page, `id="`+id+`"`); n != 1 {
			t.Errorf("id %q is %d times in the page, want 1", id, n)
		}
	}
	for _, tab := range []string{"street", "last", "sessions", "history", "now", "tools", "about"} {
		if !strings.Contains(page, "page('"+tab+"'") {
			t.Errorf("the menu has no %s", tab)
		}
	}
	// The forecast moved from Now to Will it last.
	if strings.Index(page, `id="ch_forecast"`) < strings.Index(page, `id="last"`) {
		t.Error("the forecast chart is not on Will it last")
	}
}

func TestPageLoadsNothingFromTheInternet(t *testing.T) {
	page := rendered(t, true)
	bad := regexp.MustCompile(`(?i)(<script[^>]+src=|<link[^>]+href=|<img[^>]+src=|url\(|@import)\s*["']?https?:`)
	if m := bad.FindString(page); m != "" {
		t.Errorf("the page loads %q", m)
	}
}

func TestOnlyTheAppPageCarriesThe3D(t *testing.T) {
	app, saved := rendered(t, true), rendered(t, false)
	for _, id := range []string{`id="bm_three"`, `id="bm_base"`} {
		if !strings.Contains(app, id) || strings.Contains(saved, id) {
			t.Errorf("%s must be in the app page only", id)
		}
	}
	for _, page := range []string{app, saved} {
		if !strings.Contains(page, "@font-face") {
			t.Error("no fonts in the page")
		}
		if n := strings.Count(page, "</body>"); n != 1 {
			t.Errorf("</body> is %s times in the page", strconv.Itoa(n))
		}
		for _, marker := range []string{"BM_LOOK_CSS", "BM_LOOK_LIBS", "BM_LOOK_JS"} {
			if strings.Contains(page, marker) {
				t.Errorf("marker %s is left in the page", marker)
			}
		}
	}
}

