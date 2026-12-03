// Package fatalbox tells the person, in plain words, that an app cannot start.
// An app that exits before its window exists would otherwise leave only a log
// line (UI rule 20 of C:\ZND\90_docs\standards\2026-11-11_ui_standards.md).
package fatalbox

import "fmt"

// StoreOpenMessage is the text for a local store that does not open: what
// failed, where, and what to do.
func StoreOpenMessage(app, path string, err error) string {
	return fmt.Sprintf("%s could not open its local store at %s: %v.\n\n"+
		"The store is the database file that holds your history. Close any other BurnMon window, "+
		"check that the folder exists and can be written to, then start %s again. Nothing was changed.", app, path, err, app)
}
