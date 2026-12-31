package store

import (
	"path/filepath"
	"sync"
	"testing"
)

// Two apps that start on an empty computer open the same new store at once:
// each of them waits for the other, and none gives "database is locked".
func TestOpenNewStoreTogether(t *testing.T) {
	for round := 0; round < 10; round++ {
		path := filepath.Join(t.TempDir(), "burnmon.db")
		var wg sync.WaitGroup
		errs := make(chan error, 6)
		for i := 0; i < cap(errs); i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				s, err := Open(path)
				if err == nil {
					err = s.Close()
				}
				errs <- err
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
		}
	}
}
