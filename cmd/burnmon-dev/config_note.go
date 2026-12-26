//go:build windows || darwin

package main

import (
	"errors"
	"io/fs"
	"os"
	"time"

	"burnmon/internal/pricing"
	"burnmon/internal/sections"
)

// fileStamp is what tells that a file has not changed since it was read.
type fileStamp struct {
	mod  time.Time
	size int64
}

// configFails reports whether the burnmon.json at path is there and does not
// load. No file is no mistake.
func configFails(path string) bool {
	_, err := pricing.Load(path)
	return err != nil && !errors.Is(err, fs.ErrNotExist)
}

// configNotes is one line for each of burnmon.json, burnmon-dev.json and
// burnmon-dev-view.json that has a mistake, empty (never nil) when none has.
// A burnmon.json that did not load at the start and loads now becomes the
// config. It runs on the window thread every few seconds, so a file that has
// not changed since it loaded is not read again.
func (a *app) configNotes(setDir string) []string {
	notes := []string{}
	check := func(path string, load func() error, then func() string) {
		info, err := os.Stat(path)
		if err == nil {
			stamp := fileStamp{info.ModTime(), info.Size()}
			if seen, ok := a.cfgSeen[path]; ok && seen == stamp {
				return
			}
			defer func() {
				// A mistake is not remembered: a file that could not be read
				// keeps its stamp when it becomes readable.
				if err != nil {
					delete(a.cfgSeen, path)
					return
				}
				if a.cfgSeen == nil {
					a.cfgSeen = map[string]fileStamp{}
				}
				a.cfgSeen[path] = stamp
			}()
		}
		if err = load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
			notes = append(notes, err.Error()+". "+then())
		}
	}

	const defaults = "BurnMon Dev uses the defaults until the file is right"
	check(a.cloudCfgPath, a.reloadConfig, a.configThen)
	check(devConfigReadPath(setDir), func() error {
		_, err := readDevConfig(setDir)
		return err
	}, func() string {
		return "Until the file is right, the notification and lamp settings are at their defaults. " +
			"retention_days, microsoft_todo_enabled, refresh_ms and station_theme are read only at start: " +
			"restart BurnMon Dev after the repair"
	})
	view := viewStatePath(setDir)
	check(view, func() error {
		_, err := sections.LoadErr(view)
		return err
	}, func() string { return defaults })
	return notes
}

// configThen says what runs while burnmon.json has a mistake. The cloud pull
// reads its switch from the file itself (pricing.ReadCloudPull): off for a file
// that does not parse, still on for a mistake elsewhere in it. The controls
// copy the config at the start.
func (a *app) configThen() string {
	pull := "the Cowork (Cloud) pull is off"
	if pricing.ReadCloudPull(a.cloudCfgPath) {
		pull = "the Cowork (Cloud) pull stays on"
	}
	if !a.cfgBad {
		return "BurnMon Dev keeps the settings it started with, and " + pull
	}
	return "BurnMon Dev uses the defaults until the file is right, and " + pull +
		". The controls read the file only at start: restart BurnMon Dev after the repair"
}

// reloadConfig loads burnmon.json. While cfg holds the defaults of a file that
// did not load, a file that loads takes their place.
func (a *app) reloadConfig() error {
	cfg, err := pricing.Load(a.cloudCfgPath)
	if err != nil || !a.cfgBad {
		return err
	}
	a.mu.Lock()
	a.cfg = cfg
	a.mu.Unlock()
	a.cfgBad = false
	return nil
}
