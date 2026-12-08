//go:build windows || darwin

package main

import (
	_ "embed"
	"strings"

	"burnmon/internal/centre"
	"burnmon/internal/uistyle"
)

//go:embed page.html
var pageHTML string

// assemblePage returns page.html with the theme set in the markup when it is
// light or dark, so it is there before the first paint (the technique of
// assemblePage in cmd\burnmon-dev\main.go). System leaves the page as is.
func assemblePage(s centre.Settings) string {
	page := uistyle.Inject(pageHTML) // rule 19: the one block of button styles all three apps share
	theme := s.Normalized().Theme
	if sk := skinNow(); sk.Applied {
		// A followed skin decides light or dark and sets its colours before the first paint (skins spec scope 6).
		page = strings.Replace(page, `<style id="bm-skin"></style>`, `<style id="bm-skin">`+sk.CSS+`</style>`, 1)
		theme = map[bool]string{true: "light", false: "dark"}[sk.Light]
	}
	switch t := theme; t {
	case "light", "dark":
		return strings.Replace(page, `<html lang="en">`, `<html lang="en" data-theme="`+t+`">`, 1)
	}
	return page
}
