// Package agentcount holds the one function that says how many agents there are.
// BurnMon Dev, the snapshot file, "znd live" and the Herdr mods show its numbers;
// no page and no mod counts sessions itself. Definition:
// docs\snapshot_schema.md, "The agent count".
package agentcount

import (
	"strconv"
	"strings"
	"time"

	"burnmon/internal/graph"
)

// States of a session. An open session has exactly one of the first three.
const (
	StateWorking  = "working"
	StateYourTurn = "your_turn"
	StateBlocked  = "blocked"
	StateEnded    = "ended"
)

// EndedWindow is how long after its last turn an ended session is still counted as ended.
const EndedWindow = 30 * time.Minute

// Counts are the numbers every screen shows. Working + YourTurn + Blocked is Open.
type Counts struct {
	Open       int `json:"open"`
	Working    int `json:"working"`
	YourTurn   int `json:"your_turn"`
	Blocked    int `json:"blocked"`
	Ended30Min int `json:"ended_30min"`
	Subagents  int `json:"subagents"`
	// Estimated is how many of Open rest on the last turn and not on a process.
	Estimated int `json:"estimated"`
}

// Machine is what the computer says about running sessions: Claude Code's
// process files and the process walk. The zero value means neither could be read.
type Machine struct {
	Pids   []graph.PidFile
	PidErr error
	// NoPidDir: the folder of the process files does not exist. That is no error, but
	// it says nothing about a Claude session either.
	NoPidDir bool
	Procs    []graph.Proc
	// Unseen reports whether a Claude session belongs to a login without a
	// process file folder, so its last turn decides; nil when there is none.
	Unseen func(sessionID string) bool
}

// ok reports whether both sources were read. An empty walk is a failed one: it
// always sees at least the process that asks.
func (m Machine) ok() bool { return m.PidErr == nil && !m.NoPidDir && len(m.Procs) > 0 }

// Alive lists the process files whose process runs, or nothing without a process
// walk. With a bad folder of one login, Pids holds the files of the other logins.
func (m Machine) Alive() []graph.PidFile {
	if m.NoPidDir || len(m.Procs) == 0 {
		return nil
	}
	return graph.LivePids(m.Pids, m.Procs)
}

// Input is everything Decide joins. Sessions holds every session and subagent with
// a turn in the last 30 minutes, and every session with a live process. Graph is
// the graph built from the same sessions; its "wait" attr says what a session waits for.
type Input struct {
	Now      time.Time
	Window   time.Duration // how long a session without a process counts as open after its last turn
	Sessions []graph.Session
	Graph    graph.Graph
	Machine  Machine
}

// Agent is the verdict on one session or subagent.
type Agent struct {
	State string // one of the four states; empty for a subagent
	// Open is set on a top-level session, Active on a subagent that works for an open one.
	Open, Active bool
	// Estimated: no process could be asked, the last turn decided.
	Estimated bool
	PID       int32
	// Root is the id of the top-level session a subagent works for, empty for a session itself.
	Root string
}

// Result is the count and the verdict per session.
type Result struct {
	Counts Counts
	agents map[string]Agent            // by graph.SessionID
	known  bool                        // Machine was readable, so a Claude session not in agents is closed
	unseen func(sessionID string) bool // Machine.Unseen
}

// Of is the verdict on one session. A session Decide did not see gives the zero Agent.
func (r Result) Of(vendor, id string) Agent { return r.agents[graph.SessionID(vendor, id)] }

func isClaude(vendor, agent string) bool { return vendor == "anthropic" && agent == "claude-code" }

// Decide is the one count.
func Decide(in Input) Result {
	r := Result{agents: map[string]Agent{}, known: in.Machine.ok(), unseen: in.Machine.Unseen}
	pids := map[string]int32{}
	sessions := append([]graph.Session{}, in.Sessions...)
	seen := map[string]bool{}
	for _, s := range sessions {
		seen[graph.SessionID(s.Vendor, s.ID)] = true
	}
	for _, pf := range in.Machine.Alive() {
		id := graph.SessionID("anthropic", pf.SessionID)
		pids[id] = pf.PID
		if !seen[id] { // open, with no turn stored yet
			seen[id] = true
			sessions = append(sessions, graph.Session{Vendor: "anthropic", Agent: "claude-code", ID: pf.SessionID})
		}
	}
	wait := map[string]string{}
	for _, n := range in.Graph.Nodes {
		wait[n.ID] = n.Attrs["wait"]
	}
	within := func(s graph.Session, d time.Duration) bool {
		return !s.LastActivity.IsZero() && in.Now.Truncate(time.Second).Sub(s.LastActivity) <= d
	}

	parent := map[string]string{}
	for _, s := range sessions {
		id := graph.SessionID(s.Vendor, s.ID)
		if s.ParentID != "" {
			parent[id] = graph.SessionID(s.Vendor, s.ParentID)
			continue
		}
		a := Agent{}
		if isClaude(s.Vendor, s.Agent) && r.known && (pids[id] != 0 || !r.isUnseen(s.ID)) {
			a.PID, a.Open = pids[id], pids[id] != 0
		} else if isClaude(s.Vendor, s.Agent) && pids[id] != 0 {
			a.PID, a.Open = pids[id], true
		} else {
			a.Open = within(s, in.Window)
			a.Estimated = a.Open
		}
		if wait[id] == graph.WaitDone {
			a.Open, a.Estimated = false, false
		}
		switch {
		case !a.Open:
			a.State = StateEnded
			if within(s, EndedWindow) {
				r.Counts.Ended30Min++
			}
		case wait[id] == graph.WaitBlocked:
			a.State = StateBlocked
			r.Counts.Blocked++
		case wait[id] == graph.WaitYourTurn:
			a.State = StateYourTurn
			r.Counts.YourTurn++
		default:
			a.State = StateWorking
			r.Counts.Working++
		}
		if a.Open {
			r.Counts.Open++
		}
		if a.Estimated {
			r.Counts.Estimated++
		}
		r.agents[id] = a
	}
	for _, s := range sessions {
		if s.ParentID == "" {
			continue
		}
		id := graph.SessionID(s.Vendor, s.ID)
		root := parent[id]
		for i := 0; i < 8 && parent[root] != ""; i++ {
			root = parent[root]
		}
		a := Agent{Root: strings.TrimPrefix(root, graph.SessionID(s.Vendor, ""))}
		a.Active = r.agents[root].Open && within(s, in.Window) && s.State != "waiting" && s.State != "dormant"
		if a.Active {
			r.Counts.Subagents++
		}
		r.agents[id] = a
	}
	return r
}

// MarkGraph sets attr "open" on every session node and "active" on every subagent
// node, so the agents map draws the sessions that are counted.
func (r Result) MarkGraph(g graph.Graph) {
	for _, n := range g.Nodes {
		a, ok := r.agents[n.ID]
		switch {
		case n.Kind == graph.KindSession:
			n.Attrs["open"] = strconv.FormatBool(a.Open || (!ok && !r.Closed(n.ID)))
		case n.Kind == graph.KindSubagent:
			n.Attrs["active"] = strconv.FormatBool(a.Active)
		}
	}
}

func (r Result) isUnseen(sessionID string) bool { return r.unseen != nil && r.unseen(sessionID) }

// Closed reports whether the wait item or graph node id names a session that is
// not open. Anything that is not a session is never closed, and neither is a
// session BurnMon cannot know about because a source failed.
func (r Result) Closed(id string) bool {
	id = strings.TrimPrefix(id, "canclose:")
	if !strings.HasPrefix(id, "session:") {
		return false
	}
	a, seen := r.agents[id]
	if !seen {
		part := strings.SplitN(id, ":", 3)
		return r.known && !(len(part) == 3 && r.isUnseen(part[2]))
	}
	if a.Root != "" {
		vendor := strings.SplitN(id, ":", 3)[1]
		return !r.Of(vendor, a.Root).Open
	}
	return !a.Open
}
