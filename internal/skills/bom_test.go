package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadsAByteOrderMark(t *testing.T) {
	claude := t.TempDir()
	body := "\xef\xbb\xbf" + `{"skillOverrides":{"a":"off"}}`
	if err := os.WriteFile(filepath.Join(claude, "settings.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := skillOverrides(claude)["a"]; got != "off" {
		t.Errorf("override = %q, want off", got)
	}
}
