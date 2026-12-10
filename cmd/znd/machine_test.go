package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/machine"
	"burnmon/internal/rules"
	"burnmon/internal/settings"
	"burnmon/internal/sysmon"
)

// Run B8, turn B8.2: znd machine --json [--full] is a read command, like rules, skills and waits.

var machineNow = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func machineInput(full bool) machine.Input {
	return machine.Input{
		OS: "windows", Full: full,
		Sample: sysmon.Sample{CPUPct: 5, Cores: make([]float64, 8), CPUQueue: 0, CPUPerfPct: 100, DiskLatMs: 1, HardFaults: 10,
			MemUsedMB: 8000, MemTotalMB: 32000, GPUPct: -1, Disks: []sysmon.DiskSample{{Mount: "C:", UsedPercent: 50}}},
		SampleRead: true, CommitPct: 60, CommitRead: true, UptimeDays: 1, UptimeRead: true, ProcCount: 100, ProcsRead: true,
		Crashes: map[string]int{"Windows Audio": 40}, CrashRead: full,
		PowerRead: full, OnBattery: true, PlanName: "Balanced",
		GPUNames: []string{"A", "B"}, GPUsRead: full, GPUPref: 0, GPUPrefRead: full,
		Procs: []machine.Proc{
			{PID: 4242, PPID: 1, Name: "claude.exe", Cmdline: `claude -p "TEXT-SECRET" --name Night-ACME-run`, Started: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC), CPUPct: 120},
			{PID: 77, PPID: 1, Name: "go.exe", Cmdline: "go test ./...", Started: time.Date(2026, 12, 9, 11, 0, 0, 0, time.UTC), CPUPct: 50},
		},
	}
}

func machineDeps(seen *[]bool) deps {
	return deps{machine: func() machineEnv {
		return machineEnv{
			Collect: func(full bool) machine.Input {
				if seen != nil {
					*seen = append(*seen, full)
				}
				return machineInput(full)
			},
			Limits: settings.MachineThresholds("", ""),
			Walls:  []rules.Wall{{Name: "employer", Terms: []string{"acme"}}},
			Now:    func() time.Time { return machineNow },
		}
	}}
}

func runMachineCmd(d deps, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(append([]string{"machine"}, args...), &out, &errb, d)
	return code, out.String(), errb.String()
}

func TestMachineJSONPrintsTheReport(t *testing.T) {
	var seen []bool
	code, out, errs := runMachineCmd(machineDeps(&seen), "--json")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if len(seen) != 1 || seen[0] {
		t.Errorf("collect asked for full = %v, want one quick run", seen)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	for _, k := range []string{"os", "read_at", "full", "verdict", "worst", "checks", "lanes", "snippets"} {
		if _, ok := doc[k]; !ok {
			t.Errorf("the document lacks %q", k)
		}
	}
	var checks []map[string]interface{}
	json.Unmarshal(doc["checks"], &checks)
	for _, c := range checks {
		for _, k := range []string{"id", "name", "verdict", "value", "unit", "threshold_watch", "threshold_critical", "source", "fix_snippet_id"} {
			if _, ok := c[k]; !ok {
				t.Errorf("check %v lacks %q", c["id"], k)
			}
		}
	}
	var lanes []map[string]interface{}
	json.Unmarshal(doc["lanes"], &lanes)
	for _, l := range lanes {
		for _, k := range []string{"kind", "label", "private", "owner", "pid", "started_at", "cpu_cores", "mem_mb", "verdict"} {
			if _, ok := l[k]; !ok {
				t.Errorf("lane %v lacks %q", l["pid"], k)
			}
		}
	}
}

func TestMachineFullFlagReachesTheCollector(t *testing.T) {
	var seen []bool
	code, out, _ := runMachineCmd(machineDeps(&seen), "--json", "--full")
	if code != 0 || len(seen) != 1 || !seen[0] || !strings.Contains(out, `"full":true`) {
		t.Errorf("exit %d, collect %v, out %s", code, seen, out)
	}
}

func TestMachineIsAReadCommand(t *testing.T) {
	for _, a := range []string{"--dry-run", "--yes"} {
		if code, _, errs := runMachineCmd(machineDeps(nil), "--json", a); code != exitUsage || !strings.Contains(errs, "read command") {
			t.Errorf("%s: exit %d, stderr %q, want usage and read command", a, code, errs)
		}
	}
	if code, _, errs := runMachineCmd(machineDeps(nil), "--bogus"); code != exitUsage || !strings.Contains(errs, "usage") {
		t.Errorf("--bogus: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := runMachineCmd(deps{}, "--json"); code != exitFailed || errs == "" {
		t.Errorf("no machine: exit %d, stderr %q, want failed with a reason", code, errs)
	}
}

func TestMachineSnippetsAreLabelledAsciiWithUndo(t *testing.T) {
	_, out, _ := runMachineCmd(machineDeps(nil), "--json", "--full")
	var doc struct {
		Snippets map[string]string `json:"snippets"`
		Checks   []machine.Check   `json:"checks"`
		Lanes    []machine.Lane    `json:"lanes"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"W5", "W9", "W10"} {
		s := doc.Snippets[id]
		if s == "" {
			t.Errorf("snippet %s missing", id)
			continue
		}
		if !strings.Contains(s, "# runs in:") || !strings.Contains(s, "undo") {
			t.Errorf("snippet %s needs a runs-in label and an undo line:\n%s", id, s)
		}
		for _, r := range s {
			if r > 126 || (r < 32 && r != '\n') {
				t.Errorf("snippet %s holds a non-ASCII or control rune %q", id, r)
				break
			}
		}
	}
	if !strings.Contains(doc.Snippets["W5"], "Windows Audio") || !strings.Contains(doc.Snippets["W5"], "elevated") {
		t.Errorf("W5 names the service and says it runs elevated:\n%s", doc.Snippets["W5"])
	}
	if !strings.Contains(doc.Snippets["W10"], "GpuPreference=2;") || !strings.Contains(doc.Snippets["W10"], "GpuPreference=0;") {
		t.Errorf("W10 sets the high performance choice and undoes it:\n%s", doc.Snippets["W10"])
	}
	for id := range doc.Snippets {
		used := false
		for _, c := range doc.Checks {
			if c.FixSnippetID == id {
				used = true
			}
		}
		if !used {
			t.Errorf("snippet %s is carried but no check points at it", id)
		}
	}
}

// Blind check B8.3 F3: an undo line puts back what the snippet printed before, it never sets a fixed value
// over an unknown one.
func TestMachineUndoLinesRestoreTheValueBefore(t *testing.T) {
	w10 := fixSnippet("W10", "")
	if !strings.Contains(w10, "if ($before) { Set-ItemProperty -Path $regPath -Name $exe -Value $before }") {
		t.Errorf("W10 undo must restore $before when there was one:\n%s", w10)
	}
	w5 := fixSnippet("W5", "Windows Audio")
	if strings.Contains(w5, "-StartupType Automatic") || !strings.Contains(w5, "Start type before") || !strings.Contains(w5, "-StartupType $before") {
		t.Errorf("W5 undo must use the start type printed before, not Automatic:\n%s", w5)
	}
	if !strings.Contains(w5, "-StartupType <the Start type before printed above>") {
		t.Errorf("W5 new-window undo must tell the reader to use the printed start type:\n%s", w5)
	}
}

func TestMachineStopSnippetHoldsPidAndStartAndNoLabel(t *testing.T) {
	_, out, _ := runMachineCmd(machineDeps(nil), "--json")
	var doc struct {
		Lanes []machine.Lane `json:"lanes"`
	}
	json.Unmarshal([]byte(out), &doc)
	var night machine.Lane
	for _, l := range doc.Lanes {
		if l.PID == 4242 {
			night = l
		}
	}
	s := night.StopSnippet
	if !strings.Contains(s, "4242") || !strings.Contains(s, "2026-12-09T10:00:00Z") || !strings.Contains(s, "undo") || !strings.Contains(s, "# runs in:") {
		t.Errorf("the stop snippet needs the PID, the start time, a label and an undo line:\n%s", s)
	}
	if !night.Private || night.Label != "" || strings.Contains(strings.ToLower(out), "acme") || strings.Contains(out, "TEXT-SECRET") {
		t.Errorf("the wall lane leaks: %+v", night)
	}
}

func TestMachineSnippetRefusesAServiceNameWithAQuote(t *testing.T) {
	s := fixSnippet("W5", "Bad'Name; calc")
	if strings.Contains(s, "Bad'Name") || strings.Contains(s, "calc") {
		t.Errorf("a service name with a quote must not reach the snippet:\n%s", s)
	}
}

func TestRealMachineEnvReadsZndJSON(t *testing.T) {
	data := t.TempDir()
	os.WriteFile(filepath.Join(data, settings.FileName), []byte(`{"machine_scanners":["Scan.exe"],"machine_thresholds":{"W7":{"watch":3,"critical":4}}}`), 0o644)
	e := realMachineEnv("", data)
	if len(e.Scanners) != 1 || e.Scanners[0] != "scan.exe" || e.Limits["W7"].Watch != 3 || e.Collect == nil || e.Now == nil {
		t.Errorf("env = %+v", e)
	}
}

func TestUsageNamesMachine(t *testing.T) {
	if !strings.Contains(usage, "znd machine --json [--full]   (read command)") {
		t.Error("usage lacks znd machine")
	}
}
