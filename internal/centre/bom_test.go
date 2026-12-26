package centre

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadsAByteOrderMark(t *testing.T) {
	dir := t.TempDir()
	want := DefaultSettings()
	want.Root = "somewhere"
	if err := os.WriteFile(filepath.Join(dir, SettingsFile), []byte("\xef\xbb\xbf"+`{"root":"somewhere"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, _ := LoadSettings("", dir)
	if got.Root != want.Root {
		t.Errorf("root = %q, want %q", got.Root, want.Root)
	}
}
