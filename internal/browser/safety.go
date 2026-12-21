package browser

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// What the dry run of a preview shows beside the argument list, and what a dev server may see and do: the package.json
// script, risky env names, who confirmed a start, the environment, and listeners that other machines can reach.

// AuditRecord is one audit line of the supervisor. Phase is "start": it is written before the program starts.
type AuditRecord struct{ Control, Target, Command, Via, Phase string }

func (m Manager) audit(r AuditRecord) error {
	if m.E.Audit == nil {
		return nil
	}
	r.Phase = "start"
	if err := m.E.Audit(r); err != nil {
		return &RefusedError{"the audit line cannot be written, so nothing was started: " + err.Error()}
	}
	return nil
}

// confirmer says who asked for a preview. A znd command signs its request with its process and waits for the answer, so
// that process still runs, and it runs the same program as the supervisor. Any other request file was not confirmed by
// a znd command.
func (m Manager) confirmer(r request) string {
	if r.Pid > 0 && r.Ident != "" && m.running(r.Pid, r.Ident) && program(r.Ident) == program(m.ident(m.E.Pid())) {
		return fmt.Sprintf("znd browser preview --yes, process %d", r.Pid)
	}
	return "a request file, no znd command confirmed it"
}

// program is the program part of an identity ("start time|program").
func program(ident string) string {
	_, exe, _ := strings.Cut(ident, "|")
	return exe
}

// lastStart names who confirmed the preview that runs in a worktree now, "" when none runs.
func (m Manager) lastStart(folder string) string {
	for _, w := range m.Status().Windows {
		if folderKey(w.Folder) == folderKey(folder) && w.StartedBy != "" {
			return "the preview that runs here was started by " + w.StartedBy
		}
	}
	return ""
}

// scriptPlan is what a package manager would run from package.json.
type scriptPlan struct {
	lines    []string // "name: line", in the order they run
	cover    string   // goes into the hash: all scripts of the file, because one script can call another
	warnings []string
}

// npmAliases are the npm commands that run a script of the same meaning.
var npmAliases = map[string]string{"start": "start", "stop": "stop", "restart": "restart", "test": "test", "t": "test", "tst": "test"}

// scriptsFor reads the package.json script that an argument list runs: npm, pnpm, yarn and bun, and node --run. Any
// other program gives an empty plan.
func scriptsFor(base string, args []string, cwd string) scriptPlan {
	var p scriptPlan
	dir, name, hooks := cwd, "", true
	switch base {
	case "node":
		for i, a := range args {
			if v, ok := strings.CutPrefix(a, "--run="); ok {
				name = v
			} else if a == "--run" && i+1 < len(args) {
				name = args[i+1]
			} else if strings.HasPrefix(a, "-") {
				continue
			}
			break // the first word that is no flag is the program; what follows belongs to it
		}
		if name == "" {
			return p
		}
		hooks = false // node --run runs no pre and post script
	case "npm", "pnpm", "yarn", "bun":
		var words []string
		for i := 0; i < len(args) && args[i] != "--"; i++ {
			flag, val, has := strings.Cut(args[i], "=")
			switch flag {
			case "--prefix", "-C", "--dir", "--cwd":
				if !has && i+1 < len(args) {
					i++
					val = args[i]
				}
				dir = resolveIn(cwd, val)
			case "--workspace", "-w", "--workspaces", "-ws", "--filter", "--script-shell", "--node-options", "--userconfig", "--globalconfig":
				p.warnings = append(p.warnings, flag+" can change which script runs, or how; the script line shown may not be the one that runs")
			default:
				if !strings.HasPrefix(flag, "-") {
					words = append(words, args[i])
				}
			}
		}
		if len(words) == 0 {
			p.warnings = append(p.warnings, "no script is named after "+base)
			break
		}
		switch w := words[0]; {
		case w == "run" || w == "run-script" || w == "rum" || w == "urn":
			if len(words) > 1 {
				name = words[1]
			}
		case npmAliases[w] != "":
			name = npmAliases[w]
		case base != "npm":
			name = w
		}
		if name == "" {
			p.warnings = append(p.warnings, fmt.Sprintf("the dry run cannot show what %s %s runs", base, strings.Join(words, " ")))
		}
	default:
		return p
	}
	dir = packageDir(dir)
	raw, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		p.warnings = append(p.warnings, "no package.json found, so the script line cannot be shown")
		return p
	}
	var top map[string]json.RawMessage
	var scripts map[string]any
	if json.Unmarshal(bytes.TrimPrefix(raw, []byte("\ufeff")), &top) != nil || (top["scripts"] != nil && json.Unmarshal(top["scripts"], &scripts) != nil) {
		p.warnings = append(p.warnings, "package.json cannot be read, so the script line cannot be shown")
		p.cover = string(raw)
		return p
	}
	all, _ := json.Marshal(scripts) // sorted by name, so only a real change counts
	rc, _ := os.ReadFile(filepath.Join(dir, ".npmrc"))
	sum := sha256.Sum256([]byte(dir + "\x00" + string(all) + "\x00" + string(rc)))
	p.cover = hex.EncodeToString(sum[:])
	for _, line := range strings.Split(string(rc), "\n") {
		k, _, _ := strings.Cut(line, "=")
		switch k = strings.ToLower(strings.TrimSpace(k)); k {
		case "script-shell", "node-options":
			p.warnings = append(p.warnings, "the .npmrc sets "+k+", which can run other code")
		}
	}
	if name == "" {
		return p
	}
	names := []string{name}
	if hooks {
		names = []string{"pre" + name, name, "post" + name}
	}
	found := false
	for _, n := range names {
		if s, ok := scripts[n].(string); ok {
			p.lines = append(p.lines, n+": "+strings.NewReplacer("\n", `\n`, "\r", `\r`).Replace(s))
			found = found || n == name
		}
	}
	if !found {
		p.warnings = append(p.warnings, fmt.Sprintf("package.json has no script %q", name))
	}
	return p
}

// resolveIn is the file that a program started in cwd opens for p. On Windows `\x` and `D:x` are not absolute for Go,
// but they leave cwd: the first starts at the root of the drive, the second on another drive.
func resolveIn(cwd, p string) string {
	switch vol := filepath.VolumeName(p); {
	case filepath.IsAbs(p):
		return p
	case vol != "" && !strings.EqualFold(vol, filepath.VolumeName(cwd)):
		return vol + string(filepath.Separator) + p[len(vol):]
	case vol != "":
		return filepath.Join(cwd, p[len(vol):])
	case p != "" && os.IsPathSeparator(p[0]):
		return filepath.VolumeName(cwd) + p
	}
	return filepath.Join(cwd, p)
}

// packageDir is the folder of the nearest package.json, from dir up, as npm looks for it. None: dir.
func packageDir(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if fi, err := os.Stat(filepath.Join(d, "package.json")); err == nil && !fi.IsDir() {
			return d
		}
		if filepath.Dir(d) == d {
			return dir
		}
	}
}

// riskyEnv are names whose value can make a program load or start other code. Upper case.
var riskyEnv = map[string]bool{"NODE_OPTIONS": true, "NODE_PATH": true, "PATH": true, "PATHEXT": true, "COMSPEC": true, "SHELL": true,
	"BASH_ENV": true, "ENV": true, "LD_PRELOAD": true, "LD_LIBRARY_PATH": true, "LD_AUDIT": true, "PYTHONPATH": true,
	"PYTHONSTARTUP": true, "PYTHONHOME": true, "PERL5OPT": true, "PERL5LIB": true, "RUBYOPT": true, "RUBYLIB": true, "JAVA_TOOL_OPTIONS": true,
	"_JAVA_OPTIONS": true, "DOTNET_STARTUP_HOOKS": true, "SYSTEMROOT": true, "WINDIR": true}

func envWarnings(env map[string]string) []string {
	var names []string
	for k := range env {
		u := strings.ToUpper(k)
		if riskyEnv[u] || strings.HasPrefix(u, "DYLD_") || strings.HasPrefix(u, "NPM_CONFIG_") {
			names = append(names, "env "+k+" can make the server run other code; look at its value in launch.json")
		}
	}
	sort.Strings(names)
	return names
}

// baseEnv are the names a dev server takes from the environment of the supervisor. Upper case. The rest of that
// environment belongs to the session that started the browser first, so it stays out.
var baseEnv = map[string]bool{"PATH": true, "PATHEXT": true, "SYSTEMROOT": true, "SYSTEMDRIVE": true, "WINDIR": true, "COMSPEC": true, "OS": true,
	"TEMP": true, "TMP": true, "TMPDIR": true, "HOME": true, "HOMEDRIVE": true, "HOMEPATH": true, "USERPROFILE": true, "USERNAME": true, "USER": true,
	"LOGNAME": true, "SHELL": true, "APPDATA": true, "LOCALAPPDATA": true, "PROGRAMDATA": true, "ALLUSERSPROFILE": true, "PUBLIC": true,
	"PROGRAMFILES": true, "PROGRAMFILES(X86)": true, "PROGRAMW6432": true, "COMMONPROGRAMFILES": true, "COMMONPROGRAMFILES(X86)": true,
	"COMMONPROGRAMW6432": true, "NUMBER_OF_PROCESSORS": true, "PROCESSOR_ARCHITECTURE": true, "PROCESSOR_IDENTIFIER": true,
	"COMPUTERNAME": true, "LANG": true, "LC_ALL": true, "LC_CTYPE": true, "TZ": true}

// serverEnv is the whole environment of a dev server: the base list, then its own values, which win.
func serverEnv(from, own []string) []string {
	var out []string
	for _, kv := range from {
		if k, _, _ := strings.Cut(kv, "="); baseEnv[strings.ToUpper(k)] {
			out = append(out, kv)
		}
	}
	return append(out, own...)
}

// beyondLoopback reports whether a listener on this address can be reached from outside the machine.
func beyondLoopback(ip string) bool {
	host, _, _ := strings.Cut(ip, "%")
	p := net.ParseIP(host)
	return p == nil || !p.IsLoopback()
}

const exposedCheckEvery = 10 * time.Second

// checkExposed sets the warning of a window whose dev server, or a child of it, listens beyond loopback.
func (w *window) checkExposed(m Manager) {
	if w.srv == nil || w.state == "failed" {
		w.warning = ""
		return
	}
	if m.E.Exposed == nil || (!w.exposedAt.IsZero() && m.E.Now().Sub(w.exposedAt) < exposedCheckEvery) {
		return
	}
	w.exposedAt, w.warning = m.E.Now(), ""
	if at := m.E.Exposed(w.srv.Pid()); len(at) > 0 {
		w.warning = "the dev server listens on " + strings.Join(at, ", ") + ": other machines may reach it; let it listen on 127.0.0.1"
	}
}

// memoryMB is the memory of Chrome and of every dev server.
func (pv *previews) memoryMB(m Manager, chromePid int) int {
	sum := m.E.MemoryMB(chromePid)
	for _, w := range pv.list {
		if w.srv != nil && w.state != "failed" {
			sum += m.E.MemoryMB(w.srv.Pid())
		}
	}
	return sum
}

// hideUser names a refused address without anything before its last @, because it may hold a password.
func hideUser(raw string) string {
	at := strings.LastIndex(raw, "@")
	if at < 0 {
		return raw
	}
	scheme := ""
	if i := strings.Index(raw, "://"); i >= 0 && i < at {
		scheme = raw[:i+3]
	}
	return scheme + "***" + raw[at:]
}
