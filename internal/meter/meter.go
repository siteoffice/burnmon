// Package meter is the session meter: Claude Code runs "znd meter write" as its
// status line command and gives it JSON on standard input. Write keeps the
// figures of that input (context fill and the two plan limits) in a small file
// per session, and Read gives the newest figures back for "znd live --json".
// No network call, no process, no prompt text and no transcript path.
package meter

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// MaxAge is how old a file may be and still be read.
const MaxAge = 24 * time.Hour

// input is the part of the status line JSON the meter reads. Everything the
// meter does not name (prompt, transcript path) is dropped by the decoder.
type input struct {
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	Workspace struct {
		ProjectDir string `json:"project_dir"`
	} `json:"workspace"`
	Model struct {
		ID string `json:"id"`
	} `json:"model"`
	ContextWindow struct {
		UsedPercentage    *float64 `json:"used_percentage"`
		ContextWindowSize *int64   `json:"context_window_size"`
	} `json:"context_window"`
	RateLimits struct {
		FiveHour *window `json:"five_hour"`
		SevenDay *window `json:"seven_day"`
	} `json:"rate_limits"`
}

type window struct {
	UsedPercentage *float64 `json:"used_percentage"`
	ResetsAt       *int64   `json:"resets_at"`
}

// Record is one meter file. A field the input lacks is left out.
type Record struct {
	SessionID        string   `json:"session_id"`
	Cwd              string   `json:"cwd,omitempty"`
	ProjectDir       string   `json:"project_dir,omitempty"`
	Model            string   `json:"model,omitempty"`
	ContextPct       *float64 `json:"context_pct,omitempty"`
	ContextSize      *int64   `json:"context_size,omitempty"`
	FiveHourPct      *float64 `json:"five_hour_pct,omitempty"`
	FiveHourResetsAt *int64   `json:"five_hour_resets_at,omitempty"`
	SevenDayPct      *float64 `json:"seven_day_pct,omitempty"`
	SevenDayResets   *int64   `json:"seven_day_resets_at,omitempty"`
	WrittenAt        string   `json:"written_at"`
}

func pct(p *float64) string { return fmt.Sprintf("%d%%", int(math.Round(*p))) }

// Line is the one line Write prints, for example "ctx 42% | 5h 49% | week 24%".
// It names only the figures the record holds.
func (r Record) Line() string {
	var parts []string
	if r.ContextPct != nil {
		parts = append(parts, "ctx "+pct(r.ContextPct))
	}
	if r.FiveHourPct != nil {
		parts = append(parts, "5h "+pct(r.FiveHourPct))
	}
	if r.SevenDayPct != nil {
		parts = append(parts, "week "+pct(r.SevenDayPct))
	}
	return strings.Join(parts, " | ")
}

// safeID reports whether a session id can be a file name: no separator, no
// colon, no "..", not empty (rule L5, path safety).
func safeID(id string) bool {
	return id != "" && !strings.ContainsAny(id, `/\:`) && !strings.Contains(id, "..") && !strings.ContainsRune(id, 0)
}

// Write reads the status line JSON in, writes the session's file into dir
// through a temp file and a rename, and returns the line to print. A bad input
// gives an error, no line and no file. A session id that is not safe as a file
// name gives the line and no file. A write error gives the line and the error.
func Write(dir string, in []byte, now time.Time) (string, error) {
	if strings.TrimSpace(string(in)) == "" {
		return "", errors.New("empty input")
	}
	var x input
	if err := json.Unmarshal(in, &x); err != nil {
		return "", fmt.Errorf("input is not the status line JSON: %w", err)
	}
	r := Record{
		SessionID: x.SessionID, Cwd: x.Cwd, ProjectDir: x.Workspace.ProjectDir, Model: x.Model.ID,
		ContextPct: x.ContextWindow.UsedPercentage, ContextSize: x.ContextWindow.ContextWindowSize,
		WrittenAt: now.UTC().Format(time.RFC3339),
	}
	if w := x.RateLimits.FiveHour; w != nil {
		r.FiveHourPct, r.FiveHourResetsAt = w.UsedPercentage, w.ResetsAt
	}
	if w := x.RateLimits.SevenDay; w != nil {
		r.SevenDayPct, r.SevenDayResets = w.UsedPercentage, w.ResetsAt
	}
	line := r.Line()
	if !safeID(r.SessionID) {
		return line, nil
	}
	b, err := json.Marshal(r)
	if err != nil {
		return line, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return line, err
	}
	// The temp name does not end in .json, so a reader never sees a half file.
	tmp := filepath.Join(dir, fmt.Sprintf("%s.%d.tmp", r.SessionID, os.Getpid()))
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return line, err
	}
	if err := os.Rename(tmp, filepath.Join(dir, r.SessionID+".json")); err != nil {
		_ = os.Remove(tmp)
		return line, err
	}
	return line, nil
}

// Limit is one plan limit window as the newest file that holds it gave it.
type Limit struct {
	Pct       float64 `json:"pct"`
	ResetsAt  int64   `json:"resets_at"`
	WrittenAt string  `json:"written_at"`
}

// SessionFill is the context fill of one session. Project is the last folder
// name only, never the full working folder.
type SessionFill struct {
	SessionID  string  `json:"session_id"`
	Project    string  `json:"project"`
	ContextPct float64 `json:"context_pct"`
	WrittenAt  string  `json:"written_at"`
}

// Block is the "meter" block of "znd live --json". The limits are account wide,
// so the newest file wins for each window on its own.
type Block struct {
	// Files is how many meter files of the last 24 hours were read.
	Files    int           `json:"files"`
	FiveHour *Limit        `json:"five_hour,omitempty"`
	SevenDay *Limit        `json:"seven_day,omitempty"`
	Sessions []SessionFill `json:"sessions"`
	// FiveHourPassed and SevenDayPassed say that a window has no value because
	// its reset is over, not because no file ever held one.
	FiveHourPassed bool `json:"five_hour_passed,omitempty"`
	SevenDayPassed bool `json:"seven_day_passed,omitempty"`
}

func lastFolder(p string) string {
	p = strings.TrimRight(strings.ReplaceAll(p, `\`, "/"), "/")
	return p[strings.LastIndex(p, "/")+1:]
}

// Read reads the meter files of the last 24 hours in dir. It returns nil when
// there is none. A window whose reset time has passed no longer holds and is
// left out (chosen by lane A, for the gate). A file that cannot be read is
// skipped.
func Read(dir string, now time.Time) *Block {
	paths, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	b := &Block{Sessions: []SessionFill{}}
	var recs []Record
	var times []time.Time
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var r Record
		if json.Unmarshal(raw, &r) != nil {
			continue
		}
		t, err := time.Parse(time.RFC3339, r.WrittenAt)
		if err != nil || now.Sub(t) > MaxAge || t.After(now.Add(time.Minute)) {
			continue
		}
		recs, times = append(recs, r), append(times, t)
	}
	if len(recs) == 0 {
		return nil
	}
	idx := make([]int, len(recs))
	for i := range idx {
		idx[i] = i
	}
	// Newest first; the session id breaks a tie so the order is fixed.
	sort.Slice(idx, func(a, c int) bool {
		ta, tc := times[idx[a]], times[idx[c]]
		if !ta.Equal(tc) {
			return ta.After(tc)
		}
		return recs[idx[a]].SessionID < recs[idx[c]].SessionID
	})
	b.Files = len(recs)
	for _, i := range idx {
		r, w := recs[i], times[i].UTC().Format(time.RFC3339)
		if b.FiveHour == nil && r.FiveHourPct != nil && r.FiveHourResetsAt != nil && *r.FiveHourResetsAt > now.Unix() {
			b.FiveHour = &Limit{Pct: *r.FiveHourPct, ResetsAt: *r.FiveHourResetsAt, WrittenAt: w}
		}
		if b.SevenDay == nil && r.SevenDayPct != nil && r.SevenDayResets != nil && *r.SevenDayResets > now.Unix() {
			b.SevenDay = &Limit{Pct: *r.SevenDayPct, ResetsAt: *r.SevenDayResets, WrittenAt: w}
		}
		b.FiveHourPassed = b.FiveHourPassed || (r.FiveHourPct != nil && r.FiveHourResetsAt != nil && *r.FiveHourResetsAt <= now.Unix())
		b.SevenDayPassed = b.SevenDayPassed || (r.SevenDayPct != nil && r.SevenDayResets != nil && *r.SevenDayResets <= now.Unix())
		if r.ContextPct != nil {
			folder := r.ProjectDir
			if folder == "" {
				folder = r.Cwd
			}
			b.Sessions = append(b.Sessions, SessionFill{SessionID: r.SessionID, Project: lastFolder(folder), ContextPct: *r.ContextPct, WrittenAt: w})
		}
	}
	return b
}

// SplitCommand cuts a command line into words without a shell: spaces split,
// a double or single quote keeps a word together, a backslash is a plain
// character (Windows paths).
func SplitCommand(s string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	have := false
	for _, c := range s {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteRune(c)
			}
		case c == '"' || c == '\'':
			quote, have = c, true
		case c == ' ' || c == '\t':
			if have || cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
				have = false
			}
		default:
			cur.WriteRune(c)
		}
	}
	if have || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}
