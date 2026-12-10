package gitpanel

// Run B27, turn B27.4, blind check F4: the compact panel of Review is on the 22 and 8 grid and reads only while
// the panel column holds Review (rule 21, rule A9 of the cockpit spec).

import (
	"strings"
	"testing"
)

func TestReviewCompactIsOnTheGrid(t *testing.T) {
	m := runJS(t, `
out.max = rules.compact.max_cards;
out.plans = [];
for (let n = 0; n <= rules.compact.max_cards; n++) out.plans.push({ n: n, plan: gridPlan(rules, reviewCompactRows(n)), rows: reviewCompactRows(n) });
out.row = rules.grid.row; out.gap = rules.grid.gap;`)
	row, gap := int(m["row"].(float64)), int(m["gap"].(float64))
	for _, p := range m["plans"].([]interface{}) {
		pm := p.(map[string]interface{})
		n := int(pm["n"].(float64))
		rows := pm["rows"].([]interface{})
		if len(rows) != 3 {
			t.Fatalf("with %d repos the plan has %d children, want 3 (label, card, foot)", n, len(rows))
		}
		for _, c := range pm["plan"].([]interface{}) {
			child := c.(map[string]interface{})
			top, h := int(child["top"].(float64)), int(child["height"].(float64))
			if top%(row+gap) != 0 || (h+gap)%(row+gap) != 0 {
				t.Errorf("%d repos: child %v is not whole grid rows", n, child)
			}
		}
		// The card holds the count line, one row per repo and the button Open review.
		if card := int(rows[1].(float64)); card < n+2 {
			t.Errorf("%d repos need %d card rows, the plan gives %d", n, n+2, card)
		}
	}
	src := readFile(t, "main.js")
	body := src[strings.Index(src, "  renderReviewCompact(cx) {"):]
	body = body[:strings.Index(body, methodEnd)]
	for _, need := range []string{"gridPlan(r, reviewCompactRows(shown.length))", "plan[1].height", "r.grid.row", "overflow_y_scrollbar"} {
		if !strings.Contains(body, need) {
			t.Errorf("renderReviewCompact lacks %q", need)
		}
	}
}

func TestReviewCompactReadsOnlyWhilePanelShowsReview(t *testing.T) {
	m := runJS(t, `
out.on = isShown("review-panel", "review", "terminals");
out.offOtherPanel = isShown("review-panel", "git", "review");
out.offCentre = isShown("review-panel", "waits", "review");`)
	if !asBool(t, m, "on") || asBool(t, m, "offOtherPanel") || asBool(t, m, "offCentre") {
		t.Errorf("the Review compact panel shows only while znd.panel is review: %v", m)
	}
}
