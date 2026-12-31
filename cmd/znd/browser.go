package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"burnmon/internal/act"
	"burnmon/internal/browser"
	"burnmon/internal/controls"
	"burnmon/internal/store"
)

const browserUsage = "usage: znd browser status --json   (read command)\n" +
	"       znd browser start (--dry-run | --yes)\n" +
	"       znd browser stop (--dry-run | --yes)\n" +
	"       znd browser preview --folder <worktree> [--config <name> | --url <address>] (--dry-run | --yes --seen <hash>)\n" +
	"       znd browser preview-stop --folder <worktree> (--dry-run | --yes)\n" +
	"       znd browser mcp   (the line a Claude Code session starts)"

// browserSvc is what znd browser needs from internal\browser, so tests inject a fake.
type browserSvc interface {
	Status() browser.Status
	Describe(op string) (string, error)
	Start() (browser.Status, error)
	Stop() error
	PreviewPlan(req browser.PreviewRequest) (browser.PreviewPlan, error)
	Preview(req browser.PreviewRequest, seen string) (browser.Status, error)
	PreviewStop(folder string) error
	Serve() error
	MCP(in io.Reader, out, errw io.Writer) (int, error)
}

func realBrowser() browserSvc {
	e := browser.RealEnv(browser.DefaultHome(), false)
	storePath, _ := store.DefaultPath()
	e.Audit = supervisorAudit(auditEnv{Path: controls.AuditPath(storePath), Now: time.Now}, act.Caller)
	return browser.Manager{E: e}
}

// supervisorAudit writes the start line of the supervisor. Every start passes there, also one that a request file
// asks for without a znd command.
func supervisorAudit(env auditEnv, caller func() string) func(browser.AuditRecord) error {
	return func(r browser.AuditRecord) error {
		af, err := controls.OpenAudit(env.Path)
		if err != nil {
			return err
		}
		defer af.Close()
		line := controls.AuditLine{Time: env.Now().UTC().Format(time.RFC3339), Control: r.Control, Target: r.Target,
			Command: r.Command, Via: r.Via, Phase: r.Phase, Caller: caller()}
		if line.Phase == "start" {
			line.ExitCode = -1
		}
		return controls.WriteAudit(af, line)
	}
}

// runBrowser is znd browser. The logic lives in internal\browser; this only parses, refuses, audits and prints.
// "serve" is the hidden supervisor that "start" launches; it is not in the usage text.
func runBrowser(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, browserUsage)
		return exitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "status", "start", "stop", "serve", "mcp", "preview", "preview-stop":
	default:
		fmt.Fprintf(stderr, "unknown browser command %q\n%s\n", sub, browserUsage)
		return exitUsage
	}
	if d.browser == nil {
		fmt.Fprintln(stderr, "znd browser has nothing to run here")
		return exitFailed
	}
	switch sub {
	case "status":
		for _, a := range rest {
			if a == "--dry-run" || a == "--yes" {
				fmt.Fprintln(stderr, "znd browser status is a read command: it takes no --dry-run and no --yes")
				return exitUsage
			}
		}
		if len(rest) != 1 || (rest[0] != "--json" && rest[0] != "-json") {
			fmt.Fprintf(stderr, "znd browser status needs --json and nothing else\n%s\n", browserUsage)
			return exitUsage
		}
		b, err := json.Marshal(d.browser().Status())
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitFailed
		}
		fmt.Fprintln(stdout, string(b))
		return exitOK
	case "serve", "mcp":
		if len(rest) != 0 {
			fmt.Fprintf(stderr, "znd browser %s takes no arguments\n", sub)
			return exitUsage
		}
		if sub == "serve" {
			if err := d.browser().Serve(); err != nil {
				fmt.Fprintln(stderr, err)
				return exitFailed
			}
			return exitOK
		}
		var in io.Reader = strings.NewReader("")
		if d.stdin != nil {
			in = d.stdin
		}
		code, err := d.browser().MCP(in, stdout, stderr)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return browserExit(err)
		}
		return code
	}
	if sub == "preview" || sub == "preview-stop" {
		return runPreview(sub, rest, stdout, stderr, d)
	}
	// start and stop: exactly one of --dry-run and --yes, and --seen with --yes.
	rest, hash, ok := takeSeen(rest)
	if !ok {
		fmt.Fprintln(stderr, seenNeedsValue)
		return exitUsage
	}
	var dry, yes bool
	for _, a := range rest {
		switch a {
		case "--dry-run":
			dry = true
		case "--yes":
			yes = true
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, browserUsage)
			return exitUsage
		}
	}
	if dry == yes {
		fmt.Fprintln(stderr, "give exactly one of --dry-run and --yes")
		return exitUsage
	}
	svc := d.browser()
	if dry {
		text, err := svc.Describe(sub)
		if err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error())
			return browserExit(err)
		}
		fmt.Fprintln(stdout, text)
		showPlan(stderr, browserPlan(sub, "", nil))
		return exitOK
	}
	return browserAct(stderr, d, browserPlan(sub, "", nil), sub, hash, func() error {
		if sub == "stop" {
			if err := svc.Stop(); err != nil {
				return err
			}
			fmt.Fprintln(stdout, "the browser is off")
			return nil
		}
		st, err := svc.Start()
		if err == nil {
			b, _ := json.Marshal(st)
			fmt.Fprintln(stdout, string(b))
		}
		return err
	})
}

// runPreview is "preview" and "preview-stop": --folder, one of --dry-run and --yes, and for preview --yes also
// --seen, the hash the dry run printed. A changed launch.json gives exit 3 and starts nothing.
func runPreview(sub string, rest []string, stdout, stderr io.Writer, d deps) int {
	var dry, yes bool
	var folder, config, url, seen, hash string
	if sub == "preview-stop" {
		var ok bool
		if rest, hash, ok = takeSeen(rest); !ok {
			fmt.Fprintln(stderr, seenNeedsValue)
			return exitUsage
		}
	}
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		val := func(into *string) bool {
			if i+1 >= len(rest) || strings.HasPrefix(rest[i+1], "--") {
				fmt.Fprintf(stderr, "%s needs a value\n", a)
				return false
			}
			i++
			*into = rest[i]
			return true
		}
		ok := true
		switch {
		case a == "--dry-run":
			dry = true
		case a == "--yes":
			yes = true
		case a == "--folder":
			ok = val(&folder)
		case a == "--config" && sub == "preview":
			ok = val(&config)
		case a == "--url" && sub == "preview":
			ok = val(&url)
		case a == "--seen" && sub == "preview":
			ok = val(&seen)
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, browserUsage)
			return exitUsage
		}
		if !ok {
			return exitUsage
		}
	}
	switch {
	case dry == yes:
		fmt.Fprintln(stderr, "give exactly one of --dry-run and --yes")
	case folder == "":
		fmt.Fprintf(stderr, "znd browser %s needs --folder <worktree>\n", sub)
	case config != "" && url != "":
		fmt.Fprintln(stderr, "give --config or --url, not both")
	case sub == "preview" && yes && seen == "":
		fmt.Fprintln(stderr, "--yes needs --seen <hash>: the hash of the dry run you looked at")
	case sub == "preview" && dry && seen != "":
		fmt.Fprintln(stderr, "--seen belongs to --yes")
	default:
		goto parsed
	}
	return exitUsage
parsed:
	svc := d.browser()
	req := browser.PreviewRequest{Folder: folder, Config: config, URL: url}
	if dry {
		if sub == "preview-stop" {
			fmt.Fprintf(stdout, "would end the dev server and close the page of %s\n", folder)
			showPlan(stderr, browserPlan(sub, folder, []string{folder, "", "", ""}))
			return exitOK
		}
		plan, err := svc.PreviewPlan(req)
		if err != nil {
			fmt.Fprintln(stderr, "refused: "+err.Error())
			return browserExit(err)
		}
		b, err := json.Marshal(plan)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitFailed
		}
		fmt.Fprintln(stdout, string(b))
		return exitOK
	}
	// The seen hash of a preview is checked by internal\browser, against the launch file it reads.
	return browserAct(stderr, d, browserPlan(sub, folder, []string{folder, config, url, seen}), sub, hash, func() error {
		if sub == "preview-stop" {
			if err := svc.PreviewStop(folder); err != nil {
				return err
			}
			fmt.Fprintln(stdout, "the preview is off")
			return nil
		}
		st, err := svc.Preview(req, seen)
		if err == nil {
			b, _ := json.Marshal(st)
			fmt.Fprintln(stdout, string(b))
		}
		return err
	})
}

func browserExit(err error) int {
	var ref *browser.RefusedError
	var ch *browser.ChangedError
	switch {
	case errors.As(err, &ref):
		return exitRefused
	case errors.As(err, &ch):
		return exitChanged
	}
	return exitFailed
}

// browserPlan is the plan of one acting browser command.
func browserPlan(sub, target string, args []string) act.Plan {
	return act.Plan{Control: "browser." + sub, Target: target, Command: "znd browser " + sub + " --yes", Argv: [][]string{args}}
}

// browserAct runs one confirmed act through internal\act. The log holds the
// control, the worktree for a preview and the exit code.
func browserAct(stderr io.Writer, d deps, p act.Plan, sub, seen string, do func() error) int {
	code := exitOK
	_, err := act.Do(d.logTo(d.auditTo()), act.Action{Name: "browser " + sub, Plan: p, Yes: true, Seen: seen,
		Run: func(context.Context) act.Result {
			err := do()
			if err == nil {
				return act.Result{}
			}
			code = browserExit(err)
			fmt.Fprintln(stderr, err)
			r := act.Result{ExitCode: code}
			if code == exitRefused {
				r.Refused = err.Error()
			}
			return r
		}})
	if err != nil {
		return actExit(stderr, "nothing runs", err)
	}
	return code
}
