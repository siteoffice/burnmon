package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	e.Audit = supervisorAudit(auditEnv{Path: controls.AuditPath(storePath), Now: time.Now})
	return browser.Manager{E: e}
}

// supervisorAudit writes the start line of the supervisor. Every start passes there, also one that a request file
// asks for without a znd command.
func supervisorAudit(env auditEnv) func(browser.AuditRecord) error {
	return func(r browser.AuditRecord) error {
		if err := os.MkdirAll(filepath.Dir(env.Path), 0o755); err != nil {
			return err
		}
		af, err := controls.OpenAudit(env.Path)
		if err != nil {
			return err
		}
		defer af.Close()
		return controls.WriteAudit(af, controls.AuditLine{Time: env.Now().UTC().Format(time.RFC3339), Control: r.Control, Target: r.Target,
			Command: r.Command, Via: r.Via, Phase: r.Phase})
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
	// start and stop: exactly one of --dry-run and --yes, nothing else.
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
		return exitOK
	}
	var err error
	if sub == "start" {
		var st browser.Status
		st, err = svc.Start()
		if err == nil {
			b, _ := json.Marshal(st)
			fmt.Fprintln(stdout, string(b))
		}
	} else {
		err = svc.Stop()
		if err == nil {
			fmt.Fprintln(stdout, "the browser is off")
		}
	}
	code := exitOK
	refused := ""
	if err != nil {
		code = browserExit(err)
		fmt.Fprintln(stderr, err)
		if code == exitRefused {
			refused = err.Error()
		}
	}
	browserAuditAct(stderr, d, sub, "", code, refused)
	return code
}

// runPreview is "preview" and "preview-stop": --folder, one of --dry-run and --yes, and for preview --yes also
// --seen, the hash the dry run printed. A changed launch.json gives exit 3 and starts nothing.
func runPreview(sub string, rest []string, stdout, stderr io.Writer, d deps) int {
	var dry, yes bool
	var folder, config, url, seen string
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
	var err error
	if sub == "preview" {
		var st browser.Status
		if st, err = svc.Preview(req, seen); err == nil {
			b, _ := json.Marshal(st)
			fmt.Fprintln(stdout, string(b))
		}
	} else if err = svc.PreviewStop(folder); err == nil {
		fmt.Fprintln(stdout, "the preview is off")
	}
	code, refused := exitOK, ""
	if err != nil {
		code = browserExit(err)
		fmt.Fprintln(stderr, err)
		if code == exitRefused {
			refused = err.Error()
		}
	}
	browserAuditAct(stderr, d, sub, folder, code, refused)
	return code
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

// browserAuditAct writes the one audit line of a confirmed act: the control, the worktree for a preview and the exit
// code. Nothing else.
func browserAuditAct(stderr io.Writer, d deps, sub, target string, code int, refused string) {
	if d.audit == nil {
		return
	}
	env := d.audit()
	af, err := controls.OpenAudit(env.Path)
	if err != nil {
		fmt.Fprintln(stderr, "the audit line cannot be written: "+err.Error())
		return
	}
	defer af.Close()
	line := controls.AuditLine{Time: env.Now().UTC().Format("2006-01-02T15:04:05Z"), Control: "browser." + sub, Target: target,
		Command: "znd browser " + sub + " --yes", ExitCode: code, Refused: refused}
	if err := controls.WriteAudit(af, line); err != nil {
		fmt.Fprintln(stderr, "the audit line cannot be written: "+err.Error())
	}
}
