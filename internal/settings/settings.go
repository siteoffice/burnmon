// Package settings holds every ZND setting that znd.json carries: its key,
// allowed values, default and help line, in one table. znd answer, znd settings
// show and znd settings set all read through it, so no two readers can parse one
// key in two ways (UI standard rule 16). It starts no program, makes no network
// call and imports neither controlsenv nor any window code.
package settings

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/fsutil"
)

// FileName is the settings file, next to the znd exe or in the BurnMon data folder.
const FileName = "znd.json"

// Value is one allowed value and the label a screen shows for it.
type Value struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Setting is one row of the table. Needs is a catalog id, or empty.
type Setting struct {
	Key     string  `json:"key"`
	Title   string  `json:"title"`
	Group   string  `json:"group"`
	Values  []Value `json:"values"`
	Default string  `json:"default"`
	Help    string  `json:"help"`
	Needs   string  `json:"-"`
	// Pattern, when set, replaces the fixed list: a value is allowed when it matches.
	// The scene key names a scene folder, so it has a pattern and an empty Values list.
	Pattern *regexp.Regexp `json:"-"`
}

const (
	idGate       = "gate_without_snapshot"
	idHerdr      = "theme_follow_herdr"
	idBurnmonDev = "theme_follow_burnmon_dev"
	idCentre     = "theme_follow_control_centre"
	idScene      = "scene"
	idSkin       = "skin"
	idAgentsList = "agents_list"
	idSceneLight = "scene_light"
	idPlanWeeks  = "plan_weeks"
	idDockWorld  = "world_in_dock"
	idBrowserFps = "browser_fps"
)

// sceneName is the name of a scene folder: 1 to 40 of a-z, 0-9 and a hyphen.
var sceneName = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

var themeValues = []Value{{"follow", "Follow"}, {"opt_out", "Opt out"}}

var table = []Setting{
	{Key: idGate, Title: "Answer without a snapshot", Group: "Gates",
		Values:  []Value{{controls.GateRefuse, "Refuse"}, {controls.GateForemanRead, "Read Foreman"}},
		Default: controls.GateRefuse, Help: "Without a current snapshot: refuse, or ask Foreman first."},
	{Key: idHerdr, Title: "Herdr follows the theme", Group: "Theme",
		Values: themeValues, Default: "follow", Help: "Herdr takes the current ZND theme, or keeps its own.", Needs: "skin-packs"},
	{Key: idBurnmonDev, Title: "BurnMon Dev follows the theme", Group: "Theme",
		Values: themeValues, Default: "follow", Help: "BurnMon Dev takes the current ZND theme, or keeps its own.", Needs: "skin-packs"},
	{Key: idCentre, Title: "Control Centre follows the theme", Group: "Theme",
		Values: themeValues, Default: "follow", Help: "The Control Centre takes the current ZND theme, or keeps its own.", Needs: "skin-packs"},
	{Key: idScene, Title: "Station scene", Group: "Theme",
		Values: []Value{}, Pattern: sceneName, Default: "building-site-v2", Help: "The room the Station draws: the name of a scene folder."},
	{Key: idSkin, Title: "Skin", Group: "Theme",
		Values: []Value{}, Pattern: sceneName, Default: "znd-dark", Help: "The colours of Herdr and the apps: the name of a Herdr theme file."},
	{Key: idSceneLight, Title: "Scene light", Group: "Theme",
		Values:  []Value{{"auto", "Follow the clock"}, {"day", "Day"}, {"night", "Night"}},
		Default: "auto", Help: "A scene with a day and a night look: by the clock, or always one."},
	{Key: idDockWorld, Title: "Small world", Group: "Theme",
		Values:  []Value{{"show", "Show"}, {"hide", "Hide"}},
		Default: "show", Help: "The small world at the foot of the right pane, shown or hidden."},
	{Key: idAgentsList, Title: "Agents list", Group: "Cockpit",
		Values:  []Value{{"own", "Own list"}, {"herdr", "Herdr's list"}},
		Default: "own", Help: "The list under the units: our own, or Herdr's own agents block."},
	{Key: idGitRead, Title: "Git reading", Group: "Git",
		Values:  []Value{{"off", "Off"}, {"local", "Local git only"}, {"github", "Git and GitHub"}},
		Default: "local", Help: "Off reads no repo. Local runs git. GitHub also runs gh."},
	{Key: idPlanWeeks, Title: "Planning horizon", Group: "Plan",
		Values:  []Value{{"2", "2 weeks"}, {"4", "4 weeks"}},
		Default: "2", Help: "The Plan view shows two or four weeks, each as its seven days."},
	{Key: idBrowserFps, Title: "Browser frame rate", Group: "Browser",
		Values:  []Value{{"5", "5 per second"}, {"15", "15 per second"}, {"max", "As fast as it can"}},
		Default: "15", Help: "Most pictures per second the Browser panel draws.", Needs: "browser"},
}

// Table returns a copy of the table, in screen order.
func Table() []Setting { return append([]Setting(nil), table...) }

// Find returns the setting for a key.
func Find(key string) (Setting, bool) {
	for _, s := range table {
		if s.Key == key {
			return s, true
		}
	}
	return Setting{}, false
}

// Allowed reports whether v is one of the setting's values.
func (s Setting) Allowed(v string) bool {
	if s.Pattern != nil {
		return s.Pattern.MatchString(v)
	}
	for _, a := range s.Values {
		if a.Value == v {
			return true
		}
	}
	return false
}

// AllowedList is the values joined for an error text: "refuse or foreman_read".
func (s Setting) AllowedList() string {
	if s.Pattern != nil {
		return "a name of 1 to 40 characters from a-z, 0-9 and -"
	}
	var out []string
	for _, a := range s.Values {
		out = append(out, a.Value)
	}
	return strings.Join(out, " or ")
}

// Entry is one setting as show reports it. Raw is set only when the file holds
// a value that is not allowed (or not a string); Current is then the default.
type Entry struct {
	Setting
	Current string `json:"current"`
	Valid   bool   `json:"valid"`
	Raw     string `json:"raw,omitempty"`
	Active  bool   `json:"active"`
	// Set is true when the file holds a non-empty string value for the key (a pick), false for a default.
	Set bool `json:"set"`
}

// Report is the output of znd settings show --json.
type Report struct {
	File       string  `json:"file"`
	Exists     bool    `json:"exists"`
	Modified   string  `json:"modified"`
	SecondFile string  `json:"second_file"`
	Settings   []Entry `json:"settings"`
}

// Entry returns the report row for a key, or the zero Entry.
func (r Report) Entry(key string) Entry {
	for _, e := range r.Settings {
		if e.Key == key {
			return e
		}
	}
	return Entry{}
}

// Locate finds the file znd reads: next to the exe first (exeDir "" skips that
// tier), then in dataDir. file is where a change goes: the first file that
// exists, else dataDir\znd.json. second is another existing file that is
// ignored, or "".
func Locate(exeDir, dataDir string) (file string, exists bool, second string) {
	return LocateFile(FileName, exeDir, dataDir)
}

// LocateFile is Locate for another file of the same two folders, for example rules.json: the
// same lookup, so one rule decides where every ZND file lives.
func LocateFile(name, exeDir, dataDir string) (file string, exists bool, second string) {
	var found []string
	dirs := []string{dataDir}
	if exeDir != "" {
		dirs = []string{exeDir, dataDir}
	}
	for _, d := range dirs {
		p := filepath.Join(d, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return filepath.Join(dataDir, name), false, ""
	case 1:
		return found[0], true, ""
	}
	return found[0], true, found[1]
}

// ReadObject reads a settings file as a JSON object, by the rule of
// fsutil.ReadSettings; it also returns the bytes of the file as they are. An
// error names the file and wraps fs.ErrNotExist when there is none.
func ReadObject(path string) (map[string]json.RawMessage, []byte, error) {
	data, seen, err := fsutil.ReadSettings(path, 0)
	if err != nil {
		return nil, seen.Raw, err
	}
	if !seen.Exists {
		return nil, nil, fmt.Errorf("%s: %w", path, fs.ErrNotExist)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, seen.Raw, fmt.Errorf("%s: %w", path, err)
	}
	return obj, seen.Raw, nil
}

// Show reads the settings for znd settings show. catalogPath is the Herdr app
// home catalog.json, read only to decide active; "" or a file that cannot be
// read makes every row with a needs part inactive. No file gives every default.
// A file that is not a JSON object is an error that names it.
func Show(exeDir, dataDir, catalogPath string) (Report, error) {
	file, exists, second := Locate(exeDir, dataDir)
	r := Report{File: file, Exists: exists, SecondFile: second}
	var obj map[string]json.RawMessage
	if exists {
		var err error
		if obj, _, err = ReadObject(file); err != nil {
			return r, err
		}
		if fi, err := os.Stat(file); err == nil {
			r.Modified = fi.ModTime().UTC().Format(time.RFC3339)
		}
	}
	ids := catalogIDs(catalogPath)
	for _, s := range table {
		e := Entry{Setting: s, Current: s.Default, Valid: true, Active: s.Needs == "" || ids[s.Needs]}
		if raw, ok := obj[s.Key]; ok {
			var v string
			switch err := json.Unmarshal(raw, &v); {
			case err != nil:
				e.Valid, e.Raw = false, strings.TrimSpace(string(raw))
			case v == "":
				// An empty value gives the default, as LoadZndConfig reads it.
			case s.Allowed(v):
				e.Current, e.Set = v, true
			default:
				e.Valid, e.Raw = false, v
			}
		}
		r.Settings = append(r.Settings, e)
	}
	return r, nil
}

// catalogIDs reads the ids of a catalog.json list. Any problem gives none.
func catalogIDs(path string) map[string]bool {
	ids := map[string]bool{}
	if path == "" {
		return ids
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ids
	}
	var rows []struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(b, &rows) != nil {
		return ids
	}
	for _, r := range rows {
		ids[r.ID] = true
	}
	return ids
}
