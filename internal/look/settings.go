package look

import (
	"encoding/json"
	"slices"

	"burnmon/internal/fsutil"
)

// SettingsFile is the one file of the look settings of every app, in the BurnMon
// data folder (%LOCALAPPDATA%\burnmon\look.json on Windows). Its shape:
//
//	{"theme":"system","glass":62,"width":80,"movement":true}
//
// theme: system, light or dark. glass: 52 to 100 percent, 100 is solid; a lower
// value reads as 52, so text stays readable. width: 60, 80 or 100 percent. A
// missing or bad value gives the default.
const SettingsFile = "look.json"

// MinGlass is the most see-through glass the apps show.
const MinGlass = 52

// Settings is the content of SettingsFile.
type Settings struct {
	Theme    string `json:"theme"`
	Glass    int    `json:"glass"`
	Width    int    `json:"width"`
	Movement bool   `json:"movement"`
}

// Alpha is the alpha of a pane for a glass value. Up to 62 it is glass/100.
// Above 62 it runs to 1.06, so at 100 the whole gradient of a pane is solid.
// frame.js has the same formula.
func Alpha(glass int) float64 {
	if glass <= 62 {
		return float64(glass) / 100
	}
	return 0.62 + float64(glass-62)*0.44/38
}

func defaultSettings() Settings {
	return Settings{Theme: "system", Glass: 62, Width: 80, Movement: true}
}

// clean puts the default, or the lowest glass, in place of each bad value.
func clean(s Settings) Settings {
	def := defaultSettings()
	if !slices.Contains([]string{"system", "light", "dark"}, s.Theme) {
		s.Theme = def.Theme
	}
	if s.Glass > 100 {
		s.Glass = def.Glass
	}
	s.Glass = max(s.Glass, MinGlass)
	if !slices.Contains([]int{60, 80, 100}, s.Width) {
		s.Width = def.Width
	}
	return s
}

// LoadSettings reads path. A file that cannot be read gives the defaults.
func LoadSettings(path string) Settings {
	s := defaultSettings()
	data, _, err := fsutil.ReadSettings(path, fsutil.EmptyWait)
	var m map[string]json.RawMessage
	if err != nil || json.Unmarshal(data, &m) != nil {
		return s
	}
	// One key at a time, so one bad value does not lose the others.
	read := func(key string, into any) {
		if raw, ok := m[key]; ok {
			_ = json.Unmarshal(raw, into)
		}
	}
	read("theme", &s.Theme)
	read("glass", &s.Glass)
	read("width", &s.Width)
	read("movement", &s.Movement)
	return clean(s)
}

// SaveSettings writes s into path and leaves the keys it does not know.
func SaveSettings(path string, s Settings) error {
	s = clean(s)
	return fsutil.UpdateJSON(path, fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
		for k, v := range map[string]any{"theme": s.Theme, "glass": s.Glass, "width": s.Width, "movement": s.Movement} {
			raw, err := json.Marshal(v)
			if err != nil {
				return err
			}
			m[k] = raw
		}
		return nil
	})
}
