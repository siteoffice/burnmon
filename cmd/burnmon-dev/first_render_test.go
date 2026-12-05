//go:build windows || darwin

package main

import (
	"testing"
	"time"
)

// markFirstRender closes the channel the cloud pull waits on, once, and a
// second call is safe (B20p.2, R2).
func TestMarkFirstRenderClosesOnce(t *testing.T) {
	a := &app{}
	ch := a.firstRenderChan()
	select {
	case <-ch:
		t.Fatal("first render channel is closed before the page rendered")
	default:
	}
	a.markFirstRender()
	a.markFirstRender()
	select {
	case <-ch:
	default:
		t.Fatal("markFirstRender did not close the channel")
	}
}

// The first cloud pull waits for the first render plus the settle time, never
// before (N1.2). The settle time here is 400 ms in place of the real 60 s.
func TestCloudPullReadyWaitsForRenderPlusSettle(t *testing.T) {
	a := &app{}
	ready := a.cloudPullReady(400*time.Millisecond, time.Hour)
	select {
	case <-ready:
		t.Fatal("ready before the first render")
	case <-time.After(600 * time.Millisecond): // longer than the settle time alone
	}
	rendered := time.Now()
	a.markFirstRender()
	select {
	case <-ready:
		t.Fatalf("ready %v after the render, before the settle time", time.Since(rendered))
	case <-time.After(150 * time.Millisecond):
	}
	select {
	case <-ready:
		if d := time.Since(rendered); d < 400*time.Millisecond {
			t.Fatalf("ready %v after the render, want at least 400 ms", d)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("render plus settle time did not release the cloud pull")
	}
}

// A page that never reports a render still releases the pull: the fallback,
// then the same settle time, so it cannot stay off for good.
func TestCloudPullReadyFallbackWhenNoRender(t *testing.T) {
	b := &app{}
	start := time.Now()
	select {
	case <-b.cloudPullReady(100*time.Millisecond, 150*time.Millisecond):
		if d := time.Since(start); d < 250*time.Millisecond {
			t.Fatalf("released after %v, want fallback plus settle (250 ms)", d)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the fallback did not release the cloud pull")
	}
}

// F4 of the N1 blind check: the 60 s after the first render and the 5 minute
// fallback are the numbers the night file names; the tests above use short ones.
func TestCloudPullReadyConstants(t *testing.T) {
	if cloudPullReadyAfter != 60*time.Second {
		t.Errorf("cloudPullReadyAfter = %v, want 60s", cloudPullReadyAfter)
	}
	if cloudPullReadyFallback != 5*time.Minute {
		t.Errorf("cloudPullReadyFallback = %v, want 5m", cloudPullReadyFallback)
	}
}
