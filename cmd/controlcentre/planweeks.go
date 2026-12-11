//go:build windows || darwin

package main

import (
	"burnmon/internal/centre"
	"burnmon/internal/settings"
)

// PlanWeeksView is what ccPlanWeeks returns: the horizon (2 or 4) and a note that names a fault in
// znd.json, or "".
type PlanWeeksView struct {
	Weeks int    `json:"weeks"`
	Note  string `json:"note"`
}

// stateNow is the ccState handler. The planning horizon is plan_weeks of znd.json, read through
// internal\settings like git_read, so the Control Centre, znd and Herdr show one horizon.
func stateNow(e bindEnv, req StateRequest) centre.State {
	weeks, _ := settings.PlanWeeks(e.exeDir, e.dataDir)
	return centre.Build(e.rootNow(), centre.Options{Now: e.clock(), Weeks: weeks, Rows: req.Rows})
}

// planWeeksNow is the ccPlanWeeks handler.
func planWeeksNow(e bindEnv) PlanWeeksView {
	w, note := settings.PlanWeeks(e.exeDir, e.dataDir)
	return PlanWeeksView{Weeks: w, Note: note}
}

// planWeeksSet is the ccPlanWeeksSet handler: it saves plan_weeks to znd.json.
func planWeeksSet(e bindEnv, weeks int) error {
	return settings.SetPlanWeeks(e.exeDir, e.dataDir, weeks)
}
