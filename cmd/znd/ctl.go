package main

import (
	"burnmon/internal/controls"
	"burnmon/internal/controlsenv"
)

const (
	controlsApprove  = controls.Approve
	controlsSendBack = controls.SendBack
	gateExitChanged  = controls.GateExitChanged
	gateExitVerdict  = controls.GateExitVerdict
)

func newService(d deps, z controlsenv.ZndConfig) *controls.Service {
	e := d.env(z)
	e.Caller = d.who()
	return controls.NewService(e)
}
