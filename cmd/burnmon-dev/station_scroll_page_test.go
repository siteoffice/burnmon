//go:build windows || darwin

// station_scroll_page_test.go opens the plan view in headless Chrome and
// measures that a Station taller than its section, or than the view, can be
// scrolled inside the section to its last pixel.

package main

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"testing"

	"burnmon/internal/uistyle"
)

// stationScrollPage is paneRowsPageWith with the Station scripts in place.
func stationScrollPage(t *testing.T, o paneRowsOpts) string {
	t.Helper()
	sec, snap := paneRowsData(t, o)
	stub := "<script>window.bdevSections=function(){return Promise.resolve(" + string(sec) +
		")};window.__fixtureSnap=" + string(snap) +
		";window.bdevSnapshotNow=function(){return Promise.resolve(window.__fixtureSnap)};</script>\n"
	page := uistyle.Inject(idlePage())
	page = strings.Replace(page, stationMarker, "<script>\n"+stationAtlasJS+"\n</script>\n<script>\n"+stationAtlasSiteJS+
		"\n</script>\n<script>window.BM_STATION_THEME = \"site\";</script>\n<script>\n"+stationJS+"\n</script>", 1)
	return strings.Replace(page, "</head>", stub+"</head>", 1)
}

const stationScrollMeasure = `
var out = [], i = 0;
function next(){
  if(i >= SIZES.length){ document.getElementById('out').textContent = JSON.stringify(out); return; }
  var s = SIZES[i++], f = document.createElement('iframe');
  f.style.cssText = 'border:0;display:block;width:' + s[0] + 'px;height:' + s[1] + 'px';
  f.srcdoc = PAGE;
  f.onload = function(){
    var w = f.contentWindow, d = w.document, r = {w: s[0], h: s[1]};
    function q(x){ return d.querySelector(x); }
    function key(k){ d.dispatchEvent(new w.KeyboardEvent('keydown', {key: k, bubbles: true})); }
    function state(){
      var zb = q('.zone.burn .zonebody'), z = q('.zone.burn');
      return {overflow: w.getComputedStyle(zb).overflowY, h: zb.getBoundingClientRect().height, zone: z.getBoundingClientRect().height,
        top: zb.scrollTop, tab: zb.getAttribute('tabindex') || ''};
    }
    var steps = [
      [500, function(){ w.__bdevEnterFakeMode(); w.__bdevPaintFake(w.__fixtureSnap); }],
      [2500, function(){ r.before = state(); key('o'); }],
      [1500, function(){
        var zb = q('.zone.burn .zonebody'), box = q('#stationPanel'), ps = q('#pageScroll');
        r.open = state();
        if(!box){ return; }
        r.station = box.getBoundingClientRect().height;
        r.view = ps.clientHeight;
        r.client = zb.clientHeight;
        r.scroll = zb.scrollHeight;
        r.pageTop = ps.scrollTop;
        // Bring the section into view, scroll it to the end, hit the last pixel.
        if(w.getComputedStyle(ps).overflowY === 'auto') ps.scrollTop += zb.getBoundingClientRect().top - ps.getBoundingClientRect().top;
        if(w.getComputedStyle(zb).overflowY === 'auto') zb.scrollTop = zb.scrollHeight;
        var b = box.getBoundingClientRect(), hit = d.elementFromPoint(b.left + b.width / 2, b.bottom - 2);
        r.lastHit = !!hit && box.contains(hit);
        zb.scrollTop = 20;
        r.setTop = zb.scrollTop;
        w.dispatchEvent(new w.Event('resize'));
      }],
      [1500, function(){ r.afterFit = q('.zone.burn .zonebody').scrollTop; key('o'); }],
      [1500, function(){ r.after = state(); r.boxLeft = !!q('#stationPanel'); out.push(r); f.remove(); next(); }]
    ];
    (function run(n){
      if(n >= steps.length) return;
      setTimeout(function(){
        try { steps[n][1](); } catch(e){ r.err = e.message; }
        run(n + 1);
      }, steps[n][0]);
    })(0);
  };
  document.body.appendChild(f);
}
next();
`

type stationScrollState struct {
	Overflow string
	H, Zone  float64
	Top      float64
	Tab      string
}

type stationScrollResult struct {
	W, H                                   int
	Before, Open, After                    stationScrollState
	Station, View, Client, Scroll, PageTop float64
	SetTop, AfterFit                       float64
	LastHit, BoxLeft                       bool
	Err                                    string
}

func TestStationScrollsInItsSection(t *testing.T) {
	t.Parallel()
	sizes := [][2]int{{1078, 506}, {1618, 948}}
	for _, scrollbar := range []bool{true, false} {
		name := map[bool]string{true: "scrollbar on", false: "scrollbar off"}[scrollbar]
		t.Run(name, func(t *testing.T) {
			pageJSON, err := json.Marshal(stationScrollPage(t, paneRowsOpts{scrollbar: scrollbar}))
			if err != nil {
				t.Fatal(err)
			}
			sizesJSON, _ := json.Marshal(sizes)
			outer := "<!doctype html><meta charset=\"utf-8\"><body><pre id=\"out\"></pre><script>var PAGE=" + string(pageJSON) +
				", SIZES=" + string(sizesJSON) + ";" + stationScrollMeasure + "</script>"
			dom := headlessChrome(t, outer, "--window-size=1920,1400", "--virtual-time-budget=60000", "--dump-dom")
			m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindSubmatch(dom)
			if m == nil || len(m[1]) == 0 {
				t.Fatal("the page gave no result")
			}
			var res []stationScrollResult
			if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &res); err != nil {
				t.Fatal(err)
			}
			for _, r := range res {
				t.Logf("%dx%d: %+v", r.W, r.H, r)
				bad := func(format string, a ...any) { t.Errorf("%dx%d: "+format, append([]any{r.W, r.H}, a...)...) }
				if r.Err != "" || r.Station == 0 {
					bad("the plan view did not open: %q", r.Err)
					continue
				}
				if r.Client > r.View {
					bad("the section body is %.0f px, the view %.0f", r.Client, r.View)
				}
				if !r.LastHit {
					bad("the last pixel of the Station (%.0f px) cannot be reached in a section of %.0f px", r.Station, r.Client)
				}
				if r.Station+8 > r.Client+1 {
					if r.Scroll <= r.Client || r.Open.Overflow != "auto" || r.Open.Tab != "0" {
						bad("the section does not scroll: %.0f of %.0f, overflow %s, tabindex %q", r.Scroll, r.Client, r.Open.Overflow, r.Open.Tab)
					}
					if r.AfterFit != r.SetTop {
						bad("a layout pass moved the section's scroll from %.0f to %.0f", r.SetTop, r.AfterFit)
					}
				} else if r.Scroll > r.Client {
					bad("a Station that fits has a scrollbar: %.0f of %.0f", r.Scroll, r.Client)
				}
				if !scrollbar && r.PageTop != 0 {
					bad("the page scrolled to %.0f", r.PageTop)
				}
				if d := r.Open.Zone - r.Before.Zone; d > 1 || d < -1 {
					bad("the zone height went from %.1f to %.1f", r.Before.Zone, r.Open.Zone)
				}
				if r.BoxLeft || r.After != r.Before {
					bad("closing left the section as %+v, was %+v", r.After, r.Before)
				}
			}
		})
	}
}
