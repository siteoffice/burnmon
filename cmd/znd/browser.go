package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"burnmon/internal/browser"
	"burnmon/internal/controls"
)

const browserUsage = "usage: znd browser status --json   (read command)\n" +
	"       znd browser start (--dry-run | --yes)\n" +
	"       znd browser stop (--dry-run | --yes)\n" +
	"       znd browser mcp   (the line a Claude Code session starts)"

// browserSvc is what znd browser needs from internal\browser, so tests inject a fake.
type browserSvc interface {
	Status() browser.Status
	Describe(op string) (string, error)
	Start() (browser.Status, error)
	Stop() error
	Serve() error
	MCP(in io.Reader, out, errw io.Writer) (int, error)
}

func realBrowser() browserSvc {
	return browser.Manager{E: browser.RealEnv(browser.DefaultHome(), false)}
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
	case "status", "start", "stop", "serve", "mcp":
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
	browserAuditAct(stderr, d, sub, code, refused)
	return code
}

func browserExit(err error) int {
	var ref *browser.RefusedError
	if errors.As(err, &ref) {
		return exitRefused
	}
	return exitFailed
}

// browserAuditAct writes the one audit line of a confirmed act: the control and the exit code. Nothing else.
func browserAuditAct(stderr io.Writer, d deps, sub string, code int, refused string) {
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
	line := controls.AuditLine{Time: env.Now().UTC().Format("2006-01-02T15:04:05Z"), Control: "browser." + sub,
		Command: "znd browser " + sub + " --yes", ExitCode: code, Refused: refused}
	if err := controls.WriteAudit(af, line); err != nil {
		fmt.Fprintln(stderr, "the audit line cannot be written: "+err.Error())
	}
}
