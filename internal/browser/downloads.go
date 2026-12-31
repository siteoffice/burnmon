package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// guardDownloads tells the Chrome at port to deny every download. Chrome takes that back when the client that said it
// leaves, so the connection stays open until stop. A browser context that another client makes has a setting of its
// own, so each new context gets the same word as soon as its first target shows. lost closes when the connection ends:
// from then on downloads are allowed again.
func guardDownloads(port int) (lost <-chan struct{}, stop func(), err error) {
	hc := http.Client{Timeout: 3 * time.Second}
	resp, err := hc.Get(fmt.Sprintf("http://127.0.0.1:%d/json/version", port))
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	var v struct {
		WS string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&v); err != nil {
		return nil, nil, err
	}
	w, err := wsDial(v.WS)
	if err != nil {
		return nil, nil, err
	}
	id := 0
	send := func(method string, params map[string]any) error {
		id++
		msg, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
		return w.writeText(msg)
	}
	deny := func(context string) error {
		p := map[string]any{"behavior": "deny"}
		if context != "" {
			p["browserContextId"] = context
		}
		return send("Browser.setDownloadBehavior", p)
	}
	// The first answer must be a yes: without it nothing is denied.
	if err := deny(""); err != nil {
		w.Close()
		return nil, nil, err
	}
	for {
		b, err := w.readText()
		if err != nil {
			w.Close()
			return nil, nil, err
		}
		var r struct {
			ID    int             `json:"id"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(b, &r) != nil || r.ID != 1 {
			continue
		}
		if r.Error != nil {
			w.Close()
			return nil, nil, errors.New(string(r.Error))
		}
		break
	}
	if err := send("Target.setDiscoverTargets", map[string]any{"discover": true}); err != nil {
		w.Close()
		return nil, nil, err
	}
	w.c.SetDeadline(time.Time{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		seen := map[string]bool{}
		for {
			b, err := w.readText()
			if err != nil {
				return
			}
			var e struct {
				Method string `json:"method"`
				Params struct {
					TargetInfo struct {
						Context string `json:"browserContextId"`
					} `json:"targetInfo"`
				} `json:"params"`
			}
			if json.Unmarshal(b, &e) != nil || e.Method != "Target.targetCreated" {
				continue
			}
			if c := e.Params.TargetInfo.Context; c != "" && !seen[c] {
				seen[c] = true
				if deny(c) != nil {
					w.Close()
				}
			}
		}
	}()
	return done, w.Close, nil
}
