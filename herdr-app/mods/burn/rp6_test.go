package burn

import (
	"strings"
	"testing"
)

// F6: a collector result stays current until the next run, started min_interval_ms after
// the last one ended, can have finished (min_interval_ms plus the collector bound).
// The test model in mod_test.go (header) holds the numbers; main.js must use the same.
func TestRP6CollectorWindowCoversNextRun(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "function windowSec(")
	if i < 0 {
		t.Fatal("windowSec not found")
	}
	body := src[i : i+400]
	if !strings.Contains(body, "min_interval_ms") || !strings.Contains(body, "timeout_ms") {
		t.Error("the collector window does not add the collector bound to min_interval_ms")
	}
}
