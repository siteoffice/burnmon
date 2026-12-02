package waits

// NextMove is the one rule for the next move: the first item of the highest
// group (blocked, then your_turn, then done) in ranked order, or nil when
// nothing waits. It ranks a copy, so the caller's order does not matter and is
// not changed. Every screen and every command reads this rule (UI rule 16).
func NextMove(items []Item) *string {
	if len(items) == 0 {
		return nil
	}
	ents := make([]entry, len(items))
	for i, it := range items {
		ents[i] = entry{it: it}
	}
	rank(ents)
	id := ents[0].it.ID
	return &id
}
