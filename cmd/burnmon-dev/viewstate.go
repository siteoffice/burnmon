//go:build windows || darwin

// viewstate.go remembers the view preferences of the page: the theme, the look
// and the view of the scene; sections_view.go keeps the section switches in the same file. It lives in burnmon-dev-view.json next to burnmon-dev.db and
// is written by the app, never by hand and never into burnmon-dev.json, which
// is the user's own config. That file is written one key at a time, by
// saveDevConfigKey (station_theme.go). The page is loaded with
// NavigateToString, whose origin is opaque, so localStorage cannot hold it.
package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"burnmon/internal/fsutil"
)

type viewState struct {
	UITheme   string `json:"ui_theme"`
	Look      string `json:"look"`
	SceneView string `json:"scene_view"`
	Tabs      string `json:"tabs"`
}

// glassTabs are the panel tabs of Glass that the settings can hide and order.
var glassTabs = []string{"totals", "now", "waits", "burn", "activity", "turns", "programs", "todo"}

// tabsOK reports whether v is a list like "waits,-now": the order of the tabs,
// with "-" before a tab that is off, each tab once at most.
func tabsOK(v string) bool {
	seen := map[string]bool{}
	for _, part := range strings.Split(v, ",") {
		id := strings.TrimPrefix(part, "-")
		if !slices.Contains(glassTabs, id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

// loadTabs returns the saved list, or "" for the default.
func loadTabs(dataDir string) string {
	// The tab Tools became Totals; a list saved with it keeps its other choices.
	parts := slices.DeleteFunc(strings.Split(loadView(dataDir).Tabs, ","), func(p string) bool { return strings.TrimPrefix(p, "-") == "tools" })
	if v := strings.Join(parts, ","); tabsOK(v) {
		return v
	}
	return ""
}

func saveTabs(dataDir, v string) error {
	if !tabsOK(v) {
		return fmt.Errorf("tabs %q is not a list of %v", v, glassTabs)
	}
	return fsutil.UpdateJSON(viewStatePath(dataDir), fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
		m["tabs"] = json.RawMessage(strconv.Quote(v))
		return nil
	})
}

// The words each key takes; the first is the default.
var (
	uiThemes   = []string{"dark", "light", "system"}
	looks      = []string{"glass", "classic"}
	sceneViews = []string{"lanes", "crew", "station"}
)

func viewStatePath(dataDir string) string {
	return filepath.Join(dataDir, "burnmon-dev-view.json")
}

// loadView reads the file; a missing or unparsable file is the empty state.
func loadView(dataDir string) viewState {
	var st viewState
	b, err := fsutil.ReadFileRetry(viewStatePath(dataDir))
	if err != nil || json.Unmarshal(fsutil.TrimBOM(b), &st) != nil {
		return viewState{}
	}
	return st
}

// known returns v when it is one of words, else the default.
func known(v string, words []string) string {
	if slices.Contains(words, v) {
		return v
	}
	return words[0]
}

// loadThemeChoice returns the saved theme: "dark", "light" or "system".
func loadThemeChoice(dataDir string) string { return known(loadView(dataDir).UITheme, uiThemes) }

// loadUITheme returns "light" or "dark", for the readers that draw one of the
// two. "system" reads as dark here: only the page can ask the system.
func loadUITheme(dataDir string) string {
	if loadThemeChoice(dataDir) == "light" {
		return "light"
	}
	return "dark"
}

func loadLook(dataDir string) string      { return known(loadView(dataDir).Look, looks) }
func loadSceneView(dataDir string) string { return known(loadView(dataDir).SceneView, sceneViews) }

// saveViewWord writes one key and keeps every other key of the file.
func saveViewWord(dataDir, key, v string, words []string) error {
	if !slices.Contains(words, v) {
		return fmt.Errorf("%s %q is not one of %v", key, v, words)
	}
	// The file also holds the sections choice (sections_view.go); it stays.
	return fsutil.UpdateJSON(viewStatePath(dataDir), fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
		m[key] = json.RawMessage(strconv.Quote(v))
		return nil
	})
}

func saveUITheme(dataDir, theme string) error {
	return saveViewWord(dataDir, "ui_theme", theme, uiThemes)
}
func saveLook(dataDir, look string) error { return saveViewWord(dataDir, "look", look, looks) }
func saveSceneView(dataDir, v string) error {
	return saveViewWord(dataDir, "scene_view", v, sceneViews)
}
