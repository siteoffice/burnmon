//go:build windows || darwin

package main

import "testing"

// fakeAppDataDir points appDataDir at a temp dir for one test, so no test
// here ever reads or writes the real app data folder.
func fakeAppDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := appDataDir
	appDataDir = func() string { return dir }
	t.Cleanup(func() { appDataDir = old })
	return dir
}
