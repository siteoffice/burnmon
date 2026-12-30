package report

import (
	"os"
	"strings"
	"testing"
)

// History and Now keep one colour, so their legends show no equal squares: the
// name of a tool shows on hover and in the table. Now keeps the one legend entry
// that is not a bar, the switch of the cost line.
func TestLegendsHaveNoSquares(t *testing.T) {
	b, err := os.ReadFile("template.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	part := func(from, to string) string {
		t.Helper()
		i := strings.Index(page, from)
		if i < 0 {
			t.Fatalf("no %q in template.html", from)
		}
		j := strings.Index(page[i:], to)
		if j < 0 {
			t.Fatalf("no %q after %q", to, from)
		}
		return page[i : i+j]
	}
	hist := part("charts.history = new Chart(", "catch(e){")
	if !strings.Contains(hist, "legend:{display:false}") {
		t.Error("the History chart still draws a legend")
	}
	if !strings.Contains(hist, "stateColour('done')") && !strings.Contains(page, "backgroundColor: stateColour('done')") {
		t.Error("the History chart lost its one colour")
	}
	now := part("charts.now = new Chart(", "onClick: nowChartOnClick")
	if !strings.Contains(now, "yAxisID === 'cost'") {
		t.Error("the Now legend does not keep the cost line only")
	}
	// The switch is a line with words, never an empty square that is struck through.
	for _, want := range []string{"usePointStyle:true", "item.hidden = false", "click to show"} {
		if !strings.Contains(now, want) {
			t.Errorf("the Now legend entry lacks %q", want)
		}
	}
}
