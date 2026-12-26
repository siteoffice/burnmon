package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/fsutil"
	"burnmon/internal/settings"
)

// settingsEnv is where znd settings looks: the folder of the exe, the BurnMon
// data folder and the Herdr app home catalog.json (read only, for "active").
type settingsEnv struct {
	ExeDir, DataDir, CatalogPath string
}

const settingsUsage = "usage: znd settings show [--json]   (read command)\n" +
	"       znd settings set <key> <value> (--dry-run | --yes)"

// runSettings is znd settings: show (read) and set (acts). Both go through
// internal\settings, the one table of ZND settings.
func runSettings(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 || (args[0] != "show" && args[0] != "set") {
		fmt.Fprintln(stderr, settingsUsage)
		return exitUsage
	}
	if d.settings == nil {
		fmt.Fprintln(stderr, "znd settings has no folders to read here")
		return exitFailed
	}
	env := d.settings()
	if args[0] == "show" {
		return runSettingsShow(args[1:], stdout, stderr, env)
	}
	return runSettingsSet(args[1:], stdout, stderr, env, d)
}

// runSettingsShow prints one JSON object. It takes no --dry-run and no --yes
// (exit 2), changes nothing and writes no audit line. --json is accepted and
// changes nothing: the output is always JSON.
func runSettingsShow(args []string, stdout, stderr io.Writer, env settingsEnv) int {
	for _, a := range args {
		if a == "--dry-run" || a == "--yes" {
			fmt.Fprintln(stderr, "znd settings show is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		}
		if a != "--json" && a != "-json" {
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, settingsUsage)
			return exitUsage
		}
	}
	rep, err := settings.Show(env.ExeDir, env.DataDir, env.CatalogPath)
	if err != nil {
		fmt.Fprintln(stderr, settingsShowRefusal(err))
		return exitRefused
	}
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// settingsShowRefusal is the stderr line of exit 5 for show. A file that cannot
// be read (an operating system error) and a file that is not valid JSON are two
// causes, and the Herdr settings page picks its words by them.
func settingsShowRefusal(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return "refused: cannot read znd.json: " + err.Error()
	}
	return "refused: znd.json is not valid JSON: " + err.Error()
}

// runSettingsSet changes one value in znd.json. The file is the one znd reads
// (next to the exe wins). The audit start line is written before any file is
// touched, so no start line means no write.
func runSettingsSet(args []string, stdout, stderr io.Writer, env settingsEnv, d deps) int {
	pos, dry, yes, bad := splitFlags(args)
	if bad != "" {
		fmt.Fprintf(stderr, "unknown flag %s\n%s\n", bad, settingsUsage)
		return exitUsage
	}
	if len(pos) != 2 || dry == yes {
		fmt.Fprintln(stderr, "give a key, a value and exactly one of --dry-run and --yes\n"+settingsUsage)
		return exitUsage
	}
	key, value := pos[0], pos[1]
	s, ok := settings.Find(key)
	if !ok {
		fmt.Fprintf(stderr, "unknown setting %q\n", key)
		return exitUsage
	}
	if !s.Allowed(value) {
		fmt.Fprintf(stderr, "%q is not allowed for %s: use %s\n", value, key, s.AllowedList())
		return exitVerdict
	}
	file, _, _ := settings.Locate(env.ExeDir, env.DataDir)
	read, seen, err := fsutil.ReadSettings(file, fsutil.EmptyWait)
	if err != nil {
		fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
		return exitRefused
	}
	rep, err := settings.Show(env.ExeDir, env.DataDir, "")
	if err != nil {
		fmt.Fprintln(stderr, "refused: "+err.Error()+": fix it by hand, nothing is written")
		return exitRefused
	}
	old := rep.Entry(key).Current
	if e := rep.Entry(key); !e.Valid && e.Raw != "" {
		old = e.Raw // show the value that is in the file, not the default znd falls back to
	}
	fmt.Fprintf(stdout, "# runs in: znd\n# file: %s\n# change: %s: %s -> %s\n# expect: znd settings show prints %s\n", file, key, old, value, value)
	if dry {
		return exitOK
	}
	// The change is made again on the bytes under the lock, so what another program
	// saved in between stays.
	change := func(old []byte, there bool) ([]byte, error) {
		if !there {
			return []byte(fmt.Sprintf("{\n  %q: %q\n}\n", key, value)), nil
		}
		next, err := settings.SetRaw(old, key, value)
		if err != nil {
			return nil, fmt.Errorf("%w: fix it by hand", err)
		}
		return next, nil
	}
	if seen.Exists {
		next, err := change(read, true)
		if err != nil {
			fmt.Fprintln(stderr, "refused: "+file+": "+err.Error()+", nothing is written")
			return exitRefused
		}
		if string(next) == string(read) {
			fmt.Fprintln(stdout, key+" is already "+value+"; nothing written")
			return exitOK
		}
	}

	a := d.audit()
	af, err := controls.OpenAudit(a.Path)
	if err != nil {
		fmt.Fprintln(stderr, "refused: the audit line cannot be written, nothing is written: "+err.Error())
		return exitRefused
	}
	defer af.Close()
	target := key + "=" + value
	command := "settings set " + key + " " + value
	start := controls.AuditLine{Time: a.Now().UTC().Format(time.RFC3339), Control: "settings_set", Target: target, Command: command, Phase: "start"}
	if err := controls.WriteAudit(af, start); err != nil {
		fmt.Fprintln(stderr, "refused: the audit line cannot be written, nothing is written: "+err.Error())
		return exitRefused
	}
	result := controls.AuditLine{Time: start.Time, Control: "settings_set", Target: target, Command: command}
	code := exitOK
	if err := fsutil.UpdateFile(file, fsutil.Options{}, change); err != nil {
		result.ExitCode = exitRefused
		result.Refused = err.Error()
		fmt.Fprintln(stderr, "refused: "+err.Error())
		code = exitRefused
	} else {
		fmt.Fprintln(stdout, "saved "+target)
	}
	result.Time = a.Now().UTC().Format(time.RFC3339)
	if err := controls.WriteAudit(af, result); err != nil {
		fmt.Fprintln(stderr, "the result line could not be written: "+err.Error())
		return exitFailed
	}
	return code
}

// writeSettings replaces the file that a plan was made from with next, and
// refuses when the file is no longer as seen.
func writeSettings(file string, seen fsutil.Seen, next []byte) error {
	return fsutil.UpdateFile(file, fsutil.Options{Expect: &seen}, func([]byte, bool) ([]byte, error) {
		return next, nil
	})
}
