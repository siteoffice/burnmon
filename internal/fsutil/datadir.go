package fsutil

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// DataDirFrom picks the data folder: localAppData when set, else the per-user
// config dir (the folder the stores use on macOS), else the temp dir, each
// with "burnmon" added.
func DataDirFrom(localAppData string, userConfigDir func() (string, error)) string {
	if localAppData != "" {
		return filepath.Join(localAppData, "burnmon")
	}
	if dir, err := userConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "burnmon")
	}
	return filepath.Join(os.TempDir(), "burnmon")
}

// DataDir is the BurnMon data folder of this user.
func DataDir() string {
	return DataDirFrom(os.Getenv("LOCALAPPDATA"), os.UserConfigDir)
}

// lockDir holds the lock files. A test binary gets its own folder, so a test
// never writes into the real data folder.
func lockDir() string {
	if testing.Testing() {
		return filepath.Join(os.TempDir(), "burnmon-test-locks")
	}
	return filepath.Join(DataDir(), "locks")
}

// LockPath is the lock file of one settings file. It lies in lockDir and never
// next to the settings file, and every spelling of one file gives the same one.
// The name is lower case on every OS: at worst two files share a lock.
func LockPath(path string) string {
	full, err := filepath.Abs(path)
	if err != nil {
		full = filepath.Clean(path)
	}
	if real, err := filepath.EvalSymlinks(full); err == nil {
		full = real
	} else if dir, err := filepath.EvalSymlinks(filepath.Dir(full)); err == nil {
		full = filepath.Join(dir, filepath.Base(full))
	}
	full = strings.ToLower(full)
	sum := sha256.Sum256([]byte(full))
	return filepath.Join(lockDir(), fmt.Sprintf("%x-%s.lock", sum[:8], filepath.Base(full)))
}
