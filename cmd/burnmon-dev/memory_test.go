//go:build windows || darwin

package main

import (
	"path/filepath"
	"runtime"
	"testing"

	"burnmon/internal/pricing"
	"burnmon/internal/store"
)

func forcedGCs() uint32 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.NumForcedGC
}

// The builds of once a minute read every row. Each gives its memory back to
// Windows at once, so the peak does not stay in the working set.
func TestSlowBuildsReleaseMemory(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := &app{cfg: pricing.Defaults(), initialCollectDone: make(chan struct{})}
	close(a.initialCollectDone)
	for name, build := range map[string]func(){
		"vendor strip":     func() { a.refreshVendorStrip(st) },
		"activity heatmap": func() { a.refreshHeatmap(st) },
	} {
		before := forcedGCs()
		build()
		if forcedGCs() == before {
			t.Errorf("%s: the memory was not released", name)
		}
	}
}
