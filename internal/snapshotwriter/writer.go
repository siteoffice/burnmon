// Package snapshotwriter builds one tick's snapshot from the store, the
// process sampler and the relation graph's own sources, and writes it to
// snapshot.json. It opens no port and makes no model call.
package snapshotwriter

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"burnmon/internal/agentcount"
	"burnmon/internal/gitrefs"
	"burnmon/internal/graph"
	"burnmon/internal/live"
	"burnmon/internal/meter"
	"burnmon/internal/pricing"
	"burnmon/internal/scan"
	"burnmon/internal/schema"
	"burnmon/internal/snapshot"
	"burnmon/internal/store"
	"burnmon/internal/sysmon"
	"burnmon/internal/toolswitch"
	"burnmon/internal/waits"
)

// Tick is how often the snapshot file is rewritten (R4, agent control
// plan). snapshot.StaleAfterTicks of these old and a reader reports the file
// as stale.
const Tick = 5 * time.Second

// foremanEvery is how often the Foreman state files are read again. One read
// takes 250 to 680 ms on the real tree (92 sprints, 56 flows), so it is not
// done every tick, but a new gate must show within two ticks (R9): 1.5 ticks
// leaves room for tick jitter, so the read is due on the second tick at the
// latest.
const foremanEvery = Tick + Tick/2

// AgentViewFirstPoll is the agent_view source's error until the writer's
// first poll has finished. Its items are missing until then, so a reader
// that compares lists (the toast rules) skips such a snapshot.
const AgentViewFirstPoll = "no poll has finished yet"

// GraphReaders holds the relation graph's own sources (R6) between ticks.
// Every reader is local disk or the Windows process and TCP tables: no port,
// no network, no model call.
type GraphReaders struct {
	PidDir string
	// MorePidDirs are the process file folders of further Claude logins.
	MorePidDirs []string
	ForemanRoot string
	Rows        func() ([]sysmon.ProcRow, time.Time)
	Listen      func() ([]graph.Listen, error)
	// AgentView runs "claude agents --json" (see ClaudeAgentView); nil means
	// no poller and no agent_view source. Now is the poller's clock (nil:
	// time.Now).
	AgentView func(ctx context.Context) ([]byte, error)
	Now       func() time.Time
	// ConfigPath is the config file the app loaded at start ("" for none),
	// copied into the off and refused agent view statuses.
	ConfigPath string
	// IgnoreDir is a working folder whose agent view entries are not sessions of
	// the person: the app sets it to its cloud pull folder, where its own pull
	// starts claude. Set by the caller so this package needs no import of it.
	IgnoreDir string

	agentViewRefused error // why EnableAgentViewFor started no poller

	poll  agentPoll
	mcp   *graph.MCPConfig
	meta  *graph.SubagentMeta
	repos *graph.RepoLocator
	// merged answers "is this branch in main" from the repo's own files.
	merged *gitrefs.Checker

	foremanAt  time.Time
	sprints    []graph.Sprint
	flows      []graph.Flow
	foremanErr error

	gate loginGate
	// down holds the logins that did not answer at the last read.
	down map[string]bool
}

// NewGraphReaders reads Claude Code's files under home (the user's profile
// folder) and Foreman's state under foremanRoot ("" for none). logins are the
// folders of claude_config_dirs, read next to home's .claude and
// CLAUDE_CONFIG_DIR.
func NewGraphReaders(home, foremanRoot string, logins ...string) *GraphReaders {
	dirs := pidDirs(home, logins)
	// The default login keeps .claude.json next to its folder, any other inside.
	claudeJSON := []string{filepath.Join(home, ".claude.json")}
	for _, d := range scan.LoginDirs(home, logins)[1:] {
		claudeJSON = append(claudeJSON, filepath.Join(d, ".claude.json"))
	}
	gr := &GraphReaders{
		PidDir:      dirs[0],
		MorePidDirs: dirs[1:],
		ForemanRoot: foremanRoot,
		mcp:         graph.NewMCPConfig(claudeJSON...),
		meta:        graph.NewSubagentMeta(scan.ProjectsDirs(home, logins)...),
		repos:       graph.NewRepoLocator(),
		merged:      gitrefs.NewChecker(),
		Listen:      graph.Listening,
	}
	gr.mcp.Skip, gr.meta.Skip = gr.skipLogin, gr.skipLogin
	return gr
}

func (gr *GraphReaders) foreman(now time.Time) ([]graph.Sprint, []graph.Flow, time.Time, error) {
	if now.Sub(gr.foremanAt) >= foremanEvery {
		gr.sprints, gr.flows, gr.foremanErr = graph.ReadForeman(gr.ForemanRoot)
		gr.foremanAt = now
	}
	return gr.sprints, gr.flows, gr.foremanAt, gr.foremanErr
}

func source(name, stamp string, err error) snapshot.Source {
	s := snapshot.Source{Name: name, OK: err == nil, ReadAt: stamp}
	if err != nil {
		s.Error = err.Error()
	}
	return s
}

// FlatSessions lists live sessions and their subagents for the graph.
func FlatSessions(ss []*live.Session) []graph.Session { return agentcount.FlatSessions(ss) }

// machine reads what the computer says about running sessions: the process files
// and the rows of the last process walk. Files of BurnMon's own cloud pull are left
// out, they are not sessions of the person.
func (gr *GraphReaders) machine() (agentcount.Machine, time.Time) {
	var m agentcount.Machine
	var at time.Time
	if gr.Rows != nil {
		var rows []sysmon.ProcRow
		rows, at = gr.Rows()
		m.Procs = procsOf(rows)
	}
	gr.down = readPids(&m, append([]string{gr.PidDir}, gr.MorePidDirs...), &gr.gate, gr.IgnoreDir)
	return m, at
}

func procsOf(rows []sysmon.ProcRow) []graph.Proc {
	out := make([]graph.Proc, 0, len(rows))
	for _, r := range rows {
		out = append(out, graph.Proc{PID: r.PID, PPID: r.PPID, Name: r.Name, Cmdline: r.Cmdline,
			CreateTime: r.CreateTime, Harness: string(r.Harness)})
	}
	return out
}

func pidDirs(home string, logins []string) []string {
	var out []string
	for _, d := range scan.LoginDirs(home, logins) {
		out = append(out, filepath.Join(d, "sessions"))
	}
	return out
}

var statLogin = os.Stat

// loginWait bounds the look at one login: a share that is offline can hold a
// stat for many seconds, and the snapshot is written every few seconds.
const loginWait = 500 * time.Millisecond

// loginGate asks whether a login folder answers. A look that still runs is not
// started again, so an offline share costs one wait and not one per tick.
type loginGate struct{ pending map[string]chan struct{} }

func (g *loginGate) answers(dir string) bool {
	if done, ok := g.pending[dir]; ok {
		select {
		case <-done:
			delete(g.pending, dir)
		default:
			return false
		}
	}
	done := make(chan struct{})
	go func(stat func(string) (fs.FileInfo, error)) {
		_, _ = stat(dir)
		close(done)
	}(statLogin)
	select {
	case <-done:
		return true
	case <-time.After(loginWait):
		if g.pending == nil {
			g.pending = map[string]chan struct{}{}
		}
		g.pending[dir] = done
		return false
	}
}

// skipLogin reports whether dir is a login that did not answer, so that no
// other reader of this tick waits on it.
func (gr *GraphReaders) skipLogin(dir string) bool { return gr.down[filepath.Clean(dir)] }

// readPids reads each login's process files on its own, so a bad file in one
// folder drops that folder only. A folder that does not exist says nothing about
// the sessions of its login, and m.Unseen names those. It returns the logins
// that did not answer.
func readPids(m *agentcount.Machine, dirs []string, gate *loginGate, ignoreDir string) map[string]bool {
	found := false
	var errs []error
	var logins []string
	down, noFolder := map[string]bool{}, map[string]bool{}
	for _, dir := range dirs {
		login := filepath.Dir(dir)
		if !gate.answers(login) {
			found, down[login] = true, true
			errs = append(errs, fmt.Errorf("%s: the folder does not answer", login))
			continue
		}
		logins = append(logins, login)
		if _, err := statLogin(dir); errors.Is(err, os.ErrNotExist) {
			noFolder[login] = true
			continue
		}
		found = true
		pids, err := graph.ReadPidFiles(dir)
		if err != nil {
			if len(dirs) > 1 {
				err = fmt.Errorf("%s: %w", login, err)
			}
			errs = append(errs, err)
		}
		for _, pf := range pids {
			if ignoreDir == "" || !waits.SameDir(pf.Cwd, ignoreDir) {
				m.Pids = append(m.Pids, pf)
			}
		}
	}
	m.NoPidDir = !found
	m.PidErr = errors.Join(errs...)
	if found && len(noFolder) > 0 {
		m.Unseen = unseenSessions(logins, noFolder)
	}
	return down
}

// unseenSessions reports whether the login that holds the newest transcript of a
// session is one without process files.
func unseenSessions(logins []string, noFolder map[string]bool) func(id string) bool {
	projects := map[string][]string{}
	return func(id string) bool {
		var newest time.Time
		unseen := false
		for _, login := range logins {
			dirs, listed := projects[login]
			if !listed {
				root := filepath.Join(login, "projects")
				entries, _ := os.ReadDir(root)
				for _, e := range entries {
					if e.IsDir() {
						dirs = append(dirs, filepath.Join(root, e.Name()))
					}
				}
				projects[login] = dirs
			}
			for _, d := range dirs {
				if fi, err := os.Stat(filepath.Join(d, id+".jsonl")); err == nil && fi.ModTime().After(newest) {
					newest, unseen = fi.ModTime(), noFolder[login]
				}
			}
		}
		return unseen
	}
}

// ReadMachine is one read of the process files of each login and one process
// walk, for a command that runs once.
func ReadMachine(home, ignoreDir string, logins ...string) agentcount.Machine {
	var m agentcount.Machine
	readPids(&m, pidDirs(home, logins), &loginGate{}, ignoreDir)
	ps := sysmon.NewProcessSampler()
	if _, err := ps.Tick(false); err == nil {
		rows, _ := ps.Procs()
		m.Procs = procsOf(rows)
	}
	return m
}

// TokensSince returns the cost-of-waiting function for waits.Input: the tokens
// (input, output, cache write, cache read, reasoning) the given session nodes
// burned since a time, summed from events, the tick's live window. An item
// older than the window gets partial = true: the writer cannot see further
// back, and says so instead of guessing.
func TokensSince(events []schema.Event, now time.Time) func(ids []string, since time.Time) (int64, bool) {
	return func(ids []string, since time.Time) (int64, bool) {
		want := make(map[string]bool, len(ids))
		for _, id := range ids {
			want[id] = true
		}
		var total int64
		for _, e := range events {
			if e.At.Before(since) || !want["session:"+e.Vendor+":"+e.SessionID] {
				continue
			}
			total += e.Input + e.Output
			for _, p := range []*int64{e.CacheWrite, e.CacheRead, e.Reasoning} {
				if p != nil {
					total += *p
				}
			}
		}
		return total, since.Before(now.Add(-live.ChartWindow))
	}
}

// buildGraph reads the graph's own sources, builds the live graph, records
// its live-only edges in the store and returns the graph plus one source
// entry per input. A failing source drops its own edges and is reported;
// it never stops the tick. decide runs the agent count on the graph; a wait of a
// session it calls closed is dropped, and it marks what is open in the graph.
func (gr *GraphReaders) buildGraph(st *store.Store, sessions []graph.Session, m agentcount.Machine, procsAt time.Time, decide func(graph.Graph) agentcount.Result, events []schema.Event, now time.Time, stamp string) (graph.Graph, []snapshot.Source, []waits.Item, []waits.Item, error) {
	in := graph.Input{Now: now, Sessions: sessions, Procs: m.Procs, ProcsAt: procsAt, Pids: m.Pids, MCPFor: gr.mcp.For, RepoFor: gr.repos.For, SubagentFor: gr.meta.Lookup,
		MergedFor: gr.merged.Merged, BranchGone: gr.merged.BranchGone, MergedByMessage: gr.merged.MergedByMessage}
	listens, netErr := gr.Listen()
	in.Listens = listens
	sources := []snapshot.Source{source(graph.SourceClaudePids, stamp, m.PidErr)}
	if gr.ForemanRoot != "" {
		sprints, flows, readAt, ferr := gr.foreman(now)
		if ferr == nil {
			in.Sprints, in.Flows = sprints, flows
		}
		sources = append(sources, source(graph.SourceForeman, readAt.UTC().Format(time.RFC3339), ferr))
	}

	var agentEntries []waits.AgentEntry
	viewOn := gr.AgentView != nil && !st.Hidden("claude-code")
	if viewOn {
		gr.startAgentViewIfDue(now)
		entries, _, _, _ := gr.agentViewState()
		agentEntries = entries
		for _, e := range entries {
			in.Agents = append(in.Agents, graph.AgentState{SessionID: e.SessionID, State: e.State, Status: e.Status, WaitingFor: e.WaitingFor, Key: e.Key()})
		}
	}
	in.Tick = Tick
	g := graph.Build(in)
	sources = append(sources, source(graph.SourceMCPConfig, stamp, gr.mcp.Err()),
		source(graph.SourceNetTables, stamp, netErr), source(graph.SourceGit, stamp, nil))

	wi := waits.Input{Now: now, Sprints: in.Sprints, Flows: in.Flows, Graph: g, TokensSince: TokensSince(events, now)}
	if viewOn {
		_, at, done, aerr := gr.agentViewState()
		wi.Agents = agentEntries
		if !done {
			sources = append(sources, source(waits.SourceAgentView, stamp, errors.New(AgentViewFirstPoll)))
		} else {
			sources = append(sources, source(waits.SourceAgentView, at.UTC().Format(time.RFC3339), aerr))
		}
	}
	if gr.AgentView == nil && gr.agentViewRefused != nil {
		sources = append(sources, source(waits.SourceAgentView, stamp, gr.agentViewRefused))
	}
	waitItems, outcomeItems := waits.Build(wi)
	count := decide(g)
	waitItems = waits.WithoutClosed(waitItems, count.Closed)

	nodes, edges := g.Recorded()
	first, err := st.RecordGraph(nodes, edges, now)
	if err == nil {
		g.Stamp(first)
	}
	count.MarkGraph(g) // after RecordGraph: open is only true for this tick
	return g, sources, waitItems, outcomeItems, err
}

// Writer rewrites the snapshot file from its inputs.
type Writer struct {
	Store  *store.Store
	Path   string // snapshot.json
	Tick   time.Duration
	Config func() pricing.Config
	Procs  func() ([]sysmon.ProcessGroupSample, error)
	Graph  *GraphReaders    // nil: device node only
	Now    func() time.Time // nil: time.Now
	// Status is updated on every lock attempt and write (nil: not tracked).
	Status *Status
	// MeterDir is the folder of the session meter files ("znd meter write").
	// Empty reads none, and the snapshot has no meter key.
	MeterDir string

	folders live.StartFolders // the starting folder per session of Store
	last    agentcount.Tick   // the newest tick whose store reads worked
	// Started is when the process started, for the first-write log line
	// (zero: when Run began).
	Started time.Time

	kick chan struct{} // made by Run; Kick sends on it

	// The ended runs are read over the whole store, so once a minute is enough.
	// endedOff are the switches they were read with.
	ended    []live.RecentUnattended
	endedAt  time.Time
	endedOff []string
}

const (
	endedWindow = 24 * time.Hour
	endedEvery  = time.Minute
	endedCap    = 50
)

// endedRuns lists the unattended runs that ended in the last 24 hours and are
// past the running window, newest first. A failed read keeps the last list.
func (w *Writer) endedRuns(cfg *pricing.Config, now time.Time) []live.RecentUnattended {
	off := w.Store.HiddenAgents()
	if !w.endedAt.IsZero() && slices.Equal(off, w.endedOff) && now.Sub(w.endedAt) >= 0 && now.Sub(w.endedAt) < endedEvery {
		return w.ended
	}
	to := now.Add(-time.Duration(cfg.RunningWindowSeconds()) * time.Second)
	runs, err := live.UnattendedRuns(w.Store, cfg, now.Add(-endedWindow), to)
	if err != nil {
		log.Println("snapshot: ended runs:", err)
		return w.ended
	}
	w.ended, w.endedAt, w.endedOff = runs[:min(len(runs), endedCap)], now, off
	return w.ended
}

// Run is the writer loop. Every w.Tick, a process that does not hold lock
// tries to take it; the one that holds it writes with Once and logs a write
// error. A dead owner's lock is free at the next tick, so another process
// takes over there. A Foreman change (watchForeman) or Kick runs the same
// step at once, with a fresh Foreman read. Run returns when stop closes (a
// nil stop never does), releasing the lock.
func (w *Writer) Run(lock *Lock, exe string, stop <-chan struct{}) {
	started := w.Started
	if started.IsZero() {
		started = time.Now()
	}
	wrote := false
	defer lock.Release()
	ticker := time.NewTicker(w.Tick)
	defer ticker.Stop()
	// Both exes run this loop and burnmon.exe may hold the lock, so the
	// Foreman watch lives here and not in BurnMon Dev alone.
	w.kick = make(chan struct{}, 1)
	if stopWatch := w.watchForeman(); stopWatch != nil {
		defer stopWatch()
	}
	// The first attempt and write run before the first ticker wait, so a
	// fresh window does not show the old file for a whole tick.
	for {
		if !lock.Held() {
			if ok, err := lock.TryAcquire(exe); err != nil {
				log.Println("snapshot: lock failed:", err)
				w.Status.setLockError(err)
			} else if ok {
				log.Println("snapshot: this process writes the snapshot")
			} else {
				w.Status.setOther(ReadOwner(lock.Path()))
			}
		}
		if lock.Held() {
			if err := w.Once(); err != nil {
				log.Println("snapshot: write failed:", err)
				w.Status.setFailed(err)
			} else {
				w.Status.setWrote(time.Now())
				if !wrote {
					wrote = true
					log.Printf("snapshot: first write %d ms after start", time.Since(started).Milliseconds())
				}
			}
		}
		select {
		case <-stop:
			return
		case <-ticker.C:
		case <-w.kick:
			w.Graph.forceForeman()
		}
	}
}

// eventsFrom returns the events at or after from, in the given order (events are sorted oldest first, so this is a
// suffix). The result never aliases the caller's slice, so a later append cannot change the 5 h series.
func eventsFrom(events []schema.Event, from time.Time) []schema.Event {
	i := sort.Search(len(events), func(i int) bool { return !events[i].At.Before(from) })
	return append([]schema.Event{}, events[i:]...)
}

// Once builds one tick's snapshot from the store and the process sampler and
// writes it to w.Path. A failing input does not stop the write: the file
// then carries that source as not ok with its error, so a reader sees the
// fault instead of silence. Only a failed file write is returned. A nil
// w.Graph leaves the relation graph's own sources out (the graph then has
// only the device node).
func (w *Writer) Once() error {
	st, gr := w.Store, w.Graph
	cfg := w.Config()
	nowFn := w.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn()
	stamp := now.UTC().Format(time.RFC3339)
	storeSrc := snapshot.Source{Name: "store", OK: true, ReadAt: stamp}
	sysSrc := snapshot.Source{Name: "sysmon", OK: true, ReadAt: stamp}

	// The process walk runs first: the agent count asks which processes live now.
	groups, perr := w.Procs()
	if perr != nil {
		sysSrc.OK, sysSrc.Error = false, perr.Error()
	}
	var machine agentcount.Machine
	var procsAt time.Time
	if gr != nil {
		machine, procsAt = gr.machine()
		if st.Hidden("claude-code") {
			machine.Pids = nil // Claude Code's own list of open sessions
		}
		if perr != nil {
			machine.Procs = nil // rows of an older walk do not say what lives now
		}
	}

	var snap live.Snapshot
	var tick agentcount.Tick
	var sparkEvents []schema.Event // run B43: the last 5 h for burn_spark; nil leaves the field out
	// One read of the last 5 h (the longer window); the 30 minute chart window is cut from it, oldest first (B43.3 F3).
	wide, err := st.EventsSince(now.Add(-snapshot.SparkWindow))
	var events []schema.Event
	if err == nil {
		events = eventsFrom(wide, now.Add(-live.ChartWindow))
	}
	if err != nil {
		storeSrc.OK, storeSrc.Error = false, err.Error()
	} else {
		snap = live.BuildSnapshot(events, &cfg, now)
		if err := live.ApplySessionTotals(snap.Sessions, st, &cfg); err != nil {
			storeSrc.OK, storeSrc.Error = false, err.Error()
		}
		if err := live.ApplyStages(snap.Sessions, st, now); err != nil {
			storeSrc.OK, storeSrc.Error = false, err.Error()
		}
		if tick, err = agentcount.Gather(st, &cfg, now, events, &snap, machine, &w.folders); err != nil {
			storeSrc.OK, storeSrc.Error = false, err.Error()
		}
		sparkEvents = wide
	}
	if storeSrc.OK {
		w.last = tick
	} else if len(tick.Sessions) == 0 {
		tick = w.last // the count asks the processes about the sessions known so far
	}

	sources := []snapshot.Source{storeSrc, sysSrc}
	g := graph.Build(graph.Input{Now: now})
	waitItems, outcomeItems := []waits.Item{}, []waits.Item{}
	var count agentcount.Result
	decide := func(g graph.Graph) agentcount.Result {
		count = tick.Decide(now, time.Duration(cfg.RunningWindowSeconds()*float64(time.Second)), g, machine, &snap)
		return count
	}
	if gr == nil {
		decide(graph.Build(graph.Input{Now: now, Sessions: tick.Sessions}))
	} else {
		var more []snapshot.Source
		var rerr error
		g, more, waitItems, outcomeItems, rerr = gr.buildGraph(st, tick.Sessions, machine, procsAt, decide, events, now, stamp)
		if rerr != nil && sources[0].OK {
			sources[0].OK, sources[0].Error = false, "record graph: "+rerr.Error()
		}
		sources = append(sources, more...)
	}

	agentSessions := gr.agentSessions()
	if st.Hidden("claude-code") {
		agentSessions = nil
	}
	return snapshot.Write(w.Path, snapshot.Build(snapshot.Input{
		EndedRuns: w.endedRuns(&cfg, now),
		OffLine:   toolswitch.OffLine(st.HiddenAgents()),

		Now:         now,
		TickSeconds: int(w.Tick / time.Second),
		FXUSDEUR:    cfg.FXUSDEUR,
		Live:        snap,
		Sources:     sources,
		Processes:   groups,
		Graph:       g,

		WaitItems:    waitItems,
		OutcomeItems: outcomeItems,

		AgentSessions: agentSessions,
		AgentView:     gr.agentViewStatus(),

		SessionsList:  tick.Rows,
		SessionCounts: live.CountSessions(tick.Rows, now, cfg.RunningWindowSeconds()),
		Agents:        &count,
		OpenSessions:  tick.Open,

		Meter:       readMeter(w.MeterDir, now),
		SparkEvents: sparkEvents,
	}))
}

// readMeter reads the meter folder, or nothing when no folder is set.
func readMeter(dir string, now time.Time) *meter.Block {
	if dir == "" {
		return nil
	}
	return meter.Read(dir, now)
}
