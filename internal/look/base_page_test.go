package look

import (
	"context"
	"encoding/json"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
	"time"

	"burnmon/internal/testexec"
)

// base_page_test.go runs the shared 3D base in headless Chrome with a temp
// profile. The page replaces requestAnimationFrame with its own clock, so the
// number of frames does not depend on the speed or the screen of the computer.

type baseResult struct {
	OK      bool    `json:"ok"`
	Theme   bool    `json:"theme"`
	Move    bool    `json:"move"`
	At60    int     `json:"at60"`
	At144   int     `json:"at144"`
	Off     int     `json:"off"`
	Hidden  int     `json:"hidden"`
	Settled int     `json:"settled"`
	Still   int     `json:"still"`
	Times   int     `json:"times"`
	Pixel   []int   `json:"pixel"`
	Error   string  `json:"error"`
	Seconds float64 `json:"seconds"`
}

const baseProbe = `
var r = {}, queue = [], now = 1000;
window.requestAnimationFrame = function(f){ queue.push(f); return queue.length; };
var hidden = false;
Object.defineProperty(document, 'hidden', {get: function(){ return hidden; }});
// run drives the clock for one second at hz and returns the frames drawn.
var drawn = 0, seen = {};
function run(hz){
  var before = drawn;
  for(var i = 0; i < hz; i++){ now += 1000 / hz; var q = queue; queue = []; q.forEach(function(f){ f(now); }); }
  return drawn - before;
}
try {
  var o = ZBase(document.getElementById('cv'), 40);
  r.ok = o.ok;
  if(o.ok){
    o.C.position.set(0, 6, 12); o.C.lookAt(0, 0, 0);
    o.frame = function(t){ seen[t] = 1; };
    o.onframe = function(){ drawn++; };
    o.theme('light'); o.theme('dark'); r.theme = true;
    r.move = o.move;
    o.start();
    r.at60 = run(60);
    r.at144 = run(144);
    o.off = true; r.off = run(60); o.off = false;
    hidden = true; r.hidden = run(60); hidden = false;
    // A still scene: one redraw after a change, then nothing.
    o.dirty = 60; seen = {}; r.settled = run(60); r.still = run(60); r.times = Object.keys(seen).length;
    var gl = o.R.getContext(), px = new Uint8Array(4);
    o.R.render(o.S, o.C); gl.readPixels(5, 5, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, px);
    r.pixel = Array.from(px);
  }
} catch(e) { r.error = String(e && e.stack || e); }
document.getElementById('out').textContent = JSON.stringify(r);
`

// runBase loads the base, with or without three.js, and returns what it did.
func runBase(t *testing.T, three bool, flags ...string) baseResult {
	t.Helper()
	var r baseResult
	runProbe(t, three, baseProbe, &r, flags...)
	if r.Error != "" {
		t.Fatalf("page error: %s", r.Error)
	}
	return r
}

// runProbe runs script in a page with the base and reads its answer into r.
func runProbe(t *testing.T, three bool, script string, r any, flags ...string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("the Chrome page test runs on Windows")
	}
	if os.Getenv("BURNMON_NO_BROWSER") != "" {
		t.Skip("BURNMON_NO_BROWSER is set: a test with a real browser needs a desktop computer")
	}
	chrome := ""
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		p := filepath.Join(os.Getenv(env), "Google", "Chrome", "Application", "chrome.exe")
		if _, err := os.Stat(p); err == nil {
			chrome = p
			break
		}
	}
	if chrome == "" {
		t.Skip("Chrome is not installed")
	}
	lib := ""
	if three {
		lib = "<script>" + ThreeJS + "</script>"
	}
	page := `<!doctype html><meta charset="utf-8"><canvas id="cv" style="width:320px;height:200px"></canvas><pre id="out"></pre>` +
		lib + "<script>" + BaseJS + "</script><script>" + script + "</script>"

	// Not t.TempDir: Chrome may hold a profile file for a moment after it exits.
	dir, err := os.MkdirTemp("", "burnmon-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	f := filepath.Join(dir, "page.html")
	if err := os.WriteFile(f, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(f)}
	args := append([]string{"--headless=new", "--no-first-run", "--disable-background-networking",
		"--user-data-dir=" + filepath.Join(dir, "profile"), "--dump-dom"}, flags...)
	out, err := testexec.CommandContext(ctx, chrome, append(args, u.String())...).Output()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindSubmatch(out)
	if m == nil {
		t.Fatalf("no result in the page")
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), r); err != nil {
		t.Fatalf("result %q: %v", m[1], err)
	}
}

// mouseProbe moves the mouse to the bottom right corner of the scene, takes it
// away again, and does the same with movement off. Angles are in degrees,
// measured from the camera as the scene placed it.
const mouseProbe = `
var r = {}, queue = [], now = 1000;
window.requestAnimationFrame = function(f){ queue.push(f); return queue.length; };
function run(n){ for(var i = 0; i < n; i++){ now += 40; var q = queue; queue = []; q.forEach(function(f){ f(now); }); } }
try {
  var cv = document.getElementById('cv'), o = ZBase(cv, 40), T = window.THREE;
  o.frame = function(){ o.C.position.set(0, 6, 12); o.C.lookAt(0, 0, 0); };
  o.theme('dark'); o.start(); run(5);
  var home = o.C.position.clone();
  function angles(){
    var p = o.C.position, yaw = Math.atan2(p.x, p.z) - Math.atan2(home.x, home.z);
    var pitch = Math.asin(p.y / p.length()) - Math.asin(home.y / home.length());
    return [Math.abs(yaw) * 180 / Math.PI, Math.abs(pitch) * 180 / Math.PI];
  }
  var box = cv.getBoundingClientRect();
  function move(){ window.dispatchEvent(new PointerEvent('pointermove', {clientX: box.right - 1, clientY: box.bottom - 1})); }
  move(); run(1); r.first = angles(); run(8); r.eased = angles(); run(20); r.full = angles();
  document.documentElement.dispatchEvent(new PointerEvent('pointerleave')); run(30); r.left = angles();
  o.move = false; o.dirty = 60; move(); run(30); r.off = angles();
} catch(e) { r.error = String(e && e.stack || e); }
document.getElementById('out').textContent = JSON.stringify(r);
`

// The scene turns a little with the mouse, eases there, comes back when the
// mouse leaves, and stands still when movement is off.
func TestSceneFollowsTheMouse(t *testing.T) {
	var r struct {
		First, Eased, Full, Left, Off []float64
		Error                         string
	}
	runProbe(t, true, mouseProbe, &r, softwareGL...)
	if r.Error != "" || len(r.Full) != 2 {
		t.Fatalf("page error: %q, %+v", r.Error, r)
	}
	if r.Full[0] < 2 || r.Full[0] > 2.51 || r.Full[1] < 1.5 || r.Full[1] > 2.01 {
		t.Errorf("turned %.2f sideways and %.2f up or down, want up to 2.5 and 2", r.Full[0], r.Full[1])
	}
	if r.First[0] <= 0 || r.First[0] > r.Full[0]/1.5 || r.Eased[0] < r.Full[0]*0.9 {
		t.Errorf("no easing in 0.25 s: after 40 ms %.2f, after 360 ms %.2f of %.2f", r.First[0], r.Eased[0], r.Full[0])
	}
	if r.Left[0] > 0.01 || r.Left[1] > 0.01 {
		t.Errorf("after the mouse left: %v", r.Left)
	}
	if r.Off[0] > 0.01 || r.Off[1] > 0.01 {
		t.Errorf("movement off, but the camera turned: %v", r.Off)
	}
}

// focusProbe takes the focus from the window, changes the scene, and gives the
// focus back.
const focusProbe = `
var r = {}, queue = [], now = 1000, front = true, drawn = 0, seen = {};
window.requestAnimationFrame = function(f){ queue.push(f); return queue.length; };
document.hasFocus = function(){ return front; };
function run(n){ var before = drawn; for(var i = 0; i < n; i++){ now += 40; var q = queue; queue = []; q.forEach(function(f){ f(now); }); } return drawn - before; }
try {
  var o = ZBase(document.getElementById('cv'), 40);
  o.C.position.set(0, 6, 12); o.C.lookAt(0, 0, 0);
  o.frame = function(t){ seen[t] = 1; };
  o.onframe = function(){ drawn++; };
  o.theme('dark'); o.start(); r.front = run(20);
  front = false; window.dispatchEvent(new Event('blur'));
  seen = {}; r.blur = run(20); r.times = Object.keys(seen).length; r.after = run(20);
  o.dirty = 60; r.change = run(20);
  front = true; window.dispatchEvent(new Event('focus')); r.back = run(20);
  // A window that opens behind another one draws its one still picture.
  front = false; var p = ZBase(document.createElement('canvas'), 40), n = 0;
  p.onframe = function(){ n++; }; p.theme('dark'); p.start(); run(20); r.born = n;
} catch(e) { r.error = String(e && e.stack || e); }
document.getElementById('out').textContent = JSON.stringify(r);
`

// A window without focus stands still: one picture, and one more after a change.
func TestStillWithoutFocus(t *testing.T) {
	var r struct {
		Front, Blur, Times, After, Change, Back, Born int
		Error                                         string
	}
	runProbe(t, true, focusProbe, &r, softwareGL...)
	if r.Error != "" {
		t.Fatalf("page error: %s", r.Error)
	}
	if r.Front < 10 || r.Back < 10 {
		t.Errorf("with focus %d and %d frames, want movement", r.Front, r.Back)
	}
	if r.Blur != 1 || r.Times != 1 || r.After != 0 || r.Change != 1 || r.Born != 1 {
		t.Errorf("without focus: %d pictures with %d time values, then %d, after a change %d, born behind %d; want 1, 1, 0, 1, 1", r.Blur, r.Times, r.After, r.Change, r.Born)
	}
}

var softwareGL = []string{"--use-angle=swiftshader", "--enable-unsafe-swiftshader"}

func TestBaseDrawsAtMostThirtyFrames(t *testing.T) {
	r := runBase(t, true, softwareGL...)
	if !r.OK || !r.Theme || !r.Move {
		t.Fatalf("base: ok=%v theme=%v move=%v", r.OK, r.Theme, r.Move)
	}
	for hz, n := range map[string]int{"60 Hz": r.At60, "144 Hz": r.At144} {
		if n < 27 || n > 30 {
			t.Errorf("%s screen: %d frames in a second, want 27 to 30", hz, n)
		}
	}
	if r.Off != 0 || r.Hidden != 0 {
		t.Errorf("frames when off %d, when hidden %d, want none", r.Off, r.Hidden)
	}
	if len(r.Pixel) != 4 || r.Pixel[0]+r.Pixel[1]+r.Pixel[2] == 0 {
		t.Errorf("nothing drawn: pixel %v", r.Pixel)
	}
}

func TestBaseStandsStillOnReducedMotion(t *testing.T) {
	r := runBase(t, true, append([]string{"--force-prefers-reduced-motion"}, softwareGL...)...)
	if !r.OK || r.Move {
		t.Fatalf("base: ok=%v move=%v, want a still base", r.OK, r.Move)
	}
	// One picture after a change, no picture after it, and one time value: no movement.
	if r.Settled != 1 || r.Still != 0 || r.Times != 1 {
		t.Errorf("pictures after a change %d, later %d, time values %d; want 1, 0, 1", r.Settled, r.Still, r.Times)
	}
}

func TestBaseSaysNoWithoutWebGL(t *testing.T) {
	if r := runBase(t, true, "--disable-3d-apis"); r.OK {
		t.Error("ok without WebGL")
	}
	if r := runBase(t, false, softwareGL...); r.OK {
		t.Error("ok without three.js")
	}
}
