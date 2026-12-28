package main

import (
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/sections"
	"burnmon/internal/uistyle"
)

// gearHTML is the gear dialog's markup.
func gearHTML(t *testing.T) string {
	t.Helper()
	i := strings.Index(pageHTML, `<div id="secSettings"`)
	j := strings.Index(pageHTML, `<div id="turnPopupOverlay"`)
	if i < 0 || j < i {
		t.Fatal("the gear dialog is not on the page")
	}
	return pageHTML[i:j]
}

// D-G1: four tabs in this order.
func TestGearFourTabs(t *testing.T) {
	g := gearHTML(t)
	if !strings.Contains(g, `role="tablist"`) {
		t.Fatal("no tablist")
	}
	re := regexp.MustCompile(`<button[^>]*role="tab"[^>]*data-gear-tab="([a-z]+)"[^>]*>([A-Za-z]+)`)
	var ids, names []string
	for _, m := range re.FindAllStringSubmatch(g, -1) {
		ids, names = append(ids, m[1]), append(names, m[2])
	}
	if got := strings.Join(ids, ","); got != "layout,controls,lamp,history" {
		t.Errorf("tabs %q, want layout,controls,lamp,history", got)
	}
	if got := strings.Join(names, ","); got != "Layout,Controls,Lamp,History" {
		t.Errorf("tab names %q", got)
	}
	for _, id := range ids {
		if !strings.Contains(g, `data-gear-panel="`+id+`"`) {
			t.Errorf("tab %s has no panel", id)
		}
	}
}

// D-G4: a Save with its own name and a Discard beside it, per tab that stores something.
func TestGearSaveNames(t *testing.T) {
	g := gearHTML(t)
	for tab, name := range map[string]string{"layout": "Save layout", "controls": "Save controls", "lamp": "Save lamp"} {
		if !regexp.MustCompile(`data-gear-save="` + tab + `"[^>]*>` + name + `</button>`).MatchString(g) {
			t.Errorf("tab %s has no %q button", tab, name)
		}
		if !regexp.MustCompile(`data-gear-discard="` + tab + `"[^>]*>Discard</button>`).MatchString(g) {
			t.Errorf("tab %s has no Discard button", tab)
		}
		if !strings.Contains(g, `data-gear-state="`+tab+`"`) {
			t.Errorf("tab %s has no state line", tab)
		}
	}
}

// D-G7: an off Save is aria-disabled, never disabled, so it keeps Tab focus; a click on it does nothing.
func TestGearSaveAriaDisabled(t *testing.T) {
	g := gearHTML(t)
	for _, m := range regexp.MustCompile(`<button[^>]*data-gear-(?:save|discard)="[a-z]+"[^>]*>`).FindAllString(g, -1) {
		if !strings.Contains(m, `aria-disabled="true"`) {
			t.Errorf("%s does not start off with aria-disabled", m)
		}
		if regexp.MustCompile(`\sdisabled[\s>=]`).MatchString(m) {
			t.Errorf("%s uses the disabled attribute", m)
		}
	}
	for _, want := range []string{"function gearIsOff(", "getAttribute('aria-disabled') === 'true'", "function gearSetOff("} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

// The History tab stores nothing, so it has no Save, no Discard and no state line.
// Its acts and fields are all there and none of them is a change.
func TestHistoryTabStoresNothing(t *testing.T) {
	g := gearHTML(t)
	for _, id := range []string{"hist_days", "hist_session", "hist_delete_older", "hist_delete_session", "hist_delete_all", "hist_export", "hist_burn_report", "hist_burn_names", "hist_dir", "hist_since", "hist_until", "hist_label"} {
		m := regexp.MustCompile(`<[a-z]+[^>]*id="` + id + `"[^>]*>`).FindString(g)
		if m == "" {
			t.Fatalf("no element %s", id)
		}
		if !strings.Contains(m, "data-gear-act") {
			t.Errorf("%s stores nothing and must carry data-gear-act: %s", id, m)
		}
		if h := strings.Index(g, `data-gear-panel="history"`); h < 0 || strings.Index(g, m) < h {
			t.Errorf("%s is not inside the History panel", id)
		}
	}
	for _, gone := range []string{`data-gear-save="history"`, `data-gear-discard="history"`, `data-gear-state="history"`} {
		if strings.Contains(g, gone) {
			t.Errorf("the History tab still has %s", gone)
		}
	}
	for _, gone := range []string{"Save history settings", "bdev_hist_fields"} {
		if strings.Contains(pageHTML, gone) {
			t.Errorf("the page still has %q", gone)
		}
	}
	if !strings.Contains(pageHTML, ":not([data-gear-act])") {
		t.Error("the change count does not leave out the acts")
	}
}

// D-G15: the section of several parts is called "Top row", with its parts under it.
func TestLayoutTopRow(t *testing.T) {
	var top *sections.Pane
	for i := range sections.Panes {
		if sections.Panes[i].ID == "status_row1" {
			top = &sections.Panes[i]
		}
	}
	if top == nil || top.Label != "Top row" {
		t.Fatalf("status_row1 label = %+v, want Top row", top)
	}
	if len(top.Parts) < 2 {
		t.Errorf("the Top row holds %d parts, want several", len(top.Parts))
	}
}

// D-G16: the minus sign of a partly-on section has hover text; a hidden pane shows "--".
func TestLayoutMinusTipAndDash(t *testing.T) {
	for _, want := range []string{"var PCT_MINUS_TIP =", `class="pctdash"`, `title="' + PCT_HIDDEN_TIP`, "i.indeterminate"} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if !strings.Contains(pageHTML, `>--</span>`) {
		t.Error("a hidden pane does not show --")
	}
	if !regexp.MustCompile(`PCT_MINUS_TIP[^;]*partly`).MatchString(pageHTML) {
		t.Error("the minus tip does not say the section is partly on")
	}
}

// D-B2 and D-B3 for BurnMon Dev: the page carries the shared block with the five looks, none slower than 100 ms.
func TestRule19Styles(t *testing.T) {
	page := assemblePage("space", "dark")
	if strings.Contains(page, uistyle.Marker) {
		t.Fatal("the marker is still in the served page")
	}
	if !strings.Contains(pageHTML, uistyle.Marker) {
		t.Fatal("page.html lacks the marker of the shared block")
	}
	for _, want := range []string{":hover", ":active", ":focus-visible", `[aria-disabled="true"]`, ":disabled"} {
		if !strings.Contains(page, want) {
			t.Errorf("served page lacks the %s look", want)
		}
	}
	if !strings.Contains(page, "outline:2px solid") {
		t.Error("the focus ring is not 2 px")
	}
	for _, m := range regexp.MustCompile(`transition:[^;}]*?(\d+)ms`).FindAllStringSubmatch(uistyle.Buttons, -1) {
		if len(m[1]) > 2 && m[1] != "100" {
			t.Errorf("transition %sms over 100 ms", m[1])
		}
	}
}
