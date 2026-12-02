package waits

import "testing"

func strVal(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// next_move_rank: a blocked item beats an older your_turn item.
func TestNextMoveRank(t *testing.T) {
	items := []Item{
		{ID: "y-old", Group: GroupYourTurn, AgeSeconds: 9000},
		{ID: "b-new", Group: GroupBlocked, AgeSeconds: 10},
		{ID: "d-old", Group: GroupDone, AgeSeconds: 99999},
	}
	if got := strVal(NextMove(items)); got != "b-new" {
		t.Fatalf("next move = %s, want b-new", got)
	}
}

// next_move_order: two blocked items give the first in ranked order, whatever
// order the caller passes them in.
func TestNextMoveOrder(t *testing.T) {
	items := []Item{
		{ID: "b-light", Group: GroupBlocked, Holds: 1, AgeSeconds: 900},
		{ID: "b-heavy", Group: GroupBlocked, Holds: 3, AgeSeconds: 10},
	}
	if got := strVal(NextMove(items)); got != "b-heavy" {
		t.Fatalf("next move = %s, want b-heavy (holds most)", got)
	}
	ranked := []Item{
		{ID: "a-old", Group: GroupBlocked, Holds: 1, AgeSeconds: 900},
		{ID: "b-new", Group: GroupBlocked, Holds: 1, AgeSeconds: 10},
	}
	if got := strVal(NextMove(ranked)); got != "a-old" {
		t.Fatalf("next move = %s, want a-old (oldest)", got)
	}
}

// next_move_empty: no items give nil, which encodes as JSON null.
func TestNextMoveEmpty(t *testing.T) {
	if got := NextMove(nil); got != nil {
		t.Fatalf("next move of nil = %s, want nil", *got)
	}
	if got := NextMove([]Item{}); got != nil {
		t.Fatalf("next move of empty = %s, want nil", *got)
	}
}

// The function does not reorder the caller's slice.
func TestNextMoveKeepsInput(t *testing.T) {
	items := []Item{{ID: "y", Group: GroupYourTurn}, {ID: "b", Group: GroupBlocked}}
	NextMove(items)
	if items[0].ID != "y" || items[1].ID != "b" {
		t.Fatalf("input reordered: %+v", items)
	}
}
