package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"burnmon/internal/act"
	"burnmon/internal/controls"
	"burnmon/internal/recipes"
)

const gitUsage = "usage: znd git save|share|land|tag|sync --cwd <repo> [recipe flags] (--dry-run | --yes [--seen <hash>])"

// gitStepTimeout bounds one recipe line. Land waits on a pull request merge.
const gitStepTimeout = 10 * time.Minute

// gitEnv is what the git command needs from the machine.
type gitEnv struct {
	Git, Python, Engine string
	AuditPath           string
	Runner              controls.Runner
	Now                 func() time.Time
	// Probe runs one argument list and returns all it printed; nil means a
	// worker cannot ask the engine what a land waits on.
	Probe func(ctx context.Context, argv []string, dir string) string
}

func probeOutput(ctx context.Context, argv []string, _ string) string {
	_, out, errs, _ := execCapture(ctx, argv)
	return out + errs
}

// recipeFlag returns where a flag's value goes, or nil for an unknown flag.
func recipeFlag(r *recipes.Request, name string) *string {
	switch name {
	case "--cwd":
		return &r.Cwd
	case "--message":
		return &r.Message
	case "--body":
		return &r.Body
	case "--co-author":
		return &r.CoAuthor
	case "--tag":
		return &r.Tag
	case "--subject":
		return &r.Subject
	case "--expect":
		return &r.Expect
	case "--runs-in":
		return &r.RunsIn
	case "--needs":
		return &r.Needs
	}
	return nil
}

// runGit runs one snip.py recipe. --dry-run prints the block, the lines that
// --yes runs and the hash of the plan.
// --yes prints the block, writes the start audit line, runs the argv lines in
// order without a shell and stops at the first one that fails. If the start
// line cannot be written, nothing runs. land and tag need --seen, and from an
// agent or a script also Wilco's ship verdict for the commit.
func runGit(args []string, stdout, stderr io.Writer, d deps) int {
	all := append([]string{"git"}, args...)
	args, seen, ok := takeSeen(args)
	if !ok {
		fmt.Fprintln(stderr, seenNeedsValue)
		return exitUsage
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, gitUsage)
		return exitUsage
	}
	req := recipes.Request{Recipe: args[0]}
	var dry, yes bool
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; a {
		case "--dry-run":
			dry = true
		case "--yes":
			yes = true
		case "--files":
			for i+1 < len(rest) && !strings.HasPrefix(rest[i+1], "--") {
				i++
				req.Files = append(req.Files, rest[i])
			}
		default:
			dst := recipeFlag(&req, a)
			if dst == nil || i+1 >= len(rest) {
				fmt.Fprintf(stderr, "unknown flag or missing value: %s\n%s\n", a, gitUsage)
				return exitUsage
			}
			i++
			*dst = rest[i]
		}
	}
	if dry == yes {
		fmt.Fprintln(stderr, "give exactly one of --dry-run and --yes")
		return exitUsage
	}
	env := d.git()
	req.Engine = env.Engine
	plan, err := recipes.Build(req, recipes.Tools{Git: env.Git, Python: env.Python, DirExists: dirExists})
	if err != nil {
		fmt.Fprintln(stderr, "refused: "+err.Error())
		return exitUsage
	}
	if req.Recipe == "save" {
		if f := removedFolder(env.Git, plan.Dir, req.Files); f != "" {
			fmt.Fprintln(stderr, "refused: --files names a folder: "+f+": list each file")
			return exitUsage
		}
	}
	shown := make([]string, len(plan.Argv))
	for i, a := range plan.Argv {
		shown[i] = strings.Join(a, " ")
	}
	p := act.Plan{Control: "git_" + req.Recipe, Target: plan.Dir, Command: strings.Join(shown, " ; "), Argv: plan.Argv}
	// A land and a tag rest on a commit, which the argument lists do not show.
	commit := ""
	if req.Recipe == "land" || req.Recipe == "tag" {
		branch, head, err := act.Head(plan.Dir)
		if err != nil {
			fmt.Fprintln(stderr, "refused: cannot read the commit of "+plan.Dir+": "+err.Error())
			return exitRefused
		}
		commit, p.Facts = head, []string{branch, head}
	}
	fmt.Fprint(stdout, plan.Block)
	if dry {
		// The block copies snip.py; --yes runs the resolved paths below, so show them.
		for i, a := range plan.Argv {
			fmt.Fprintf(stdout, "# runs %d of %d: %s\n", i+1, len(plan.Argv), showArgs(a))
		}
		fmt.Fprintln(stdout, "# plan "+p.Hash())
		return exitOK
	}

	land := req.Recipe == "land"
	timeout := gitStepTimeout
	if land && d.work == nil {
		// The worker prints nothing to the panel, so the block above is all.
		if code, handled := startWorker(all, stdout, stderr, d); handled {
			return code
		}
	}
	if land && env.AuditPath != "" {
		release, free, lerr := act.LockLand(act.WorkDir(env.AuditPath), plan.Dir)
		if lerr != nil {
			fmt.Fprintln(stderr, "refused: the lock of this repo cannot be taken: "+lerr.Error())
			return exitRefused
		}
		if !free {
			fmt.Fprintln(stderr, "refused: a land is already running for this repo")
			return exitRefused
		}
		defer release()
	}
	if d.work != nil {
		timeout = workerTimeout
	}

	res, err := act.Do(d.logTo(auditEnv{Path: env.AuditPath, Now: env.Now}), act.Action{Name: "git " + req.Recipe, Plan: p, Yes: true,
		Seen: seen, Commit: commit,
		Run: func(context.Context) act.Result {
			if d.work != nil {
				if land {
					if terr := act.TieChildren(); terr != nil {
						fmt.Fprintln(stderr, "the engine cannot be tied to the worker: "+terr.Error())
						return act.Result{ExitCode: -1, Refused: "the engine cannot be tied to the worker"}
					}
				}
				// "waiting for checks" until the engine has said what comes.
				if werr := d.work.started(act.WorkDir(env.AuditPath), "git land", plan.Dir, act.StateChecks); werr != nil {
					fmt.Fprintln(stderr, "the state file cannot be written: "+werr.Error())
					return act.Result{ExitCode: -1, Refused: "the state file cannot be written"}
				}
				d.work.set(landState(env, plan.Argv[0], plan.Dir))
			}
			for i, argv := range plan.Argv {
				fmt.Fprintf(stdout, "step %d of %d: %s\n", i+1, len(plan.Argv), showArgs(argv))
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				exit, first, rerr := env.Runner.Run(ctx, argv, plan.Dir)
				cancel()
				if rerr != nil || exit != 0 {
					r := act.Result{ExitCode: exit, Refused: fmt.Sprintf("step %d failed with exit %d: %s", i+1, exit, first)}
					if rerr != nil {
						r.Refused = fmt.Sprintf("step %d did not run: %v", i+1, rerr)
					}
					fmt.Fprintln(stderr, r.Refused)
					return r
				}
			}
			return act.Result{}
		}})
	if err != nil {
		return actExit(stderr, "nothing runs", err)
	}
	if res.Refused != "" {
		return exitFailed
	}
	return exitOK
}

// removedFolder returns the first name that is gone from disk and stood for a
// folder: git would save every file below it. A file that exists is checked by
// recipes.Build. Where git cannot say, the save lines themselves fail or not.
func removedFolder(git, dir string, files []string) string {
	if dir == "" {
		return ""
	}
	for _, f := range files {
		if _, err := os.Lstat(filepath.Join(dir, f)); err == nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), gitStepTimeout)
		exit, out, _, err := execCapture(ctx, []string{git, "-C", dir, "--literal-pathspecs", "ls-files", "-z", "--with-tree=HEAD", "--", f})
		cancel()
		if err != nil || exit != 0 {
			continue
		}
		for _, held := range strings.Split(out, "\x00") {
			if held != "" && held != path.Clean(filepath.ToSlash(f)) {
				return f
			}
		}
	}
	return ""
}

// showArgs joins argv for the printed run and step lines. An argument that
// holds a space or is empty gets quotes, so a reader sees where each one ends.
// The audit command field is not built from this.
func showArgs(argv []string) string {
	out := make([]string, len(argv))
	for i, a := range argv {
		if a == "" || strings.Contains(a, " ") {
			a = `"` + a + `"`
		}
		out[i] = a
	}
	return strings.Join(out, " ")
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
