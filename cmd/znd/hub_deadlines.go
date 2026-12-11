package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const hubDeadlinesUsage = "usage: znd hub deadlines --json --root <folder>   (read command, one root)"

const (
	hubDeadlinesRead = 256 << 10
	hubDeadlinesMax  = 20
)

// hubDeadlineRow is one open row of the NOW table of DEADLINES.md. Date is the first YYYY-MM-DD of the first cell,
// else empty. Line is the 1-based line of the row in the file.
type hubDeadlineRow struct {
	Date    string `json:"date"`
	State   string `json:"state"`
	Project string `json:"project"`
	Item    string `json:"item"`
	Line    int    `json:"line"`
}

// hubDeadlineDoc is the answer of znd hub deadlines. Total counts the open rows before the cut to 20, so a list
// can say "showing 20 of N" (chosen by lane A, for the gate: an additive field the spec does not list).
type hubDeadlineDoc struct {
	Now     string           `json:"now"`
	Name    string           `json:"name"`
	Problem string           `json:"problem"`
	Total   int              `json:"total"`
	Rows    []hubDeadlineRow `json:"rows"`
}

var (
	hubDateRe    = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	hubPartialRe = regexp.MustCompile(`(?i)partial`)
	// A closed row holds the done mark U+2705 or one of these words in its first cell (chosen by lane A, for the
	// gate: DONE, SENT and CLOSED are the spec's words; DECIDED, SUPERSEDED and ON HOLD are moved or parked rows).
	hubClosedRe = regexp.MustCompile(`(?i)\b(done|sent|closed|decided|superseded|on hold)\b`)
)

// runHubDeadlines is the read command hub deadlines. Like hub show it takes neither --dry-run nor --yes and writes
// nothing. It takes one --root.
func runHubDeadlines(args []string, stdout, stderr io.Writer, d deps) int {
	var roots []string
	jsonFlag := false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd hub is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
			jsonFlag = true
		case "--root":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "--root needs a value\n%s\n", hubDeadlinesUsage)
				return exitUsage
			}
			i++
			roots = append(roots, args[i])
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, hubDeadlinesUsage)
			return exitUsage
		}
	}
	if !jsonFlag {
		fmt.Fprintf(stderr, "znd hub deadlines needs --json\n%s\n", hubDeadlinesUsage)
		return exitUsage
	}
	if len(roots) != 1 {
		fmt.Fprintf(stderr, "znd hub deadlines needs exactly one --root\n%s\n", hubDeadlinesUsage)
		return exitUsage
	}
	root := roots[0]
	if hubIsDriveRoot(root) {
		fmt.Fprintf(stderr, "root %q is a drive root, give a folder\n", root)
		return exitUsage
	}
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		fmt.Fprintf(stderr, "root %q is not a folder\n", root)
		return exitUsage
	}
	if d.hub == nil {
		fmt.Fprintln(stderr, "znd hub has nothing to read here")
		return exitFailed
	}
	env := d.hub()
	if env.Now == nil {
		env.Now = time.Now
	}
	doc := hubDeadlines(root, env.Now(), env.WallTerms)
	b, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// hubDeadlines reads the first 256 KiB of <root>\DEADLINES.md and lists the open rows of the first table under the
// first heading that holds NOW. A missing file or table gives an empty list and one problem line.
func hubDeadlines(root string, now time.Time, walls []string) hubDeadlineDoc {
	doc := hubDeadlineDoc{Now: now.Format(time.RFC3339), Name: filepath.Base(filepath.Clean(root)), Rows: []hubDeadlineRow{}}
	text, problem := hubReadDeadlines(filepath.Join(root, "DEADLINES.md"))
	if problem != "" {
		doc.Problem = problem
		return doc
	}
	rows, found := hubParseDeadlines(text, walls)
	if !found {
		doc.Problem = "DEADLINES.md has no table under a NOW heading"
		return doc
	}
	// Stable: rows of one date keep the file order, rows with no date come last in file order.
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i].Date, rows[j].Date
		if a == "" || b == "" {
			return a != "" && b == ""
		}
		return a < b
	})
	doc.Total = len(rows)
	if len(rows) > hubDeadlinesMax {
		rows = rows[:hubDeadlinesMax]
	}
	doc.Rows = append(doc.Rows, rows...)
	return doc
}

// hubReadDeadlines returns the text of the file, at most the first 256 KiB. When the file is longer, the last
// line that has no line end inside the read is dropped, so a cut row never reads as a row.
func hubReadDeadlines(path string) (string, string) {
	fi, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", "DEADLINES.md not found"
		}
		return "", "DEADLINES.md could not be read"
	}
	if hubIsLink(fi) || fi.IsDir() {
		return "", "DEADLINES.md could not be read"
	}
	f, err := os.Open(path)
	if err != nil {
		return "", "DEADLINES.md could not be read"
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, hubDeadlinesRead+1))
	if err != nil {
		return "", "DEADLINES.md could not be read"
	}
	if len(b) > hubDeadlinesRead {
		b = b[:hubDeadlinesRead]
		if i := strings.LastIndexByte(string(b), '\n'); i >= 0 {
			b = b[:i+1]
		} else {
			b = nil
		}
	}
	return string(b), ""
}

// hubParseDeadlines finds the first heading line that holds NOW, then the first table under it, and returns the
// open rows in file order. found is false when there is no such heading or table.
func hubParseDeadlines(text string, walls []string) ([]hubDeadlineRow, bool) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	i := 0
	for ; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "#") && strings.Contains(lines[i], "NOW") {
			break
		}
	}
	for i++; i < len(lines) && !strings.HasPrefix(lines[i], "|"); i++ {
		if strings.HasPrefix(lines[i], "#") {
			return nil, false
		}
	}
	if i >= len(lines) {
		return nil, false
	}
	rows := []hubDeadlineRow{}
	// The first two lines of the table are the head and the separator.
	for n := i + 2; n < len(lines) && strings.HasPrefix(lines[n], "|"); n++ {
		if r, ok := hubDeadlineRowOf(lines[n], n+1, walls); ok {
			rows = append(rows, r)
		}
	}
	return rows, true
}

// hubSplitCells splits a table line on "|" that is not preceded by a backslash and trims each cell.
func hubSplitCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	var cells []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\\' && i+1 < len(line) && line[i+1] == '|' {
			cur.WriteByte('|')
			i++
			continue
		}
		if c == '|' {
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	return append(cells, strings.TrimSpace(cur.String()))
}

// hubDeadlineText removes bold marks and every character outside printable ASCII, collapses spaces and cuts the
// text at 160 characters.
func hubDeadlineText(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r <= 0x7e {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if len(out) > hubMaxHeadline {
		out = strings.TrimSpace(out[:hubMaxHeadline])
	}
	return out
}

// hubDeadlineRowOf reads one table line. ok is false for a closed row. A cell that is missing reads empty.
func hubDeadlineRowOf(line string, lineNo int, walls []string) (hubDeadlineRow, bool) {
	cells := hubSplitCells(line)
	cell := func(i int) string {
		if i < len(cells) {
			return cells[i]
		}
		return ""
	}
	first := cell(0)
	if strings.Contains(first, "✅") || hubClosedRe.MatchString(first) {
		return hubDeadlineRow{}, false
	}
	r := hubDeadlineRow{Date: hubDateRe.FindString(first), State: "open", Project: hubDeadlineText(cell(1)), Item: hubDeadlineText(cell(2)), Line: lineNo}
	if hubPartialRe.MatchString(first) {
		r.State = "partial"
	}
	low := strings.ToLower(first + " " + cell(1) + " " + cell(2))
	for _, w := range walls {
		if w != "" && strings.Contains(low, w) {
			r.Project, r.Item = "", "private row"
			break
		}
	}
	return r, true
}
