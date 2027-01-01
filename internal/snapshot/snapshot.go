// Package snapshot is R4 of the agent control plan: one read-only JSON file,
// rewritten atomically on every tick of BurnMon core, that other tools (the
// Fleet mod, lane B) read instead of opening BurnMon's store. It holds no
// logic of its own beyond reshaping what internal/live and internal/sysmon
// already produced. No ports, no model calls, no tokens. Field meanings:
// docs\snapshot_schema.md.
package snapshot

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"burnmon/internal/agentcount"
	"burnmon/internal/graph"
	"burnmon/internal/live"
	"burnmon/internal/meter"
	"burnmon/internal/schema"
	"burnmon/internal/sysmon"
	"burnmon/internal/waits"
)

// SchemaVersion is bumped on any change a reader could trip over. Version 1
// is frozen at the end of R4; R6 added nodes and edges as new fields only.
const SchemaVersion = 1

// CostLabel is the plain label every cost carries: the figure is what the
// tokens would cost at API list price, not what anyone was billed.
const CostLabel = "API price equivalent"

// StaleAfterTicks is how many ticks old the file may be before a reader
// treats it as stale: no process has written it lately.
const StaleAfterTicks = 3

// burnWindow is the span of the fields tokens_last_5min and tokens_per_minute, kept as they were.
const burnWindow = 5 * time.Minute

// BurnUnitWindow is the span the Burn panel of Herdr counts, the same 30 minutes as the pane
// "Sessions, last 30 min" of BurnMon Dev (run B27, 2026-12-10).
const BurnUnitWindow = 30 * time.Minute

const (
	sourceStore  = "store"
	sourceSysmon = "sysmon"
)

// Source is one input BurnMon read this tick and whether that worked.
type Source struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	ReadAt string `json:"read_at"` // RFC3339 UTC
	Error  string `json:"error,omitempty"`
}

// Cost is a price figure with its label. USD is the figure BurnMon computes;
// EUR is USD times the configured rate.
type Cost struct {
	USD   float64 `json:"usd"`
	EUR   float64 `json:"eur"`
	Label string  `json:"label"`
}

// Session is one running session or subagent. Subagents are listed flat with
// ParentID set, so a reader never has to walk a tree.
type Session struct {
	Vendor       string `json:"vendor"`
	Agent        string `json:"agent"`
	ID           string `json:"id"`
	ParentID     string `json:"parent_id,omitempty"`
	Project      string `json:"project,omitempty"`
	Model        string `json:"model,omitempty"`
	State        string `json:"state"`
	StateSince   string `json:"state_since,omitempty"` // RFC3339 UTC
	Tokens       int64  `json:"tokens"`
	Cost         Cost   `json:"cost"`
	LastActivity string `json:"last_activity"` // RFC3339 UTC
	Source       string `json:"source"`
	AgeSeconds   int64  `json:"age_seconds"` // seconds since last_activity
	// CloudAge is the label of a Cowork (Cloud) session's data age, empty (and
	// absent) for every other session. Additive: schema_version stays 1.
	CloudAge string `json:"cloud_age,omitempty"`
	// NoPrice is true when a model of the session has no rate in the price book;
	// cost then reads 0 and a reader shows "no price". Additive.
	NoPrice bool `json:"no_price,omitempty"`
	// The agent count's verdict, additive. Open is for a session, never for a
	// subagent; Active is for a subagent that works for an open session.
	Open      bool  `json:"open"`
	Active    bool  `json:"active,omitempty"`
	Estimated bool  `json:"estimated,omitempty"`
	PID       int32 `json:"pid,omitempty"`
}

// Burn is the recent token rate across every session, running or not.
type Burn struct {
	TokensLast5Min  int64   `json:"tokens_last_5min"`
	TokensPerMinute float64 `json:"tokens_per_minute"`
	Cost            Cost    `json:"cost"` // last 5 minutes
	Source          string  `json:"source"`
	AgeSeconds      int64   `json:"age_seconds"` // seconds since the store was read
	// Run B27, added to version 1 as new fields only: the same figures over the last 30 minutes. The
	// Burn panel and the burn line read these and say "last 30 min".
	WindowMinutes     int     `json:"window_minutes"`
	TokensLast30Min   int64   `json:"tokens_last_30min"`
	TokensPerMinute30 float64 `json:"tokens_per_minute_30min"`
	Cost30            Cost    `json:"cost_30min"`
}

// Process is one harness's summed process load from the last sample.
type Process struct {
	Harness    string  `json:"harness"`
	CPUPct     float64 `json:"cpu_pct"`
	MemMB      float64 `json:"mem_mb"`
	IOBps      float64 `json:"io_bps"`
	Source     string  `json:"source"`
	AgeSeconds int64   `json:"age_seconds"` // seconds since the sample
}

// Wait is a session whose turn ended and who is waiting for a person.
type Wait struct {
	Vendor         string `json:"vendor"`
	SessionID      string `json:"session_id"`
	Project        string `json:"project,omitempty"`
	Since          string `json:"since"` // RFC3339 UTC
	WaitingSeconds int64  `json:"waiting_seconds"`
	Source         string `json:"source"`
	AgeSeconds     int64  `json:"age_seconds"` // seconds since the session's last activity
}

// Snapshot is the whole file.
type Snapshot struct {
	SchemaVersion int       `json:"schema_version"`
	WrittenAt     string    `json:"written_at"` // RFC3339 UTC
	TickSeconds   int       `json:"tick_seconds"`
	Sources       []Source  `json:"sources"`
	Sessions      []Session `json:"sessions"`
	Burn          Burn      `json:"burn"`
	Processes     []Process `json:"processes"`
	WaitsOnYou    []Wait    `json:"waits_on_you"`

	// R6, added to version 1 as new fields only: the live relation graph.
	Nodes []graph.Node `json:"nodes"`
	Edges []graph.Edge `json:"edges"`

	// R9, added to version 1 as new fields only: gates, sprints, questions,
	// prompts and checks that wait on the person, and what finished or failed.
	WaitItems    []waits.Item `json:"wait_items"`
	OutcomeItems []waits.Item `json:"outcome_items"`

	// B6, added to version 1 as a new field only: the one count of wait_items
	// per group. Every number a page shows for "waiting" reads it.
	WaitCounts waits.Counts `json:"wait_counts"`

	// Run B2, added to version 1 as a new field only: the id of the next move,
	// the first item of the highest group in ranked order, or null when
	// nothing waits. One rule, waits.NextMove, read by every screen.
	NextMove *string `json:"next_move"`

	// Run U, added to version 1 as new fields only: the one sessions list of
	// BurnMon Dev (every top-level session with a turn in the last 30 minutes,
	// running first, then idle, then ended) and the two session counts the header
	// and the Agents map both read. Run E's recent_unattended and
	// recent_unattended_hours are gone: BurnMon reads old runs from the store.
	SessionsList  []live.ListRow `json:"sessions_list"`
	SessionCounts live.Counts    `json:"session_counts"`

	// Added to version 1 as new fields only: the one agent count, and one row per
	// open session, also one silent for longer than the lists above reach. They
	// replace session_counts, which older readers still use.
	AgentCounts  *agentcount.Counts `json:"agent_counts,omitempty"`
	OpenSessions []live.ListRow     `json:"open_sessions"`

	// Run B4, added to version 1 as a new field only: sessions[] rolled up per
	// project folder, the one sum the Herdr Burn panel reads.
	BurnUnits []BurnUnit `json:"burn_units"`

	// Q9 (run RP), added to version 1 as a new field only: the sum of burn_units,
	// so the Herdr Burn panel adds up nothing itself.
	BurnUnitsTotal BurnTotal `json:"burn_units_total"`

	// Night chain A2, turn N3.1, added to version 1 as a new field only: the 30
	// minute history as one token total per chart slot, so the Herdr burn strip
	// draws bars without the raw chart (which the file does not carry).
	BurnChart BurnChart `json:"burn_chart"`

	// Run B43, repair A6r, added to version 1 as an optional field only: the 5 hour token series per
	// session (the shape of "znd live --json"), so the Herdr Burn sparklines work from the file in daily
	// use. Left out when the writer read no events for it, and in files written before B43; a reader
	// that does not know the field ignores it, and one that finds it missing says "not measured".
	BurnSpark *BurnSpark `json:"burn_spark,omitempty"`

	// Run B24, added to version 1 as a new field only: the plan limit figures and
	// the context fill per session that "znd meter write" keeps. Left out when
	// the writer read no meter file of the last 24 hours.
	Meter *meter.Block `json:"meter,omitempty"`

	// Added to version 1 as new fields only: the "claude -p" runs that ended in
	// the last 24 hours, newest first, at most 50; and the line that names the
	// tools that are switched off, left out when all are on.
	EndedRuns []live.RecentUnattended `json:"ended_runs,omitempty"`
	OffLine   string                  `json:"off_line,omitempty"`

	// R10, added to version 1 as new fields only: the entries of the last
	// finished "claude agents --json" poll. BurnMon Dev uses them to decide
	// which control buttons show; cwd and name are never written.
	AgentSessions []AgentSession `json:"agent_sessions"`

	// B8, added to version 1 as a new field only: the writer's own agent view
	// state, so a reader can say why the agent view is empty. Absent when the
	// writer has no graph sources, and in files written before B8.
	AgentView *AgentViewStatus `json:"agent_view,omitempty"`
}

// AgentViewStatus states, as the writer records them.
const (
	AgentViewOff     = "off"     // agent_view is false in the writer's burnmon.json
	AgentViewRefused = "refused" // agent_view is true but claude did not resolve
	AgentViewOn      = "on"      // the poller runs
)

// AgentViewStatus is the writer's agent view state; Reason is the refusal
// reason, set only when State is refused. ConfigPath is the config file the
// writer loaded at start ("" when it loaded none), so a reader can name the
// file that fixes an off or refused state.
type AgentViewStatus struct {
	State      string `json:"state"`
	Reason     string `json:"reason,omitempty"`
	ConfigPath string `json:"config_path,omitempty"`
}

// AgentSession is one session from the last agent view poll.
type AgentSession struct {
	Kind       string `json:"kind"`         // "background" or "interactive"
	ID         string `json:"id,omitempty"` // agent view short id, background only
	State      string `json:"state,omitempty"`
	Status     string `json:"status,omitempty"`
	WaitingFor string `json:"waiting_for,omitempty"`
	SessionID  string `json:"session_id,omitempty"`
	PID        int    `json:"pid,omitempty"`
	StartedAt  int64  `json:"started_at"`        // Unix ms
	Project    string `json:"project,omitempty"` // last folder name of cwd; cwd itself is not written
}

// Input is everything Build needs, already collected by the caller.
type Input struct {
	Now         time.Time
	TickSeconds int
	FXUSDEUR    float64
	// Live must have had ApplySessionTotals and ApplyStages applied by the
	// caller; Build only reshapes it.
	Live      live.Snapshot
	Sources   []Source
	Processes []sysmon.ProcessGroupSample
	Graph     graph.Graph

	// R9: built by the caller with waits.Build, already sorted.
	WaitItems    []waits.Item
	OutcomeItems []waits.Item

	// R10: the last agent view poll, in the order claude gave it.
	AgentSessions []AgentSession

	// Run U: from live.BuildSessionsList and live.CountSessions.
	SessionsList  []live.ListRow
	SessionCounts live.Counts

	// From agentcount.Tick.Decide, which also marked Live and SessionsList. Nil
	// leaves agent_counts out, and no session counts as open or closed.
	Agents       *agentcount.Result
	OpenSessions []live.ListRow

	// B8: the writer's agent view state; nil leaves agent_view out.
	AgentView *AgentViewStatus

	// B24: the meter files of the last 24 hours (meter.Read); nil leaves meter out.
	Meter *meter.Block

	EndedRuns []live.RecentUnattended
	OffLine   string

	// Run B43: the events of the last SparkWindow, for burn_spark. nil leaves the field out; an empty,
	// non-nil list writes burn_spark with no sessions (measured: none).
	SparkEvents []schema.Event
}

func cost(usd, fx float64) Cost {
	return Cost{USD: usd, EUR: usd * fx, Label: CostLabel}
}

func utc(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func ageSeconds(now, t time.Time) int64 {
	if t.IsZero() || t.After(now) {
		return 0
	}
	return int64(now.Sub(t) / time.Second)
}

// Build reshapes one tick's inputs into a Snapshot. It never returns nil
// lists, so the file always encodes them as arrays.
func Build(in Input) Snapshot {
	s := Snapshot{
		SchemaVersion: SchemaVersion,
		WrittenAt:     utc(in.Now),
		TickSeconds:   in.TickSeconds,
		Sources:       append([]Source{}, in.Sources...),
		Sessions:      []Session{},
		Processes:     []Process{},
		WaitsOnYou:    []Wait{},
		Nodes:         append([]graph.Node{}, in.Graph.Nodes...),
		Edges:         append([]graph.Edge{}, in.Graph.Edges...),
		WaitItems:     append([]waits.Item{}, in.WaitItems...),
		OutcomeItems:  append([]waits.Item{}, in.OutcomeItems...),
		WaitCounts:    waits.CountOf(in.WaitItems),
		NextMove:      waits.NextMove(in.WaitItems),
		AgentSessions: append([]AgentSession{}, in.AgentSessions...),
		SessionsList:  append([]live.ListRow{}, in.SessionsList...),
		SessionCounts: in.SessionCounts,
		OpenSessions:  append([]live.ListRow{}, in.OpenSessions...),
	}
	if in.Agents != nil {
		c := in.Agents.Counts
		s.AgentCounts = &c
	}
	if in.AgentView != nil {
		av := *in.AgentView
		s.AgentView = &av
	}

	var walk func(ls *live.Session, parent string)
	walk = func(ls *live.Session, parent string) {
		if parent == "" {
			parent = ls.ParentID
		}
		last, _ := time.Parse(time.RFC3339, ls.LastTurn)
		age := ageSeconds(in.Now, last)
		s.Sessions = append(s.Sessions, Session{
			Vendor: ls.Vendor, Agent: ls.Agent, ID: ls.SessionID, ParentID: parent,
			Project: lastFolder(ls.Project), Model: ls.Model, State: ls.Stage, StateSince: ls.StageSince,
			Tokens: ls.Tokens, Cost: cost(ls.Cost, in.FXUSDEUR),
			LastActivity: ls.LastTurn, Source: sourceStore, AgeSeconds: age, CloudAge: ls.CloudAge, NoPrice: ls.NoPrice,
			Open: ls.Open, Active: ls.Active, Estimated: ls.Estimated, PID: ls.PID,
		})
		closed := in.Agents != nil && in.Agents.Closed(graph.SessionID(ls.Vendor, ls.SessionID))
		busy := in.Agents != nil && in.Agents.Of(ls.Vendor, ls.SessionID).State == agentcount.StateWorking
		if ls.Stage == "waiting" && !closed && !busy {
			since, _ := time.Parse(time.RFC3339, ls.StageSince)
			s.WaitsOnYou = append(s.WaitsOnYou, Wait{
				Vendor: ls.Vendor, SessionID: ls.SessionID, Project: lastFolder(ls.Project),
				Since: ls.StageSince, WaitingSeconds: ageSeconds(in.Now, since),
				Source: sourceStore, AgeSeconds: age,
			})
		}
		for _, sub := range ls.Subagents {
			walk(sub, ls.SessionID)
		}
	}
	for _, ls := range in.Live.Sessions {
		walk(ls, "")
	}

	s.BurnUnits = BurnUnitsFromChart(BurnUnitsWindow(s.Sessions, in.SessionsList, in.Now, in.FXUSDEUR), s.Sessions, in.SessionsList, in.Live, in.Now, in.FXUSDEUR)
	if in.Agents != nil {
		s.BurnUnits = markUnits(s.BurnUnits, *in.Agents, s.Sessions, in.SessionsList, in.OpenSessions, in.Now)
	}
	s.BurnUnitsTotal = BurnUnitsTotal(s.BurnUnits)
	s.BurnChart = BuildBurnChart(in.Live)
	s.Meter = in.Meter
	s.EndedRuns, s.OffLine = in.EndedRuns, in.OffLine
	if in.SparkEvents != nil {
		bs := BuildBurnSpark(in.SparkEvents, in.Now)
		s.BurnSpark = &bs
	}

	var tokens, tokens30 int64
	var usd, usd30 float64
	cutoff, cutoff30 := in.Now.Add(-burnWindow), in.Now.Add(-BurnUnitWindow)
	for _, b := range in.Live.Chart {
		at, err := time.Parse(time.RFC3339, b.At)
		if err != nil || !at.After(cutoff30) {
			continue
		}
		var n int64
		for _, c := range b.BySession {
			n += c.Fresh + c.CacheWrite + c.CacheRead + c.Output
		}
		tokens30 += n
		usd30 += b.Cost
		if at.After(cutoff) {
			tokens += n
			usd += b.Cost
		}
	}
	gen, _ := time.Parse(time.RFC3339, in.Live.GeneratedAt)
	s.Burn = Burn{
		TokensLast5Min:  tokens,
		TokensPerMinute: float64(tokens) / burnWindow.Minutes(),
		Cost:            cost(usd, in.FXUSDEUR),
		WindowMinutes:   int(BurnUnitWindow.Minutes()),
		TokensLast30Min: tokens30, TokensPerMinute30: float64(tokens30) / BurnUnitWindow.Minutes(),
		Cost30:          cost(usd30, in.FXUSDEUR),
		Source:          sourceStore,
		AgeSeconds:      ageSeconds(in.Now, gen),
	}

	for _, p := range in.Processes {
		s.Processes = append(s.Processes, Process{
			Harness: string(p.Harness), CPUPct: p.CPUPct, MemMB: p.MemMB, IOBps: p.IOBps,
			Source: sourceSysmon, AgeSeconds: ageSeconds(in.Now, p.Ts),
		})
	}
	return s
}

// IsStale reports whether the file is older than StaleAfterTicks ticks at
// now, which is how a reader tells that no process has written it lately.
func (s Snapshot) IsStale(now time.Time) bool {
	at, err := time.Parse(time.RFC3339, s.WrittenAt)
	if err != nil {
		return true
	}
	return now.Sub(at) > time.Duration(StaleAfterTicks*s.TickSeconds)*time.Second
}

// DefaultPath is %USERPROFILE%\.burnmon\snapshot.json.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".burnmon", "snapshot.json"), nil
}

// Write replaces path with s: a temp file in the same folder, then a rename,
// so a reader sees the old file or the new one, never half of one. On Windows
// a rename over a file a reader has open fails with "Access is denied" until
// the reader closes it (os.Open does not share delete access), so it retries
// for about a second: a slow reader, a virus scan or the indexer can hold the
// file for a few hundred milliseconds.
func Write(path string, s Snapshot) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "snapshot-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(append(b, '\n'))
	if werr == nil {
		werr = tmp.Sync()
	}
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmpName)
		return err
	}
	var rerr error
	for i := 0; i < 20; i++ {
		if rerr = os.Rename(tmpName, path); rerr == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	os.Remove(tmpName)
	return rerr
}

// Read loads a snapshot file. A missing file returns an error for which
// os.IsNotExist is true.
func Read(path string) (Snapshot, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

// Reading status values, as the page sees them.
const (
	StatusOK          = "ok"
	StatusStale       = "stale"
	StatusMissing     = "missing"
	StatusUnreadable  = "unreadable"
	StatusUnsupported = "unsupported_version"
)

// Reading is what a reader gets back from Load: the file's state, its age,
// and the snapshot only when it is fresh and a version this code understands.
type Reading struct {
	Status     string    `json:"status"`
	AgeSeconds int64     `json:"age_seconds"` // seconds since written_at; 0 when unknown
	Error      string    `json:"error,omitempty"`
	Snapshot   *Snapshot `json:"snapshot,omitempty"`
}

// Load reads the snapshot file at path and judges it at now. A stale file
// means no process has written it lately, so its numbers are withheld rather
// than shown as current. Load never returns an error: every fault is a Status.
func Load(path string, now time.Time) Reading {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Reading{Status: StatusMissing}
	}
	if err != nil {
		return Reading{Status: StatusUnreadable, Error: err.Error()}
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return Reading{Status: StatusUnreadable, Error: err.Error()}
	}
	if s.SchemaVersion != SchemaVersion {
		return Reading{Status: StatusUnsupported}
	}
	at, err := time.Parse(time.RFC3339, s.WrittenAt)
	if err != nil {
		return Reading{Status: StatusUnreadable, Error: "written_at: " + err.Error()}
	}
	age := ageSeconds(now, at)
	if s.IsStale(now) {
		return Reading{Status: StatusStale, AgeSeconds: age}
	}
	return Reading{Status: StatusOK, AgeSeconds: age, Snapshot: &s}
}
