package fsutil

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestWriteFileAtomicWaitsOutAReaderHoldingTheFile: on Windows os.Open does not
// share delete access, so a rename over a file that is open fails with "Access
// is denied" until the reader closes it. WriteFileAtomic must wait that out. A
// holder of 300 ms (a slow reader, a virus scan, the indexer) used to outlast
// its retries and the write was lost.
func TestWriteFileAtomicWaitsOutAReaderHoldingTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.json")
	if err := WriteFileAtomic(path, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	held, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, func() { held.Close() })
	defer held.Close()

	if err := WriteFileAtomic(path, []byte("second"), 0o644); err != nil {
		t.Fatalf("WriteFileAtomic while a reader held the file for 300 ms: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "second" {
		t.Fatalf("file holds %q, %v; want the second write", got, err)
	}
}

// A save whose rename never succeeds must leave .prev as it was: the older copy,
// or none.
func TestUpdateFileFailedRenameKeepsPrev(t *testing.T) {
	for _, older := range []string{`{"older":1}`, ""} {
		p := filepath.Join(t.TempDir(), "a.json")
		put(t, p, `{"a":1}`)
		if older != "" {
			put(t, p+".prev", older)
		}
		held, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		err = UpdateFile(p, Options{}, give(`{"a":2}`))
		held.Close()
		if err == nil {
			t.Fatal("want an error while the file is held open")
		}
		holds(t, p, `{"a":1}`)
		if older != "" {
			holds(t, p+".prev", older)
		} else {
			absent(t, p+".prev")
		}
		noTemp(t, filepath.Dir(p))
	}
}

// A reader that does not let go for the whole save: the save gives up, the file
// is as it was and no temp file stays.
func TestUpdateFileGivesUpOnAHeldFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"a":1}`)
	held, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err := UpdateFile(p, Options{}, give(`{"a":2}`)); err == nil {
		t.Fatal("want an error while the file is held open")
	}
	holds(t, p, `{"a":1}`)
	noTemp(t, filepath.Dir(p))
}
