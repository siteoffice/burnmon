//go:build windows || darwin

// decide.go fits internal\decide to the Control Centre: what a decision reads
// from bindEnv, and the Control Centre's own words for the elevation refusal.

package main

import (
	"burnmon/internal/controls"
	"burnmon/internal/decide"
	"burnmon/internal/waits"
)

// ccElevatedReason is the elevation refusal as the Control Centre shows it.
// The page prefixes "Not possible: " (spec item 3).
const ccElevatedReason = "the Control Centre runs as administrator, so controls are off. Start it from a normal window."

// rewriteReason swaps the controls service's elevation refusal for the
// Control Centre's own; every other reason passes through unchanged.
func rewriteReason(s string) string { return decide.Rewrite(s, ccElevatedReason) }

// DecisionRequest is what the page sends with ccPreview.
type DecisionRequest = decide.Request

// RunView is what ccRun returns.
type RunView = decide.RunView

// decideEnv is what a decision reads from the bindings.
func decideEnv(e bindEnv) decide.Env {
	return decide.Env{Service: e.svc, ServiceWhy: e.svcWhy, SnapPath: e.snapPath, AuditPath: e.auditPath,
		Now: e.clock, ElevatedReason: ccElevatedReason}
}

// gateTarget maps a waiting flow row to its gate wait item.
func gateTarget(items []waits.Item, project, slug string) (string, error) {
	return decide.GateTarget(items, project, slug)
}

// previewDecision is the ccPreview handler.
func previewDecision(e bindEnv, req DecisionRequest) (controls.PreviewResult, error) {
	return decide.Preview(decideEnv(e), req)
}

// runDecision is the ccRun handler. The token is the only input.
func runDecision(e bindEnv, token string) (RunView, error) {
	return decide.Run(decideEnv(e), token)
}
