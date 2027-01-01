package main

// The switch per tool (tools_off in burnmon.json), shared with BurnMon Dev.

import (
	"context"
	"errors"
	"log"
	"time"

	"burnmon/internal/toolswitch"
)

// followTools re-reads the switches for the app's life. After a change, here or
// in BurnMon Dev, the page is built again; show, when set, then draws it.
func (a *app) followTools(show func()) {
	a.mu.Lock()
	a.showTools = show
	a.mu.Unlock()
	go toolswitch.Follow(context.Background(), a.cfgPath, a.cache.Store, a.toolsChanged)
}

// toolsChanged builds the page again with the new switches. A read that runs
// now may have started with the old ones, so it waits for that one.
func (a *app) toolsChanged() {
	for {
		_, err := a.rebuild(true, nil)
		if errors.Is(err, errRebuildBusy) {
			time.Sleep(2 * time.Second)
			continue
		}
		if err != nil {
			log.Println("rebuild after a tool switch:", err)
			return
		}
		break
	}
	a.mu.Lock()
	show := a.showTools
	a.mu.Unlock()
	if show != nil {
		show()
	}
}

// toolSwitch is bmToolSwitch: an empty agent reads the switches.
func (a *app) toolSwitch(agent string, on bool) ([]toolswitch.Row, error) {
	rows, err := toolswitch.Switch(a.cfgPath, a.cache.Store, agent, on)
	if err == nil && agent != "" {
		go a.toolsChanged()
	}
	return rows, err
}
