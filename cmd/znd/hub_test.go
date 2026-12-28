package main

// Run B13, turn B13.2: the tests of the read command `znd hub show` (spec 2026-12-06-herdr-panel-hub-pass.md,
// scope steps 1 to 6). Every fixture is a temp folder with made-up project names and headlines. No test runs
// hub_inbox.py, reads a real hub file or uses a real wall term.

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// hubNow is the clock of the tests: noon on 2026-12-10, local time.
func hubNow() time.Time { return time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local) }

func hubDeps(walls ...string) deps {
	return deps{hub: func() hubEnv { return hubEnv{Now: hubNow, WallTerms: walls} }}
}

func hubRun(t *testing.T, d deps, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(append([]string{"hub", "show"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

const hubSnapshotHead = "# Hub inbox - unprocessed project update briefs\n\n"

// bullet makes a NEW or CHANGED bullet in the shape hub_inbox.py writes (row H1).
func bullet(date, project, rel, headline string) string {
	return "- **" + date + "** [" + project + "] `C:\\ZND\\" + strings.ReplaceAll(rel, "/", "\\") + "`" + func() string {
		if headline == "" {
			return ""
		}
		return " - " + headline
	}() + "\n"
}

// snapshot builds the text of hub_inbox.md.
func hubSnap(generated string, counts string, newBullets, changedBullets []string) string {
	s := hubSnapshotHead + "> Generated " + generated + " by `hub_inbox.py`. Do not hand-edit; rerun the tool.\n> " + counts + "\n\n"
	s += "## NEW (never ingested) (" + itoa(len(newBullets)) + ")\n\n"
	if len(newBullets) == 0 {
		s += "_none_\n\n"
	}
	for _, b := range newBullets {
		s += b
	}
	s += "\n## CHANGED since ingest (re-review) (" + itoa(len(changedBullets)) + ")\n\n"
	if len(changedBullets) == 0 {
		s += "_none_\n\n"
	}
	for _, b := range changedBullets {
		s += b
	}
	s += "\n## Already processed (2)\n\n<details><summary>show</summary>\n\n- 2026-11-01 [kettle] `C:\\ZND\\kettle\\04_assets\\hub_agent_update_old.md`\n\n</details>\n"
	return s
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// makeHub writes a hub folder: the two hub files, plus the ledger when given.
func makeHub(t *testing.T, snap, ledger string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "kettle-hub")
	if err := os.MkdirAll(filepath.Join(root, "03_logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	must := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A bullet path is the dev root plus rel, and the dev root is the parent of the hub folder, so the fixture
	// puts the fixed C:\ZND\ of bullet() under the parent of this temp hub.
	snap = strings.ReplaceAll(snap, `C:\ZND\`, filepath.Dir(root)+`\`)
	must(filepath.Join(root, "03_logs", "hub_inbox.md"), snap)
	must(filepath.Join(root, "SESSION_LOG.md"), "log\n")
	if ledger != "" {
		must(filepath.Join(root, "03_logs", "hub_update_ledger.tsv"), ledger)
	}
	return root
}

func ledgerRow(at, note string) string {
	return at + "\tkettle\tSECRET/PATH/brief.md\tabc123\t2026-11-01T10:00:00\t100\t" + note + "\n"
}

const ledgerHead = "# hub_update_ledger - briefs ingested. Append-only.\n# columns: processed_at\tproject\tpath\tsha1\tmtime\tsize\tnote\n"

// threeNewOneChanged is the fixture of the "done when" line: three new briefs of two projects and one changed.
func threeNewOneChanged() string {
	return hubSnap("2026-12-10T09:00:00", "3 new, 1 changed, 2 already processed (6 briefs on disk).",
		[]string{
			bullet("2026-12-10", "kettle", "kettle/04_assets/hub_agent_update_2026-12-10_a.md", "Kettle ships the lid - and the handle"),
			bullet("2026-12-09", "teapot", "teapot/04_assets/hub_agent_update_2026-12-09_b.md", "Teapot gate answered"),
			bullet("2026-12-09", "kettle", "kettle/04_assets/hub_agent_update_2026-12-09_c.md", "Kettle plan"),
		},
		[]string{bullet("2026-12-08", "teapot", "teapot/04_assets/hub_agent_update_2026-12-08_d.md", "Teapot changed")})
}

func showOne(t *testing.T, d deps, root string) hubRoot {
	t.Helper()
	code, out, errs := hubRun(t, d, "--json", "--root", root)
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	var doc hubDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(doc.Roots) != 1 {
		t.Fatalf("%d roots, want 1", len(doc.Roots))
	}
	return doc.Roots[0]
}

func TestHubShowReadsCountsProjectsAndLists(t *testing.T) {
	root := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", "n"))
	r := showOne(t, hubDeps(), root)
	if r.Name != "kettle-hub" || !r.HasHub || r.Problem != "" {
		t.Fatalf("name %q has_hub %v problem %q", r.Name, r.HasHub, r.Problem)
	}
	if r.Counts != (hubCounts{3, 1, 2, 6}) {
		t.Errorf("counts %+v", r.Counts)
	}
	if len(r.New) != 3 || len(r.Changed) != 1 {
		t.Fatalf("lists new %d changed %d", len(r.New), len(r.Changed))
	}
	first := r.New[0]
	if first.Date != "2026-12-10" || first.Project != "kettle" || first.File != "hub_agent_update_2026-12-10_a.md" ||
		first.Rel != "kettle/04_assets/hub_agent_update_2026-12-10_a.md" || first.Headline != "Kettle ships the lid - and the handle" {
		t.Errorf("first new item %+v (the headline may hold a dash, the list keeps the file order)", first)
	}
	// Projects sorted by new descending, then name: kettle (2 new) before teapot (1 new, 1 changed).
	if len(r.Projects) != 2 || r.Projects[0].Project != "kettle" || r.Projects[0].New != 2 || r.Projects[1].Project != "teapot" ||
		r.Projects[1].New != 1 || r.Projects[1].Changed != 1 {
		t.Errorf("projects %+v", r.Projects)
	}
	// The oldest date per project (chosen by lane A) covers new and changed.
	if r.Projects[1].Oldest != "2026-12-08" || r.Projects[0].Oldest != "2026-12-09" {
		t.Errorf("oldest per project %+v", r.Projects)
	}
	if r.OldestDays == nil || *r.OldestDays != 1 {
		t.Errorf("oldest_new_days %v, want 1 (2026-12-09 to noon of 2026-12-10)", r.OldestDays)
	}
	if r.LastPass == nil || *r.LastPass != "2026-12-10" || r.PassState != "waiting" {
		t.Errorf("last_pass %v state %q, want 2026-12-10 and waiting (a new brief exists)", r.LastPass, r.PassState)
	}
	if r.Generated != "2026-12-10T09:00:00"+hubNow().Format("Z07:00") || r.AgeSeconds != 3*3600 {
		t.Errorf("generated %q age %d", r.Generated, r.AgeSeconds)
	}
}

func TestHubShowTopLevelHasNowAndOneObjectPerRootInOrder(t *testing.T) {
	a := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	b := t.TempDir()
	code, out, errs := hubRun(t, hubDeps(), "--json", "--root", b, "--root", a)
	if code != exitOK {
		t.Fatalf("exit %d %s", code, errs)
	}
	var doc hubDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Now != hubNow().Format(time.RFC3339) || len(doc.Roots) != 2 || doc.Roots[0].HasHub || !doc.Roots[1].HasHub {
		t.Errorf("now %q roots %+v", doc.Now, doc.Roots)
	}
	if !strings.Contains(out, `"new":[]`) || strings.Contains(out, `"new":null`) {
		t.Errorf("an empty list must print as [], not null: %s", out)
	}
}

func TestHubShowCountLineWinsOverBullets(t *testing.T) {
	snap := hubSnap("2026-12-10T09:00:00", "5 new, 0 changed, 2 already processed (7 briefs on disk).",
		[]string{bullet("2026-12-10", "kettle", "kettle/04_assets/a.md", "One")}, nil)
	r := showOne(t, hubDeps(), makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if r.Counts.New != 5 || !strings.Contains(r.Problem, "counts and list differ") {
		t.Errorf("counts %+v problem %q", r.Counts, r.Problem)
	}
}

func TestHubShowAFolderWithoutBothHubFilesIsNoHub(t *testing.T) {
	onlyLogs := t.TempDir()
	os.MkdirAll(filepath.Join(onlyLogs, "03_logs"), 0o755)
	os.WriteFile(filepath.Join(onlyLogs, "03_logs", "hub_inbox.md"), []byte(threeNewOneChanged()), 0o644)
	noInbox := t.TempDir()
	os.WriteFile(filepath.Join(noInbox, "SESSION_LOG.md"), []byte("x"), 0o644)
	for name, root := range map[string]string{"no SESSION_LOG.md": onlyLogs, "no inbox file": noInbox} {
		r := showOne(t, hubDeps(), root)
		if r.HasHub || r.Problem != "" || len(r.New) != 0 {
			t.Errorf("%s: %+v, want has_hub false and no problem", name, r)
		}
	}
}

func TestHubShowPassStates(t *testing.T) {
	one := []string{bullet("2026-12-10", "kettle", "kettle/04_assets/a.md", "One")}
	old := []string{bullet("2026-12-08", "kettle", "kettle/04_assets/a.md", "Old one")}
	cases := []struct {
		name, snap, ledger, want string
	}{
		{"empty", hubSnap("2026-12-10T09:00:00", "0 new, 0 changed, 2 already processed (2 briefs on disk).", nil, nil),
			ledgerHead + ledgerRow("2026-12-09T08:00:00", ""), "empty"},
		{"done", hubSnap("2026-12-10T09:00:00", "0 new, 1 changed, 2 already processed (3 briefs on disk).", nil, one),
			ledgerHead + ledgerRow("2026-12-10T08:00:00", ""), "done"},
		{"waiting, last pass yesterday", hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).", one, nil),
			ledgerHead + ledgerRow("2026-12-09T08:00:00", ""), "waiting"},
		{"late, last pass three days ago", hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).", one, nil),
			ledgerHead + ledgerRow("2026-12-07T08:00:00", ""), "late"},
		{"late, oldest brief two days old with a recent pass", hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).", old, nil),
			ledgerHead + ledgerRow("2026-12-10T08:00:00", ""), "late"},
		{"unknown, ledger cannot be parsed", hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).", one, nil),
			ledgerHead + "not a date\tx\ty\n", "unknown"},
		{"unknown, no ledger file", hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).", one, nil),
			"", "unknown"},
	}
	for _, c := range cases {
		r := showOne(t, hubDeps(), makeHub(t, c.snap, c.ledger))
		if r.PassState != c.want {
			t.Errorf("%s: state %q, want %q (problem %q)", c.name, r.PassState, c.want, r.Problem)
		}
		if c.want == "unknown" && r.Problem == "" {
			t.Errorf("%s: unknown needs a problem line", c.name)
		}
	}
}

func TestHubShowDoneBecomesWaitingWhenABriefIsNewAfterThePass(t *testing.T) {
	snap := hubSnap("2026-12-10T11:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).",
		[]string{bullet("2026-12-10", "kettle", "kettle/04_assets/a.md", "After the pass")}, nil)
	r := showOne(t, hubDeps(), makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if r.PassState != "waiting" {
		t.Errorf("state %q, want waiting", r.PassState)
	}
}

func TestHubShowSnapshotAgeIsWholeSecondsAndZeroForTheFuture(t *testing.T) {
	future := hubSnap("2026-12-10T15:00:00", "0 new, 0 changed, 2 already processed (2 briefs on disk).", nil, nil)
	r := showOne(t, hubDeps(), makeHub(t, future, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if r.AgeSeconds != 0 || !strings.Contains(r.Problem, "check the clock") {
		t.Errorf("age %d problem %q, want 0 and check the clock", r.AgeSeconds, r.Problem)
	}
}

// countingSeeker counts the bytes a reader hands out.
type countingSeeker struct {
	io.ReadSeeker
	n int64
}

func (c *countingSeeker) Read(p []byte) (int, error) {
	n, err := c.ReadSeeker.Read(p)
	c.n += int64(n)
	return n, err
}

func TestHubLedgerTailReadsOnlyTheLast8KiB(t *testing.T) {
	var b strings.Builder
	b.WriteString(ledgerHead)
	for b.Len() < 1<<20 {
		b.WriteString(ledgerRow("2020-01-01T00:00:00", "filler filler filler filler"))
	}
	b.WriteString(ledgerRow("2026-12-10T07:00:00", "last"))
	data := b.String()
	cs := &countingSeeker{ReadSeeker: strings.NewReader(data)}
	tail, err := readLedgerTail(cs, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if cs.n > 8192 || len(tail) > 8192 {
		t.Errorf("read %d bytes, kept %d, want at most 8192", cs.n, len(tail))
	}
	if !strings.Contains(string(tail), "2026-12-10T07:00:00") {
		t.Error("the tail lacks the last row")
	}
	// Every kept line is a whole row: it starts with a date. A partial first line would start inside a row.
	whole := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\t`)
	for i, line := range strings.Split(strings.TrimRight(string(tail), "\n"), "\n") {
		if !whole.MatchString(line) {
			t.Errorf("tail line %d is a partial row: %q", i, line)
			break
		}
	}
	if (int64(len(data))-8192)%int64(len(ledgerRow("2020-01-01T00:00:00", "filler filler filler filler"))) == 0 {
		t.Error("the fixture cuts exactly at a row start, so it cannot show a dropped partial line; change the filler")
	}
	// Through the command: a ledger of over 1 MiB gives the last pass.
	root := makeHub(t, threeNewOneChanged(), data)
	r := showOne(t, hubDeps(), root)
	if r.LastPass == nil || *r.LastPass != "2026-12-10" {
		t.Errorf("last_pass %v from a 1 MiB ledger", r.LastPass)
	}
}

func TestHubShowSnapshotOverOneMiBAndLinkEachHaveTheirProblem(t *testing.T) {
	big := makeHub(t, threeNewOneChanged()+strings.Repeat("x", 1<<20), ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	r := showOne(t, hubDeps(), big)
	if !strings.Contains(r.Problem, "inbox file over 1 MiB") || len(r.New) != 0 || r.PassState != "unknown" {
		t.Errorf("big snapshot: problem %q new %d state %q", r.Problem, len(r.New), r.PassState)
	}
	linked := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	real := filepath.Join(t.TempDir(), "real.md")
	os.WriteFile(real, []byte(threeNewOneChanged()), 0o644)
	inbox := filepath.Join(linked, "03_logs", "hub_inbox.md")
	os.Remove(inbox)
	if err := os.Symlink(real, inbox); err != nil {
		t.Skip("symlinks are not allowed here: " + err.Error())
	}
	r = showOne(t, hubDeps(), linked)
	if !strings.Contains(r.Problem, "inbox file is a link") || len(r.New) != 0 {
		t.Errorf("linked snapshot: problem %q new %d", r.Problem, len(r.New))
	}
}

func TestHubShowRefusesBadCalls(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("x"), 0o644)
	var thirteen []string
	for i := 0; i < 13; i++ {
		thirteen = append(thirteen, "--root", dir)
	}
	cases := map[string][]string{
		"no --json":      {"--root", dir},
		"no root":        {"--json"},
		"missing folder": {"--json", "--root", filepath.Join(dir, "missing")},
		"a file":         {"--json", "--root", file},
		"drive letter":   {"--json", "--root", "C:"},
		"drive root":     {"--json", "--root", `C:\`},
		"thirteen roots": append([]string{"--json"}, thirteen...),
		"dry-run":        {"--json", "--root", dir, "--dry-run"},
		"yes":            {"--json", "--root", dir, "--yes"},
		"unknown flag":   {"--json", "--root", dir, "--write"},
	}
	for name, args := range cases {
		code, out, _ := hubRun(t, hubDeps(), args...)
		if code != exitUsage || out != "" {
			t.Errorf("%s: exit %d, stdout %q, want exit 2 and nothing written", name, code, out)
		}
	}
	// Twelve roots are fine.
	var twelve []string
	for i := 0; i < 12; i++ {
		twelve = append(twelve, "--root", dir)
	}
	if code, _, errs := hubRun(t, hubDeps(), append([]string{"--json"}, twelve...)...); code != exitOK {
		t.Errorf("twelve roots: exit %d %s", code, errs)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"hub"}, &out, &errb, hubDeps()); code != exitUsage {
		t.Errorf("znd hub alone: exit %d, want 2", code)
	}
}

func TestHubShowPrintsNoFullPathNoLedgerPathAndNoNote(t *testing.T) {
	root := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", "SECRET-NOTE-XYZ"))
	_, out, _ := hubRun(t, hubDeps(), "--json", "--root", root)
	for _, bad := range []string{root, filepath.ToSlash(root), filepath.Dir(root), "SECRET-NOTE-XYZ", "SECRET/PATH", "abc123"} {
		if strings.Contains(out, bad) {
			t.Errorf("the output holds %q", bad)
		}
	}
	if !strings.Contains(out, `"name":"kettle-hub"`) {
		t.Error("name is the last folder name")
	}
}

func TestHubShowHeadlineIsCutCleanedAndHiddenByAWallTerm(t *testing.T) {
	long := strings.Repeat("a", 200)
	snap := hubSnap("2026-12-10T09:00:00", "3 new, 0 changed, 2 already processed (5 briefs on disk).",
		[]string{
			bullet("2026-12-10", "kettle", "kettle/04_assets/a.md", long),
			bullet("2026-12-10", "kettle", "kettle/04_assets/b.md", "caf\u00e9 \u2013 na\u00efve"),
			bullet("2026-12-10", "kettle", "kettle/04_assets/c.md", "About the ZorbCorp account"),
		}, nil)
	root := makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	r := showOne(t, hubDeps("zorbcorp"), root)
	if len(r.New[0].Headline) != 160 {
		t.Errorf("headline length %d, want 160", len(r.New[0].Headline))
	}
	for _, c := range r.New[1].Headline {
		if c < 0x20 || c > 0x7e {
			t.Errorf("non-ASCII rune %q left in %q", c, r.New[1].Headline)
		}
	}
	if r.New[2].Headline != "(hidden)" {
		t.Errorf("headline %q, want (hidden) for a wall term in any case", r.New[2].Headline)
	}
	_, out, _ := hubRun(t, hubDeps("zorbcorp"), "--json", "--root", root)
	if strings.Contains(strings.ToLower(out), "zorbcorp") {
		t.Error("the wall term is printed")
	}
	// An absent key hides nothing.
	if r := showOne(t, hubDeps(), root); r.New[2].Headline != "About the ZorbCorp account" {
		t.Errorf("no wall terms: headline %q", r.New[2].Headline)
	}
}

func TestHubShowSkipsAndCountsLinesThatDoNotMatch(t *testing.T) {
	snap := hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).",
		[]string{bullet("2026-12-10", "kettle", "kettle/04_assets/a.md", "Fine"), "- a hand edited line without the shape\n", "- **x** broken\n"}, nil)
	r := showOne(t, hubDeps(), makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if len(r.New) != 1 || !strings.Contains(r.Problem, "2 lines not read") {
		t.Errorf("new %d problem %q", len(r.New), r.Problem)
	}
}

func TestHubShowListsAreCappedAt200ButCountsAreNot(t *testing.T) {
	var many []string
	for i := 0; i < 230; i++ {
		many = append(many, bullet("2026-12-10", "kettle", "kettle/04_assets/b"+itoa(i)+".md", "h"))
	}
	snap := hubSnap("2026-12-10T09:00:00", "230 new, 0 changed, 2 already processed (232 briefs on disk).", many, nil)
	r := showOne(t, hubDeps(), makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if len(r.New) != 200 || r.Counts.New != 230 || r.Problem != "" || r.Projects[0].New != 230 {
		t.Errorf("list %d counts %+v problem %q project %+v", len(r.New), r.Counts, r.Problem, r.Projects)
	}
}

func TestHubShowBriefOutsideTheDevRootHasNoRel(t *testing.T) {
	snap := hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).", nil, nil)
	snap = strings.Replace(snap, "_none_\n", "- **2026-12-10** [kettle] `D:\\other\\a.md` - Elsewhere\n", 1)
	r := showOne(t, hubDeps(), makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if len(r.New) != 1 || r.New[0].Rel != "" || r.New[0].File != "a.md" {
		t.Errorf("items %+v", r.New)
	}
}

func TestHubShowCreatesChangesAndDeletesNoFile(t *testing.T) {
	root := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	list := func() string {
		var b strings.Builder
		filepath.Walk(filepath.Dir(root), func(p string, fi os.FileInfo, err error) error {
			if err == nil {
				b.WriteString(p + "|" + itoa(int(fi.Size())) + "|" + fi.ModTime().String() + "\n")
			}
			return nil
		})
		return b.String()
	}
	before := list()
	hubRun(t, hubDeps(), "--json", "--root", root)
	if after := list(); after != before {
		t.Errorf("the command changed the folder:\n%s\n---\n%s", before, after)
	}
}

func TestReadWallTermsFromZndJSON(t *testing.T) {
	dir := t.TempDir()
	if got, err := readWallTerms(dir); got != nil || err != nil {
		t.Errorf("no file: %v %v", got, err)
	}
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "znd.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"wall_terms":["Aa","bb"],"other":1}`)
	if got, err := readWallTerms(dir); err != nil || len(got) != 2 || got[0] != "aa" || got[1] != "bb" {
		t.Errorf("terms %v %v, want lower case", got, err)
	}
	write(`{"other":1}`)
	if got, err := readWallTerms(dir); got != nil || err != nil {
		t.Errorf("no key: %v %v", got, err)
	}
	for _, body := range []string{`{broken`, "", `{"wall_terms":"aa"}`} {
		write(body)
		if _, err := readWallTerms(dir); err == nil {
			t.Errorf("%q: no error", body)
		}
	}
}

// A znd.json that cannot be read leaves the walls unknown, so no headline and no
// deadline text is shown. This holds for the file next to the exe and in the
// data folder.
func TestBrokenZndJSONHidesTheHubHeadlines(t *testing.T) {
	root := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", "n"))
	for _, where := range []string{"exe", "data"} {
		exeDir, dataDir := t.TempDir(), t.TempDir()
		broken := exeDir
		if where == "data" {
			broken = dataDir
		}
		if err := os.WriteFile(filepath.Join(broken, "znd.json"), []byte(`{broken`), 0o644); err != nil {
			t.Fatal(err)
		}
		env := realHubEnv(exeDir, dataDir)
		env.Now = hubNow
		got := showOne(t, deps{hub: func() hubEnv { return env }}, root)
		if len(got.New) == 0 {
			t.Fatalf("%s: no rows to check", where)
		}
		for _, item := range append(got.New, got.Changed...) {
			if item.Headline != hubHidden {
				t.Errorf("%s: headline %q is shown", where, item.Headline)
			}
		}
		row, ok := hubDeadlineRowOf("| **2026-12-31** | Kettle | Ship | |", 1, env.WallTerms)
		if !ok || row.Item != "private row" || row.Project != "" {
			t.Errorf("%s: deadline row %+v is shown", where, row)
		}
	}
}

func TestHubShowWithNothingToReadFails(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"hub", "show", "--json", "--root", t.TempDir()}, &out, &errb, deps{}); code != exitFailed {
		t.Errorf("exit %d, want 1 when no environment is wired", code)
	}
}

// F1 of the B13.3 check: rel is the path below the parent of the hub folder, the folder the mod joins it to.
func TestHubShowRelRoundTripsForAHubOutsideCZND(t *testing.T) {
	root := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	r := showOne(t, hubDeps(), root)
	if len(r.New) != 3 || r.New[0].Rel != "kettle/04_assets/hub_agent_update_2026-12-10_a.md" {
		t.Fatalf("rel %+v, want the path below the parent of the hub folder", r.New)
	}
	// The mod joins the parent of the space folder with rel (briefFile), which must give the bullet path back.
	got := filepath.Join(filepath.Dir(root), filepath.FromSlash(r.New[0].Rel))
	want := filepath.Join(filepath.Dir(root), "kettle", "04_assets", "hub_agent_update_2026-12-10_a.md")
	if got != want {
		t.Errorf("parent plus rel = %q, want %q", got, want)
	}
}

func TestHubShowBriefBelowADifferentTreeThanTheHubParentHasNoRel(t *testing.T) {
	snap := hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 2 already processed (3 briefs on disk).", nil, nil)
	snap = strings.Replace(snap, "_none_\n", "- **2026-12-10** [kettle] `"+`C:\ZND\kettle\a.md`+"` - Elsewhere\n", 1)
	root := makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	// makeHub moved every C:\ZND\ under the temp parent; put one back that is not below it.
	p := filepath.Join(root, "03_logs", "hub_inbox.md")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.ReplaceAll(string(b), filepath.Dir(root)+`\kettle\a.md`, `C:\Other\kettle\a.md`)), 0o644)
	r := showOne(t, hubDeps(), root)
	if len(r.New) != 1 || r.New[0].Rel != "" {
		t.Errorf("items %+v, want an empty rel for a path outside the parent of the hub folder", r.New)
	}
}

// F4: rule 17 needs the exact time of the last pass and the oldest new date, not only a date.
func TestHubShowGivesTheExactLastPassTimeAndTheOldestNewDate(t *testing.T) {
	r := showOne(t, hubDeps(), makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:15:30", "")))
	if r.LastPassAt == nil || !strings.HasPrefix(*r.LastPassAt, "2026-12-10T08:15:30") {
		t.Errorf("last_pass_at %v, want the ledger time in local RFC 3339", r.LastPassAt)
	}
	if r.OldestNew == nil || *r.OldestNew != "2026-12-09" {
		t.Errorf("oldest_new %v, want 2026-12-09 (the oldest NEW brief, not the changed one)", r.OldestNew)
	}
	none := showOne(t, hubDeps(), makeHub(t, threeNewOneChanged(), ""))
	if none.LastPassAt != nil {
		t.Errorf("no ledger: last_pass_at %v, want null", none.LastPassAt)
	}
}

// F5: a snapshot with no readable Generated line must not look fresh.
func TestHubShowSnapshotWithoutAGeneratedTimeIsUnknownWithAProblem(t *testing.T) {
	snap := strings.Replace(threeNewOneChanged(), "> Generated 2026-12-10T09:00:00 by `hub_inbox.py`. Do not hand-edit; rerun the tool.\n", "", 1)
	r := showOne(t, hubDeps(), makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if !strings.Contains(r.Problem, "inbox file has no generated time") || r.PassState != "unknown" || r.Generated != "" {
		t.Errorf("problem %q state %q generated %q", r.Problem, r.PassState, r.Generated)
	}
	if r.Counts.New != 3 {
		t.Errorf("counts %+v: the count line still gives the counts", r.Counts)
	}
	bad := strings.Replace(threeNewOneChanged(), "2026-12-10T09:00:00 by", "yesterday by", 1)
	r = showOne(t, hubDeps(), makeHub(t, bad, ledgerHead+ledgerRow("2026-12-10T08:00:00", "")))
	if !strings.Contains(r.Problem, "inbox file has no generated time") || r.PassState != "unknown" {
		t.Errorf("an unparseable time: problem %q state %q", r.Problem, r.PassState)
	}
}

// F6: no link is followed, the ledger and the root included (scope step 5).
func TestHubShowLedgerAndRootThatAreLinksGiveAProblem(t *testing.T) {
	hub := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	ledger := filepath.Join(hub, "03_logs", "hub_update_ledger.tsv")
	real := filepath.Join(t.TempDir(), "real.tsv")
	os.WriteFile(real, []byte(ledgerHead+ledgerRow("2026-12-10T08:00:00", "")), 0o644)
	os.Remove(ledger)
	if err := os.Symlink(real, ledger); err != nil {
		t.Skip("symlinks are not allowed here: " + err.Error())
	}
	r := showOne(t, hubDeps(), hub)
	if !strings.Contains(r.Problem, "ledger is a link") || r.LastPass != nil || r.PassState != "unknown" {
		t.Errorf("linked ledger: problem %q last_pass %v state %q", r.Problem, r.LastPass, r.PassState)
	}
	good := makeHub(t, threeNewOneChanged(), ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	via := filepath.Join(t.TempDir(), "via-link")
	if err := os.Symlink(good, via); err != nil {
		t.Skip("symlinks are not allowed here: " + err.Error())
	}
	r = showOne(t, hubDeps(), via)
	if r.HasHub || !strings.Contains(r.Problem, "root is a link") || len(r.New) != 0 {
		t.Errorf("linked root: has_hub %v problem %q new %d", r.HasHub, r.Problem, len(r.New))
	}
}

// The "done when" line: a refused call writes nothing, shown by a folder listing before and after.
func TestHubShowRefusedCallCreatesNoFile(t *testing.T) {
	dir := t.TempDir()
	list := func() string {
		var b strings.Builder
		filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
			if err == nil {
				b.WriteString(p + "|" + itoa(int(fi.Size())) + "\n")
			}
			return nil
		})
		return b.String()
	}
	before := list()
	code, out, _ := hubRun(t, hubDeps(), "--json", "--root", filepath.Join(dir, "missing"))
	if code != exitUsage || out != "" {
		t.Errorf("exit %d stdout %q, want 2 and nothing", code, out)
	}
	if after := list(); after != before {
		t.Errorf("a refused call changed the folder:\n%s\n---\n%s", before, after)
	}
}

// fakeLink is a file info that says "link", so the link rule is proved where symlinks need a privilege.
type fakeLink struct{ os.FileInfo }

func (fakeLink) Mode() os.FileMode { return os.ModeSymlink }

func TestHubIsLinkSeesALinkAndNotAFile(t *testing.T) {
	fi, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if hubIsLink(fi) || !hubIsLink(fakeLink{fi}) {
		t.Error("hubIsLink must be true for a link and false for a folder")
	}
}

// A private name can also stand in the project, the file name and the path of a
// brief. The whole output shows none of them, also with unknown walls.
func TestHubShowHidesAPrivateNameInEveryField(t *testing.T) {
	snap := hubSnap("2026-12-10T09:00:00", "1 new, 0 changed, 0 already processed (1 briefs on disk).",
		[]string{bullet("2026-12-10", "zorbcorp", "zorbcorp/04_assets/hub_agent_update_zorbcorp.md", "A plain headline")}, nil)
	root := makeHub(t, snap, ledgerHead+ledgerRow("2026-12-10T08:00:00", ""))
	for name, walls := range map[string][]string{"a wall term": {"zorbcorp"}, "unknown walls": {""}} {
		_, out, _ := hubRun(t, hubDeps(walls...), "--json", "--root", root)
		if !strings.Contains(out, hubHidden) || strings.Contains(strings.ToLower(out), "zorbcorp") {
			t.Errorf("%s: a private name is printed:\n%s", name, out)
		}
	}
}
