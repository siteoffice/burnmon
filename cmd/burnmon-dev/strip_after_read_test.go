//go:build windows || darwin

package main

import (
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/schema"
	"burnmon/internal/store"
	"burnmon/internal/vendorstrip"
)

// The strip is built again when the first read ends: what that read added
// shows without waiting for the minute timer.
func TestStripBuiltAgainWhenFirstReadEnds(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := &app{cfg: pricing.Defaults(), initialCollectDone: make(chan struct{})}
	a.refreshVendorStrip(st)
	if n := a.vendorStripCache.Total.Today; n != 0 {
		t.Fatalf("an empty store gave %d tokens today", n)
	}
	if err := st.UpsertEvents([]schema.Event{{Vendor: "anthropic", Agent: "claude-code", SessionID: "s1", RequestID: "r1",
		At: time.Now(), Model: "m", Input: 100, Output: 50}}); err != nil {
		t.Fatal(err)
	}
	close(a.initialCollectDone)
	a.awaitFirstRead(st)
	if n := a.vendorStripCache.Total.Today; n != 150 {
		t.Fatalf("after the first read the strip shows %d tokens today, want 150", n)
	}
}

// A build that started earlier and ends later does not put old numbers back.
func TestStripBuildsDoNotOvertakeEachOther(t *testing.T) {
	a := &app{cfg: pricing.Defaults()}
	calls := make(chan int64, 2)
	calls <- 1
	calls <- 2
	started, release := make(chan struct{}), make(chan struct{})
	a.stripBuild = func(*store.Store, *pricing.Config, time.Time) (vendorstrip.Payload, error) {
		n := <-calls
		if n == 1 {
			close(started)
			<-release
		}
		return vendorstrip.Payload{Total: vendorstrip.Row{Today: n}}, nil
	}
	first, second := make(chan struct{}), make(chan struct{})
	go func() { a.refreshVendorStrip(nil); close(first) }()
	<-started
	go func() { a.refreshVendorStrip(nil); close(second) }()
	select {
	case <-second: // it overtook the first build
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	<-first
	<-second
	if n := a.vendorStripCache.Total.Today; n != 2 {
		t.Fatalf("the strip holds build %d, want the newest, 2", n)
	}
}
