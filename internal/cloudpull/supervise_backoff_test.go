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

// countLock wraps a Locker and counts TryAcquire (one per switched-on tick)
// and Release calls, with the virtual clock reading at each.
type countLock struct {
	Locker
	clock    *time.Duration
	acquires []time.Duration
	releases []time.Duration
}

func (l *countLock) TryAcquire(exe string) (bool, error) {
	l.acquires = append(l.acquires, *l.clock)
	return l.Locker.TryAcquire(exe)
}

func (l *countLock) Release() error {
	l.releases = append(l.releases, *l.clock)
	return l.Locker.Release()
}

// virtualAfter returns an After that moves a virtual clock by each wait and
// answers at once; at total it cancels and then answers never, so Run ends
// without one more tick.
func virtualAfter(clock *time.Duration, total time.Duration, cancel func(), hook func(now time.Duration)) func(time.Duration) <-chan time.Time {
	return func(d time.Duration) <-chan time.Time {
		*clock += d
		if hook != nil {
			hook(*clock)
		}
		if *clock >= total {
			cancel()
			return make(chan time.Time)
		}
		c := make(chan time.Time, 1)
		c <- time.Now()
		return c
	}
}

// A runner that keeps failing is not started every 30 s: the gaps between
// ticks grow, and one good tick brings them back to 30 s.
func TestSupervisorRunBacksOffAfterFailures(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "cloud-pull.lock")
	on := true
	s, _, r := newTestSupervisor(t, lock, &on)
	var clock time.Duration
	cl := &countLock{Locker: s.Lock, clock: &clock}
	s.Lock = cl
	var starts int
	s.NewRunner = func() (*Runner, error) {
		starts++
		if starts <= 4 {
			return nil, errors.New("cloudpull: claude failed")
		}
		return r, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.After = virtualAfter(&clock, 510*time.Second, cancel, nil)
	s.Run(ctx, nil)
	want := []time.Duration{
		30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, // four failures
		30 * time.Second, // success resets; the sixth wait is cut by the cancel at 510 s
	}
	if len(cl.acquires) != len(want)+1 {
		t.Fatalf("tick times %v, want %d ticks", cl.acquires, len(want)+1)
	}
	for i, w := range want {
		if got := cl.acquires[i+1] - cl.acquires[i]; got != w {
			t.Fatalf("gap %d = %v, want %v (ticks %v)", i, got, w, cl.acquires)
		}
	}
}

// B20p.3 F3: while the supervisor waits out a long backoff the switch is still
// read every 30 s, so a switch turned off in burnmon.exe frees the lock and
// clears the wait within 30 s, not after up to 30 minutes.
func TestSupervisorSeesSwitchOffDuringBackoff(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "cloud-pull.lock")
	on := true
	s, _, _ := newTestSupervisor(t, lock, &on)
	var clock time.Duration
	cl := &countLock{Locker: s.Lock, clock: &clock}
	s.Lock = cl
	s.NewRunner = func() (*Runner, error) { return nil, errors.New("cloudpull: claude failed") }
	ctx, cancel := context.WithCancel(context.Background())
	// The 4 minute wait after the third failure runs from 3m30 to 7m30; the
	// switch goes off at 5m.
	s.After = virtualAfter(&clock, 10*time.Minute, cancel, func(now time.Duration) {
		if now >= 5*time.Minute {
			on = false
		}
	})
	s.Run(ctx, nil)
	var seen time.Duration = -1
	for _, rel := range cl.releases {
		if rel > 5*time.Minute && (seen < 0 || rel < seen) {
			seen = rel
		}
	}
	if seen < 0 || seen > 5*time.Minute+30*time.Second {
		t.Fatalf("switch off at 5m was seen at %v (releases %v), want within 30 s", seen, cl.releases)
	}
}

// A switch turned on while the supervisor waits out a backoff ticks within
// 30 s, and the wait starts from 30 s again.
func TestSupervisorTicksSoonWhenSwitchTurnsOnDuringBackoff(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "cloud-pull.lock")
	on := false
	s, _, r := newTestSupervisor(t, lock, &on)
	var clock time.Duration
	cl := &countLock{Locker: s.Lock, clock: &clock}
	s.Lock = cl
	_ = r
	s.NewRunner = func() (*Runner, error) { return nil, errors.New("cloudpull: claude failed") }
	ctx, cancel := context.WithCancel(context.Background())
	s.After = virtualAfter(&clock, 3*time.Minute, cancel, func(now time.Duration) {
		if now >= 70*time.Second {
			on = true
		}
	})
	s.Run(ctx, nil)
	if len(cl.acquires) == 0 || cl.acquires[0] > 70*time.Second+30*time.Second {
		t.Fatalf("switch on at 70 s first ticked at %v", cl.acquires)
	}
}

// B20p.3 F4: a failure of one session is already held back by the runner's own
// per-id retry (15 min and more), so it must not also grow the supervisor's
// backoff. The real shape is errors.Join(sessionError, state save error).
func TestSessionErrorDoesNotCountAsSupervisorFailure(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"plain", errors.New("claude failed"), true},
		{"session", sessionError{errors.New("Couldn't load the history of cloud session")}, false},
		{"session joined with save", errors.Join(sessionError{errors.New("exit status 1")}, nil), false},
		{"session joined with a save error", errors.Join(sessionError{errors.New("exit status 1")}, errors.New("disk")), false},
		{"cost stop", ErrCost, true},
	}
	for _, c := range cases {
		if got := countsAsFailure(c.err); got != c.want {
			t.Errorf("%s: countsAsFailure = %v, want %v", c.name, got, c.want)
		}
	}
}
