// Package livecmd is the one body of the read command "live". Both "znd live"
// and its alias "burnmon-cli live" call Run, so they print the same document.
// It does one full Collect pass (so the store is as current as a one-shot
// process can make it) and prints the Now page's snapshot once. It writes no
// snapshot file and no audit line. The Collect pass does write the BurnMon
// store, as "burnmon-cli report" always did.
package livecmd

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"burnmon/internal/agentcount"
	"burnmon/internal/cloudpull"
	"burnmon/internal/dataset"
	"burnmon/internal/graph"
	"burnmon/internal/live"
	"burnmon/internal/meter"
	"burnmon/internal/pricing"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/store"
)

// Env is what Run needs from the machine, so tests use a temp store, a fixed
// clock and a fake collect pass.
type Env struct {
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
	// Warn is where notes and errors go. Nil means os.Stderr.
	Warn io.Writer
	// ExeDir and DataDir are the two folders searched for burnmon.json. Empty
	// means the folder of the running exe and the BurnMon data folder.
	ExeDir, DataDir string
	// StorePath is the store file. Empty means store.DefaultPath.
	StorePath string
	// MeterDir is the folder of the session meter files ("znd meter write"). Empty
	// means no meter block, so a test never reads this laptop's own meter files.
	MeterDir string
	// Machine reads the process files and the process walk for the agent count. Nil
	// reads neither, so every open session is estimated and a test never reads this
	// laptop's own sessions.
	Machine func(logins ...string) agentcount.Machine
	// CurrentFolder also looks for burnmon.json in the current folder, last.
	CurrentFolder bool
	// Collect is the one pass that brings the store up to date. Nil means the
	// real pass over the session trails on this machine.
	Collect func(st *store.Store, cfg *pricing.Config) error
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

// RealMachine is Env.Machine for this computer.
func RealMachine(logins ...string) agentcount.Machine {
	home, err := os.UserHomeDir()
	if err != nil {
		return agentcount.Machine{PidErr: err}
	}
	return snapshotwriter.ReadMachine(home, cloudpull.PullDir(), logins...)
}

// document is what "live --json" prints: every field the alias printed before
// (live.Snapshot, same names and types), plus the fields of the snapshot file
// that the Herdr Burn panel reads, built by the same snapshot.Build the writer
// calls. "sessions" keeps its live shape; the file's own flat sessions list is
// not repeated.
type document struct {
	SchemaVersion int    `json:"schema_version"`
	WrittenAt     string `json:"written_at"`
	TickSeconds   int    `json:"tick_seconds"`
	live.Snapshot
	// AgentCounts and OpenSessions are the one agent count, from the same function as the file.
	AgentCounts  *agentcount.Counts  `json:"agent_counts"`
	OpenSessions []live.ListRow      `json:"open_sessions"`
	Burn         snapshot.Burn       `json:"burn"`
	BurnUnits    []snapshot.BurnUnit `json:"burn_units"`
	// BurnUnitsTotal is the one sum of the units (Q9); the Burn mod sums nothing.
	BurnUnitsTotal snapshot.BurnTotal `json:"burn_units_total"`
	// BurnChart is the same 30 minute token list the file holds (burn strip).
	BurnChart snapshot.BurnChart `json:"burn_chart"`
	// Meter is the newest plan limit figures and the context fill per session,
	// from the meter files of the last 24 hours. The key is left out when there
	// is no such file.
	Meter *meter.Block `json:"meter,omitempty"`
	// BurnSpark is the tokens per session over the last 5 hours, for the sparkline
	// of the Burn full view. The snapshot file holds the same object as an optional field (run B43).
	BurnSpark snapshot.BurnSpark `json:"burn_spark"`
}

// Run prints the live document and returns the exit code.
func Run(w io.Writer, args []string, env Env) int {
	warn := env.warn()
	fs := flag.NewFlagSet("live", flag.ContinueOnError)
	fs.SetOutput(warn)
	cfgPath := fs.String("config", "", "config file (default: burnmon.json next to the exe, if present)")
	jsonOut := fs.Bool("json", false, "print the snapshot as JSON (the only supported form today)")
	if err := fs.Parse(args); err != nil {
		return 1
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

	storePath := env.StorePath
	if storePath == "" {
		if storePath, err = store.DefaultPath(); err != nil {
			fmt.Fprintln(warn, "internal error:", err)
			return 1
		}
	}
	st, err := store.Open(storePath)
	if err != nil {
		fmt.Fprintln(warn, "could not open the local store at", storePath, ":", err)
		return 1
	}
	defer st.Close()

	collect := env.Collect
	if collect == nil {
		collect = realCollect
	}
	if err := collect(st, &cfg); err != nil {
		fmt.Fprintln(warn, "could not collect:", err)
		return 1
	}

	// The same windowed query and SessionTotals path the app uses, not
	// AllEvents, which re-groups the whole store on every call.
	now := env.now()
	events, err := st.EventsSince(now.Add(-live.ChartWindow))
	if err != nil {
		fmt.Fprintln(warn, "internal error:", err)
		return 1
	}
	// One more windowed read, 5 hours, for the sparkline series (burn_spark).
	sparkEvents, err := st.EventsSince(now.Add(-snapshot.SparkWindow))
	if err != nil {
		fmt.Fprintln(warn, "internal error:", err)
		return 1
	}
	snap := live.BuildSnapshot(events, &cfg, now)
	if err := live.ApplySessionTotals(snap.Sessions, st, &cfg); err != nil {
		fmt.Fprintln(warn, "internal error:", err)
		return 1
	}
	// The stage of each session is the state of its unit.
	if err := live.ApplyStages(snap.Sessions, st, now); err != nil {
		fmt.Fprintln(warn, "internal error:", err)
		return 1
	}

	var machine agentcount.Machine
	if env.Machine != nil {
		machine = env.Machine(cfg.ClaudeConfigDirs...)
	}
	var folders live.StartFolders
	tick, err := agentcount.Gather(st, &cfg, now, events, &snap, machine, &folders)
	if err != nil {
		fmt.Fprintln(warn, "internal error:", err)
		return 1
	}
	g := graph.Build(graph.Input{Now: now, Sessions: tick.Sessions, Pids: machine.Pids, Procs: machine.Procs, Tick: snapshotwriter.Tick})
	count := tick.Decide(now, time.Duration(cfg.RunningWindowSeconds()*float64(time.Second)), g, machine, &snap)

	if !*jsonOut {
		fmt.Fprintln(warn, "live currently only supports --json")
	}
	file := snapshot.Build(snapshot.Input{
		Now: now, TickSeconds: int(snapshotwriter.Tick / time.Second), FXUSDEUR: cfg.FXUSDEUR, Live: snap,
		SessionsList: tick.Rows, Agents: &count, OpenSessions: tick.Open,
		Meter: readMeter(env.MeterDir, now),
	})
	lastFolderNames(&snap)
	b, err := json.MarshalIndent(document{
		SchemaVersion: file.SchemaVersion, WrittenAt: file.WrittenAt, TickSeconds: file.TickSeconds,
		Snapshot: snap, AgentCounts: file.AgentCounts, OpenSessions: file.OpenSessions, Burn: file.Burn, BurnUnits: file.BurnUnits, BurnUnitsTotal: file.BurnUnitsTotal,
		BurnChart: file.BurnChart, Meter: file.Meter, BurnSpark: snapshot.BuildBurnSpark(sparkEvents, now),
	}, "", " ")
	if err != nil {
		fmt.Fprintln(warn, "internal error:", err)
		return 1
	}
	fmt.Fprintln(w, string(b))
	return 0
}

// lastFolderNames cuts sessions[].project (subagents too) and chart_projects to
// the last folder name, so the document never holds a full working folder (Q23,
// privacy). It runs after snapshot.Build, which reads the live sessions.
func lastFolderNames(snap *live.Snapshot) {
	var walk func(ss []*live.Session)
	walk = func(ss []*live.Session) {
		for _, s := range ss {
			s.Project = snapshot.LastFolder(s.Project)
			walk(s.Subagents)
		}
	}
	walk(snap.Sessions)
	for sid, p := range snap.ChartProjects {
		snap.ChartProjects[sid] = snapshot.LastFolder(p)
	}
}

// realCollect is one Collect pass. No sessions inside the reporting window is
// fine here: the store may still hold events (an old session), or none at all,
// and the snapshot is what answers "is anything running now".
func realCollect(st *store.Store, cfg *pricing.Config) error {
	cache := dataset.Cache{Store: st}
	opts := dataset.CollectOpts{Seat: "Standard", MonthsN: 1, RefreshSlow: true}
	if _, err := cache.Collect(cfg, opts, nil); err != nil {
		var seatErr *dataset.SeatError
		if !errors.As(err, &seatErr) && !errors.Is(err, dataset.ErrNoSessions) {
			return err
		}
	}
	return nil
}

// readMeter reads the meter folder, or nothing when no folder is set.
func readMeter(dir string, now time.Time) *meter.Block {
	if dir == "" {
		return nil
	}
	return meter.Read(dir, now)
}
