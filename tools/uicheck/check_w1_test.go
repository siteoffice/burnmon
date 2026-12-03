package main

import (
	"testing"
	"time"
)

// w1 judges a start by when the first paint came, not by one shot at a fixed
// moment: a WebView2 first paint that lands between 1.0 s and 2.5 s on this
// laptop is normal, the original bug was 6 s and more of a blank window.
func TestW1JudgeBudget(t *testing.T) {
	budget := 3000 * time.Millisecond
	cases := []struct {
		name    string
		found   bool
		painted bool
		paint   time.Duration
		title   string
		wantErr bool
	}{
		{"fast paint", true, true, 1200 * time.Millisecond, "BurnMon", false},
		{"slow but inside the budget", true, true, 2800 * time.Millisecond, "BurnMon", false},
		{"no window in time", false, false, 0, "", true},
		{"window but still blank", true, false, 0, "BurnMon", true},
		{"painted but not responding", true, true, 1500 * time.Millisecond, "BurnMon (Not Responding)", true},
	}
	for _, c := range cases {
		err := w1Judge(c.found, c.painted, c.paint, c.title, budget)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", c.name, err, c.wantErr)
		}
	}
}

func TestW1DefaultBudgetIs3000ms(t *testing.T) {
	if w1DefaultBudget != 3000*time.Millisecond {
		t.Errorf("w1 default budget = %v, want 3000ms", w1DefaultBudget)
	}
}

// The first launch of a freshly built exe can take over 3 s before any window
// exists (B20f.2 run 1). The wait for the window is longer than the paint
// budget, which counts from the moment the window first shows; 6 s of blank
// still fails.
func TestW1WindowWaitIsLongerThanPaintBudget(t *testing.T) {
	if w1FindBudget != 8000*time.Millisecond {
		t.Errorf("w1 find budget = %v, want 8000ms", w1FindBudget)
	}
	if w1FindBudget <= w1DefaultBudget {
		t.Error("the window wait must be longer than the paint budget")
	}
}

func TestW1PaintDeadlineCountsFromTheWindow(t *testing.T) {
	start := time.Unix(100, 0)
	seen := start.Add(5 * time.Second)
	if got := w1PaintDeadline(start, seen, false, 3*time.Second); !got.Equal(start.Add(8 * time.Second)) {
		t.Errorf("no window yet: deadline %v, want start + find budget", got.Sub(start))
	}
	if got := w1PaintDeadline(start, seen, true, 3*time.Second); !got.Equal(seen.Add(3 * time.Second)) {
		t.Errorf("window seen: deadline %v, want seen + paint budget", got.Sub(start))
	}
}
