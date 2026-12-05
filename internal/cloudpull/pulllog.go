package cloudpull

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LogPath is ~\.burnmon\cloud-pull.log: one line per state change of the pull.
func LogPath() string { return filepath.Join(home(), ".burnmon", "cloud-pull.log") }

// McpConfigPath is the file that holds the empty MCP server set the pull passes
// to the CLI, next to the state file.
func McpConfigPath() string { return filepath.Join(home(), ".burnmon", "cloud-pull-mcp.json") }

// logMax is the size at which the log moves to <name>.1, so it cannot grow for good.
const logMax = 256 << 10

// PullLog writes one line per state change of the cloud pull: RFC3339 time, the
// state word, and a short reason. The same state twice in a row writes nothing.
// A nil *PullLog does nothing. Session ids and repo names never reach the file.
type PullLog struct {
	Path string

	mu   sync.Mutex
	last string
}

// Note records the state word and reason at now, when they differ from the last note.
func (p *PullLog) Note(word, reason string, now time.Time) {
	if p == nil || p.Path == "" {
		return
	}
	reason = cleanLogText(reason)
	key := word + "\x00" + reason
	p.mu.Lock()
	defer p.mu.Unlock()
	if key == p.last {
		return
	}
	p.last = key
	line := now.UTC().Format(time.RFC3339) + " " + word
	if reason != "" {
		line += ": " + reason
	}
	if fi, err := os.Stat(p.Path); err == nil && fi.Size() > logMax {
		os.Rename(p.Path, p.Path+".1")
	}
	if err := os.MkdirAll(filepath.Dir(p.Path), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(p.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(line + "\n")
}

// cleanLogText keeps the words and drops what names a session or a repo, as
// reasonOf does for the screen, and cuts to one short line.
func cleanLogText(msg string) string {
	msg = checkoutNameRe.ReplaceAllString(msg, "from a checkout")
	msg = sessionTokenRe.ReplaceAllString(msg, "a session")
	msg = strings.Join(strings.Fields(msg), " ")
	if r := []rune(msg); len(r) > 120 {
		msg = string(r[:120])
	}
	return msg
}
