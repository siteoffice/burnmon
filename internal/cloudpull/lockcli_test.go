package cloudpull

import (
	"context"
	"testing"
	"time"

	"burnmon/internal/clilock"
)

// runCLI takes the lock of internal\clilock, the one the agent view poller takes too, so a
// pull and a poll never start claude at once.
func TestRunCLIWaitsForCLILock(t *testing.T) {
	ran := make(chan struct{}, 1)
	r := &Runner{Run: func(ctx context.Context, exe, dir string, args ...string) ([]byte, error) {
		ran <- struct{}{}
		return nil, nil
	}}
	unlock := clilock.Lock()
	go func() { _, _ = r.runCLI(context.Background(), "", "x") }()
	select {
	case <-ran:
		unlock()
		t.Fatal("runCLI ran while the CLI lock was held")
	case <-time.After(200 * time.Millisecond):
	}
	unlock()
	select {
	case <-ran:
	case <-time.After(5 * time.Second):
		t.Fatal("runCLI never ran after the lock was released")
	}
}
