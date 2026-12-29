package look

import (
	"encoding/json"
	"slices"

	"burnmon/internal/fsutil"
)

// SettingsFile is the one file of the look settings, in the BurnMon data folder
// (%LOCALAPPDATA%\burnmon\look.json on Windows). Its shape:
//
//	{"theme":"dark","glass":62,"width":80,"movement":true}
//
// theme: system, light or dark. glass: 20 to 100 percent, 100 is solid.
// width: 60, 80 or 100 percent. A missing or bad value gives the default.
const SettingsFile = "look.json"

// Settings is the content of SettingsFile. Theme is "" while the file names
// none; the page then keeps the theme it has.
type Settings struct {
	Theme    string `json:"theme"`
	Glass    int    `json:"glass"`
	Width    int    `json:"width"`
	Movement bool   `json:"movement"`
}

func defaultSettings() Settings { return Settings{Glass: 62, Width: 80, Movement: true} }

// clean puts the default in place of each bad value.
func clean(s Settings) Settings {
	def := defaultSettings()
	if !slices.Contains([]string{"system", "light", "dark"}, s.Theme) {
		s.Theme = ""
	}
	if s.Glass < 20 || s.Glass > 100 {
		s.Glass = def.Glass
	}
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
		set := map[string]any{"glass": s.Glass, "width": s.Width, "movement": s.Movement}
		if s.Theme != "" {
			set["theme"] = s.Theme
		}
		for k, v := range set {
			raw, err := json.Marshal(v)
			if err != nil {
				return err
			}
			m[k] = raw
		}
		return nil
	})
}
