//go:build windows || darwin

package main

import (
	"testing"
	"time"

	"burnmon/internal/sections"
)

// D-G18 on the Go side of the page: one change carries the ticks and the numbers
// of the Layout tab, and it is saved in one write.
func TestApplyLayoutChange(t *testing.T) {
	dir := t.TempDir()
	cur := loadSections(dir)
	panes := cur.PanesPctOf(sections.ModeStandard)
	panes["burn_30min"] = 20
	panes["vendor_strip"] = 20
	err := applySectionsChange(dir, sectionsChange{Layout: &sections.Layout{
		Parts: map[string]map[string]bool{sections.ModeStandard: {sections.Todo: false}},
		Pct:   map[string]sections.PctMode{sections.ModeStandard: {Sections: cur.SectionsPctOf(sections.ModeStandard), Panes: panes}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := loadSections(dir)
	if got.OnIn(sections.ModeStandard, sections.Todo) || got.PanesPctOf(sections.ModeStandard)["burn_30min"] != 20 {
		t.Errorf("the layout was not saved: todo %v panes %v", got.OnIn(sections.ModeStandard, sections.Todo), got.PanesPctOf(sections.ModeStandard))
	}
}

// A layout is a call of its own: mixing it with another kind is refused.
func TestApplyLayoutChangeAlone(t *testing.T) {
	on := true
	err := applySectionsChange(t.TempDir(), sectionsChange{Layout: &sections.Layout{}, Scrollbar: &on})
	if err == nil {
		t.Fatal("a layout with a scrollbar flag was accepted")
	}
}

// The payload carries the install values, so "Default layout" needs no second copy in the page.
func TestPayloadCarriesDefaults(t *testing.T) {
	p := sectionsPayloadFor(t.TempDir(), "", time.Now())
	d := sections.Default()
	if len(p.Defaults.Standard) == 0 || p.Defaults.Standard[sections.Todo] != d.Standard[sections.Todo] {
		t.Errorf("defaults missing or wrong: %v", p.Defaults.Standard)
	}
	if p.Defaults.PanesPct[sections.ModeStandard]["burn_30min"] == 0 {
		t.Errorf("default pane numbers missing: %v", p.Defaults.PanesPct)
	}
}
