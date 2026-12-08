package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Chain A3, turn SK.2: the catalog entry skin-packs (kind pack) is the part the three follow
// settings wait on. Its source folder holds the three ZND theme files.
func TestSkinPacksEntry(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "herdr-app", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []part
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	var got *part
	for i := range rows {
		if rows[i].ID == "skin-packs" {
			got = &rows[i]
		}
	}
	if got == nil {
		t.Fatal("catalog.json has no entry skin-packs")
	}
	if got.Kind != "pack" || got.Source.Repo != "burnmon" || got.Source.Folder != "herdr-app/themes" {
		t.Errorf("skin-packs = %+v", *got)
	}
	for _, n := range []string{"znd-dark", "znd-light", "afterhours"} {
		if _, err := os.Stat(filepath.Join(root, "herdr-app", "themes", n+".json")); err != nil {
			t.Errorf("source folder lacks %s: %v", n, err)
		}
	}
	if fs, err := Check(root); err != nil || len(fs) != 0 {
		t.Errorf("catalog check = %v, %v", fs, err)
	}
}
