package machine

import (
	"runtime"
	"time"

	"burnmon/internal/sysmon"
)

// filetimeEpoch is the FILETIME of the Unix epoch, in 100 ns ticks.
const filetimeEpoch = 116444736000000000

// Collect reads the real machine: two readings 1 s apart for the rates, the process list, and the native
// counters of the OS. The full form adds the slow sources. Nothing is written and nothing is changed. A
// source that cannot be read leaves its Read flag false, and its check then reads "not measured".
func Collect(full bool) Input {
	in := Input{OS: runtime.GOOS, Full: full, Sample: sysmon.Sample{GPUPct: -1, CPUQueue: -1, CPUPerfPct: -1,
		DiskQueueLen: -1, DiskLatMs: -1, HardFaults: -1}}
	s := sysmon.NewSampler()
	ps := sysmon.NewProcessSampler()
	_, _ = s.Tick()
	_, _ = ps.Tick(false)
	time.Sleep(time.Second)
	sm, err := s.Tick()
	if err == nil {
		in.Sample, in.SampleRead = sm, true
	}
	if _, perr := ps.Tick(false); perr == nil {
		rows, _ := ps.Procs()
		in.ProcsRead = len(rows) > 0
		in.ProcCount = len(rows)
		for _, r := range rows {
			p := Proc{PID: r.PID, PPID: r.PPID, Name: r.Name, Cmdline: r.Cmdline, CPUPct: r.CPUPct, MemMB: r.MemMB}
			if r.CreateTime > filetimeEpoch {
				p.Started = time.Unix(0, (r.CreateTime-filetimeEpoch)*100)
			}
			if r.Harness != "" && r.Harness != sysmon.HarnessOther {
				p.Owner = string(r.Harness)
			}
			in.Procs = append(in.Procs, p)
		}
	}
	native(&in, full)
	return in
}
