package layouts

// Run B49, turn B49.2: the side column of the groundwork layout holds the panels stack and, under it, the fixed
// block dock-world (Station view mini). The rail keeps its full height.

import (
	"encoding/json"
	"os"
	"testing"
)

type node struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Size     map[string]int  `json:"size"`
	Divider  map[string]any  `json:"divider"`
	Content  map[string]any  `json:"content"`
	Children []node          `json:"children"`
	Raw      json.RawMessage `json:"-"`
}

func find(n node, id string) *node {
	if n.ID == id {
		return &n
	}
	for _, c := range n.Children {
		if f := find(c, id); f != nil {
			return f
		}
	}
	return nil
}

func load(t *testing.T) node {
	t.Helper()
	b, err := os.ReadFile("groundwork.json")
	if err != nil {
		t.Fatal(err)
	}
	var root node
	if err := json.Unmarshal(b, &root); err != nil {
		t.Fatal(err)
	}
	return root
}

// The side region is the rail beside a column; the column holds the panels, then dock-world.
func TestSideColumnHoldsPanelsThenDockWorld(t *testing.T) {
	side := find(load(t), "side")
	if side == nil || side.Type != "row" || len(side.Children) != 2 {
		t.Fatalf("side must be a row of the rail and one column, got %+v", side)
	}
	if side.Children[0].ID != "rail" {
		t.Errorf("the rail must come first, got %q", side.Children[0].ID)
	}
	col := side.Children[1]
	if col.Type != "column" || len(col.Children) != 2 || col.Children[0].ID != "panels" || col.Children[1].ID != "dock-world" {
		t.Fatalf("the column must hold panels then dock-world, got %+v", col)
	}
}

// The block is a Station mini view, a fixed px size (22 px head row plus a 16:9 world at 400 px wide) and a
// 1 px line on its top edge (the divider of the column).
func TestDockWorldIsFixedWithATopBorder(t *testing.T) {
	d := find(load(t), "dock-world")
	if d == nil {
		t.Fatal("no dock-world block")
	}
	if d.Type != "block" || d.Content["mod"] != "station" {
		t.Errorf("dock-world must be a station block, got %+v", d.Content)
	}
	props, _ := d.Content["props"].(map[string]any)
	if props["view"] != "mini" {
		t.Errorf("dock-world must show the view mini, got %v", props["view"])
	}
	if d.Size["px"] != 248 {
		t.Errorf("dock-world must be 248 px high, got %v", d.Size)
	}
	// The line on its top edge is the divider of the column above it, the same 1 px line as the left divider.
	col := find(load(t), "side-col")
	if col == nil || col.Divider["width"] != float64(1) || col.Divider["color"] != "border" {
		t.Errorf("the side column needs a 1 px border-colour divider, got %+v", col)
	}
}

// The rail is unchanged: 72 px wide, no height of its own, a block of next-move view rail.
func TestRailIsUnchanged(t *testing.T) {
	r := find(load(t), "rail")
	if r == nil || r.Size["px"] != 72 || r.Content["mod"] != "next-move" {
		t.Fatalf("rail changed: %+v", r)
	}
	if find(load(t), "panels") == nil {
		t.Error("the panels stack is gone")
	}
}
