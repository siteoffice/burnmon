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
	"path/filepath"
	"time"

	"burnmon/internal/dataset"
	"burnmon/internal/live"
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
	// StorePath is the store file. Empty means store.DefaultPath.
	StorePath string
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

func (e Env) warn() io.Writer {
	if e.Warn == nil {
		return os.Stderr
	}
	return e.Warn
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
	Burn      snapshot.Burn       `json:"burn"`
	BurnUnits []snapshot.BurnUnit `json:"burn_units"`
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

	cfg, err := loadConfig(*cfgPath)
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

	if !*jsonOut {
		fmt.Fprintln(warn, "live currently only supports --json")
	}
	file := snapshot.Build(snapshot.Input{
		Now: now, TickSeconds: int(snapshotwriter.Tick / time.Second), FXUSDEUR: cfg.FXUSDEUR, Live: snap,
	})
	b, err := json.MarshalIndent(document{
		SchemaVersion: file.SchemaVersion, WrittenAt: file.WrittenAt, TickSeconds: file.TickSeconds,
		Snapshot: snap, Burn: file.Burn, BurnUnits: file.BurnUnits,
	}, "", " ")
	if err != nil {
		fmt.Fprintln(warn, "internal error:", err)
		return 1
	}
	fmt.Fprintln(w, string(b))
	return 0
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

// loadConfig reads the pricing config named by path, else the one next to the
// executable. It prints nothing when it finds one.
func loadConfig(explicit string) (pricing.Config, error) {
	path := explicit
	if path == "" {
		exeDir := ""
		if exe, err := os.Executable(); err == nil {
			exeDir = filepath.Dir(exe)
		}
		path = pricing.FindConfig(exeDir, "")
	}
	return pricing.Load(path)
}
