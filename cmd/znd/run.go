package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"burnmon/internal/act"
	"burnmon/internal/controls"
	"burnmon/internal/controlsenv"
)

const runUsage = "usage: znd run list --json   (read command)\n" +
	"       znd run start --spec <path> (--dry-run | --yes)\n" +
	"       znd run quick --project <name> --text \"<one line>\" (--dry-run | --yes)"

const (
	runMaxText    = 200
	runMaxCapture = 1 << 20
	runTimeout    = 2 * time.Minute
)

// runEnv is what znd run needs from the machine, so tests inject fakes. Exec runs one argv list and returns the
// exit code with the captured output; it never uses a shell.
type runEnv struct {
	ForemanRoot string
	Python      string
	PythonErr   error
	HasScript   func(path string) bool
	Exec        func(ctx context.Context, argv []string) (code int, stdout, stderr string, err error)
	Now         func() time.Time
}

// runProjectRe is the name rule of Foreman's quick_job.py (check_project): letters, digits, '.', '_' and '-'.
var runProjectRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// checkRunText is the text rule of Foreman's quick_job.py (check_text): one line of 1 to 200 printable ASCII
// characters with no backtick. The text goes only into the spec file; here it reaches Foreman as one argv element.
func checkRunText(text string) error {
	if n := utf8.RuneCountInString(text); n < 1 || n > runMaxText {
		return fmt.Errorf("the text must be 1 to %d characters", runMaxText)
	}
	for _, r := range text {
		if r < 32 || r > 126 {
			return errors.New("the text must be one line of printable ASCII characters")
		}
	}
	if strings.Contains(text, "`") {
		return errors.New("the text must not hold a backtick")
	}
	return nil
}

// checkRunProject is the name rule of Foreman's quick_job.py. Foreman still resolves the folder and the allowlist.
func checkRunProject(name string) error {
	if !runProjectRe.MatchString(name) || strings.Trim(name, ".") == "" {
		return errors.New("the project name may hold only letters, digits, '.', '_' and '-', and not only dots")
	}
	return nil
}

// checkRunSpec refuses a spec path that is empty, starts with a dash or holds a control character. Foreman
// then checks that the file sits in a specs folder.
func checkRunSpec(p string) error {
	if p == "" || strings.HasPrefix(p, "-") || strings.ContainsFunc(p, func(r rune) bool { return r < 32 }) {
		return errors.New("the spec path must be a file path")
	}
	return nil
}

// runFlags is the parsed command line of znd run.
type runFlags struct {
	jsonOut, dry, yes   bool
	spec, project, text string
	gotSpec, gotProject bool
	gotText             bool
}

func parseRunFlags(args []string) (runFlags, string) {
	var f runFlags
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--json", "-json":
			f.jsonOut = true
		case "--dry-run":
			f.dry = true
		case "--yes":
			f.yes = true
		case "--spec", "--project", "--text":
			if i+1 >= len(args) {
				return f, a + " needs a value"
			}
			i++
			switch a {
			case "--spec":
				f.spec, f.gotSpec = args[i], true
			case "--project":
				f.project, f.gotProject = args[i], true
			default:
				f.text, f.gotText = args[i], true
			}
		default:
			return f, "unknown argument " + a
		}
	}
	return f, ""
}

// runScript is Foreman's quick_job.py under foreman_root.
func runScript(root string) string { return filepath.Join(root, "flows", "_lib", "quick_job.py") }

// runArgv builds the argv list for one Foreman subcommand. -E -s drops PYTHONPATH and the user site and keeps the
// script's folder on sys.path (the pattern of controls.CloseArgv). The values a person typed ride after an equals
// sign, so a value that starts with a dash is never read as a flag.
func runArgv(env runEnv, sub string, f runFlags) []string {
	argv := []string{env.Python, "-E", "-s", runScript(env.ForemanRoot), sub, "--hub-root", env.ForemanRoot, "--json"}
	if sub == "list" {
		return argv
	}
	if f.dry {
		argv = append(argv, "--dry-run")
	} else {
		argv = append(argv, "--yes")
	}
	if sub == "start" {
		return append(argv, "--spec="+f.spec)
	}
	return append(argv, "--project="+f.project, "--text="+f.text)
}

func firstRunLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return s
}

// runZnd is znd run: list reads Foreman's quick job module, start and quick act through it. Foreman does the
// real work (spec, flow, gate, authorised line) in its own process; znd starts no shell and no agent.
func runZnd(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 || (args[0] != "list" && args[0] != "start" && args[0] != "quick") {
		fmt.Fprintln(stderr, runUsage)
		return exitUsage
	}
	sub := args[0]
	rest, hash, ok := takeSeen(args[1:])
	if !ok {
		fmt.Fprintln(stderr, seenNeedsValue)
		return exitUsage
	}
	if sub == "list" && hash != "" {
		fmt.Fprintln(stderr, "znd run list is a read command: it takes no --seen")
		return exitUsage
	}
	f, bad := parseRunFlags(rest)
	if bad != "" {
		fmt.Fprintf(stderr, "%s\n%s\n", bad, runUsage)
		return exitUsage
	}
	switch sub {
	case "list":
		if f.dry || f.yes {
			fmt.Fprintln(stderr, "znd run list is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		}
		if !f.jsonOut || f.gotSpec || f.gotProject || f.gotText {
			fmt.Fprintf(stderr, "znd run list needs --json and nothing else\n%s\n", runUsage)
			return exitUsage
		}
	case "start":
		if !f.gotSpec || f.gotProject || f.gotText {
			fmt.Fprintf(stderr, "znd run start needs --spec and nothing else\n%s\n", runUsage)
			return exitUsage
		}
	case "quick":
		if !f.gotProject || !f.gotText || f.gotSpec {
			fmt.Fprintf(stderr, "znd run quick needs --project and --text\n%s\n", runUsage)
			return exitUsage
		}
	}
	if sub != "list" && f.dry == f.yes {
		fmt.Fprintln(stderr, "give exactly one of --dry-run and --yes")
		return exitUsage
	}
	if d.run == nil {
		fmt.Fprintln(stderr, "znd run has nothing to run here")
		return exitFailed
	}
	// The same rules as Foreman, before anything runs (spec scope step 5).
	switch sub {
	case "start":
		if err := checkRunSpec(f.spec); err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error())
			return exitRefused
		}
	case "quick":
		if err := checkRunProject(f.project); err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error())
			return exitRefused
		}
		if err := checkRunText(f.text); err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error())
			return exitRefused
		}
	}
	env := d.run()
	if env.Now == nil {
		env.Now = time.Now
	}
	switch {
	case env.ForemanRoot == "":
		fmt.Fprintln(stderr, "foreman_root is not set in burnmon.json")
		return exitRefused
	case env.PythonErr != nil || env.Python == "":
		fmt.Fprintln(stderr, "python not found; Foreman needs Python 3.8 or later")
		return exitRefused
	case env.HasScript == nil || !env.HasScript(runScript(env.ForemanRoot)):
		fmt.Fprintln(stderr, "Foreman has no quick_job.py yet: land the Foreman pull request first")
		return exitRefused
	case env.Exec == nil:
		fmt.Fprintln(stderr, "znd run has nothing to run here")
		return exitFailed
	}
	argv := runArgv(env, sub, f)
	var code int
	var out, errs string
	var err error
	call := func(ctx context.Context) { code, out, errs, err = env.Exec(ctx, argv) }
	// The plan is what --yes runs, also in a dry run, so both have one hash.
	confirmed := f
	confirmed.dry = false
	p := runActPlan(sub, f, runArgv(env, sub, confirmed))
	if f.yes && d.work == nil {
		if code, handled := startWorker(append([]string{"run"}, args...), stdout, stderr, d); handled {
			return code
		}
	}
	if f.yes {
		var werr error
		res, aerr := runAct(d, sub, p, hash, func(ctx context.Context) act.Result {
			if d.work != nil {
				if werr = d.work.started(act.WorkDir(d.auditTo().Path), "run "+sub, p.Target, act.StateRunning); werr != nil {
					err = werr
					return act.Result{ExitCode: -1, Refused: "the state file cannot be written"}
				}
			}
			call(ctx)
			if err != nil {
				return act.Result{ExitCode: -1, Refused: "Foreman could not be run: " + err.Error()}
			}
			return act.Result{ExitCode: code, Target: runSpecOf(sub, code, out)}
		})
		if errors.Is(aerr, act.ErrResultLine) {
			fmt.Fprintln(stderr, aerr)
		} else if aerr != nil {
			return actExit(stderr, "nothing runs", aerr)
		}
		if err == nil && res.Refused != "" {
			fmt.Fprintln(stderr, "Foreman "+res.Refused)
			return exitFailed
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
		defer cancel()
		call(ctx)
	}
	if err != nil {
		fmt.Fprintln(stderr, "Foreman could not be run: "+err.Error())
		return exitFailed
	}
	if sub == "list" {
		return runFinishList(stdout, stderr, env, code, out, errs)
	}
	switch {
	case code == 0:
		fmt.Fprint(stdout, out)
		if !strings.HasSuffix(out, "\n") {
			fmt.Fprintln(stdout)
		}
		if f.dry {
			showPlan(stderr, p)
		}
		return exitOK
	case code == 1 || code == 4:
		fmt.Fprintln(stderr, firstRunLine(errs))
		return code
	}
	fmt.Fprintf(stderr, "Foreman failed with exit %d: %s\n", code, firstRunLine(errs))
	return exitFailed
}

// runFinishList passes Foreman's list through with the source in plain words and the time of the read.
func runFinishList(stdout, stderr io.Writer, env runEnv, code int, out, errs string) int {
	if code != 0 {
		fmt.Fprintf(stderr, "Foreman failed with exit %d: %s\n", code, firstRunLine(errs))
		return exitFailed
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil || doc == nil {
		fmt.Fprintln(stderr, "Foreman's list is not JSON")
		return exitFailed
	}
	doc["source"] = "Foreman at " + env.ForemanRoot
	doc["read_at"] = env.Now().UTC().Format(time.RFC3339)
	b, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// cutTarget keeps a target of the log short.
func cutTarget(s string) string {
	if r := []rune(s); len(r) > 300 {
		return string(r[:300])
	}
	return s
}

// runSpecOf is the spec file that a quick job made, "" when it is not known.
func runSpecOf(sub string, code int, out string) string {
	var res struct {
		Spec string `json:"spec"`
	}
	if sub != "quick" || code != 0 || json.Unmarshal([]byte(out), &res) != nil {
		return ""
	}
	return cutTarget(res.Spec)
}

// runActPlan is the plan of a start or a quick. The log holds the control, the
// spec path or project and the text length, never the text.
func runActPlan(sub string, f runFlags, argv []string) act.Plan {
	target, command := f.spec, "znd run start --yes"
	if sub == "quick" {
		target, command = f.project, fmt.Sprintf("znd run quick --yes, text length %d", utf8.RuneCountInString(f.text))
	}
	return act.Plan{Control: "run." + sub, Target: cutTarget(target), Command: command, Argv: [][]string{argv}}
}

// runAct runs a confirmed start or quick through internal\act.
func runAct(d deps, sub string, p act.Plan, seen string, run func(context.Context) act.Result) (act.Result, error) {
	timeout := runTimeout
	if d.work != nil {
		timeout = workerTimeout
	}
	return act.Do(d.logTo(d.auditTo()), act.Action{Name: "run " + sub, Plan: p, Yes: true, Seen: seen, Timeout: timeout, Run: run})
}

// execCapture runs argv with no shell and returns the exit code and up to 1 MiB of each stream.
func execCapture(ctx context.Context, argv []string) (int, string, string, error) {
	if len(argv) == 0 || !filepath.IsAbs(argv[0]) {
		return -1, "", "", errors.New("the command must be an absolute path")
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.WaitDelay = 2 * time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &capBuf{b: &out}, &capBuf{b: &errb}
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0, out.String(), errb.String(), nil
	case errors.As(err, &ee):
		return ee.ExitCode(), out.String(), errb.String(), nil
	}
	return -1, out.String(), errb.String(), err
}

type capBuf struct{ b *bytes.Buffer }

func (c *capBuf) Write(p []byte) (int, error) {
	if room := runMaxCapture - c.b.Len(); room > 0 {
		if len(p) < room {
			room = len(p)
		}
		c.b.Write(p[:room])
	}
	return len(p), nil
}

// realRunEnv is the environment of the real laptop: foreman_root from burnmon.json, Python as the controls find it.
func realRunEnv(exeDir, dataDir string) runEnv {
	py, perr := controls.ResolvePython(exec.LookPath, runtime.GOOS)
	return runEnv{
		ForemanRoot: controlsenv.LoadBurnmonConfig(exeDir, dataDir).ForemanRoot,
		Python:      py,
		PythonErr:   perr,
		HasScript:   func(p string) bool { fi, err := os.Stat(p); return err == nil && fi.Mode().IsRegular() },
		Exec:        execCapture,
		Now:         time.Now,
	}
}
