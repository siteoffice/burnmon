//go:build windows || darwin

// station_theme.go saves the "Station starts as" setting. saveDevConfigKey
// here is the only code that writes burnmon-dev.json, and it writes one key
// per call: every other key keeps its value, so a setting this build does not
// know survives. A file that cannot be read or parsed is refused and left as it
// is.
package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"burnmon/internal/fsutil"
)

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
	return fsutil.UpdateJSON(path, fsutil.Options{}, func(m map[string]json.RawMessage, exists bool) error {
		// A first save into the uicheck settings folder starts from the file
		// loadDevConfig reads, so the real file's other keys come along.
		if from := devConfigReadPath(dataDir); !exists && from != path {
			b, seen, err := fsutil.ReadSettings(from, fsutil.EmptyWait)
			if err != nil {
				return err
			}
			if seen.Exists {
				if err := json.Unmarshal(b, &m); err != nil {
					return err
				}
			}
		}
		m[key] = val
		return nil
	})
}
