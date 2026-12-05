package cloudpull

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// A failing pull backs off 30 s, 1, 2, 4 minutes up to 30 minutes, and a
// success starts the count again (B20p.2, R2).
func TestBackoffDelay(t *testing.T) {
	want := []time.Duration{
		30 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute,
		4 * time.Minute, 8 * time.Minute, 16 * time.Minute, 30 * time.Minute, 30 * time.Minute,
	}
	for fails, w := range want {
		if got := backoffDelay(fails); got != w {
			t.Errorf("backoffDelay(%d) = %v, want %v", fails, got, w)
		}
	}
	if got := backoffDelay(500); got != 30*time.Minute {
		t.Errorf("backoffDelay(500) = %v, want the 30 minute cap", got)
	}
}

// Run starts the CLI nothing before Ready is closed, so the first paint of the
// app never competes with a claude process.
func TestSupervisorRunWaitsForReady(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "cloud-pull.lock")
	on := true
	s, _, _ := newTestSupervisor(t, lock, &on)
	var reads atomic.Int32
	s.On = func() bool { reads.Add(1); return true }
	ready := make(chan struct{})
	s.Ready = ready
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx, nil); close(done) }()

	time.Sleep(200 * time.Millisecond)
	if n := reads.Load(); n != 0 {
		t.Fatalf("the supervisor ticked %d times before Ready", n)
	}
	close(ready)
	deadline := time.Now().Add(5 * time.Second)
	for reads.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if reads.Load() == 0 {
		t.Fatal("the supervisor never ticked after Ready")
	}
	cancel()
	<-done
}

// A runner that keeps failing is not started every 30 s: the waits grow, and
// one good tick brings them back to 30 s.
func TestSupervisorRunBacksOffAfterFailures(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "cloud-pull.lock")
	on := true
	s, _, r := newTestSupervisor(t, lock, &on)
	var starts int
	s.NewRunner = func() (*Runner, error) {
		starts++
		if starts <= 4 {
			return nil, errors.New("cloudpull: claude failed")
		}
		return r, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	var waits []time.Duration
	s.After = func(d time.Duration) <-chan time.Time {
		waits = append(waits, d)
		if len(waits) == 6 {
			cancel()
		}
		c := make(chan time.Time, 1)
		c <- time.Now()
		return c
	}
	s.Run(ctx, nil)
	want := []time.Duration{
		30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, // four failures
		30 * time.Second, 30 * time.Second, // success resets
	}
	if len(waits) != len(want) {
		t.Fatalf("waits %v, want %v", waits, want)
	}
	for i := range want {
		if waits[i] != want[i] {
			t.Fatalf("waits %v, want %v", waits, want)
		}
	}
}
