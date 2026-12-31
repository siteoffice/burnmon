// Package waitlist is the one count of what waits on the person: decisions (the
// red number) and small things. It joins siteoffice.waits.json at the root of
// the tree with the wait items of the snapshot. BurnMon Dev and the Control
// Centre both call it.
package waitlist

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/waits"
)

const (
	// FileName is the waiting list at the root of the tree.
	FileName = "siteoffice.waits.json"
	// MaxAge is how old the list may be before the screen names it.
	MaxAge = 24 * time.Hour

	// The list is some tens of rows. A far larger file is not the list.
	maxSize = 4 << 20
)

type row struct {
	Kind    string `json:"kind"`
	Group   string `json:"group"`
	Project string `json:"project"`
	Title   string `json:"title"`
}

// List is one reading of the file.
type List struct {
	Path string
	// Note names the file and what is wrong with it, "" when it is current.
	Note string
	read bool
	rows []row
}

// Count is the red number and the small things.
type Count struct {
	Decisions int `json:"decisions"`
	// Small is nil when the list was not read: not measured, never 0.
	Small *int   `json:"small"`
	Note  string `json:"note,omitempty"`
}

// Find gives the path of the list for a Foreman folder: in it, or up to two
// folders above it. With no file yet it gives the path in the folder itself,
// so the screen can name it. "" means there is no tree.
func Find(foremanRoot string) string {
	if foremanRoot == "" {
		return ""
	}
	dir := filepath.Clean(foremanRoot)
	for i := 0; i < 3; i++ {
		p := filepath.Join(dir, FileName)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		dir = filepath.Dir(dir)
	}
	return filepath.Join(filepath.Clean(foremanRoot), FileName)
}

// Read reads the list at path. path "" gives an empty list without a note.
func Read(path string, now time.Time) List {
	l := List{Path: path}
	if path == "" {
		return l
	}
	var file struct {
		CheckedAt string `json:"checked_at"`
		Rows      []row  `json:"rows"`
	}
	fi, err := os.Stat(path)
	if err == nil && fi.Size() <= maxSize {
		var b []byte
		if b, err = os.ReadFile(path); err == nil {
			err = json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &file)
		}
	} else if err == nil {
		err = errors.New("too large")
	}
	at, terr := time.Parse(time.RFC3339, file.CheckedAt)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		l.Note = path + ": not found"
	case err != nil || terr != nil || file.Rows == nil:
		l.Note = path + ": cannot be read"
	default:
		l.read, l.rows = true, file.Rows
		if age := now.Sub(at); age > MaxAge {
			l.Note = path + " is " + strconv.Itoa(int(age/time.Hour)) + " h old"
		}
	}
	return l
}

// Join counts the decisions of the snapshot and of the list, and the small
// things of the list. A gate that stands in both counts once.
func Join(l List, items []waits.Item) Count {
	c := Count{Note: l.Note}
	gates := map[string]bool{}
	for _, it := range items {
		if it.Group != waits.GroupBlocked {
			continue
		}
		switch it.Kind {
		case waits.KindGate:
			gates[gateKey(it.Project, it.Title)] = true
			c.Decisions++
		// A prompt counts as a question, and so does a session that waits without
		// naming why (agent view off): the agent stands still until answered.
		case waits.KindQuestion, waits.KindPrompt, waits.KindSession:
			c.Decisions++
		}
	}
	small := 0
	for _, r := range l.rows {
		if r.Group == "deferred" {
			continue
		}
		switch r.Kind {
		case "ask", "spec":
			c.Decisions++
		case "gate", "marketing_batch", "clips_batch":
			// The list titles a flow gate "G1 gate: <slug>".
			if _, slug, ok := strings.Cut(r.Title, " gate: "); !ok || !gates[gateKey(r.Project, slug)] {
				c.Decisions++
			}
		case "hand", "brief":
			small++
		}
	}
	if l.read {
		c.Small = &small
	}
	return c
}

// gateKey is project and slug. The list calls the hub's folder "hub".
func gateKey(project, slug string) string {
	if project == "10_holding" {
		project = "hub"
	}
	return strings.ToLower(project + "|" + slug)
}
