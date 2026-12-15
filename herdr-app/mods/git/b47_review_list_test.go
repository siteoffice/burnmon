package gitpanel

// Run B47: the Review view lists the open pull requests of every repo, oldest first, the first one selected, and
// shows "reading" as rows with the source, never one sentence alone.

import (
	"regexp"
	"strconv"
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

// Blind check B47.3, finding 2: a failed or unfinished Git list read must not show as "No open changes".
func TestReviewListShowsListReadErrorAndReading(t *testing.T) {
	m := runJS(t, `
out.err = reviewListState(rules, [], {}, false, { err: "znd git list failed", atMs: 5 });
out.reading = reviewListState(rules, [], {}, false, { err: "", atMs: 0 });
out.none = reviewListState(rules, [], {}, false, { err: "", atMs: 5 });`)
	first := func(k string) map[string]interface{} {
		rows := m[k].([]interface{})
		if len(rows) != 1 {
			t.Fatalf("%s gives %d rows, want 1", k, len(rows))
		}
		return rows[0].(map[string]interface{})
	}
	if e := first("err"); !strings.Contains(e["text"].(string), "znd git list failed") || e["token"] != "warn" {
		t.Errorf("a failed list read must show its error as a warn row: %v", e)
	}
	if r := first("reading"); !strings.Contains(r["text"].(string), "reading") {
		t.Errorf("an unfinished list read must say reading: %v", r)
	}
	if n := first("none"); !strings.Contains(n["text"].(string), "No open") {
		t.Errorf("a finished empty read says no open changes: %v", n)
	}
}

// Finding 3: without a click the pick follows the oldest row; a clicked row stays while it is listed.
func TestReviewPickFollowsOldestUntilClicked(t *testing.T) {
	m := runJS(t, `
out.auto = reviewPickFor(["old", "new"], "new", false);
out.clicked = reviewPickFor(["old", "new"], "new", true);
out.gone = reviewPickFor(["old"], "new", true);
out.empty = reviewPickFor([], "new", true);`)
	same := func(k, want string) {
		if got := asString(t, m, k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	same("auto", "old")
	same("clicked", "new")
	same("gone", "old")
	same("empty", "")
}

// Finding 1: a row must fit the list column (232 px at the narrowest). Fixed widths in the row stay small, the
// title is the part that shrinks, and the row clips.
func TestReviewListRowFitsTheListColumn(t *testing.T) {
	src := readFile(t, "main.js")
	i := strings.Index(src, "  renderReviewEmpty(cx) {")
	j := strings.Index(src, "  // openChanges:")
	if i < 0 || j < i {
		t.Fatal("renderReviewEmpty not found in main.js")
	}
	body := src[i:j]
	row := body[strings.Index(body, `id("review-pick-"`):strings.Index(body, "// Nothing to list yet")]
	fixed := 0
	for _, mm := range regexp.MustCompile(`\.w\((\d+)\)`).FindAllStringSubmatch(row, -1) {
		n, _ := strconv.Atoi(mm[1])
		fixed += n
	}
	if fixed > 120 {
		t.Errorf("fixed widths in a list row add up to %d px, want at most 120 (column is 232 px at 1152 wide)", fixed)
	}
	if !strings.Contains(row, "overflow_hidden()") || !strings.Contains(row, "min_w(0)") {
		t.Error("a list row must clip (overflow_hidden) and let the title shrink (min_w(0))")
	}
}
