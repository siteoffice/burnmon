package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/store"
)

// Blind check F7 of run B7: the three reasons of realSkillsEnv when the BurnMon store cannot answer. Each
// test points the store folder at a scratch folder, so nothing of this laptop is read or opened.

// storeHome sets every variable that store.DefaultPath reads to one scratch folder and returns the
// folder the store file would sit in. The folder comes from store.DefaultPath, because it differs per platform
// (on macOS it is under HOME/Library/Application Support).
func storeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("APPDATA", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home)
	p, err := store.DefaultPath()
	if err != nil {
		t.Fatalf("store.DefaultPath: %v", err)
	}
	return filepath.Dir(p)
}

func TestSkillsEnvMissingStoreSaysOpenBurnMonDev(t *testing.T) {
	storeHome(t)
	e := realSkillsEnv(t.TempDir(), t.TempDir())
	if e.Calls != nil || e.Close != nil {
		t.Error("a missing store must give no reader")
	}
	if e.StoreReason != "no usage data: open BurnMon Dev once so it writes the store" {
		t.Errorf("reason %q", e.StoreReason)
	}
}

func TestSkillsEnvStoreThatCannotBeOpenedSaysSo(t *testing.T) {
	dir := storeHome(t)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "burnmon.db"), []byte("this is not a database, only text that is long enough to be read as a bad header"), 0o644)
	e := realSkillsEnv(t.TempDir(), t.TempDir())
	if e.Calls != nil {
		t.Error("a store that cannot be opened must give no reader")
	}
	if !strings.HasPrefix(e.StoreReason, "no usage data: BurnMon's store cannot be opened (") {
		t.Errorf("reason %q", e.StoreReason)
	}
}

func TestSkillsEnvUnknownStoreFolderSaysSo(t *testing.T) {
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("APPDATA", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	e := realSkillsEnv(t.TempDir(), t.TempDir())
	if e.StoreReason != "no usage data: BurnMon's store folder is not known" {
		t.Skipf("this platform still finds a store folder (reason %q)", e.StoreReason)
	}
	if e.Calls != nil {
		t.Error("an unknown store folder must give no reader")
	}
}
