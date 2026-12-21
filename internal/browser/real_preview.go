package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// The machine side of the preview commands: ports, the dev server and the pages of Chrome. All on 127.0.0.1.

// realPortHolder reports whether something listens on the port, on any address, and which program.
func realPortHolder(port int) (bool, string) {
	if conns, err := gnet.Connections("tcp"); err == nil {
		for _, c := range conns {
			if c.Status == "LISTEN" && int(c.Laddr.Port) == port {
				if p, err := process.NewProcess(c.Pid); err == nil {
					if n, err := p.Name(); err == nil && n != "" {
						return true, n
					}
				}
				return true, ""
			}
		}
	}
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return true, ""
	}
	l.Close()
	return false, ""
}

func realFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

type serverProc struct {
	cmd   *exec.Cmd
	done  chan error
	kill  func() // ends the whole job of the server; nil where there is no job
	ended atomic.Bool
	catch *errCatch
}

func (p *serverProc) Pid() int           { return p.cmd.Process.Pid }
func (p *serverProc) Done() <-chan error { return p.done }

// ErrLine is the first error line the server printed, or its first line of stderr.
func (p *serverProc) ErrLine() string { return p.catch.line() }

// Kill ends the server and every child it started. With a job (Windows) or a process group (macOS and Linux) that is
// one call, also when the parent has ended already. Without either it walks the children, children first, and does
// nothing once the server has ended, because the number of an ended process may belong to another program now (blind
// check R7).
func (p *serverProc) Kill() error {
	if p.kill != nil {
		p.kill()
		return nil
	}
	if p.ended.Load() {
		return nil
	}
	root, err := process.NewProcess(int32(p.cmd.Process.Pid))
	if err != nil {
		return p.cmd.Process.Kill()
	}
	var walk func(q *process.Process, depth int)
	walk = func(q *process.Process, depth int) {
		if depth < 8 {
			kids, _ := q.Children()
			for _, k := range kids {
				walk(k, depth+1)
			}
		}
		q.Kill()
	}
	walk(root, 0)
	return nil
}

// realStartServer starts the dev server as an argument list, with no shell and no window. Its output is read for the
// first error line and thrown away.
func realStartServer(argv []string, cwd string, env []string) (Proc, error) {
	c := exec.Command(argv[0], argv[1:]...)
	c.Dir = cwd
	c.Env = serverEnv(os.Environ(), env)
	prepareServer(c)
	catch := &errCatch{}
	c.Stdout, c.Stderr = catch.sink(false), catch.sink(true)
	c.WaitDelay = 2 * time.Second // a child that keeps the pipe open must not keep Wait open
	if err := c.Start(); err != nil {
		return nil, err
	}
	p := &serverProc{cmd: c, done: make(chan error, 1), catch: catch}
	p.kill = attachServer(c)
	go func() {
		err := c.Wait()
		p.ended.Store(true)
		p.done <- err
	}()
	return p, nil
}

// errCatch keeps the first error line of a server: the first line with "error" in it, else the first line of stderr.
type errCatch struct {
	mu          sync.Mutex
	errLine     string
	stderrFirst string
}

type lineSink struct {
	c      *errCatch
	stderr bool
	buf    []byte
}

func (c *errCatch) sink(stderr bool) io.Writer { return &lineSink{c: c, stderr: stderr} }

func (s *lineSink) Write(p []byte) (int, error) {
	s.c.mu.Lock()
	defer s.c.mu.Unlock()
	for _, b := range p {
		if b != '\n' {
			if len(s.buf) < 4096 {
				s.buf = append(s.buf, b)
			}
			continue
		}
		line := strings.TrimSpace(string(s.buf))
		s.buf = s.buf[:0]
		if line == "" {
			continue
		}
		if len(line) > 200 {
			line = line[:200]
		}
		if s.c.errLine == "" && strings.Contains(strings.ToLower(line), "error") {
			s.c.errLine = line
		}
		if s.stderr && s.c.stderrFirst == "" {
			s.c.stderrFirst = line
		}
	}
	return len(p), nil
}

func (c *errCatch) line() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.errLine != "" {
		return c.errLine
	}
	return c.stderrFirst
}

// realServerPort says who holds the port of a server started as process root: a listener in its process tree, and
// whether 127.0.0.1 reaches it (blind check R2 and R4).
func realServerPort(port, root int) PortState {
	conns, err := gnet.Connections("tcp")
	if err != nil {
		return PortFree
	}
	state := PortFree
	for _, c := range conns {
		if c.Status != "LISTEN" || int(c.Laddr.Port) != port {
			continue
		}
		if inTree(root, int(c.Pid)) {
			state = PortNotLoopback
			break
		}
		state = PortForeign
	}
	if state == PortNotLoopback {
		if conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second); err == nil {
			conn.Close()
			return PortOurs
		}
	}
	return state
}

// realExposed lists the TCP listeners of a process and its children that are not on loopback, as address:port.
func realExposed(root int) []string {
	conns, err := gnet.Connections("tcp")
	if err != nil {
		return nil
	}
	ours := map[int32]bool{}
	seen := map[string]bool{}
	var out []string
	for _, c := range conns {
		if c.Status != "LISTEN" || c.Pid <= 0 || !beyondLoopback(c.Laddr.IP) {
			continue
		}
		in, known := ours[c.Pid]
		if !known {
			in = inTree(root, int(c.Pid))
			ours[c.Pid] = in
		}
		at := net.JoinHostPort(c.Laddr.IP, fmt.Sprint(c.Laddr.Port))
		if in && !seen[at] {
			seen[at] = true
			out = append(out, at)
		}
	}
	sort.Strings(out)
	return out
}

// inTree reports whether pid is root or one of its descendants, by the parent numbers, which stay after a parent ended.
func inTree(root, pid int) bool {
	cur := int32(pid)
	for depth := 0; depth < 32 && cur > 0; depth++ {
		if int(cur) == root {
			return true
		}
		p, err := process.NewProcess(cur)
		if err != nil {
			return false
		}
		if cur, err = p.Ppid(); err != nil {
			return false
		}
	}
	return false
}

// realPageURL is the address that a page of the Chrome at port shows now.
func realPageURL(port int, id string) (string, error) {
	u, _, err := realPageInfo(port, id)
	return u, err
}

func realPageTitle(port int, id string) string {
	_, t, _ := realPageInfo(port, id)
	return t
}

func realPageInfo(port int, id string) (url, title string, err error) {
	res, err := cdpCall(port, "Target.getTargets", map[string]any{})
	if err != nil {
		return "", "", err
	}
	var r struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			URL      string `json:"url"`
			Title    string `json:"title"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(res, &r); err != nil {
		return "", "", err
	}
	for _, t := range r.TargetInfos {
		if t.TargetID == id {
			return t.URL, t.Title, nil
		}
	}
	return "", "", ErrNoPage
}

// ErrNoPage: the Chrome answers, and the page is not in its list any more (the page was closed).
var ErrNoPage = errors.New("no such page")

// cdpCall sends one command on the browser address of the Chrome at port and returns its result.
func cdpCall(port int, method string, params any) (json.RawMessage, error) {
	hc := http.Client{Timeout: 3 * time.Second}
	resp, err := hc.Get(fmt.Sprintf("http://127.0.0.1:%d/json/version", port))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var v struct {
		WS string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&v); err != nil {
		return nil, err
	}
	w, err := wsDial(v.WS)
	if err != nil {
		return nil, err
	}
	defer w.Close()
	msg, _ := json.Marshal(map[string]any{"id": 1, "method": method, "params": params})
	if err := w.writeText(msg); err != nil {
		return nil, err
	}
	for {
		b, err := w.readText()
		if err != nil {
			return nil, err
		}
		var r struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(b, &r) != nil || r.ID != 1 {
			continue
		}
		if r.Error != nil {
			return nil, errors.New(r.Error.Message)
		}
		return r.Result, nil
	}
}

// realOpenPage opens a page in a new window of its own, so each worktree has one window.
func realOpenPage(port int, url string) (string, error) {
	res, err := cdpCall(port, "Target.createTarget", map[string]any{"url": url, "newWindow": true})
	if err != nil {
		return "", err
	}
	var r struct {
		TargetID string `json:"targetId"`
	}
	if err := json.Unmarshal(res, &r); err != nil || r.TargetID == "" {
		return "", errors.New("Chrome gave no page id")
	}
	return r.TargetID, nil
}

func realClosePage(port int, id string) error {
	_, err := cdpCall(port, "Target.closeTarget", map[string]any{"targetId": id})
	return err
}
