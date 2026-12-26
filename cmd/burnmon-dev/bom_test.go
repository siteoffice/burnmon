//go:build windows || darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func bomFile(t *testing.T, name, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("\xef\xbb\xbf"+body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadsAByteOrderMarkViewFile(t *testing.T) {
	dir := bomFile(t, "burnmon-dev-view.json", `{"ui_theme":"light"}`)
	if got := loadUITheme(dir); got != "light" {
		t.Errorf("ui theme = %q, want light", got)
	}
}

func TestLoadsAByteOrderMarkDevFile(t *testing.T) {
	dir := bomFile(t, "burnmon-dev.json", `{"retention_days":33}`)
	if got := loadDevConfig(dir).RetentionDays; got != 33 {
		t.Errorf("retention days = %d, want 33", got)
	}
}
