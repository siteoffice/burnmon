package decide_test

import (
	"context"
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/decide"
	"burnmon/internal/snapshot"
)

// runner records what it was asked to run and runs nothing.
type runner struct{ runs [][]string }

func (r *runner) Run(_ context.Context, argv []string, _ string) (int, string, error) {
	r.runs = append(r.runs, argv)
	return 0, "stopped ab12", nil
}

func (r *runner) Start(argv []string) error {
	r.runs = append(r.runs, argv)
	return nil
}

// A program without a window can preview and run a decision.
func TestPreviewAndRunWithoutWindow(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the fixture cwd is a Windows path; the folder checks parse it only on Windows")
	}
	now := time.Date(2026, 10, 23, 10, 0, 10, 0, time.UTC)
	const snap = "../../testdata/snapshot_example.json"
	audit := filepath.Join(t.TempDir(), "controls-audit.ndjson")
	rn := &runner{}
	on := map[string]bool{}
	for _, c := range controls.All {
		on[c] = true
	}
	elevated := false
	svc := controls.NewService(controls.Env{
		Now:         func() time.Time { return now },
		ClaudePath:  `C:\example\claude.exe`,
		AgentViewOn: true,
		AgentView: func(context.Context) ([]byte, error) {
			return []byte(`[{"kind":"background","id":"ab12","cwd":"C:\\example\\other","state":"blocked","status":"waiting","pid":4242,"startedAt":1761213600000}]`), nil
		},
		Snapshot:  func() snapshot.Reading { return snapshot.Load(snap, now) },
		Switches:  func() map[string]bool { return on },
		Self:      func() (controls.Self, error) { return controls.Self{PID: 1, ExeDir: `C:\example\cc`}, nil },
		Elevated:  func() bool { return elevated },
		Runner:    rn,
		AuditPath: audit,
	})
	e := decide.Env{Service: svc, SnapPath: snap, AuditPath: audit, Now: func() time.Time { return now },
		ElevatedReason: "the caller's own words"}

	pr, err := decide.Preview(e, decide.Request{Control: controls.Stop, Agent: "ab12"})
	if err != nil {
		t.Fatal(err)
	}
	if pr.Command != `C:\example\claude.exe stop ab12` || len(rn.runs) != 0 {
		t.Fatalf("preview command %q, runs %v", pr.Command, rn.runs)
	}
	now = now.Add(time.Second) // a second press at once is refused
	rv, err := decide.Run(e, pr.Token)
	if err != nil || rv.ExitCode != 0 || rv.AuditPath != audit {
		t.Fatalf("run = %+v, %v", rv, err)
	}
	if len(rn.runs) != 1 || strings.Join(rn.runs[0], " ") != `C:\example\claude.exe stop ab12` {
		t.Fatalf("argv = %v", rn.runs)
	}

	elevated = true
	if _, err := decide.Preview(e, decide.Request{Control: controls.Stop, Agent: "ab12"}); err == nil || err.Error() != "the caller's own words" {
		t.Errorf("elevated: err = %v", err)
	}

	off := decide.Env{ServiceWhy: "no data folder"}
	if _, err := decide.Preview(off, decide.Request{Control: controls.Stop, Agent: "ab12"}); err == nil || err.Error() != "decisions are off: no data folder" {
		t.Errorf("no service: err = %v", err)
	}
}

// The package stays free of the window, so any program can use it.
func TestNoWindowImport(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	p, err := build.ImportDir(wd, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range p.Imports {
		if strings.HasSuffix(i, "winbind") {
			t.Errorf("internal/decide imports %s", i)
		}
	}
}
