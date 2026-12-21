package browserpanel

// Run B52, turn B52.1: the tests of the Browser panel mod. The pure rules of main.js (the status read, the frame names,
// the limit, the slow laptop rule of the contract section 4a, the frame files kept, the position scaling, the keys, the
// argument lists and the confirm lines) run in node on the real source: everything above the base helpers of main.js is
// cut out and run. The class that draws is checked by source and by the render driver in internal\modrender.

import (
	"burnmon/internal/settings"
	"burnmon/internal/testexec"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const herdrRoot = "../.."

func readFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("cannot read %s: %v", rel, err)
	}
	return string(b)
}

// pureBlock is the part of main.js above the base helpers: only plain functions and constants.
func pureBlock(t *testing.T) string {
	t.Helper()
	src := readFile(t, "main.js")
	i := strings.LastIndex(src, "\nimport ")
	if i < 0 {
		t.Fatal("no import line in main.js")
	}
	i += 1 + strings.Index(src[i+1:], "\n")
	j := strings.Index(src, "// Base helpers of run B36")
	if j < 0 || j < i {
		t.Fatal("base helpers marker not found in main.js")
	}
	return src[i:j]
}

// runJS runs a scenario in node against the pure block and rules.json. The scenario sets `out`.
func runJS(t *testing.T, scenario string) map[string]interface{} {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	var b strings.Builder
	b.WriteString("const rules = " + readFile(t, "rules.json") + ";\n")
	b.WriteString(pureBlock(t))
	b.WriteString("\nlet out = {};\n" + scenario + "\nconsole.log(JSON.stringify(out));")
	res, err := testexec.Command(node, "-e", b.String()).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, res)
	}
	line := strings.TrimSpace(string(res))
	if i := strings.LastIndex(line, "\n"); i >= 0 {
		line = line[i+1:]
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("node output %q: %v", res, err)
	}
	return m
}

func j(m map[string]interface{}, k string) string { b, _ := json.Marshal(m[k]); return string(b) }

func TestSlowLaptopRule(t *testing.T) {
	m := runJS(t, `
// frames reach the screen 600 ms late for 3 s: slow, and the limit falls to 5
let st = null, t0 = 1000000;
for (let ms = 0; ms <= 2900; ms += 100) st = slowStep(rules, st, t0 + ms, 600);
out.before3s = st.slow;
st = slowStep(rules, st, t0 + 3000, 600);
out.after3s = st.slow;
out.limitSlow = limitFor(rules, "15", true);
out.limitSlowMax = limitFor(rules, "max", true);
out.limitSlowFive = limitFor(rules, "5", true);
out.limitOld = limitFor(rules, "15", false);
// one calm frame in between breaks the 3 s run
let b = null;
for (let ms = 0; ms <= 2900; ms += 100) b = slowStep(rules, b, t0 + ms, ms === 1500 ? 100 : 600);
out.broken = b.slow;
// back to the old limit after 10 s under 250 ms, not before
let c = { slow: true, lateSince: 0, calmSince: 0 };
for (let ms = 0; ms <= 9900; ms += 100) c = slowStep(rules, c, t0 + ms, 100);
out.at9s = c.slow;
c = slowStep(rules, c, t0 + 10000, 100);
out.at10s = c.slow;
out.limitBack = limitFor(rules, "15", c.slow);
// a frame between 250 and 500 ms late holds slow on, and restarts the 10 s
let d = { slow: true, lateSince: 0, calmSince: 0 };
for (let ms = 0; ms <= 8000; ms += 100) d = slowStep(rules, d, t0 + ms, 100);
d = slowStep(rules, d, t0 + 8100, 300);
for (let ms = 8200; ms <= 17000; ms += 100) d = slowStep(rules, d, t0 + ms, 100);
out.restarted = d.slow;
`)
	if j(m, "before3s") != "false" || j(m, "after3s") != "true" {
		t.Errorf("slow needs 3 s of lateness over 500 ms: before %s, after %s", j(m, "before3s"), j(m, "after3s"))
	}
	if j(m, "limitSlow") != "5" || j(m, "limitSlowMax") != "5" || j(m, "limitSlowFive") != "5" || j(m, "limitOld") != "15" {
		t.Errorf("limits wrong: slow %s, slow max %s, slow 5 %s, old %s", j(m, "limitSlow"), j(m, "limitSlowMax"), j(m, "limitSlowFive"), j(m, "limitOld"))
	}
	if j(m, "broken") != "false" {
		t.Error("a calm sample inside the 3 s must break the run")
	}
	if j(m, "at9s") != "true" || j(m, "at10s") != "false" || j(m, "limitBack") != "15" {
		t.Errorf("the old limit returns after 10 s under 250 ms: at 9 s %s, at 10 s %s, limit %s", j(m, "at9s"), j(m, "at10s"), j(m, "limitBack"))
	}
	if j(m, "restarted") != "true" {
		t.Error("a sample between 250 and 500 ms must restart the 10 s of calm")
	}
}

// A still page sends almost no frames, so only the 1 s timer feeds the rule. A timer on time is calm: never slow.
func TestStillPageIsNotSlow(t *testing.T) {
	m := runJS(t, `
let st = null, t0 = 5000000;
for (let s = 0; s < 120; s++) st = slowStep(rules, st, t0 + s * 1000, 3);
out.slow = st.slow;
out.late = frameLate(t0, 0);
out.lateFrame = frameLate(t0, (t0 - 700) / 1000);
`)
	if j(m, "slow") != "false" {
		t.Error("a still page with a timer on time must not be slow")
	}
	if j(m, "late") != "0" || j(m, "lateFrame") != "700" {
		t.Errorf("frame lateness: no stamp %s (want 0), 700 ms late %s", j(m, "late"), j(m, "lateFrame"))
	}
}

// A late 1 s timer alone makes the panel slow.
func TestLateTimerMakesItSlow(t *testing.T) {
	m := runJS(t, `
let st = null, t0 = 9000000;
for (let s = 0; s <= 4; s++) st = slowStep(rules, st, t0 + s * 1000, 900);
out.slow = st.slow;
`)
	if j(m, "slow") != "true" {
		t.Error("a timer more than 500 ms late for 3 s must make the panel slow")
	}
}

func TestFrameNamesLimitAndFilesKept(t *testing.T) {
	m := runJS(t, `
const names = []; for (let n = 1; n <= 50; n++) names.push(framePath(rules, 1700, n));
out.unique = new Set(names).size;
out.first = names[0];
out.twoStarts = framePath(rules, 1700, 1) !== framePath(rules, 1701, 1);
const t = trimFrames(names.slice(0, 7), rules.frames.keep);
out.keep = t.keep.map((p) => p.split("_")[1]);
out.drop = t.drop.length;
out.few = trimFrames(["a", "b"], 4);
out.draw = [shouldDraw(15, 0, 1000), shouldDraw(15, 1000, 1030), shouldDraw(15, 1000, 1070), shouldDraw(5, 1000, 1150), shouldDraw(5, 1000, 1200), shouldDraw(60, 1000, 1016)];
out.fps = [limitFor(rules, undefined, false), limitFor(rules, "5", false), limitFor(rules, "15", false), limitFor(rules, "max", false), limitFor(rules, "nonsense", false)];
`)
	if j(m, "unique") != "50" || j(m, "first") != `"data/browser/1700_1.jpg"` || j(m, "twoStarts") != "true" {
		t.Errorf("frame names: unique %s, first %s, new start gives new name %s", j(m, "unique"), j(m, "first"), j(m, "twoStarts"))
	}
	if j(m, "keep") != `["4.jpg","5.jpg","6.jpg","7.jpg"]` || j(m, "drop") != "3" {
		t.Errorf("the last 4 stay: keep %s, drop %s", j(m, "keep"), j(m, "drop"))
	}
	if j(m, "few") != `{"drop":[],"keep":["a","b"]}` {
		t.Errorf("fewer than 4 files: %s", j(m, "few"))
	}
	if j(m, "draw") != "[true,false,true,false,true,true]" {
		t.Errorf("the limit by gap: %s", j(m, "draw"))
	}
	if j(m, "fps") != "[15,5,15,60,15]" {
		t.Errorf("limits of the setting: %s", j(m, "fps"))
	}
}

func TestStreamWantedAndLocalAddress(t *testing.T) {
	m := runJS(t, `
const doc = { state: "live", windows: [] };
const win = { ws: "ws://127.0.0.1:9333/devtools/page/AB12-cd_3" };
out.wanted = streamWanted(true, false, doc, win);
out.notShown = streamWanted(false, false, doc, win);
out.hidden = streamWanted(true, true, doc, win);
out.off = streamWanted(true, false, { state: "off", windows: [] }, win);
out.noPage = streamWanted(true, false, doc, null);
out.addr = ["ws://127.0.0.1:9333/devtools/page/AB", "ws://localhost:9333/devtools/page/AB", "ws://192.168.1.4:9333/devtools/page/AB", "ws://127.0.0.1.evil.com:9333/devtools/page/AB", "wss://127.0.0.1:9333/devtools/page/AB", "ws://127.0.0.1:9333/devtools/browser/AB", "http://127.0.0.1:9333/"].map(localWs);
out.word = [stateWord(null, false), stateWord({ state: "live" }, false), stateWord({ state: "live" }, true), stateWord({ state: "starting" }, false), stateWord({ state: "failed" }, false), stateWord({ state: "weird" }, false), stateWord({ state: "off" }, true)];
`)
	if j(m, "wanted") != "true" || j(m, "notShown") != "false" || j(m, "hidden") != "false" || j(m, "off") != "false" || j(m, "noPage") != "false" {
		t.Errorf("the stream runs only while shown, visible, live and with a page: %v", m)
	}
	if j(m, "addr") != "[true,false,false,false,false,false,false]" {
		t.Errorf("only ws://127.0.0.1 page addresses are opened: %s", j(m, "addr"))
	}
	if j(m, "word") != `["off","live","paused","starting","failed","failed","off"]` {
		t.Errorf("state words: %s", j(m, "word"))
	}
}

func TestPickWindowByFolder(t *testing.T) {
	m := runJS(t, `
const doc = { state: "live", windows: [{ folder: "C:\\proj", ws: "a" }, { folder: "C:\\proj\\wt\\feat", ws: "b" }, { folder: "C:\\other", ws: "c" }] };
const ws = (cwd) => { const w = pickWindow(doc, cwd); return w ? w.ws : null; };
out.exact = ws("C:\\proj\\wt\\feat");
out.inside = ws("c:/proj/wt/feat/src/deep");
out.parent = ws("C:\\proj\\sub");
out.other = ws("C:\\other\\");
out.none = ws("D:\\nowhere");
out.prefix = ws("C:\\projects");
out.empty = ws("");
out.name = lastPart("C:\\ZND\\worktrees\\live-browser\\");
`)
	if j(m, "exact") != `"b"` || j(m, "inside") != `"b"` || j(m, "parent") != `"a"` || j(m, "other") != `"c"` {
		t.Errorf("the page of the worktree of the focused terminal: %v", m)
	}
	if j(m, "none") != "null" || j(m, "prefix") != "null" || j(m, "empty") != "null" || j(m, "name") != `"live-browser"` {
		t.Errorf("no match must give no page: %v", m)
	}
}

func TestPositionScalingFromPictureToPage(t *testing.T) {
	m := runJS(t, `
// the page is 1280x720, the area 640x400: scale 0.5, the picture is 640x360, margin 20 above and below
out.centre = scalePoint({ x: 320, y: 200 }, { w: 640, h: 400 }, { w: 1280, h: 720 });
out.corner = scalePoint({ x: 0, y: 20 }, { w: 640, h: 400 }, { w: 1280, h: 720 });
out.margin = scalePoint({ x: 100, y: 10 }, { w: 640, h: 400 }, { w: 1280, h: 720 });
out.far = scalePoint({ x: 640, y: 380 }, { w: 640, h: 400 }, { w: 1280, h: 720 });
// the area is taller: margin left and right
out.tall = scalePoint({ x: 100, y: 100 }, { w: 200, h: 400 }, { w: 400, h: 200 });
out.size = pictureSize({ w: 640, h: 400 }, { w: 1280, h: 720 });
out.sizeTall = pictureSize({ w: 200, h: 400 }, { w: 400, h: 200 });
out.noBox = scalePoint({ x: 1, y: 1 }, { w: 0, h: 0 }, { w: 1280, h: 720 });
out.noPage = scalePoint({ x: 1, y: 1 }, { w: 640, h: 400 }, { w: 0, h: 0 });
out.noLocal = scalePoint(undefined, { w: 640, h: 400 }, { w: 1280, h: 720 });
out.params = screencastParams(rules, 400);
out.paramsWide = screencastParams(rules, 1500.7);
`)
	if j(m, "centre") != `{"x":640,"y":360}` || j(m, "corner") != `{"x":0,"y":0}` || j(m, "far") != `{"x":1280,"y":720}` {
		t.Errorf("scaling: centre %s corner %s far %s", j(m, "centre"), j(m, "corner"), j(m, "far"))
	}
	if j(m, "margin") != "null" || j(m, "noBox") != "null" || j(m, "noPage") != "null" || j(m, "noLocal") != "null" {
		t.Errorf("a position outside the picture gives null: %v", m)
	}
	if j(m, "tall") != `{"x":0,"y":0}` && j(m, "tall") != "null" {
		t.Errorf("tall: %s", j(m, "tall"))
	}
	if j(m, "size") != `{"h":360,"w":640}` || j(m, "sizeTall") != `{"h":100,"w":200}` {
		t.Errorf("picture size: %s %s", j(m, "size"), j(m, "sizeTall"))
	}
	if !strings.Contains(j(m, "params"), `"maxWidth":900`) || !strings.Contains(j(m, "paramsWide"), `"maxWidth":1500`) || !strings.Contains(j(m, "params"), `"format":"jpeg"`) {
		t.Errorf("the page is drawn at the width of the part, at least 900: %s %s", j(m, "params"), j(m, "paramsWide"))
	}
}

// At zoom 1.25 Herdr reports the area and the click in logical pixels that are 1.25 times smaller. The same spot of
// the picture must give the same spot in the page at both zooms.
func TestPositionScalingAtZoomOneAndOneQuarter(t *testing.T) {
	m := runJS(t, `
const page = { w: 1280, h: 720 };
const z = 1.25;
const at = (zoom, x, y) => scalePoint({ x: x / zoom, y: y / zoom }, { w: 800 / zoom, h: 500 / zoom }, page);
out.centre1 = at(1, 400, 250);
out.centre125 = at(z, 400, 250);
out.corner1 = at(1, 200, 125);
out.corner125 = at(z, 200, 125);
out.margin125 = at(z, 100, 5);
out.size1 = pictureSize({ w: 800, h: 500 }, page);
out.size125 = pictureSize({ w: 800 / z, h: 500 / z }, page);
`)
	if j(m, "centre1") != `{"x":640,"y":360}` || j(m, "centre1") != j(m, "centre125") {
		t.Errorf("centre: zoom 1 %s, zoom 1.25 %s", j(m, "centre1"), j(m, "centre125"))
	}
	if j(m, "corner1") != j(m, "corner125") || j(m, "corner1") == "null" {
		t.Errorf("corner: zoom 1 %s, zoom 1.25 %s", j(m, "corner1"), j(m, "corner125"))
	}
	if j(m, "margin125") != "null" {
		t.Errorf("a position in the margin gives null at zoom 1.25: %s", j(m, "margin125"))
	}
	if j(m, "size1") != `{"h":500,"w":800}` && j(m, "size1") != `{"h":450,"w":800}` {
		t.Errorf("picture size at zoom 1: %s", j(m, "size1"))
	}
	if j(m, "size125") != `{"h":360,"w":640}` {
		t.Errorf("picture size at zoom 1.25: %s", j(m, "size125"))
	}
}

// The key and the values of rules.json are the ones of the one settings table, so the Settings page and the panel
// cannot drift apart.
func TestBrowserFpsSettingMatchesTable(t *testing.T) {
	raw, err := os.ReadFile("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	var rules struct {
		Setting    string         `json:"setting"`
		FpsDefault string         `json:"fps_default"`
		Fps        map[string]int `json:"fps"`
	}
	if err := json.Unmarshal(raw, &rules); err != nil {
		t.Fatal(err)
	}
	s, ok := settings.Find(rules.Setting)
	if !ok || s.Key != "browser_fps" {
		t.Fatalf("setting %q is not in the table", rules.Setting)
	}
	if s.Default != rules.FpsDefault || len(s.Values) != len(rules.Fps) {
		t.Errorf("default %q values %d against rules %q %d", s.Default, len(s.Values), rules.FpsDefault, len(rules.Fps))
	}
	for _, v := range s.Values {
		if rules.Fps[v.Value] <= 0 {
			t.Errorf("value %q has no frame limit in rules.json", v.Value)
		}
	}
	m := runJS(t, `
out.five = limitFor(rules, "5", false);
out.fifteen = limitFor(rules, "15", false);
out.max = limitFor(rules, "max", false);
out.none = limitFor(rules, undefined, false);
out.junk = limitFor(rules, "7", false);
`)
	if j(m, "five") != "5" || j(m, "fifteen") != "15" || j(m, "max") != "60" || j(m, "none") != "15" || j(m, "junk") != "15" {
		t.Errorf("limits: %v", m)
	}
}

// The address field takes http and https only. Anything else is refused in the panel, before znd is asked.
func TestAddressFieldTakesHttpAndHttpsOnly(t *testing.T) {
	m := runJS(t, `
out.ok = ["http://127.0.0.1:5173/", "https://example.com", " https://example.com/a?b=1 "].map(addressOk);
out.bad = ["file:///C:/x", "javascript:alert(1)", "ftp://example.com", "example.com", "", "chrome://settings", "http://"].map(addressOk);
`)
	if j(m, "ok") != "[true,true,true]" || j(m, "bad") != "[false,false,false,false,false,false,false]" {
		t.Errorf("address check: ok %s bad %s", j(m, "ok"), j(m, "bad"))
	}
}

func TestKeysMouseAndEscape(t *testing.T) {
	m := runJS(t, `
const mods = (o) => Object.assign({ shift: false, control: false, alt: false, platform: false, function: false }, o || {});
out.a = keyParams({ key: "a", keystroke: "a", key_char: "a", modifiers: mods() });
out.enter = keyParams({ key: "enter", keystroke: "enter", modifiers: mods() })[0];
out.left = keyParams({ key: "left", keystroke: "left", modifiers: mods({ shift: true }) })[0];
out.ctrlA = keyParams({ key: "a", keystroke: "ctrl-a", key_char: "a", modifiers: mods({ control: true }) })[0];
out.down = mouseParams("mousePressed", { x: 1, y: 2 }, "right", 2, mods({ alt: true }));
out.move = mouseParams("mouseMoved", { x: 1, y: 2 }, "left", 0, mods());
out.wheel = wheelParams({ x: 5, y: 6 }, { delta: { x: 0, y: -40 }, modifiers: mods() });
out.wheelLines = wheelParams({ x: 5, y: 6 }, { delta: { x: 0, y: 0 }, delta_lines: { x: 0, y: 3 }, modifiers: mods() });
let e = { lastMs: 0 };
const first = escapeStep(rules, e, 10000);
const second = escapeStep(rules, first.st, 10500);
const late = escapeStep(rules, first.st, 12000);
out.esc = [first.release, second.release, late.release];
`)
	if !strings.Contains(j(m, "a"), `"text":"a"`) || !strings.Contains(j(m, "a"), `"type":"keyDown"`) || !strings.Contains(j(m, "a"), `"type":"keyUp"`) {
		t.Errorf("a printable key types its text: %s", j(m, "a"))
	}
	if !strings.Contains(j(m, "enter"), `"windowsVirtualKeyCode":13`) || !strings.Contains(j(m, "enter"), `"text":"\r"`) {
		t.Errorf("enter: %s", j(m, "enter"))
	}
	if !strings.Contains(j(m, "left"), `"rawKeyDown"`) || !strings.Contains(j(m, "left"), `"modifiers":8`) || !strings.Contains(j(m, "left"), `"windowsVirtualKeyCode":37`) {
		t.Errorf("left with shift: %s", j(m, "left"))
	}
	if strings.Contains(j(m, "ctrlA"), `"text"`) || !strings.Contains(j(m, "ctrlA"), `"modifiers":2`) {
		t.Errorf("ctrl-a types no text: %s", j(m, "ctrlA"))
	}
	if j(m, "down") != `{"button":"right","clickCount":2,"modifiers":1,"type":"mousePressed","x":1,"y":2}` {
		t.Errorf("mouse down: %s", j(m, "down"))
	}
	if strings.Contains(j(m, "move"), "button") {
		t.Errorf("a move has no button: %s", j(m, "move"))
	}
	if !strings.Contains(j(m, "wheel"), `"deltaY":40`) || !strings.Contains(j(m, "wheelLines"), `"deltaY":-300`) {
		t.Errorf("wheel: %s %s", j(m, "wheel"), j(m, "wheelLines"))
	}
	if j(m, "esc") != "[false,true,false]" {
		t.Errorf("Esc twice gives the keyboard back, once or late does not: %s", j(m, "esc"))
	}
}

func TestActArgumentsAndConfirmLines(t *testing.T) {
	m := runJS(t, `
out.dry = actArgv(rules, "preview", { mode: "dry", folder: "C:\\wt" });
out.dryCfg = actArgv(rules, "preview", { mode: "dry", folder: "C:\\wt", config: "web" });
out.yes = actArgv(rules, "preview", { mode: "yes", folder: "C:\\wt", config: "web", hash: "abc123" });
out.addr = actArgv(rules, "address", { mode: "yes", folder: "C:\\wt", url: "https://example.com/", hash: "h" });
out.stopOne = actArgv(rules, "preview_stop", { mode: "yes", folder: "C:\\wt" });
out.stopAll = actArgv(rules, "stop", { mode: "dry" });
out.start = actArgv(rules, "start", { mode: "yes" });
const plan = { folder: "C:\\wt", configs: ["web"], config: "web", argv: ["node", "server.js", "--port", "5173"], cwd: "C:\\wt", address: "http://127.0.0.1:5173/", port: 5173, env_names: ["API_KEY", "MODE"], note: "npm runs this script through cmd.exe", hash: "abc" };
out.lines = confirmLines(rules, "preview", plan, "", "wt");
out.stopLines = [confirmLines(rules, "stop", null, "", ""), confirmLines(rules, "preview_stop", null, "", "wt"), confirmLines(rules, "start", null, "would start the browser", "")];
out.choice = [needsChoice({ configs: ["a", "b"], hash: "" }), needsChoice({ configs: ["a"], hash: "x" }), needsChoice({ configs: ["a", "b"], hash: "x" })];
out.nolaunch = [noLaunch("refused: no .claude\\launch.json in C:\\wt; give an address with --url instead"), noLaunch("refused: not a folder")];
`)
	if j(m, "dry") != `["browser","preview","--folder","C:\\wt","--dry-run"]` || j(m, "dryCfg") != `["browser","preview","--folder","C:\\wt","--config","web","--dry-run"]` {
		t.Errorf("dry run lists: %s %s", j(m, "dry"), j(m, "dryCfg"))
	}
	if j(m, "yes") != `["browser","preview","--folder","C:\\wt","--config","web","--yes","--seen","abc123"]` {
		t.Errorf("confirmed preview: %s", j(m, "yes"))
	}
	if j(m, "addr") != `["browser","preview","--folder","C:\\wt","--url","https://example.com/","--yes","--seen","h"]` {
		t.Errorf("confirmed address: %s", j(m, "addr"))
	}
	if j(m, "stopOne") != `["browser","preview-stop","--folder","C:\\wt","--yes"]` || j(m, "stopAll") != `["browser","stop","--dry-run"]` || j(m, "start") != `["browser","start","--yes"]` {
		t.Errorf("stop and start lists: %s %s %s", j(m, "stopOne"), j(m, "stopAll"), j(m, "start"))
	}
	lines := j(m, "lines")
	for _, want := range []string{"node server.js --port 5173", "http://127.0.0.1:5173/", "API_KEY, MODE", "cmd.exe", `C:\\wt`} {
		if !strings.Contains(lines, want) {
			t.Errorf("the confirm lines lack %q: %s", want, lines)
		}
	}
	if j(m, "choice") != "[true,false,false]" || j(m, "nolaunch") != "[true,false]" {
		t.Errorf("choice and no launch.json: %s %s", j(m, "choice"), j(m, "nolaunch"))
	}
	if !strings.Contains(j(m, "stopLines"), "ends the browser, every dev server and every page") || !strings.Contains(j(m, "stopLines"), "ends the dev server and the page of wt") {
		t.Errorf("stop lines: %s", j(m, "stopLines"))
	}
}

func TestStatusReadAndDriverLine(t *testing.T) {
	m := runJS(t, `
out.good = parseStatus('{"schema":1,"state":"live","windows":[]}') !== null;
out.bad = [parseStatus("nope"), parseStatus("{}"), parseStatus('{"state":"live"}'), parseStatus("null")].map((x) => x === null);
out.due = [statusDue(rules, 0, 1000, true, false), statusDue(rules, 1000, 5000, true, false), statusDue(rules, 1000, 11000, true, false), statusDue(rules, 1000, 5000, true, true), statusDue(rules, 0, 9e9, false, true)];
const now = Date.parse("2026-12-16T12:00:00Z");
out.line = driverLine(rules, { state: "live", sessions: 1, memory_mb: 412, started_utc: "2026-12-16T11:30:00Z" }, now);
out.you = driverLine(rules, { state: "live", sessions: 0, memory_mb: 0, started_utc: "" }, now);
out.off = driverLine(rules, { state: "off" }, now);
out.state = [stateText(rules, "live", true), stateText(rules, "live", false), stateText(rules, "paused", true)];
out.empty = [emptyText(rules, "", "wt", false, false), emptyText(rules, "", "", false, false), emptyText(rules, "", "wt", true, false), emptyText(rules, "nopage", "wt", false, false), emptyText(rules, "", "wt", false, true)];
out.fail = [failText(rules, { code: 1, stdout: "", stderr: "Chrome not found; install it" }), failText(rules, { code: -1, stdout: "", stderr: "Error: program not found", rejected: true }), failText(rules, { code: 2, stdout: "", stderr: "" }), failText(rules, { code: 0, stdout: "", stderr: "" }), failText(rules, { code: 0, stdout: "{}", stderr: "" })];
`)
	if j(m, "good") != "true" || j(m, "bad") != "[true,true,true,true]" {
		t.Errorf("status document: good %s, bad %s", j(m, "good"), j(m, "bad"))
	}
	if j(m, "due") != "[true,false,true,true,false]" {
		t.Errorf("status read due: %s", j(m, "due"))
	}
	if j(m, "line") != `"a session is attached | 412 MB | up 30 min"` || j(m, "you") != `"only you"` || j(m, "off") != `""` {
		t.Errorf("driver line: %s | %s | %s", j(m, "line"), j(m, "you"), j(m, "off"))
	}
	if j(m, "state") != `["live | slow, laptop busy","live","paused"]` {
		t.Errorf("state text: %s", j(m, "state"))
	}
	empty := j(m, "empty")
	for _, want := range []string{"No browser runs. Start preview opens the build of wt.", "No browser runs. Open a terminal in a worktree, then Start preview.", `This worktree has no .claude\\launch.json, so there is no preview to start`, "has no page", "The page closed itself"} {
		if !strings.Contains(empty, want) {
			t.Errorf("empty sentences lack %q: %s", want, empty)
		}
	}
	fail := j(m, "fail")
	for _, want := range []string{"Chrome not found. Install Google Chrome", "znd not found; install it from the catalog", "znd refused the call", "znd printed nothing"} {
		if !strings.Contains(fail, want) {
			t.Errorf("failure words lack %q: %s", want, fail)
		}
	}
}

// Source checks of the class: the receipt before the write and without waiting, no address but 127.0.0.1, the stream
// closes when hidden, only the three allowed programs and nothing else starts.
func TestSourceRules(t *testing.T) {
	src := readFile(t, "main.js")
	ack := strings.Index(src, `this.send("Page.screencastFrameAck"`)
	write := strings.Index(src, "await writeFile(")
	if ack < 0 || write < 0 || ack > write {
		t.Error("the receipt must be sent before the frame file is written")
	}
	if regexp.MustCompile(`await\s+this\.send\(`).MatchString(src) || strings.Count(src, "await s.write(") != 1 || strings.Index(src, "await s.write(") < strings.Index(src, "async pump(") {
		t.Error("the receipt must not wait for the socket")
	}
	for _, m := range regexp.MustCompile(`(?:wss?|https?)://[^\s"'`+"`"+`)]+`).FindAllString(src, -1) {
		if !strings.HasPrefix(m, "ws://127.0.0.1") && !strings.Contains(m, "(wss?|https?)") {
			t.Errorf("main.js names the address %s; only 127.0.0.1 is allowed", m)
		}
	}
	for _, bad := range []string{"fetch(", "localhost", "0.0.0.0", "XMLHttpRequest", "child_process"} {
		if strings.Contains(src, bad) {
			t.Errorf("main.js must not use %q", bad)
		}
	}
	if !regexp.MustCompile(`exec\(PROGRAM, argv`).MatchString(src) || strings.Count(src, "exec(") != 1 {
		t.Error("exactly one place may start a program: znd with an argument list")
	}
	if !strings.Contains(src, "streamWanted(shown, hidden, doc, win)") {
		t.Error("every render must decide through streamWanted, so a hidden panel opens no stream")
	}
	if strings.Contains(src, "\u2014") || strings.Contains(readFile(t, "rules.json"), "\u2014") || strings.Contains(readFile(t, "RECIPE.md"), "\u2014") {
		t.Error("no em dash in the mod")
	}
	for _, f := range []string{"main.js", "rules.json", "RECIPE.md", "browser_test.go"} {
		for i, r := range readFile(t, f) {
			if r > 127 {
				t.Errorf("%s has a character over 127 at byte %d", f, i)
				break
			}
		}
	}
	for _, m := range regexp.MustCompile(`text_size\((\d+)\)`).FindAllStringSubmatch(src, -1) {
		if m[1] < "9" && len(m[1]) == 1 {
			t.Errorf("text_size(%s) is under 9 px", m[1])
		}
	}
}

type modRules struct {
	Program         string            `json:"program"`
	ArgvStatus      []string          `json:"argv_status"`
	ArgvStart       []string          `json:"argv_start"`
	ArgvStop        []string          `json:"argv_stop"`
	ArgvPreview     []string          `json:"argv_preview"`
	ArgvPreviewStop []string          `json:"argv_preview_stop"`
	Words           map[string]string `json:"words"`
	Style           struct {
		MinText int `json:"min_text"`
	} `json:"style"`
}

func loadRules(t *testing.T) modRules {
	t.Helper()
	var r modRules
	if err := json.Unmarshal([]byte(readFile(t, "rules.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// The two fixed recipe lines match rules.json: the commands in `runs:` are exactly the argument lists of the rules.
func TestRecipeLinesMatchRules(t *testing.T) {
	r := loadRules(t)
	var want []string
	for _, a := range [][]string{r.ArgvStatus, r.ArgvStart, r.ArgvStop, r.ArgvPreview, r.ArgvPreviewStop} {
		want = append(want, r.Program+" "+strings.Join(a, " "))
	}
	var runs, acts []string
	for _, line := range strings.Split(readFile(t, "RECIPE.md"), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "runs:") {
			runs = append(runs, strings.TrimSpace(strings.TrimPrefix(line, "runs:")))
		}
		if strings.HasPrefix(line, "acts:") {
			acts = append(acts, strings.TrimSpace(strings.TrimPrefix(line, "acts:")))
		}
	}
	if len(runs) != 1 || len(acts) != 1 {
		t.Fatalf("one runs: and one acts: line wanted, got %d and %d", len(runs), len(acts))
	}
	if runs[0] != strings.Join(want, ", ") {
		t.Errorf("runs: %q does not match rules.json %q", runs[0], strings.Join(want, ", "))
	}
	if acts[0] != "yes" {
		t.Errorf("acts: %q, the panel starts and stops things, so yes", acts[0])
	}
	if r.Words["slow"] != "slow, laptop busy" {
		t.Errorf("the slow words are %q", r.Words["slow"])
	}
	if r.Style.MinText < 11 {
		t.Errorf("min_text is %d", r.Style.MinText)
	}
	rec := readFile(t, "RECIPE.md")
	for _, h := range []string{"## 1. What you see", "## 2. How it behaves", "## 3. Built from", "## 4. Watch out", "## 5. Done when"} {
		if !strings.Contains(rec, h) {
			t.Errorf("RECIPE.md lacks %q", h)
		}
	}
	for _, c := range []string{"browser.preview", "browser.preview-stop", "browser.stop", "browser.start"} {
		if !strings.Contains(rec, c) {
			t.Errorf("RECIPE.md names no audit line %s", c)
		}
	}
}

func TestRegistered(t *testing.T) {
	layout := readFile(t, herdrRoot+"/layouts/groundwork.json")
	for _, need := range []string{`"id": "panel-browser"`, `"mod": "browser", "props": { "view": "panel" }`, `"id": "browser"`, `"mod": "browser", "props": { "view": "browser" }`} {
		if !strings.Contains(layout, need) {
			t.Errorf("layout lacks %s", need)
		}
	}
	if strings.Index(layout, `"id": "panel-browser"`) < strings.Index(layout, `"id": "panel-files"`) {
		t.Error("panel-browser must come after panel-files")
	}
	if strings.Index(layout, `"id": "browser"`) < strings.Index(layout, `"id": "files"`) {
		t.Error("the centre child browser must come after files")
	}
	var rail struct {
		Rail []struct{ ID, Label, Child, Mod, Centre string } `json:"rail"`
	}
	if err := json.Unmarshal([]byte(readFile(t, herdrRoot+"/mods/next-move/rules.json")), &rail); err != nil {
		t.Fatal(err)
	}
	at := -1
	for i, e := range rail.Rail {
		if e.ID == "browser" {
			at = i
			if e.Label != "Browser" || e.Child != "panel-browser" || e.Mod != "browser" || e.Centre != "browser" {
				t.Errorf("rail entry wrong: %+v", e)
			}
		}
	}
	if at < 1 || rail.Rail[at-1].ID != "files" {
		t.Errorf("the Browser rail entry must follow Files, found at %d", at)
	}
	if !strings.Contains(readFile(t, herdrRoot+"/mods/next-move/main.js"), `"machine", "browser", "files", "run"`) {
		t.Error("the centre views of next-move must list browser")
	}
	cat := readFile(t, herdrRoot+"/catalog.json")
	for _, need := range []string{`"id": "browser"`, `"needs": ["groundwork-layout", "znd"]`, `"recipe": "herdr-app/mods/browser/RECIPE.md"`, `"view": "browser"`, `"folder": "herdr-app/mods/browser"`} {
		if !strings.Contains(cat, need) {
			t.Errorf("catalog lacks %s", need)
		}
	}
}

// Run B52, turn B52.4: the pure rules repaired after the blind check C:\ZND\10_holding\04_assets\2026-12-16_live-browser-panel_blind_check.md.

// R2: late frames and a late timer are two sources with one state each. A timer on time must not end the lateness of
// the frames, so frames 900 ms late for 60 s with a timer on time every second make the panel slow after 3 s.
func TestLateFramesStaySlowWhileTheTimerIsOnTime(t *testing.T) {
	m := runJS(t, `
let st = null, t0 = 7000000;
for (let ms = 0; ms <= 60000; ms += 100) {
  st = slowStep(rules, st, t0 + ms, 900, "frame");
  if (ms % 1000 === 0) st = slowStep(rules, st, t0 + ms, 0, "timer");
  if (ms === 2900) out.at3s = st.slow;
}
out.slow = st.slow;
// the same with a still page after the lateness: only the timer feeds, on time, so slow ends after 10 s
for (let ms = 60100; ms <= 71000; ms += 1000) st = slowStep(rules, st, t0 + ms, 0, "timer");
out.back = st.slow;
`)
	if j(m, "slow") != "true" {
		t.Error("frames 900 ms late for 60 s, with a timer on time, must make the panel slow and keep it slow")
	}
	if j(m, "at3s") != "false" {
		t.Error("slow needs 3 s of lateness")
	}
	if j(m, "back") != "false" {
		t.Error("slow must end after 10 s of calm when only the timer feeds")
	}
}

// R3: the confirm strip shows the command of launch.json and nothing else; a part with a space is in quotes.
func TestConfirmLineIsTheCommandOfLaunchJson(t *testing.T) {
	m := runJS(t, `
const plan = { folder: "C:\\wt", configs: ["web"], argv: ["C:\\Program Files\\nodejs\\node.exe", "server.js", "a b", "47311"], cwd: "C:\\wt", address: "http://127.0.0.1:47311/", env_names: [], note: "", hash: "h" };
out.lines = confirmLines(rules, "preview", plan, "", "wt");
out.none = confirmLines(rules, "address", { folder: "C:\\wt", configs: [], argv: [], cwd: "C:\\wt", address: "https://example.com/", env_names: [], hash: "h" }, "", "wt");
out.q = [quoteArg("plain"), quoteArg("two words"), quoteArg('say "hi"'), quoteArg("")];
`)
	lines := j(m, "lines")
	if !strings.Contains(lines, `runs: \"C:\\Program Files\\nodejs\\node.exe\" server.js \"a b\" 47311`) {
		t.Errorf("the command line is not the exact command: %s", lines)
	}
	if strings.Contains(lines, "znd") {
		t.Errorf("znd is not part of the command of launch.json: %s", lines)
	}
	if !strings.Contains(j(m, "none"), "opens a page only") {
		t.Errorf("an address starts no program: %s", j(m, "none"))
	}
	if j(m, "q") != `["plain","\"two words\"","\"say \\\"hi\\\"\"","\"\""]` {
		t.Errorf("quoting: %s", j(m, "q"))
	}
}

// R3 and R4: the strip height covers the wrapped lines and the buttons; the foot covers its two rows and the gap.
func TestStripAndFootHeightsCoverTheirContent(t *testing.T) {
	m := runJS(t, `
out.five = stripPx(rules, ["a", "b", "c", "d", "e"], 600);
out.one = stripPx(rules, ["a"], 600);
out.longNarrow = stripPx(rules, ["x".repeat(120)], 300);
out.longWide = stripPx(rules, ["x".repeat(120)], 1200);
out.rows = [rules.compact.foot_rows, rules.full.foot_rows, rules.grid.row, rules.grid.gap];
`)
	if f, _ := m["five"].(float64); f < 132 {
		t.Errorf("five lines and the buttons need 132 px, got %v", m["five"])
	}
	if a, _ := m["longNarrow"].(float64); a <= m["longWide"].(float64) {
		t.Errorf("a long line wraps on a narrow part: narrow %v, wide %v", m["longNarrow"], m["longWide"])
	}
	rows := m["rows"].([]interface{})
	need := 8 + 24 + 8 + 22.0
	if rows[0].(float64)*rows[2].(float64) < need || rows[1].(float64)*rows[2].(float64) < need {
		t.Errorf("the foot needs %v px for the gap, the buttons, the gap and the line: compact %v rows, full %v rows of %v px", need, rows[0], rows[1], rows[2])
	}
}

// R11: one state word per worktree: a failed dev server is failed, a starting one is starting, a live browser with
// no page for this worktree is off.
func TestStateWordPerWorktree(t *testing.T) {
	m := runJS(t, `
const live = { state: "live", windows: [] };
const srv = (state) => ({ folder: "C:/wt", ws: "ws://127.0.0.1:1/devtools/page/a", server: { state } });
out.two = [stateWord(live, false), stateWord(live, true), stateWord({ state: "off", windows: [] }, false), stateWord(null, false)];
out.failed = stateWord(live, false, srv("failed"), false);
out.starting = stateWord(live, false, srv("starting"), false);
out.ok = [stateWord(live, false, srv("live"), false), stateWord(live, false, srv("none"), false), stateWord(live, true, srv("live"), false)];
out.nopage = [stateWord(live, false, null, false), stateWord(live, false, null, true)];
out.browserFailed = stateWord({ state: "failed", windows: [] }, false, null, true);
`)
	if j(m, "two") != `["live","paused","off","off"]` {
		t.Errorf("the two-argument word is unchanged: %s", j(m, "two"))
	}
	if j(m, "failed") != `"failed"` || j(m, "starting") != `"starting"` {
		t.Errorf("server failed %s, server starting %s", j(m, "failed"), j(m, "starting"))
	}
	if j(m, "ok") != `["live","live","paused"]` {
		t.Errorf("a page with a live or no server is live (paused when hidden): %s", j(m, "ok"))
	}
	if j(m, "nopage") != `["off","starting"]` || j(m, "browserFailed") != `"failed"` {
		t.Errorf("no page: %s, browser failed: %s", j(m, "nopage"), j(m, "browserFailed"))
	}
}

// R7: the status is read each second while a started preview is not yet live or failed, for at most pending_ms.
func TestStatusDueWhilePending(t *testing.T) {
	m := runJS(t, `
const t0 = 1000000;
out.idle = statusDue(rules, t0, t0 + 1000, true, false, false);
out.pending = statusDue(rules, t0, t0 + 1000, true, false, true);
out.hidden = statusDue(rules, t0, t0 + 1000, false, false, true);
out.pendingDone = pendingOver(rules, t0, t0 + rules.pending_ms + 1);
out.pendingOn = pendingOver(rules, t0, t0 + 1000);
`)
	if j(m, "idle") != "false" || j(m, "pending") != "true" || j(m, "hidden") != "false" {
		t.Errorf("status due: idle %s, pending %s, hidden %s", j(m, "idle"), j(m, "pending"), j(m, "hidden"))
	}
	if j(m, "pendingDone") != "true" || j(m, "pendingOn") != "false" {
		t.Errorf("pending limit: over %s, on %s", j(m, "pendingDone"), j(m, "pendingOn"))
	}
}

// S2: which files of the frame folder go.
func TestSweepListKeepsFilesOfActiveStreams(t *testing.T) {
	m := runJS(t, `
const names = ["10_1.jpg", "10_2.jpg", "20_1.jpg", "note.txt", "x.jpg", "30_4.jpg"];
out.none = sweepList(names, []);
out.keep = sweepList(names, [20, "30"]);
`)
	if j(m, "none") != `["10_1.jpg","10_2.jpg","20_1.jpg","30_4.jpg"]` {
		t.Errorf("with no active stream every frame file goes, other files stay: %s", j(m, "none"))
	}
	if j(m, "keep") != `["10_1.jpg","10_2.jpg"]` {
		t.Errorf("the files of active streams stay: %s", j(m, "keep"))
	}
}

// Wilco's look of 2026-12-18: the panel blinked once per frame, because Herdr draws nothing while a new picture file
// loads. The frame before the current one lies underneath it; the first frame has nothing under it.
func TestUnderFrameKeepsThePreviousPicture(t *testing.T) {
	m := runJS(t, `
out.two = underFrame(["a.jpg", "b.jpg"], "b.jpg");
out.one = underFrame(["a.jpg"], "a.jpg");
out.none = underFrame([], "");
out.four = underFrame(["a", "b", "c", "d"], "d");
`)
	if j(m, "two") != `"a.jpg"` || j(m, "one") != `""` || j(m, "none") != `""` || j(m, "four") != `"c"` {
		t.Errorf("underFrame: %v", m)
	}
}

// The confirm strip shows what the dry run warns about, and the foot shows a server that other machines can reach.
func TestSafetyLinesOfTheDryRunAndTheStatus(t *testing.T) {
	m := runJS(t, `
const plan = { folder: "C:\\wt", configs: ["web"], argv: ["node", "npm-cli.js", "run", "dev"], cwd: "C:\\wt", address: "http://127.0.0.1:5173/", env_names: ["NODE_OPTIONS"], hash: "abc",
  scripts: ["predev: echo a", "dev: vite"], warnings: ["env NODE_OPTIONS can make the server run other code"], last_start: "the preview that runs here was started by a request file" };
out.lines = confirmLines(rules, "preview", plan, "", "wt");
out.old = confirmLines(rules, "preview", { folder: "f", configs: [], argv: [], cwd: "f", address: "a", env_names: [], hash: "h" }, "", "wt").length;
out.exposed = [exposedLine({ server: { warning: "listens on 0.0.0.0:4001" } }), exposedLine({ server: {} }), exposedLine(null)];
`)
	for _, want := range []string{"script: predev: echo a", "script: dev: vite", "warning: env NODE_OPTIONS", "started by a request file"} {
		if !strings.Contains(j(m, "lines"), want) {
			t.Errorf("the strip lacks %q: %s", want, j(m, "lines"))
		}
	}
	if j(m, "old") != "3" || j(m, "exposed") != `["listens on 0.0.0.0:4001","",""]` {
		t.Errorf("old plan %s, foot %s", j(m, "old"), j(m, "exposed"))
	}
	if !strings.Contains(readFile(t, "main.js"), "const warn = this.message || exposedLine(win)") {
		t.Error("the foot does not show the warning")
	}
}
