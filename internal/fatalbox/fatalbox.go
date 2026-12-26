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

// StorePathMessage is the text for a store path that cannot be worked out
// (no user folder): what failed and what to do.
func StorePathMessage(app string, err error) string {
	return fmt.Sprintf("%s could not find where to keep its local store: %v.\n\n"+
		"The store is the database file that holds your history. Sign in to a normal Windows or macOS user account "+
		"that has a user folder, then start %s again. Nothing was changed.", app, err, app)
}

// ConfigMessage is the text for a settings file that cannot be read: err names
// the file and the mistake.
func ConfigMessage(app string, err error) string {
	return fmt.Sprintf("%s could not read its settings: %v.\n\n"+
		"Nothing was changed. Correct the file, then start %s again.", app, err, app)
}
