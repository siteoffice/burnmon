package machine

import (
	"strings"
	"testing"
	"time"

	"burnmon/internal/settings"
	"burnmon/internal/statewords"
	"burnmon/internal/sysmon"
)

// Run B8, turn B8.2: the checks of the Machine and Lanes panel, each on fixtures (spec step 3 and 4).

var t0 = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func limits() map[string]settings.MachineLimit {
	return settings.MachineThresholds("", "")
}

func cfg() Config { return Config{Limits: limits(), Now: t0} }

// healthy is a Windows machine with nothing wrong and every counter read.
func healthy() Input {
	return Input{
		OS: "windows", Full: true,
		Sample: sysmon.Sample{CPUPct: 5, Cores: make([]float64, 8), CPUQueue: 0, CPUPerfPct: 100, DiskQueueLen: 0,
			DiskLatMs: 1, HardFaults: 10, MemUsedMB: 8000, MemTotalMB: 32000, GPUPct: -1,
			SwapUsedMB: 0, SwapTotalMB: 4000,
			Disks: []sysmon.DiskSample{{Mount: "C:", System: true, UsedPercent: 50, FreeGB: 100, TotalGB: 200}}},
		SampleRead: true,
		CommitPct:  60, CommitRead: true,
		UptimeDays: 1, UptimeRead: true,
		ProcCount: 100, ProcsRead: true,
		Crashes: map[string]int{}, CrashRead: true,
		PowerRead: true, PlanName: "Balanced",
		GPUNames: []string{"GPU A", "GPU B"}, GPUsRead: true, GPUPref: 2, GPUPrefRead: true,
	}
}

func check(t *testing.T, r Report, id string) Check {
	t.Helper()
	for _, c := range r.Checks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("check %s missing from %v", id, ids(r))
	return Check{}
}

func ids(r Report) []string {
	var out []string
	for _, c := range r.Checks {
		out = append(out, c.ID)
	}
	return out
}

func TestHealthyWindowsMachineReadsOkOnEveryCheck(t *testing.T) {
	r := Evaluate(healthy(), cfg())
	if got := strings.Join(ids(r), ","); got != "W1,W2,W3,W4,W5,W6,W7,W8,W9,W10" {
		t.Fatalf("checks = %s", got)
	}
	for _, c := range r.Checks {
		want := OK
		if c.ID == "W4" {
			want = NotMeasured // no scanner names in znd.json
		}
		if c.Verdict != want {
			t.Errorf("%s = %q (%s), want %q", c.ID, c.Verdict, c.Detail, want)
		}
	}
	if r.Verdict != OK || r.Worst != "" {
		t.Errorf("verdict %q worst %q, want ok and none", r.Verdict, r.Worst)
	}
	if r.OS != "windows" || !r.Full || r.ReadAt != t0.Format(time.RFC3339) {
		t.Errorf("header os %q full %v read_at %q", r.OS, r.Full, r.ReadAt)
	}
}

func TestEachCheckWatchCriticalAndNotMeasured(t *testing.T) {
	score := sysmon.PressureScore(healthy().Sample)
	cases := []struct {
		id    string
		mut   func(in *Input, c *Config)
		want  string
		wantV float64
	}{
		{"W1", func(in *Input, c *Config) {
			c.Limits["W1"] = settings.MachineLimit{Watch: float64(score), Critical: float64(score) + 10}
		}, Watch, 0},
		{"W1", func(in *Input, c *Config) {
			c.Limits["W1"] = settings.MachineLimit{Watch: float64(score) - 20, Critical: float64(score)}
		}, Critical, 0},
		{"W1", func(in *Input, c *Config) { in.SampleRead = false }, NotMeasured, 0},
		{"W2", func(in *Input, c *Config) { in.CommitPct = 100 }, OK, 100},
		{"W2", func(in *Input, c *Config) { in.CommitPct = 100.5 }, Watch, 100.5},
		{"W2", func(in *Input, c *Config) { in.CommitPct = 150 }, Watch, 150},
		{"W2", func(in *Input, c *Config) { in.CommitPct = 151 }, Critical, 151},
		{"W2", func(in *Input, c *Config) { in.CommitRead = false }, NotMeasured, 0},
		{"W3", func(in *Input, c *Config) { in.Sample.HardFaults = 2001 }, Watch, 2001},
		{"W3", func(in *Input, c *Config) { in.Sample.HardFaults = 10001 }, Critical, 10001},
		{"W3", func(in *Input, c *Config) { in.Sample.HardFaults = -1 }, NotMeasured, 0},
		{"W6", func(in *Input, c *Config) { in.Sample.Disks[0].UsedPercent = 90 }, Watch, 10},
		{"W6", func(in *Input, c *Config) { in.Sample.Disks[0].UsedPercent = 96 }, Critical, 4},
		{"W6", func(in *Input, c *Config) { in.Sample.Disks[0].UsedPercent = 85 }, OK, 15},
		{"W6", func(in *Input, c *Config) { in.Sample.Disks = nil }, NotMeasured, 0},
		{"W7", func(in *Input, c *Config) { in.UptimeDays = 7 }, OK, 7},
		{"W7", func(in *Input, c *Config) { in.UptimeDays = 7.1 }, Watch, 7.1},
		{"W7", func(in *Input, c *Config) { in.UptimeDays = 14.5 }, Critical, 14.5},
		{"W7", func(in *Input, c *Config) { in.UptimeRead = false }, NotMeasured, 0},
		{"W8", func(in *Input, c *Config) { in.ProcCount = 501 }, Watch, 501},
		{"W8", func(in *Input, c *Config) { in.ProcCount = 801 }, Critical, 801},
		{"W8", func(in *Input, c *Config) { in.ProcsRead = false }, NotMeasured, 0},
		{"W5", func(in *Input, c *Config) { in.Crashes = map[string]int{"AudioSrv": 11} }, Watch, 11},
		{"W5", func(in *Input, c *Config) { in.Crashes = map[string]int{"AudioSrv": 11, "Other": 101} }, Critical, 101},
		{"W5", func(in *Input, c *Config) { in.CrashRead = false; in.CrashWhy = "needs rights" }, NotMeasured, 0},
		{"W9", func(in *Input, c *Config) { in.OnBattery = true }, Watch, 1},
		{"W9", func(in *Input, c *Config) { in.PowerSaver = true }, Watch, 1},
		{"W9", func(in *Input, c *Config) { in.PowerRead = false }, NotMeasured, 0},
		{"W10", func(in *Input, c *Config) { in.GPUPref = 0 }, Watch, 0},
		{"W10", func(in *Input, c *Config) { in.GPUPref = 1 }, Watch, 1},
		{"W10", func(in *Input, c *Config) { in.GPUPrefRead = false }, NotMeasured, 0},
		{"W10", func(in *Input, c *Config) { in.GPUsRead = false }, NotMeasured, 0},
	}
	for _, c := range cases {
		in, cf := healthy(), cfg()
		c.mut(&in, &cf)
		got := check(t, Evaluate(in, cf), c.id)
		if got.Verdict != c.want {
			t.Errorf("%s: verdict %q (%s), want %q", c.id, got.Verdict, got.Detail, c.want)
		}
		if c.want != NotMeasured && c.wantV != 0 && got.Value != c.wantV {
			t.Errorf("%s: value %v, want %v", c.id, got.Value, c.wantV)
		}
		if c.want == NotMeasured && got.Detail == "" {
			t.Errorf("%s: a check that is not measured says why", c.id)
		}
	}
}

func TestChecksCarryThresholdsSourceAndFix(t *testing.T) {
	in := healthy()
	in.Crashes = map[string]int{"AudioSrv": 30}
	r := Evaluate(in, cfg())
	w5 := check(t, r, "W5")
	if w5.WatchAt != 10 || w5.CriticalAt != 100 || w5.Unit == "" || w5.Source == "" || w5.Name == "" {
		t.Errorf("W5 fields = %+v", w5)
	}
	if w5.FixSnippetID != "W5" || w5.Subject != "AudioSrv" {
		t.Errorf("W5 fix %q subject %q, want W5 and the service", w5.FixSnippetID, w5.Subject)
	}
	if !strings.Contains(w5.Detail, "AudioSrv") {
		t.Errorf("W5 detail %q names no service", w5.Detail)
	}
	if got := check(t, r, "W2").FixSnippetID; got != "" {
		t.Errorf("W2 has no fix, got %q", got)
	}
	in = healthy()
	in.GPUPref = 0
	if got := check(t, Evaluate(in, cfg()), "W10").FixSnippetID; got != "W10" {
		t.Errorf("W10 watch carries the fix W10, got %q", got)
	}
	if got := check(t, Evaluate(healthy(), cfg()), "W10").FixSnippetID; got != "" {
		t.Errorf("a W10 at ok needs no fix, got %q", got)
	}
}

func TestQuickFormLeavesTheSlowChecksUnmeasured(t *testing.T) {
	in := healthy()
	in.Full = false
	in.Crashes, in.CrashRead = nil, false
	r := Evaluate(in, cfg())
	for _, id := range []string{"W5", "W9", "W10"} {
		c := check(t, r, id)
		if c.Verdict != NotMeasured || !strings.Contains(c.Detail, "full") {
			t.Errorf("%s in the quick form = %q (%s), want not measured and a pointer to the full form", id, c.Verdict, c.Detail)
		}
	}
	if r.Full {
		t.Error("full must be false")
	}
}

func TestW10OnlyWithTwoGPUs(t *testing.T) {
	in := healthy()
	in.GPUNames = []string{"only one"}
	for _, id := range ids(Evaluate(in, cfg())) {
		if id == "W10" {
			t.Error("W10 shows with one GPU")
		}
	}
}

func TestW4ScannerCoresFromTheNameList(t *testing.T) {
	in, cf := healthy(), cfg()
	cf.Scanners = []string{"scan.exe"}
	in.Procs = []Proc{{PID: 1, Name: "Scan.EXE", CPUPct: 60}, {PID: 2, Name: "scan.exe", CPUPct: 30}, {PID: 3, Name: "other.exe", CPUPct: 500}}
	c := check(t, Evaluate(in, cf), "W4")
	if c.Verdict != Watch || c.Value < 0.89 || c.Value > 0.91 {
		t.Errorf("W4 = %q %v, want watch at 0.9 cores", c.Verdict, c.Value)
	}
	in.Procs[0].CPUPct = 130
	if c := check(t, Evaluate(in, cf), "W4"); c.Verdict != Critical {
		t.Errorf("W4 at 1.6 cores = %q, want critical", c.Verdict)
	}
	in.Procs = nil
	if c := check(t, Evaluate(in, cf), "W4"); c.Verdict != OK {
		t.Errorf("W4 with the scanner idle (not running) = %q, want ok", c.Verdict)
	}
	in.ProcsRead = false
	if c := check(t, Evaluate(in, cf), "W4"); c.Verdict != NotMeasured {
		t.Errorf("W4 with no process list = %q, want not measured", c.Verdict)
	}
	cf.Scanners = nil
	in.ProcsRead = true
	c4 := check(t, Evaluate(in, cf), "W4")
	if c4.Verdict != NotMeasured || !strings.Contains(c4.Detail, "machine_scanners") {
		t.Errorf("W4 with no names = %q (%s), want not measured naming machine_scanners", c4.Verdict, c4.Detail)
	}
}

func TestVerdictWorstWinsTiesByOrder(t *testing.T) {
	in := healthy()
	in.CommitPct = 200
	in.Sample.Disks[0].UsedPercent = 99
	in.UptimeDays = 9
	r := Evaluate(in, cfg())
	if r.Verdict != Critical || r.Worst != "W2" {
		t.Errorf("verdict %q worst %q, want critical and W2 (the first of two critical)", r.Verdict, r.Worst)
	}
	in = healthy()
	in.UptimeDays = 9
	r = Evaluate(in, cfg())
	if r.Verdict != Watch || r.Worst != "W7" {
		t.Errorf("verdict %q worst %q, want watch and W7", r.Verdict, r.Worst)
	}
}

func TestAllUnreadIsNotMeasuredNeverOk(t *testing.T) {
	r := Evaluate(Input{OS: "windows"}, cfg())
	if r.Verdict != NotMeasured || r.Worst != "" {
		t.Errorf("verdict %q worst %q, want not measured", r.Verdict, r.Worst)
	}
	for _, c := range r.Checks {
		if c.Verdict == OK {
			t.Errorf("%s reads ok with nothing read", c.ID)
		}
	}
}

func darwinInput() Input {
	return Input{
		OS: "darwin", Full: true,
		Sample: sysmon.Sample{CPUPct: 5, Cores: make([]float64, 8), CPUQueue: -1, CPUPerfPct: -1, DiskQueueLen: -1, DiskLatMs: -1,
			HardFaults: -1, MemUsedMB: 8000, MemTotalMB: 16000, GPUPct: -1, SwapUsedMB: 100, SwapTotalMB: 4000,
			Disks: []sysmon.DiskSample{{Mount: "/", UsedPercent: 40}}},
		SampleRead: true, UptimeDays: 2, UptimeRead: true, ProcCount: 300, ProcsRead: true, PowerRead: true,
	}
}

func TestMacChecksOnFixtures(t *testing.T) {
	r := Evaluate(darwinInput(), cfg())
	if got := strings.Join(ids(r), ","); got != "D1,D2,D3,D4,D5,D6" {
		t.Fatalf("checks = %s, want D1 to D6 only", got)
	}
	for _, c := range r.Checks {
		if c.Verdict != OK {
			t.Errorf("%s = %q (%s), want ok", c.ID, c.Verdict, c.Detail)
		}
	}
	cases := []struct {
		id   string
		mut  func(in *Input)
		want string
	}{
		{"D2", func(in *Input) { in.Sample.SwapUsedMB = 4100 }, Watch},     // 25.6 percent of 16000 MB RAM
		{"D2", func(in *Input) { in.Sample.SwapUsedMB = 12100 }, Critical}, // 75.6 percent
		{"D3", func(in *Input) { in.Sample.Disks[0].UsedPercent = 90 }, Watch},
		{"D3", func(in *Input) { in.Sample.Disks[0].UsedPercent = 96 }, Critical},
		{"D4", func(in *Input) { in.UptimeDays = 8 }, Watch},
		{"D4", func(in *Input) { in.UptimeDays = 15 }, Critical},
		{"D5", func(in *Input) { in.ProcCount = 600 }, Watch},
		{"D5", func(in *Input) { in.ProcCount = 900 }, Critical},
		{"D6", func(in *Input) { in.OnBattery = true }, Watch},
		{"D6", func(in *Input) { in.PowerRead = false }, NotMeasured},
		{"D1", func(in *Input) { in.SampleRead = false }, NotMeasured},
		{"D2", func(in *Input) { in.Sample.SwapTotalMB = 0; in.Sample.MemTotalMB = 0 }, NotMeasured},
	}
	for _, c := range cases {
		in := darwinInput()
		c.mut(&in)
		if got := check(t, Evaluate(in, cfg()), c.id); got.Verdict != c.want {
			t.Errorf("%s: %q (%s), want %q", c.id, got.Verdict, got.Detail, c.want)
		}
	}
	for _, c := range Evaluate(darwinInput(), cfg()).Checks {
		if !strings.Contains(c.Source, "built, not run on a Mac") {
			t.Errorf("%s source %q must say built, not run on a Mac (A-L10)", c.ID, c.Source)
		}
	}
}

func TestPressureScoreIsTheOneOfSysmon(t *testing.T) {
	in := healthy()
	in.Sample.CPUPct = 100
	in.Sample.CPUQueue = 40
	in.Sample.DiskLatMs = 40
	in.Sample.MemUsedMB = 32000
	want := float64(sysmon.PressureScore(in.Sample))
	if got := check(t, Evaluate(in, cfg()), "W1").Value; got != want {
		t.Errorf("W1 value %v, want sysmon.PressureScore %v", got, want)
	}
}

func TestCrashLoopSaysWhenTheLogHoldsMoreThanWasRead(t *testing.T) {
	in := healthy()
	in.Crashes = map[string]int{"AudioSrv": 5000}
	in.CrashTotal = 63675
	d := check(t, Evaluate(in, cfg()), "W5").Detail
	if !strings.Contains(d, "newest 5000 of 63675") {
		t.Errorf("detail %q must say the count covers the newest 5000 of 63675 events", d)
	}
}

func TestMachineWordsHoldEveryVerdictAndLaneKind(t *testing.T) {
	for _, w := range []string{OK, Watch, Critical, NotMeasured, KindNight, KindTest, KindBrowser} {
		if statewords.MachineWords[w] != w {
			t.Errorf("statewords.MachineWords lacks %q", w)
		}
	}
}
