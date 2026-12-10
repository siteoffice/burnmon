package snapshotwriter

import (
	"os"
	"path/filepath"

	"burnmon/internal/filelock"
)

// Owner, Lock, NewLock and ReadOwner live in internal\filelock, which the
// Git reader shares. These names keep the writer's callers unchanged.
type Owner = filelock.Owner

type Lock = filelock.Lock

func NewLock(path string) *Lock { return filelock.NewLock(path) }

func ReadOwner(path string) (Owner, error) { return filelock.ReadOwner(path) }

// DefaultLockPath is %USERPROFILE%\.burnmon\snapshot.lock, next to
// snapshot.json.
func DefaultLockPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".burnmon", "snapshot.lock"), nil
}