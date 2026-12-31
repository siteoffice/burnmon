package main

import (
	"os"
	"testing"
)

// TestMain points LOCALAPPDATA at an empty folder, so no test finds this
// laptop's own burnmon.json or store through the shared config lookup (Q20,
// run RP). A test that needs a config sets LOCALAPPDATA itself.
//
// With ZND_TEST_ROLE set this binary is a znd or a worker of a test in
// act_test.go instead.
func TestMain(m *testing.M) {
	switch os.Getenv(envRole) {
	case "znd":
		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, childDeps()))
	case "worker":
		os.Exit(run([]string{"act", "worker"}, os.Stdout, os.Stderr, childDeps()))
	case "engine":
		os.Exit(runEngine())
	}
	dir, err := os.MkdirTemp("", "znd-test-localappdata-")
	if err != nil {
		panic(err)
	}
	os.Setenv("LOCALAPPDATA", dir)
	os.Exit(m.Run())
}
