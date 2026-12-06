package snapshotwriter_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/clilock"
	"burnmon/internal/snapshotwriter"
)

// R13 of run RA: the agent view poller starts claude under the same one-at-a-time lock as
// the cloud pull, so the two never run two claude processes at once. The runner here points
// at a file that does not exist, so no real claude starts.
func TestClaudeAgentViewWaitsForCLILock(t *testing.T) {
	run := snapshotwriter.ClaudeAgentView(filepath.Join(t.TempDir(), "no-such-claude.exe"))
	unlock := clilock.Lock()
	done := make(chan error, 1)
	go func() {
		_, err := run(context.Background())
		done <- err
	}()
	select {
	case <-done:
		unlock()
		t.Fatal("the agent view runner started while the CLI lock was held")
	case <-time.After(300 * time.Millisecond):
	}
	unlock()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a missing claude binary gave no error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the agent view runner never ran after the lock was released")
	}
}
