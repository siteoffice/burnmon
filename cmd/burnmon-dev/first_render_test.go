//go:build windows || darwin

package main

import (
	"testing"
	"time"
)

// markFirstRender closes the channel the cloud pull waits on, once, and a
// second call is safe (B20p.2, R2).
func TestMarkFirstRenderClosesOnce(t *testing.T) {
	a := &app{}
	ch := a.firstRenderChan()
	select {
	case <-ch:
		t.Fatal("first render channel is closed before the page rendered")
	default:
	}
	a.markFirstRender()
	a.markFirstRender()
	select {
	case <-ch:
	default:
		t.Fatal("markFirstRender did not close the channel")
	}
}

// The cloud pull is released by the first render, or by the safety wait when
// the page never reports one, so it cannot stay off for good.
func TestCloudPullReadyByRenderOrTimeout(t *testing.T) {
	a := &app{}
	ready := a.cloudPullReady(time.Hour)
	select {
	case <-ready:
		t.Fatal("ready before the first render")
	case <-time.After(100 * time.Millisecond):
	}
	a.markFirstRender()
	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("first render did not release the cloud pull")
	}

	b := &app{}
	select {
	case <-b.cloudPullReady(50 * time.Millisecond):
	case <-time.After(2 * time.Second):
		t.Fatal("the safety wait did not release the cloud pull")
	}
}
