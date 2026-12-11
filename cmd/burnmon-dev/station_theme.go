//go:build windows || darwin

// station_theme.go saves the "Station starts as" setting. saveDevConfigKey
// here is the only code that writes burnmon-dev.json, and it writes one key
// per call: every other key keeps its raw JSON, so a setting this build does
// not know survives. An unparsable file is refused and left as it is.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// renameFile is os.Rename; a test swaps it to prove a failed save leaves the file alone.
var renameFile = os.Rename

// A reader outside the lamp file lock (the 2 s tick, the toast poll, the lamp child process) can hold
// burnmon-dev.json open while a save renames over it; on Windows that fails with "Access is denied". The
// rename is tried again up to renameRetryMax times, renameRetryPause apart, and only for that error.
const renameRetryMax = 5

var renameRetryPause = 20 * time.Millisecond

func renameWithRetry(from, to string) error {
	var err error
	for i := 0; i < renameRetryMax; i++ {
		if err = renameFile(from, to); err == nil || !errors.Is(err, fs.ErrPermission) {
			return err
		}
		if i < renameRetryMax-1 {
			time.Sleep(renameRetryPause)
		}
	}
	return err
}

func saveStationTheme(dataDir, theme string) error {
	if theme != "space" && theme != "site" {
		return fmt.Errorf("station theme %q is not space or site", theme)
	}
	return saveDevConfigKey(dataDir, "station_theme", theme)
}

// saveDevConfigKey sets key to v in burnmon-dev.json and keeps every other key.
func saveDevConfigKey(dataDir, key string, v any) error {
	val, err := json.Marshal(v)
	if err != nil {
		return err
	}
	path := filepath.Join(dataDir, "burnmon-dev.json")
	m := map[string]json.RawMessage{}
	// Read the same file loadDevConfig reads, so a first save into the uicheck
	// settings folder keeps the real file's other keys.
	b, err := os.ReadFile(devConfigReadPath(dataDir))
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("burnmon-dev.json is not valid JSON, not touching it: %w", err)
		}
		if m == nil {
			m = map[string]json.RawMessage{}
		}
	case os.IsNotExist(err):
	default:
		return err
	}
	m[key] = val
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	// Write a temp file in the same directory, then rename it over the target, so a
	// crash mid-write never leaves a half-written burnmon-dev.json.
	tmp, err := os.CreateTemp(dataDir, "burnmon-dev.json.*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(out)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(tmpName)
		return werr
	}
	if err := renameWithRetry(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}
