package machine

import (
	"runtime"
	"testing"
	"time"
)

// Run B8: Collect reads the real machine with two readings 1 s apart. This is a smoke test: it reads, it
// changes nothing, and it checks only that what it reads is plausible.
func TestCollectReadsThisMachine(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the Windows readers are the ones measured in run B8")
	}
	start := time.Now()
	in := Collect(true)
	if d := time.Since(start); d > 90*time.Second {
		t.Errorf("one full collect took %v", d)
	}
	if in.OS != "windows" || !in.Full {
		t.Errorf("os %q full %v", in.OS, in.Full)
	}
	if !in.SampleRead || !in.ProcsRead || in.ProcCount < 20 {
		t.Errorf("sample %v procs %v count %d", in.SampleRead, in.ProcsRead, in.ProcCount)
	}
	if !in.CommitRead || in.CommitPct <= 0 {
		t.Errorf("commit read %v pct %v (%s)", in.CommitRead, in.CommitPct, in.CommitWhy)
	}
	if !in.UptimeRead || in.UptimeDays <= 0 {
		t.Errorf("uptime read %v days %v", in.UptimeRead, in.UptimeDays)
	}
	if !in.PowerRead {
		t.Errorf("power not read: %s", in.PowerWhy)
	}
	for _, p := range in.Procs {
		if p.PID == 0 && p.Name == "" {
			t.Error("a process row has no identity")
		}
	}
	rep := Evaluate(in, Config{Limits: limits(), Now: time.Now()})
	if rep.Verdict == "" {
		t.Error("no verdict")
	}
	t.Logf("verdict %s worst %q, %d checks, %d lanes (%d procs, uptime %.1f d)", rep.Verdict, rep.Worst, len(rep.Checks), rep.LaneTotal, in.ProcCount, in.UptimeDays)
}

func TestCollectQuickSkipsTheSlowReads(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows readers")
	}
	in := Collect(false)
	if in.Full || in.CrashRead || in.GPUsRead || in.PowerRead {
		t.Errorf("the quick form read a slow source: full %v crash %v gpus %v power %v", in.Full, in.CrashRead, in.GPUsRead, in.PowerRead)
	}
}
