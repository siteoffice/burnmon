//go:build windows || darwin

// apps.go is the app switch of the top bar: bring BurnMon or Herdr to the
// front, or start it. The page sends an id, never a path.
package main

import "errors"

var appIDs = []string{"90days", "terminals"}

var appMissing = map[string]string{
	"90days":    "BurnMon is not open, and burnmon.exe is not beside this program or on the PATH.",
	"terminals": "Herdr is not open, and herdr-app is not on the PATH.",
}

type appState struct {
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}

// appEnv is what the switch asks of the system; a test gives its own.
type appEnv struct {
	off    string                 // why the switch is off on this platform, "" when it works
	window func(id string) uintptr // the app's window, 0 when none
	find   func(id string) string  // the program of the app, "" when not found
	start  func(path string) error
	raise  func(window uintptr)
}

func (e appEnv) status() map[string]appState {
	out := map[string]appState{}
	for _, id := range appIDs {
		switch {
		case e.off != "":
			out[id] = appState{Reason: e.off}
		case e.window(id) != 0 || e.find(id) != "":
			out[id] = appState{OK: true}
		default:
			out[id] = appState{Reason: appMissing[id]}
		}
	}
	return out
}

func (e appEnv) open(id string) error {
	if _, ok := appMissing[id]; !ok {
		return errors.New("unknown app")
	}
	if e.off != "" {
		return errors.New(e.off)
	}
	if h := e.window(id); h != 0 {
		e.raise(h)
		return nil
	}
	if p := e.find(id); p != "" {
		return e.start(p)
	}
	return errors.New(appMissing[id])
}
