//go:build windows || darwin

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"burnmon/internal/centre"
	"burnmon/internal/uistyle"
	"burnmon/internal/winbind"
)

func TestBindAllRegistersSharedList(t *testing.T) {
	rec := &winbind.Recorder{}
	bindAll(bindEnv{
		w: rec, root: t.TempDir(), dataDir: t.TempDir(),
		settings: newSettingsBox(centre.DefaultSettings()),
	})
	if !reflect.DeepEqual(rec.Names, ccBindingNames) {
		t.Fatalf("bound names differ from ccBindingNames\n got: %v\nwant: %v", rec.Names, ccBindingNames)
	}
}

func TestAssemblePageTheme(t *testing.T) {
	for _, theme := range []string{"light", "dark"} {
		s := centre.DefaultSettings()
		s.Theme = theme
		want := `<html lang="en" data-theme="` + theme + `">`
		if got := assemblePage(s); !strings.Contains(got, want) {
			t.Errorf("theme %s: page lacks %s", theme, want)
		}
	}
	got := assemblePage(centre.DefaultSettings())
	if !strings.Contains(got, `<html lang="en">`) || strings.Contains(got, `<html lang="en" data-theme=`) {
		t.Error("theme system must leave <html lang=\"en\"> as is")
	}
	if got != uistyle.Inject(pageHTML) {
		t.Error("theme system must return the page with only the shared rule 19 block added")
	}
}

func TestSettingsSetKeepsRoot(t *testing.T) {
	dir := t.TempDir()
	cur := centre.DefaultSettings()
	cur.Root = "kept-root"
	e := bindEnv{settingsPath: dir + "/" + centre.SettingsFile, settings: newSettingsBox(cur)}
	saved, err := settingsSet(e, centre.Settings{Root: "other", Width: 60, Menu: "bogus", Weeks: 4, Theme: "dark"})
	if err != nil {
		t.Fatal(err)
	}
	want := centre.Settings{Root: "kept-root", Width: 60, Menu: "text", Weeks: 2, Theme: "dark", Panel: "normal"}
	if saved != want {
		t.Fatalf("saved %+v, want %+v", saved, want)
	}
	if got := e.settings.get(); got != want {
		t.Fatalf("box holds %+v, want %+v", got, want)
	}
	loaded, _ := centre.LoadSettings("", dir)
	if loaded != want {
		t.Fatalf("file holds %+v, want %+v", loaded, want)
	}
}

// TestAgentsWithoutSnapshotPath: with no snapshot path (Task 12 replaced the
// Task 6 stub) the view says BurnMon Dev is not running and lists nothing.
func TestAgentsWithoutSnapshotPath(t *testing.T) {
	e := bindEnv{}
	v := agentsView(e, 12)
	if v.Available || v.Line != noAgentList || v.Agents == nil || v.Pages == nil || len(v.Agents) != 0 || len(v.Pages) != 0 {
		t.Errorf("agentsView = %+v", v)
	}
}

// TestSettingsSetAfterAHandRepair: the box holds the defaults of a broken file.
// Once the file is repaired by hand, a save keeps the repaired values.
func TestSettingsSetAfterAHandRepair(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, centre.SettingsFile)
	const broken = `{"width": 100,`
	writeTo(t, dir, centre.SettingsFile, broken)
	loaded, path := centre.LoadSettings("", dir)
	e := bindEnv{settingsPath: path, settings: newSettingsBox(loaded)}

	change := loaded
	change.Theme = "dark"
	if _, err := settingsSet(e, change); err == nil {
		t.Fatal("save over a broken file gave no error")
	}
	if b, _ := os.ReadFile(p); string(b) != broken {
		t.Fatalf("file holds %s", b)
	}
	if got := e.settings.get(); got != loaded {
		t.Fatalf("a refused save changed the box: %+v", got)
	}

	writeTo(t, dir, centre.SettingsFile, `{"root": "R", "width": 100}`)
	saved, err := settingsSet(e, change)
	if err != nil {
		t.Fatal(err)
	}
	inFile, _ := centre.LoadSettings("", dir)
	for where, got := range map[string]centre.Settings{"returned": saved, "box": e.settings.get(), "file": inFile} {
		if got.Root != "R" || got.Width != 100 || got.Theme != "dark" {
			t.Errorf("%s holds %+v", where, got)
		}
	}
}
