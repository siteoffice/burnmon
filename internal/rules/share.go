package rules

import (
	"sort"
	"strings"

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
// the user's rules.json, the same file and the same lookup Evaluate uses.
func WallTerms(env Env) []Wall {
	var out []Wall
	add := func(rf ruleFile) {
		if rf.Wall != "" && len(rf.Terms) > 0 {
			out = append(out, Wall{Name: rf.Wall, Terms: rf.Terms})
		}
	}
	for _, rf := range defaults() {
		add(rf)
	}
	if file, exists, _ := settings.LocateFile(RulesFile, env.ExeDir, env.DataDir); exists {
		if user, err := readUser(file); err == nil {
			for _, rf := range user {
				add(rf)
			}
		}
	}
	return out
}
