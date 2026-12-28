package pricing

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"burnmon/internal/fsutil"
)

// ClaudeLogin is one folder of claude_config_dirs as Settings shows it. Found
// is false for a folder that nothing is read from now; Note says why.
type ClaudeLogin struct {
	Path  string `json:"path"`
	Found bool   `json:"found"`
	Note  string `json:"note,omitempty"`
}

// LoginPaths is the folder list of logins.
func LoginPaths(logins []ClaudeLogin) []string {
	var out []string
	for _, l := range logins {
		out = append(out, l.Path)
	}
	return out
}

// loginStatWait bounds the look at one folder: a share that is offline can
// hold a stat for many seconds, and Settings asks from the window's thread.
const loginStatWait = 500 * time.Millisecond

const (
	noteNotFound   = "not found now; its history stays"
	noteNoProjects = "no projects folder in it, so nothing is read"
)

// loginNote says why nothing is read from a login folder, "" when it has a
// projects folder.
func loginNote(dir string) string {
	note := make(chan string, 1)
	go func() {
		isDir := func(p string) bool {
			fi, err := os.Stat(p)
			return err == nil && fi.IsDir()
		}
		switch {
		case !isDir(dir):
			note <- noteNotFound
		case !isDir(filepath.Join(dir, "projects")):
			note <- noteNoProjects
		default:
			note <- ""
		}
	}()
	select {
	case n := <-note:
		return n
	case <-time.After(loginStatWait):
		return noteNotFound
	}
}

// EditClaudeLogins is what Settings does with claude_config_dirs in the file at
// path: op "list" reads it, "add" and "remove" change one folder and save. It
// returns the list after the change.
func EditClaudeLogins(path, op, dir string) ([]ClaudeLogin, error) {
	// Windows "Copy as path" puts quotes around a path.
	dir = strings.Trim(strings.TrimSpace(dir), `"`)
	var dirs []string
	switch op {
	case "list":
		cfg, err := Load(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		dirs = cfg.ClaudeConfigDirs
	case "add", "remove":
		if !filepath.IsAbs(dir) {
			return nil, fmt.Errorf("give the full path of the folder")
		}
		dir = filepath.Clean(dir)
		err := fsutil.UpdateJSON(path, fsutil.Options{}, func(m map[string]json.RawMessage, _ bool) error {
			var old []string
			if raw, ok := m["claude_config_dirs"]; ok {
				if err := json.Unmarshal(raw, &old); err != nil {
					return fmt.Errorf("claude_config_dirs is not a list of folders: %w", err)
				}
			}
			dirs = []string{}
			listed := false
			for _, d := range old {
				if strings.EqualFold(filepath.Clean(d), dir) {
					listed = true
					if op == "remove" {
						continue
					}
				}
				dirs = append(dirs, d)
			}
			if op == "add" && !listed {
				dirs = append(dirs, dir)
			}
			b, err := json.Marshal(dirs)
			if err != nil {
				return err
			}
			m["claude_config_dirs"] = b
			return nil
		})
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown action %q", op)
	}
	out := []ClaudeLogin{}
	for _, d := range dirs {
		note := loginNote(d)
		out = append(out, ClaudeLogin{Path: d, Found: note == "", Note: note})
	}
	return out, nil
}
