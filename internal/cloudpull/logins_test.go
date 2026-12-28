package cloudpull

import (
	"path/filepath"
	"testing"

	"burnmon/internal/pricing"
)

// claude_config_dirs does not move the folder of the cloud pull.
func TestSecondLoginKeepsPullFolder(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	before := ProjectDir()
	p := filepath.Join(t.TempDir(), "burnmon.json")
	if _, err := pricing.EditClaudeLogins(p, "add", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := pricing.Load(p); err != nil {
		t.Fatal(err)
	}
	if got := ProjectDir(); got != before {
		t.Errorf("pull folder = %q, want %q", got, before)
	}
}
