//go:build windows || darwin

// pane_rows_page_test.go loads the real page in headless Chrome with made-up
// data and measures, per window size, which rows of each pane are on screen.
// Every file, profile and store it touches is in a temp folder.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/history"
	"burnmon/internal/live"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/sysmon"
	"burnmon/internal/testexec"
	"burnmon/internal/todo"
	"burnmon/internal/uistyle"
	"burnmon/internal/vendorstrip"
	"burnmon/internal/waits"
)

// paneRowsData returns the two answers the page asks for, with four vendors and
// data for every pane of the default layout.
func paneRowsData(t *testing.T) (sectionsJSON, snapJSON []byte) {
	t.Helper()
	now := time.Now()
	iso := func(d time.Duration) string { return now.Add(-d).UTC().Format(time.RFC3339) }
	vendors := []struct{ agent, label string }{
		{"claude-code", "Claude Code"}, {"cowork", "Cowork"}, {"codex", "Codex"}, {"copilot-cli", "Copilot CLI"},
	}

	strip := vendorstrip.Payload{GeneratedAt: iso(0), Total: vendorstrip.Row{AgentLabel: "Total"}}
	for i, v := range vendors {
		n := int64((i + 1) * 100000)
		strip.Rows = append(strip.Rows, vendorstrip.Row{Agent: v.agent, AgentLabel: v.label, Today: n, Week: 5 * n, Month: 20 * n})
		strip.Total.Today += n
		strip.Total.Week += 5 * n
		strip.Total.Month += 20 * n
	}

	var list []live.ListRow
	var turns []live.TurnEvent
	bySession := map[string]live.ClassCounts{}
	for i := 0; i < 8; i++ {
		v := vendors[i%len(vendors)]
		id := fmt.Sprintf("fixture-%d", i)
		list = append(list, live.ListRow{Vendor: v.agent, SessionID: id, Agent: v.agent, Project: fmt.Sprintf("project-%d", i),
			Model: "model-a", Kind: "interactive", State: "running", LastTurn: iso(time.Duration(i) * time.Minute), Turns: 3, Tokens: 5000, CostUSD: 0.12})
		bySession[id] = live.ClassCounts{Fresh: 1000, Output: 200}
	}
	for i := 0; i < 12; i++ {
		v := vendors[i%len(vendors)]
		turns = append(turns, live.TurnEvent{Vendor: v.agent, Agent: v.agent, SessionID: fmt.Sprintf("fixture-%d", i%8), Turn: i + 1,
			At: iso(time.Duration(i) * time.Minute), Fresh: 1000, Output: 200})
	}
	burn := live.Snapshot{GeneratedAt: iso(0), RunningWindowSeconds: 1800, WindowStart: iso(30 * time.Minute), BucketSeconds: 60,
		Chart: []live.Bucket{{At: iso(time.Minute), BySession: bySession}}, Turns: turns}

	var groups []sysmon.ProcessGroupSample
	var procs []snapshot.Process
	for i, h := range []string{"Claude Code", "Codex", "Copilot CLI", "BurnMon Dev", "Other"} {
		groups = append(groups, sysmon.ProcessGroupSample{Ts: now, Harness: sysmon.Harness(h), CPUPct: float64(5 - i), MemMB: 200, IOBps: 1000})
		procs = append(procs, snapshot.Process{Harness: h, CPUPct: float64(5 - i), MemMB: 200, IOBps: 1000, Source: "sysmon"})
	}
	sample := sysmon.Sample{Ts: now, CPUPct: 20, Cores: make([]float64, 16), MemUsedMB: 8000, MemTotalMB: 32000}

	var rows []history.Row
	for i := 0; i < 60; i++ {
		var r history.Row
		r.Key = now.AddDate(0, 0, -i).Format("2006-01-02")
		r.Tokens = 1000
		rows = append(rows, r)
	}

	var waitItems, outcomes []waits.Item
	for i := 0; i < 4; i++ {
		waitItems = append(waitItems, waits.Item{Kind: "question", ID: fmt.Sprintf("w%d", i), Title: "A question waits for you", Since: iso(time.Hour), Source: "fixture", Group: "your_turn", Holds: 1})
		outcomes = append(outcomes, waits.Item{Kind: "outcome", ID: fmt.Sprintf("o%d", i), Title: "A run finished", Since: iso(time.Hour), Source: "fixture", Group: "done", Holds: 1})
	}

	dir := t.TempDir()
	snapPath := filepath.Join(dir, "snapshot.json")
	file := snapshot.Snapshot{SchemaVersion: snapshot.SchemaVersion, WrittenAt: iso(0), TickSeconds: 3600,
		Sources: []snapshot.Source{{Name: "store", OK: true, ReadAt: iso(0)}}, Processes: procs,
		WaitItems: waitItems, OutcomeItems: outcomes, WaitCounts: waits.Counts{YourTurn: 4, Done: 4}, SessionsList: list}
	b, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(snapPath, b, 0o600); err != nil {
		t.Fatal(err)
	}
	p := sectionsPayloadWith(dir, snapPath, now, func() controls.Availability { return controls.Availability{} },
		func() snapshotwriter.StatusView { return snapshotwriter.StatusView{} })
	if sectionsJSON, err = json.Marshal(p); err != nil {
		t.Fatal(err)
	}

	snapJSON, err = json.Marshal(map[string]any{
		"now": now.UnixMilli(), "refresh_ms": 3600000, "hist_gap_ms": 25000,
		"sysmon": sample, "sysmon_history": []sysmon.Sample{sample},
		"process_groups_now": groups, "process_groups_history": groups,
		"burn": burn, "vendor_strip": strip, "activity_heatmap": heatmapPayload{Rows: rows},
		"todo":           todoStatusPayload{Enabled: true, SignedIn: true},
		"todo_tasks":     todoTasksPayload{Items: []todo.Item{{Title: "First task", List: "Tasks"}, {Title: "Second task", List: "Tasks"}, {Title: "Third task", List: "Tasks"}}},
		"headline_today": strip.Total.Today,
	})
	if err != nil {
		t.Fatal(err)
	}
	return sectionsJSON, snapJSON
}

// paneRowsPage is the page with its two reading bindings answered by the made-up data.
func paneRowsPage(t *testing.T) string {
	t.Helper()
	sec, snap := paneRowsData(t)
	stub := "<script>window.bdevSections=function(){return Promise.resolve(" + string(sec) +
		")};window.__fixtureSnap=" + string(snap) +
		";window.bdevSnapshotNow=function(){return Promise.resolve(window.__fixtureSnap)};</script>\n"
	page := uistyle.Inject(idlePage())
	return strings.Replace(page, "</head>", stub+"</head>", 1)
}

// headlessChrome runs Chrome with a temp profile on one file of page and
// returns what it printed. It skips when Chrome is not installed.
func headlessChrome(t *testing.T, page string, extra ...string) []byte {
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
	args := append([]string{"--headless=new", "--disable-gpu", "--no-first-run", "--disable-background-networking",
		"--hide-scrollbars", "--user-data-dir=" + filepath.Join(dir, "profile")}, extra...)
	out, err := testexec.CommandContext(ctx, chrome, append(args, u.String())...).Output()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	return out
}

// TestPaneRowsShots writes the shots of the default window when BURNMON_SHOTS
// names a folder; BURNMON_SHOT_NAME is the file name prefix.
func TestPaneRowsShots(t *testing.T) {
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("set BURNMON_SHOTS to a folder to write the shots")
	}
	out, err := filepath.Abs(out)
	if err != nil {
		t.Fatal(err)
	}
	page := paneRowsPage(t)
	for _, size := range [][2]int{{1280, 860}, {1264, 700}, {1904, 1000}} {
		name := fmt.Sprintf("%s_%dx%d.png", os.Getenv("BURNMON_SHOT_NAME"), size[0], size[1])
		headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", size[0], size[1]),
			"--virtual-time-budget=5000", "--screenshot="+filepath.Join(out, name))
	}
}

// paneRowsMeasure runs in the outer page: one frame per window size, one after
// the other. It reads which rows each pane shows.
const paneRowsMeasure = `
var out = [], i = 0;
function box(el){ return el.getBoundingClientRect(); }
// onScreen: the whole element lies inside its pane and every box that clips it,
// and inside the window, or the page scrolls to it.
function pageScrolls(w){ return w.getComputedStyle(w.document.getElementById('pageScroll')).overflowY === 'auto'; }
function onScreen(el, pane, w){
  var r = box(el);
  if(r.height < 1) return false;
  for(var a = el.parentElement; a; a = a.parentElement){
    var o = w.getComputedStyle(a).overflowY;
    if(a === pane || o !== 'visible'){ if(r.bottom > box(a).bottom + 1) return false; }
    if(a === pane) break;
  }
  return pageScrolls(w) || r.bottom <= w.innerHeight + 1;
}
function scrolled(el, pane, w){
  for(var a = el.parentElement; a && a !== pane; a = a.parentElement){
    var o = w.getComputedStyle(a).overflowY;
    if(o === 'auto' || o === 'scroll') return true;
  }
  return false;
}
var PANES = [
  ['waits', '#secRow1 > [data-sec="waits"]', '.secitem'],
  ['vendor_strip', '#vendorStripPanel', 'tbody tr:not(.pct-more)'],
  ['sessions_list', '#sessionsList', 'tbody tr:not(.pct-more)'],
  ['turn_ticker', '#turnTickerPanel', '#turnTicker > :not(.pct-more)'],
  ['process_groups', '#processGroupsPanel', 'tbody tr:not(.pct-more)'],
  ['processes', '#processesHost', 'tbody tr:not(.pct-more)'],
  ['harness_heatmap', '#harnessHeatmapPanel', '.heatrow'],
  ['cpu_cores', '.cpubox', '.coreitem:not(.pct-more)'],
  ['memory', '#boxMemory', '.line'],
  ['todo', '#todoPanel', '.todorow']
];
function measure(w){
  var d = w.document, bad = [];
  var total = d.querySelector('#vendorStripPanel tr.totalrow'), strip = d.getElementById('vendorStripPanel');
  if(!total || !onScreen(total, strip, w)) bad.push('no Total row');
  PANES.forEach(function(p){
    var pane = d.querySelector(p[1]);
    if(!pane){ bad.push(p[0] + ': no pane'); return; }
    if(!pane.getClientRects().length) return; // switched off in the default layout
    var rows = Array.prototype.slice.call(pane.querySelectorAll(p[2]));
    if(!rows.length){ bad.push(p[0] + ': no data'); return; }
    var shown = 0, hidden = 0;
    rows.forEach(function(r){
      if(onScreen(r, pane, w)) shown++;
      else if(!scrolled(r, pane, w)) hidden++;
    });
    var said = 0;
    Array.prototype.forEach.call(pane.querySelectorAll('.pct-more'), function(m){ if(onScreen(m, pane, w)) said += +m.getAttribute('data-n'); });
    if(!shown) bad.push(p[0] + ': no row');
    if(hidden !== said) bad.push(p[0] + ': ' + hidden + ' hidden, "+' + said + ' more"');
  });
  return bad;
}
function next(){
  if(i >= SIZES.length){ document.getElementById('out').textContent = JSON.stringify(out); return; }
  var s = SIZES[i++], f = document.createElement('iframe');
  f.style.cssText = 'border:0;display:block;width:' + s[0] + 'px;height:' + s[1] + 'px';
  f.srcdoc = PAGE;
  f.onload = function(){
    var w = f.contentWindow;
    // Painted by hand once the layout answer is in, so no frame timing decides.
    setTimeout(function(){
      try { w.__bdevEnterFakeMode(); w.__bdevPaintFake(w.__fixtureSnap); } catch(e){ console.log(e); }
      setTimeout(function(){
        var bad;
        try { bad = measure(w); } catch(e){ bad = ['measure: ' + e.message]; }
        out.push({ w: s[0], h: s[1], bad: bad, scroll: pageScrolls(w) });
        f.remove();
        next();
      }, 2500);
    }, 500);
  };
  document.body.appendChild(f);
}
next();
`

// A page scrolled down stays there while the ticks paint it again: the layout
// pass measures the same room whether the page is scrolled or not.
func TestPageKeepsItsScrollAcrossTicks(t *testing.T) {
	const probe = `<script>
setTimeout(function(){ window.__bdevEnterFakeMode(); window.__bdevPaintFake(window.__fixtureSnap); }, 1500);
setTimeout(function(){
  var ps = document.getElementById('pageScroll'), max = ps.scrollHeight - ps.clientHeight, seen = [], n = 0;
  var want = Math.round(max * FRAC);
  ps.scrollTop = want;
  function tick(){
    window.__bdevPaintFake(window.__fixtureSnap);
    setTimeout(function(){
      seen.push({top: Math.round(ps.scrollTop), scrolls: getComputedStyle(ps).overflowY === 'auto'});
      if(++n < 5){ tick(); return; }
      var pre = document.createElement('pre'); pre.id = 'out';
      pre.textContent = JSON.stringify({max: max, want: want, seen: seen}); document.body.appendChild(pre);
    }, 1200);
  }
  tick();
}, 4000);
</script></body>`
	for _, size := range [][2]int{{1290, 960}, {1500, 800}} {
		for _, frac := range []string{"0.75", "1"} {
			page := paneRowsPage(t)
			at := strings.LastIndex(page, "</body>")
			page = page[:at] + strings.Replace(probe, "FRAC", frac, 1) + page[at+len("</body>"):]
			dom := headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", size[0], size[1]), "--virtual-time-budget=60000", "--dump-dom")
			m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindSubmatch(dom)
			if m == nil {
				t.Fatal("the page gave no result")
			}
			var got struct {
				Max, Want int
				Seen      []struct {
					Top     int
					Scrolls bool
				}
			}
			if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &got); err != nil {
				t.Fatal(err)
			}
			if got.Max <= 0 {
				t.Fatalf("%dx%d does not scroll, so the case tests nothing", size[0], size[1])
			}
			for i, s := range got.Seen {
				if s.Top != got.Want || !s.Scrolls {
					t.Errorf("%dx%d at %d of %d: after tick %d at %d, scrolling %v", size[0], size[1], got.Want, got.Max, i+1, s.Top, s.Scrolls)
					break
				}
			}
		}
	}
}

// Run 4, scope 1: every pane with data shows at least one row, the vendor strip
// its Total row, and every hidden row is counted in "+N more". 50 window sizes.
func TestPaneRowsAtFiftySizes(t *testing.T) {
	var sizes [][2]int
	for _, w := range []int{1264, 1904} {
		for h := 700; h <= 1300; h += 25 {
			sizes = append(sizes, [2]int{w, h})
		}
	}
	pageJSON, err := json.Marshal(paneRowsPage(t))
	if err != nil {
		t.Fatal(err)
	}
	sizesJSON, _ := json.Marshal(sizes)
	outer := "<!doctype html><meta charset=\"utf-8\"><body><pre id=\"out\"></pre><script>var PAGE=" + string(pageJSON) +
		", SIZES=" + string(sizesJSON) + ";" + paneRowsMeasure + "</script>"
	dom := headlessChrome(t, outer, "--window-size=1920,1400", "--virtual-time-budget=400000", "--dump-dom")
	m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindSubmatch(dom)
	if m == nil || len(m[1]) == 0 {
		t.Fatal("the page gave no result")
	}
	var res []struct {
		W, H   int
		Bad    []string
		Scroll bool
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &res); err != nil {
		t.Fatal(err)
	}
	if len(res) != len(sizes) {
		t.Fatalf("%d of %d sizes measured", len(res), len(sizes))
	}
	failed, scrolls := 0, 0
	for _, r := range res {
		if r.Scroll {
			scrolls++
			t.Logf("%dx%d: the page scrolls", r.W, r.H)
			// Side by side the rows always fit; only a low narrow window may scroll.
			if r.W >= 1600 || r.H > 1100 {
				t.Errorf("%dx%d must not scroll", r.W, r.H)
			}
		}
		if len(r.Bad) > 0 {
			failed++
			t.Logf("%dx%d: %s", r.W, r.H, strings.Join(r.Bad, "; "))
		}
	}
	t.Logf("%d of %d sizes scroll", scrolls, len(res))
	if failed > 0 {
		t.Errorf("%d of %d sizes fail", failed, len(res))
	}
}
