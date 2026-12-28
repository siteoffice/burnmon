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
		lib + "<script>" + BaseJS + "</script><script>" + baseProbe + "</script>"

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
	var r baseResult
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &r); err != nil {
		t.Fatalf("result %q: %v", m[1], err)
	}
	if r.Error != "" {
		t.Fatalf("page error: %s", r.Error)
	}
	return r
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
