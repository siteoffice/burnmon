package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/fsutil"
	"burnmon/internal/meter"
	"burnmon/internal/settings"
)

// meterEnv is what znd meter needs from the machine, so tests use temp folders.
type meterEnv struct {
	// Dir is the meter folder, <BurnMon data folder>\meter.
	Dir string
	Now func() time.Time
	// ExeDir and DataDir are where znd.json is looked for (the key meter_chain).
	ExeDir, DataDir string
	// ClaudeSettings is the Claude Code user settings file that install changes.
	ClaudeSettings string
	// RunChain runs the chained status line command with the same input.
	RunChain func(ctx context.Context, argv []string, in []byte) ([]byte, error)
}

func (e meterEnv) now() time.Time {
	if e.Now == nil {
		return time.Now()
	}
	return e.Now()
}

// chainBound is how long the chained status line command may run. The meter
// file is written before it starts, so a slow chain loses only its own output.
const chainBound = 5 * time.Second

// maxMeterInput bounds what meter write reads from standard input.
const maxMeterInput = 1 << 20

const meterUsage = "usage: znd meter write   (status line command, reads JSON on standard input)\n" +
	"       znd meter install [--claude-settings <file>] (--dry-run | --yes)\n" +
	"       znd meter uninstall [--claude-settings <file>] (--dry-run | --yes)"

// realMeterEnv is the meter on this machine: the meter folder in the BurnMon
// data folder (so the Mac gets its own data folder) and the user settings file
// of Claude Code. Claude Code reads that file from CLAUDE_CONFIG_DIR when it is
// set, so a second login has its own settings file and needs its own install.
func realMeterEnv(exeDir, dataDir string) meterEnv {
	claudeDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if claudeDir == "" {
		home, _ := os.UserHomeDir()
		claudeDir = filepath.Join(home, ".claude")
	}
	return meterEnv{Dir: filepath.Join(dataDir, "meter"), Now: time.Now, ExeDir: exeDir, DataDir: dataDir,
		ClaudeSettings: filepath.Join(claudeDir, "settings.json"), RunChain: execChain}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// execChain starts argv (a shell and the chained command line, see chainArgv)
// without a console window, gives it the input and returns its standard output.
func execChain(ctx context.Context, argv []string, in []byte) ([]byte, error) {
	if len(argv) == 0 {
		return nil, fmt.Errorf("no shell found to run the chained command")
	}
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, path, argv[1:]...)
	cmd.Stdin = bytes.NewReader(in)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.WaitDelay = 300 * time.Millisecond
	hideChainWindow(cmd)
	err = cmd.Run()
	return out.Bytes(), err
}

// runMeter is znd meter: write (the status line command) and install or
// uninstall (acting commands, Wilco's hand steps, never run by a panel).
func runMeter(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, meterUsage)
		return exitUsage
	}
	var env meterEnv
	if d.meter != nil {
		env = d.meter()
	}
	switch args[0] {
	case "write":
		return runMeterWrite(stdout, env, d)
	case "install", "uninstall":
		return runMeterInstall(args[0] == "install", args[1:], stdout, stderr, env, d)
	}
	fmt.Fprintln(stderr, meterUsage)
	return exitUsage
}

// runMeterWrite always exits 0: a status line command that fails shows nothing
// and Claude Code would hide the user's own bar. The file is written first.
func runMeterWrite(stdout io.Writer, env meterEnv, d deps) int {
	var in []byte
	if d.stdin != nil {
		in, _ = io.ReadAll(io.LimitReader(d.stdin, maxMeterInput))
	}
	line, _ := meter.Write(env.Dir, in, env.now())
	out := line
	if chain := meterChain(env); chain != "" && env.RunChain != nil {
		ctx, cancel := context.WithTimeout(context.Background(), chainBound)
		o, err := env.RunChain(ctx, chainArgv(runtime.GOOS, os.Getenv, fileExists, exec.LookPath, chain), in)
		cancel()
		if s := strings.TrimRight(string(o), "\r\n"); err == nil && strings.TrimSpace(s) != "" {
			out = s
		}
	}
	if out != "" {
		fmt.Fprintln(stdout, out)
	}
	return exitOK
}

// zndJSON is one read of znd.json: what is shown and what is written come from
// the same bytes.
type zndJSON struct {
	path string
	seen fsutil.Seen
	obj  map[string]json.RawMessage // never nil
}

// readZndJSON reads znd.json by the rule of fsutil.ReadSettings.
func readZndJSON(env meterEnv, emptyWait time.Duration) (zndJSON, error) {
	file, _, _ := settings.Locate(env.ExeDir, env.DataDir)
	z := zndJSON{path: file, obj: map[string]json.RawMessage{}}
	data, seen, err := fsutil.ReadSettings(file, emptyWait)
	if err != nil {
		return z, err
	}
	z.seen = seen
	if seen.Exists {
		err = json.Unmarshal(data, &z.obj)
	}
	return z, err
}

// chain is the key meter_chain, or "". The key is read raw, outside the settings
// table: the Herdr settings page offers no way to edit a free command line, so
// install and uninstall are the only writers (chosen by lane A, for the gate).
func (z zndJSON) chain() string {
	var s string
	_ = json.Unmarshal(z.obj[meter.ChainKey], &s)
	return strings.TrimSpace(s)
}

// meterChain is the chain for meter write, which shows its own line when znd.json
// cannot be read. It does not wait for an empty file: a status line is on a clock.
func meterChain(env meterEnv) string {
	z, err := readZndJSON(env, 0)
	if err != nil {
		return ""
	}
	return z.chain()
}

// fileChange is one planned write.
type fileChange struct {
	path string
	seen fsutil.Seen
	next []byte
}

// zndJSONChange plans the znd.json edit: set the chain, or remove the key when
// chain is "". It returns nil when nothing changes.
func zndJSONChange(z zndJSON, chain string) (*fileChange, error) {
	_, had := z.obj[meter.ChainKey]
	if chain == "" {
		if !had {
			return nil, nil
		}
		delete(z.obj, meter.ChainKey)
	} else {
		raw, _ := json.Marshal(chain)
		z.obj[meter.ChainKey] = raw
	}
	next, err := json.MarshalIndent(z.obj, "", "  ")
	if err != nil {
		return nil, err
	}
	return &fileChange{path: z.path, seen: z.seen, next: append(next, '\n')}, nil
}

// runMeterInstall plans the change, prints it, and with --yes writes it after
// an audit start line. The settings file path is a flag so tests work on a copy.
func runMeterInstall(install bool, args []string, stdout, stderr io.Writer, env meterEnv, d deps) int {
	verb := "uninstall"
	if install {
		verb = "install"
	}
	var rest []string
	claudeFile := env.ClaudeSettings
	for i := 0; i < len(args); i++ {
		if args[i] == "--claude-settings" {
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "missing value for --claude-settings\n"+meterUsage)
				return exitUsage
			}
			i++
			claudeFile = args[i]
			continue
		}
		rest = append(rest, args[i])
	}
	pos, dry, yes, bad := splitFlags(rest)
	if bad != "" || len(pos) != 0 || dry == yes {
		fmt.Fprintln(stderr, "give exactly one of --dry-run and --yes, and no other word\n"+meterUsage)
		return exitUsage
	}
	if claudeFile == "" {
		fmt.Fprintln(stderr, "refused: no Claude Code settings file is known here")
		return exitRefused
	}
	oldClaude, seenClaude, err := fsutil.ReadSettings(claudeFile, fsutil.EmptyWait)
	if err != nil {
		fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
		return exitRefused
	}
	var changes []fileChange
	var note string
	if install {
		next, chain, changed, err := meter.Install(oldClaude)
		if err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error())
			return exitRefused
		}
		if !changed {
			fmt.Fprintln(stdout, "the meter is already installed in "+claudeFile+"; nothing written")
			return exitOK
		}
		if chain != "" {
			z, err := readZndJSON(env, fsutil.EmptyWait)
			if err != nil {
				fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
				return exitRefused
			}
			old := z.chain() // before the edit, which changes z
			zc, err := zndJSONChange(z, chain)
			if err != nil {
				fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
				return exitRefused
			}
			if zc != nil {
				changes = append(changes, *zc) // the chain is kept first: a failed second write leaves it harmless
			}
			note = fmt.Sprintf("# change: your status line command moves to %s in %s: %s", meter.ChainKey, zndFilePath(env), chain)
			if old != "" && old != chain {
				note += fmt.Sprintf("\n# warning: %s holds the command of another install and is replaced, znd keeps one: %s", meter.ChainKey, old)
			}
		}
		changes = append(changes, fileChange{path: claudeFile, seen: seenClaude, next: next})
	} else {
		// A chain that cannot be read is not "no chain": the status line would be
		// removed and the user's command with it.
		z, err := readZndJSON(env, fsutil.EmptyWait)
		if err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
			return exitRefused
		}
		chain := z.chain()
		next, changed, err := meter.Uninstall(oldClaude, chain)
		if err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error())
			return exitRefused
		}
		if !changed {
			fmt.Fprintln(stdout, "the meter is not installed in "+claudeFile+"; nothing written")
			return exitOK
		}
		changes = append(changes, fileChange{path: claudeFile, seen: seenClaude, next: next})
		if zc, err := zndJSONChange(z, ""); err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
			return exitRefused
		} else if zc != nil {
			changes = append(changes, *zc)
		}
		if chain != "" {
			note = fmt.Sprintf("# change: your status line command comes back from %s: %s", meter.ChainKey, chain)
		} else {
			note = "# change: the statusLine entry is removed, it had no command before the install"
		}
	}
	fmt.Fprintf(stdout, "# runs in: znd\n# file: %s\n# change: statusLine.command -> %s\n", claudeFile, planCommand(install, changes, claudeFile))
	if note != "" {
		fmt.Fprintln(stdout, note)
	}
	if dry {
		return exitOK
	}

	a := d.audit()
	af, err := controls.OpenAudit(a.Path)
	if err != nil {
		fmt.Fprintln(stderr, "refused: the audit line cannot be written, nothing is written: "+err.Error())
		return exitRefused
	}
	defer af.Close()
	control := "meter_" + verb
	command := "meter " + verb
	start := controls.AuditLine{Time: a.Now().UTC().Format(time.RFC3339), Control: control, Target: claudeFile, Command: command, Phase: "start"}
	if err := controls.WriteAudit(af, start); err != nil {
		fmt.Fprintln(stderr, "refused: the audit line cannot be written, nothing is written: "+err.Error())
		return exitRefused
	}
	result := controls.AuditLine{Time: start.Time, Control: control, Target: claudeFile, Command: command}
	code := exitOK
	for _, c := range changes {
		if err := writeSettings(c.path, c.seen, c.next); err != nil {
			result.ExitCode, result.Refused = exitRefused, err.Error()
			fmt.Fprintln(stderr, "refused: "+err.Error())
			code = exitRefused
			break
		}
	}
	if code == exitOK {
		fmt.Fprintln(stdout, "saved: "+verb+"ed the meter in "+claudeFile)
	}
	result.Time = a.Now().UTC().Format(time.RFC3339)
	if err := controls.WriteAudit(af, result); err != nil {
		fmt.Fprintln(stderr, "the result line could not be written: "+err.Error())
		return exitFailed
	}
	return code
}

func zndFilePath(env meterEnv) string {
	f, _, _ := settings.Locate(env.ExeDir, env.DataDir)
	return f
}

// planCommand is the command the status line has after the change, for the
// preview line.
func planCommand(install bool, changes []fileChange, claudeFile string) string {
	for _, c := range changes {
		if c.path != claudeFile {
			continue
		}
		var m map[string]json.RawMessage
		if json.Unmarshal(c.next, &m) != nil {
			break
		}
		var sl map[string]json.RawMessage
		if json.Unmarshal(m["statusLine"], &sl) != nil {
			return "(none, the entry is removed)"
		}
		var cmd string
		_ = json.Unmarshal(sl["command"], &cmd)
		return cmd
	}
	return meter.Command
}
