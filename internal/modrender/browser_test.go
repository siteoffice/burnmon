package modrender

// Run B52, turn B52.1: the render tests of the Browser panel mod. The render driver loads herdr-app\mods\browser\main.js
// with a stub of the host kit that holds a fake WebSocket, the frame files and the clock of the window. The tests prove
// the five states at dock width and at centre width, no text under 9 px, no two frames with one name, no draw while the
// window is hidden, and the words "slow, laptop busy".

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

type size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type browserCase struct {
	View   string            `json:"view"`
	State  string            `json:"state"`
	Live   bool              `json:"live,omitempty"`
	Hidden bool              `json:"hidden,omitempty"`
	Shared map[string]string `json:"shared,omitempty"`
	Sizes  []size            `json:"sizes,omitempty"`
	Act    string            `json:"act,omitempty"`
}

type browserResult struct {
	View    string          `json:"view"`
	State   string          `json:"state"`
	Error   string          `json:"error"`
	MinText float64         `json:"min_text"`
	Result  json.RawMessage `json:"result"`
}

// runBrowser runs cases in the driver and returns one result per case. text turns on the text dump of the driver.
func runBrowser(t *testing.T, cases []browserCase, text bool) ([]browserResult, string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	driver, _ := filepath.Abs(filepath.Join("testdata", "driver.js"))
	fixtures, _ := filepath.Abs(filepath.Join("testdata", "fixtures.json"))
	cj, _ := json.Marshal(cases)
	caseFile := filepath.Join(t.TempDir(), "cases.json")
	if err := os.WriteFile(caseFile, cj, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := testexec.Command(node, driver, appHome(t), "browser", "@"+caseFile, fixtures)
	if text {
		cmd.Env = append(os.Environ(), "MODRENDER_TEXT=1")
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var res []browserResult
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var r browserResult
		if json.Unmarshal([]byte(line), &r) != nil {
			t.Fatalf("not a result line: %s", line)
		}
		res = append(res, r)
	}
	if len(res) != len(cases) {
		t.Fatalf("%d of %d cases reported:\n%s", len(res), len(cases), out)
	}
	return res, string(out)
}

var (
	dockSize   = []size{{400, 620}, {400, 620}}
	centreSize = []size{{1000, 640}, {1000, 640}}
	shownPanel = map[string]string{"znd.view": "terminals", "znd.panel": "browser"}
	shownFull  = map[string]string{"znd.view": "browser"}
)

func TestBrowserFiveStatesAtDockAndCentreWidth(t *testing.T) {
	var cases []browserCase
	for _, s := range states {
		cases = append(cases,
			browserCase{View: "panel", State: s, Sizes: dockSize},
			browserCase{View: "panel", State: s, Sizes: dockSize, Live: true, Shared: shownPanel},
			browserCase{View: "browser", State: s, Sizes: centreSize},
			browserCase{View: "browser", State: s, Sizes: centreSize, Live: true, Shared: shownFull},
		)
	}
	res, _ := runBrowser(t, cases, false)
	for i, r := range res {
		if r.Error != "" {
			t.Errorf("view %s state %s (case %d): %s", r.View, r.State, i, r.Error)
		}
		if r.MinText < 9 {
			t.Errorf("view %s state %s (case %d): smallest text is %v px, want 9 or more", r.View, r.State, i, r.MinText)
		}
	}
}

// The sentences of the spec are drawn: the empty state with the worktree name, the dev server error line.
func TestBrowserDrawsItsSentences(t *testing.T) {
	_, out := runBrowser(t, []browserCase{
		{View: "panel", State: "empty", Sizes: dockSize, Live: true, Shared: shownPanel},
		{View: "panel", State: "error", Sizes: dockSize, Live: true, Shared: shownPanel},
		{View: "panel", State: "partial", Sizes: dockSize, Live: true, Shared: shownPanel},
	}, true)
	for _, want := range []string{"No browser runs. Open a terminal in a worktree, then Start preview.", "reading the browser state"} {
		if !strings.Contains(out, want) {
			t.Errorf("the text %q is not drawn", want)
		}
	}
	if !strings.Contains(out, "fixture: the command failed") {
		t.Error("the error state does not show the first error line of the command")
	}
}

const frameJS = `const frame = (ts) => JSON.stringify({ method: "Page.screencastFrame", params: { sessionId: 7, data: "AAAA", metadata: { deviceWidth: 1280, deviceHeight: 720, timestamp: ts / 1000 } } });
const open = async () => { await host.sleepMs(60); inst.render(cx); await host.sleepMs(60); };
`

// No two frames with one name, the last 4 files stay, and each frame is acknowledged.
func TestBrowserFramesHaveNewNamesAndOldOnesGo(t *testing.T) {
	act := frameJS + `
await open();
const s = host.sockets[0];
for (let i = 0; i < 7; i++) { s.push(frame(Date.now())); await host.sleepMs(90); }
await host.sleepMs(50);
return { sockets: host.sockets.length, written: host.written, unlinked: host.unlinked, acks: s.sent.filter((m) => m.method === "Page.screencastFrameAck").length,
  started: s.sent.filter((m) => m.method === "Page.startScreencast").length, url: s.url };`
	res, _ := runBrowser(t, []browserCase{{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: act}}, false)
	if res[0].Error != "" {
		t.Fatal(res[0].Error)
	}
	var r struct {
		Sockets  int      `json:"sockets"`
		Written  []string `json:"written"`
		Unlinked []string `json:"unlinked"`
		Acks     int      `json:"acks"`
		Started  int      `json:"started"`
		URL      string   `json:"url"`
	}
	if err := json.Unmarshal(res[0].Result, &r); err != nil {
		t.Fatal(err)
	}
	if r.Sockets != 1 || r.Started != 1 {
		t.Fatalf("one stream with one screencast start wanted, got %d sockets and %d starts", r.Sockets, r.Started)
	}
	if !strings.HasPrefix(r.URL, "ws://127.0.0.1:") {
		t.Errorf("the socket address %q is not on 127.0.0.1", r.URL)
	}
	if len(r.Written) != 7 {
		t.Fatalf("7 frames wanted on disk, got %d: %v", len(r.Written), r.Written)
	}
	seen := map[string]bool{}
	for _, w := range r.Written {
		if seen[w] {
			t.Errorf("two frames have the name %s", w)
		}
		seen[w] = true
		if !strings.Contains(w, "/data/browser/") || !strings.HasSuffix(w, ".jpg") {
			t.Errorf("frame path %s is not under data/browser as .jpg", w)
		}
	}
	if len(r.Unlinked) != 3 || r.Unlinked[0] != r.Written[0] {
		t.Errorf("the oldest 3 of 7 frames go and the last 4 stay, got unlinked %v", r.Unlinked)
	}
	if r.Acks != 7 {
		t.Errorf("7 frames need 7 receipts, got %d", r.Acks)
	}
}

// A hidden window opens no stream and draws nothing; a window that hides closes the stream it had.
func TestBrowserDrawsNothingWhileHidden(t *testing.T) {
	hiddenAct := `await host.sleepMs(150); inst.render(cx); await host.sleepMs(100);
return { sockets: host.sockets.length, written: host.written.length };`
	closeAct := frameJS + `
await open();
const s = host.sockets[0];
s.push(frame(Date.now())); await host.sleepMs(90);
const before = host.written.length;
host.hiddenNow = true;
inst.render(cx);
await host.sleepMs(20);
s.push(frame(Date.now())); await host.sleepMs(120);
return { before, after: host.written.length, closed: s.closed };`
	res, _ := runBrowser(t, []browserCase{
		{View: "panel", State: "full", Live: true, Hidden: true, Shared: shownPanel, Sizes: dockSize, Act: hiddenAct},
		{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: closeAct},
		{View: "panel", State: "full", Live: true, Shared: map[string]string{"znd.view": "terminals", "znd.panel": "waits"}, Sizes: dockSize, Act: hiddenAct},
	}, false)
	for _, r := range res {
		if r.Error != "" {
			t.Fatal(r.Error)
		}
	}
	var a struct{ Sockets, Written int }
	_ = json.Unmarshal(res[0].Result, &a)
	if a.Sockets != 0 || a.Written != 0 {
		t.Errorf("a hidden window opened %d sockets and wrote %d frames", a.Sockets, a.Written)
	}
	var b struct {
		Before, After int
		Closed        bool
	}
	_ = json.Unmarshal(res[1].Result, &b)
	if b.Before != 1 || b.After != b.Before || !b.Closed {
		t.Errorf("a window that hides must close the stream and write no more: %+v", b)
	}
	_ = json.Unmarshal(res[2].Result, &a)
	if a.Sockets != 0 || a.Written != 0 {
		t.Errorf("a panel that is not shown opened %d sockets and wrote %d frames", a.Sockets, a.Written)
	}
}

// Slow: the panel shows the words next to the state word; not slow: it does not.
func TestBrowserShowsSlowLaptopWords(t *testing.T) {
	act := `await host.sleepMs(100); inst.slowSt = { slow: SLOW, lateSince: 0, calmSince: 0 }; inst.render(cx); return 1;`
	_, slowOut := runBrowser(t, []browserCase{{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: strings.Replace(act, "SLOW", "true", 1)}}, true)
	if !strings.Contains(slowOut, "slow, laptop busy") {
		t.Error("the slow words are not drawn while the laptop is slow")
	}
	_, calmOut := runBrowser(t, []browserCase{{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: strings.Replace(act, "SLOW", "false", 1)}}, true)
	if strings.Contains(calmOut, "slow, laptop busy") {
		t.Error("the slow words are drawn while the laptop is not slow")
	}
}
