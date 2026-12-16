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
	cmd  *exec.Cmd
	done chan error
}

func (p *serverProc) Pid() int           { return p.cmd.Process.Pid }
func (p *serverProc) Done() <-chan error { return p.done }

// Kill ends the server and every child it started, children first. Windows does not do that by itself.
func (p *serverProc) Kill() error {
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

// realStartServer starts the dev server as an argument list, with no shell and no window.
func realStartServer(argv []string, cwd string, env []string) (Proc, error) {
	c := exec.Command(argv[0], argv[1:]...)
	c.Dir = cwd
	c.Env = append(os.Environ(), env...)
	hide(c)
	if err := c.Start(); err != nil {
		return nil, err
	}
	p := &serverProc{cmd: c, done: make(chan error, 1)}
	go func() { p.done <- c.Wait() }()
	return p, nil
}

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
