package rules

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"burnmon/internal/fsutil"
	"burnmon/internal/settings"
)

// Plugin is an enabled Claude Code plugin with a folder on disk. Name is the part of ID before "@".
type Plugin struct {
	ID   string
	Name string
	Dir  string
}

// EnabledPlugins lists the plugins that settings.json enables and whose folder exists, sorted by id. It
// shares the lookup of the guard check (settings.json, installed_plugins.json, the cache folder), so the
// Skills panel keeps no second copy of it.
func EnabledPlugins(claudeDir string) []Plugin {
	c := newCache(claudeDir)
	c.load()
	var out []Plugin
	for id, on := range c.enabled {
		if !on {
			continue
		}
		dir := c.pluginDir(id)
		if dir == "" {
			continue
		}
		name, _, _ := strings.Cut(id, "@")
		out = append(out, Plugin{ID: id, Name: name, Dir: dir})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// DisabledPlugins lists the plugins that settings.json names with false and whose folder exists, sorted by
// id. The Skills panel lists their skills as off, so Enable can still reach them.
func DisabledPlugins(claudeDir string) []Plugin {
	c := newCache(claudeDir)
	c.load()
	var out []Plugin
	for id, on := range c.enabled {
		if on {
			continue
		}
		dir := c.pluginDir(id)
		if dir == "" {
			continue
		}
		name, _, _ := strings.Cut(id, "@")
		out = append(out, Plugin{ID: id, Name: name, Dir: dir})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Wall is one wall: its name and its terms. The terms stay with the caller that matches them; no
// output may print one (the Rules spec, step 5).
type Wall struct {
	Name  string
	Terms []string
}

// WallTerms returns the walls of the rule list that hold at least one term, from the default rules and
// the user's rules.json, the same file and the same lookup Evaluate uses. A rules.json that cannot be read,
// or that is there without a rules list (an empty file, a misspelled key), is an error that names the file
// and the place: the walls are then unknown, and the caller hides every name.
func WallTerms(env Env) ([]Wall, error) {
	var out []Wall
	add := func(rf ruleFile) {
		if rf.Wall != "" && len(rf.Terms) > 0 {
			out = append(out, Wall{Name: rf.Wall, Terms: rf.Terms})
		}
	}
	for _, rf := range defaults() {
		add(rf)
	}
	file, exists, _ := settings.LocateFile(RulesFile, env.ExeDir, env.DataDir)
	if !exists {
		return out, nil
	}
	data, _, err := fsutil.ReadSettings(file, 0)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Rules *[]ruleFile `json:"rules"`
	}
	// The cause is left out: it can quote a value of the file, which may be a term.
	if err := json.Unmarshal(data, &doc); err != nil {
		e := &fsutil.SettingsError{Path: file, Reason: "has a value that cannot be used"}
		var wrong *json.UnmarshalTypeError
		if errors.As(err, &wrong) {
			e.Line, e.Col = fsutil.Position(data, wrong.Offset)
		}
		return nil, e
	}
	if doc.Rules == nil {
		return nil, &fsutil.SettingsError{Path: file, Reason: "has no rules list"}
	}
	for _, rf := range *doc.Rules {
		add(rf)
	}
	return out, nil
}
