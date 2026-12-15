package modrender

// Run B44, item (e), blind check B44.3 finding F1: the Review full view keeps the list of open pull requests
// after the background read of the selected repo lands, and a click on another row reads that row's detail.

import (
	"encoding/json"
	"strings"
	"testing"
)

type reviewState struct {
	Ids  []string `json:"ids"`
	Key  string   `json:"key"`
	Doc  bool     `json:"doc"`
	Pick string   `json:"pick"`
}

func reviewRun(t *testing.T, shared map[string]string, act string) reviewState {
	t.Helper()
	r := runAct(t, "git", actCase{View: "review", State: "full", Fx: "read", Live: true, Shared: shared, Act: act})
	var res reviewState
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	return res
}

func hasID(ids []string, prefix string) bool {
	for _, x := range ids {
		if strings.HasPrefix(x, prefix) {
			return true
		}
	}
	return false
}

const settle = `await new Promise((r) => setTimeout(r, 80)); host.renderIds(); await new Promise((r) => setTimeout(r, 80)); host.renderIds(); await new Promise((r) => setTimeout(r, 80));`

func TestReviewListStaysAfterTheBackgroundReadLands(t *testing.T) {
	res := reviewRun(t, map[string]string{"znd.view": "review"}, settle+`
return { ids: host.renderIds(), key: inst.rv ? inst.rv.key : "", doc: !!(inst.rv && inst.rv.doc), pick: inst.reviewPick };`)
	if !res.Doc {
		t.Fatal("the fixture read did not land: the test does not hold the look it names")
	}
	if !hasID(res.Ids, "review-pick-C:/fixture/repo-one|") || !hasID(res.Ids, "review-pick-C:/fixture/repo-two|") {
		t.Errorf("the list of open pull requests is gone after the read: %v", res.Ids)
	}
	if hasID(res.Ids, "review-g-") {
		t.Errorf("a read the person did not ask for opened the file layers: %v", res.Ids)
	}
}

func TestReviewClickOnAnotherRowReadsThatRow(t *testing.T) {
	res := reviewRun(t, map[string]string{"znd.view": "review"}, settle+`
inst.reviewPick = "C:/fixture/repo-two|3"; inst.reviewClicked = true;`+settle+`
return { ids: host.renderIds(), key: inst.rv ? inst.rv.key : "", doc: !!(inst.rv && inst.rv.doc), pick: inst.reviewPick };`)
	if res.Pick != "C:/fixture/repo-two|3" {
		t.Fatalf("pick = %q, want repo-two 3", res.Pick)
	}
	if res.Key != "C:/fixture/repo-two|3" {
		t.Errorf("the detail on screen belongs to %q, want the second repo", res.Key)
	}
	if !hasID(res.Ids, "review-pick-C:/fixture/repo-one|") {
		t.Errorf("the list is gone: %v", res.Ids)
	}
}

func TestReviewOpenReviewShowsTheFileLayers(t *testing.T) {
	res := reviewRun(t, map[string]string{"znd.view": "review", "znd.review.pr": "C:/fixture/repo-one|current"}, `host.setShared("znd.git.state", { snap: { read_at: new Date().toISOString(), repos: [] }, atMs: Date.now(), err: "", repos: [{ id: "r1", name: "repo-one", path: "C:/fixture/repo-one", github: true, prs: 2 }] });`+settle+`
return { ids: host.renderIds(), key: inst.rv ? inst.rv.key : "", doc: !!(inst.rv && inst.rv.doc), pick: inst.reviewPick };`)
	if !hasID(res.Ids, "review-g-") {
		t.Errorf("Open review does not show the file layers: %v", res.Ids)
	}
}
