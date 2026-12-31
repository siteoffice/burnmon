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
	// StartedBy says who confirmed the start: a znd command by its process number, or a request file nobody confirmed.
	StartedBy string `json:"started_by"`
	WS        string `json:"ws"`
	Server    Server `json:"server"`
}

// Server is the dev server of a window.
type Server struct {
	Name  string `json:"name"`
	Port  int    `json:"port"`
	State string `json:"state"`
	Error string `json:"error"`
	// Warning is set when the server listens beyond 127.0.0.1, so another machine may reach it.
	Warning string `json:"warning"`
}

// stateFile is state.json: the status plus the pid of the supervisor that wrote it and its identity (start time
// and program), so a program that later gets the same number is not taken for the supervisor.
type stateFile struct {
	Status
	Pid   int    `json:"pid"`
	Ident string `json:"ident"`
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
	Identity         func(pid int) string // start time and program of a process; "" when it does not run; nil in old tests
	Pid              func() int
	ChromeCandidates []string
	Spawn            func(argv []string) (pid int, err error)
	Kill             func(pid int) error
	StartChrome      func(argv []string) (Proc, error)
	// GuardDownloads denies downloads until stop; lost closes when that ends by itself. nil in tests without Chrome.
	GuardDownloads func(port int) (lost <-chan struct{}, stop func(), err error)
	Job              func() error // puts the supervisor in a job that ends all children with it
	HerdrRunning     func() bool
	Targets          func(port int) (pages, attached int, err error)
	MemoryMB         func(pid int) int
	Run              func(argv, env []string, in io.Reader, out, errw io.Writer) (int, error) // env is added to the environment

	// The preview commands (contract sections 5 and 6). A nil function means the preview cannot run here.
	LookPath    func(name string) (string, error)
	PortHolder  func(port int) (taken bool, program string) // who listens on 127.0.0.1 or ::1 at this port
	FreePort    func() (int, error)
	StartServer func(argv []string, cwd string, env []string) (Proc, error) // Kill ends the server and its children
	OpenPage    func(port int, url string) (id string, err error)           // a new hidden window on the Chrome at port
	ClosePage   func(port int, id string) error

	// ServerPort says who holds the port of a dev server started as process rootPid (blind check R2 and R4). Nil: the
	// answer of PortHolder is taken as "ours".
	ServerPort func(port, rootPid int) PortState
	// PageURL is the address a page shows now. Nil: every page counts as loaded (blind check R1).
	PageURL func(port int, id string) (string, error)
	// PageTitle is the title a page shows now, "" when it cannot be read. Nil: no title.
	PageTitle func(port int, id string) string
	// Exposed lists the addresses beyond loopback that a process or a child of it listens on. Nil: not checked.
	Exposed func(pid int) []string
	// Audit writes one audit line. The supervisor calls it before it starts Chrome or a preview; an error means the
	// start does not happen. Nil: no audit file here (tests).
	Audit func(AuditRecord) error
}

// PortState is the answer of Env.ServerPort.
type PortState int

const (
	PortFree        PortState = iota // nothing listens
	PortForeign                      // a program outside the process tree of the server listens
	PortNotLoopback                  // the server listens, but 127.0.0.1 does not reach it
	PortOurs                         // the server listens and 127.0.0.1 reaches it
)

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

// ident is the identity of a process, "" when none can be read.
func (m Manager) ident(pid int) string {
	if m.E.Identity == nil {
		return ""
	}
	return m.E.Identity(pid)
}

// running reports whether the process with this number is still the one that wrote the identity. A program that
// got the number of a dead supervisor has another start time, so it is not taken for it (blind check S3).
func (m Manager) running(pid int, ident string) bool {
	if pid <= 0 {
		return false
	}
	if m.E.Identity == nil {
		return m.E.Alive(pid)
	}
	return ident != "" && m.E.Identity(pid) == ident
}

func (m Manager) lockFile() string { return filepath.Join(m.E.Home, "supervisor.lock") }

// readLock reads the pid and identity of the supervisor that holds the lock.
func (m Manager) readLock() (int, string, bool) {
	b, err := os.ReadFile(m.lockFile())
	if err != nil {
		return 0, "", false
	}
	parts := strings.SplitN(string(b), "\n", 2)
	var pid int
	if _, err := fmt.Sscanf(strings.TrimSpace(parts[0]), "%d", &pid); err != nil || pid <= 0 {
		return 0, "", false
	}
	id := ""
	if len(parts) == 2 {
		id = strings.TrimSpace(parts[1])
	}
	return pid, id, true
}

// takeLock makes this process the only supervisor. A lock of a dead owner is taken over. It is the first thing
// Serve does, before it touches any other file (blind check S2).
func (m Manager) takeLock(pid int, ident string) (func(), bool) {
	if err := os.MkdirAll(m.E.Home, 0o755); err != nil {
		return nil, false
	}
	path := m.lockFile()
	body := fmt.Sprintf("%d\n%s", pid, ident)
	for i := 0; i < 3; i++ {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.WriteString(body)
			f.Close()
			return func() {
				if cur, err := os.ReadFile(path); err == nil && string(cur) == body {
					os.Remove(path)
				}
			}, true
		}
		opid, oident, ok := m.readLock()
		if !ok { // a lock that is just being written looks empty for a moment
			m.E.Sleep(100 * time.Millisecond)
			opid, oident, ok = m.readLock()
		}
		if ok && opid != pid && m.running(opid, oident) {
			return nil, false
		}
		os.Remove(path)
	}
	return nil, false
}

// supervisor finds the living supervisor: the owner of the lock, else the writer of a live or starting state.
func (m Manager) supervisor() (int, string, bool) {
	if pid, id, ok := m.readLock(); ok && m.running(pid, id) {
		return pid, id, true
	}
	var sf stateFile
	if readJSONFile(m.E.paths().State(), &sf) == nil && (sf.State == "live" || sf.State == "starting") && m.running(sf.Pid, sf.Ident) {
		return sf.Pid, sf.Ident, true
	}
	return 0, "", false
}

// Status reads state.json. A live or starting state whose supervisor is gone counts as off.
func (m Manager) Status() Status {
	p := m.E.paths()
	var sf stateFile
	st := Status{Schema: 1, State: "off", Windows: []Window{}}
	if err := readJSONFile(p.State(), &sf); err == nil {
		st = sf.Status
		if (st.State == "live" || st.State == "starting") && !m.running(sf.Pid, sf.Ident) {
			st = Status{Schema: 1, State: "off"}
		}
	}
	st.Schema = 1
	if st.Windows == nil {
		st.Windows = []Window{}
	}
	st.Sessions = m.countSessions()
	return st
}

// countSessions counts the sessions/<pid>.json files whose process still is the one that wrote them.
func (m Manager) countSessions() int {
	ents, _ := os.ReadDir(m.E.paths().Sessions())
	n := 0
	for _, e := range ents {
		var s struct {
			Pid   int    `json:"pid"`
			Ident string `json:"ident"`
		}
		if readJSONFile(filepath.Join(m.E.paths().Sessions(), e.Name()), &s) != nil || s.Pid <= 0 {
			continue
		}
		if m.running(s.Pid, s.Ident) {
			n++
		}
	}
	return n
}

// writeAtomic writes through a temp file and a rename, so a reader never sees half a file.
func writeAtomic(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (m Manager) chrome() (string, error) {
	c := FindChrome(m.E.ChromeCandidates, m.E.Exists)
	if c == "" {
		return "", &RefusedError{"Chrome not found; install Google Chrome (Edge is never used)"}
	}
	return c, nil
}

// preflight finds Chrome and refuses a profile that holds an account. Start and Serve both run it.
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
		if readJSONFile(m.E.paths().State(), &sf) == nil && (sf.Pid == pid || m.running(sf.Pid, sf.Ident)) {
			switch sf.State {
			case "live":
				return m.Status(), nil
			case "failed":
				return Status{}, errors.New("the browser failed: " + sf.Reason)
			}
		}
		if !m.E.Alive(pid) {
			// a second start: its supervisor left at once because another one runs, so wait for that one
			if _, _, other := m.supervisor(); !other {
				return Status{}, errors.New("the supervisor ended before it reported")
			}
		}
		if !m.E.Now().Before(deadline) {
			return Status{}, errors.New("the browser did not report live within 30 seconds")
		}
		m.E.Sleep(200 * time.Millisecond)
	}
}

type request struct {
	Op     string `json:"op"`
	Folder string `json:"folder"`
	Config string `json:"config"`
	URL    string `json:"url"`
	Hash   string `json:"hash"`
	Pid    int    `json:"pid,omitempty"`   // the znd command that asks, see confirmer
	Ident  string `json:"ident,omitempty"` // its identity
}

// Stop asks the supervisor to end the browser and returns when the supervisor is gone. A refusal is an error. No
// end within 15 s: its pid is killed if it still is the same process, and its job ends the rest.
func (m Manager) Stop() error {
	pid, ident, ok := m.supervisor()
	if !ok {
		return nil
	}
	p := m.E.paths()
	id := fmt.Sprintf("stop-%d", m.E.Now().UnixNano())
	req := filepath.Join(p.Requests(), id+".json")
	reply := filepath.Join(p.Requests(), id+".reply.json")
	if err := os.MkdirAll(p.Requests(), 0o755); err != nil {
		return err
	}
	if err := writeAtomic(req, []byte(`{"op":"stop"}`)); err != nil {
		return err
	}
	defer os.Remove(reply)
	deadline := m.E.Now().Add(15 * time.Second)
	for m.E.Now().Before(deadline) {
		var r struct {
			OK *bool `json:"ok"`
		}
		if readJSONFile(reply, &r) == nil && r.OK != nil && !*r.OK {
			os.Remove(req)
			return errors.New("the supervisor refused the stop request")
		}
		if m.ended(pid, ident) {
			os.Remove(req)
			return nil
		}
		m.E.Sleep(200 * time.Millisecond)
	}
	os.Remove(req)
	if !m.ended(pid, ident) { // checked again: the number may belong to another program by now
		return m.E.Kill(pid)
	}
	return nil
}

// ended reports that the supervisor is gone, or has written "off" and let go of the lock, so it only has to exit.
func (m Manager) ended(pid int, ident string) bool {
	if !m.running(pid, ident) {
		return true
	}
	var sf stateFile
	if readJSONFile(m.E.paths().State(), &sf) != nil || sf.Pid != pid || sf.State != "off" {
		return false
	}
	lp, _, held := m.readLock()
	return !held || lp != pid
}

// Serve is the supervisor (hidden command "znd browser serve"). It runs until stop, idle, or Chrome ends. Only one
// runs: a second one leaves at once and writes nothing.
func (m Manager) Serve() error {
	p := m.E.paths()
	self := m.E.Pid()
	ident := m.ident(self)
	release, ok := m.takeLock(self, ident)
	if !ok {
		return nil
	}
	defer release()
	started := m.E.Now()
	pv := &previews{}
	var chromePort int
	set := func(state, reason string, port int, mem int) error {
		return writeState(p.State(), stateFile{Status: Status{Schema: 1, State: state, Reason: reason, Port: port,
			StartedUTC: started.UTC().Format(time.RFC3339), MemoryMB: mem, Windows: pv.windows(chromePort)}, Pid: self, Ident: ident})
	}
	fail := func(reason string) error {
		set("failed", reason, 0, 0)
		return errors.New(reason)
	}
	chrome, err := m.preflight()
	if err != nil {
		return fail(err.Error())
	}
	if m.E.Job != nil {
		if err := m.E.Job(); err != nil {
			return fail("the job could not be made: " + err.Error())
		}
	}
	set("starting", "", 0, 0)
	m.clearRequests() // a request from before is not for this browser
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
	if err := m.audit(AuditRecord{Control: "browser.serve", Target: p.Profile(), Command: "znd browser serve"}); err != nil {
		return fail(err.Error())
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
	chromePort = port
	defer pv.stopAll(m, port) // the job ends them too; this ends them at once and in order
	// Before "live", so no page is opened while a download would still be taken.
	var unguarded <-chan struct{}
	if m.E.GuardDownloads != nil {
		lost, stopGuard, err := m.E.GuardDownloads(port)
		if err != nil {
			proc.Kill()
			return fail("downloads could not be switched off: " + err.Error())
		}
		defer stopGuard()
		unguarded = lost
	}
	mem := m.E.MemoryMB(proc.Pid())
	set("live", "", port, mem)
	// the control server is fetched now, not at the first session start (Wilco's look, 2026-12-18)
	if m.E.Node != "" && m.E.Run != nil {
		go m.EnsureMCP(io.Discard)
	}

	save := func() {
		pv.dirty = false
		set("live", "", port, pv.memoryMB(m, proc.Pid()))
	}
	pv.save = save
	idle := NewIdle(m.E.Now)
	// shutdown ends Chrome, writes "off", and only then answers the requests that asked for it
	shutdown := func(reason string, replies []reply) {
		pv.stopAll(m, port)
		proc.Kill()
		select {
		case <-proc.Done():
		case <-time.After(5 * time.Second):
		}
		set("off", reason, 0, 0)
		for _, r := range replies {
			r.write()
		}
	}
	for tick := 1; ; tick++ {
		m.E.Sleep(time.Second)
		select {
		case <-proc.Done():
			return fail("Chrome ended by itself")
		case <-unguarded:
			proc.Kill()
			return fail("the connection that switches downloads off was lost")
		default:
		}
		if stop, replies := m.handleRequests(pv, port); stop {
			shutdown("stopped by a request", replies)
			return nil
		}
		pv.advance(m, port)
		if pv.dirty {
			save()
		}
		// a failing Targets counts as nothing attached; the Herdr check runs in any case
		_, attached, err := m.E.Targets(port)
		if err != nil {
			attached = 0
		}
		if stop, why := idle.Check(attached, m.E.HerdrRunning()); stop {
			shutdown(why, nil)
			return nil
		}
		if tick%10 == 0 {
			save()
		}
	}
}

// clearRequests deletes every file in the requests folder.
func (m Manager) clearRequests() {
	dir := m.E.paths().Requests()
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		os.Remove(filepath.Join(dir, e.Name()))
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

// reply is the answer to one request file. It is written by rename, after the act it names.
type reply struct {
	path    string
	ok      bool
	changed bool // launch.json is not what the user was shown
	refused bool // a precondition is not met
	msg     string
}

func (r reply) write() {
	b, _ := json.Marshal(previewReply{OK: r.ok, Changed: r.changed, Refused: r.refused, Msg: r.msg})
	writeAtomic(r.path, b)
}

// handleRequests reads and deletes each request file. It answers a request that is not a stop at once, and returns
// the answers to a stop for the caller to write after the browser is off. Reply files that nobody took are swept
// after a minute, so a client that was killed leaves nothing behind.
func (m Manager) handleRequests(pv *previews, wsPort int) (bool, []reply) {
	dir := m.E.paths().Requests()
	ents, _ := os.ReadDir(dir)
	stop := false
	var replies []reply
	for _, e := range ents {
		n := e.Name()
		path := filepath.Join(dir, n)
		if strings.HasSuffix(n, ".reply.json") {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > time.Minute {
				os.Remove(path)
			}
			continue
		}
		if !strings.HasSuffix(n, ".json") {
			continue
		}
		var r request
		readJSONFile(path, &r)
		os.Remove(path)
		rpath := filepath.Join(dir, strings.TrimSuffix(n, ".json")+".reply.json")
		switch r.Op {
		case "stop":
			stop = true
			replies = append(replies, reply{path: rpath, ok: true})
		case "preview", "preview-stop":
			rp := pv.handle(m, r, wsPort)
			if pv.dirty && pv.save != nil {
				pv.save() // before the answer, so the status that the command prints holds the new page
			}
			rp.path = rpath
			rp.write()
		default:
			reply{path: rpath}.write()
		}
	}
	return stop, replies
}
