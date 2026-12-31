//go:build windows || darwin

package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/winbind"
)

// bindRecorder keeps the bound functions and the script a binding sends back.
type bindRecorder struct {
	winbind.Window
	funcs map[string]interface{}
	js    chan string
}

func (w *bindRecorder) Bind(name string, f interface{}) error { w.funcs[name] = f; return nil }
func (w *bindRecorder) Dispatch(f func())                     { f() }
func (w *bindRecorder) Eval(js string)                        { w.js <- js }

type slowRunner struct {
	controls.Runner
	d time.Duration
}

func (r slowRunner) Run(ctx context.Context, argv []string, dir string) (int, string, error) {
	time.Sleep(r.d)
	return r.Runner.Run(ctx, argv, dir)
}

// quick calls f and fails the test when it holds the window thread.
func quick(t *testing.T, what string, f func()) {
	t.Helper()
	start := time.Now()
	f()
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Errorf("%s held the window for %v", what, d)
	}
}

// A decision that takes 3 seconds leaves the window free the whole time.
func TestSlowStopKeepsWindowFree(t *testing.T) {
	r := newDecisionRig(t)
	w := &bindRecorder{funcs: map[string]interface{}{}, js: make(chan string, 64)}
	r.be.w = w
	r.be.svc.Env.Runner = slowRunner{r.be.svc.Env.Runner, 3 * time.Second}
	bindAll(r.be)
	preview := w.funcs["ccPreviewStart"].(func(string, DecisionRequest))
	run := w.funcs["ccRunStart"].(func(string, string))
	req := DecisionRequest{Control: controls.Approve, Project: "example", Slug: "flow-review"}

	quick(t, "preview", func() { preview("1", req) })
	js := <-w.js
	var reply struct {
		Value controls.PreviewResult `json:"value"`
	}
	raw := strings.TrimSuffix(js[strings.Index(js, `{"value"`):], ")")
	if err := json.Unmarshal([]byte(raw), &reply); err != nil || reply.Value.Token == "" {
		t.Fatalf("preview answer %s: %v", js, err)
	}
	r.clock.add(time.Second)

	quick(t, "run", func() { run("2", reply.Value.Token) })
	done := time.After(10 * time.Second)
	for {
		select {
		case js := <-w.js:
			if !strings.HasPrefix(js, `window.__ccResolve && window.__ccResolve("2", `) {
				continue
			}
			if !strings.Contains(js, `"exit_code":0`) {
				t.Errorf("run answer %s", js)
			}
			return
		case <-done:
			t.Fatal("no answer of the run")
		case <-time.After(200 * time.Millisecond):
			quick(t, "a second press", func() { run("3", "no-such-token") })
			quick(t, "a read", func() { w.funcs["ccControls"].(func() ControlsView)() })
		}
	}
}
