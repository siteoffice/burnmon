package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/fsutil"
)

const hubUsage = "usage: znd hub show --json --root <folder> [--root <folder> ...]   (read command, at most 12 roots)\n       znd hub deadlines --json --root <folder>   (read command, one root)"

const (
	hubMaxRoots    = 12
	hubMaxList     = 200
	hubMaxHeadline = 160
	hubMaxSnapshot = 1 << 20
	hubLedgerTail  = 8192
	hubHidden      = "(hidden)"
)

// hubEnv is what znd hub show needs from the machine: the clock and the wall terms of znd.json. The terms are
// lower case and never printed. An empty term is in every text, so it hides all of them.
type hubEnv struct {
	Now       func() time.Time
	WallTerms []string
}

type hubCounts struct {
	New       int `json:"new"`
	Changed   int `json:"changed"`
	Processed int `json:"processed"`
	OnDisk    int `json:"on_disk"`
}

type hubItem struct {
	Date     string `json:"date"`
	Project  string `json:"project"`
	File     string `json:"file"`
	Rel      string `json:"rel"`
	Headline string `json:"headline"`
}

// hubProject is one row of the project list. Oldest is the oldest date of its new and changed briefs (chosen by
// lane A, for the gate: the mod row shows the age of the oldest brief and the spec lists no field for it).
type hubProject struct {
	Project string `json:"project"`
	New     int    `json:"new"`
	Changed int    `json:"changed"`
	Oldest  string `json:"oldest"`
}

type hubRoot struct {
	Name       string       `json:"name"`
	HasHub     bool         `json:"has_hub"`
	Problem    string       `json:"problem"`
	Generated  string       `json:"generated_at"`
	AgeSeconds int64        `json:"snapshot_age_seconds"`
	Counts     hubCounts    `json:"counts"`
	Projects   []hubProject `json:"projects"`
	New        []hubItem    `json:"new"`
	Changed    []hubItem    `json:"changed"`
	OldestDays *int         `json:"oldest_new_days"`
	OldestNew  *string      `json:"oldest_new"`
	LastPass   *string      `json:"last_pass"`
	LastPassAt *string      `json:"last_pass_at"`
	PassState  string       `json:"pass_state"`
}

type hubDoc struct {
	Now   string    `json:"now"`
	Roots []hubRoot `json:"roots"`
}

// runHub is the read command hub: show reads the inbox snapshot and the ledger of each root. It takes neither
// --dry-run nor --yes, changes nothing, writes no audit line and prints no full path of a root.
func runHub(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) > 0 && args[0] == "deadlines" {
		return runHubDeadlines(args[1:], stdout, stderr, d)
	}
	if len(args) == 0 || args[0] != "show" {
		fmt.Fprintln(stderr, hubUsage)
		return exitUsage
	}
	var roots []string
	jsonFlag := false
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd hub is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
			jsonFlag = true
		case "--root":
			if i+1 >= len(rest) {
				fmt.Fprintf(stderr, "--root needs a value\n%s\n", hubUsage)
				return exitUsage
			}
			i++
			roots = append(roots, rest[i])
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, hubUsage)
			return exitUsage
		}
	}
	if !jsonFlag {
		fmt.Fprintf(stderr, "znd hub show needs --json\n%s\n", hubUsage)
		return exitUsage
	}
	if len(roots) == 0 {
		fmt.Fprintf(stderr, "znd hub show needs at least one --root\n%s\n", hubUsage)
		return exitUsage
	}
	if len(roots) > hubMaxRoots {
		fmt.Fprintf(stderr, "znd hub show takes at most %d roots\n", hubMaxRoots)
		return exitUsage
	}
	for _, r := range roots {
		if hubIsDriveRoot(r) {
			fmt.Fprintf(stderr, "root %q is a drive root, give a folder\n", r)
			return exitUsage
		}
		if fi, err := os.Stat(r); err != nil || !fi.IsDir() {
			fmt.Fprintf(stderr, "root %q is not a folder\n", r)
			return exitUsage
		}
	}
	if d.hub == nil {
		fmt.Fprintln(stderr, "znd hub has nothing to read here")
		return exitFailed
	}
	env := d.hub()
	if env.Now == nil {
		env.Now = time.Now
	}
	now := env.Now()
	doc := hubDoc{Now: now.Format(time.RFC3339), Roots: []hubRoot{}}
	for _, r := range roots {
		doc.Roots = append(doc.Roots, hubShowRoot(r, now, env.WallTerms))
	}
	b, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// hubIsLink: no link is followed (scope step 5), so a file or a root that is a link is refused, never read.
func hubIsLink(fi os.FileInfo) bool { return fi.Mode()&os.ModeSymlink != 0 }

var hubDriveRe = regexp.MustCompile(`^[A-Za-z]:[\\/]?$`)

func hubIsDriveRoot(p string) bool { return hubDriveRe.MatchString(p) || p == "/" || p == "" }

// hubShowRoot reads one root. A root is a hub when 03_logs\hub_inbox.md and SESSION_LOG.md both exist (the check
// reads no content). The snapshot is the one source of the counts; the ledger gives the last pass.
func hubShowRoot(root string, now time.Time, walls []string) hubRoot {
	out := hubRoot{Name: filepath.Base(filepath.Clean(root)), Projects: []hubProject{}, New: []hubItem{}, Changed: []hubItem{}}
	if rfi, err := os.Lstat(root); err == nil && hubIsLink(rfi) {
		out.Problem = "root is a link"
		return out
	}
	inbox := filepath.Join(root, "03_logs", "hub_inbox.md")
	ifi, err := os.Lstat(inbox)
	if err != nil {
		return out
	}
	if _, err := os.Lstat(filepath.Join(root, "SESSION_LOG.md")); err != nil {
		return out
	}
	out.HasHub = true
	var problems []string
	unknown := false
	fail := func(p string) { problems = append(problems, p); unknown = true }

	bl, ok := hubReadSnapshot(inbox, ifi, hubDevRoot(root), now, walls, &out, &problems)
	if !ok {
		unknown = true
	}
	last, lerr := hubReadLedger(filepath.Join(root, "03_logs", "hub_update_ledger.tsv"))
	if lerr != "" {
		fail(lerr)
	} else if last != nil {
		s := last.Format("2006-01-02")
		out.LastPass = &s
		at := last.Format(time.RFC3339)
		out.LastPassAt = &at
	}
	if bl != nil {
		hubFold(&out, bl, now)
	}
	out.PassState = hubPassState(out, last, now, unknown)
	out.Problem = strings.Join(problems, "; ")
	return out
}

var (
	hubGenRe    = regexp.MustCompile("^> Generated (\\S+) by ")
	hubCountRe  = regexp.MustCompile(`^> (\d+) new, (\d+) changed, (\d+) already processed \((\d+) briefs on disk\)\.`)
	hubBulletRe = regexp.MustCompile("^- \\*\\*(\\d{4}-\\d{2}-\\d{2})\\*\\* \\[([^\\]]*)\\] `([^`]*)`(?: - (.*))?$")
)

// hubBullets holds every bullet of the snapshot before the cap of 200, so the project counts and the oldest date
// see all of them.
type hubBullets struct{ news, changed []hubItem }

// hubReadSnapshot parses hub_inbox.md into out and returns its bullets (nil when nothing was parsed) and whether
// the snapshot is sound. A link, a file over 1 MiB or a file with no count line gives a problem.
func hubReadSnapshot(path string, fi os.FileInfo, devRoot string, now time.Time, walls []string, out *hubRoot, problems *[]string) (*hubBullets, bool) {
	if hubIsLink(fi) {
		*problems = append(*problems, "inbox file is a link")
		return nil, false
	}
	if fi.Size() > hubMaxSnapshot {
		*problems = append(*problems, "inbox file over 1 MiB")
		return nil, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		*problems = append(*problems, "inbox file cannot be read")
		return nil, false
	}
	bl := &hubBullets{}
	section := ""
	skipped := 0
	haveCount := false
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if m := hubGenRe.FindStringSubmatch(line); m != nil {
			if t, err := time.ParseInLocation("2006-01-02T15:04:05", m[1], time.Local); err == nil {
				out.Generated = t.Format(time.RFC3339)
				if age := now.Sub(t); age > 0 {
					out.AgeSeconds = int64(age / time.Second)
				} else if age < 0 {
					*problems = append(*problems, "check the clock")
				}
			}
			continue
		}
		if m := hubCountRe.FindStringSubmatch(line); m != nil {
			haveCount = true
			n := func(s string) int { v, _ := strconv.Atoi(s); return v }
			out.Counts = hubCounts{New: n(m[1]), Changed: n(m[2]), Processed: n(m[3]), OnDisk: n(m[4])}
			continue
		}
		if strings.HasPrefix(line, "## ") {
			switch {
			case strings.HasPrefix(line, "## NEW"):
				section = "new"
			case strings.HasPrefix(line, "## CHANGED"):
				section = "changed"
			default:
				section = ""
			}
			continue
		}
		if section == "" || !strings.HasPrefix(line, "- ") {
			continue
		}
		m := hubBulletRe.FindStringSubmatch(line)
		if m == nil {
			skipped++
			continue
		}
		item := hubItem{Date: m[1], Project: hubWalled(m[2], walls), File: hubWalled(hubBase(m[3]), walls),
			Rel: hubWalled(hubRel(m[3], devRoot), walls), Headline: hubHeadline(m[4], walls)}
		if section == "new" {
			bl.news = append(bl.news, item)
		} else {
			bl.changed = append(bl.changed, item)
		}
	}
	// A snapshot with no readable Generated line has no age. Its age would read 0, as if it were fresh.
	soundTime := out.Generated != ""
	if !soundTime {
		*problems = append(*problems, "inbox file has no generated time")
	}
	if !haveCount {
		*problems = append(*problems, "inbox file has no count line")
		out.Counts = hubCounts{New: len(bl.news), Changed: len(bl.changed)}
		return bl, false
	}
	if len(bl.news) != out.Counts.New || len(bl.changed) != out.Counts.Changed {
		*problems = append(*problems, "counts and list differ")
	}
	if skipped > 0 {
		*problems = append(*problems, strconv.Itoa(skipped)+" lines not read")
	}
	return bl, soundTime
}

// hubFold builds the project list, the capped lists and the oldest age from the parsed bullets.
func hubFold(out *hubRoot, bl *hubBullets, now time.Time) {
	byProject := map[string]*hubProject{}
	add := func(items []hubItem, isNew bool) {
		for _, it := range items {
			p := byProject[it.Project]
			if p == nil {
				p = &hubProject{Project: it.Project}
				byProject[it.Project] = p
			}
			if isNew {
				p.New++
			} else {
				p.Changed++
			}
			if p.Oldest == "" || it.Date < p.Oldest {
				p.Oldest = it.Date
			}
		}
	}
	add(bl.news, true)
	add(bl.changed, false)
	for _, p := range byProject {
		out.Projects = append(out.Projects, *p)
	}
	sort.Slice(out.Projects, func(i, j int) bool {
		a, b := out.Projects[i], out.Projects[j]
		if a.New != b.New {
			return a.New > b.New
		}
		return a.Project < b.Project
	})
	oldest := ""
	for _, it := range bl.news {
		if oldest == "" || it.Date < oldest {
			oldest = it.Date
		}
	}
	if oldest != "" {
		if t, err := time.ParseInLocation("2006-01-02", oldest, time.Local); err == nil {
			days := int(now.Sub(t) / (24 * time.Hour))
			if days < 0 {
				days = 0
			}
			out.OldestDays = &days
			out.OldestNew = &oldest
		}
	}
	out.New = hubCap(bl.news)
	out.Changed = hubCap(bl.changed)
}

func hubCap(items []hubItem) []hubItem {
	if len(items) > hubMaxList {
		return items[:hubMaxList]
	}
	if items == nil {
		return []hubItem{}
	}
	return items
}

func hubBase(p string) string {
	if i := strings.LastIndexAny(p, `\/`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// hubDevRoot is the dev root of a hub: the parent of the hub folder, with backslashes and a closing one. The mod
// joins the parent of the space folder with rel, so rel must be cut against the same folder.
func hubDevRoot(root string) string {
	return strings.ReplaceAll(filepath.Dir(filepath.Clean(root)), "/", `\`) + `\`
}

// hubRel is the path below the dev root with forward slashes, or "" for a path that is not below it.
func hubRel(p, devRoot string) string {
	p = strings.ReplaceAll(p, "/", `\`)
	if len(p) <= len(devRoot) || !strings.EqualFold(p[:len(devRoot)], devRoot) {
		return ""
	}
	return strings.ReplaceAll(p[len(devRoot):], `\`, "/")
}

// hubWalled hides a text with a wall term. An empty text stays empty.
func hubWalled(s string, walls []string) string {
	low := strings.ToLower(s)
	for _, w := range walls {
		if s != "" && strings.Contains(low, w) {
			return hubHidden
		}
	}
	return s
}

// hubHeadline hides a headline with a wall term, replaces anything that is not printable ASCII and cuts it to
// 160 characters.
func hubHeadline(h string, walls []string) string {
	if hubWalled(h, walls) == hubHidden {
		return hubHidden
	}
	var b strings.Builder
	n := 0
	for _, r := range h {
		if n >= hubMaxHeadline {
			break
		}
		if r < 0x20 || r > 0x7e {
			r = '?'
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}

// readLedgerTail reads at most the last 8 KiB of the ledger and drops the first, partial line when it did not
// start at the top of the file. The ledger grows without end, so it is never read whole.
func readLedgerTail(r io.ReadSeeker, size int64) ([]byte, error) {
	start := size - hubLedgerTail
	if start < 0 {
		start = 0
	}
	if _, err := r.Seek(start, io.SeekStart); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(r, hubLedgerTail))
	if err != nil {
		return nil, err
	}
	if start > 0 {
		if i := strings.IndexByte(string(b), '\n'); i >= 0 {
			b = b[i+1:]
		} else {
			b = nil
		}
	}
	return b, nil
}

// hubReadLedger gives the time of the last pass: the largest processed_at of the tail (row H2: the rows are in
// time order, so it is also the last). It returns a problem line when the ledger is missing or has no row it can
// read. It never returns the path or the note column.
func hubReadLedger(path string) (*time.Time, string) {
	lfi, err := os.Lstat(path)
	if err != nil {
		return nil, "no ledger file"
	}
	if hubIsLink(lfi) {
		return nil, "ledger is a link"
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "no ledger file"
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, "ledger cannot be read"
	}
	tail, err := readLedgerTail(f, fi.Size())
	if err != nil {
		return nil, "ledger cannot be read"
	}
	var best *time.Time
	rows := 0
	for _, line := range strings.Split(string(tail), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rows++
		col, _, _ := strings.Cut(line, "\t")
		t, err := time.ParseInLocation("2006-01-02T15:04:05", col, time.Local)
		if err != nil {
			continue
		}
		if best == nil || t.After(*best) {
			tt := t
			best = &tt
		}
	}
	if best == nil {
		if rows > 0 {
			return nil, "ledger cannot be parsed"
		}
		return nil, "no pass recorded in the ledger"
	}
	return best, ""
}

func hubDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// hubPassState computes the state from the local clock (scope step 3). Two days are fixed in version 1.
func hubPassState(r hubRoot, last *time.Time, now time.Time, unknown bool) string {
	if unknown || last == nil {
		return "unknown"
	}
	waiting := r.Counts.New + r.Counts.Changed
	if waiting == 0 {
		return "empty"
	}
	daysSince := int(hubDay(now).Sub(hubDay(*last)) / (24 * time.Hour))
	if daysSince == 0 && r.Counts.New == 0 {
		return "done"
	}
	if daysSince >= 2 || (r.OldestDays != nil && *r.OldestDays >= 2) {
		return "late"
	}
	return "waiting"
}

// readWallTerms reads the list key wall_terms of znd.json in one folder, in lower case. No file or no key gives no
// terms. A file that is there and cannot be read is an error: the walls are then unknown. The list is never printed.
func readWallTerms(dir string) ([]string, error) {
	if dir == "" {
		return nil, nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "znd.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var z struct {
		Terms []string `json:"wall_terms"`
	}
	if err := json.Unmarshal(fsutil.TrimBOM(b), &z); err != nil {
		return nil, err
	}
	var out []string
	for _, t := range z.Terms {
		if t = strings.ToLower(strings.TrimSpace(t)); t != "" {
			out = append(out, t)
		}
	}
	return out, nil
}

// realHubEnv is the environment of the real laptop: the clock and the wall terms of the znd.json next to the exe
// first, then the one in the data folder (as review_report_dirs is found). When one of the files it reads is
// broken, the one term is the empty one, which hides every headline and deadline text.
func realHubEnv(exeDir, dataDir string) hubEnv {
	terms, err := readWallTerms(exeDir)
	if err == nil && len(terms) == 0 {
		terms, err = readWallTerms(dataDir)
	}
	if err != nil {
		terms = []string{""}
	}
	return hubEnv{Now: time.Now, WallTerms: terms}
}
