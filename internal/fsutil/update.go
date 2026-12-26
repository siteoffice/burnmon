package fsutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"burnmon/internal/filelock"
)

// Options changes how UpdateFile treats one save.
type Options struct {
	// Expect, when set, is the file a preview showed. Any other state on disk is refused.
	Expect *Seen
}

var (
	// ErrBusy is the refusal when another program keeps the lock of a settings file.
	ErrBusy = errors.New("another ZND program is saving this file, try again")
	// ErrChanged is the refusal when the file is not the one Options.Expect showed.
	ErrChanged = errors.New("the file changed since you looked")

	errStartAgain = errors.New("the file changed during the save")
)

const (
	lockWait    = 2 * time.Second
	lockPoll    = 10 * time.Millisecond
	updateTries = 4
)

// beforeCheck runs between the change and the first look at the disk; a test
// writes to the file there. It is nil in production.
var beforeCheck func(path string)

// UpdateFile is the writer of a settings file. Under the lock of the file it
// reads it by the rule of ReadSettings, hands the bytes to change, keeps the old
// file as <path>.prev and renames the new one into place. It refuses, and writes
// nothing, when the file cannot be read, is read-only or is not the expected one,
// and when change fails or gives something else than a JSON object. A symbolic
// link stays a link: its target gets the new bytes.
//
// change gets the bytes without a byte order mark ("{}" for an empty file, nil
// when !exists) and returns the new file. It runs again when the file changed on
// disk during the save.
//
// The lock holds back only programs that take it. A program that ignores it can
// still write between the last check and the rename; the operating systems offer
// no way to close that gap.
func UpdateFile(path string, opts Options, change func(old []byte, exists bool) ([]byte, error)) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return refusal(path, err)
	}
	target, err := resolveTarget(path)
	if err != nil {
		return refusal(path, err)
	}
	// After MkdirAll: LockPath resolves links only in a folder that exists.
	lock := filelock.NewLock(LockPath(path))
	if err := acquire(lock); err != nil {
		return refusal(path, err)
	}
	defer lock.Release()

	for range updateTries {
		if err = updateOnce(path, target, opts, change); !errors.Is(err, errStartAgain) {
			break
		}
	}
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errStartAgain):
		err = errors.New("the file keeps changing while it is saved, try again")
	}
	if strings.Contains(err.Error(), target) {
		return refusal(target, err)
	}
	return refusal(path, err)
}

// UpdateJSON is UpdateFile for a change of single keys: change edits m in place
// and the keys it does not touch keep their value. m is never nil.
func UpdateJSON(path string, opts Options, change func(m map[string]json.RawMessage, exists bool) error) error {
	return UpdateFile(path, opts, func(old []byte, exists bool) ([]byte, error) {
		m := map[string]json.RawMessage{}
		if exists {
			if err := json.Unmarshal(old, &m); err != nil {
				return nil, err
			}
		}
		if err := change(m, exists); err != nil {
			return nil, err
		}
		var out bytes.Buffer
		enc := json.NewEncoder(&out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(m); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	})
}

// updateOnce is one try of UpdateFile, under the lock. errStartAgain means that
// the file on disk is no longer the one that was read.
func updateOnce(path, target string, opts Options, change func([]byte, bool) ([]byte, error)) error {
	data, seen, err := ReadSettings(target, EmptyWait)
	if err != nil {
		return err
	}
	if e := opts.Expect; e != nil && (e.Exists != seen.Exists || !bytes.Equal(e.Raw, seen.Raw)) {
		return ErrChanged
	}
	mode := newFileMode(target)
	if seen.Exists {
		info, err := os.Stat(target)
		if errors.Is(err, fs.ErrNotExist) {
			return errStartAgain
		}
		if err != nil {
			return err
		}
		if mode = info.Mode().Perm(); mode&0o200 == 0 {
			return fmt.Errorf("%s is read-only", target)
		}
	}
	// A copy, so a change that works in place leaves seen as it was read.
	next, err := change(bytes.Clone(data), seen.Exists)
	if err != nil {
		return err
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(next, &object); err != nil || object == nil {
		return errors.New("the new content is not a JSON object")
	}
	if seen.Exists && bytes.Equal(next, data) {
		return nil
	}
	if beforeCheck != nil {
		beforeCheck(target)
	}
	// What .prev held before this try, to put back when the save fails.
	var prevWas []byte
	kept, prevThere := false, false
	err = writeFileAtomic(target, next, mode, func() error {
		if changedSince(target, seen) {
			return errStartAgain
		}
		if !kept && seen.Exists {
			b, err := ReadFileRetry(path + ".prev")
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			prevWas, prevThere = b, err == nil
			if err := writeFileAtomic(path+".prev", seen.Raw, mode, nil); err != nil {
				return err
			}
			kept = true
		}
		if changedSince(target, seen) {
			return errStartAgain
		}
		return nil
	})
	if err != nil && kept {
		// Best effort: the error of the save is the one to report.
		if prevThere {
			_ = writeFileAtomic(path+".prev", prevWas, mode, nil)
		} else {
			_ = os.Remove(path + ".prev")
		}
	}
	return err
}

// changedSince reports whether the file is no longer as seen. A file that cannot
// be read counts as changed: the next try reads it and says why.
func changedSince(path string, seen Seen) bool {
	raw, err := ReadFileRetry(path)
	if errors.Is(err, fs.ErrNotExist) {
		return seen.Exists
	}
	return err != nil || !seen.Exists || !bytes.Equal(raw, seen.Raw)
}

// resolveTarget is the file a save of path writes: the end of its symbolic links.
// A link that leads nowhere is refused, because the rename would replace the link.
func resolveTarget(path string) (string, error) {
	target, err := filepath.EvalSymlinks(path)
	if err == nil {
		return target, nil
	}
	if info, lerr := os.Lstat(path); lerr == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%s is a symbolic link that cannot be followed: %w", path, err)
	}
	return path, nil
}

func acquire(lock *filelock.Lock) error {
	deadline := time.Now().Add(lockWait)
	for {
		ok, err := lock.TryAcquire(filepath.Base(os.Args[0]))
		if ok || err != nil {
			return err
		}
		if time.Now().After(deadline) {
			return ErrBusy
		}
		time.Sleep(lockPoll)
	}
}

// newFileMode keeps a new file in the data folder to its user.
func newFileMode(path string) os.FileMode {
	abs := func(p string) string {
		if full, err := filepath.Abs(p); err == nil {
			return full
		}
		return p
	}
	rel, err := filepath.Rel(abs(DataDir()), abs(path))
	if err == nil && filepath.IsLocal(rel) {
		return 0o600
	}
	return 0o644
}

// refusal names the file once and says that it is as it was.
func refusal(path string, err error) error {
	if strings.Contains(err.Error(), path) {
		return fmt.Errorf("%w: nothing was changed", err)
	}
	return fmt.Errorf("%s: %w: nothing was changed", path, err)
}
