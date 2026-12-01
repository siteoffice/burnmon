package sections

import (
	"path/filepath"
	"strings"
	"testing"
)

// D-G18: the Layout tab saves its ticks and its percents in one call, one write.
func TestSetLayoutOneWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "view.json")
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}
	cur := Load(path)
	secs := cur.SectionsPctOf(ModeStandard)
	panes := cur.PanesPctOf(ModeStandard)
	panes["burn_30min"] = 25
	panes["vendor_strip"] = 20
	l := Layout{
		Parts: map[string]map[string]bool{ModeStandard: {Todo: false, Waits: true}},
		Pct:   map[string]PctMode{ModeStandard: {Sections: secs, Panes: panes}},
	}
	if err := SetLayout(path, l); err != nil {
		t.Fatal(err)
	}
	got := Load(path)
	if got.OnIn(ModeStandard, Todo) {
		t.Error("the tick of Todo did not reach the file")
	}
	if got.PanesPctOf(ModeStandard)["burn_30min"] != 25 || got.PanesPctOf(ModeStandard)["vendor_strip"] != 20 {
		t.Errorf("the pane numbers did not reach the file: %v", got.PanesPctOf(ModeStandard))
	}
	// Plain was not named: it keeps what it had.
	if got.OnIn(ModePlain, Waits) != cur.OnIn(ModePlain, Waits) {
		t.Error("an unnamed mode changed")
	}
}

// One refused number saves nothing, not even the ticks that came with it.
func TestSetLayoutRefusedSavesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "view.json")
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}
	before := Load(path)
	l := Layout{
		Parts: map[string]map[string]bool{ModeStandard: {Todo: false}},
		Pct:   map[string]PctMode{ModeStandard: {Sections: map[string]int{"status": 90, "sessions_30min": 90}, Panes: map[string]int{}}},
	}
	err := SetLayout(path, l)
	if err == nil || !strings.Contains(err.Error(), "add up") {
		t.Fatalf("want an add-up error, got %v", err)
	}
	after := Load(path)
	if after.OnIn(ModeStandard, Todo) != before.OnIn(ModeStandard, Todo) {
		t.Error("a refused layout still saved a tick")
	}
}

// A tick for a part that does not exist is refused.
func TestSetLayoutUnknownPart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "view.json")
	l := Layout{Parts: map[string]map[string]bool{ModeStandard: {"nope": true}}}
	if err := SetLayout(path, l); err == nil {
		t.Fatal("an unknown part was accepted")
	}
}

// The check runs against the new ticks: a pane whose part is switched off in
// the same call needs no number.
func TestSetLayoutChecksNewTicks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "view.json")
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}
	cur := Load(path)
	secs := cur.SectionsPctOf(ModeStandard)
	delete(secs, "todo")
	l := Layout{
		Parts: map[string]map[string]bool{ModeStandard: {Todo: false}},
		Pct:   map[string]PctMode{ModeStandard: {Sections: secs, Panes: cur.PanesPctOf(ModeStandard)}},
	}
	if err := SetLayout(path, l); err != nil {
		t.Fatal(err)
	}
}
