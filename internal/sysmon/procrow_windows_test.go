//go:build windows

package sysmon

import (
	"os"
	"testing"
	"time"
)

// Run B8: a ProcRow carries the process's own CPU and memory, for the lanes of the Machine panel.
func TestProcRowsCarryCPUAndMemory(t *testing.T) {
	ps := NewProcessSampler()
	if _, err := ps.Tick(false); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	if _, err := ps.Tick(false); err != nil {
		t.Fatal(err)
	}
	rows, _ := ps.Procs()
	self := int32(os.Getpid())
	for _, r := range rows {
		if r.PID == self {
			if r.MemMB <= 0 {
				t.Errorf("own row MemMB = %v, want above 0", r.MemMB)
			}
			if r.CPUPct < 0 {
				t.Errorf("own row CPUPct = %v, want 0 or more", r.CPUPct)
			}
			return
		}
	}
	t.Error("own process not in the rows")
}
