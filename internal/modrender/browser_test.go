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
	View     string                 `json:"view"`
	State    string                 `json:"state"`
	Live     bool                   `json:"live,omitempty"`
	Hidden   bool                   `json:"hidden,omitempty"`
	Shared   map[string]string      `json:"shared,omitempty"`
	Sizes    []size                 `json:"sizes,omitempty"`
	Act      string                 `json:"act,omitempty"`
	Settings map[string]interface{} `json:"settings,omitempty"`
	DirFiles []string               `json:"dir_files,omitempty"`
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

// Run B52, turn B52.4: the repairs of the blind check C:\ZND\10_holding\04_assets\2026-12-16_live-browser-panel_blind_check.md.

func runBrowserAct(t *testing.T, c browserCase) map[string]interface{} {
	t.Helper()
	res, _ := runBrowser(t, []browserCase{c}, false)
	if res[0].Error != "" {
		t.Fatal(res[0].Error)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(res[0].Result, &m); err != nil {
		t.Fatalf("result %s: %v", res[0].Result, err)
	}
	return m
}

func jsonOf(v interface{}) string { b, _ := json.Marshal(v); return string(b) }

// S2: every view clears the picture files when the status is not live, also files it never wrote itself.
func TestBrowserClearsFrameFilesWhenNotLive(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "panel", State: "empty", Live: true, Shared: shownPanel, Sizes: dockSize, Act: `
host.dirFiles = ["100_1.jpg", "100_2.jpg", "note.txt"];
await inst.readStatus(true);
await host.sleepMs(60);
return { unlinked: host.unlinked };`})
	u := jsonOf(m["unlinked"])
	if !strings.Contains(u, "/data/browser/100_1.jpg") || !strings.Contains(u, "/data/browser/100_2.jpg") {
		t.Errorf("a status that is not live must clear the old frame files, unlinked: %s", u)
	}
	if strings.Contains(u, "note.txt") {
		t.Errorf("only .jpg frame files may go, unlinked: %s", u)
	}
}

// S2: a new stream clears the files of old streams (a Herdr restart, a mod reload) and keeps its own.
func TestBrowserNewStreamClearsOldFrameFiles(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, DirFiles: []string{"1_1.jpg", "1_2.jpg"}, Act: frameJS + `
await open();
const s = host.sockets[0];
s.push(frame(Date.now())); await host.sleepMs(90);
return { unlinked: host.unlinked, written: host.written };`})
	u := jsonOf(m["unlinked"])
	if !strings.Contains(u, "/data/browser/1_1.jpg") || !strings.Contains(u, "/data/browser/1_2.jpg") {
		t.Errorf("a new stream must clear the files of old streams, unlinked: %s", u)
	}
	if n := strings.Count(jsonOf(m["written"]), ".jpg"); n != 1 {
		t.Errorf("one frame wanted, got %d", n)
	}
}

// R8: sizes and positions of the host are window px; above zoom 100 percent they are divided by the zoom.
func TestBrowserDividesSizesAndPositionsByZoom(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Settings: map[string]interface{}{"zoom": 1.25}, Act: `
for (const h of host.sizeHandlers()) h({ width: 1250, height: 750 }, cx);
inst.page = { w: 1000, h: 600 };
return { box: inst.box, pt: inst.pagePoint({ local_position: { x: 500, y: 300 } }) };`})
	if jsonOf(m["box"]) != `{"h":600,"w":1000}` {
		t.Errorf("the box at zoom 1.25 must be the size divided by 1.25, got %s", jsonOf(m["box"]))
	}
	if jsonOf(m["pt"]) != `{"x":400,"y":240}` {
		t.Errorf("a click at window px 500,300 at zoom 1.25 lands at 400,240, got %s", jsonOf(m["pt"]))
	}
}

// R9: messages to the page go out one after the other, in order, and none is lost.
func TestBrowserSendsMessagesOneAfterTheOther(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: frameJS + `
await open();
const s = host.sockets[0];
await host.sleepMs(50);
const before = s.sent.length;
for (const k of "abcdefghijkl") inst.keyDown({ keystroke: k, key: k, key_char: k }, cx);
await host.sleepMs(400);
const keys = s.sent.slice(before).filter((m) => m.method === "Input.dispatchKeyEvent");
return { max: s.maxInflight, keys: keys.length, order: keys.filter((m) => m.params.type !== "keyUp").map((m) => m.params.key).join("") };`})
	if jsonOf(m["max"]) != "1" {
		t.Errorf("at most one write at a time on the socket, got %s", jsonOf(m["max"]))
	}
	if jsonOf(m["keys"]) != "24" || jsonOf(m["order"]) != `"abcdefghijkl"` {
		t.Errorf("12 keys give 24 messages in order, got %s %s", jsonOf(m["keys"]), jsonOf(m["order"]))
	}
}

// R10: the page is drawn at the width of the part, at least 900 wide.
func TestBrowserSetsThePageSizeToThePart(t *testing.T) {
	act := frameJS + `
await open();
const s = host.sockets[0];
const o = s.sent.filter((m) => m.method === "Emulation.setDeviceMetricsOverride").map((m) => m.params);
const c = s.sent.filter((m) => m.method === "Page.startScreencast").map((m) => m.params);
return { box: inst.box, o, c };`
	for _, tc := range []struct {
		sizes []size
		w     int
	}{{dockSize, 900}, {centreSize, 1000}} {
		m := runBrowserAct(t, browserCase{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: tc.sizes, Act: act})
		var o []struct{ Width, Height float64 }
		if err := json.Unmarshal([]byte(jsonOf(m["o"])), &o); err != nil || len(o) < 1 {
			t.Fatalf("no page size sent for %v: %s", tc.sizes[0], jsonOf(m["o"]))
		}
		last := o[len(o)-1]
		box := tc.sizes[0]
		if int(last.Width) != tc.w {
			t.Errorf("part %dx%d: page width %v, want %d", box.Width, box.Height, last.Width, tc.w)
		}
		if want := float64(tc.w) * float64(box.Height) / float64(box.Width); last.Height < want-2 || last.Height > want+2 {
			t.Errorf("part %dx%d: page height %v, want about %v", box.Width, box.Height, last.Height, want)
		}
		if !strings.Contains(jsonOf(m["c"]), `"maxWidth":`+jsonOf(tc.w)) {
			t.Errorf("the screencast must ask for width %d: %s", tc.w, jsonOf(m["c"]))
		}
	}
}

// R5: no launch.json is a fact of one worktree.
func TestBrowserNoLaunchJsonIsPerWorktree(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: `
host.execHook = (argv) => argv.join(" ").includes("--dry-run") ? { code: 2, exit_code: 2, stdout: "", stderr: "refused: no .claude\\launch.json in C:/fixture/project-a" } : undefined;
await inst.ask("preview", { folder: "C:/fixture/project-a" }, cx);
return { a: inst.noLaunchHere("C:/fixture/project-a"), b: inst.noLaunchHere("C:/fixture/project-b"), a2: inst.noLaunchHere("c:\fixture\project-a\sub") };`})
	if jsonOf(m["a"]) != "true" || jsonOf(m["b"]) != "false" {
		t.Errorf("no launch.json sticks to every worktree: alpha %s, beta %s", jsonOf(m["a"]), jsonOf(m["b"]))
	}
}

// R6: "the page closed itself" only for a worktree that had a page.
func TestBrowserClosedItselfOnlyForAWorktreeThatHadAPage(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "browser", State: "full", Live: true, Shared: shownFull, Sizes: centreSize, Act: `
inst.render(cx);
host.execHook = (argv) => argv.join(" ").includes("browser status") ? { code: 0, exit_code: 0, stderr: "", stdout: JSON.stringify({ schema: 1, state: "live", reason: "", port: 9333, started_utc: "2027-12-11T20:00:00Z", memory_mb: 1, sessions: 0, windows: [{ folder: "C:/fixture/project-b", url: "http://127.0.0.1:1/", title: "", ws: "ws://127.0.0.1:9333/devtools/page/B1", server: { name: "", port: 0, state: "none", error: "" } }] }) } : undefined;
await inst.readStatus(true);
const closedA = inst.closedHere("C:/fixture/project-a");
const closedC = inst.closedHere("C:/fixture/project-c");
const closedB = inst.closedHere("C:/fixture/project-b");
return { closedA, closedB, closedC };`})
	if jsonOf(m["closedA"]) != "true" || jsonOf(m["closedC"]) != "false" || jsonOf(m["closedB"]) != "false" {
		t.Errorf("closed itself: alpha (had a page) %s, gamma (never) %s, beta (has one) %s", jsonOf(m["closedA"]), jsonOf(m["closedC"]), jsonOf(m["closedB"]))
	}
}

// R7: after Confirm the panel reads the status each second until the server is live or failed, and says "starting".
func TestBrowserReadsStatusEachSecondAfterAPreviewStart(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: `
const doc = (state) => ({ code: 0, exit_code: 0, stderr: "", stdout: JSON.stringify({ schema: 1, state: "live", reason: "", port: 9333, started_utc: "2027-12-11T20:00:00Z", memory_mb: 1, sessions: 0, windows: [{ folder: "C:/fixture/project-a", url: "http://127.0.0.1:5173/", title: "", ws: "ws://127.0.0.1:9333/devtools/page/A1", server: { name: "dev", port: 5173, state, error: "" } }] }) });
let serverState = "starting";
host.execHook = (argv) => {
  const j = argv.join(" ");
  if (j.includes("browser status")) return doc(serverState);
  if (j.includes("browser preview")) return { code: 0, exit_code: 0, stdout: "{}", stderr: "" };
  return undefined;
};
inst.confirm = { kind: "preview", a: { folder: "C:/fixture/project-a" }, plan: { hash: "h", configs: ["web"] }, choose: false, lines: ["x"], name: "project-a" };
await inst.doConfirm(cx);
host.execLog.length = 0;
for (let i = 0; i < 3; i++) { for (const f of host.timers().slice()) f(cx); await host.sleepMs(60); }
const reads = host.execLog.filter((l) => l.includes("browser status")).length;
inst.render(cx);
const word = inst.wordNow();
serverState = "live";
for (let i = 0; i < 2; i++) { for (const f of host.timers().slice()) f(cx); await host.sleepMs(60); }
host.execLog.length = 0;
for (let i = 0; i < 3; i++) { for (const f of host.timers().slice()) f(cx); await host.sleepMs(60); }
const after = host.execLog.filter((l) => l.includes("browser status")).length;
return { reads, word, after };`})
	if jsonOf(m["reads"]) != "3" {
		t.Errorf("a starting server needs a status read at each of 3 ticks, got %s", jsonOf(m["reads"]))
	}
	if jsonOf(m["word"]) != `"starting"` {
		t.Errorf("the state word while the server starts is starting, got %s", jsonOf(m["word"]))
	}
	if jsonOf(m["after"]) != "0" {
		t.Errorf("once the server is live the 10 s rhythm returns, got %s reads in 3 ticks", jsonOf(m["after"]))
	}
}

// R7: the words of the page area while the dev server starts.
func TestBrowserSaysStartingWhileTheServerStarts(t *testing.T) {
	_, out := runBrowser(t, []browserCase{{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: `
host.execHook = (argv) => argv.join(" ").includes("browser status") ? { code: 0, exit_code: 0, stderr: "", stdout: JSON.stringify({ schema: 1, state: "live", reason: "", port: 9333, started_utc: "2027-12-11T20:00:00Z", memory_mb: 1, sessions: 0, windows: [{ folder: "C:/fixture/project-a", url: "http://127.0.0.1:5173/", title: "", ws: "ws://127.0.0.1:9333/devtools/page/A1", server: { name: "dev", port: 5173, state: "starting", error: "" } }] }) } : undefined;
await inst.readStatus(true);
inst.render(cx);
return 1;`}}, true)
	if !strings.Contains(out, "starting the dev server of project-a") {
		t.Error("the page area must say that the dev server of project-a starts")
	}
}

// R4 and R3: the foot strip is tall enough for its rows, and the confirm strip is tall enough for its wrapped lines.
func TestBrowserConfirmStripShowsTheWholeCommand(t *testing.T) {
	m := runBrowserAct(t, browserCase{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: `
const confirmLines = inst.constructor.__eval("confirmLines");
const plan = { folder: "C:/fixture/project-a", configs: ["web"], config: "web", argv: ["C:\\Program Files\\nodejs\\node.exe", "server.js", "alpha", "47311"], cwd: "C:/fixture/project-a", address: "http://127.0.0.1:47311/", env_names: ["API_KEY"], note: "npm runs this script through cmd.exe", hash: "abc" };
inst.confirm = { kind: "preview", a: { folder: "C:/fixture/project-a" }, plan, choose: false, lines: confirmLines(inst.rules, "preview", plan, "", "project-a"), name: "project-a" };
inst.box = { w: 360, h: 300 };
return { lines: inst.confirm.lines, px: inst.stripPx(inst.confirm.lines) };`})
	lines := jsonOf(m["lines"])
	if !strings.Contains(lines, `runs: \"C:\\Program Files\\nodejs\\node.exe\" server.js alpha 47311`) {
		t.Errorf("the strip must show the exact command with quotes around a path with a space: %s", lines)
	}
	if strings.Contains(lines, "znd") {
		t.Errorf("the command is the one of launch.json, not a znd command: %s", lines)
	}
	if px, _ := m["px"].(float64); px < 132 {
		t.Errorf("five lines and the buttons need at least 132 px, got %v", m["px"])
	}
}

// R6: a window that has no socket address while its server is live is a page that closed itself.
func TestBrowserSaysThePageClosedItselfWhenTheWindowHasNoSocket(t *testing.T) {
	_, out := runBrowser(t, []browserCase{{View: "panel", State: "full", Live: true, Shared: shownPanel, Sizes: dockSize, Act: `
host.execHook = (argv) => argv.join(" ").includes("browser status") ? { code: 0, exit_code: 0, stderr: "", stdout: JSON.stringify({ schema: 1, state: "live", reason: "", port: 9333, started_utc: "2027-12-11T20:00:00Z", memory_mb: 1, sessions: 0, windows: [{ folder: "C:/fixture/project-a", url: "http://127.0.0.1:5173/", title: "", ws: "", server: { name: "dev", port: 5173, state: "live", error: "" } }] }) } : undefined;
await inst.readStatus(true);
inst.render(cx);
return 1;`}}, true)
	if !strings.Contains(out, "The page closed itself.") {
		t.Error("a live server with no socket address must say that the page closed itself")
	}
}
