package main

import (
	"os"
	"testing"
)

// TestMain points LOCALAPPDATA at an empty folder, so no test finds this
// laptop's own burnmon.json or store through the shared config lookup (Q20,
// run RP). A test that needs a config sets LOCALAPPDATA itself.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "znd-test-localappdata-")
	if err != nil {
		panic(err)
	}
	os.Setenv("LOCALAPPDATA", dir)
	os.Exit(m.Run())
}
