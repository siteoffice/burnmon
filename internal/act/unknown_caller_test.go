package act

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"

	"burnmon/internal/controls"
)

// pressed is a Service whose plan is fixed; ran counts the presses that run.
type pressed struct{ ran int }

func (p *pressed) Preview(r controls.PreviewRequest) (controls.PreviewResult, error) {
	return controls.PreviewResult{Label: r.Control, Display: r.Control, Command: r.Control, Token: "t"}, nil
}

func (p *pressed) Run(string) (controls.RunResult, error) {
	p.ran++
	return controls.RunResult{}, nil
}

// decide asks for the plan and then confirms it, as a person or a script does.
func decide(t *testing.T, log Log, control string) (int, error) {
	t.Helper()
	svc := &pressed{}
	r := GateRequest{Control: control, Target: "gate:f1:spec", Wait: func(time.Duration) {}}
	var shown bytes.Buffer
	r.Show = &shown
	if _, err := Gate(log, svc, r); !errors.Is(err, ErrNotConfirmed) {
		t.Fatalf("dry run: %v", err)
	}
	r.Yes, r.Seen, r.Show = true, planLine(shown.String()), io.Discard
	_, err := Gate(log, svc, r)
	return svc.ran, err
}

func TestUnknownCallerDoesNotApprove(t *testing.T) {
	for _, control := range []string{controls.Approve, controls.SendBack} {
		log := Log{Path: filepath.Join(t.TempDir(), "audit.ndjson"), Caller: CallerUnknown}
		ran, err := decide(t, log, control)
		if !errors.Is(err, ErrAgent) || ran != 0 {
			t.Errorf("%s: err %v, ran %d", control, err, ran)
		}
		lines := readLines(t, log.Path)
		if len(lines) != 1 || lines[0].Refused != ErrAgent.Error() || lines[0].Caller != CallerUnknown {
			t.Errorf("%s: audit %+v", control, lines)
		}
	}
}

func TestPersonStillApproves(t *testing.T) {
	for _, c := range []struct {
		caller  string
		console bool
	}{{CallerWindow, false}, {CallerHerdr, false}, {CallerTerminal, false}, {CallerUnknown, true}} {
		log := Log{Path: filepath.Join(t.TempDir(), "audit.ndjson"), Caller: c.caller, Console: c.console}
		if ran, err := decide(t, log, controls.Approve); err != nil || ran != 1 {
			t.Errorf("%s console %v: err %v, ran %d", c.caller, c.console, err, ran)
		}
	}
}
