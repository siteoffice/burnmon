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
	if m.E.Node == "" {
		return 0, &RefusedError{"node not found; the control server needs Node.js"}
	}
	js, err := ResolveMCP(p.MCPDir())
	if errors.Is(err, ErrMCPMissing) {
		npm := FindNpmCli(m.E.Node, m.E.Exists)
		if npm == "" {
			return 0, &RefusedError{"npm-cli.js not found next to node; cannot fetch chrome-devtools-mcp " + MCPVersion}
		}
		fmt.Fprintln(errw, "fetching chrome-devtools-mcp "+MCPVersion+" once")
		os.MkdirAll(p.MCPDir(), 0o755)
		if code, err := m.E.Run(InstallArgv(m.E.Node, npm, p.MCPDir()), nil, errw, errw); err != nil || code != 0 {
			return 0, fmt.Errorf("the install of chrome-devtools-mcp %s failed (exit %d, %v)", MCPVersion, code, err)
		}
		js, err = ResolveMCP(p.MCPDir())
	}
	if err != nil {
		return 0, err
	}
	pid := m.E.Pid()
	sf := filepath.Join(p.Sessions(), fmt.Sprintf("%d.json", pid))
	os.MkdirAll(p.Sessions(), 0o755)
	os.WriteFile(sf, []byte(fmt.Sprintf(`{"pid":%d,"started_utc":%q}`, pid, m.E.Now().UTC().Format("2006-01-02T15:04:05Z"))), 0o644)
	defer os.Remove(sf)
	return m.E.Run(append([]string{m.E.Node, js}, MCPArgs(p.Profile())...), in, out, errw)
}
