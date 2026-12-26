//go:build windows || (darwin && cgo)

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The preview keys go on top of the saved ones, so the saved keys must be read
// from a file with a byte order mark too.
func TestLoadsAByteOrderMarkUnderTheLampPreview(t *testing.T) {
	dir := bomFile(t, "burnmon-dev.json", `{"lamp_language":"nl"}`)
	if got := readLampSettings(dir).Language; got != "nl" {
		t.Errorf("without a preview: language = %q, want nl", got)
	}
	if err := os.WriteFile(filepath.Join(dir, lampPreviewFile), []byte(`{"lamp_lines":false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readLampSettings(dir).Language; got != "nl" {
		t.Errorf("with a preview: language = %q, want nl", got)
	}
}
