// Package scan finds and parses the JSONL session transcripts Cowork and
// Claude Code write on this machine.
package scan

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// wslDeadline bounds how long DefaultSourcesWithOptions will wait on WSL
// distro detection and per-distro probing before giving up on whatever has
// not finished yet. Probing a WSL 2 distro crosses the 9P file server and,
// for a stopped distro, can cold-start a Linux VM; 5 seconds is enough for a
// warm distro and short enough that a cold-start stall does not hold up the
// window's first paint.
const wslDeadline = 5 * time.Second

// LoginDirs lists the Claude config folders: home's .claude, CLAUDE_CONFIG_DIR
// and logins, each once. The folders need not exist.
func LoginDirs(home string, logins []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(d string) {
		if d == "" {
			return
		}
		d = filepath.Clean(d)
		if k := strings.ToLower(d); !seen[k] {
			seen[k] = true
			out = append(out, d)
		}
	}
	if home != "" {
		add(filepath.Join(home, ".claude"))
	}
	add(os.Getenv("CLAUDE_CONFIG_DIR"))
	for _, d := range logins {
		add(d)
	}
	return out
}

// ProjectsDirs is the transcripts folder of each of LoginDirs.
func ProjectsDirs(home string, logins []string) []string {
	var out []string
	for _, d := range LoginDirs(home, logins) {
		out = append(out, filepath.Join(d, "projects"))
	}
	return out
}

// DefaultSources lists every place Cowork or Claude Code is known to write
// JSONL transcripts, keeping only those that exist on this machine,
// including any WSL distribution on Windows. Equivalent to
// DefaultSourcesWithOptions(true).
func DefaultSources() []string {
	return DefaultSourcesWithOptions(true)
}

// DefaultSourcesWithOptions is DefaultSources with WSL distro detection
// optional. A caller that already knows WSL scanning is disabled by config
// (wsl_scan: off), or that only wants the fast native sources for a
// cadence-limited pass, passes scanWSL false and skips the registry read and
// any UNC probing entirely. The option is threaded through as a plain bool
// rather than read from config here, so this package never needs to import
// the pricing config types.
// logins are the folders of claude_config_dirs.
func DefaultSourcesWithOptions(scanWSL bool, logins ...string) []string {
	var out []string
	add := func(p string) {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			out = append(out, p)
		}
	}
	home, _ := os.UserHomeDir()

	// Claude Code CLI, one projects folder per login. A moved
	// CLAUDE_CONFIG_DIR relocates the whole .claude tree, transcripts included.
	for _, p := range ProjectsDirs(home, logins) {
		add(p)
	}

	// The two session folder names Claude Desktop has used. Cowork and Chat
	// sessions live in local-agent-mode-sessions; a 2026 update moved Desktop
	// Code sessions to claude-code-sessions (today that folder holds only
	// sidebar state, the Code transcripts land in ~\.claude\projects via the
	// embedded CLI runtime, but scan it anyway in case transcripts follow).
	names := []string{"local-agent-mode-sessions", "claude-code-sessions"}

	for _, name := range names {
		// Packaged (Microsoft Store / MSIX) install. LocalCache\Roaming is
		// the package's view of %APPDATA%, LocalCache\Local of %LOCALAPPDATA%.
		if lad := os.Getenv("LOCALAPPDATA"); lad != "" {
			for _, mapped := range []string{"Roaming", "Local"} {
				hits, _ := filepath.Glob(filepath.Join(lad, "Packages", "Claude_*",
					"LocalCache", mapped, "Claude", name))
				for _, h := range hits {
					add(h)
				}
			}
			// Regular install after the documented Roaming-to-Local move.
			add(filepath.Join(lad, "Claude", name))
		}

		// Regular install, Roaming (the location current builds use).
		if ad := os.Getenv("APPDATA"); ad != "" {
			add(filepath.Join(ad, "Claude", name))
		}

		if home != "" {
			// macOS
			add(filepath.Join(home, "Library", "Application Support", "Claude", name))
			// Linux
			add(filepath.Join(home, ".config", "Claude", name))
		}
	}

	// Cowork (Cloud): the drop folders the BurnMon cloud plugin copies usage
	// extracts into, next to the exe and ~/.burnmon/cloud. The claude
	// adapter recognises their files by path (IsCloudDropPath) and parses
	// them as their own format.
	for _, d := range CloudDropDirs() {
		add(d)
	}

	if scanWSL {
		out = append(out, wslSources(wslDeadline)...)
	}
	return out
}

// WalkDir lists a source folder. A test replaces it to refuse a listing.
var WalkDir = filepath.WalkDir

// FindJSONL walks the sources and returns one path per transcript file name.
// The same session can be mirrored in several places; keep the most recently
// modified copy, like the Python extractor does.
func FindJSONL(sources []string) []string {
	paths, _ := FindJSONLWithFailed(sources)
	return paths
}

// FindJSONLWithFailed is FindJSONL that also returns the folders that gave an
// error during the walk, so what lies below them is unknown. logins are the
// projects folders of the Claude logins: a name that is in two of them is read
// from each, since a session can be continued in both. The store counts a turn
// that is in both once.
func FindJSONLWithFailed(sources []string, logins ...string) (paths, failed []string) {
	type pick struct {
		path  string
		mtime time.Time
	}
	best := map[string]pick{}
	perLogin := map[string]map[string]pick{} // name, then the login folder
	inLogin := func(p string, mtime time.Time) {
		low := strings.ToLower(filepath.Clean(p))
		for _, l := range logins {
			root := strings.ToLower(filepath.Clean(l))
			if !strings.HasPrefix(low, root+string(filepath.Separator)) {
				continue
			}
			name := filepath.Base(p)
			if perLogin[name] == nil {
				perLogin[name] = map[string]pick{}
			}
			if prev, ok := perLogin[name][root]; !ok || mtime.After(prev.mtime) {
				perLogin[name][root] = pick{p, mtime}
			}
			return
		}
	}
	for _, src := range sources {
		fi, err := os.Stat(src)
		if err != nil {
			continue
		}
		if !fi.IsDir() {
			if IsTranscriptPath(src) {
				best[filepath.Base(src)] = pick{src, fi.ModTime()}
			}
			continue
		}
		_ = WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				failed = append(failed, p)
				return nil
			}
			if d.IsDir() {
				// Cowork session workspaces hold scratch copies of other
				// sessions' transcripts (mirror_copy, local_sessions, ...)
				// under outputs\. Picking those up mis-tags Claude Code
				// sessions as Cowork, because the copy's path wins the
				// newest-mtime dedup and then the surface classification.
				if d.Name() == "outputs" || d.Name() == "uploads" {
					return fs.SkipDir
				}
				return nil
			}
			// IsTranscriptPath (filter.go) skips audit.jsonl, the Cowork
			// session workspace's own operations log, and anything under
			// outputs or uploads, the same rule the live watcher applies.
			if !IsTranscriptPath(p) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			inLogin(p, info.ModTime())
			prev, ok := best[d.Name()]
			if !ok || info.ModTime().After(prev.mtime) {
				best[d.Name()] = pick{p, info.ModTime()}
			}
			return nil
		})
	}
	paths = make([]string, 0, len(best))
	taken := map[string]bool{}
	for _, v := range best {
		taken[strings.ToLower(filepath.Clean(v.path))] = true
		paths = append(paths, v.path)
	}
	for _, copies := range perLogin {
		if len(copies) < 2 {
			continue
		}
		for _, v := range copies {
			if k := strings.ToLower(filepath.Clean(v.path)); !taken[k] {
				taken[k] = true
				paths = append(paths, v.path)
			}
		}
	}
	sort.Strings(paths)
	return paths, failed
}
