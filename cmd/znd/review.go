package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/centre"
	"burnmon/internal/fsutil"
)

const reviewUsage = "usage: znd review show --json --cwd <repo> --pr <n|current>\n" +
	"       znd review diff --json --cwd <repo> --pr <n|current> --file <path> [--lines <n>]\n" +
	"       znd review list --json --cwd <repo>   (read commands)"

// Limits of the diff read: the default and the most lines of one file, and the most bytes of one pull request
// diff before only the layers by path are given. reviewMaxDiff is a variable so a test can lower it.
const (
	reviewDefaultLines = 400
	reviewMaxLines     = 2000
	reviewGhTimeout    = 30 * time.Second
)

var reviewMaxDiff = 8 << 20

const (
	noteTooLarge = "diff too large, layers by path"
	noteTooSlow  = "diff too slow, layers by path"
)

// reviewEnv is what the read command review needs: gh, the folders of sprint and blind check reports, and the
// clock. Tests inject fakes.
type reviewEnv struct {
	Gh         func(dir string, args ...string) ([]byte, error)
	ReportDirs []string
	Now        func() time.Time
}

type reviewPR struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Branch  string `json:"branch"`
	Base    string `json:"base"`
	State   string `json:"state"`
	Draft   bool   `json:"draft"`
	HeadSHA string `json:"head_sha"`
	Review  string `json:"review"`
	Checks  string `json:"checks"`
}

type reviewTotals struct {
	Files int `json:"files"`
	Adds  int `json:"adds"`
	Dels  int `json:"dels"`
}

type receiptCheck struct {
	Command string  `json:"command"`
	Exit    int     `json:"exit"`
	Seconds float64 `json:"seconds"`
}

type reviewReceipt struct {
	Found  bool           `json:"found"`
	Step   string         `json:"step,omitempty"`
	TS     string         `json:"ts,omitempty"`
	AgeS   int64          `json:"age_s,omitempty"`
	Checks []receiptCheck `json:"checks,omitempty"`
	Reason string         `json:"reason,omitempty"`
}

type reportFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	AgeS int64  `json:"age_s"`
}

type reviewReports struct {
	Slug         string      `json:"slug"`
	SprintReport *reportFile `json:"sprint_report"`
	BlindCheck   *reportFile `json:"blind_check"`
}

type reviewSource struct {
	Via    string `json:"via"`
	ReadAt string `json:"read_at"`
}

// reviewShow is the document of znd review show --json.
type reviewShow struct {
	PR          reviewPR       `json:"pr"`
	Files       []reviewFile   `json:"files"`
	LayerCounts map[string]int `json:"layer_counts"`
	Totals      reviewTotals   `json:"totals"`
	Receipt     reviewReceipt  `json:"receipt"`
	Reports     reviewReports  `json:"reports"`
	Source      reviewSource   `json:"source"`
	DiffNote    string         `json:"diff_note"`
}

// reviewDiff is the document of znd review diff --json.
type reviewDiff struct {
	Path       string `json:"path"`
	Text       string `json:"text"`
	LinesTotal int    `json:"lines_total"`
	LinesShown int    `json:"lines_shown"`
	Truncated  bool   `json:"truncated"`
	Reason     string `json:"reason,omitempty"`
}

type ghViewDoc struct {
	Number            int             `json:"number"`
	Title             string          `json:"title"`
	HeadRefName       string          `json:"headRefName"`
	BaseRefName       string          `json:"baseRefName"`
	State             string          `json:"state"`
	IsDraft           bool            `json:"isDraft"`
	HeadRefOid        string          `json:"headRefOid"`
	ReviewDecision    string          `json:"reviewDecision"`
	StatusCheckRollup json.RawMessage `json:"statusCheckRollup"`
	Files             []struct {
		Path      string `json:"path"`
		Additions int    `json:"additions"`
		Deletions int    `json:"deletions"`
	} `json:"files"`
}

const ghViewFields = "number,title,headRefName,baseRefName,state,isDraft,headRefOid,reviewDecision,statusCheckRollup,files"

// runReview is the read command review: show (one pull request as layers by risk) and diff (the diff of one
// file). It takes neither --dry-run nor --yes (exit 2), changes nothing and writes no audit line. It runs gh
// and reads git-flow receipts and report folders; the mod runs only znd (A-L7).
func runReview(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, reviewUsage)
		return exitUsage
	}
	sub, rest := args[0], args[1:]
	if sub != "show" && sub != "diff" && sub != "list" {
		fmt.Fprintf(stderr, "unknown review command %q\n%s\n", sub, reviewUsage)
		return exitUsage
	}
	allowed := map[string][]string{"show": {"--cwd", "--pr"}, "diff": {"--cwd", "--pr", "--file", "--lines"}, "list": {"--cwd"}}[sub]
	opt := map[string]string{}
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd review is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
			continue
		}
		known := false
		for _, n := range allowed {
			known = known || a == n
		}
		if !known {
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, reviewUsage)
			return exitUsage
		}
		if i+1 >= len(rest) {
			fmt.Fprintf(stderr, "%s needs a value\n%s\n", a, reviewUsage)
			return exitUsage
		}
		i++
		opt[a] = rest[i]
	}
	pr, err := strconv.Atoi(opt["--pr"])
	if opt["--pr"] == "current" {
		pr, err = 0, nil // gh picks the pull request of the branch checked out in --cwd
	}
	if sub == "list" {
		pr, err = 1, nil // list reads every open pull request, it has no --pr
	}
	if opt["--cwd"] == "" || err != nil || (pr <= 0 && opt["--pr"] != "current") {
		fmt.Fprintf(stderr, "znd review %s needs --cwd and --pr with a pull request number or the word current\n%s\n", sub, reviewUsage)
		return exitUsage
	}
	lines := reviewDefaultLines
	if v, ok := opt["--lines"]; ok {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			fmt.Fprintf(stderr, "--lines needs a whole number above 0\n%s\n", reviewUsage)
			return exitUsage
		}
		lines = n
		if lines > reviewMaxLines {
			lines = reviewMaxLines
		}
	}
	if sub == "diff" && opt["--file"] == "" {
		fmt.Fprintf(stderr, "znd review diff needs --file\n%s\n", reviewUsage)
		return exitUsage
	}
	if d.review == nil {
		fmt.Fprintln(stderr, "znd review has nothing to read here")
		return exitFailed
	}
	env := d.review()
	if env.Now == nil {
		env.Now = time.Now
	}
	var doc interface{}
	if sub == "show" {
		doc, err = reviewShowDoc(env, opt["--cwd"], pr)
	} else if sub == "list" {
		doc, err = reviewListDoc(env, opt["--cwd"])
	} else {
		doc, err = reviewDiffDoc(env, opt["--cwd"], pr, opt["--file"], lines)
	}
	if err != nil {
		line, _, _ := strings.Cut(err.Error(), "\n")
		fmt.Fprintln(stderr, line)
		return exitFailed
	}
	b, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// diffBlocks splits the text of gh pr diff into one block per file, keyed by the new path.
func diffBlocks(diff string) map[string][]string {
	out := map[string][]string{}
	var cur string
	for _, line := range strings.Split(strings.TrimSuffix(diff, "\n"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, "diff --git ") {
			cur = ""
			if i := strings.LastIndex(line, " b/"); i >= 0 {
				cur = line[i+3:]
			}
		}
		if cur != "" {
			out[cur] = append(out[cur], line)
		}
	}
	return out
}

func blockIsBinary(block []string) bool {
	for _, l := range block {
		if strings.HasPrefix(l, "Binary files ") || strings.HasPrefix(l, "GIT binary patch") {
			return true
		}
	}
	return false
}

func blockRenamedFrom(block []string) string {
	for _, l := range block {
		if strings.HasPrefix(l, "rename from ") {
			return strings.TrimPrefix(l, "rename from ")
		}
	}
	return ""
}

// prArg is the pull request argument of gh: the number, or nothing for the current branch (pr 0).
func prArg(pr int) []string {
	if pr <= 0 {
		return nil
	}
	return []string{strconv.Itoa(pr)}
}

// ghDiff reads gh pr diff and gives the blocks, or a note when the diff is too slow or too large. Any other
// failure is an error.
func ghDiff(env reviewEnv, repo string, pr int) (map[string][]string, string, error) {
	out, err := env.Gh(repo, append([]string{"pr", "diff"}, prArg(pr)...)...)
	if err != nil {
		if strings.Contains(err.Error(), "took over") {
			return nil, noteTooSlow, nil
		}
		return nil, "", err
	}
	if len(out) > reviewMaxDiff {
		return nil, noteTooLarge, nil
	}
	return diffBlocks(string(out)), "", nil
}

func reviewShowDoc(env reviewEnv, repo string, pr int) (reviewShow, error) {
	var doc reviewShow
	raw, err := env.Gh(repo, append(append([]string{"pr", "view"}, prArg(pr)...), "--json", ghViewFields)...)
	if err != nil {
		return doc, err
	}
	var v ghViewDoc
	if err := json.Unmarshal(raw, &v); err != nil {
		return doc, errors.New("gh output did not parse: " + strings.SplitN(err.Error(), "\n", 2)[0])
	}
	checks, err := centre.ChecksOfRollup(v.StatusCheckRollup)
	if err != nil {
		return doc, err
	}
	doc.PR = reviewPR{Number: v.Number, Title: v.Title, Branch: v.HeadRefName, Base: v.BaseRefName, State: v.State,
		Draft: v.IsDraft, HeadSHA: v.HeadRefOid, Review: v.ReviewDecision, Checks: checks}
	blocks, note, err := ghDiff(env, repo, pr)
	if err != nil {
		return doc, err
	}
	doc.DiffNote = note
	doc.Files = []reviewFile{}
	doc.LayerCounts = map[string]int{}
	for _, l := range reviewLayers {
		doc.LayerCounts[l] = 0
	}
	denylist := repoDenylist(repo)
	for _, f := range v.Files {
		block := blocks[f.Path]
		rf := classifyFileIn(f.Path, parseAddedLines(strings.Join(block, "\n")), denylist)
		rf.Adds, rf.Dels = f.Additions, f.Deletions
		rf.Binary = blockIsBinary(block)
		rf.OldPath = blockRenamedFrom(block)
		doc.Files = append(doc.Files, rf)
		doc.LayerCounts[rf.Layer]++
		doc.Totals.Files++
		doc.Totals.Adds += f.Additions
		doc.Totals.Dels += f.Deletions
	}
	now := env.Now()
	doc.Receipt = passReceipt(repo, v.HeadRefName, v.HeadRefOid, now)
	slug := v.HeadRefName
	if i := strings.LastIndex(slug, "/"); i >= 0 {
		slug = slug[i+1:]
	}
	doc.Reports = reviewReports{Slug: slug}
	doc.Reports.SprintReport = newestReport(env.ReportDirs, "_"+slug+"_sprint_report.md", now)
	doc.Reports.BlindCheck = newestReport(env.ReportDirs, "_"+slug+"_blind_check.md", now)
	doc.Source = reviewSource{Via: "gh", ReadAt: now.UTC().Format(time.RFC3339)}
	return doc, nil
}

func reviewDiffDoc(env reviewEnv, repo string, pr int, file string, lines int) (reviewDiff, error) {
	file = strings.ReplaceAll(file, "\\", "/")
	doc := reviewDiff{Path: file}
	blocks, note, err := ghDiff(env, repo, pr)
	if err != nil {
		return doc, err
	}
	if note != "" {
		doc.Reason = note
		return doc, nil
	}
	block, ok := blocks[file]
	switch {
	case !ok:
		doc.Reason = "file not in this pull request"
	case classifyFile(file, nil).Secret:
		doc.Reason = "secret-looking name: the text is not shown"
	case blockIsBinary(block):
		doc.Reason = "binary"
	default:
		doc.LinesTotal = len(block)
		shown := block
		if len(shown) > lines {
			shown = shown[:lines]
			doc.Truncated = true
		}
		doc.LinesShown = len(shown)
		doc.Text = strings.Join(shown, "\n")
	}
	return doc, nil
}

// passReceipt finds the newest check receipt with outcome pass whose sha_after is the head commit, in the
// siteoffice-git receipt file of the repo. The file exists only on the machine that ran the steps.
func passReceipt(repo, branch, head string, now time.Time) reviewReceipt {
	f, err := os.Open(filepath.Join(repo, "_log", "runs", "git-flow.ndjson"))
	if err != nil {
		return reviewReceipt{Reason: "no pass receipt: this repo has no siteoffice-git receipts"}
	}
	defer f.Close()
	var best reviewReceipt
	var bestAt time.Time
	branchSeen := false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		var r struct {
			TS       string         `json:"ts"`
			Step     string         `json:"step"`
			Branch   string         `json:"branch"`
			ShaAfter string         `json:"sha_after"`
			Outcome  string         `json:"outcome"`
			Checks   []receiptCheck `json:"checks"`
		}
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		if r.Branch == branch {
			branchSeen = true
		}
		if r.Step != "check" || r.Outcome != "pass" || head == "" || r.ShaAfter != head {
			continue
		}
		at, err := time.Parse(time.RFC3339, r.TS)
		if err != nil || at.Before(bestAt) {
			continue
		}
		bestAt = at
		best = reviewReceipt{Found: true, Step: r.Step, TS: r.TS, AgeS: int64(now.Sub(at).Seconds()), Checks: r.Checks}
	}
	if best.Found {
		return best
	}
	if branchSeen {
		return reviewReceipt{Reason: "no pass receipt for this commit"}
	}
	return reviewReceipt{Reason: "no receipt on this machine"}
}

// newestReport finds, in the report folders, the file with the newest change time whose name ends with the
// suffix. A name match only: nothing is read inside a file.
func newestReport(dirs []string, suffix string, now time.Time) *reportFile {
	type hit struct {
		path string
		at   time.Time
	}
	var hits []hit
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), suffix) {
				continue
			}
			if info, err := e.Info(); err == nil {
				hits = append(hits, hit{filepath.Join(dir, e.Name()), info.ModTime()})
			}
		}
	}
	if len(hits) == 0 {
		return nil
	}
	sort.Slice(hits, func(i, j int) bool {
		if !hits[i].at.Equal(hits[j].at) {
			return hits[i].at.After(hits[j].at)
		}
		return hits[i].path > hits[j].path
	})
	return &reportFile{Name: filepath.Base(hits[0].path), Path: hits[0].path, AgeS: int64(now.Sub(hits[0].at).Seconds())}
}

// readReportDirs reads the list key review_report_dirs of znd.json in one folder. A missing or broken file
// gives an empty list: the report rows then say they found nothing. No turn writes this file.
func readReportDirs(dir string) []string {
	if dir == "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "znd.json"))
	if err != nil {
		return nil
	}
	var z struct {
		Dirs []string `json:"review_report_dirs"`
	}
	if json.Unmarshal(fsutil.TrimBOM(b), &z) != nil {
		return nil
	}
	return z.Dirs
}

// realReviewEnv is the environment of the real laptop: gh through the shared runner, and the report folders
// of the znd.json next to the exe first, then the one in the data folder (as burnmon.json is found).
func realReviewEnv(exeDir, dataDir string) reviewEnv {
	dirs := readReportDirs(exeDir)
	if len(dirs) == 0 {
		dirs = readReportDirs(dataDir)
	}
	return reviewEnv{Gh: centre.GhReadRunner(exec.LookPath, reviewGhTimeout), ReportDirs: dirs, Now: time.Now}
}
