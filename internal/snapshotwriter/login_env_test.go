package snapshotwriter

import (
	"os"
	"testing"
)

// No test reads the Claude login that CLAUDE_CONFIG_DIR names on this computer.
func TestMain(m *testing.M) {
	os.Unsetenv("CLAUDE_CONFIG_DIR")
	os.Exit(m.Run())
}
