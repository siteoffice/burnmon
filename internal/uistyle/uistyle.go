// Package uistyle holds the one block of styles the three BurnMon apps share:
// the five looks of rule 19 of the UI standards (default, hover, pressed,
// keyboard focus, off). Each app puts Marker in a style element of its page and
// calls Inject when it serves or writes the page. The colours come from each
// app's own CSS variables through fallbacks, so no app changes its palette.
package uistyle

import (
	_ "embed"
	"strings"
)

// Buttons is the shared CSS for every button.
//
//go:embed buttons.css
var Buttons string

// Marker is the comment an app's page carries where the block goes.
const Marker = "/*BM_UISTYLE*/"

// Inject returns page with Marker replaced by Buttons and StateWordsMarker
// replaced by the state word table. A page without a marker keeps that part as
// it is.
func Inject(page string) string {
	page = strings.Replace(page, Marker, Buttons, 1)
	return strings.Replace(page, StateWordsMarker, stateWordsScript(), 1)
}
