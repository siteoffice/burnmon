package stationatlas

import (
	"os"
	"path/filepath"
	"testing"
)

// The mock pictures live in a hub folder outside this repo. A runner that has no such folder (the
// Mac runner) cannot check the files, so the file check is skipped there and logged. The names and
// the sizes in the manifests are still checked everywhere.
const mockHubDir = "C:/ZND/10_holding/04_assets"

// checkMockFile says whether the file was checked and what the check found. With no hub folder it
// checks nothing and finds nothing wrong.
func checkMockFile(hub, path string) (checked bool, err error) {
	if _, e := os.Stat(hub); e != nil {
		return false, nil
	}
	_, err = os.Stat(path)
	return true, err
}

// mockOnDisk is the file check of the mock tests.
func mockOnDisk(t *testing.T, path string) {
	t.Helper()
	checked, err := checkMockFile(mockHubDir, path)
	if !checked {
		t.Logf("hub folder absent, file not checked: %s", path)
		return
	}
	if err != nil {
		t.Errorf("mock file: %v", err)
	}
}

func TestMockOnDiskSkipsWithNoHubFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-hub")
	checked, err := checkMockFile(missing, filepath.Join(missing, "a.png"))
	if checked || err != nil {
		t.Errorf("no hub folder: checked %v, err %v, want skipped with no error", checked, err)
	}
}

func TestMockOnDiskStillFindsAMissingFile(t *testing.T) {
	hub := t.TempDir()
	if checked, err := checkMockFile(hub, filepath.Join(hub, "absent.png")); !checked || err == nil {
		t.Errorf("hub present, file absent: checked %v, err %v, want checked with an error", checked, err)
	}
	present := filepath.Join(hub, "here.png")
	if e := os.WriteFile(present, []byte("x"), 0o644); e != nil {
		t.Fatal(e)
	}
	if checked, err := checkMockFile(hub, present); !checked || err != nil {
		t.Errorf("hub present, file present: checked %v, err %v", checked, err)
	}
}
