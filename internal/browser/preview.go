package browser

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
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
	Folder   string   `json:"folder"`
	Configs  []string `json:"configs"`
	Config   string   `json:"config"`
	Argv     []string `json:"argv"`
	Cwd      string   `json:"cwd"`
	Address  string   `json:"address"`
	Port     int      `json:"port"`
	EnvNames []string `json:"env_names"`
	Ignored  []string `json:"ignored_fields"`
	Note     string   `json:"note"`
	Hash     string   `json:"hash"`

	env []string // KEY=VALUE for the server, never printed
}

// ChangedError means launch.json is not what the user was shown (exit 3 in znd).
type ChangedError struct{ Msg string }

func (e *ChangedError) Error() string { return e.Msg }

const changedMsg = "launch.json changed, look again"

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
		return &RefusedError{fmt.Sprintf("not an http or https address: %q", raw)}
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

// resolveProgram turns runtimeExecutable into the start of an argument list, with no shell (contract section 6).
// npm and npx run as node with their own cli file. Any other .cmd or .bat is refused with a line that names it.
func (m Manager) resolveProgram(name, cwd string) (prefix []string, note string, err error) {
	base := strings.ToLower(filepath.Base(name))
	base = strings.TrimSuffix(strings.TrimSuffix(base, ".cmd"), ".exe")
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
	p := name
	if !strings.ContainsAny(name, `/\`) {
		var lerr error
		if p, lerr = m.lookPath(name); lerr != nil || p == "" {
			return nil, "", &RefusedError{"program not found: " + name}
		}
	} else if !filepath.IsAbs(p) {
		p = filepath.Join(cwd, p)
	}
	if isCmdFile(p) {
		return nil, "", &RefusedError{fmt.Sprintf("%s is a .cmd or .bat program; Windows would run it through cmd.exe and znd starts no shell, so it is refused", filepath.Base(p))}
	}
	return []string{p}, "", nil
}

// insideFolder reports whether path stays inside folder, also after symlinks of the parts that exist.
func insideFolder(folder, path string) bool {
	real := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		return p
	}
	rel, err := filepath.Rel(real(folder), real(path))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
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
	plan := PreviewPlan{Folder: folder, Configs: []string{}, Argv: []string{}, EnvNames: []string{}, Ignored: []string{}}
	if req.URL != "" {
		if err := checkWebURL(req.URL); err != nil {
			return PreviewPlan{}, err
		}
		plan.Address, plan.Cwd = req.URL, folder
		plan.Note = "opens a page only and starts no server"
		plan.Hash = hashPlan(plan, 0, false, nil, req.URL)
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
	switch {
	case cfg.RuntimeExecutable != "":
		prefix, plan.Note, err = m.resolveProgram(cfg.RuntimeExecutable, plan.Cwd)
		if err != nil {
			return PreviewPlan{}, err
		}
		tail = cfg.RuntimeArgs
	case cfg.Program != "":
		if m.E.Node == "" {
			return PreviewPlan{}, &RefusedError{"node not found; a program runs under node"}
		}
		prefix = []string{m.E.Node, cfg.Program}
		tail = cfg.Args
	}
	if len(prefix) > 0 {
		plan.Argv = append(append(plan.Argv, prefix...), tail...)
	}
	plan.Port = cfg.Port
	var injected []string
	if len(plan.Argv) > 0 {
		if cfg.Port == 0 && cfg.URL == "" && !cfg.AutoPort {
			return PreviewPlan{}, &RefusedError{"configuration " + cfg.Name + " starts a server but names no port and no url"}
		}
		taken, who := false, ""
		if cfg.Port > 0 && m.E.PortHolder != nil {
			taken, who = m.E.PortHolder(cfg.Port)
		}
		if cfg.Port == 0 || taken {
			if !cfg.AutoPort {
				if who == "" {
					who = "another program"
				}
				return PreviewPlan{}, &RefusedError{fmt.Sprintf("port %d is held by %s; stop it or set autoPort in launch.json", cfg.Port, who)}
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
	plan.Hash = hashPlan(plan, cfg.Port, cfg.AutoPort, envPairs, cfg.URL)
	plan.env = append(envPairs, injected...)
	for _, p := range plan.env {
		plan.EnvNames = append(plan.EnvNames, strings.SplitN(p, "=", 2)[0])
	}
	sort.Strings(plan.EnvNames)
	return plan, nil
}

// hashPlan covers the resolved argv, cwd, the configured port, every env name and value, and the address. A free
// port picked by autoPort is left out, so the hash of a dry run still fits when another free port is picked later.
func hashPlan(p PreviewPlan, port int, auto bool, env []string, rawURL string) string {
	b, _ := json.Marshal(struct {
		Folder, Config, Cwd, URL string
		Argv, Env                []string
		Port                     int
		Auto                     bool
	}{p.Folder, p.Config, p.Cwd, rawURL, p.Argv, env, port, auto})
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
// the one of the file now means launch.json changed, and nothing starts. The supervisor checks it again.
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
	body, _ := json.Marshal(map[string]string{"op": "preview", "folder": plan.Folder, "config": req.Config, "url": req.URL, "hash": plan.Hash})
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
}

// previews is what the supervisor holds for the preview command. Only the supervisor loop touches it.
type previews struct {
	list  []*window
	dirty bool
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
		x := Window{Folder: w.folder, URL: w.url, Server: Server{Name: w.name, Port: w.srvPort, State: w.state, Error: w.err}}
		if w.pageID != "" {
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
		pv.close(m, i, wsPort)
	}
	w := &window{folder: plan.Folder, name: plan.Config, url: plan.Address, state: "none", since: m.E.Now()}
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
		w.pageID = id
	}
	pv.list = append(pv.list, w)
	pv.dirty = true
	return nil
}

// advance moves each starting server on: listening gives the page, an ended process or 60 s gives "failed".
func (pv *previews) advance(m Manager, wsPort int) {
	for _, w := range pv.list {
		if w.state != "starting" {
			continue
		}
		select {
		case err := <-w.srv.Done():
			w.state, w.err, pv.dirty = "failed", "the server ended"+exitText(err), true
			continue
		default:
		}
		if taken, _ := m.E.PortHolder(w.srvPort); taken {
			w.state, pv.dirty = "live", true
			if m.E.OpenPage != nil {
				if id, err := m.E.OpenPage(wsPort, w.url); err == nil {
					w.pageID = id
				} else {
					w.err = "the page did not open: " + err.Error()
				}
			}
		} else if m.E.Now().Sub(w.since) > 60*time.Second {
			w.state, w.err, pv.dirty = "failed", "the server did not listen within 60 seconds", true
			w.srv.Kill()
		}
	}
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
		if err := pv.open(m, plan, wsPort); err != nil {
			return failReply(err)
		}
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
