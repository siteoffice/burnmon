package pricing

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"

	"burnmon/internal/fsutil"
)

// WriteConfigKey merges value into the named key of the JSON file at path,
// leaving every other key exactly as it was. Both apps use it, so a setting
// saved in one is the same bytes as in the other.
func WriteConfigKey(path, key string, value interface{}) error {
	return WriteConfigKeys(path, map[string]any{key: value})
}

// WriteConfigKeys is WriteConfigKey for several keys, in one save. A missing
// file is made; a file that cannot be read or parsed is refused and left as it
// is (fsutil.UpdateJSON).
func WriteConfigKeys(path string, values map[string]any) error {
	raw := make(map[string]json.RawMessage, len(values))
	for key, value := range values {
		b, err := json.Marshal(value)
		if err != nil {
			return err
		}
		raw[key] = b
	}
	return fsutil.UpdateJSON(path, fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
		maps.Copy(m, raw)
		return nil
	})
}

// ReadCloudPull reads only the cloud_pull switch from the file at path, so an
// app sees a switch the other app flipped without a restart. Missing or
// unreadable means off.
func ReadCloudPull(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var v struct {
		CloudPull bool `json:"cloud_pull"`
	}
	if json.Unmarshal(fsutil.TrimBOM(b), &v) != nil {
		return false
	}
	return v.CloudPull
}

// ReadToolsOff reads only the tools_off list from the file at path: the tools
// that are switched off. A missing file is an empty list. ok is false when the
// file cannot be read or parsed.
func ReadToolsOff(path string) (off []string, ok bool) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, true
	}
	if err != nil {
		return nil, false
	}
	var v struct {
		ToolsOff []string `json:"tools_off"`
	}
	if json.Unmarshal(fsutil.TrimBOM(b), &v) != nil {
		return nil, false
	}
	return v.ToolsOff, true
}
