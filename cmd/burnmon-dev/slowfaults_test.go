//go:build windows || darwin

package main

import (
	"errors"
	"time"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/pricing"
	"burnmon/internal/store"
)

// Rule 20, rows BD11 and BD12 (run B20): a vendor strip or activity build
// error is kept as words for the page, and a good build clears it.
func TestSlowFaultsKeptAndCleared(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	a := &app{cfg: pricing.Defaults()}
	a.refreshVendorStrip(st)
	if f := a.slowFaults(); f["vendor_strip"] != "" || f["activity"] != "" {
		t.Fatalf("a working store gave faults %v", f)
	}
	st.Close() // every later read fails
	a.refreshVendorStrip(st)
	a.refreshHeatmap(st)
	f := a.slowFaults()
	for _, k := range []string{"vendor_strip", "activity"} {
		if !strings.Contains(f[k], "store") {
			t.Errorf("%s fault %q does not name the store", k, f[k])
		}
	}
}

// Rule 20, row BD18 (run B20): a cloud pull supervisor error shows on screen
// while it keeps happening (it ticks every 30 s) and goes when it stops.
func TestCloudPullFaultShowsThenExpires(t *testing.T) {
	a := &app{}
	a.noteCloudPullErr(errors.New("claude: not found"), time.Now())
	f := a.slowFaults()
	if !strings.Contains(f["cloud_pull"], "claude: not found") || !strings.Contains(f["cloud_pull"], "Claude Code") {
		t.Fatalf("cloud pull fault %q lacks the cause or the action", f["cloud_pull"])
	}
	a.noteCloudPullErr(errors.New("claude: not found"), time.Now().Add(-3*time.Minute))
	if f := a.slowFaults(); f["cloud_pull"] != "" {
		t.Fatalf("an old cloud pull error still shows: %q", f["cloud_pull"])
	}
}
