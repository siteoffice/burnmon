package forecast

import (
	"testing"
	"time"

	"burnmon/internal/meter"
)

var limitStart = time.Date(2026, 6, 22, 9, 0, 0, 0, time.UTC)

// reading is a week limit with pct used, read after hours of the window.
func reading(pct float64, after time.Duration) meter.Limit {
	return meter.Limit{Pct: pct, ResetsAt: limitStart.Add(WeekWindow.Len).Unix(),
		WrittenAt: limitStart.Add(after).Format(time.RFC3339)}
}

func TestLimitEndBeforeAndAfterReset(t *testing.T) {
	// 50 percent in 2 days: empty after 4 of the 7 days.
	got := LimitEnd(reading(50, 48*time.Hour), WeekWindow, limitStart.Add(48*time.Hour))
	if got.State != LimitEmpty || got.EmptyAt != limitStart.Add(96*time.Hour).Unix() {
		t.Errorf("before the reset: %+v", got)
	}
	// 20 percent in 2 days: 70 percent at the reset, so 30 percent is left.
	got = LimitEnd(reading(20, 48*time.Hour), WeekWindow, limitStart.Add(48*time.Hour))
	if got.State != LimitLasts || got.LeftPct != 30 {
		t.Errorf("after the reset: %+v", got)
	}
}

func TestLimitEndTooEarly(t *testing.T) {
	if got := LimitEnd(reading(5, 11*time.Hour), WeekWindow, limitStart.Add(11*time.Hour)); got.State != LimitEarly {
		t.Errorf("11 hours in: %+v", got)
	}
	if got := LimitEnd(reading(5, 12*time.Hour), WeekWindow, limitStart.Add(12*time.Hour)); got.State == LimitEarly {
		t.Errorf("12 hours in: %+v", got)
	}
}

func TestLimitEndZeroUsed(t *testing.T) {
	if got := LimitEnd(reading(0, 48*time.Hour), WeekWindow, limitStart.Add(48*time.Hour)); got.State != LimitUnused {
		t.Errorf("0 percent: %+v", got)
	}
}

func TestLimitEndAfterTheWindowIsUnknown(t *testing.T) {
	if got := LimitEnd(reading(40, 48*time.Hour), WeekWindow, limitStart.Add(WeekWindow.Len)); got.State != LimitUnknown {
		t.Errorf("reset passed: %+v", got)
	}
}

func TestLimitEndMomentThatIsOver(t *testing.T) {
	// 90 percent after 100 hours: empty after 111 hours. Asked at hour 120.
	got := LimitEnd(reading(90, 100*time.Hour), WeekWindow, limitStart.Add(120*time.Hour))
	if got.State != "passed" || got.EmptyAt >= limitStart.Add(120*time.Hour).Unix() {
		t.Errorf("an old reading: %+v", got)
	}
}
