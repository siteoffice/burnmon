//go:build windows || darwin

package main

import (
	"time"

	"burnmon/internal/snapshot"
	"burnmon/internal/waitlist"
)

// waitingFor is the red number and the small things of Glass, from the
// waiting list of the tree and the snapshot: the count the Control Centre
// uses. nil without a current snapshot: then nothing is measured.
func waitingFor(foremanRoot string, r snapshot.Reading, now time.Time) *waitlist.Count {
	if r.Status != snapshot.StatusOK || r.Snapshot == nil {
		return nil
	}
	c := waitlist.Join(waitlist.Read(waitlist.Find(foremanRoot), now), r.Snapshot.WaitItems)
	return &c
}
