package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ErrMCPMissing means the fixed version of the control server is not in the mcp folder.
var ErrMCPMissing = errors.New("chrome-devtools-mcp " + MCPVersion + " is not installed")

// MCPArgs are the flags after "node <file>" (contract section 7).
func MCPArgs(profile string) []string {
	return []string{"--no-usage-statistics", "--no-performance-crux", "--no-category-performance", "--no-category-memory",
		"--no-category-emulation", "--autoConnect", "--userDataDir", profile, "--idleTimeout", "5m"}
}

// MCPEnv is added to the environment of the control server. It asks the npm registry for news once a day by a
// process of its own unless this is set (blind check R5); the spec says it runs the fixed version and makes no
// other network call.
func MCPEnv() []string { return []string{"CHROME_DEVTOOLS_MCP_NO_UPDATE_CHECKS=1"} }

// InstallEnv is added to the environment of the one-time install: npm keeps its update notice to itself too.
func InstallEnv() []string { return []string{"NPM_CONFIG_UPDATE_NOTIFIER=false"} }

// InstallArgv runs npm-cli.js with node, not npm.cmd, so no cmd.exe is started (contract section 6).
func InstallArgv(node, npmCli, dir string) []string {
	return []string{node, npmCli, "install", "chrome-devtools-mcp@" + MCPVersion, "--prefix", dir, "--ignore-scripts",
		"--no-audit", "--no-fund"}
}

// FindNpmCli looks for npm-cli.js of the Node install that holds node.
func FindNpmCli(node string, exists func(string) bool) string {
	d := filepath.Dir(node)
	for _, c := range []string{
		filepath.Join(d, "node_modules", "npm", "bin", "npm-cli.js"),
		filepath.Join(d, "..", "lib", "node_modules", "npm", "bin", "npm-cli.js"),
	} {
		if exists(c) {
			return c
		}
	}
	return ""
}

// ResolveMCP returns the JavaScript file named by "bin" of the installed package, after it checks the version.
func ResolveMCP(dir string) (string, error) {
	pkg := filepath.Join(dir, "node_modules", "chrome-devtools-mcp")
	var meta struct {
		Version string          `json:"version"`
		Bin     json.RawMessage `json:"bin"`
	}
	if err := readJSONFile(filepath.Join(pkg, "package.json"), &meta); err != nil || meta.Version != MCPVersion {
		return "", ErrMCPMissing
	}
	var bin string
	if json.Unmarshal(meta.Bin, &bin) != nil {
		var m map[string]string
		if json.Unmarshal(meta.Bin, &m) != nil || m["chrome-devtools-mcp"] == "" {
			return "", ErrMCPMissing
		}
		bin = m["chrome-devtools-mcp"]
	}
	js := filepath.Join(pkg, filepath.FromSlash(bin))
	if rel, err := filepath.Rel(pkg, js); err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("the bin of the package points outside it: %q", bin)
	}
	return js, nil
}

// MCP is "znd browser mcp": the line a Claude Code session starts. It finds the browser and runs the fixed version
// of the control server against the profile folder, which the server reads at each connect. It does not wait.
func (m Manager) MCP(in io.Reader, out, errw io.Writer) (int, error) {
	p := m.E.paths()
	if m.Status().State != "live" {
		fmt.Fprintln(errw, "no browser runs: start the browser in Herdr, panel Browser")
	}
	js, err := m.EnsureMCP(errw)
	if err != nil {
		return 0, err
	}
	pid := m.E.Pid()
	sf := filepath.Join(p.Sessions(), fmt.Sprintf("%d.json", pid))
	os.MkdirAll(p.Sessions(), 0o755)
	os.WriteFile(sf, []byte(fmt.Sprintf(`{"pid":%d,"ident":%q,"started_utc":%q}`, pid, m.ident(pid), m.E.Now().UTC().Format("2006-01-02T15:04:05Z"))), 0o644)
	defer os.Remove(sf)
	return m.E.Run(append([]string{m.E.Node, js}, MCPArgs(p.Profile())...), MCPEnv(), in, out, errw)
}

// EnsureMCP returns the file of the control server and fetches the fixed version once when it is missing. The
// supervisor calls it when the browser is live, so a Claude Code session never waits for the fetch: a session gives
// a server 30 s to answer, and the first fetch took longer on 2026-12-18 (Wilco's look).
func (m Manager) EnsureMCP(errw io.Writer) (string, error) {
	p := m.E.paths()
	if m.E.Node == "" {
		return "", &RefusedError{"node not found; the control server needs Node.js"}
	}
	js, err := ResolveMCP(p.MCPDir())
	if errors.Is(err, ErrMCPMissing) {
		npm := FindNpmCli(m.E.Node, m.E.Exists)
		if npm == "" {
			return "", &RefusedError{"npm-cli.js not found next to node; cannot fetch chrome-devtools-mcp " + MCPVersion}
		}
		fmt.Fprintln(errw, "fetching chrome-devtools-mcp "+MCPVersion+" once")
		os.MkdirAll(p.MCPDir(), 0o755)
		if code, err := m.E.Run(InstallArgv(m.E.Node, npm, p.MCPDir()), InstallEnv(), nil, errw, errw); err != nil || code != 0 {
			return "", fmt.Errorf("the install of chrome-devtools-mcp %s failed (exit %d, %v)", MCPVersion, code, err)
		}
		js, err = ResolveMCP(p.MCPDir())
	}
	return js, err
}
