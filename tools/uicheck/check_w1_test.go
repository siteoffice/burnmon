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

// The budget is one total counted from launch: the window must appear and
// paint inside it (Wilco, 2026-12-04). There is no longer wait for the window.
func TestW1DeadlineCountsFromLaunch(t *testing.T) {
	start := time.Unix(100, 0)
	if got := w1Deadline(start, 3*time.Second); !got.Equal(start.Add(3 * time.Second)) {
		t.Errorf("deadline %v, want start + budget", got.Sub(start))
	}
	if got := w1Deadline(start, 5*time.Second); !got.Equal(start.Add(5 * time.Second)) {
		t.Errorf("override: deadline %v, want start + 5s", got.Sub(start))
	}
}
