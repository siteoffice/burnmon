// Package waitscmd is the one body of the read command "waits". Both
// "znd waits" and its alias "burnmon-cli waits" call Run, so they print the same
// bytes. It reads Foreman state or a snapshot file and changes nothing: no
// store, no sessions, no agent view, no audit line.
package waitscmd

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"burnmon/internal/graph"
	"burnmon/internal/pricing"
	"burnmon/internal/snapshot"
	"burnmon/internal/store"
	"burnmon/internal/waits"
)

// Env is what Run needs from the machine, so tests set a fixed clock.
type Env struct {
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
	// Warn is where the stale-snapshot warning, every error and the note of the
	// config file used go. Nil means os.Stderr.
	Warn io.Writer
	// ExeDir and DataDir are the two folders searched for burnmon.json. Empty
	// means the folder of the running exe and the BurnMon data folder.
	ExeDir, DataDir string
	// CurrentFolder also looks there for burnmon.json, last.
	CurrentFolder bool
}

func (e Env) now() time.Time {
	if e.Now == nil {
		return time.Now()
	}
	return e.Now()
}

func (e Env) dirs() (exeDir, dataDir string) {
	exeDir, dataDir = e.ExeDir, e.DataDir
	if exeDir == "" || dataDir == "" {
		exe, data := store.ExeAndDataDir()
		if exeDir == "" {
			exeDir = exe
		}
		if dataDir == "" {
			dataDir = data
		}
	}
	return exeDir, dataDir
}

func (e Env) warn() io.Writer {
	if e.Warn == nil {
		return os.Stderr
	}
	return e.Warn
}

// foremanJSON is the --json form with a Foreman folder. wait_counts and
// next_move come from the same two functions the snapshot writer uses, so every
// screen shows one count and one next move.
type foremanJSON struct {
	WaitItems    []waits.Item `json:"wait_items"`
	OutcomeItems []waits.Item `json:"outcome_items"`
	WaitCounts   waits.Counts `json:"wait_counts"`
	NextMove     *string      `json:"next_move"`
}

// snapshotJSON is the --json form read from a snapshot file: no outcomes.
type snapshotJSON struct {
	WaitItems  []waits.Item `json:"wait_items"`
	WaitCounts waits.Counts `json:"wait_counts"`
	NextMove   *string      `json:"next_move"`
	// NoList is true only when there was no Foreman folder and no snapshot file,
	// so the empty list means "unknown", not "nothing waits".
	NoList bool `json:"no_list,omitempty"`
}

// Run prints the Foreman waits and outcomes, or the waits of the running
// app's snapshot when there is no Foreman folder. It returns the exit code.
func Run(w io.Writer, args []string, env Env) int {
	fs := flag.NewFlagSet("waits", flag.ContinueOnError)
	cfgPath := fs.String("config", "", "config file (default: burnmon.json next to the exe, if present)")
	foreman := fs.String("foreman", "", "Foreman folder (overrides foreman_root in the config)")
	jsonOut := fs.Bool("json", false, "print the items as JSON")
	snapPath := fs.String("snapshot", "", "snapshot file read when there is no Foreman folder (default: the running app's snapshot.json)")
	warn := env.warn()
	fs.SetOutput(warn)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	exeDir, dataDir := env.dirs()
	cfgFile, note := pricing.ResolveConfig(*cfgPath, exeDir, dataDir)
	cfgFile, note = pricing.OrCurrentFolder(cfgFile, note, env.CurrentFolder)
	// The note comes last, so the first line of stderr stays the error.
	defer fmt.Fprintln(warn, note)
	cfg, err := pricing.Load(cfgFile)
	if err != nil {
		fmt.Fprintln(warn, "config error:", err)
		return 1
	}
	root := cfg.ForemanRoot
	if *foreman != "" {
		root = *foreman
	}
	if root == "" {
		return fromSnapshot(w, *snapPath, *jsonOut, env)
	}
	sprints, flows, err := graph.ReadForeman(root)
	if err != nil {
		fmt.Fprintln(warn, "could not read Foreman state:", err)
		return 1
	}
	wait, outcomes := waits.Build(waits.Input{Now: env.now(), Sprints: sprints, Flows: flows})
	if *jsonOut {
		return encode(w, foremanJSON{WaitItems: wait, OutcomeItems: outcomes, WaitCounts: waits.CountOf(wait), NextMove: waits.NextMove(wait)})
	}
	fmt.Fprint(w, Report(wait, outcomes))
	return 0
}

func encode(w io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return 1
	}
	return 0
}

// fromSnapshot is the no-Foreman-folder form: it lists the wait items the
// running app wrote to its snapshot file, with no outcomes. A missing file is
// a note and exit 0, any other read error exits 1.
func fromSnapshot(w io.Writer, path string, asJSON bool, env Env) int {
	if path == "" {
		p, err := snapshot.DefaultPath()
		if err != nil {
			fmt.Fprintln(env.warn(), "internal error:", err)
			return 1
		}
		path = p
	}
	var items []waits.Item
	noList := false
	snap, err := snapshot.Read(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		noList = true
		fmt.Fprintln(env.warn(), "no snapshot yet: open BurnMon to write one ("+path+")")
	case err != nil:
		fmt.Fprintln(env.warn(), "could not read the snapshot:", err)
		return 1
	default:
		items = snap.WaitItems
		if snap.IsStale(env.now()) {
			fmt.Fprintln(env.warn(), "warning: the snapshot is stale (BurnMon may be closed), these waits may be out of date ("+path+")")
		}
	}
	if asJSON {
		if items == nil {
			items = []waits.Item{}
		}
		return encode(w, snapshotJSON{WaitItems: items, WaitCounts: waits.CountOf(items), NextMove: waits.NextMove(items), NoList: noList})
	}
	var b strings.Builder
	b.WriteString("Waits on you\n")
	for _, it := range items {
		writeLine(&b, it)
	}
	fmt.Fprint(w, b.String())
	return 0
}

// writeLine writes the one-line text form of an item.
func writeLine(b *strings.Builder, it waits.Item) {
	spec, result := it.SpecPath, it.ResultPath
	if spec == "" {
		spec = "-"
	}
	if result == "" {
		result = "-"
	}
	fmt.Fprintf(b, "%s  %s  %s  %s  spec=%s  result=%s\n", it.Kind, it.Title, it.Detail,
		Age(it.AgeSeconds), spec, result)
}

// Report is the text form: one line per item under two headings, then the
// counts line. A failed check is counted once per id even when it is in both
// lists.
func Report(wait, outcomes []waits.Item) string {
	var b strings.Builder
	line := func(it waits.Item) { writeLine(&b, it) }
	b.WriteString("Waits on you\n")
	for _, it := range wait {
		line(it)
	}
	b.WriteString("Outcomes, last 24 h\n")
	for _, it := range outcomes {
		line(it)
	}
	gates, sprints, finished := 0, 0, 0
	checks := map[string]bool{}
	for _, it := range wait {
		switch it.Kind {
		case waits.KindGate:
			gates++
		case waits.KindSprint:
			sprints++
		case waits.KindFailedCheck:
			checks[it.ID] = true
		}
	}
	for _, it := range outcomes {
		switch it.Kind {
		case waits.KindFinished:
			finished++
		case waits.KindFailedCheck:
			checks[it.ID] = true
		}
	}
	fmt.Fprintf(&b, "open gates: %d, waiting sprints: %d, failed checks: %d, finished last 24 h: %d\n",
		gates, sprints, len(checks), finished)
	return b.String()
}

// Age is the short age in the text form: 45s, 12m, 5h, 19d.
func Age(s int64) string {
	d := time.Duration(s) * time.Second
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
	case d >= time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d >= time.Minute:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	}
	return fmt.Sprintf("%ds", s)
}
