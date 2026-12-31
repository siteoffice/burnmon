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

// paneRowsOpts changes the made-up data: the number of vendors (0 is four) and
// whether the To Do section is switched on.
type paneRowsOpts struct {
	vendors   int
	todoOn    bool
	scrollbar bool
	waits     int  // waiting questions, 0 is four
	notes     int  // lines about a mistake in a settings file
	allParts  bool // every part switched on
	cloud     bool // the cloud mod's line under the vendor strip

	noStripRows bool // the vendor strip holds its Total row only
}

// paneRowsData returns the two answers the page asks for, with data for every
// pane of the default layout.
func paneRowsData(t *testing.T, o paneRowsOpts) (sectionsJSON, snapJSON []byte) {
	t.Helper()
	now := time.Now()
	iso := func(d time.Duration) string { return now.Add(-d).UTC().Format(time.RFC3339) }
	vendors := []struct{ agent, label string }{
		{"claude-code", "Claude Code"}, {"cowork", "Cowork"}, {"codex", "Codex"}, {"copilot-cli", "Copilot CLI"},
		{"copilot-vscode", "Copilot VS Code"}, {"hermes", "Hermes"}, {"other", "Other"},
	}
	if o.vendors == 0 {
		o.vendors = 4
	}
	vendors = vendors[:o.vendors]
	stripVendors := vendors
	if o.noStripRows {
		stripVendors = nil
	}

	strip := vendorstrip.Payload{GeneratedAt: iso(0), Total: vendorstrip.Row{AgentLabel: "Total"}}
	for i, v := range stripVendors {
		n := int64((i + 1) * 100000)
		strip.Rows = append(strip.Rows, vendorstrip.Row{Agent: v.agent, AgentLabel: v.label, Today: n, Week: 5 * n, Month: 20 * n})
		strip.Total.Today += n
		strip.Total.Week += 5 * n
		strip.Total.Month += 20 * n
	}

	if o.cloud {
		strip.CloudMod, strip.CloudModDelivered = "cloud mod: newest delivery 2026-12-27 10:00", true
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
	if o.waits == 0 {
		o.waits = 4
	}
	for i := 0; i < o.waits; i++ {
		waitItems = append(waitItems, waits.Item{Kind: "question", ID: fmt.Sprintf("w%d", i), Title: "A question waits for you", Since: iso(time.Hour), Source: "fixture", Group: "your_turn", Holds: 1})
		outcomes = append(outcomes, waits.Item{Kind: "outcome", ID: fmt.Sprintf("o%d", i), Title: "A run finished", Since: iso(time.Hour), Source: "fixture", Group: "done", Holds: 1})
	}

	dir := t.TempDir()
	snapPath := filepath.Join(dir, "snapshot.json")
	file := snapshot.Snapshot{SchemaVersion: snapshot.SchemaVersion, WrittenAt: iso(0), TickSeconds: 3600,
		Sources: []snapshot.Source{{Name: "store", OK: true, ReadAt: iso(0)}}, Processes: procs,
		WaitItems: waitItems, OutcomeItems: outcomes, WaitCounts: waits.Counts{YourTurn: o.waits, Done: o.waits}, SessionsList: list}
	b, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(snapPath, b, 0o600); err != nil {
		t.Fatal(err)
	}
	p := sectionsPayloadWith(dir, snapPath, now, func() controls.Availability { return controls.Availability{} },
		func() snapshotwriter.StatusView { return snapshotwriter.StatusView{} })
	if o.todoOn {
		p.Standard["todo"], p.Parts["todo"] = true, true
	}
	p.Scrollbar = o.scrollbar
	for i := 0; i < o.notes; i++ {
		p.ConfigNotes = append(p.ConfigNotes, fmt.Sprintf("burnmon.json, line %d: not read", i+1))
	}
	if o.allParts {
		for id := range p.Parts {
			p.Parts[id], p.Standard[id] = true, true
		}
	}
	if o.scrollbar {
		// Over 100 percent, which only the scrollbar allows: the page scrolls.
		p.SectionsPct = map[string]map[string]int{"standard": {"status": 40, "sessions_30min": 60, "processes_30min": 60}}
	}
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
	return paneRowsPageWith(t, paneRowsOpts{})
}

func paneRowsPageWith(t *testing.T, o paneRowsOpts) string {
	t.Helper()
	sec, snap := paneRowsData(t, o)
	stub := "<script>window.bdevSections=function(){return Promise.resolve(" + string(sec) +
		")};window.__fixtureSnap=" + string(snap) +
		";window.bdevSnapshotNow=function(){return Promise.resolve(window.__fixtureSnap)};</script>\n"
	page := uistyle.Inject(idlePage())
	return strings.Replace(page, "</head>", stub+"</head>", 1)
}

// chromeSlots holds the page tests that run side by side to four Chromes.
var chromeSlots = make(chan struct{}, 4)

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
	chromeSlots <- struct{}{}
	defer func() { <-chromeSlots }()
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
	t.Parallel()
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("set BURNMON_SHOTS to a folder to write the shots")
	}
	out, err := filepath.Abs(out)
	if err != nil {
		t.Fatal(err)
	}
	page := paneRowsPage(t)
	for _, size := range [][2]int{{1280, 860}, {1024, 480}, {1264, 700}, {1904, 1000}} {
		name := fmt.Sprintf("%s_%dx%d.png", os.Getenv("BURNMON_SHOT_NAME"), size[0], size[1])
		headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", size[0], size[1]),
			"--virtual-time-budget=5000", "--screenshot="+filepath.Join(out, name))
	}
}

// paneRowsMeasure runs in the outer page: one frame per window size, one after
// the other. It reads which rows each pane shows, what is folded and whether
// the page scrolls or two panes overlap.
const paneRowsMeasure = `
var out = [], i = 0;
function box(el){ return el.getBoundingClientRect(); }
function shownEl(el){ return !!el && el.getClientRects().length > 0; }
// onScreen: the whole element lies inside its pane and every box that clips it,
// and inside the window.
function onScreen(el, pane, w){
  var r = box(el);
  if(r.height < 1) return false;
  for(var a = el.parentElement; a; a = a.parentElement){
    var o = w.getComputedStyle(a).overflowY;
    if(a === pane || o !== 'visible'){ if(r.bottom > box(a).bottom + 1) return false; }
    if(a === pane) break;
  }
  return r.bottom <= w.innerHeight + 1 && r.right <= w.innerWidth + 1;
}
function scrolled(el, pane, w){
  for(var a = el.parentElement; a && a !== pane; a = a.parentElement){
    var o = w.getComputedStyle(a).overflowY;
    if(o === 'auto' || o === 'scroll') return true;
  }
  return false;
}
// name, pane, rows, never folded, part, label on the fold line, rows the label counts.
var PANES = [
  ['waits', '#secRow1 > [data-sec="waits"]', '.secitem', true],
  ['vendor_strip', '#vendorStripPanel', 'tbody tr:not(.pct-more)', true],
  ['sessions_list', '#sessionsList', 'tbody tr:not(.pct-more)', true],
  ['turn_ticker', '#turnTickerPanel', '#turnTicker > :not(.pct-more)', false, 'turn_ticker', 'Turn ticker', '#turnTicker > :not(.pct-more)'],
  ['process_groups', '#processGroupsPanel', 'tbody tr:not(.pct-more)', false, 'process_groups', 'Process groups', '#processGroups > tr:not(.pct-more)'],
  ['processes', '#processesHost', 'tbody tr:not(.pct-more)', false, 'processes', 'Processes', '#processesHost tbody tr:not(.pct-more)'],
  ['harness_heatmap', '#harnessHeatmapPanel', '.heatrow', false, 'heatmap', 'Heatmap', '#harnessHeatmap .heatrow'],
  ['cpu_cores', '.cpubox', '.coreitem:not(.pct-more)', false, 'system', 'CPU', '#coreGrid .coreitem:not(.pct-more)'],
  ['memory', '#boxMemory', '.line', false, 'process_groups', 'Memory', '#boxMemory .line'],
  ['todo', '#todoPanel', '.todorow', false, 'todo', 'To Do', '#todoBody .todorow']
];
// The boxes no two of which may overlap.
var BOXES = '#secRow1 > .secpanel, .burnchart, #burnLegend, #sessionsList, #vendorStripPanel, #activityPanel, ' +
  '#harnessHeatmapPanel, #turnTickerPanel, .cpubox, .histwrap, #processGroupsPanel, .sysbottom > *, #processesHost, #todoPanel, .pct-fold';
function measure(w){
  var d = w.document, bad = [];
  var ps = d.getElementById('pageScroll');
  if(w.getComputedStyle(ps).overflowY !== 'hidden') bad.push('the page can scroll');
  if(ps.scrollHeight > ps.clientHeight + 1) bad.push('the page is ' + (ps.scrollHeight - ps.clientHeight) + ' px too tall');
  if(d.documentElement.scrollHeight > w.innerHeight + 1) bad.push('the document is taller than the window');
  var total = d.querySelector('#vendorStripPanel tr.totalrow'), strip = d.getElementById('vendorStripPanel');
  if(!total || !onScreen(total, strip, w)) bad.push('no Total row');
  // A row of Waits on you still says what waits: its text has room.
  var what = d.querySelector('#secRow1 > [data-sec="waits"] .secitem .secwhat');
  if(what && box(what).width < 60) bad.push('the waits text is ' + Math.round(box(what).width) + ' px wide');
  var chart = d.querySelector('.burnchart');
  if(!shownEl(chart) || box(chart).height < 30 || !onScreen(chart, chart.parentElement, w)) bad.push('no burn chart');
  var labels = {};
  Array.prototype.forEach.call(d.querySelectorAll('.pct-fold [data-part]'), function(l){
    if(!shownEl(l)) return;
    if(!onScreen(l, l.parentElement, w) || box(l).right > box(l.parentElement).right + 1) bad.push('fold label cut: ' + l.textContent);
    labels[l.getAttribute('data-name')] = l;
  });
  // To Do is not a system pane: with height enough it stays whole.
  if(TODO && w.innerHeight >= 860 && !shownEl(d.getElementById('todoPanel'))) bad.push('To Do folded at a height that holds it');
  PANES.forEach(function(p){
    var pane = d.querySelector(p[1]);
    if(p[0] === 'todo' && !TODO) return;
    if(!pane){ bad.push(p[0] + ': no pane'); return; }
    // A part the layout has switched off draws nothing at all.
    if(!shownEl(pane) && (pane.classList.contains('sec-off') || !pane.children.length)) return;
    if(!shownEl(pane)){
      var l = labels[p[5]];
      if(p[3]){ bad.push(p[0] + ': gone'); return; }
      if(!l || l.getAttribute('data-part') !== p[4]){ bad.push(p[0] + ': gone without a fold label'); return; }
      var n = d.querySelectorAll(p[6]).length, want = p[5] + ' ' + n;
      if(!n || l.textContent !== want) bad.push(p[0] + ': fold label "' + l.textContent + '", want "' + want + '"');
      return;
    }
    if(labels[p[5]]) bad.push(p[0] + ': shown and on the fold line');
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
  // The CPU box and the three boxes under the process groups are whole or folded.
  Array.prototype.forEach.call(d.querySelectorAll('.cpubox, .sysbox'), function(e){
    if(shownEl(e) && (e.scrollHeight > e.clientHeight + 1 || !onScreen(e, e.parentElement, w) || e.querySelector('.pct-cut'))) bad.push((e.id || 'cpubox') + ' is cut');
  });
  var all = Array.prototype.filter.call(d.querySelectorAll(BOXES), function(e){ return shownEl(e) && box(e).height >= 1; });
  for(var a = 0; a < all.length; a++){
    for(var b = a + 1; b < all.length; b++){
      if(all[a].contains(all[b]) || all[b].contains(all[a])) continue;
      var x = box(all[a]), y = box(all[b]);
      var wOver = Math.min(x.right, y.right) - Math.max(x.left, y.left), hOver = Math.min(x.bottom, y.bottom) - Math.max(x.top, y.top);
      if(wOver > 1 && hOver > 1) bad.push('overlap ' + (all[a].id || all[a].className) + ' / ' + (all[b].id || all[b].className) + ' by ' + Math.round(hOver) + ' px');
    }
  }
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
        out.push({ w: s[0], h: s[1], bad: bad });
        f.remove();
        next();
      }, 2500);
    }, 500);
  };
  document.body.appendChild(f);
}
next();
`

// With Overall scrollbar switched on, a page scrolled down stays there while
// the ticks paint it again: the layout pass measures the same room whether
// the page is scrolled or not.
func TestPageKeepsItsScrollAcrossTicks(t *testing.T) {
	t.Parallel()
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
			page := paneRowsPageWith(t, paneRowsOpts{scrollbar: true})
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

// The page never scrolls: at 60 window sizes and with four data sets the vendor
// strip shows its Total row, every pane with data shows a row or stands on the
// fold line with its row count, no row is cut and no two panes overlap.
func TestPaneRowsAtSixtySizes(t *testing.T) {
	t.Parallel()
	var sizes [][2]int
	for _, w := range []int{1024, 1152, 1264, 1280, 1599, 1600, 1904} {
		for _, h := range []int{480, 560, 700, 860, 1000, 1150, 1300} {
			sizes = append(sizes, [2]int{w, h})
		}
	}
	sizes = append(sizes, [2]int{1151, 600}, [2]int{1279, 600}, [2]int{1024, 520}, [2]int{1024, 600}, [2]int{1264, 540},
		[2]int{1599, 530}, [2]int{1600, 520}, [2]int{1904, 540}, [2]int{1904, 600}, [2]int{1500, 650}, [2]int{1280, 800})
	if len(sizes) != 60 {
		t.Fatalf("%d sizes, want 60", len(sizes))
	}
	for _, c := range []struct {
		name string
		o    paneRowsOpts
	}{
		{"four vendors", paneRowsOpts{}},
		{"seven vendors", paneRowsOpts{vendors: 7}},
		{"one vendor", paneRowsOpts{vendors: 1}},
		{"To Do on", paneRowsOpts{todoOn: true}},
	} {
		t.Run(c.name, func(t *testing.T) { paneRowsCheck(t, c.o, sizes) })
	}
}

// paneRowsCheck loads the page with o's data at every size and fails for each
// size where paneRowsMeasure finds a problem.
func paneRowsCheck(t *testing.T, o paneRowsOpts, sizes [][2]int) {
	t.Helper()
	pageJSON, err := json.Marshal(paneRowsPageWith(t, o))
	if err != nil {
		t.Fatal(err)
	}
	sizesJSON, _ := json.Marshal(sizes)
	outer := "<!doctype html><meta charset=\"utf-8\"><body><pre id=\"out\"></pre><script>var PAGE=" + string(pageJSON) +
		", SIZES=" + string(sizesJSON) + ", TODO=" + fmt.Sprint(o.todoOn) + ";" + paneRowsMeasure + "</script>"
	dom := headlessChrome(t, outer, "--window-size=1920,1400", "--virtual-time-budget=400000", "--dump-dom")
	m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindSubmatch(dom)
	if m == nil || len(m[1]) == 0 {
		t.Fatal("the page gave no result")
	}
	var res []struct {
		W, H int
		Bad  []string
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &res); err != nil {
		t.Fatal(err)
	}
	if len(res) != len(sizes) {
		t.Fatalf("%d of %d sizes measured", len(res), len(sizes))
	}
	failed := 0
	for _, r := range res {
		if len(r.Bad) > 0 {
			failed++
			t.Logf("%dx%d: %s", r.W, r.H, strings.Join(r.Bad, "; "))
		}
	}
	if failed > 0 {
		t.Errorf("%d of %d sizes fail", failed, len(res))
	}
}

// Four cases the sixty sizes miss: a cloud line under the vendor strip, one
// waiting question, lines about a settings mistake above the page, and every
// part switched on.
func TestPaneRowsInTheHardCases(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		o     paneRowsOpts
		sizes [][2]int
	}{
		{"cloud line", paneRowsOpts{vendors: 7, cloud: true}, [][2]int{{1700, 1160}, {1700, 1170}, {1700, 1180}, {1700, 1190}}},
		{"cloud line, all parts", paneRowsOpts{vendors: 7, cloud: true, allParts: true}, [][2]int{{1800, 1290}}},
		{"one question", paneRowsOpts{waits: 1}, [][2]int{{1200, 555}, {1250, 580}, {1290, 600}, {1680, 505}, {1680, 560}, {1300, 560}, {1300, 576}, {1300, 590}, {1300, 604}}},
		{"three notes", paneRowsOpts{notes: 3}, [][2]int{{1024, 480}, {1279, 480}, {1100, 505}}},
		{"one note", paneRowsOpts{notes: 1}, [][2]int{{1279, 480}}},
		{"all parts", paneRowsOpts{allParts: true}, [][2]int{{1100, 930}, {1024, 1290}, {1290, 600}, {1366, 768}, {1440, 789}, {1024, 480}, {1279, 480}}},
	} {
		t.Run(c.name, func(t *testing.T) { paneRowsCheck(t, c.o, c.sizes) })
	}
}

// The vendor strip is as high with the Total row only as with vendors under
// it, so no pane moves when the first vendor comes in.
func TestVendorStripMinimumDoesNotFollowItsRows(t *testing.T) {
	t.Parallel()
	const probe = `<script>
setTimeout(function(){ window.__bdevEnterFakeMode(); window.__bdevPaintFake(window.__fixtureSnap); }, 1500);
setTimeout(function(){
  var pre = document.createElement('pre'); pre.id = 'out';
  pre.textContent = String(window.__bdevFit.panes.vendor_strip.min); document.body.appendChild(pre);
}, 5000);
</script></body>`
	min := func(o paneRowsOpts) string {
		page := paneRowsPageWith(t, o)
		at := strings.LastIndex(page, "</body>")
		page = page[:at] + probe + page[at+len("</body>"):]
		dom := headlessChrome(t, page, "--window-size=1600,900", "--virtual-time-budget=30000", "--dump-dom")
		m := regexp.MustCompile(`<pre id="out">(\d+)</pre>`).FindSubmatch(dom)
		if m == nil {
			t.Fatal("the page gave no result")
		}
		return string(m[1])
	}
	if one, many := min(paneRowsOpts{noStripRows: true}), min(paneRowsOpts{}); one != many {
		t.Errorf("vendor strip minimum %s px with the Total row only, %s px with vendors", one, many)
	}
}
