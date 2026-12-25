package store

import (
	"os"
	"path/filepath"

	"burnmon/internal/fsutil"
)

// DataDirFrom picks the data folder by fsutil.DataDirFrom. BurnMon Dev and the
// Control Centre share this rule; BurnMon keeps its own Windows-only one.
func DataDirFrom(localAppData string, userConfigDir func() (string, error)) string {
	return fsutil.DataDirFrom(localAppData, userConfigDir)
}

// ExeAndDataDir is the folder of the running exe ("" when it is not known) and
// the BurnMon data folder. The read commands look for burnmon.json in both.
func ExeAndDataDir() (exeDir, dataDir string) {
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	return exeDir, DataDirFrom(os.Getenv("LOCALAPPDATA"), os.UserConfigDir)
}
