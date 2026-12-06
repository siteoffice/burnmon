package cloudpull

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// LockPath is ~\.burnmon\cloud-pull.lock: whichever app holds it pulls, so
// burnmon.exe and BurnMon Dev open together still start one CLI at a time.
func LockPath() string { return filepath.Join(home(), ".burnmon", "cloud-pull.lock") }

// Locker is the cross-process lock the apps pass in (snapshotwriter.Lock on
// LockPath): an OS file lock the OS drops when the holding process dies.
type Locker interface {
	TryAcquire(exe string) (bool, error)
	Release() error
}

// Supervisor runs in every app. Each tick it reads the switch; when the switch
// is on and this app holds the lock, it runs one runner pass. When the switch
// is off it lets the lock go and clears a cost-guard stop.
type Supervisor struct {
	On        func() bool // the cloud_pull switch, read fresh
	Lock      Locker
	Exe       string // this app, for the lock's owner text
	StatePath string
	NewRunner func() (*Runner, error)
	// Ready, when set, holds the first tick back until it is closed, so the CLI
	// does not start before the app has painted. Nil means no wait.
	Ready <-chan struct{}
	// After is time.After unless a test swaps it.
	After func(time.Duration) <-chan time.Time
	// Log, when set, gets the waiting, on and off states, and is handed to the runner.
	Log *PullLog

	r      *Runner
	seenOn bool // the switch as the last tick read it
}

// backoffMax is the longest wait after repeated failures.
const backoffMax = 30 * time.Minute

// backoffDelay is the wait before the next tick after fails failures in a
// row: 30 s when none or the first failed, then 1, 2, 4 minutes and so on up
// to 30 minutes. A good tick sets fails back to 0.
func backoffDelay(fails int) time.Duration {
	if fails <= 1 {
		return tickEvery
	}
	d := tickEvery
	for i := 1; i < fails; i++ {
		d *= 2
		if d >= backoffMax {
			return backoffMax
		}
	}
	return d
}

// NewSupervisor builds the supervisor for one app on this computer.
func NewSupervisor(on func() bool, lock Locker) *Supervisor {
	exe, _ := os.Executable()
	return &Supervisor{
		On:        on,
		Lock:      lock,
		Exe:       filepath.Base(exe),
		StatePath: StatePath(),
		NewRunner: NewRunner,
		Log:       &PullLog{Path: LogPath()},
	}
}

// Tick is one supervisor pass.
func (s *Supervisor) Tick(ctx context.Context) error {
	s.seenOn = s.On()
	if !s.seenOn {
		s.r = nil
		s.Log.Note("off", "", time.Now())
		if err := s.Lock.Release(); err != nil {
			return err
		}
		return ClearDisabled(s.StatePath)
	}
	s.Log.Note("on", "", time.Now())
	held, err := s.Lock.TryAcquire(s.Exe)
	if err != nil || !held {
		return err
	}
	if s.r == nil {
		r, err := s.NewRunner()
		if err != nil {
			recordError(s.StatePath, err)
			return err
		}
		if r.Log == nil {
			r.Log = s.Log
		}
		s.r = r
	}
	return s.r.Step(ctx)
}

// countsAsFailure says whether a tick error grows the backoff. The failure of
// one session is not one: the runner already holds that id back for 15 minutes
// and more, and a hot session must not wait behind it.
func countsAsFailure(err error) bool {
	var se sessionError
	return !errors.As(err, &se)
}

// Run ticks every 30 seconds until ctx ends, after Ready when it is set. A
// failing tick makes the wait grow (backoffDelay) so a broken CLI is not
// started every 30 seconds; a good tick brings it back. The wait is spent in
// slices of 30 seconds and the switch is read at each one: a switch that
// changed ends the wait, so a flip in burnmon.exe is seen within 30 seconds
// even in a 30 minute backoff. Errors are in the state file, where the screen
// reads them; onErr may log them.
func (s *Supervisor) Run(ctx context.Context, onErr func(error)) {
	if s.Ready != nil {
		s.Log.Note("waiting", "for the first render plus 60 s", time.Now())
		select {
		case <-ctx.Done():
			return
		case <-s.Ready:
		}
	}
	after := s.After
	if after == nil {
		after = time.After
	}
	fails := 0
	for {
		if err := s.Tick(ctx); err != nil {
			if countsAsFailure(err) {
				fails++
			}
			if onErr != nil {
				onErr(err)
			}
		} else {
			fails = 0
		}
		for left := backoffDelay(fails); left > 0; {
			slice := left
			if slice > tickEvery {
				slice = tickEvery
			}
			select {
			case <-ctx.Done():
				s.Lock.Release()
				return
			case <-after(slice):
			}
			left -= slice
			if left > 0 && s.On() != s.seenOn {
				fails = 0
				break
			}
		}
	}
}
