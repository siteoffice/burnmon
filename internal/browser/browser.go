// Package browser is the logic of `znd browser`: one headless Chrome that a Claude Code session drives and the
// Herdr panel shows. It binds to 127.0.0.1 only, never uses Edge, and starts no shell. The commands in cmd\znd
// stay thin; everything the machine gives (clock, processes, Chrome) comes in through Env, so tests use fakes.
package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MCPVersion is the one version of the control server znd runs and installs.
const MCPVersion = "1.16.0"

// Status is the document of `znd browser status --json` (contract section 3). It holds no env value.
type Status struct {
	Schema     int      `json:"schema"`
	State      string   `json:"state"` // off, starting, live, failed
	Reason     string   `json:"reason"`
	Port       int      `json:"port"`
	StartedUTC string   `json:"started_utc"`
	MemoryMB   int      `json:"memory_mb"`
	Sessions   int      `json:"sessions"`
	Windows    []Window `json:"windows"`
}

// Window is one page with the worktree it belongs to and its dev server. B51 fills it.
type Window struct {
	Folder string `json:"folder"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	WS     string `json:"ws"`
	Server Server `json:"server"`
}

// Server is the dev server of a window.
type Server struct {
	Name  string `json:"name"`
	Port  int    `json:"port"`
	State string `json:"state"`
	Error string `json:"error"`
}

// stateFile is state.json: the status plus the pid of the supervisor that wrote it.
type stateFile struct {
	Status
	Pid int `json:"pid"`
}

// RefusedError is a precondition that is not met (exit 5 in znd).
type RefusedError struct{ Msg string }

func (e *RefusedError) Error() string { return e.Msg }

// Proc is a started Chrome.
type Proc interface {
	Pid() int
	Done() <-chan error
	Kill() error
}

// Env is everything the machine gives. A nil function is a bug of the caller, except where noted.
type Env struct {
	Home             string
	Self             string // the path of znd, started as "znd browser serve"
	Node             string // node, for the control server; empty when not found
	Now              func() time.Time
	Sleep            func(time.Duration)
	Exists           func(path string) bool
	Alive            func(pid int) bool
	Pid              func() int
	ChromeCandidates []string
	Spawn            func(argv []string) (pid int, err error)
	Kill             func(pid int) error
	StartChrome      func(argv []string) (Proc, error)
	Job              func() error // puts the supervisor in a job that ends all children with it
	HerdrRunning     func() bool
	Targets          func(port int) (pages, attached int, err error)
	MemoryMB         func(pid int) int
	Run              func(argv []string, in io.Reader, out, errw io.Writer) (int, error)
}

// Paths are the files of contract section 2.
type Paths struct{ Home string }

func (e Env) paths() Paths { return Paths{Home: e.Home} }

func (p Paths) Profile() string  { return filepath.Join(p.Home, "profile") }
func (p Paths) State() string    { return filepath.Join(p.Home, "state.json") }
func (p Paths) Requests() string { return filepath.Join(p.Home, "requests") }
func (p Paths) Sessions() string { return filepath.Join(p.Home, "sessions") }
func (p Paths) MCPDir() string   { return filepath.Join(p.Home, "mcp") }

// Manager runs the commands against one Env.
type Manager struct{ E Env }

func readJSONFile(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// writeState writes state.json through a temp file and a rename, so a reader never sees half a file.
func writeState(path string, sf stateFile) error {
	if sf.Windows == nil {
		sf.Windows = []Window{}
	}
	sf.Schema = 1
	b, err := json.Marshal(sf)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// CheckLoopbackURL refuses any address that is not on 127.0.0.1 (spec Security: local).
func CheckLoopbackURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("not an address: %q", raw)
	}
	switch u.Scheme {
	case "http", "https", "ws", "wss":
	default:
		return fmt.Errorf("not an address on 127.0.0.1: %q", raw)
	}
	if u.Hostname() != "127.0.0.1" {
		return fmt.Errorf("only 127.0.0.1 is allowed, not %q", u.Hostname())
	}
	return nil
}

// Status reads state.json. A live or starting state whose supervisor is gone counts as off.
func (m Manager) Status() Status {
	p := m.E.paths()
	var sf stateFile
	st := Status{Schema: 1, State: "off", Windows: []Window{}}
	if err := readJSONFile(p.State(), &sf); err == nil {
		st = sf.Status
		if (st.State == "live" || st.State == "starting") && !m.E.Alive(sf.Pid) {
			st = Status{Schema: 1, State: "off"}
		}
	}
	st.Schema = 1
	if st.Windows == nil {
		st.Windows = []Window{}
	}
	st.Sessions = CountSessions(p.Sessions(), m.E.Alive)
	return st
}

// CountSessions counts the sessions/<pid>.json files whose pid still runs.
func CountSessions(dir string, alive func(int) bool) int {
	ents, _ := os.ReadDir(dir)
	n := 0
	for _, e := range ents {
		var pid int
		if _, err := fmt.Sscanf(strings.TrimSuffix(e.Name(), ".json"), "%d", &pid); err == nil && pid > 0 && alive(pid) {
			n++
		}
	}
	return n
}

func (m Manager) chrome() (string, error) {
	c := FindChrome(m.E.ChromeCandidates, m.E.Exists)
	if c == "" {
		return "", &RefusedError{"Chrome not found; install Google Chrome (Edge is never used)"}
	}
	return c, nil
}

func (m Manager) preflight() (string, error) {
	c, err := m.chrome()
	if err != nil {
		return "", err
	}
	if ProfileHasAccount(m.E.paths().Profile()) {
		return "", &RefusedError{"the browser profile holds an account; znd will not start it. Move the profile folder " + m.E.paths().Profile() + " away"}
	}
	return c, nil
}

// Describe is the dry run text of an acting command.
func (m Manager) Describe(op string) (string, error) {
	switch op {
	case "start":
		c, err := m.preflight()
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("would start the browser: headless Chrome %s, no window, bound to 127.0.0.1 on a port Chrome picks, profile %s, held in one job with its supervisor (%s browser serve)",
			c, m.E.paths().Profile(), m.E.Self), nil
	case "stop":
		return "would stop the browser and everything it started", nil
	}
	return "", fmt.Errorf("unknown operation %q", op)
}

// Start starts the supervisor and returns when the state is live or failed, after 30 s at most.
func (m Manager) Start() (Status, error) {
	if st := m.Status(); st.State == "live" || st.State == "starting" {
		return st, nil
	}
	if _, err := m.preflight(); err != nil {
		return Status{}, err
	}
	pid, err := m.E.Spawn([]string{m.E.Self, "browser", "serve"})
	if err != nil {
		return Status{}, fmt.Errorf("the supervisor could not start: %w", err)
	}
	deadline := m.E.Now().Add(30 * time.Second)
	for {
		var sf stateFile
		if readJSONFile(m.E.paths().State(), &sf) == nil && sf.Pid == pid {
			switch sf.State {
			case "live":
				return m.Status(), nil
			case "failed":
				return Status{}, errors.New("the browser failed: " + sf.Reason)
			}
		}
		if !m.E.Alive(pid) {
			return Status{}, errors.New("the supervisor ended before it reported")
		}
		if !m.E.Now().Before(deadline) {
			return Status{}, errors.New("the browser did not report live within 30 seconds")
		}
		m.E.Sleep(200 * time.Millisecond)
	}
}

type request struct {
	Op string `json:"op"`
}

// Stop asks the supervisor to end the browser. No answer within 15 s: its pid is killed, and its job ends the rest.
func (m Manager) Stop() error {
	st := m.Status()
	if st.State == "off" {
		return nil
	}
	var sf stateFile
	if err := readJSONFile(m.E.paths().State(), &sf); err != nil {
		return nil
	}
	p := m.E.paths()
	id := fmt.Sprintf("stop-%d", m.E.Now().UnixNano())
	req := filepath.Join(p.Requests(), id+".json")
	reply := filepath.Join(p.Requests(), id+".reply.json")
	if err := os.MkdirAll(p.Requests(), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(req, []byte(`{"op":"stop"}`), 0o644); err != nil {
		return err
	}
	deadline := m.E.Now().Add(15 * time.Second)
	for m.E.Now().Before(deadline) {
		if _, err := os.Stat(reply); err == nil || !m.E.Alive(sf.Pid) {
			os.Remove(reply)
			os.Remove(req)
			return nil
		}
		m.E.Sleep(200 * time.Millisecond)
	}
	os.Remove(req)
	return m.E.Kill(sf.Pid)
}

// Serve is the supervisor (hidden command "znd browser serve"). It runs until stop, idle, or Chrome ends.
func (m Manager) Serve() error {
	p := m.E.paths()
	self := m.E.Pid()
	started := m.E.Now()
	set := func(state, reason string, port int, mem int) error {
		return writeState(p.State(), stateFile{Status: Status{Schema: 1, State: state, Reason: reason, Port: port,
			StartedUTC: started.UTC().Format(time.RFC3339), MemoryMB: mem}, Pid: self})
	}
	fail := func(reason string) error {
		set("failed", reason, 0, 0)
		return errors.New(reason)
	}
	chrome, err := m.chrome()
	if err != nil {
		return fail(err.Error())
	}
	if m.E.Job != nil {
		if err := m.E.Job(); err != nil {
			return fail("the job could not be made: " + err.Error())
		}
	}
	set("starting", "", 0, 0)
	portFile := filepath.Join(p.Profile(), "DevToolsActivePort")
	os.Remove(portFile) // Chrome never deletes it, so an old one would give a dead port
	deadline := started.Add(30 * time.Second)
	lock := filepath.Join(p.Profile(), "lockfile")
	for m.E.Exists(lock) {
		if !m.E.Now().Before(deadline) {
			return fail("the last Chrome is still closing, try again in a minute")
		}
		m.E.Sleep(500 * time.Millisecond)
	}
	proc, err := m.E.StartChrome(append([]string{chrome}, ChromeArgs(p.Profile())...))
	if err != nil {
		return fail("Chrome did not start: " + err.Error())
	}
	var port int
	for port == 0 {
		port = readPortFile(portFile)
		if port != 0 {
			break
		}
		if !m.E.Now().Before(deadline) {
			proc.Kill()
			return fail("Chrome did not report its port within 30 seconds")
		}
		m.E.Sleep(200 * time.Millisecond)
	}
	mem := m.E.MemoryMB(proc.Pid())
	set("live", "", port, mem)

	idle := NewIdle(m.E.Now)
	shutdown := func(reason string) {
		proc.Kill()
		select {
		case <-proc.Done():
		case <-time.After(5 * time.Second):
		}
		set("off", reason, 0, 0)
	}
	for tick := 1; ; tick++ {
		m.E.Sleep(time.Second)
		select {
		case <-proc.Done():
			return fail("Chrome ended by itself")
		default:
		}
		if m.handleRequests() {
			shutdown("stopped by a request")
			return nil
		}
		pages, attached, err := m.E.Targets(port)
		_ = pages
		if err == nil {
			if stop, why := idle.Check(attached, m.E.HerdrRunning()); stop {
				shutdown(why)
				return nil
			}
		}
		if tick%10 == 0 {
			set("live", "", port, m.E.MemoryMB(proc.Pid()))
		}
	}
}

func readPortFile(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var port int
	line := strings.SplitN(strings.TrimSpace(string(b)), "\n", 2)[0]
	if _, err := fmt.Sscanf(strings.TrimSpace(line), "%d", &port); err != nil || port < 1 || port > 65535 {
		return 0
	}
	return port
}

// handleRequests answers each request file and reports whether one of them asked to stop.
func (m Manager) handleRequests() bool {
	dir := m.E.paths().Requests()
	ents, _ := os.ReadDir(dir)
	stop := false
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".json") || strings.HasSuffix(n, ".reply.json") {
			continue
		}
		var r request
		path := filepath.Join(dir, n)
		readJSONFile(path, &r)
		os.Remove(path)
		ok := r.Op == "stop"
		reply := filepath.Join(dir, strings.TrimSuffix(n, ".json")+".reply.json")
		b, _ := json.Marshal(map[string]any{"ok": ok})
		os.WriteFile(reply, b, 0o644)
		if ok {
			stop = true
		}
	}
	return stop
}
