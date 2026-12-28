package machine

import (
	"math"
	"sort"
	"strings"
	"time"

	"burnmon/internal/rules"
)

// The three lane kinds of version 1 (spec step 6). The words live in statewords.MachineWords as well.
const (
	KindNight   = "night lane"
	KindTest    = "test run"
	KindBrowser = "headless browser"
)

const (
	noOwner    = "no owner known"
	labelChars = 40
	oldLane    = 12 * time.Hour
)

// Lane is one process group that runs without a window of its own. Only the --name value of a night lane
// leaves this package as Label, cut at 40 characters; a wall match shows the wall name and no label.
type Lane struct {
	Kind      string  `json:"kind"`
	Label     string  `json:"label"`
	Private   bool    `json:"private"`
	Wall      string  `json:"wall,omitempty"`
	Owner     string  `json:"owner"`
	PID       int32   `json:"pid"`
	StartedAt string  `json:"started_at"`
	CPUCores  float64 `json:"cpu_cores"`
	MemMB     float64 `json:"mem_mb"`
	Verdict   string  `json:"verdict"`
	// StopSnippet is the text of a hand step that stops this lane. znd fills it in; this package never runs it.
	StopSnippet string `json:"stop_snippet,omitempty"`
}

// tokens splits a command line on spaces, keeping a double-quoted part together without its quotes.
func tokens(cmd string) []string {
	var out []string
	var cur strings.Builder
	quoted, any := false, false
	for _, r := range cmd {
		switch {
		case r == '"':
			quoted, any = !quoted, true
		case (r == ' ' || r == '\t') && !quoted:
			if any {
				out = append(out, cur.String())
				cur.Reset()
				any = false
			}
		default:
			cur.WriteRune(r)
			any = true
		}
	}
	if any {
		out = append(out, cur.String())
	}
	return out
}

func hasFlag(toks []string, flag string) bool {
	for _, a := range toks {
		if a == flag || strings.HasPrefix(a, flag+"=") {
			return true
		}
	}
	return false
}

// kindOf is the lane rule (row M6): a claude started with -p or --print, go test and the test binaries,
// a browser started headless. A process whose command line cannot be read is no lane, except a
// headless_shell found by its name. label is the --name value of a night lane, "unnamed" without one.
func kindOf(p Proc) (kind, label string) {
	name := strings.ToLower(p.Name)
	base := strings.TrimSuffix(name, ".exe")
	if strings.HasPrefix(name, "headless_shell") {
		return KindBrowser, ""
	}
	if strings.TrimSpace(p.Cmdline) == "" {
		return "", ""
	}
	toks := tokens(p.Cmdline)
	switch {
	case base == "claude" && (hasFlag(toks, "-p") || hasFlag(toks, "--print")):
		label = "unnamed"
		for i, a := range toks {
			switch {
			case a == "--name" && i+1 < len(toks):
				label = toks[i+1]
			case strings.HasPrefix(a, "--name="):
				label = strings.TrimPrefix(a, "--name=")
			}
		}
		if r := []rune(label); len(r) > labelChars {
			label = string(r[:labelChars])
		}
		return KindNight, label
	case base == "go" && len(toks) > 1 && toks[1] == "test", strings.HasSuffix(base, ".test"):
		return KindTest, ""
	case hasFlag(toks, "--headless"):
		return KindBrowser, ""
	}
	return "", ""
}

func wallOf(walls []rules.Wall, text string) string {
	low := strings.ToLower(text)
	for _, w := range walls {
		for _, t := range w.Terms {
			if t != "" && strings.Contains(low, strings.ToLower(t)) {
				return w.Name
			}
		}
	}
	return ""
}

// lanesOf finds the lane roots, sums each lane's load over the processes below it, names the owner and
// sorts by cores. It returns at most MaxLanes lanes and the real total.
func lanesOf(in Input, cfg Config) ([]Lane, int) {
	byPID := make(map[int32]*Proc, len(in.Procs))
	children := map[int32][]int32{}
	for i := range in.Procs {
		p := &in.Procs[i]
		byPID[p.PID] = p
		if p.PPID != p.PID {
			children[p.PPID] = append(children[p.PPID], p.PID)
		}
	}
	kind := map[int32]string{}
	label := map[int32]string{}
	for i := range in.Procs {
		p := &in.Procs[i]
		if k, l := kindOf(*p); k != "" {
			kind[p.PID], label[p.PID] = k, l
		}
	}
	// A matching process whose parent matches the same kind belongs to the parent's lane.
	rootOf := func(pid int32) int32 {
		seen := map[int32]bool{pid: true}
		for {
			par, ok := byPID[byPID[pid].PPID]
			if !ok || kind[par.PID] != kind[pid] || seen[par.PID] {
				return pid
			}
			seen[par.PID] = true
			pid = par.PID
		}
	}
	roots := map[int32]bool{}
	for pid := range kind {
		roots[rootOf(pid)] = true
	}

	var lanes []Lane
	for pid := range roots {
		p := byPID[pid]
		cpu, mem := 0.0, 0.0
		seen := map[int32]bool{}
		var walk func(id int32)
		walk = func(id int32) {
			if seen[id] {
				return
			}
			seen[id] = true
			q := byPID[id]
			cpu += q.CPUPct
			mem += q.MemMB
			for _, c := range children[id] {
				if !roots[c] {
					walk(c)
				}
			}
		}
		walk(pid)
		l := Lane{Kind: kind[pid], Label: label[pid], PID: pid, Owner: ownerOf(byPID, pid),
			CPUCores: math.Round(cpu) / 100, MemMB: math.Round(mem*10) / 10, Verdict: OK}
		if !p.Started.IsZero() {
			l.StartedAt = p.Started.UTC().Format(time.RFC3339)
			if cfg.Now.Sub(p.Started) > oldLane {
				l.Verdict = Watch
			}
		}
		if l.Kind == KindBrowser && l.Owner == noOwner {
			l.Verdict = Watch
		}
		if w := wallOf(cfg.Walls, l.Label); l.Kind == KindNight && (w != "" || cfg.WallsError != "") {
			l.Private, l.Wall, l.Label = true, w, ""
		}
		lanes = append(lanes, l)
	}
	sort.Slice(lanes, func(i, j int) bool {
		if lanes[i].CPUCores != lanes[j].CPUCores {
			return lanes[i].CPUCores > lanes[j].CPUCores
		}
		return lanes[i].PID < lanes[j].PID
	})
	total := len(lanes)
	if total > MaxLanes {
		lanes = lanes[:MaxLanes]
	}
	if lanes == nil {
		lanes = []Lane{}
	}
	return lanes, total
}

// ownerOf is the nearest ancestor that Classify named, else "no owner known".
func ownerOf(byPID map[int32]*Proc, pid int32) string {
	seen := map[int32]bool{pid: true}
	for {
		par, ok := byPID[byPID[pid].PPID]
		if !ok || seen[par.PID] {
			return noOwner
		}
		if par.Owner != "" {
			return par.Owner
		}
		seen[par.PID] = true
		pid = par.PID
	}
}
