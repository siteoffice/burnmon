package main

import (
	"strings"
	"testing"
	"time"
)

// History, limits and totals are at most a minute old. A read that takes long
// waits longer, so reading never takes more than a tenth of the time.
func TestReadEveryMinute(t *testing.T) {
	if defaultInterval != time.Minute || minInterval != time.Minute {
		t.Fatalf("default %v, floor %v, want 1 minute", defaultInterval, minInterval)
	}
	for _, c := range []struct{ took, want time.Duration }{
		{0, time.Minute},
		{2 * time.Second, time.Minute},
		{30 * time.Second, 5 * time.Minute},
	} {
		if got := pauseBeforeNextRead(time.Minute, c.took); got != c.want {
			t.Errorf("after a read of %v: %v, want %v", c.took, got, c.want)
		}
	}
	if got := appRebuildNotice(defaultInterval, 4*time.Hour, nil); !strings.Contains(got, "every minute") {
		t.Errorf("notice: %s", got)
	}
}
