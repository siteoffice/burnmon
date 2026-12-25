//go:build windows || darwin

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/pricing"
	"burnmon/internal/store"
)

// noteRig is an app whose three settings files live in one temp folder.
func noteRig(t *testing.T) (*app, string) {
	t.Helper()
	fakeAppDataDir(t)
	t.Setenv(settingsDirEnv, "")
	dir := t.TempDir()
	return &app{cloudCfgPath: filepath.Join(dir, "burnmon.json")}, dir
}

func writeNoteFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// oneNote fails unless there is exactly one note and it holds every part.
func oneNote(t *testing.T, notes []string, parts ...string) {
	t.Helper()
	if len(notes) != 1 {
		t.Fatalf("notes = %q, want one", notes)
	}
	for _, want := range parts {
		if !strings.Contains(notes[0], want) {
			t.Errorf("note %q lacks %q", notes[0], want)
		}
	}
}

func TestConfigNotes(t *testing.T) {
	const defaults = "BurnMon Dev uses the defaults until the file is right"
	t.Run("missing and right files", func(t *testing.T) {
		a, dir := noteRig(t)
		check := func() {
			t.Helper()
			body, err := json.Marshal(sectionsPayload{ConfigNotes: a.configNotes(dir)})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), `"config_notes":[]`) {
				t.Errorf("payload = %s", body)
			}
		}
		check()
		writeNoteFile(t, dir, "burnmon.json", `{"cloud_pull":true}`)
		writeNoteFile(t, dir, "burnmon-dev.json", `{"refresh_ms":2000}`)
		writeNoteFile(t, dir, "burnmon-dev-view.json", `{"ui_theme":"light"}`)
		check()
	})
	t.Run("burnmon.json broken at the start", func(t *testing.T) {
		a, dir := noteRig(t)
		p := writeNoteFile(t, dir, "burnmon.json", "{\n  \"a\": 1\n  \"b\": 2\n}")
		a.cfgBad = configFails(a.cloudCfgPath)
		if !a.cfgBad {
			t.Fatal("cfgBad is false for a broken file")
		}
		// The controls copy the config at the start, so they need a restart.
		oneNote(t, a.configNotes(dir), p, "line 3, column 3", defaults, "the Cowork (Cloud) pull is off",
			"restart BurnMon Dev after the repair")
		oneNote(t, a.configNotes(dir), p, defaults)

		writeNoteFile(t, dir, "burnmon.json", `{"prices":{"opus":{"in":123,"out":456}}}`)
		if notes := a.configNotes(dir); len(notes) != 0 {
			t.Fatalf("notes after the repair = %q", notes)
		}
		if got := a.cfgSnapshot().Prices["opus"].In; got != 123 {
			t.Errorf("opus price after the repair = %v, want 123", got)
		}
		if a.cfgBad {
			t.Error("cfgBad is still true after the repair")
		}
	})
	t.Run("burnmon.json breaks after a good start", func(t *testing.T) {
		a, dir := noteRig(t)
		writeNoteFile(t, dir, "burnmon.json", `{"foreman_root":"x"}`)
		a.cfg.ForemanRoot = "x"
		if notes := a.configNotes(dir); len(notes) != 0 {
			t.Fatalf("notes = %q", notes)
		}
		p := writeNoteFile(t, dir, "burnmon.json", `{"foreman_root": "y",`)
		notes := a.configNotes(dir)
		oneNote(t, notes, p)
		oneNote(t, notes, "BurnMon Dev keeps the settings it started with", "the Cowork (Cloud) pull is off")
		if a.cfg.ForemanRoot != "x" {
			t.Errorf("the config changed: %q", a.cfg.ForemanRoot)
		}
	})
	t.Run("burnmon.json with a wrong type keeps the cloud pull", func(t *testing.T) {
		a, dir := noteRig(t)
		writeNoteFile(t, dir, "burnmon.json", `{"cloud_pull":true,"foreman_root":1}`)
		oneNote(t, a.configNotes(dir), "the Cowork (Cloud) pull stays on")
	})
	for _, c := range []struct{ name, file, body, has string }{
		{"dev config broken", "burnmon-dev.json", `{"refresh_ms": `, "line 1, column"},
		{"dev config wrong type", "burnmon-dev.json", `{"refresh_ms":"fast"}`, "wrong type"},
		{"view file broken", "burnmon-dev-view.json", `{"ui_theme": `, "line 1, column"},
		{"view file wrong type", "burnmon-dev-view.json", `{"plain_mode":"yes"}`, "plain_mode"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, dir := noteRig(t)
			p := writeNoteFile(t, dir, c.file, c.body)
			if c.file != "burnmon-dev.json" {
				oneNote(t, a.configNotes(dir), p, c.has, defaults)
				return
			}
			oneNote(t, a.configNotes(dir), p, c.has, "the notification and lamp settings are at their defaults",
				"retention_days, microsoft_todo_enabled, refresh_ms and station_theme are read only at start",
				"restart BurnMon Dev after the repair")
		})
	}
}

func TestPageConfigNotes(t *testing.T) {
	header := strings.Index(pageHTML, "</header>")
	scroll := strings.Index(pageHTML, `<div id="pageScroll">`)
	if header < 0 || scroll < header {
		t.Fatal("page.html has no header above pageScroll")
	}
	between := pageHTML[header:scroll]
	if !strings.Contains(between, `id="cfgNotes"`) || !strings.Contains(between, `role="alert"`) {
		t.Errorf("no cfgNotes alert between the header and the page: %q", between)
	}
	apply := pageFuncBody(t, "secApplyPayload")
	if !strings.Contains(apply, "p.config_notes") {
		t.Error("secApplyPayload does not read p.config_notes")
	}
	draw := pageFuncBody(t, "secDrawNotes")
	if !strings.Contains(draw, "textContent") || strings.Contains(draw, "innerHTML") {
		t.Error("secDrawNotes does not set the text with textContent")
	}
}

// TestHeatmapCacheFollowsThePrices: days priced with one config are not served
// to another, also when a build with the old one stores after the new one.
func TestHeatmapCacheFollowsThePrices(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := &app{initialCollectDone: make(chan struct{})}
	close(a.initialCollectDone)
	old, repaired := pricing.Defaults(), pricing.Defaults()
	for i, c := range []struct {
		cfg *pricing.Config
		hit bool
	}{{&old, false}, {&old, true}, {&repaired, false}, {&old, false}, {&repaired, false}, {&repaired, true}} {
		_, _, _, hit, err := a.closedDayRows(st, c.cfg)
		if err != nil {
			t.Fatal(err)
		}
		if hit != c.hit {
			t.Errorf("call %d: cache hit = %v, want %v", i, hit, c.hit)
		}
	}
}
