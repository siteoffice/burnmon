package browser

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPInstallsOnceThenRunsNodeWithItsOwnFile(t *testing.T) {
	m, f := newMgr(t)
	p := m.E.paths()
	node := filepath.Join(t.TempDir(), "node.exe")
	m.E.Node = node
	npm := filepath.Join(filepath.Dir(node), "node_modules", "npm", "bin", "npm-cli.js")
	writeJSON(t, npm, "//")
	var calls [][]string
	var sessionSeen bool
	m.E.Run = func(argv, env []string, in io.Reader, out, errw io.Writer) (int, error) {
		calls = append(calls, argv)
		if strings.Contains(strings.Join(argv, " "), "install") {
			writeJSON(t, filepath.Join(p.MCPDir(), "node_modules", "chrome-devtools-mcp", "package.json"),
				`{"version":"1.16.0","bin":{"chrome-devtools-mcp":"build/index.js"}}`)
			return 0, nil
		}
		_, err := os.Stat(filepath.Join(p.Sessions(), "7.json"))
		sessionSeen = err == nil
		return 3, nil
	}
	var errb bytes.Buffer
	code, err := m.MCP(nil, io.Discard, &errb)
	if err != nil || code != 3 {
		t.Fatalf("code %d err %v", code, err)
	}
	if len(calls) != 2 || calls[0][0] != node || !strings.HasSuffix(calls[0][1], "npm-cli.js") {
		t.Fatalf("calls %q", calls)
	}
	run := strings.Join(calls[1], " ")
	if calls[1][0] != node || !strings.HasSuffix(calls[1][1], filepath.Join("build", "index.js")) ||
		!strings.Contains(run, "--no-usage-statistics") || !strings.Contains(run, "--no-performance-crux") || !strings.Contains(run, "--userDataDir "+p.Profile()) {
		t.Errorf("run line %q", run)
	}
	if strings.Contains(run, "npx") || strings.Contains(strings.ToLower(run), ".cmd") {
		t.Errorf("a shell file in the run line: %q", run)
	}
	if !sessionSeen {
		t.Error("no session file while the server ran")
	}
	if _, err := os.Stat(filepath.Join(p.Sessions(), "7.json")); err == nil {
		t.Error("the session file stays")
	}
	if !strings.Contains(errb.String(), "start the browser in Herdr, panel Browser") {
		t.Errorf("stderr: %q", errb.String())
	}
	_ = f
	// second call: installed, so one run only
	calls = nil
	if _, err := m.MCP(nil, io.Discard, io.Discard); err != nil || len(calls) != 1 {
		t.Errorf("second call: %v %q", err, calls)
	}
}

func TestMCPNeedsNode(t *testing.T) {
	m, _ := newMgr(t)
	m.E.Node = ""
	var ref *RefusedError
	if _, err := m.MCP(nil, io.Discard, io.Discard); !errors.As(err, &ref) {
		t.Errorf("%v", err)
	}
}

// Wilco's look, 2026-12-18: a session gave the control server 30 s, and the first fetch took longer. EnsureMCP lets
// the supervisor fetch it when the browser goes live; a second call finds it and runs nothing.
func TestEnsureMCPFetchesOnceAndThenFindsIt(t *testing.T) {
	m, _ := newMgr(t)
	p := m.E.paths()
	node := filepath.Join(t.TempDir(), "node.exe")
	m.E.Node = node
	writeJSON(t, filepath.Join(filepath.Dir(node), "node_modules", "npm", "bin", "npm-cli.js"), "//")
	runs := 0
	m.E.Run = func(argv, env []string, in io.Reader, out, errw io.Writer) (int, error) {
		runs++
		writeJSON(t, filepath.Join(p.MCPDir(), "node_modules", "chrome-devtools-mcp", "package.json"),
			`{"version":"1.16.0","bin":{"chrome-devtools-mcp":"build/index.js"}}`)
		return 0, nil
	}
	js, err := m.EnsureMCP(io.Discard)
	if err != nil || !strings.HasSuffix(js, filepath.Join("build", "index.js")) || runs != 1 {
		t.Fatalf("first: %q %v runs %d", js, err, runs)
	}
	if _, err := m.EnsureMCP(io.Discard); err != nil || runs != 1 {
		t.Errorf("second: %v runs %d", err, runs)
	}
	m.E.Node = ""
	if _, err := m.EnsureMCP(io.Discard); err == nil {
		t.Error("no node must refuse")
	}
}
