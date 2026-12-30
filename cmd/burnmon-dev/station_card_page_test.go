//go:build windows || darwin

// station_card_page_test.go hovers an agent with long values in headless Chrome
// and measures that the hover card stays inside the part of the Station its
// section shows, first line included.

package main

import (
	"encoding/json"
	"html"
	"regexp"
	"testing"
)

const stationCardMeasure = `
var out = [], i = 0;
function next(){
  if(i >= SIZES.length){ document.getElementById('out').textContent = JSON.stringify(out); return; }
  var s = SIZES[i++], f = document.createElement('iframe');
  f.style.cssText = 'border:0;display:block;width:' + s[0] + 'px;height:' + s[1] + 'px';
  f.srcdoc = PAGE;
  f.onload = function(){
    var w = f.contentWindow, d = w.document, r = {w: s[0], h: s[1]};
    function q(x){ return d.querySelector(x); }
    function hover(x, y){
      var cv = q('.bms-canvas');
      cv.dispatchEvent(new w.MouseEvent('mousemove', {clientX: x, clientY: y, bubbles: true}));
      var t = q('.bms-tip');
      return !!t && t.style.display === 'block' && t.textContent.indexOf('local-agent-mode') >= 0 ? t : null;
    }
    var steps = [
      [500, function(){
        var snap = w.__fixtureSnap, proj = 'C:';
        for(var k = 0; proj.length < 200; k++) proj += String.fromCharCode(92) + 'local-agent-mode-sessions-segment-' + k;
        var at = new Date().toISOString();
        snap.burn = snap.burn || {};
        snap.burn.sessions = [{session_id: 'card-1', vendor: 'anthropic', agent: 'claude-code', surface: 'claude-code',
          model: 'a-model-name-without-a-break-' + 'x'.repeat(60), project: proj.slice(0, 200), start: at, last_turn: at,
          turn_count: 4, context: 1000, context_window: 200000, tokens: 5000, cost: 0.1, cache_hit_ratio: 0,
          stage: 'reading', stage_since: at, stage_tool: 'mcp__' + 'y'.repeat(75)}];
        w.__bdevEnterFakeMode(); w.__bdevPaintFake(snap);
      }],
      [2500, function(){ d.dispatchEvent(new w.KeyboardEvent('keydown', {key: 'o', bubbles: true})); }],
      [1500, function(){
        var zb = q('.zone.burn .zonebody'), ps = q('#pageScroll');
        if(w.getComputedStyle(ps).overflowY === 'auto') ps.scrollTop += zb.getBoundingClientRect().top - ps.getBoundingClientRect().top;
      }]
    ];
    function scan(){
      var c = q('.bms-canvas').getBoundingClientRect();
      for(var y = c.top + 6; y < c.bottom; y += 8)
        for(var x = c.left + 6; x < c.right; x += 8) if(hover(x, y)) return {x: x, y: y};
      return null;
    }
    // The agent walks in, so the scan is tried again until it is found.
    function measure(tries){
      var zb = q('.zone.burn .zonebody'), ps = q('#pageScroll'), at = null;
      try {
        at = scan();
        if(at){
          var z = zb.getBoundingClientRect();
          zb.scrollTop += at.y - (z.top + z.bottom) / 2;
          at = scan();
        }
        var t = at && hover(at.x, at.y);
        if(t){
          z = zb.getBoundingClientRect();
          var b = t.getBoundingClientRect(), p = ps.getBoundingClientRect(), head = t.querySelector('.bms-tt-h').getBoundingClientRect();
          r.shown = true;
          r.card = [b.top, b.bottom]; r.head = head.top;
          r.view = [Math.max(z.top, p.top, 0), Math.min(z.bottom, p.bottom, w.innerHeight)];
          r.cut = 0;
          t.querySelectorAll('*').forEach(function(el){
            var e = el.getBoundingClientRect();
            if(e.height && (e.left < b.left - 1 || e.right > b.right + 1 || e.top < b.top - 1 || e.bottom > b.bottom + 1)) r.cut++;
          });
          r.wide = t.scrollWidth - t.clientWidth;
        }
      } catch(e){ r.err = e.message; }
      if(!r.shown && !r.err && tries > 0){ setTimeout(function(){ measure(tries - 1); }, 500); return; }
      out.push(r); f.remove(); next();
    }
    (function run(n){
      if(n >= steps.length){ measure(20); return; }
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

func TestStationHoverCardFitsItsSection(t *testing.T) {
	t.Parallel()
	pageJSON, err := json.Marshal(stationScrollPage(t, paneRowsOpts{scrollbar: false}))
	if err != nil {
		t.Fatal(err)
	}
	sizesJSON, _ := json.Marshal([][2]int{{792, 300}, {792, 431}, {1078, 506}, {1200, 700}, {1600, 900}})
	outer := "<!doctype html><meta charset=\"utf-8\"><body><pre id=\"out\"></pre><script>var PAGE=" + string(pageJSON) +
		", SIZES=" + string(sizesJSON) + ";" + stationCardMeasure + "</script>"
	dom := headlessChrome(t, outer, "--window-size=1920,1400", "--virtual-time-budget=300000", "--dump-dom")
	m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindSubmatch(dom)
	if m == nil || len(m[1]) == 0 {
		t.Fatal("the page gave no result")
	}
	var res []struct {
		W, H       int
		Shown      bool
		Card, View [2]float64
		Head, Wide float64
		Cut        int
		Err        string
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &res); err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		t.Logf("%dx%d: %+v", r.W, r.H, r)
		if r.Err != "" || !r.Shown {
			t.Errorf("%dx%d: no hover card: %q", r.W, r.H, r.Err)
			continue
		}
		if r.Card[0] < r.View[0]-0.5 || r.Card[1] > r.View[1]+0.5 {
			t.Errorf("%dx%d: card %.0f..%.0f outside the shown %.0f..%.0f", r.W, r.H, r.Card[0], r.Card[1], r.View[0], r.View[1])
		}
		if r.Head < r.View[0]-0.5 {
			t.Errorf("%dx%d: the first line at %.0f is above the shown part at %.0f", r.W, r.H, r.Head, r.View[0])
		}
		if r.Cut > 0 || r.Wide > 1 {
			t.Errorf("%dx%d: %d elements outside the card, %.0f px too wide", r.W, r.H, r.Cut, r.Wide)
		}
	}
}
