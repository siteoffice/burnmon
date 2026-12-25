//go:build windows

package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"burnmon/internal/fsutil/settingstest"
)

func TestSaversRefuseBadFiles(t *testing.T) {
	t.Setenv(settingsDirEnv, "")
	t.Run("saveUITheme", func(t *testing.T) {
		dir := t.TempDir()
		settingstest.RefusesBadFiles(t, viewStatePath(dir), `{"ui_theme":"dark"}`, func() error {
			return saveUITheme(dir, "light")
		})
	})
	t.Run("saveDevConfigKey", func(t *testing.T) {
		dir := t.TempDir()
		settingstest.RefusesBadFiles(t, filepath.Join(dir, "burnmon-dev.json"), `{"retention_days":3}`, func() error {
			return saveDevConfigKey(dir, "toast_enabled", false)
		})
	})
}

func TestSaveUIThemeAndSectionsTogether(t *testing.T) {
	for round := range 50 {
		dir := t.TempDir()
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := saveUITheme(dir, "light"); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			on := true
			if err := applySectionsChange(dir, sectionsChange{Plain: &on}); err != nil {
				t.Error(err)
			}
		}()
		wg.Wait()
		if theme, plain := loadUITheme(dir), loadSections(dir).Plain; theme != "light" || !plain {
			t.Fatalf("round %d: theme %q, plain %v", round, theme, plain)
		}
	}
}

func TestApplySectionsChangeRefusedChangeWritesNothing(t *testing.T) {
	dir := t.TempDir()
	on := true
	if err := applySectionsChange(dir, sectionsChange{Mode: "plain", Section: "no_such_part", On: &on}); err == nil {
		t.Fatal("an unknown part gave no error")
	}
	if _, err := os.Stat(viewStatePath(dir)); !os.IsNotExist(err) {
		t.Fatalf("a view file was made (%v)", err)
	}
}

func TestSaveDevConfigKeyFirstSaveWithABrokenRealFile(t *testing.T) {
	real := fakeAppDataDir(t)
	const body = `{"retention_days": `
	path := filepath.Join(real, "burnmon-dev.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	set := t.TempDir()
	t.Setenv(settingsDirEnv, set)
	if err := saveDevConfigKey(set, "toast_enabled", false); err == nil {
		t.Fatal("save over a broken real file gave no error")
	}
	if _, err := os.Stat(filepath.Join(set, "burnmon-dev.json")); !os.IsNotExist(err) {
		t.Fatalf("a file was made in the settings folder (%v)", err)
	}
	if b, _ := os.ReadFile(path); string(b) != body {
		t.Fatalf("real file changed: %s", b)
	}
}
