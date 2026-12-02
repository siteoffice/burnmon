package snapshot

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestWriteWaitsOutAReaderHoldingTheFile: on Windows os.Open does not share
// delete access, so a rename over a file that is open fails with "Access is
// denied" until the reader closes it. Write must wait that out. A holder of
// 300 ms (a slow reader, a virus scan, the indexer) used to outlast the
// retries and TestRunKickWritesAtOnce lost its write.
func TestWriteWaitsOutAReaderHoldingTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := Write(path, Snapshot{}); err != nil {
		t.Fatal(err)
	}
	held, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, func() { held.Close() })
	defer held.Close()

	next := Snapshot{TickSeconds: 42}
	if err := Write(path, next); err != nil {
		t.Fatalf("Write while a reader held the file for 300 ms: %v", err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.TickSeconds != 42 {
		t.Fatalf("file holds tick_seconds %d, want the second write (42)", got.TickSeconds)
	}
}
