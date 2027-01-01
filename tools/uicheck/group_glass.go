package main

import (
	_ "embed"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"time"
)

// The group glass drives the new look in the real window: every size of the
// spec with 0, 1, 5 and 14 sessions, the keys, the Station in the scene, Stop
// with its preview only, and the contrast of the drawn page in dark and light.
// The data is made up (glass_fixture.js). Every case goes back to Classic,
// the look the other groups drive.

//go:embed glass_probe.js
var glassProbeJS string

//go:embed glass_fixture.js
var glassFixtureJS string

// startup only starts and stops the app: the log then holds its "first full
// render" line. It sets no starting state, which needs the Classic header.
func init() {
	checks["startup"] = func(uintptr, []string) error { return nil }
	devNames["startup"] = true
}

var glassSizes = [][2]int32{{1080, 1920}, {1440, 1580}, {1440, 890}, {1024, 480}}

func glassCases() []devCase {
	// classic-memory runs first, before anything has loaded Glass.
	return []devCase{{"classic-memory", caseClassicMemory}, {"glass-sizes", inGlass(caseGlassSizes)}, {"glass-keys", inGlass(caseGlassKeys)}, {"glass-contrast", inGlass(caseGlassContrast)},
		{"glass-memory", inGlass(caseGlassMemory)}}
}

func inGlass(run checkFunc) checkFunc {
	return func(hwnd uintptr, args []string) error {
		if _, err := evalRaw(`(document.querySelector('[data-look="glass"]').click(), 1)`); err != nil {
			return err
		}
		defer func() {
			if _, err := evalRaw(`(window.bdevSetSceneView('lanes'), document.querySelector('[data-look="classic"]').click(), 1)`); err != nil {
				fmt.Printf("uicheck: could not go back to Classic: %v\n", err)
			}
			time.Sleep(500 * time.Millisecond)
		}()
		time.Sleep(1500 * time.Millisecond) // three.js and the fonts load after the switch
		return run(hwnd, args)
	}
}

func glassFill(n int) error {
	if err := evalAwait(fmt.Sprintf("(%s)(%d)", strings.TrimSpace(stripComments(glassFixtureJS)), n), nil); err != nil {
		return fmt.Errorf("made-up data: %w", err)
	}
	time.Sleep(700 * time.Millisecond)
	return nil
}

// stripComments drops the whole-line comments, so the function can sit in brackets.
func stripComments(js string) string {
	var out []string
	for _, l := range strings.Split(js, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "//") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func caseGlassSizes(hwnd uintptr, _ []string) error {
	var faults []string
	for _, size := range glassSizes {
		if err := ensureWindowSizeWH(hwnd, size[0], size[1]); err != nil {
			return err
		}
		var real string
		if err := evalInto(`window.innerWidth + 'x' + window.innerHeight`, &real); err != nil {
			return err
		}
		fmt.Printf("uicheck: glass asked %dx%d, the page is %s (capped by the screen: %t)\n", size[0], size[1], real, windowCapped)
		for _, n := range []int{0, 1, 5, 14} {
			if err := glassFill(n); err != nil {
				return err
			}
			var f []string
			if err := evalInto(strings.TrimSpace(glassProbeJS)+"()", &f); err != nil {
				return err
			}
			for _, x := range f {
				faults = append(faults, fmt.Sprintf("%dx%d, %d sessions: %s", size[0], size[1], n, x))
			}
		}
		if _, err := screenshot(hwnd, fmt.Sprintf("glass-%dx%d", size[0], size[1])); err != nil {
			return err
		}
	}
	if len(faults) > 0 {
		return fmt.Errorf("%s", strings.Join(faults, "; "))
	}
	return nil
}

const glassStateJS = `(function(){
  var c = document.querySelector('#glass .gl-station canvas'), lit = 0;
  if(c){ var d = c.getContext('2d').getImageData(0, 0, c.width, c.height).data; for(var i = 0; i < d.length; i += 400) if(d[i] + d[i+1] + d[i+2] > 60) lit++; }
  return {view: document.documentElement.getAttribute('data-scene'), station: c ? window.__bdevStationView() : '', lit: lit,
    full: document.querySelectorAll('#stationOverlay canvas').length, canvases: document.querySelectorAll('#glass > canvas.gl-room').length,
    frames: window.__bdevGlassFrames() === null ? -1 : window.__bdevGlassFrames()};
})()`

type glassState struct {
	View, Station               string
	Lit, Full, Canvases, Frames int
}

func caseGlassKeys(hwnd uintptr, _ []string) error {
	if err := glassFill(5); err != nil {
		return err
	}
	press := func(key string, wait time.Duration) (glassState, error) {
		var s glassState
		if _, err := evalRaw(`(document.body.dispatchEvent(new KeyboardEvent('keydown', {key: ` + jsString(key) + `, bubbles: true})), 1)`); err != nil {
			return s, err
		}
		time.Sleep(wait)
		return s, evalInto(glassStateJS, &s)
	}
	steps := []struct {
		key, name string
		ok        func(glassState) bool
	}{
		{"l", "L draws the lanes in 3D", func(s glassState) bool { return s.View == "lanes" && s.Canvases == 1 && s.Frames > 0 }},
		{"c", "C draws the crew in 3D", func(s glassState) bool { return s.View == "crew" && s.Canvases == 1 && s.Frames > 0 }},
		{"s", "S draws the Station in the scene", func(s glassState) bool {
			// The room's one canvas stays behind the window as the bare floor.
			return s.View == "station" && s.Station == "iso" && s.Lit > 0 && s.Canvases == 1
		}},
		{"3", "3 draws the flat Station", func(s glassState) bool { return s.Station == "top" && s.Lit > 0 }},
		{"3", "3 again draws the 3D Station", func(s glassState) bool { return s.Station == "iso" && s.Lit > 0 }},
		{"t", "T turns between station and site", func(s glassState) bool { return s.View == "station" && s.Station == "iso" && s.Lit > 0 }},
		{"Escape", "Esc stays in the scene", func(s glassState) bool { return s.Full == 0 && s.Station == "iso" }},
		{"l", "L goes back to the lanes", func(s glassState) bool { return s.View == "lanes" && s.Station == "" }},
	}
	for _, st := range steps {
		s, err := press(st.key, 2500*time.Millisecond)
		if err != nil {
			return err
		}
		if !st.ok(s) {
			return fmt.Errorf("%s: %+v", st.name, s)
		}
		fmt.Printf("uicheck: glass %s: ok\n", st.name)
		if _, err := screenshot(hwnd, "glass-key-"+st.key+"-"+s.View); err != nil {
			return err
		}
	}
	// Stop: a press shows the preview and runs nothing.
	stop := `(window.__uicheckRuns = 0,
    window.bdevControlPreview = function(){ return Promise.resolve({token: 't', command: 'made-up stop command', label: 'demo', expires_in_ms: 5000}); },
    window.bdevControlRun = function(){ window.__uicheckRuns++; return Promise.resolve({exit_code: 0}); },
    document.querySelector('#glass .gl-list [data-row="anthropic|fixture-02"]').click(),
    document.querySelector('#glass .gl-card [data-ctl="stop"]').click(), 1)`
	if _, err := evalRaw(stop); err != nil {
		return err
	}
	time.Sleep(700 * time.Millisecond)
	var got struct {
		Command string
		Runs    int
	}
	if err := evalInto(`(function(){var c=document.querySelector('#glass .gl-card .ctlcmd'); return {command: c ? c.textContent : '', runs: window.__uicheckRuns};})()`, &got); err != nil {
		return err
	}
	if got.Command != "made-up stop command" || got.Runs != 0 {
		return fmt.Errorf("Stop: preview %q, %d runs, want the preview and none", got.Command, got.Runs)
	}
	fmt.Println("uicheck: glass Stop shows the preview and runs nothing: ok")
	return nil
}

// glassTextJS lists the text the page shows: where each piece is and its colour.
const glassTextJS = `(function(){
  var out = [];
  Array.prototype.forEach.call(document.querySelectorAll('#glass *'), function(e){
    if(e.closest('svg, .gl-station, button:disabled')) return;
    var node = Array.prototype.filter.call(e.childNodes, function(n){ return n.nodeType === 3 && n.textContent.trim(); })[0];
    if(!node) return;
    var range = document.createRange(); range.selectNodeContents(node);
    var r = range.getClientRects()[0];
    if(!r || r.width < 2 || r.height < 6) return;
    var x = r.left + Math.min(r.width, 40) / 2, y = r.top + r.height / 2, top = document.elementFromPoint(x, y);
    if(!top || !(top === e || e.contains(top))) return;
    var box = e.getBoundingClientRect(), right = Math.min(r.right, box.right), alpha = 1;
    for(var n = e; n && n.nodeType === 1; n = n.parentNode) alpha *= +getComputedStyle(n).opacity;
    var c = getComputedStyle(e).color.match(/[\d.]+/g).map(Number);
    out.push({x: r.left, y: r.top, w: right - r.left, h: r.height, r: c[0], g: c[1], b: c[2], a: (c.length > 3 ? c[3] : 1) * alpha, text: node.textContent.trim().slice(0, 40)});
  });
  return out;
})()`

type glassText struct {
	X, Y, W, H, R, G, B, A float64
	Text                   string
}

func luminance(r, g, b float64) float64 {
	f := func(v float64) float64 {
		v /= 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*f(r) + 0.7152*f(g) + 0.0722*f(b)
}

// textContrast is the contrast of t against the drawn pixels behind it, at the
// worst tenth of them. origin and scale map page pixels to the picture.
func textContrast(img image.Image, t glassText, originX, originY, scale float64) float64 {
	var ratios []float64
	for y := originY + t.Y*scale; y < originY+(t.Y+t.H)*scale; y += 2 {
		for x := originX + t.X*scale; x < originX+(t.X+t.W)*scale; x += 2 {
			if !(image.Point{int(x), int(y)}).In(img.Bounds()) {
				continue
			}
			cr, cg, cb, _ := img.At(int(x), int(y)).RGBA()
			br, bg, bb := float64(cr>>8), float64(cg>>8), float64(cb>>8)
			a := luminance(t.R*t.A+br*(1-t.A), t.G*t.A+bg*(1-t.A), t.B*t.A+bb*(1-t.A))
			b := luminance(br, bg, bb)
			ratios = append(ratios, (math.Max(a, b)+0.05)/(math.Min(a, b)+0.05))
		}
	}
	if len(ratios) == 0 {
		return 21
	}
	slices.Sort(ratios)
	return ratios[len(ratios)/10]
}

func caseGlassContrast(hwnd uintptr, _ []string) error {
	var faults []string
	for _, theme := range []string{"dark", "light"} {
		pick := `(function(){ for(var i = 0; i < 3 && document.documentElement.getAttribute('data-uitheme') !== ` + jsString(theme) +
			`; i++) document.getElementById('glTheme').click(); return 1; })()`
		if _, err := evalRaw(pick); err != nil {
			return err
		}
		for _, view := range []string{"lanes", "crew"} {
			if _, err := evalRaw(`(document.querySelector('#glass [data-view="` + view + `"]').click(), 1)`); err != nil {
				return err
			}
			if err := glassFill(5); err != nil {
				return err
			}
			time.Sleep(time.Second)
			var texts []glassText
			if err := evalInto(glassTextJS, &texts); err != nil {
				return err
			}
			// The same page without its letters is the ground each piece stands on.
			if _, err := evalRaw(`(function(){var s=document.createElement('style');s.id='uicheckNoText';s.textContent='#glass *{-webkit-text-fill-color:transparent!important;text-shadow:none!important;transition:none!important}';document.head.appendChild(s);return 1})()`); err != nil {
				return err
			}
			time.Sleep(500 * time.Millisecond)
			img, err := screenshot(hwnd, "glass-contrast-"+theme+"-"+view)
			if _, e := evalRaw(`(document.getElementById('uicheckNoText').remove(), 1)`); e != nil {
				return e
			}
			if err != nil {
				return err
			}
			originX, originY, scale, err := glassOrigin(hwnd)
			if err != nil {
				return err
			}
			worst := 21.0
			for _, t := range texts {
				c := textContrast(img, t, originX, originY, scale)
				worst = math.Min(worst, c)
				if c < 4.5 {
					faults = append(faults, fmt.Sprintf("%s %s: %q has contrast %.2f", theme, view, t.Text, c))
				}
			}
			fmt.Printf("uicheck: glass contrast %s %s: %d pieces of text, lowest %.2f\n", theme, view, len(texts), worst)
		}
	}
	if len(faults) > 0 {
		return fmt.Errorf("%s", strings.Join(faults, "; "))
	}
	return nil
}
