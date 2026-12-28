// Package machine is the read side of the Machine and Lanes panel: ten checks for Windows (W1 to W10), six
// for the Mac (D1 to D6) and the lanes that hold the machine. Evaluate is pure: it turns one Input into a
// Report, so every check runs on fixtures. Collect (collect.go) fills an Input from the real machine, on top
// of internal\sysmon, and starts nothing that changes the machine. The command line of a process is read
// for matching only and never leaves this package.
package machine

import (
	"fmt"
	"math"
	"strings"
	"time"

	"burnmon/internal/rules"
	"burnmon/internal/settings"
	"burnmon/internal/sysmon"
)

// The four verdicts of a check (spec step 3). The words live in statewords.MachineWords as well.
const (
	OK          = "ok"
	Watch       = "watch"
	Critical    = "critical"
	NotMeasured = "not measured"
)

// MaxLanes is the most lanes one report lists. LaneTotal keeps the real count.
const MaxLanes = 200

const macNote = "built, not run on a Mac"

// Proc is one process of the list, for the lanes and for W4. Owner is the harness name Classify gave it
// ("" when it has none). Cmdline is for matching only and is never written.
type Proc struct {
	PID, PPID int32
	Name      string
	Cmdline   string
	Started   time.Time
	CPUPct    float64 // percent of one core
	MemMB     float64
	Owner     string
}

// Input is everything one report is made from. A counter that could not be read has its Read flag false
// (or -1 in the Sample, as sysmon does), and its check then reads "not measured".
type Input struct {
	OS   string // "windows" or "darwin"
	Full bool   // the slow checks ran

	Sample     sysmon.Sample
	SampleRead bool

	CommitPct  float64 // commit charge against RAM, percent
	CommitRead bool
	CommitWhy  string

	UptimeDays float64
	UptimeRead bool

	Procs     []Proc
	ProcCount int
	ProcsRead bool

	Crashes   map[string]int // service crash events (7031) in 24 h, per service
	CrashRead bool
	CrashWhy  string
	// CrashTotal is how many crash events the log holds; the per-service counts read at most the newest 5000.
	CrashTotal int

	PowerRead  bool
	OnBattery  bool
	PowerSaver bool
	PlanName   string
	PowerWhy   string

	GPUNames    []string
	GPUsRead    bool
	GPUPref     int // Windows per-app choice for herdr-app.exe: 0 Windows decides, 1 power saving, 2 high performance
	GPUPrefRead bool
}

// Config is what the verdicts need besides the readings: the lines of the checks, the scanner process
// names, the walls and the clock.
type Config struct {
	Limits   map[string]settings.MachineLimit
	Scanners []string
	Walls    []rules.Wall
	// WallsError is set when the walls could not be read: every lane label is then hidden.
	WallsError string
	Now        time.Time
}

// Check is one row of the panel. Value is 0 when the check is not measured.
type Check struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Verdict      string  `json:"verdict"`
	Value        float64 `json:"value"`
	Unit         string  `json:"unit"`
	WatchAt      float64 `json:"threshold_watch"`
	CriticalAt   float64 `json:"threshold_critical"`
	Source       string  `json:"source"`
	Detail       string  `json:"detail"`
	FixSnippetID string  `json:"fix_snippet_id"`
	Subject      string  `json:"subject,omitempty"` // the service of W5, for its fix snippet
}

// Report is the document of znd machine --json.
type Report struct {
	OS        string  `json:"os"`
	ReadAt    string  `json:"read_at"`
	Full      bool    `json:"full"`
	Verdict   string  `json:"verdict"`
	Worst     string  `json:"worst"`
	Checks    []Check `json:"checks"`
	Lanes     []Lane  `json:"lanes"`
	LaneTotal int     `json:"lane_total"`
	// WallsError is Config.WallsError.
	WallsError string `json:"walls_error,omitempty"`
}

// Evaluate makes the report: the checks of the OS of the input, the verdict on top, and the lanes.
func Evaluate(in Input, cfg Config) Report {
	r := Report{OS: in.OS, ReadAt: cfg.Now.UTC().Format(time.RFC3339), Full: in.Full, WallsError: cfg.WallsError}
	if in.OS == "darwin" {
		r.Checks = macChecks(in, cfg)
	} else {
		r.Checks = windowsChecks(in, cfg)
	}
	r.Verdict, r.Worst = verdictOf(r.Checks)
	r.Lanes, r.LaneTotal = lanesOf(in, cfg)
	return r
}

// verdictOf: the worst check wins, critical above watch above ok, ties by order. When no check is measured
// the verdict is "not measured", never "ok".
func verdictOf(checks []Check) (verdict, worst string) {
	rank := map[string]int{OK: 0, Watch: 1, Critical: 2}
	best, measured := -1, false
	for _, c := range checks {
		rk, ok := rank[c.Verdict]
		if !ok {
			continue
		}
		measured = true
		if rk > best {
			best, worst = rk, c.ID
		}
	}
	if !measured {
		return NotMeasured, ""
	}
	switch best {
	case 2:
		return Critical, worst
	case 1:
		return Watch, worst
	}
	return OK, ""
}

func (c Config) limit(id string) settings.MachineLimit {
	if l, ok := c.Limits[id]; ok {
		return l
	}
	return settings.MachineLimit{}
}

// grade turns a value into a verdict. Pressure counts from its line ("watch from 60"); the others count
// above it, and the disk free checks under it (spec step 3).
func grade(id string, v float64, l settings.MachineLimit) string {
	if settings.LowerIsWorse(id) {
		switch {
		case v < l.Critical:
			return Critical
		case v < l.Watch:
			return Watch
		}
		return OK
	}
	inclusive := id == "W1" || id == "D1"
	over := func(line float64) bool {
		if inclusive {
			return v >= line
		}
		return v > line
	}
	switch {
	case over(l.Critical):
		return Critical
	case over(l.Watch):
		return Watch
	}
	return OK
}

func numeric(id, name, unit, source string, cfg Config) Check {
	l := cfg.limit(id)
	return Check{ID: id, Name: name, Unit: unit, Source: source, WatchAt: l.Watch, CriticalAt: l.Critical}
}

func notMeasured(c Check, why string) Check {
	c.Verdict, c.Value, c.Detail = NotMeasured, 0, why
	return c
}

func measured(c Check, v float64, detail string, cfg Config) Check {
	c.Value, c.Detail = round2(v), detail
	c.Verdict = grade(c.ID, v, cfg.limit(c.ID))
	return c
}

// crashReadStop is the reason a System event log read must not count, or "" when the read ended at the end
// of the list (ERROR_NO_MORE_ITEMS, 259). Any other stop, a 2 s timeout included, would undercount W5.
func crashReadStop(errno uintptr) string {
	if errno == 259 {
		return ""
	}
	return fmt.Sprintf("the System event log read stopped early (error %d), so W5 would undercount", errno)
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func pressure(id string, in Input, cfg Config, source string) Check {
	c := numeric(id, "Pressure", "score", source, cfg)
	if !in.SampleRead {
		return notMeasured(c, "the machine counters could not be read")
	}
	score := sysmon.PressureScore(in.Sample)
	return measured(c, float64(score), "score 0 to 100 from CPU, run queue, disk latency, memory and GPU load; one run costs up to 0.8 CPU s, so the panel reads again only every 60 s, and a second Herdr window pays its own run", cfg)
}

// diskFree reports the drive with the least free space.
func diskFree(id string, in Input, cfg Config, source string) Check {
	c := numeric(id, "Disk free", "percent free", source, cfg)
	if !in.SampleRead || len(in.Sample.Disks) == 0 {
		return notMeasured(c, "no drive could be read")
	}
	least, mount := 101.0, ""
	for _, d := range in.Sample.Disks {
		if free := 100 - d.UsedPercent; free < least {
			least, mount = free, d.Mount
		}
	}
	return measured(c, least, "least free: drive "+mount, cfg)
}

func uptime(id string, in Input, cfg Config, source string) Check {
	c := numeric(id, "Days since restart", "days", source, cfg)
	if !in.UptimeRead {
		return notMeasured(c, "the uptime could not be read")
	}
	return measured(c, in.UptimeDays, "a restart clears leaked memory and pending updates", cfg)
}

func procCount(id string, in Input, cfg Config, source string) Check {
	c := numeric(id, "Process count", "processes", source, cfg)
	if !in.ProcsRead {
		return notMeasured(c, "the process list could not be read")
	}
	return measured(c, float64(in.ProcCount), "processes running now", cfg)
}

const slowNote = "slow check: it runs in the full form, znd machine --json --full"

func windowsChecks(in Input, cfg Config) []Check {
	var out []Check
	out = append(out, pressure("W1", in, cfg, "znd machine, PDH counters and CPU, memory, disk and GPU load, two readings 1 s apart"))

	w2 := numeric("W2", "Memory committed", "percent of RAM", "znd machine, Windows commit charge against RAM", cfg)
	if !in.CommitRead {
		out = append(out, notMeasured(w2, orDefault(in.CommitWhy, "the commit charge could not be read")))
	} else {
		out = append(out, measured(w2, in.CommitPct, "commit charge against installed RAM; above 100 percent the machine pages", cfg))
	}

	w3 := numeric("W3", "Hard faults", "pages per s", "znd machine, PDH Memory Pages Input/sec", cfg)
	if !in.SampleRead || in.Sample.HardFaults < 0 {
		out = append(out, notMeasured(w3, "the hard fault counter could not be read"))
	} else {
		out = append(out, measured(w3, in.Sample.HardFaults, "pages read from disk per second", cfg))
	}

	out = append(out, scanner(in, cfg))

	out = append(out, crashLoop(in, cfg))
	out = append(out, diskFree("W6", in, cfg, "znd machine, fixed drives"))
	out = append(out, uptime("W7", in, cfg, "znd machine, Windows uptime"))
	out = append(out, procCount("W8", in, cfg, "znd machine, the process list"))
	out = append(out, power("W9", "Power", in, cfg, "znd machine, power source and active plan"))
	if w10, ok := herdrGPU(in, cfg); ok {
		out = append(out, w10)
	}
	return out
}

func orDefault(s, d string) string {
	if s != "" {
		return s
	}
	return d
}

func scanner(in Input, cfg Config) Check {
	c := numeric("W4", "Security scanner at rest", "cores", "znd machine, process list and the names in znd.json machine_scanners", cfg)
	if len(cfg.Scanners) == 0 {
		return notMeasured(c, "no scanner process names: add them to machine_scanners in znd.json")
	}
	if !in.ProcsRead {
		return notMeasured(c, "the process list could not be read")
	}
	names := map[string]bool{}
	for _, n := range cfg.Scanners {
		names[strings.ToLower(n)] = true
	}
	var pct float64
	for _, p := range in.Procs {
		if names[strings.ToLower(p.Name)] {
			pct += p.CPUPct
		}
	}
	return measured(c, pct/100, "summed CPU of the scanner processes in znd.json machine_scanners", cfg)
}

func crashLoop(in Input, cfg Config) Check {
	c := numeric("W5", "Service crash loop", "events in 24 h", "znd machine --full, System event log, event 7031", cfg)
	if !in.Full {
		return notMeasured(c, slowNote)
	}
	if !in.CrashRead {
		return notMeasured(c, orDefault(in.CrashWhy, "the System event log could not be read"))
	}
	worst, count := "", 0
	for svc, n := range in.Crashes {
		if n > count || (n == count && svc < worst) {
			worst, count = svc, n
		}
	}
	d := "no service crash events in 24 h"
	if count > 0 {
		d = fmt.Sprintf("most crashes: %s, %d times in 24 h", worst, count)
		if read := sumCounts(in.Crashes); in.CrashTotal > read {
			d += fmt.Sprintf(" (counted over the newest %d of %d events)", read, in.CrashTotal)
		}
	}
	c = measured(c, float64(count), d, cfg)
	if c.Verdict != OK {
		c.FixSnippetID, c.Subject = "W5", worst
	}
	return c
}

func sumCounts(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

// power: watch on battery or on the power saver plan. It has no numeric line.
func power(id, name string, in Input, cfg Config, source string) Check {
	c := Check{ID: id, Name: name, Unit: "1 = watch", Source: source}
	if id == "W9" && !in.Full {
		return notMeasured(c, slowNote)
	}
	if !in.PowerRead {
		return notMeasured(c, orDefault(in.PowerWhy, "the power state could not be read"))
	}
	src := "AC power"
	if in.OnBattery {
		src = "on battery"
	}
	d := src
	if in.PlanName != "" {
		d += ", plan " + in.PlanName
	}
	if in.OnBattery || in.PowerSaver {
		c.Verdict, c.Value = Watch, 1
		if id == "W9" {
			c.FixSnippetID = "W9"
		}
	} else {
		c.Verdict = OK
	}
	c.Detail = d
	return c
}

// herdrGPU is W10. It exists only with two GPUs; the quick form leaves it as a slow placeholder.
func herdrGPU(in Input, cfg Config) (Check, bool) {
	c := Check{ID: "W10", Name: "Herdr on the slow GPU", Unit: "GpuPreference", Source: "znd machine --full, GPU names and the per-app GPU choice of the current user"}
	if !in.Full {
		return notMeasured(c, slowNote), true
	}
	if !in.GPUsRead {
		return notMeasured(c, "the GPU names could not be read"), true
	}
	if len(in.GPUNames) < 2 {
		return c, false
	}
	if !in.GPUPrefRead {
		return notMeasured(c, "the per-app GPU choice could not be read"), true
	}
	c.Value = float64(in.GPUPref)
	if in.GPUPref == 2 {
		c.Verdict, c.Detail = OK, "herdr-app.exe runs on the high performance GPU"
		return c, true
	}
	c.Verdict = Watch
	c.FixSnippetID = "W10"
	c.Detail = "herdr-app.exe has no high performance GPU choice (" + fmt.Sprint(len(in.GPUNames)) + " GPUs), so Windows may draw it on the slow one"
	return c, true
}

func macChecks(in Input, cfg Config) []Check {
	var out []Check
	d1 := pressure("D1", in, cfg, "znd machine, the sysmon sampler of the Mac, "+macNote)
	out = append(out, d1)

	d2 := numeric("D2", "Swap used", "percent of RAM", "znd machine, swap against RAM, "+macNote, cfg)
	if !in.SampleRead || in.Sample.MemTotalMB <= 0 {
		out = append(out, notMeasured(d2, "swap or RAM could not be read"))
	} else {
		out = append(out, measured(d2, 100*in.Sample.SwapUsedMB/in.Sample.MemTotalMB, "swap in use against installed RAM", cfg))
	}

	out = append(out, diskFree("D3", in, cfg, "znd machine, drives, "+macNote))
	out = append(out, uptime("D4", in, cfg, "znd machine, uptime, "+macNote))
	out = append(out, procCount("D5", in, cfg, "znd machine, the process list, "+macNote))
	out = append(out, power("D6", "Power", in, cfg, "znd machine, power source, "+macNote))
	return out
}
