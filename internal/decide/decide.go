// Package decide is the Go side of a decision: Approve or Send back on a
// waiting flow row, or Stop on an agent. A page sends only a control with a
// project and a slug, or with an agent id, and later the preview token; never
// a command, a path or an argv. internal\controls builds, checks, runs and
// audits everything. The package holds no window code.
package decide

import (
	"errors"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/snapshot"
	"burnmon/internal/waits"
)

// Env is what a decision reads from its program.
type Env struct {
	Service    *controls.Service // nil when the program could not build it
	ServiceWhy string            // why Service is nil
	SnapPath   string
	AuditPath  string
	Now        func() time.Time // nil is time.Now
	// ElevatedReason replaces the controls service's elevation refusal with
	// the program's own words; empty keeps the service's words.
	ElevatedReason string
}

func (e Env) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

// Request is what a page sends to preview a decision.
type Request struct {
	Control string `json:"control"`
	Project string `json:"project,omitempty"`
	Slug    string `json:"slug,omitempty"`
	Agent   string `json:"agent,omitempty"`
}

// RunView is what a run returns: the run result and the audit file it went to.
type RunView struct {
	controls.RunResult
	AuditPath string `json:"audit_path"`
}

// Rewrite swaps the controls service's elevation refusal for reason; every
// other text passes through unchanged.
func Rewrite(s, reason string) string {
	if s == controls.WhyElevated && reason != "" {
		return reason
	}
	return s
}

// previewOf asks the controls service for a preview and rewrites its error.
func previewOf(e Env, req controls.PreviewRequest) (controls.PreviewResult, error) {
	pr, err := e.Service.Preview(req)
	if err != nil {
		err = errors.New(Rewrite(err.Error(), e.ElevatedReason))
	}
	return pr, err
}

// GateTarget maps a waiting flow row to its gate wait item in the BurnMon
// snapshot: the one gate item with title == slug and project == project. None
// or more than one is refused.
func GateTarget(items []waits.Item, project, slug string) (string, error) {
	id, n := "", 0
	for _, it := range items {
		if it.Kind == "gate" && it.Title == slug && it.Project == project {
			id = it.ID
			n++
		}
	}
	switch {
	case n == 0:
		return "", errors.New("this gate is not in the BurnMon snapshot: start BurnMon Dev")
	case n > 1:
		return "", errors.New("more than one gate matches this flow")
	}
	return id, nil
}

// off is the refusal when the program could not build the service.
func off(e Env) error {
	why := e.ServiceWhy
	if why == "" {
		why = "the controls service is not set up"
	}
	return errors.New("decisions are off: " + why)
}

// Preview finds the gate for the row in the snapshot and asks the controls
// service for the command and a token. It runs nothing and writes nothing.
func Preview(e Env, req Request) (controls.PreviewResult, error) {
	if req.Control == controls.Stop {
		// Stop on an agent: the controls service finds the agent in the
		// snapshot, checks it against a fresh agent view and builds the argv.
		if req.Agent == "" {
			return controls.PreviewResult{}, errors.New("stop needs an agent")
		}
		if e.Service == nil {
			return controls.PreviewResult{}, off(e)
		}
		return previewOf(e, controls.PreviewRequest{Control: controls.Stop, Target: req.Agent})
	}
	if req.Control != controls.Approve && req.Control != controls.SendBack {
		return controls.PreviewResult{}, errors.New("unknown control")
	}
	if req.Project == "" || req.Slug == "" {
		return controls.PreviewResult{}, errors.New(req.Control + " needs a project and a flow")
	}
	if e.Service == nil {
		return controls.PreviewResult{}, off(e)
	}
	rd := snapshot.Load(e.SnapPath, e.now())
	if rd.Status != snapshot.StatusOK || rd.Snapshot == nil {
		return controls.PreviewResult{}, errors.New("there is no current BurnMon Dev snapshot, so the gate cannot be checked. Start BurnMon Dev, then try again")
	}
	target, err := GateTarget(rd.Snapshot.WaitItems, req.Project, req.Slug)
	if err != nil {
		return controls.PreviewResult{}, err
	}
	return previewOf(e, controls.PreviewRequest{Control: req.Control, Target: target})
}

// Run runs a previewed decision. The token is the only input. A refusal
// returns the view (Refused set) and the error.
func Run(e Env, token string) (RunView, error) {
	if e.Service == nil {
		err := off(e)
		return RunView{RunResult: controls.RunResult{ExitCode: -1, Refused: err.Error()}, AuditPath: e.AuditPath}, err
	}
	res, err := e.Service.Run(token)
	res.Refused = Rewrite(res.Refused, e.ElevatedReason)
	if err != nil {
		err = errors.New(Rewrite(err.Error(), e.ElevatedReason))
	}
	return RunView{RunResult: res, AuditPath: e.AuditPath}, err
}
