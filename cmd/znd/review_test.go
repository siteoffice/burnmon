package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/centre"
)

// The recorded gh answer of the tests: made-up names only.
const ghViewRecorded = `{"number":7,"title":"Add the demo reader","headRefName":"work/someone/demo-reader","baseRefName":"main",
"state":"OPEN","isDraft":false,"headRefOid":"aaaa1111bbbb2222cccc3333dddd4444eeee5555","reviewDecision":"",
"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}],
"files":[{"path":".gitignore","additions":1,"deletions":0},{"path":"cmd/demo/run.go","additions":3,"deletions":1},
{"path":"cmd/demo/run_test.go","additions":5,"deletions":0},{"path":"README.md","additions":2,"deletions":0}]}`

const ghDiffRecorded = `diff --git a/.gitignore b/.gitignore
--- a/.gitignore
+++ b/.gitignore
@@ -1,1 +1,2 @@
 old
+new
diff --git a/cmd/demo/run.go b/cmd/demo/run.go
--- a/cmd/demo/run.go
+++ b/cmd/demo/run.go
@@ -10,3 +10,5 @@
 a
-b
+exec.Command("x")
+c
diff --git a/cmd/demo/run_test.go b/cmd/demo/run_test.go
--- a/cmd/demo/run_test.go
+++ b/cmd/demo/run_test.go
@@ -1,1 +1,2 @@
 a
+exec.Command("y")
diff --git a/README.md b/README.md
--- a/README.md
+++ b/README.md
@@ -1,1 +1,2 @@
 a
+b
`

func fakeGh(view, diff string, err error) func(dir string, args ...string) ([]byte, error) {
	return func(dir string, args ...string) ([]byte, error) {
		if err != nil {
			return nil, err
		}
		if len(args) >= 2 && args[0] == "pr" && args[1] == "view" {
			return []byte(view), nil
		}
		if len(args) >= 2 && args[0] == "pr" && args[1] == "diff" {
			return []byte(diff), nil
		}
		return nil, errors.New("unexpected gh call: " + strings.Join(args, " "))
	}
}

func reviewDeps(env reviewEnv) deps {
	return deps{review: func() reviewEnv { return env }}
}

func reviewCmd(t *testing.T, env reviewEnv, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(append([]string{"review"}, args...), &out, &errb, reviewDeps(env))
	return code, out.String(), errb.String()
}

func fixedNow() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }

func writeReceipts(t *testing.T, repo string, lines ...string) {
	t.Helper()
	p := filepath.Join(repo, "_log", "runs", "git-flow.ndjson")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

const headSHA = "aaaa1111bbbb2222cccc3333dddd4444eeee5555"

func receipt(step, sha, outcome, ts, branch string) string {
	return `{"ts":"` + ts + `","step":"` + step + `","branch":"` + branch + `","sha_after":"` + sha + `","outcome":"` + outcome +
		`","checks":[{"command":"go vet ./...","exit":0,"seconds":1.5},{"command":"go test ./... -count=1","exit":0,"seconds":9}]}`
}

func showDoc(t *testing.T, env reviewEnv, repo string) reviewShow {
	t.Helper()
	code, out, errb := reviewCmd(t, env, "show", "--json", "--cwd", repo, "--pr", "7")
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errb)
	}
	var doc reviewShow
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not json: %v\n%s", err, out)
	}
	return doc
}

func TestReviewShowFromRecordedGhAnswer(t *testing.T) {
	repo := t.TempDir()
	doc := showDoc(t, reviewEnv{Gh: fakeGh(ghViewRecorded, ghDiffRecorded, nil), Now: fixedNow}, repo)
	if doc.PR.Number != 7 || doc.PR.Branch != "work/someone/demo-reader" || doc.PR.Base != "main" || doc.PR.HeadSHA != headSHA || doc.PR.Checks != "pass" || doc.PR.State != "OPEN" {
		t.Fatalf("pr = %+v", doc.PR)
	}
	if len(doc.Files) != 4 {
		t.Fatalf("files = %+v", doc.Files)
	}
	want := map[string]string{".gitignore": "policy", "cmd/demo/run.go": "acting", "cmd/demo/run_test.go": "tests", "README.md": "docs"}
	for _, f := range doc.Files {
		if want[f.Path] != f.Layer {
			t.Errorf("%s in layer %q, want %q", f.Path, f.Layer, want[f.Path])
		}
		if f.Path == "cmd/demo/run.go" && (f.Adds != 3 || f.Dels != 1 || len(f.ActingLines) != 1 || f.ActingLines[0] != 11) {
			t.Errorf("run.go = %+v", f)
		}
	}
	if doc.LayerCounts["policy"] != 1 || doc.LayerCounts["acting"] != 1 || doc.LayerCounts["tests"] != 1 || doc.LayerCounts["docs"] != 1 || doc.LayerCounts["code"] != 0 {
		t.Errorf("layer counts = %v", doc.LayerCounts)
	}
	if doc.Totals.Files != 4 || doc.Totals.Adds != 11 || doc.Totals.Dels != 1 {
		t.Errorf("totals = %+v", doc.Totals)
	}
	if doc.Source.Via != "gh" || doc.Source.ReadAt == "" {
		t.Errorf("source = %+v", doc.Source)
	}
}

func TestReviewShowIsReadOnly(t *testing.T) {
	env := reviewEnv{Gh: fakeGh(ghViewRecorded, ghDiffRecorded, nil), Now: fixedNow}
	for _, flag := range []string{"--yes", "--dry-run"} {
		if code, _, _ := reviewCmd(t, env, "show", "--json", "--cwd", t.TempDir(), "--pr", "7", flag); code != exitUsage {
			t.Errorf("%s: exit %d, want %d", flag, code, exitUsage)
		}
	}
	if code, _, _ := reviewCmd(t, env, "show", "--json", "--cwd", t.TempDir()); code != exitUsage {
		t.Errorf("no --pr: exit %d, want usage", code)
	}
	if code, _, _ := reviewCmd(t, env, "show", "--json", "--cwd", t.TempDir(), "--pr", "x"); code != exitUsage {
		t.Errorf("bad --pr: exit %d, want usage", code)
	}
	if code, _, _ := reviewCmd(t, env, "other"); code != exitUsage {
		t.Errorf("unknown sub: exit %d, want usage", code)
	}
}

// Only a check receipt with outcome pass and sha_after equal to head_sha counts; a newer receipt on another
// commit does not.
func TestReviewPassReceipt(t *testing.T) {
	repo := t.TempDir()
	br := "work/someone/demo-reader"
	writeReceipts(t, repo,
		receipt("check", headSHA, "pass", "2026-12-09T10:00:00Z", br),
		receipt("check", "ffff0000ffff0000ffff0000ffff0000ffff0000", "pass", "2026-12-09T11:00:00Z", br),
		receipt("save", headSHA, "pass", "2026-12-09T11:30:00Z", br),
		receipt("check", headSHA, "fail", "2026-12-09T11:40:00Z", br))
	doc := showDoc(t, reviewEnv{Gh: fakeGh(ghViewRecorded, ghDiffRecorded, nil), Now: fixedNow}, repo)
	r := doc.Receipt
	if !r.Found || r.Step != "check" || r.AgeS != 2*3600 || len(r.Checks) != 2 || r.Checks[1].Command != "go test ./... -count=1" || r.Checks[1].Exit != 0 {
		t.Fatalf("receipt = %+v", r)
	}
}

func TestReviewReceiptWords(t *testing.T) {
	br := "work/someone/demo-reader"
	cases := []struct {
		name  string
		lines []string
		want  string
	}{
		{"absent", nil, "no pass receipt: this repo has no siteoffice-git receipts"},
		{"other commit", []string{receipt("check", "ffff0000ffff0000ffff0000ffff0000ffff0000", "pass", "2026-12-09T11:00:00Z", br)}, "no pass receipt for this commit"},
		{"other branch", []string{receipt("check", "ffff0000ffff0000ffff0000ffff0000ffff0000", "pass", "2026-12-09T11:00:00Z", "work/else/other")}, "no receipt on this machine"},
	}
	for _, c := range cases {
		repo := t.TempDir()
		if c.lines != nil {
			writeReceipts(t, repo, c.lines...)
		}
		doc := showDoc(t, reviewEnv{Gh: fakeGh(ghViewRecorded, ghDiffRecorded, nil), Now: fixedNow}, repo)
		if doc.Receipt.Found || doc.Receipt.Reason != c.want {
			t.Errorf("%s: receipt = %+v, want reason %q", c.name, doc.Receipt, c.want)
		}
	}
}

func TestReviewReportFiles(t *testing.T) {
	repo, dir := t.TempDir(), t.TempDir()
	mk := func(name string, age time.Duration) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		ts := fixedNow().Add(-age)
		os.Chtimes(p, ts, ts)
	}
	mk("2026-12-08_demo-reader_sprint_report.md", 48*time.Hour)
	mk("2026-12-09_demo-reader_sprint_report.md", 3*time.Hour)
	mk("2026-12-09_demo-reader_blind_check.md", 5*time.Hour)
	mk("2026-12-09_other_sprint_report.md", time.Hour)
	doc := showDoc(t, reviewEnv{Gh: fakeGh(ghViewRecorded, ghDiffRecorded, nil), Now: fixedNow, ReportDirs: []string{dir}}, repo)
	if doc.Reports.SprintReport == nil || filepath.Base(doc.Reports.SprintReport.Path) != "2026-12-09_demo-reader_sprint_report.md" || doc.Reports.SprintReport.AgeS != 3*3600 {
		t.Fatalf("sprint report = %+v", doc.Reports.SprintReport)
	}
	if doc.Reports.BlindCheck == nil || filepath.Base(doc.Reports.BlindCheck.Path) != "2026-12-09_demo-reader_blind_check.md" {
		t.Fatalf("blind check = %+v", doc.Reports.BlindCheck)
	}
	if doc.Reports.Slug != "demo-reader" {
		t.Errorf("slug = %q", doc.Reports.Slug)
	}
	none := showDoc(t, reviewEnv{Gh: fakeGh(ghViewRecorded, ghDiffRecorded, nil), Now: fixedNow}, repo)
	if none.Reports.SprintReport != nil || none.Reports.BlindCheck != nil {
		t.Errorf("empty review_report_dirs gave %+v", none.Reports)
	}
}

func TestReadReportDirsFromZndJSON(t *testing.T) {
	dir := t.TempDir()
	if got := readReportDirs(dir); len(got) != 0 {
		t.Fatalf("no file gave %v", got)
	}
	os.WriteFile(filepath.Join(dir, "znd.json"), []byte(`{"review_report_dirs":["C:\\a","C:\\b"],"gate_without_snapshot":"refuse"}`), 0o644)
	got := readReportDirs(dir)
	if len(got) != 2 || got[0] != `C:\a` || got[1] != `C:\b` {
		t.Fatalf("dirs = %v", got)
	}
	os.WriteFile(filepath.Join(dir, "znd.json"), []byte(`{broken`), 0o644)
	if got := readReportDirs(dir); len(got) != 0 {
		t.Fatalf("broken file gave %v", got)
	}
}

func TestReviewGhMissingAndSignedOutUseTheFixedLines(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{{centre.ErrGhMissing, centre.GhMissingLine}, {centre.ErrGhSignedOut, centre.GhSignedOutLine}} {
		code, out, errb := reviewCmd(t, reviewEnv{Gh: fakeGh("", "", c.err), Now: fixedNow}, "show", "--json", "--cwd", t.TempDir(), "--pr", "7")
		if code != exitFailed || out != "" || !strings.Contains(errb, c.want) {
			t.Errorf("code %d out %q err %q, want the line %q", code, out, errb, c.want)
		}
	}
}

func TestReviewDiffTooSlowAndTooLarge(t *testing.T) {
	doc := showDoc(t, reviewEnv{Gh: func(dir string, args ...string) ([]byte, error) {
		if args[1] == "view" {
			return []byte(ghViewRecorded), nil
		}
		return nil, errors.New("gh took over 30 s")
	}, Now: fixedNow}, t.TempDir())
	if doc.DiffNote != "diff too slow, layers by path" || len(doc.Files) != 4 {
		t.Fatalf("note %q files %d", doc.DiffNote, len(doc.Files))
	}
	for _, f := range doc.Files {
		if len(f.ActingLines) != 0 {
			t.Errorf("%s has acting lines without a diff", f.Path)
		}
	}
	old := reviewMaxDiff
	reviewMaxDiff = 100
	defer func() { reviewMaxDiff = old }()
	doc = showDoc(t, reviewEnv{Gh: fakeGh(ghViewRecorded, ghDiffRecorded, nil), Now: fixedNow}, t.TempDir())
	if doc.DiffNote != "diff too large, layers by path" {
		t.Fatalf("note %q", doc.DiffNote)
	}
	for _, f := range doc.Files {
		if len(f.ActingLines) != 0 {
			t.Errorf("%s has acting lines for a too large diff", f.Path)
		}
	}
	if doc.Files[1].Layer != "code" {
		t.Errorf("run.go layer %q: without the diff it is plain code", doc.Files[1].Layer)
	}
}

func diffDoc(t *testing.T, env reviewEnv, args ...string) reviewDiff {
	t.Helper()
	code, out, errb := reviewCmd(t, env, append([]string{"diff", "--json", "--cwd", t.TempDir(), "--pr", "7"}, args...)...)
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errb)
	}
	var d reviewDiff
	if err := json.Unmarshal([]byte(out), &d); err != nil {
		t.Fatalf("not json: %v\n%s", err, out)
	}
	return d
}

func TestReviewDiffCapsAtLines(t *testing.T) {
	var b strings.Builder
	b.WriteString("diff --git a/big.go b/big.go\n--- a/big.go\n+++ b/big.go\n@@ -1,0 +1,600 @@\n")
	for i := 0; i < 600; i++ {
		b.WriteString("+line\n")
	}
	env := reviewEnv{Gh: fakeGh("", b.String(), nil), Now: fixedNow}
	d := diffDoc(t, env, "--file", "big.go")
	if d.LinesTotal != 604 || d.LinesShown != 400 || !d.Truncated || strings.Count(d.Text, "\n") != 399 {
		t.Fatalf("total %d shown %d truncated %v newlines %d", d.LinesTotal, d.LinesShown, d.Truncated, strings.Count(d.Text, "\n"))
	}
	d = diffDoc(t, env, "--file", "big.go", "--lines", "50")
	if d.LinesShown != 50 {
		t.Fatalf("shown %d with --lines 50", d.LinesShown)
	}
	d = diffDoc(t, env, "--file", "big.go", "--lines", "99999")
	if d.LinesShown != 604 || d.Truncated {
		t.Fatalf("--lines is capped at 2000: shown %d truncated %v", d.LinesShown, d.Truncated)
	}
}

func TestReviewDiffSecretAndBinary(t *testing.T) {
	diff := "diff --git a/deploy/credentials.json b/deploy/credentials.json\n--- a/deploy/credentials.json\n+++ b/deploy/credentials.json\n@@ -1,1 +1,2 @@\n a\n+token\n" +
		"diff --git a/img/pic.png b/img/pic.png\nBinary files a/img/pic.png and b/img/pic.png differ\n"
	env := reviewEnv{Gh: fakeGh("", diff, nil), Now: fixedNow}
	s := diffDoc(t, env, "--file", "deploy/credentials.json")
	if s.Text != "" || s.Reason == "" || !strings.Contains(s.Reason, "secret") {
		t.Fatalf("secret = %+v", s)
	}
	b := diffDoc(t, env, "--file", "img/pic.png")
	if b.Text != "" || b.Reason != "binary" {
		t.Fatalf("binary = %+v", b)
	}
	m := diffDoc(t, env, "--file", "nope.go")
	if m.Text != "" || m.Reason != "file not in this pull request" {
		t.Fatalf("missing = %+v", m)
	}
}

func TestReviewDiffNeedsFileAndIsReadOnly(t *testing.T) {
	env := reviewEnv{Gh: fakeGh("", ghDiffRecorded, nil), Now: fixedNow}
	if code, _, _ := reviewCmd(t, env, "diff", "--json", "--cwd", t.TempDir(), "--pr", "7"); code != exitUsage {
		t.Errorf("no --file: exit %d", code)
	}
	if code, _, _ := reviewCmd(t, env, "diff", "--json", "--cwd", t.TempDir(), "--pr", "7", "--file", "a", "--yes"); code != exitUsage {
		t.Errorf("--yes: exit %d", code)
	}
}

// A binary file in show reads binary, and a renamed file shows both paths.
func TestReviewShowBinaryFlag(t *testing.T) {
	view := `{"number":7,"title":"t","headRefName":"b","baseRefName":"main","state":"OPEN","headRefOid":"` + headSHA + `","statusCheckRollup":[],
"files":[{"path":"img/pic.png","additions":0,"deletions":0}]}`
	diff := "diff --git a/img/pic.png b/img/pic.png\nBinary files a/img/pic.png and b/img/pic.png differ\n"
	doc := showDoc(t, reviewEnv{Gh: fakeGh(view, diff, nil), Now: fixedNow}, t.TempDir())
	if !doc.Files[0].Binary || doc.PR.Checks != "" {
		t.Fatalf("file %+v checks %q", doc.Files[0], doc.PR.Checks)
	}
}

// --pr current lets gh pick the pull request of the checked-out branch: the Git panel row has the number of
// open pull requests but not the number of this branch's one.
func TestReviewPrCurrentOmitsTheNumber(t *testing.T) {
	var calls [][]string
	gh := func(dir string, args ...string) ([]byte, error) {
		calls = append(calls, args)
		if args[1] == "view" {
			return []byte(ghViewRecorded), nil
		}
		return []byte(ghDiffRecorded), nil
	}
	code, out, errb := reviewCmd(t, reviewEnv{Gh: gh, Now: fixedNow}, "show", "--json", "--cwd", t.TempDir(), "--pr", "current")
	if code != exitOK || !strings.Contains(out, `"number":7`) {
		t.Fatalf("exit %d out %q err %q", code, out, errb)
	}
	for _, c := range calls {
		for _, a := range c {
			if a == "current" || a == "0" {
				t.Errorf("gh got %v: the word current or 0 must not reach gh", c)
			}
		}
	}
	if len(calls) != 2 || calls[0][2] != "--json" || calls[1][2:] != nil && len(calls[1]) != 2 {
		t.Errorf("calls = %v", calls)
	}
}
