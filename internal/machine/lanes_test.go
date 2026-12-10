package machine

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"burnmon/internal/rules"
)

// Run B8, turn B8.2: the lanes (spec step 6 and 7, row M6).

func proc(pid, ppid int32, name, cmd string) Proc {
	return Proc{PID: pid, PPID: ppid, Name: name, Cmdline: cmd, Started: t0.Add(-time.Hour)}
}

func runLanes(procs []Proc, c Config) []Lane {
	in := healthy()
	in.Procs = procs
	return Evaluate(in, c).Lanes
}

func TestNightLaneLabelOwnerAndLoad(t *testing.T) {
	parent := proc(10, 1, "Code.exe", "")
	parent.Owner = "copilot-vscode"
	mid := proc(11, 10, "pwsh.exe", "")
	lane := proc(12, 11, "claude.exe", `claude -p "do it" --model opus --name lane-a-B8.2 --token SECRET123`)
	lane.CPUPct, lane.MemMB = 150, 400
	child := proc(13, 12, "node.exe", `node mcp-server --key SECRET456`)
	child.CPUPct, child.MemMB = 50, 100
	got := runLanes([]Proc{parent, mid, lane, child}, cfg())
	if len(got) != 1 {
		t.Fatalf("lanes = %+v, want one (the child joins its lane)", got)
	}
	l := got[0]
	if l.Kind != KindNight || l.Label != "lane-a-B8.2" || l.Owner != "copilot-vscode" || l.PID != 12 {
		t.Errorf("lane = %+v", l)
	}
	if l.CPUCores < 1.99 || l.CPUCores > 2.01 || l.MemMB != 500 {
		t.Errorf("load = %v cores %v MB, want the lane and its child: 2 cores, 500 MB", l.CPUCores, l.MemMB)
	}
	if l.StartedAt != t0.Add(-time.Hour).Format(time.RFC3339) || l.Verdict != OK {
		t.Errorf("started %q verdict %q", l.StartedAt, l.Verdict)
	}
}

func TestLaneLabelForms(t *testing.T) {
	cases := []struct{ cmd, want string }{
		{`claude -p hi`, "unnamed"},
		{`claude --print hi --name=eq-form`, "eq-form"},
		{`claude -p x --name "two words"`, "two words"},
		{`claude -p x --name ` + strings.Repeat("a", 60), strings.Repeat("a", 40)},
	}
	for _, c := range cases {
		got := runLanes([]Proc{proc(1, 0, "claude.exe", c.cmd)}, cfg())
		if len(got) != 1 || got[0].Label != c.want {
			t.Errorf("%q: lanes %+v, want label %q", c.cmd, got, c.want)
		}
	}
	if got := runLanes([]Proc{proc(1, 0, "claude.exe", `claude --name x`)}, cfg()); len(got) != 0 {
		t.Errorf("a claude with no -p is a window, not a lane: %+v", got)
	}
}

func TestTestRunAndHeadlessBrowserAreOneLaneEach(t *testing.T) {
	g := proc(20, 1, "go.exe", `go test ./... -count=1`)
	g.CPUPct = 100
	tb := proc(21, 20, "sysmon.test.exe", `C:\T\sysmon.test.exe -test.count=1`)
	tb.CPUPct = 200
	b := proc(30, 1, "chrome.exe", `chrome.exe --headless=new --remote-debugging-port=0`)
	b.CPUPct = 10
	r1 := proc(31, 30, "chrome.exe", `chrome.exe --type=renderer --headless=new`)
	r1.CPUPct = 20
	r2 := proc(32, 30, "chrome.exe", `chrome.exe --type=gpu-process --headless=new`)
	r2.CPUPct = 30
	got := runLanes([]Proc{g, tb, b, r1, r2, proc(40, 1, "chrome.exe", `chrome.exe --profile-directory=Default`)}, cfg())
	if len(got) != 2 {
		t.Fatalf("lanes = %+v, want a test run and a headless browser", got)
	}
	if got[0].Kind != KindTest || got[0].CPUCores < 2.99 || got[0].CPUCores > 3.01 || got[0].Label != "" {
		t.Errorf("first lane (most cores) = %+v, want the test run with 3 cores", got[0])
	}
	if got[1].Kind != KindBrowser || got[1].CPUCores < 0.59 || got[1].CPUCores > 0.61 {
		t.Errorf("second lane = %+v, want the headless browser with 0.6 cores", got[1])
	}
	if got[1].Owner != "no owner known" || got[1].Verdict != Watch {
		t.Errorf("a headless browser with no owner = %q %q, want no owner known and watch", got[1].Owner, got[1].Verdict)
	}
	if got[0].Owner != "no owner known" || got[0].Verdict != OK {
		t.Errorf("a test run with no owner = %q %q, want ok", got[0].Owner, got[0].Verdict)
	}
}

// Blind check B8.3 F5: a running go test shows as a test run with the owner of its nearest named ancestor.
func TestTestRunNamesItsOwner(t *testing.T) {
	owner := proc(50, 1, "claude.exe", "")
	owner.Owner = "claude"
	shell := proc(51, 50, "pwsh.exe", "")
	g := proc(52, 51, "go.exe", `go test ./... -count=1`)
	g.CPUPct = 100
	got := runLanes([]Proc{owner, shell, g}, cfg())
	if len(got) != 1 || got[0].Kind != KindTest || got[0].Owner != "claude" {
		t.Errorf("lanes = %+v, want one test run owned by claude", got)
	}
}

// Blind check B8.3 F2: the pressure detail says why the panel redraws only every 60 s.
func TestPressureDetailNamesTheSixtySecondSpacing(t *testing.T) {
	d := check(t, Evaluate(healthy(), cfg()), "W1").Detail
	if !strings.Contains(d, "every 60 s") {
		t.Errorf("W1 detail %q must say the panel reads again only every 60 s", d)
	}
}

// Blind check B8.3 F6: an event log read that stops for any reason but the end of the list is not a count.
func TestCrashReadStopOnlyAtTheEndOfTheList(t *testing.T) {
	if why := crashReadStop(259); why != "" {
		t.Errorf("ERROR_NO_MORE_ITEMS is the normal end, got %q", why)
	}
	if why := crashReadStop(258); !strings.Contains(why, "258") || !strings.Contains(why, "W5") {
		t.Errorf("a timeout must say the read stopped early and name W5, got %q", why)
	}
}

func TestProcessWithUnreadableCommandLineIsNoLaneExceptHeadlessShell(t *testing.T) {
	got := runLanes([]Proc{proc(1, 0, "claude.exe", ""), proc(2, 0, "go.exe", ""), proc(3, 0, "chrome.exe", ""),
		proc(4, 0, "headless_shell.exe", "")}, cfg())
	if len(got) != 1 || got[0].Kind != KindBrowser || got[0].PID != 4 {
		t.Errorf("lanes = %+v, want only headless_shell", got)
	}
}

func TestOldLaneReadsWatch(t *testing.T) {
	old := proc(1, 0, "claude.exe", `claude -p x --name old`)
	old.Started = t0.Add(-13 * time.Hour)
	fresh := proc(2, 0, "claude.exe", `claude -p x --name fresh`)
	fresh.Owner = ""
	got := runLanes([]Proc{old, fresh}, cfg())
	by := map[string]Lane{}
	for _, l := range got {
		by[l.Label] = l
	}
	if by["old"].Verdict != Watch || by["fresh"].Verdict != OK {
		t.Errorf("old %q fresh %q, want watch and ok", by["old"].Verdict, by["fresh"].Verdict)
	}
}

func TestWallLabelShowsNoLabel(t *testing.T) {
	c := cfg()
	c.Walls = []rules.Wall{{Name: "employer", Terms: []string{"acme"}}}
	got := runLanes([]Proc{proc(1, 0, "claude.exe", `claude -p x --name Night-ACME-report`)}, c)
	if len(got) != 1 || !got[0].Private || got[0].Label != "" || got[0].Wall != "employer" {
		t.Fatalf("lane = %+v, want private, no label, wall employer", got)
	}
	b, _ := json.Marshal(Evaluate(func() Input {
		in := healthy()
		in.Procs = []Proc{proc(1, 0, "claude.exe", `claude -p x --name Night-ACME-report`)}
		return in
	}(), c))
	if strings.Contains(strings.ToLower(string(b)), "acme") {
		t.Errorf("the wall term leaked into the JSON: %s", b)
	}
}

func TestNoCommandLineInTheOutput(t *testing.T) {
	in := healthy()
	in.Procs = []Proc{
		proc(1, 0, "claude.exe", `claude -p "prompt TEXT-SECRET" --name nm --api-key SECRET123`),
		proc(2, 0, "go.exe", `go test ./... -run SECRET-TEST`),
		proc(3, 0, "headless_shell.exe", `headless_shell.exe --url=https://SECRET.example`),
	}
	b, err := json.Marshal(Evaluate(in, cfg()))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"SECRET", "prompt", "api-key", "-run", "claude -p", "--url"} {
		if strings.Contains(string(b), bad) {
			t.Errorf("output holds %q: %s", bad, b)
		}
	}
	if !strings.Contains(string(b), `"label":"nm"`) {
		t.Errorf("the --name value must show: %s", b)
	}
}

func TestAtMostTwoHundredLanesSortedByCores(t *testing.T) {
	var ps []Proc
	for i := 1; i <= 250; i++ {
		p := proc(int32(i), 0, "go.exe", "go test ./...")
		p.CPUPct = float64(i)
		ps = append(ps, p)
	}
	in := healthy()
	in.Procs = ps
	r := Evaluate(in, cfg())
	if len(r.Lanes) != MaxLanes || r.LaneTotal != 250 {
		t.Fatalf("lanes %d total %d, want %d and 250", len(r.Lanes), r.LaneTotal, MaxLanes)
	}
	for i := 1; i < len(r.Lanes); i++ {
		if r.Lanes[i].CPUCores > r.Lanes[i-1].CPUCores {
			t.Fatalf("lane %d has more cores than lane %d", i, i-1)
		}
	}
	if r.Lanes[0].PID != 250 {
		t.Errorf("first lane pid %d, want 250", r.Lanes[0].PID)
	}
}

func TestPidCycleDoesNotHang(t *testing.T) {
	a := proc(1, 2, "go.exe", "go test")
	b := proc(2, 1, "go.exe", "go test")
	done := make(chan []Lane, 1)
	go func() { done <- runLanes([]Proc{a, b}, cfg()) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("lanes hang on a parent cycle")
	}
	_ = fmt.Sprint()
}
