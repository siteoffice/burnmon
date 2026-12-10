package ingest

import (
	"reflect"
	"testing"

	"burnmon/internal/snapshotwriter"
)

// BurnMon and BurnMon Dev scan no repo: the writer's graph readers have no git source, so no git
// and no gh starts from the snapshot tick (run B26, step 5).
func TestIngestStartsNoGitSource(t *testing.T) {
	if _, ok := reflect.TypeOf(snapshotwriter.GraphReaders{}).FieldByName("GitRepos"); ok {
		t.Error("GraphReaders still has a GitRepos source")
	}
}