package gitpanel

// Run B11, turn B11.4: tests for the repairs of the B11.3 blind check (findings F1 and F8, F3, F4, F5, F6, F7).
// The pure rules run in node with their real sources from main.js; the class that draws is checked by source.

import (
	"strings"
	"testing"
)

// F1, F7, F8: a path-only read, or a receipt reason, names itself in the headline; it never reads as calm.
func TestReviewHeadlineNamesPathOnlyAndReceiptReason(t *testing.T) {
	m := runJS(t, `
const doc = (o) => Object.assign({ layer_counts: { policy: 0, acting: 0, code: 3 }, pr: { checks: "pass" }, receipt: { found: true }, diff_note: "" }, o);
out.note = headlineOf(rules, doc({ diff_note: "diff too large, layers by path" }));
out.noteFail = headlineOf(rules, doc({ diff_note: "diff too slow, layers by path", pr: { checks: "fail" } }));
out.notePolicy = headlineOf(rules, doc({ diff_note: "diff too large, layers by path", layer_counts: { policy: 1, acting: 0 } }));
out.machine = headlineOf(rules, doc({ receipt: { found: false, reason: "no receipt on this machine" } }));
out.norepo = headlineOf(rules, doc({ receipt: { found: false, reason: "no pass receipt: this repo has no siteoffice-git receipts" } }));
out.commit = headlineOf(rules, doc({ receipt: { found: false } }));
out.calm = headlineOf(rules, doc({}));
`)
	want := map[string]string{
		"note": "diff too large, layers by path", "noteFail": "checks failing", "notePolicy": "1 policy file changed",
		"machine": "no receipt on this machine", "norepo": "no pass receipt: this repo has no siteoffice-git receipts",
		"commit": "no pass receipt for this commit", "calm": "no policy or acting change, checks pass",
	}
	for k, w := range want {
		if got := asString(t, m, k); got != w {
			t.Errorf("%s: %q, want %q", k, got, w)
		}
	}
	src := readFile(t, "main.js")
	if !strings.Contains(methodSource(t, src, "renderReview"), "diff_note") {
		t.Error("the head line of renderReview must carry the path-only note (F8)")
	}
}

// F3: an error after the first read shows in the head line and turns Land off with that line as its hover.
func TestReviewErrorShowsInHeadAndTurnsLandOff(t *testing.T) {
	m := runJS(t, `
const open = { pr: { state: "OPEN" } };
const a = landState(rules, open, "");
const b = landState(rules, open, "gh is not signed in");
const c = landState(rules, { pr: { state: "MERGED" } }, "");
const d = landState(rules, null, "gh is not installed");
out.a = a.on; out.b = b.on; out.bTip = b.tip; out.c = c.on; out.cTip = c.tip; out.d = d.on; out.dTip = d.tip;
`)
	if !asBool(t, m, "a") || asBool(t, m, "b") || asString(t, m, "bTip") != "gh is not signed in" || asBool(t, m, "c") ||
		!strings.Contains(asString(t, m, "cTip"), "merged or closed") || asBool(t, m, "d") || asString(t, m, "dTip") != "gh is not installed" {
		t.Errorf("landState = %v", m)
	}
	src := readFile(t, "main.js")
	if !strings.Contains(methodSource(t, src, "renderReview"), "rv.err") {
		t.Error("renderReview must draw rv.err in the head line")
	}
	if !strings.Contains(methodSource(t, src, "renderReviewLand"), "landState(") {
		t.Error("renderReviewLand must take the Land button state from landState")
	}
	if !strings.Contains(methodSource(t, src, "landPress"), "err: got.err") {
		t.Error("a failed read in landPress must set the error, so Land goes off")
	}
}

// F4: a moved head clears the diff state and reads the picked file again, or clears the pick when it is gone.
func TestReviewHeadMoveResetsDiff(t *testing.T) {
	m := runJS(t, `
const st = { latest: 4, diff: { path: "x.go", text: "old" } };
const files = [{ path: "x.go" }, { path: "y.go" }];
const same = headMoved(st, "x.go", "aaa", { pr: { head_sha: "aaa" }, files: files });
const moved = headMoved(st, "x.go", "aaa", { pr: { head_sha: "bbb" }, files: files });
const gone = headMoved(st, "z.go", "aaa", { pr: { head_sha: "bbb" }, files: files });
const first = headMoved(st, "x.go", "", { pr: { head_sha: "bbb" }, files: files });
out.same = same.moved; out.sameLatest = same.st.latest;
out.moved = moved.moved; out.movedLatest = moved.st.latest; out.movedDiff = moved.st.diff; out.movedSel = moved.selected; out.movedReread = moved.reread;
out.goneSel = gone.selected; out.goneReread = gone.reread;
out.first = first.moved;
`)
	if asBool(t, m, "same") || m["sameLatest"].(float64) != 4 || !asBool(t, m, "moved") || m["movedLatest"].(float64) != 5 || m["movedDiff"] != nil ||
		asString(t, m, "movedSel") != "x.go" || asString(t, m, "movedReread") != "x.go" || asString(t, m, "goneSel") != "" || asString(t, m, "goneReread") != "" || asBool(t, m, "first") {
		t.Errorf("headMoved = %v", m)
	}
	src := readFile(t, "main.js")
	for _, name := range []string{"loadShow", "landPress"} {
		if !strings.Contains(anyMethodSource(t, src, name), "resetDiffOnMove(") {
			t.Errorf("%s must reset the diff when the head moved", name)
		}
	}
}

// F5: Tab reaches group rows and file rows, Enter on a focused row is the single click.
func TestReviewRowsTakeFocusAndEnter(t *testing.T) {
	m := runJS(t, `
out.enter = rowPress("enter"); out.tab = rowPress("tab"); out.esc = rowPress("escape"); out.none = rowPress(undefined);
`)
	if !asBool(t, m, "enter") || asBool(t, m, "tab") || asBool(t, m, "esc") || asBool(t, m, "none") {
		t.Errorf("rowPress = %v", m)
	}
	src := readFile(t, "main.js")
	for _, part := range []string{methodSource(t, src, "renderReview"), methodSource(t, src, "renderReviewFile")} {
		if !strings.Contains(part, "track_focus(this.fh(") || !strings.Contains(part, "rowPress(") {
			t.Errorf("a row of the layers list needs a focus handle and the Enter rule:\n%s", part)
		}
	}
}

// F6: every check of the receipt shows, the failed ones first; a long list ends in "and N more checks".
func TestReviewReceiptRowsShowEveryCheck(t *testing.T) {
	m := runJS(t, `
const ck = (n, exit) => ({ command: "cmd" + n, exit: exit });
const few = receiptRows(rules, [ck(1, 0), ck(2, 0), ck(3, 0), ck(4, 1)]);
out.fewLen = few.length; out.fewFirst = few[0].text; out.fewFirstOk = few[0].ok;
const many = receiptRows(rules, [ck(1, 0), ck(2, 0), ck(3, 0), ck(4, 0), ck(5, 0), ck(6, 0), ck(7, 0), ck(8, 0), ck(9, 2)]);
out.manyLen = many.length; out.manyFirst = many[0].text; out.manyLast = many[many.length - 1].text;
out.none = receiptRows(rules, undefined).length;
`)
	if m["fewLen"].(float64) != 4 || asString(t, m, "fewFirst") != "cmd4: exit 1" || asBool(t, m, "fewFirstOk") {
		t.Errorf("few = %v", m)
	}
	if m["manyLen"].(float64) != 7 || asString(t, m, "manyFirst") != "cmd9: exit 2" || asString(t, m, "manyLast") != "and 3 more checks" || m["none"].(float64) != 0 {
		t.Errorf("many = %v", m)
	}
	if strings.Contains(methodSource(t, readFile(t, "main.js"), "renderReviewCard"), "slice(0, 3)") {
		t.Error("the card must not cut the receipt at three checks")
	}
}

// anyMethodSource is methodSource that also finds an async method.
func anyMethodSource(t *testing.T, src, name string) string {
	t.Helper()
	src = strings.Replace(src, "\n  async "+name+"(", "\n  "+name+"(", 1)
	return methodSource(t, src, name)
}
