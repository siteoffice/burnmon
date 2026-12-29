//go:build windows || (darwin && cgo)

package main

import (
	"log"
	"path/filepath"
	"strings"

	"burnmon/internal/look"
)

// bindGlass registers the seven bindings of the new look, last in the order of
// devBindingNames.
func bindGlass(e devBindEnv) {
	w, setDir := e.w, e.setDir
	bind := func(name string, f any) {
		if err := w.Bind(name, f); err != nil {
			log.Println("could not bind "+name+":", err)
		}
	}
	logged := func(name string, err error) error {
		if err != nil {
			log.Println(name+":", err)
		}
		return err
	}
	bind("bdevSetLook", func(look string) error { return logged("bdevSetLook", saveLook(setDir, look)) })
	bind("bdevSetSceneView", func(v string) error { return logged("bdevSetSceneView", saveSceneView(setDir, v)) })
	// The scripts are large, so the binding returns at once and Go runs them
	// one by one.
	bind("bdevLookAssets", func() {
		go func() {
			for _, js := range lookScripts() {
				w.Dispatch(func() { w.Eval(js) })
			}
		}()
	})
	env := newAppEnv()
	bind("bdevApps", func() map[string]appState { return env.status() })
	bind("bdevOpenApp", func(id string) error { return logged("bdevOpenApp", env.open(id)) })
	// look.json is the one file of the look of every app, in the BurnMon data folder.
	lookFile := filepath.Join(e.dataDir, look.SettingsFile)
	bind("bdevLook", func() look.Settings { return look.LoadSettings(lookFile) })
	bind("bdevSaveLook", func(s look.Settings) error { return logged("bdevSaveLook", look.SaveSettings(lookFile, s)) })
}

// startPage is the page the window starts with: the saved look, view and theme
// are in the html tag, so they hold before the first paint.
func startPage(setDir, stationTheme string) string {
	page := assemblePage(stationTheme, loadUITheme(setDir))
	attrs := ` data-scene="` + loadSceneView(setDir) + `" data-uitheme="` + loadThemeChoice(setDir) + `"`
	if loadLook(setDir) == "glass" {
		attrs += ` class="look-glass"`
	}
	return strings.Replace(page, `<html lang="en"`, `<html lang="en"`+attrs, 1)
}
