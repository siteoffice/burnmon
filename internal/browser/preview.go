package browser

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PreviewRequest names what to preview: a worktree and either one configuration of its .claude\launch.json or an
// address (contract section 5).
type PreviewRequest struct {
	Folder string
	Config string
	URL    string
}

// PreviewPlan is the dry run of `znd browser preview` (contract section 5). It holds the names of the env
// variables and never a value. The values stay in env, which is not printed.
type PreviewPlan struct {
	Folder    string   `json:"folder"`
	Configs   []string `json:"configs"`
	Config    string   `json:"config"`
	Argv      []string `json:"argv"`
	Cwd       string   `json:"cwd"`
	Address   string   `json:"address"`
	Port      int      `json:"port"`
	EnvNames  []string `json:"env_names"`
	Ignored   []string `json:"ignored_fields"`
	Note      string   `json:"note"`
	Hash      string   `json:"hash"`
	Scripts   []string `json:"scripts"`    // the package.json script lines that run, "name: line"
	Warnings  []string `json:"warnings"`   // what the user must look at before Confirm
	LastStart string   `json:"last_start"` // who confirmed the preview that runs here now

	env     []string // KEY=VALUE for the server, never printed
	secrets []string // the env values, to cut them out of a server error line
}

// ChangedError means launch.json is not what the user was shown (exit 3 in znd).
type ChangedError struct{ Msg string }

func (e *ChangedError) Error() string { return e.Msg }

const changedMsg = "launch.json or a package.json script changed, look again"

type launchConfig struct {
	Name              string            `json:"name"`
	RuntimeExecutable string            `json:"runtimeExecutable"`
	RuntimeArgs       []string          `json:"runtimeArgs"`
	Port              int               `json:"port"`
	Cwd               string            `json:"cwd"`
	Env               map[string]string `json:"env"`
	AutoPort          bool              `json:"autoPort"`
	Program           string            `json:"program"`
	Args              []string          `json:"args"`
	URL               string            `json:"url"`
}

var launchFields = map[string]bool{"name": true, "runtimeExecutable": true, "runtimeArgs": true, "port": true, "cwd": true,
	"env": true, "autoPort": true, "program": true, "args": true, "url": true}

// readLaunch reads .claude\launch.json of a worktree. The names of the fields it does not know come back in
// ignored, as "<config>.<field>" (a top-level one by its own name).
func readLaunch(folder string) (cfgs []launchConfig, ignored []string, err error) {
	path := filepath.Join(folder, ".claude", "launch.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, &RefusedError{"no .claude\\launch.json in " + folder + "; give an address with --url instead"}
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		return nil, nil, &RefusedError{"launch.json is not valid JSON: " + err.Error()}
	}
	for k := range top {
		if k != "version" && k != "configurations" {
			ignored = append(ignored, k)
		}
	}
	var raws []json.RawMessage
	if r, ok := top["configurations"]; ok {
		if err := json.Unmarshal(r, &raws); err != nil {
			return nil, nil, &RefusedError{"launch.json: configurations is not a list"}
		}
	}
	for i, r := range raws {
		var c launchConfig
		if err := json.Unmarshal(r, &c); err != nil {
			return nil, nil, &RefusedError{fmt.Sprintf("launch.json: configuration %d is not valid: %v", i+1, err)}
		}
		if c.Name == "" {
			return nil, nil, &RefusedError{fmt.Sprintf("launch.json: configuration %d has no name", i+1)}
		}
		var keys map[string]json.RawMessage
		json.Unmarshal(r, &keys)
		for k := range keys {
			if !launchFields[k] {
				ignored = append(ignored, c.Name+"."+k)
			}
		}
		cfgs = append(cfgs, c)
	}
	sort.Strings(ignored)
	return cfgs, ignored, nil
}

func checkWebURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return &RefusedError{fmt.Sprintf("not an http or https address: %q", hideUser(raw))}
	}
	return nil
}

func (m Manager) lookPath(name string) (string, error) {
	if m.E.LookPath != nil {
		return m.E.LookPath(name)
	}
	return exec.LookPath(name)
}

func isCmdFile(p string) bool {
	e := strings.ToLower(filepath.Ext(p))
	return e == ".cmd" || e == ".bat"
}

// shellNames are programs that run a command line. A dev server is never one of them (blind check S1).
var shellNames = map[string]bool{"cmd": true, "powershell": true, "pwsh": true, "powershell_ise": true, "sh": true, "bash": true,
	"zsh": true, "fish": true, "dash": true, "ksh": true, "csh": true, "tcsh": true, "wsl": true, "wscript": true, "cscript": true, "mshta": true}

// programBase is the name of a program without its folder, its extension and, on Windows, the spaces and dots that
// Windows drops from the end of a name.
func programBase(p string) string {
	b := filepath.Base(p)
	if runtime.GOOS == "windows" {
		b = strings.TrimRight(b, " .")
	}
	b = strings.ToLower(b)
	for _, e := range []string{".exe", ".com", ".cmd", ".bat"} {
		b = strings.TrimSuffix(b, e)
	}
	return b
}

// resolveProgram turns runtimeExecutable into the start of an argument list, with no shell (contract section 6).
// npm and npx run as node with their own cli file. A shell and any other .cmd or .bat is refused with a line that
// names it. A name with a folder is resolved to the file that Windows would run, and argv shows that file.
func (m Manager) resolveProgram(name, cwd string) (prefix []string, note string, err error) {
	base := programBase(name)
	if base == "npm" || base == "npx" {
		if m.E.Node == "" {
			return nil, "", &RefusedError{"node not found; " + base + " runs as node with its own cli file"}
		}
		npm := FindNpmCli(m.E.Node, m.E.Exists)
		if npm == "" {
			return nil, "", &RefusedError{"npm-cli.js not found next to node; cannot run " + base}
		}
		cli := npm
		if base == "npx" {
			cli = filepath.Join(filepath.Dir(npm), "npx-cli.js")
		}
		return []string{m.E.Node, cli}, base + " runs this script through cmd.exe, because a package.json script is a shell line; znd itself starts no shell", nil
	}
	if base == "node" {
		if m.E.Node == "" {
			return nil, "", &RefusedError{"node not found"}
		}
		return []string{m.E.Node}, "", nil
	}
	if shellNames[base] {
		return nil, "", &RefusedError{fmt.Sprintf("%s is a shell; a dev server never runs through a shell, so it is refused", filepath.Base(name))}
	}
	p := name
	if runtime.GOOS == "windows" {
		p = strings.TrimRight(p, " .")
	}
	if !strings.ContainsAny(name, `/\`) {
		var lerr error
		if p, lerr = m.lookPath(p); lerr != nil || p == "" {
			return nil, "", &RefusedError{"program not found: " + name}
		}
	} else if !filepath.IsAbs(p) {
		p = filepath.Join(cwd, p)
	}
	if runtime.GOOS == "windows" && filepath.Ext(p) == "" && m.E.Exists != nil {
		// CreateProcess adds an extension from PATHEXT; find the file that it would run
		for _, e := range []string{".com", ".exe", ".bat", ".cmd"} {
			if m.E.Exists(p + e) {
				p += e
				break
			}
		}
	}
	if shellNames[programBase(p)] {
		return nil, "", &RefusedError{fmt.Sprintf("%s is a shell; a dev server never runs through a shell, so it is refused", filepath.Base(p))}
	}
	if isCmdFile(p) {
		return nil, "", &RefusedError{fmt.Sprintf("%s is a .cmd or .bat program; Windows would run it through cmd.exe and znd starts no shell, so it is refused", filepath.Base(p))}
	}
	return []string{p}, "", nil
}

// insideFolder reports whether path stays inside folder, also after symlinks and junctions of the parts that exist.
func insideFolder(folder, path string) bool {
	rel, err := filepath.Rel(realPath(folder), realPath(path))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// realPath resolves the deepest part of p that exists to its final path (symlinks, junctions, short names) and puts the
// rest, which does not exist yet, back on.
func realPath(p string) string {
	rest, cur := "", filepath.Clean(p)
	for {
		if r, err := finalPath(cur); err == nil {
			if rest == "" {
				return r
			}
			return filepath.Join(r, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(p)
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// PreviewPlan reads launch.json and works out what would start. It starts nothing. With several configurations and
// none chosen it returns the names only, with no argv and no hash.
func (m Manager) PreviewPlan(req PreviewRequest) (PreviewPlan, error) {
	folder, err := filepath.Abs(req.Folder)
	if err != nil || req.Folder == "" {
		return PreviewPlan{}, &RefusedError{"--folder is needed"}
	}
	if fi, err := os.Stat(folder); err != nil || !fi.IsDir() {
		return PreviewPlan{}, &RefusedError{"not a folder: " + folder}
	}
	plan := PreviewPlan{Folder: folder, Configs: []string{}, Argv: []string{}, EnvNames: []string{}, Ignored: []string{},
		Scripts: []string{}, Warnings: []string{}, LastStart: m.lastStart(folder)}
	if req.URL != "" {
		if err := checkWebURL(req.URL); err != nil {
			return PreviewPlan{}, err
		}
		plan.Address, plan.Cwd = req.URL, folder
		plan.Note = "opens a page only and starts no server"
		plan.Hash = hashPlan(plan, 0, false, nil, req.URL, "")
		return plan, nil
	}
	cfgs, ignored, err := readLaunch(folder)
	if err != nil {
		return PreviewPlan{}, err
	}
	if len(cfgs) == 0 {
		return PreviewPlan{}, &RefusedError{"launch.json has no configurations"}
	}
	plan.Ignored = append(plan.Ignored, ignored...)
	var names []string
	for _, c := range cfgs {
		names = append(names, c.Name)
		plan.Configs = append(plan.Configs, c.Name)
	}
	var cfg *launchConfig
	for i := range cfgs {
		if (req.Config == "" && len(cfgs) == 1) || cfgs[i].Name == req.Config {
			cfg = &cfgs[i]
		}
	}
	if cfg == nil {
		if req.Config == "" {
			plan.Note = "several configurations: choose one with --config <name>"
			return plan, nil
		}
		return PreviewPlan{}, &RefusedError{fmt.Sprintf("no configuration %q; the names are: %s", req.Config, strings.Join(names, ", "))}
	}
	plan.Config = cfg.Name
	plan.Cwd = folder
	if cfg.Cwd != "" {
		plan.Cwd = cfg.Cwd
		if !filepath.IsAbs(plan.Cwd) {
			plan.Cwd = filepath.Join(folder, cfg.Cwd)
		}
		plan.Cwd = filepath.Clean(plan.Cwd)
	}
	if !insideFolder(folder, plan.Cwd) {
		return PreviewPlan{}, &RefusedError{fmt.Sprintf("cwd %q must stay inside the worktree %s", cfg.Cwd, folder)}
	}
	if cfg.URL != "" {
		if err := checkWebURL(cfg.URL); err != nil {
			return PreviewPlan{}, err
		}
	}
	var prefix, tail []string
	var script scriptPlan
	switch {
	case cfg.RuntimeExecutable != "":
		prefix, plan.Note, err = m.resolveProgram(cfg.RuntimeExecutable, plan.Cwd)
		if err != nil {
			return PreviewPlan{}, err
		}
		tail = cfg.RuntimeArgs
		script = scriptsFor(programBase(cfg.RuntimeExecutable), tail, plan.Cwd)
	case cfg.Program != "":
		if m.E.Node == "" {
			return PreviewPlan{}, &RefusedError{"node not found; a program runs under node"}
		}
		if strings.HasPrefix(cfg.Program, "-") {
			return PreviewPlan{}, &RefusedError{fmt.Sprintf("program %q is a flag for node, not a program", cfg.Program)}
		}
		file := cfg.Program
		if !filepath.IsAbs(file) {
			file = filepath.Join(plan.Cwd, file)
		}
		if !insideFolder(folder, file) {
			return PreviewPlan{}, &RefusedError{fmt.Sprintf("program %q must stay inside the worktree %s", cfg.Program, folder)}
		}
		prefix = []string{m.E.Node, cfg.Program}
		tail = cfg.Args
	}
	if len(prefix) > 0 {
		plan.Argv = append(append(plan.Argv, prefix...), tail...)
	}
	plan.Port = cfg.Port
	effPort := cfg.Port // the port the server is meant to use: the configured one, or the one the url names
	var injected []string
	if len(plan.Argv) > 0 {
		if cfg.Port < 0 || cfg.Port > 65535 {
			return PreviewPlan{}, &RefusedError{fmt.Sprintf("configuration %s: %d is not a valid port (1 to 65535)", cfg.Name, cfg.Port)}
		}
		if effPort == 0 && cfg.URL != "" {
			effPort = urlPort(cfg.URL)
		}
		if effPort == 0 && !cfg.AutoPort {
			if cfg.URL != "" {
				return PreviewPlan{}, &RefusedError{"configuration " + cfg.Name + " starts a server, but its url names no port; add a port or autoPort"}
			}
			return PreviewPlan{}, &RefusedError{"configuration " + cfg.Name + " starts a server but names no port and no url"}
		}
		plan.Port = effPort
		taken, who := false, ""
		if effPort > 0 && m.E.PortHolder != nil {
			taken, who = m.E.PortHolder(effPort)
			if taken && m.ownPreviewPort(folder, effPort) {
				taken = false // the old server of this worktree holds it, and it goes first
			}
		}
		if effPort == 0 || taken {
			if !cfg.AutoPort {
				if who == "" {
					who = "another program"
				}
				return PreviewPlan{}, &RefusedError{fmt.Sprintf("port %d is held by %s; stop it or set autoPort in launch.json", effPort, who)}
			}
			if m.E.FreePort == nil {
				return PreviewPlan{}, errors.New("no way to find a free port")
			}
			p, err := m.E.FreePort()
			if err != nil {
				return PreviewPlan{}, err
			}
			plan.Port = p
			injected = []string{fmt.Sprintf("PORT=%d", p)}
		}
	}
	plan.Address = cfg.URL
	if len(injected) > 0 && cfg.URL != "" {
		if a, ok := moveURLPort(cfg.URL, effPort, plan.Port); ok {
			plan.Address = a // the page opens where the server listens
		}
	}
	if plan.Address == "" && plan.Port > 0 {
		plan.Address = fmt.Sprintf("http://127.0.0.1:%d/", plan.Port)
	}
	if plan.Address == "" {
		return PreviewPlan{}, &RefusedError{"configuration " + cfg.Name + " has no program and no url"}
	}
	if len(plan.Argv) == 0 {
		plan.Note = "opens a page only and starts no server"
	}
	var envPairs []string
	for k, v := range cfg.Env {
		envPairs = append(envPairs, k+"="+v)
	}
	sort.Strings(envPairs)
	for _, v := range cfg.Env {
		if len(v) >= 3 {
			plan.secrets = append(plan.secrets, v)
		}
	}
	plan.Scripts = append(plan.Scripts, script.lines...)
	plan.Warnings = append(append(plan.Warnings, script.warnings...), envWarnings(cfg.Env)...)
	plan.Hash = hashPlan(plan, cfg.Port, cfg.AutoPort, envPairs, cfg.URL, script.cover)
	plan.env = append(envPairs, injected...)
	for _, p := range plan.env {
		plan.EnvNames = append(plan.EnvNames, strings.SplitN(p, "=", 2)[0])
	}
	sort.Strings(plan.EnvNames)
	return plan, nil
}

// hashPlan covers the resolved argv, cwd, the configured port, every env name and value, the address and the
// package.json scripts. A free
// port picked by autoPort is left out, so the hash of a dry run still fits when another free port is picked later.
func hashPlan(p PreviewPlan, port int, auto bool, env []string, rawURL, scripts string) string {
	b, _ := json.Marshal(struct {
		Folder, Config, Cwd, URL, Scripts string
		Argv, Env                         []string
		Port                              int
		Auto                              bool
	}{p.Folder, p.Config, p.Cwd, rawURL, scripts, p.Argv, env, port, auto})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])[:32]
}

// previewReply is the answer of the supervisor to a request file.
type previewReply struct {
	OK      bool   `json:"ok"`
	Changed bool   `json:"changed"`
	Refused bool   `json:"refused"`
	Msg     string `json:"msg"`
}

// Preview starts the server of a plan and opens its page. seen is the hash the user was shown: another hash than
// the one of the file now means launch.json or a script changed, and nothing starts. The supervisor checks it again.
func (m Manager) Preview(req PreviewRequest, seen string) (Status, error) {
	plan, err := m.PreviewPlan(req)
	if err != nil {
		return Status{}, err
	}
	if plan.Hash == "" || plan.Hash != seen {
		return Status{}, &ChangedError{changedMsg}
	}
	if _, err := m.Start(); err != nil {
		return Status{}, err
	}
	pid := m.E.Pid()
	body, _ := json.Marshal(request{Op: "preview", Folder: plan.Folder, Config: req.Config, URL: req.URL, Hash: plan.Hash, Pid: pid, Ident: m.ident(pid)})
	if err := m.askSupervisor("preview", body); err != nil {
		return Status{}, err
	}
	return m.Status(), nil
}

// PreviewStop ends the server and the page of one worktree. No browser running: nothing to stop.
func (m Manager) PreviewStop(folder string) error {
	abs, err := filepath.Abs(folder)
	if err != nil || folder == "" {
		return &RefusedError{"--folder is needed"}
	}
	if _, _, ok := m.supervisor(); !ok {
		return nil
	}
	body, _ := json.Marshal(map[string]string{"op": "preview-stop", "folder": abs})
	return m.askSupervisor("preview-stop", body)
}

// askSupervisor writes one request file and waits for its reply, 60 s at most.
func (m Manager) askSupervisor(op string, body []byte) error {
	pid, ident, ok := m.supervisor()
	if !ok {
		return errors.New("the browser is not running")
	}
	p := m.E.paths()
	id := fmt.Sprintf("%s-%d", op, m.E.Now().UnixNano())
	req := filepath.Join(p.Requests(), id+".json")
	reply := filepath.Join(p.Requests(), id+".reply.json")
	if err := os.MkdirAll(p.Requests(), 0o755); err != nil {
		return err
	}
	if err := writeAtomic(req, body); err != nil {
		return err
	}
	defer os.Remove(reply)
	deadline := m.E.Now().Add(60 * time.Second)
	for m.E.Now().Before(deadline) {
		var r previewReply
		if readJSONFile(reply, &r) == nil {
			switch {
			case r.OK:
				return nil
			case r.Changed:
				return &ChangedError{changedMsg}
			case r.Refused:
				return &RefusedError{r.Msg}
			}
			return errors.New(r.Msg)
		}
		if !m.running(pid, ident) {
			os.Remove(req)
			return errors.New("the browser ended before it answered")
		}
		m.E.Sleep(200 * time.Millisecond)
	}
	os.Remove(req)
	return errors.New("the browser did not answer within 60 seconds")
}

// window is one page of the supervisor with the dev server of its worktree.
type window struct {
	folder, name, url string
	srv               Proc
	srvPort           int
	state, err        string
	since             time.Time
	pageID            string
	opened            time.Time // when the page was opened last
	tries             int       // how often the page was opened for a blank result
	ready             bool      // the page shows an address; only then it has a ws address and a live server
	wasReady          bool
	checked           time.Time // when a ready page was looked at last
	secrets           []string  // env values, cut out of the error line
	startedBy         string    // who confirmed the start
	title, warning    string
	exposedAt         time.Time // when the listeners of the server were looked at last
}

// previews is what the supervisor holds for the preview command. Only the supervisor loop touches it.
type previews struct {
	list  []*window
	dirty bool
	save  func() // writes the state file; nil in tests that have none
}

func folderKey(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(p)
	}
	return p
}

func (pv *previews) find(folder string) int {
	for i, w := range pv.list {
		if folderKey(w.folder) == folderKey(folder) {
			return i
		}
	}
	return -1
}

// windows is the list for state.json. wsPort is the port of Chrome.
func (pv *previews) windows(wsPort int) []Window {
	out := []Window{}
	for _, w := range pv.list {
		x := Window{Folder: w.folder, URL: w.url, Title: w.title, StartedBy: w.startedBy,
			Server: Server{Name: w.name, Port: w.srvPort, State: w.state, Error: w.err, Warning: w.warning}}
		if w.pageID != "" && w.ready {
			x.WS = fmt.Sprintf("ws://127.0.0.1:%d/devtools/page/%s", wsPort, w.pageID)
		}
		out = append(out, x)
	}
	return out
}

// close ends the server and the page of one window.
func (pv *previews) close(m Manager, i, wsPort int) {
	w := pv.list[i]
	if w.srv != nil {
		w.srv.Kill()
	}
	if w.pageID != "" && m.E.ClosePage != nil {
		m.E.ClosePage(wsPort, w.pageID)
	}
	pv.list = append(pv.list[:i], pv.list[i+1:]...)
	pv.dirty = true
}

func (pv *previews) stopAll(m Manager, wsPort int) {
	for len(pv.list) > 0 {
		pv.close(m, 0, wsPort)
	}
}

// open starts the server of a plan and registers its window. The page opens when the server listens.
func (pv *previews) open(m Manager, plan PreviewPlan, wsPort int) error {
	if i := pv.find(plan.Folder); i >= 0 { // one window per worktree: the old one goes first
		oldPort := pv.list[i].srvPort
		pv.close(m, i, wsPort)
		for n := 0; oldPort > 0 && n < 25 && m.E.PortHolder != nil; n++ { // its port must be free for the new server
			if taken, _ := m.E.PortHolder(oldPort); !taken {
				break
			}
			m.E.Sleep(200 * time.Millisecond)
		}
	}
	w := &window{folder: plan.Folder, name: plan.Config, url: plan.Address, state: "none", since: m.E.Now(), secrets: plan.secrets}
	if len(plan.Argv) > 0 {
		if m.E.StartServer == nil {
			return errors.New("no way to start a server here")
		}
		srv, err := m.E.StartServer(plan.Argv, plan.Cwd, plan.env)
		if err != nil {
			return fmt.Errorf("the server did not start: %w", err)
		}
		w.srv, w.srvPort, w.state = srv, plan.Port, "starting"
	} else if m.E.OpenPage != nil {
		id, err := m.E.OpenPage(wsPort, plan.Address)
		if err != nil {
			return fmt.Errorf("the page did not open: %w", err)
		}
		w.pageID, w.opened, w.tries = id, m.E.Now(), 1
	} else {
		w.ready = true
	}
	pv.list = append(pv.list, w)
	pv.dirty = true
	return nil
}

const (
	pageReopenAfter = 15 * time.Second // a page that is still blank after this is closed and opened again
	pageMaxTries    = 3
	pageCheckEvery  = 5 * time.Second // a ready page is looked at this often, to see that it was not closed
)

func blankURL(u string) bool { return u == "" || u == "about:blank" }

// fail ends the life of a window with a reason. The line of the server comes first, with no env value in it.
func (w *window) fail(msg string) {
	w.state, w.err = "failed", msg
}

func (w *window) serverEnded(err error) {
	line := ""
	if el, ok := w.srv.(interface{ ErrLine() string }); ok {
		line = el.ErrLine()
	}
	for _, s := range w.secrets {
		line = strings.ReplaceAll(line, s, "***")
	}
	if line != "" {
		w.fail(line)
		return
	}
	w.fail("the server ended" + exitText(err))
}

// advance moves each window on: a listening server gives the page, a loaded page gives "live", an ended process or 60 s
// gives "failed". A page that stays blank is opened again (blind check R1). Only the server of this window counts as the
// listener, and only when 127.0.0.1 reaches it (R2, R4). A server that ends later fails the window (R6).
func (pv *previews) advance(m Manager, wsPort int) {
	for _, w := range pv.list {
		before := w.state + w.err + w.pageID + w.title + w.warning
		if w.srv != nil && w.state != "failed" {
			select {
			case err := <-w.srv.Done():
				w.serverEnded(err)
			default:
			}
		}
		if w.state == "starting" && w.pageID == "" && w.srv != nil {
			switch pv.serverPort(m, w) {
			case PortOurs:
				if m.E.OpenPage != nil {
					if id, err := m.E.OpenPage(wsPort, w.url); err == nil {
						w.pageID, w.opened, w.tries = id, m.E.Now(), 1
					} else {
						w.fail("the page did not open: " + err.Error())
					}
				} else {
					w.ready = true
				}
			default:
				if m.E.Now().Sub(w.since) > 60*time.Second {
					w.srv.Kill()
					switch pv.serverPort(m, w) {
					case PortForeign:
						w.fail(fmt.Sprintf("port %d is held by another program, not by the server", w.srvPort))
					case PortNotLoopback:
						w.fail("the server listens, but 127.0.0.1 does not reach it; let it listen on 127.0.0.1")
					default:
						w.fail("the server did not listen within 60 seconds")
					}
				}
			}
		}
		if w.state != "failed" && w.pageID != "" && !w.ready {
			pv.waitForPage(m, w, wsPort)
		}
		if w.ready && w.state == "starting" {
			w.state = "live"
		}
		// A page that was closed after it was ready: the window keeps its server, loses its socket address, and the
		// panel says "the page closed itself" (R6 of the blind check of run B52).
		if w.state == "live" && w.ready && w.pageID != "" && m.E.PageURL != nil && m.E.Now().Sub(w.checked) >= pageCheckEvery {
			w.checked = m.E.Now()
			if _, err := m.E.PageURL(wsPort, w.pageID); errors.Is(err, ErrNoPage) {
				w.pageID, w.ready, w.title = "", false, ""
			} else if m.E.PageTitle != nil {
				w.title = m.E.PageTitle(wsPort, w.pageID)
				if len(w.title) > 200 {
					w.title = strings.ToValidUTF8(w.title[:200], "")
				}
			}
		}
		w.checkExposed(m)
		if before != w.state+w.err+w.pageID+w.title+w.warning || w.ready != w.wasReady {
			pv.dirty = true
		}
		w.wasReady = w.ready
	}
}

func (pv *previews) serverPort(m Manager, w *window) PortState {
	if m.E.ServerPort != nil {
		return m.E.ServerPort(w.srvPort, w.srv.Pid())
	}
	if m.E.PortHolder != nil {
		if taken, _ := m.E.PortHolder(w.srvPort); taken {
			return PortOurs
		}
	}
	return PortFree
}

// waitForPage marks a window ready when its page shows an address. A page that is blank for too long is opened again.
func (pv *previews) waitForPage(m Manager, w *window, wsPort int) {
	if m.E.PageURL != nil {
		if u, err := m.E.PageURL(wsPort, w.pageID); err == nil && !blankURL(u) {
			w.ready = true
			return
		}
		if m.E.Now().Sub(w.opened) < pageReopenAfter {
			return
		}
		if m.E.ClosePage != nil {
			m.E.ClosePage(wsPort, w.pageID)
		}
		if w.tries >= pageMaxTries {
			w.fail("the page stayed blank")
			w.pageID = ""
			return
		}
		id, err := m.E.OpenPage(wsPort, w.url)
		if err != nil {
			w.fail("the page did not open: " + err.Error())
			w.pageID = ""
			return
		}
		w.pageID, w.opened, w.tries = id, m.E.Now(), w.tries+1
		return
	}
	w.ready = true
}

func exitText(err error) string {
	if err == nil {
		return ""
	}
	return ": " + err.Error()
}

// preview answers one request of the preview commands. The hash is checked again here, before any program starts.
func (pv *previews) handle(m Manager, r request, wsPort int) reply {
	switch r.Op {
	case "preview":
		plan, err := m.PreviewPlan(PreviewRequest{Folder: r.Folder, Config: r.Config, URL: r.URL})
		if err != nil {
			return failReply(err)
		}
		if plan.Hash == "" || plan.Hash != r.Hash {
			return reply{msg: changedMsg, changed: true}
		}
		by := m.confirmer(r)
		if err := m.audit(AuditRecord{Control: "browser.preview", Target: plan.Folder, Command: "znd browser serve", Via: by}); err != nil {
			return failReply(err)
		}
		if err := pv.open(m, plan, wsPort); err != nil {
			return failReply(err)
		}
		pv.list[len(pv.list)-1].startedBy = by
		return reply{ok: true}
	case "preview-stop":
		i := pv.find(r.Folder)
		if i < 0 {
			return reply{msg: "no preview runs for " + r.Folder, refused: true}
		}
		pv.close(m, i, wsPort)
		return reply{ok: true}
	}
	return reply{msg: "unknown request " + r.Op}
}

func failReply(err error) reply {
	var ref *RefusedError
	return reply{msg: err.Error(), refused: errors.As(err, &ref)}
}

// urlPort is the port a url names, 0 when it names none.
func urlPort(raw string) int {
	u, err := url.Parse(raw)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(u.Port())
	return n
}

// moveURLPort puts newPort in a loopback url that names oldPort. Any other url stays as it is.
func moveURLPort(raw string, oldPort, newPort int) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || oldPort == 0 || urlPort(raw) != oldPort {
		return raw, false
	}
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "::1":
		u.Host = net.JoinHostPort(u.Hostname(), strconv.Itoa(newPort))
		return u.String(), true
	}
	return raw, false
}

// ownPreviewPort reports whether the running server of this worktree holds the port (blind check R5).
func (m Manager) ownPreviewPort(folder string, port int) bool {
	for _, w := range m.Status().Windows {
		if folderKey(w.Folder) == folderKey(folder) && w.Server.Port == port {
			return true
		}
	}
	return false
}
