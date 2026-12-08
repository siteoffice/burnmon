package stationatlas

// The cut list stage_cuts\building-site.json is the source of herdr-app\scenes\building-site\stage.json
// (stage_cut.py --cut copies its "stage" block). The top bar Back label must be the same in both, so a
// new cut does not bring an old label back.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func topbarBack(t *testing.T, path string, stageBlock bool) string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Topbar struct {
			Back string `json:"back"`
		} `json:"topbar"`
		Stage struct {
			Topbar struct {
				Back string `json:"back"`
			} `json:"topbar"`
		} `json:"stage"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if stageBlock {
		return d.Stage.Topbar.Back
	}
	return d.Topbar.Back
}

func TestCutListBackLabelMatchesStageJSON(t *testing.T) {
	cut := topbarBack(t, "stage_cuts/building-site.json", false)
	if cut == "" {
		cut = topbarBack(t, "stage_cuts/building-site.json", true)
	}
	stage := topbarBack(t, stageSceneDir+"/stage.json", false)
	if cut != stage {
		t.Errorf("cut list Back label %q, stage.json %q: they must match", cut, stage)
	}
	if stage != "Back" {
		t.Errorf("stage.json Back label %q, want Back", stage)
	}
}
