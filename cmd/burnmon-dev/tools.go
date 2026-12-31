//go:build windows || darwin

package main

// The switch per tool (tools_off in burnmon.json), shared with BurnMon.

import (
	"context"
	"time"

	"burnmon/internal/store"
	"burnmon/internal/toolswitch"
)

// followTools re-reads the switches for the app's life.
func (a *app) followTools(st *store.Store) {
	go toolswitch.Follow(context.Background(), a.cloudCfgPath, st, func() { a.toolsChanged(st) })
}

// toolsChanged drops the totals made with the old switches. The headline floor
// holds a number up within a day, so it starts again.
func (a *app) toolsChanged(st *store.Store) {
	a.mu.Lock()
	a.headlineDay = time.Time{}
	a.mu.Unlock()
	a.refreshVendorStrip(st)
}

// toolSwitch is bdevToolSwitch: an empty agent reads the switches.
func (a *app) toolSwitch(st *store.Store, agent string, on bool) ([]toolswitch.Row, error) {
	rows, err := toolswitch.Switch(a.cloudCfgPath, st, agent, on)
	if err == nil && agent != "" {
		go a.toolsChanged(st)
	}
	return rows, err
}
