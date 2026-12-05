//go:build windows || darwin

package main

import (
	"context"
	"log"
	"time"

	"burnmon/internal/cloudpull"
	"burnmon/internal/pricing"
	"burnmon/internal/snapshotwriter"
)

// cloudPullReadyWait is the longest the cloud pull waits for the first render.
// A page that never reports one must not keep the pull off for good.
const cloudPullReadyWait = 60 * time.Second

// firstRenderChan is the channel markFirstRender closes.
func (a *app) firstRenderChan() chan struct{} {
	a.firstRenderInit.Do(func() { a.firstRenderC = make(chan struct{}) })
	return a.firstRenderC
}

// markFirstRender is called when the page's first full render is reported.
func (a *app) markFirstRender() {
	a.firstRenderOnce.Do(func() { close(a.firstRenderChan()) })
}

// cloudPullReady closes after the first render, or after wait, whichever comes
// first. The cloud pull starts the claude CLI, which costs a process tree and
// CPU, so it never competes with the first paint (B20p.2, R2).
func (a *app) cloudPullReady(wait time.Duration) <-chan struct{} {
	ready := make(chan struct{})
	rendered := a.firstRenderChan()
	go func() {
		select {
		case <-rendered:
		case <-time.After(wait):
		}
		close(ready)
	}()
	return ready
}

// startCloudPull runs the Cowork (Cloud) pull supervisor for the app's life.
// It re-reads cloud_pull from burnmon.json every 30 seconds, also while a
// failing run is backing off, so a switch flipped in burnmon.exe counts here
// too, and keeps a.cfg.CloudPull in step for the vendor strip. Off (the
// default) starts no CLI. The first run waits for the first render; a failing
// run backs off (see cloudpull.Supervisor).
func (a *app) startCloudPull() {
	s := cloudpull.NewSupervisor(func() bool {
		on := pricing.ReadCloudPull(a.cloudCfgPath)
		a.mu.Lock()
		a.cfg.CloudPull = on
		a.mu.Unlock()
		return on
	}, snapshotwriter.NewLock(cloudpull.LockPath()))
	s.Ready = a.cloudPullReady(cloudPullReadyWait)
	go s.Run(context.Background(), func(err error) {
		log.Println("cloud pull:", err)
		a.noteCloudPullErr(err, time.Now())
	})
}
