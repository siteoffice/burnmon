package snapshotwriter_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"burnmon/internal/centre"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
)

// The snapshot carries no git_repos any more: BurnMon scans nothing (run B26, step 5). The Git
// views read `znd git list --json`, the one reader with its own cache.
func TestSnapshotHasNoGitRepos(t *testing.T) {
	if _, ok := reflect.TypeOf(snapshot.Snapshot{}).FieldByName("GitRepos"); ok {
		t.Error("snapshot.Snapshot still has a GitRepos field")
	}
	if _, ok := reflect.TypeOf(snapshotwriter.GraphReaders{}).FieldByName("GitRepos"); ok {
		t.Error("snapshotwriter.GraphReaders still has a GitRepos source")
	}
	w := newWriter(snapshotTestStore(t), filepath.Join(t.TempDir(), "snapshot.json"), noProcesses, nil)
	onceRead(t, w)
	raw, err := os.ReadFile(w.Path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "git_repos") {
		t.Error("the written snapshot holds git_repos")
	}
}

// git_repos_no_second_rule: the writer package names no lane stage of its
// own; the stage names live in internal\centre.
func TestGitReposNoSecondRule(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob: %v %d", err, len(files))
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, stage := range centre.LaneStages {
			if strings.Contains(string(b), `"`+stage+`"`) {
				t.Errorf("%s holds the stage name %q: the lane rule belongs to the centre package", f, stage)
			}
		}
	}
}