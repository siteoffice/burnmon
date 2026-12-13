package gitpanel

// Run B47: the Review view lists the open pull requests of every repo, oldest first, the first one selected, and
// shows "reading" as rows with the source, never one sentence alone.

import (
	"strings"
	"testing"
)

const b47Lists = `{
  "C:/w/alpha": { "doc": { "prs": [
    { "number": 41, "title": "newer one", "created_at": "2026-12-08T10:00:00Z", "files": 3 },
    { "number": 17, "title": "older one", "created_at": "2026-11-20T08:30:00Z", "files": 12 } ] } },
  "C:/w/beta": { "doc": { "prs": [
    { "number": 5, "title": "middle one", "created_at": "2026-12-01T09:00:00Z", "files": 0 } ] } }
}`

func TestReviewListIsOldestFirstAndFirstIsSelected(t *testing.T) {
	m := runJS(t, `
const repos = [repo({ id: "a", name: "alpha", path: "C:/w/alpha" }), repo({ id: "b", name: "beta", path: "C:/w/beta" })];
const rows = reviewListRows(rules, `+b47Lists+`, repos, Date.parse("2026-12-13T12:00:00Z"));
out.numbers = rows.map((r) => r.number);
out.repos = rows.map((r) => r.repo);
out.first = firstSelection(rows.map((r) => r.id), "");
out.firstId = rows[0].id;
out.keyOk = parseReviewKey(rows[0].id).pr === "17" && parseReviewKey(rows[0].id).repo === "C:/w/alpha";
out.age = rows[0].age;
out.files = rows.map((r) => r.files);`)
	nums := m["numbers"].([]interface{})
	if len(nums) != 3 || nums[0].(float64) != 17 || nums[1].(float64) != 5 || nums[2].(float64) != 41 {
		t.Errorf("order = %v, want 17 5 41 (oldest created first, across repos)", nums)
	}
	if asString(t, m, "first") != asString(t, m, "firstId") {
		t.Errorf("the first row is not selected: %v", m)
	}
	if !asBool(t, m, "keyOk") {
		t.Errorf("a row id must be a review key with the repo path and the number: %v", m)
	}
	if asString(t, m, "age") != "23 d" {
		t.Errorf("age = %q, want 23 d", asString(t, m, "age"))
	}
}

func TestReviewListLoadingIsRowsWithTheSource(t *testing.T) {
	m := runJS(t, `
const repos = [repo({ id: "a", name: "alpha", path: "C:/w/alpha" }), repo({ id: "b", name: "beta", path: "C:/w/beta" })];
const lists = { "C:/w/alpha": { doc: { prs: [] } }, "C:/w/beta": { err: "gh is not signed in" } };
out.loading = reviewListState(rules, repos, {}, true);
out.mixed = reviewListState(rules, repos, lists, false);
out.none = reviewListState(rules, [], {}, false);`)
	loading := m["loading"].([]interface{})
	if len(loading) < 3 {
		t.Fatalf("loading gives %d rows, want the source row and one row per repo", len(loading))
	}
	first := loading[0].(map[string]interface{})
	if !strings.Contains(first["text"].(string), "gh") {
		t.Errorf("the first loading row must name the source: %v", first)
	}
	for _, r := range loading {
		row := r.(map[string]interface{})
		if row["label"].(string) == "" || row["text"].(string) == "" {
			t.Errorf("a loading row needs a label and a text: %v", row)
		}
	}
	mixed := m["mixed"].([]interface{})
	var sawErr bool
	for _, r := range mixed {
		if strings.Contains(r.(map[string]interface{})["text"].(string), "gh is not signed in") {
			sawErr = true
		}
	}
	if !sawErr {
		t.Errorf("a failed repo must show its error as a row: %v", mixed)
	}
	if len(m["none"].([]interface{})) != 1 {
		t.Errorf("no repo with an open pull request gives one row: %v", m["none"])
	}
}

func TestReviewListReadIsListed(t *testing.T) {
	m := runJS(t, `
out.list = isListedRead(rules, ["review", "list", "--json", "--cwd", "C:/w/alpha"]);
out.show = isListedRead(rules, ["review", "show", "--json", "--cwd", "C:/w/alpha", "--pr", "1"]);
out.other = isListedRead(rules, ["review", "merge", "--json"]);`)
	if !asBool(t, m, "list") || !asBool(t, m, "show") || asBool(t, m, "other") {
		t.Errorf("review list --json must be a listed read: %v", m)
	}
}
