// znd is one program for Windows and Mac that answers a Foreman spec gate,
// later runs git recipes, updates mods and writes audit lines. It makes no
// network call and starts no shell, with one exception: `znd browser` talks to
// 127.0.0.1 only (the headless Chrome it starts), and `znd browser mcp` can
// fetch the fixed npm package chrome-devtools-mcp once. Every acting command
// prints what it would do with --dry-run and acts only with --yes.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"burnmon/internal/act"
	"burnmon/internal/controls"
	"burnmon/internal/controlsenv"
	"burnmon/internal/files"
	"burnmon/internal/livecmd"
	"burnmon/internal/rules"
	"burnmon/internal/settings"
	"burnmon/internal/skills"
	"burnmon/internal/snapshot"
	"burnmon/internal/store"
	"burnmon/internal/waitscmd"
)

// Exit codes. 3 and 4 are the gate exit codes of Foreman's own script.
const (
	exitOK      = 0
	exitFailed  = 1
	exitUsage   = 2
	exitChanged = 3
	exitVerdict = 4
	exitRefused = 5
)

// deps is what the commands need from the machine, so tests inject fakes.
type deps struct {
	zndConfig func() (controlsenv.ZndConfig, error)
	env       func(z controlsenv.ZndConfig) controls.Env
	wait      func(time.Duration)
	git       func() gitEnv
	audit     func() auditEnv
	now       func() time.Time // clock of the read command waits; nil means time.Now
	settings  func() settingsEnv
	// live is the environment of the read command live; nil means the real
	// store, the real session trails and the clock d.now.
	live func(warn io.Writer) livecmd.Env
	// rules is where the read command rules looks; nil means there is nothing to read.
	rules func() rules.Env
	// gitList is the environment of the read command git list; nil means the folders of settings.
	gitList func() settings.GitListEnv
	// skills is where the read command skills looks; nil means there is nothing to read.
	skills func() skills.Env
	// machine is where the read command machine looks; nil means there is nothing to read.
	machine func() machineEnv
	// files is where the read command files looks; nil means there is nothing to read.
	files func() files.Env
	// review is where the read command review looks; nil means there is nothing to read.
	review func() reviewEnv
	// hub is where the read command hub looks; nil means there is nothing to read.
	hub func() hubEnv
	// meter is where znd meter looks; nil means there is nothing to read or change.
	meter func() meterEnv
	// run is where znd run looks for Foreman; nil means there is nothing to run.
	run func() runEnv
	// browser is znd browser; nil means there is nothing to run.
	browser func() browserSvc
	// stdin is what znd meter write reads; nil means an empty input.
	stdin io.Reader
	// caller says who started this command; nil means it is not known.
	caller func() string
	// console says that standard input is a console; nil means it is not.
	console func() bool
	// verdicts holds Wilco's ship verdicts; nil means there is none.
	verdicts act.Verdicts
	// spawn makes the command of a worker (znd act worker); nil means that a
	// land and a run happen in this process.
	spawn func() *exec.Cmd
	// jobForbids says that a worker would end with this process.
	jobForbids func() bool
	// fromZnd says that this program was started by znd itself, which a worker
	// asks before it takes a job; nil means it was not.
	fromZnd func() bool
	// work is set in a worker.
	work *workerRun
}

func realDeps() deps {
	dataDir := store.DataDirFrom(os.Getenv("LOCALAPPDATA"), os.UserConfigDir)
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	// Only Windows can check that a worker was started by znd, so only there
	// is one; elsewhere the command runs in this process.
	var spawn func() *exec.Cmd
	if exe, err := os.Executable(); err == nil && runtime.GOOS == "windows" {
		spawn = func() *exec.Cmd { return exec.Command(exe, "act", "worker") }
	}
	return deps{
		spawn:      spawn,
		jobForbids: act.JobForbidsLeaving,
		fromZnd:    startedByZnd,
		wait:       time.Sleep,
		caller:  act.Caller,
		console: stdinIsConsole,
		audit: func() auditEnv {
			storePath, _ := store.DefaultPath()
			return auditEnv{Path: controls.AuditPath(storePath), Now: time.Now}
		},
		git: func() gitEnv {
			storePath, _ := store.DefaultPath()
			git, _ := exec.LookPath("git")
			if abs, err := filepath.Abs(git); err == nil && git != "" {
				git = abs
			}
			python, _ := controls.ResolvePython(exec.LookPath, runtime.GOOS)
			return gitEnv{Git: git, Python: python, Engine: controlsenv.LoadBurnmonConfig(exeDir, dataDir).GroundworkEngine,
				AuditPath: controls.AuditPath(storePath), Runner: controls.ExecRunner{}, Now: time.Now, Probe: probeOutput}
		},
		settings: func() settingsEnv {
			// The catalog sits in the Herdr app home, the place the next-move mod reads it.
			home, _ := os.UserHomeDir()
			return settingsEnv{ExeDir: exeDir, DataDir: dataDir, CatalogPath: filepath.Join(home, ".config", "herdr-app", "catalog.json")}
		},
		rules: func() rules.Env {
			home, _ := os.UserHomeDir()
			cwd, _ := os.Getwd()
			return rules.Env{ExeDir: exeDir, DataDir: dataDir, ClaudeDir: filepath.Join(home, ".claude"),
				LogPaths: []string{filepath.Join(cwd, ".groundwork", "agent-log.ndjson")}, Now: time.Now}
		},
		skills:    func() skills.Env { return realSkillsEnv(exeDir, dataDir) },
		machine:   func() machineEnv { return realMachineEnv(exeDir, dataDir) },
		files:     func() files.Env { return realFilesEnv(exeDir, dataDir) },
		review:    func() reviewEnv { return realReviewEnv(exeDir, dataDir) },
		hub:       func() hubEnv { return realHubEnv(exeDir, dataDir) },
		meter:     func() meterEnv { return realMeterEnv(exeDir, dataDir) },
		run:       func() runEnv { return realRunEnv(exeDir, dataDir) },
		browser:   realBrowser,
		stdin:     os.Stdin,
		zndConfig: func() (controlsenv.ZndConfig, error) { return controlsenv.LoadZndConfig(exeDir, dataDir) },
		env: func(z controlsenv.ZndConfig) controls.Env {
			snapPath, _ := snapshot.DefaultPath()
			storePath, _ := store.DefaultPath()
			e := controlsenv.NewDecisionEnv(controlsenv.LoadBurnmonConfig(exeDir, dataDir), dataDir, snapPath, controls.AuditPath(storePath), exec.LookPath)
			e.GateWithoutSnapshot = z.GateWithoutSnapshot
			return e
		},
	}
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, realDeps())) }

const usage = "usage: znd answer <gate-wait-id> approve|send-back (--dry-run | --yes --seen <hash>)\n" +
	"       znd git save|share|land|tag|sync --cwd <repo> [recipe flags] (--dry-run | --yes [--seen <hash>]; land and tag need it)\n" +
	"       an acting command takes --seen <hash>, the hash of its dry run, and refuses a changed plan\n" +
	"       git land and run start|quick answer at once with a number; a worker does the work\n" +
	"       znd act status <number> --json   (read command)\n" +
	"       znd update-mods --from <folder> --to <mod folder> (--dry-run | --yes)\n" +
	"       znd audit --control <name> --target <text> --exit <code>\n" +
	"       znd waits [--json] [-foreman <dir>] [-config <file>] [-snapshot <file>]   (read command)\n" +
	"       znd live [--json] [-config <file>]   (read command)\n" +
	"       znd git list --json [--refresh] [--root <path>]   (read command)\n" +
	"       znd settings show --json   (read command)\n" +
	"       znd settings set <key> <value> (--dry-run | --yes)\n" +
	"       znd skin --json   (read command)\n" +
	"       znd rules --json   (read command)\n" +
	"       znd rules disable|enable <id> (--dry-run | --yes)\n" +
	"       znd skills --json   (read command)\n" +
	"       znd machine --json [--full]   (read command)\n" +
	"       znd files outputs --json [--since <hours>] [--limit <n>]   (read command)\n" +
	"       znd files list --json --root <folder> [--dir <folder>]   (read command)\n" +
	"       znd files peek --json --root <folder> --path <file> [--lines <n>]   (read command)\n" +
	"       znd review show --json --cwd <repo> --pr <n|current>   (read command)\n" +
	"       znd review diff --json --cwd <repo> --pr <n|current> --file <path> [--lines <n>]   (read command)\n" +
	"       znd review list --json --cwd <repo>   (read command)\n" +
	"       znd hub show --json --root <folder> [--root <folder> ...]   (read command)\n" +
	"       znd hub deadlines --json --root <folder>   (read command)\n" +
	"       znd plan show --json --root <folder> [--root <folder> ...] [--weeks 2|4]   (read command)\n" +
	"       znd run list --json   (read command)\n" +
		"       znd run start --spec <path> (--dry-run | --yes)\n" +
		"       znd run quick --project <name> --text \"<one line>\" (--dry-run | --yes)\n" +
		"       znd meter write   (status line command: reads JSON on standard input, always exits 0)\n" +
	"       znd browser status --json   (read command)\n" +
	"       znd browser start|stop (--dry-run | --yes)\n" +
	"       znd browser mcp   (the line a Claude Code session starts)\n" +
	"       znd meter install [--claude-settings <file>] (--dry-run | --yes)\n" +
	"       znd meter uninstall [--claude-settings <file>] (--dry-run | --yes)"

func run(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "act":
		return runActCmd(args[1:], stdout, stderr, d)
	case "answer":
		return runAnswer(args[1:], stdout, stderr, d)
	case "git":
		if len(args) > 1 && args[1] == "list" {
			return runGitList(args[2:], stdout, stderr, d)
		}
		return runGit(args[1:], stdout, stderr, d)
	case "update-mods":
		return runUpdateMods(args[1:], stdout, stderr, d)
	case "audit":
		return runAudit(args[1:], stdout, stderr, d)
	case "waits":
		return runWaits(args[1:], stdout, stderr, d)
	case "live":
		return runLive(args[1:], stdout, stderr, d)
	case "settings":
		return runSettings(args[1:], stdout, stderr, d)
	case "skin":
		return runSkin(args[1:], stdout, stderr, d)
	case "rules":
		return runRules(args[1:], stdout, stderr, d)
	case "skills":
		return runSkills(args[1:], stdout, stderr, d)
	case "machine":
		return runMachine(args[1:], stdout, stderr, d)
	case "files":
		return runFiles(args[1:], stdout, stderr, d)
	case "review":
		return runReview(args[1:], stdout, stderr, d)
	case "hub":
		return runHub(args[1:], stdout, stderr, d)
	case "plan":
		return runPlan(args[1:], stdout, stderr, d)
	case "meter":
		return runMeter(args[1:], stdout, stderr, d)
	case "run":
		return runZnd(args[1:], stdout, stderr, d)
	case "browser":
		return runBrowser(args[1:], stdout, stderr, d)
	case "--version":
		fmt.Fprintln(stdout, versionLine())
		return exitOK
	}
	fmt.Fprintf(stderr, "unknown command %q\n%s\n", args[0], usage)
	return exitUsage
}

// splitFlags separates the two mode flags from the positional words.
func splitFlags(args []string) (pos []string, dry, yes bool, bad string) {
	for _, a := range args {
		switch a {
		case "--dry-run":
			dry = true
		case "--yes":
			yes = true
		default:
			if len(a) > 1 && a[0] == '-' {
				bad = a
			}
			pos = append(pos, a)
		}
	}
	return
}

// runWaits is the read command: what waits on the person, as text or --json.
// It takes neither --dry-run nor --yes (exit 2), changes nothing and writes no
// audit line. The body is shared with the alias "burnmon-cli waits".
func runWaits(args []string, stdout, stderr io.Writer, d deps) int {
	for _, a := range args {
		if a == "--dry-run" || a == "--yes" {
			fmt.Fprintln(stderr, "znd waits is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		}
	}
	return waitscmd.Run(stdout, args, waitscmd.Env{Now: d.now, Warn: stderr})
}

// runLive is the read command live: one Collect pass, then the live document
// with the file's burn fields as JSON. It takes neither --dry-run nor --yes
// (exit 2) and writes no audit line. The body is shared with the alias
// "burnmon-cli live". The Collect pass updates the BurnMon store, as the alias
// always did.
func runLive(args []string, stdout, stderr io.Writer, d deps) int {
	for _, a := range args {
		if a == "--dry-run" || a == "--yes" {
			fmt.Fprintln(stderr, "znd live is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		}
	}
	env := livecmd.Env{Now: d.now, Warn: stderr, Machine: livecmd.RealMachine}
	if d.live != nil {
		env = d.live(stderr)
	}
	// The meter folder is where "znd meter write" keeps the status line figures.
	if env.MeterDir == "" && d.meter != nil {
		env.MeterDir = d.meter().Dir
	}
	return livecmd.Run(stdout, args, env)
}
