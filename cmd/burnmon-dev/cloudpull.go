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

// The first cloud pull starts cloudPullReadyAfter after the first render, never
// before. cloudPullReadyFallback is the longest it waits for that render: a page
// that never reports one must not keep the pull off for good.
const (
	cloudPullReadyAfter    = 60 * time.Second
	cloudPullReadyFallback = 5 * time.Minute
)

// firstRenderChan is the channel markFirstRender closes.
func (a *app) firstRenderChan() chan struct{} {
	a.firstRenderInit.Do(func() { a.firstRenderC = make(chan struct{}) })
	return a.firstRenderC
}

// markFirstRender is called when the page's first full render is reported.
func (a *app) markFirstRender() {
	a.firstRenderOnce.Do(func() { close(a.firstRenderChan()) })
}

// cloudPullReady closes `after` after the first render, or `after` after the
// fallback when no render is reported. The cloud pull starts the claude CLI,
// which costs a process tree and CPU, so it never competes with the first
// paint or the seconds after it (B20p.2, R2; N1.2).
func (a *app) cloudPullReady(after, fallback time.Duration) <-chan struct{} {
	ready := make(chan struct{})
	rendered := a.firstRenderChan()
	go func() {
		select {
		case <-rendered:
		case <-time.After(fallback):
		}
		time.Sleep(after)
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
	s.Ready = a.cloudPullReady(cloudPullReadyAfter, cloudPullReadyFallback)
	go s.Run(context.Background(), func(err error) {
		log.Println("cloud pull:", err)
		a.noteCloudPullErr(err, time.Now())
	})
}
