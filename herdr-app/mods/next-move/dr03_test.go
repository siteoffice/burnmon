package nextmove

// Run DR, turn DR.03 (plan C:\ZND\10_holding\04_assets\2026-12-08_dr_plan.md, section 5, test T11): F12,
// the divider between the panel rail and the panel column. The only line a person can drag in the cockpit
// is the one between the work column and the right side; the units column and the rail keep their width.
// Data checks only: no JavaScript runs.

import (
	"encoding/json"
	"testing"
)

type drNode struct {
	ID        string           `json:"id"`
	Type      string           `json:"type"`
	Resizable *bool            `json:"resizable"`
	Size      struct{ Px int } `json:"size"`
	Children  []drNode         `json:"children"`
}

func drFind(n drNode, id string) (drNode, bool) {
	if n.ID == id {
		return n, true
	}
	for _, c := range n.Children {
		if f, ok := drFind(c, id); ok {
			return f, true
		}
	}
	return drNode{}, false
}

func drKidIDs(n drNode) string {
	s := ""
	for i, c := range n.Children {
		if i > 0 {
			s += ","
		}
		s += c.ID
	}
	return s
}

func drFlag(n drNode) string {
	if n.Resizable == nil {
		return "unset"
	}
	if *n.Resizable {
		return "true"
	}
	return "false"
}

func TestDR03T11CockpitDividers(t *testing.T) {
	var top drNode
	if err := json.Unmarshal([]byte(readFile(t, root+"/herdr-app/layouts/groundwork.json")), &top); err != nil {
		t.Fatal(err)
	}
	get := func(id string) drNode {
		n, ok := drFind(top, id)
		if !ok {
			t.Fatalf("node %q is missing", id)
		}
		return n
	}
	cock, main, side := get("cockpit"), get("main"), get("side")
	if cock.Type != "row" || drKidIDs(cock) != "units-col,main" || drFlag(cock) != "false" {
		t.Errorf("cockpit = %s %s resizable %s, want a row of units-col,main that cannot be dragged", cock.Type, drKidIDs(cock), drFlag(cock))
	}
	if main.Type != "row" || drKidIDs(main) != "work,side" || drFlag(main) != "true" {
		t.Errorf("main = %s %s resizable %s, want a row of work,side whose one line can be dragged", main.Type, drKidIDs(main), drFlag(main))
	}
	if side.Type != "row" || drKidIDs(side) != "rail,side-col" || drFlag(side) != "false" || side.Size.Px != 472 {
		t.Errorf("side = %s %s resizable %s px %d, want a fixed row of 472 px with rail,side-col", side.Type, drKidIDs(side), drFlag(side), side.Size.Px)
	}
	if r := get("rail"); r.Size.Px != 72 {
		t.Errorf("rail = %d px, want 72", r.Size.Px)
	}
	if p := get("panels"); p.Size.Px != 0 {
		t.Errorf("panels = %d px, want none: the column takes what the rail leaves", p.Size.Px)
	}
	if u := get("units-col"); u.Size.Px != 190 || drFlag(u) != "false" {
		t.Errorf("units-col = %d px resizable %s, want 190 px that cannot be dragged", u.Size.Px, drFlag(u))
	}
}
