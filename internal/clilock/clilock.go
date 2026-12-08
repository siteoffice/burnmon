// Package clilock is the one-at-a-time lock for every start of the claude CLI in this
// process: the cloud pull, its auth status read and the agent view poller. It is its own
// package so that cloudpull and snapshotwriter can both take it without importing each other.
package clilock

import "sync"

var mu sync.Mutex

// Lock waits for the lock and returns the func that releases it. The caller runs the
// process, then calls unlock.
func Lock() (unlock func()) {
	mu.Lock()
	return mu.Unlock
}
