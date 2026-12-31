package browser

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// cdpCaller is a client that stays connected, as a session of an agent does.
type cdpCaller struct {
	t  *testing.T
	w  *wsConn
	id int
}

func (c *cdpCaller) call(method string, params map[string]any) json.RawMessage {
	c.t.Helper()
	c.id++
	msg, _ := json.Marshal(map[string]any{"id": c.id, "method": method, "params": params})
	if err := c.w.writeText(msg); err != nil {
		c.t.Fatal(err)
	}
	c.w.c.SetDeadline(time.Now().Add(10 * time.Second))
	for {
		b, err := c.w.readText()
		if err != nil {
			c.t.Fatal(err)
		}
		var r struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(b, &r) != nil || r.ID != c.id {
			continue
		}
		if r.Error != nil {
			c.t.Fatalf("%s: %s", method, r.Error)
		}
		return r.Result
	}
}

// A page of the live browser cannot put a file on the disk, in the first
// browser context and in one that a client makes itself.
func TestPageCannotDownload(t *testing.T) {
	var chrome *watchProc
	m := realMgr(t, &chrome)
	p := m.E.paths()
	down := lateTempDir(t)
	prefs, _ := json.Marshal(map[string]any{"download": map[string]any{"default_directory": down, "prompt_for_download": false}})
	if err := os.MkdirAll(filepath.Join(p.Profile(), "Default"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Profile(), "Default", "Preferences"), prefs, 0o644); err != nil {
		t.Fatal(err)
	}
	var sent atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file" {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", `attachment; filename="znd-download-probe.bin"`)
			io.WriteString(w, "probe")
			sent.Add(1)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, `<a id="a" href="/file" download>x</a><script>setTimeout(function(){document.getElementById("a").click()},200)</script>`)
	}))
	defer srv.Close()

	ended := make(chan error, 1)
	go func() { ended <- m.Serve() }()
	t.Cleanup(func() {
		os.WriteFile(filepath.Join(p.Requests(), "cleanup.json"), []byte(`{"op":"stop"}`), 0o644)
		select {
		case <-ended:
		case <-time.After(20 * time.Second):
		}
		for i := 0; i < 90 && profileProcs(p.Profile()) > 0; i++ {
			time.Sleep(time.Second)
		}
	})
	var st Status
	for i := 0; i < 400; i++ {
		if st = m.Status(); st.State == "live" || st.State == "failed" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if st.State != "live" {
		t.Fatalf("state %+v", st)
	}
	res, err := http.Get("http://127.0.0.1:" + strconv.Itoa(st.Port) + "/json/version")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		WS string `json:"webSocketDebuggerUrl"`
	}
	json.NewDecoder(res.Body).Decode(&v)
	res.Body.Close()
	w, err := wsDial(v.WS)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	c := &cdpCaller{t: t, w: w}

	open := func(name string, params map[string]any) {
		t.Helper()
		before := sent.Load()
		c.call("Target.createTarget", params)
		for i := 0; i < 100 && sent.Load() == before; i++ {
			time.Sleep(100 * time.Millisecond)
		}
		if sent.Load() == before {
			t.Fatalf("%s: the page never asked for the file", name)
		}
		time.Sleep(3 * time.Second)
		ents, err := os.ReadDir(down)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			t.Errorf("%s: %s is in the download folder", name, e.Name())
		}
	}
	open("first context", map[string]any{"url": srv.URL})
	var made struct {
		ID string `json:"browserContextId"`
	}
	json.Unmarshal(c.call("Target.createBrowserContext", map[string]any{}), &made)
	open("own context", map[string]any{"url": srv.URL, "browserContextId": made.ID, "newWindow": true})
}
