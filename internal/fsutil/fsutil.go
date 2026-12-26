// Package fsutil holds small file helpers shared by the apps.
package fsutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// sleep is the pause between two tries of ReadFileRetry; a test counts it.
var sleep = time.Sleep

// ReadFileRetry reads path, trying again briefly when the read fails for a
// reason other than a missing file. On Windows a read that meets the instant of
// WriteFileAtomic's rename fails with an access error; a caller must not take
// that for a file that cannot be read and fall back to defaults.
func ReadFileRetry(path string) ([]byte, error) {
	var b []byte
	var err error
	for i := 0; i < 20; i++ {
		if b, err = os.ReadFile(path); err == nil || errors.Is(err, fs.ErrNotExist) {
			return b, err
		}
		sleep(5 * time.Millisecond)
	}
	return b, err
}

// WriteFileAtomic writes data to path through a temp file in the same folder
// and a rename, so a concurrent reader sees the old file or the new one and
// never an empty one. The folder must exist. On Windows a rename can fail for
// while another process holds the target open (os.Open does not share delete
// access), so it is retried for about a second: a slow reader, a virus scan or
// the indexer can hold the file for a few hundred milliseconds. The temp file
// is removed on any failure.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	return writeFileAtomic(path, data, perm, nil)
}

// writeFileAtomic is WriteFileAtomic with a check: before, when set, runs in
// front of every rename try, and an error from it ends the write.
func writeFileAtomic(path string, data []byte, perm os.FileMode, before func() error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(data)
	if werr == nil {
		werr = tmp.Sync()
	}
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		os.Remove(tmpName)
		return err
	}
	var rerr error
	for i := 0; i < 20; i++ {
		if before != nil {
			if err := before(); err != nil {
				os.Remove(tmpName)
				return err
			}
		}
		if rerr = os.Rename(tmpName, path); rerr == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	os.Remove(tmpName)
	return rerr
}
