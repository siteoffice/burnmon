//go:build windows || darwin

// controls_view.go is the Go side of the BurnMon Dev controls. The page may
// send only two things: a control name plus a target id (PreviewRequest), and
// later the preview token. It never sends an argv, a path, a pid or a command;
// internal/controls builds, checks and audits everything. The switches live in
// burnmon-dev-view.json and are read on every call; each is off by default.
package main

import (
	"log"
	"os/exec"

	"burnmon/internal/act"
	"burnmon/internal/controls"
	"burnmon/internal/pricing"
	"burnmon/internal/winbind"
)

// newControlService resolves claude, python and the audit path once, with the
// real PATH lookup.
func newControlService(cfg pricing.Config, dataDir, snapPath, storePath string) *controls.Service {
	return newControlServiceWith(cfg, dataDir, snapPath, storePath, exec.LookPath)
}

// newControlServiceWith is newControlService with an injectable PATH lookup.
// A binary that does not resolve leaves its path empty, which makes the
// controls that need it unavailable with a reason.
func newControlServiceWith(cfg pricing.Config, dataDir, snapPath, storePath string, look func(string) (string, error)) *controls.Service {
	switches := func() map[string]bool { return loadSections(dataDir).Controls }
	env := controls.NewEnv(cfg, snapPath, controls.AuditPath(storePath), switches, look)
	env.Caller = act.CallerWindow
	return controls.NewService(env)
}

// bdevControlPreview is the first press: it returns the exact command and a
// token, or the reason the control cannot run on this target.
func bdevControlPreview(svc *controls.Service, req controls.PreviewRequest) (controls.PreviewResult, error) {
	res, err := svc.Preview(req)
	if err != nil {
		log.Println("bdevControlPreview:", err)
		return controls.PreviewResult{}, err
	}
	return res, nil
}

// bdevControlRun is the second press. The token is the only input. A refusal
// comes back as the error and also in the result's Refused text.
func bdevControlRun(svc *controls.Service, token string) (controls.RunResult, error) {
	res, err := svc.Run(token)
	if err != nil {
		log.Println("bdevControlRun:", err)
	}
	return res, err
}

// bdevControlStart runs one control call off the window thread, so the window
// stays free while a Stop or a decision runs. The page gets the answer by key.
func bdevControlStart(dispatch func(func()), eval func(string), key string, call func() (any, error)) {
	winbind.Background(dispatch, eval, "__bdevControlResolve", key, call)
}
