//go:build darwin

package machine

import (
	"os/exec"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/process"
)

// native reads the Mac sources of D4, D5 and D6. Built, not run on a Mac (A-L10): nothing here has been
// seen on a Mac before run M2. The process list of the Mac is a count only, so there are no lanes yet.
func native(in *Input, full bool) {
	if up, err := host.Uptime(); err == nil {
		in.UptimeDays, in.UptimeRead = float64(up)/86400, true
	}
	if pids, err := process.Pids(); err == nil {
		in.ProcCount, in.ProcsRead = len(pids), true
	}
	ctx := make(chan struct{})
	var out []byte
	var err error
	go func() {
		out, err = exec.Command("pmset", "-g", "ps").Output()
		close(ctx)
	}()
	select {
	case <-ctx:
	case <-time.After(5 * time.Second):
		in.PowerWhy = "pmset did not answer in 5 s"
		return
	}
	if err != nil {
		in.PowerWhy = "pmset could not be run"
		return
	}
	in.PowerRead = true
	in.OnBattery = strings.Contains(string(out), "Battery Power")
}
