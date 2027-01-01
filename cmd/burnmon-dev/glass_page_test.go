//go:build windows

// glass_page_test.go loads the new look in headless Chrome with made-up data.
// With BURNMON_SHOTS set to a folder it also writes screenshots there.
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"burnmon/internal/agentcount"
	"burnmon/internal/agentmap"
	"burnmon/internal/controls"
	"burnmon/internal/live"
	"burnmon/internal/meter"
	"burnmon/internal/snapshot"
	"burnmon/internal/snapshotwriter"
	"burnmon/internal/sysmon"
	"burnmon/internal/uistyle"
	"burnmon/internal/waits"
)

type glassOpts struct {
	sessions int
	full     bool // a meter file, context windows and a system sample
	look     string
	theme    string
	scene    string
	assets   bool     // three.js, the base, the scenes and the fonts
	stop     bool     // the first session is a background one and Stop is on
	helpers  int      // helpers of the first session in the agent map
	ended    int      // items that ended in the last 24 hours
	station  bool     // the Station's own script is in the page
	off      []string // sections switched off
	on       []string // sections switched on
	frames   bool     // screen frames come from a timer: headless Chrome hardly fires them
	frameMS  int      // the time between those frames, 0 means 16

	rows  func([]live.ListRow) // changes the made-up rows
	notes []string             // lines of the settings file warning
	today int64                // the total of today, 0 keeps the made-up one
	still bool                 // look.json says movement off
	width int                  // the width of look.json in percent, 0 keeps the whole window

	untitled []string // session ids without a stored title
	tree     string   // a folder with the waiting list, "" for none

	meter   *meter.Block // replaces the made-up meter block
	runs    int          // unattended runs that ended in the last 24 hours
	offLine string       // the line of the tools that are switched off
}

func glassTestPage(t *testing.T, o glassOpts) string {
	t.Helper()
	now := time.Now()
	iso := func(d time.Duration) string { return now.Add(-d).UTC().Format(time.RFC3339) }
	names := []string{"Sample task about a parser with a title that is far too long for one line of any list", "Second sample task",
		"Write a sample note", "Check a made-up table", "Tidy a demo folder"}
	agents := []string{"claude-code", "claude-code", "cowork", "codex", "copilot-cli"}
	states := []string{"working", "blocked", "working", "your_turn", "ended"}
	var rows []live.ListRow
	var sessions []*live.Session
	var items []waits.Item
	lanes, titles := map[string][]int64{}, map[string]string{}
	chart := live.Bucket{At: iso(time.Minute), BySession: map[string]live.ClassCounts{}, Cost: 0.2}
	for i := 0; i < o.sessions; i++ {
		id, k := fmt.Sprintf("fixture-%02d", i), i%len(agents)
		rows = append(rows, live.ListRow{Vendor: "v", SessionID: id, Agent: agents[k], Project: fmt.Sprintf("demo-%d", i%4), Model: "model-a",
			Kind: "interactive", State: "running", AgentState: states[k], Open: states[k] != "ended", LastTurn: iso(time.Duration(i) * time.Minute), Turns: 3, Tokens: 5000, CostUSD: 0.12})
		s := &live.Session{Vendor: "v", SessionID: id, Stage: "running", StageTool: "go test", Context: 60000}
		if o.full {
			s.ContextWindow = 200000
		}
		sessions = append(sessions, s)
		titles[id] = names[k]
		lane := make([]int64, 30)
		for m := range lane {
			if (m+i*3)%11 < 7 {
				lane[m] = int64(2000 + (m*7+i*13)%23*900)
			}
		}
		lanes[id] = lane
		chart.BySession[id] = live.ClassCounts{Fresh: 9000, Output: 1000}
		if states[k] == "blocked" {
			items = append(items, waits.Item{Kind: "question", ID: "session:v:" + id, Title: "Made-up question", Detail: "Which of the two sample values counts?", Since: iso(6 * time.Minute), AgeSeconds: 360, Source: "fixture", Group: "blocked", Holds: 1})
		}
	}
	var open []live.ListRow
	for _, r := range rows {
		if r.Open {
			open = append(open, r)
		}
	}
	if o.rows != nil {
		o.rows(rows)
		open = open[:0]
		for _, r := range rows {
			if r.Open {
				open = append(open, r)
			}
		}
	}
	for _, id := range o.untitled {
		delete(titles, id)
	}
	burn := live.Snapshot{GeneratedAt: iso(0), WindowStart: iso(30 * time.Minute), BucketSeconds: 60, Sessions: sessions, Chart: []live.Bucket{chart}}

	file := snapshot.Snapshot{SchemaVersion: snapshot.SchemaVersion, WrittenAt: iso(0), TickSeconds: 3600,
		Sources: []snapshot.Source{{Name: "store", OK: true, ReadAt: iso(0)}}, SessionsList: rows, OpenSessions: open,
		WaitItems: items, WaitCounts: waits.Counts{Blocked: len(items)}, AgentCounts: &agentcount.Counts{Open: o.sessions, Working: (o.sessions*2 + 4) / 5, Blocked: len(items)}}
	if o.full {
		file.Meter = &meter.Block{Files: 1, FiveHour: &meter.Limit{Pct: 62, WrittenAt: iso(2 * time.Minute)}, Sessions: []meter.SessionFill{}}
	}
	if o.meter != nil {
		file.Meter = o.meter
	}
	file.OffLine = o.offLine
	for i := 0; i < o.runs; i++ {
		file.EndedRuns = append(file.EndedRuns, live.RecentUnattended{Vendor: "anthropic", SessionID: fmt.Sprintf("run-%d", i),
			Ended: iso(time.Duration(i+4) * time.Hour), Project: fmt.Sprintf("night-%d", i+1), Turns: 7, Tokens: 9000})
	}
	for i := 0; i < o.ended; i++ {
		file.OutcomeItems = append(file.OutcomeItems, waits.Item{Kind: "finished", ID: fmt.Sprintf("done-%d", i), Title: fmt.Sprintf("Made-up finished job %d", i+1), Since: iso(3 * time.Hour), AgeSeconds: 10800, Source: "fixture", Group: "done"})
	}
	dir := t.TempDir()
	snapPath := filepath.Join(dir, "snapshot.json")
	controlsReady := map[string]bool{}
	if o.stop {
		file.AgentSessions = []snapshot.AgentSession{{Kind: "background", ID: "made-up-id", SessionID: "fixture-02"}}
		file.OpenSessions[2].Vendor, file.SessionsList[2].Vendor = "anthropic", "anthropic"
		controlsReady["stop"] = true
		if err := os.WriteFile(viewStatePath(dir), []byte(`{"controls":{"stop":true}}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(snapPath, b, 0o600); err != nil {
		t.Fatal(err)
	}
	p := sectionsPayloadWith(dir, snapPath, now, func() controls.Availability { return controls.Availability{Ready: controlsReady} },
		func() snapshotwriter.StatusView { return snapshotwriter.StatusView{} })
	p.ConfigNotes = append(p.ConfigNotes, o.notes...)
	p.Waiting = waitingFor(o.tree, p.Reading, now)
	for _, id := range o.off {
		p.Parts[id] = false
	}
	for _, id := range o.on {
		p.Parts[id] = true
	}
	if o.helpers > 0 {
		card := agentmap.Card{ID: "session:v:fixture-00", Children: []agentmap.Card{}}
		for i := 0; i < o.helpers; i++ {
			card.Children = append(card.Children, agentmap.Card{ID: fmt.Sprintf("subagent:%d", i), Subagent: true, Running: i%2 == 0, Children: []agentmap.Card{}})
		}
		p.AgentMap = &agentmap.View{Groups: []agentmap.Group{{ID: "none", Kind: "none", Cards: []agentmap.Card{card}}}}
	}
	sec, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if o.today == 0 {
		o.today = 1234567
	}
	tick := map[string]any{"now": now.UnixMilli(), "refresh_ms": 3600000, "hist_gap_ms": 25000, "burn": burn, "headline_today": o.today,
		"lanes": lanes, "titles": titles, "activity_heatmap": heatmapPayload{}}
	if o.full {
		sample := sysmon.Sample{Ts: now.Add(-time.Minute), CPUPct: 34, Cores: make([]float64, 16), MemUsedMB: 8000, MemTotalMB: 32000, GPUPct: -1}
		tick["process_groups_now"] = []sysmon.ProcessGroupSample{{Ts: now, Harness: "claude", CPUPct: 12, MemMB: 900}}
		now := struct {
			sysmon.Sample
			PressureScore int `json:"pressure_score"`
		}{sample, 20}
		tick["sysmon"], tick["sysmon_history"] = now, []sysmon.Sample{sample}
	}
	snap, err := json.Marshal(tick)
	if err != nil {
		t.Fatal(err)
	}
	stub := "window.bdevSections=function(){return Promise.resolve(" + string(sec) + ")};" +
		"window.__fixtureSnap=" + string(snap) + ";window.bdevSnapshotNow=function(){return Promise.resolve(window.__fixtureSnap)};"
	// The control bindings only count: a press must show the preview and run nothing.
	stub += "window.__runs=0;window.bdevControlPreview=function(){return Promise.resolve({token:'t',command:'made-up stop command',label:'demo',expires_in_ms:5000})};" +
		"window.bdevControlRun=function(){window.__runs++;return Promise.resolve({exit_code:0})};"
	if o.assets {
		js, err := json.Marshal(lookScripts())
		if err != nil {
			t.Fatal(err)
		}
		stub += "window.bdevLookAssets=function(){setTimeout(function(){" + string(js) +
			".forEach(function(s){var e=document.createElement('script');e.text=s;document.head.appendChild(e)})},0)};"
	}
	if o.frames {
		stub += fmt.Sprintf("window.requestAnimationFrame=function(f){return setTimeout(function(){f(performance.now())},%d)};", cmp.Or(o.frameMS, 16))
	}
	if o.still || o.width > 0 {
		stub += fmt.Sprintf("window.bdevLook=function(){return Promise.resolve({theme:'%s',glass:62,width:%d,movement:%v})};", o.theme, cmp.Or(o.width, 100), !o.still)
	}
	page := withGlass(uistyle.Inject(idlePage()))
	if o.station {
		page = assemblePage("space", "dark")
		page = strings.Replace(page, ` data-theme="light"`, "", 1)
	}
	attrs := ` data-scene="` + o.scene + `" data-uitheme="` + o.theme + `"`
	if o.theme == "light" {
		attrs += ` data-theme="light"`
	}
	if o.look == "glass" {
		attrs += ` class="look-glass"`
	}
	page = strings.Replace(page, `<html lang="en"`, `<html lang="en"`+attrs, 1)
	return strings.Replace(page, "</head>", "<script>"+stub+"</script></head>", 1)
}

// glassText loads the page and returns the text of parts of the glass root.
func glassText(t *testing.T, o glassOpts) map[string]string {
	t.Helper()
	probe := `<script>setTimeout(function(){window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap)},1500);setTimeout(function(){var r={};['#glTok','#glTokSub','#glNeed','#glNeedSub','#glWork','#glLimit','#glLimitSub','.gl-card','.gl-list','.gl-laptop','.gl-still'].forEach(function(s){var e=document.querySelector('#glass '+s);r[s]=e?e.textContent:'missing'});var p=document.createElement('pre');p.id='probe';p.textContent=JSON.stringify(r);document.body.appendChild(p)},3000)</script>`
	page := strings.Replace(glassTestPage(t, o), "</body>", probe+"</body>", 1)
	dom := headlessChrome(t, page, "--window-size=1440,890", "--virtual-time-budget=8000", "--dump-dom")
	m := regexp.MustCompile(`(?s)<pre id="probe">(.*?)</pre>`).FindSubmatch(dom)
	if m == nil {
		t.Fatal("the page gave no result")
	}
	var r map[string]string
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestGlassNotMeasured(t *testing.T) {
	t.Parallel()
	bare := glassText(t, glassOpts{sessions: 2, look: "glass", theme: "dark", scene: "lanes"})
	for id, want := range map[string]string{"#glLimit": "not measured", ".gl-card": "context not measured", ".gl-list": "context not measured", ".gl-laptop": "not measured: no system sample"} {
		if !strings.Contains(bare[id], want) {
			t.Errorf("%s reads %q, want %q", id, bare[id], want)
		}
	}
	if strings.Contains(bare["#glLimit"], "0") || strings.Contains(bare[".gl-card"], "context 0") {
		t.Errorf("a missing source reads as 0: %q, %q", bare["#glLimit"], bare[".gl-card"])
	}
	full := glassText(t, glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"})
	for id, want := range map[string]string{"#glLimit": "62%", "#glNeed": "1", "#glWork": "1", ".gl-card": "context 30%", ".gl-laptop": "CPU "} {
		if !strings.Contains(full[id], want) {
			t.Errorf("%s reads %q, want %q", id, full[id], want)
		}
	}
	if !strings.Contains(full[".gl-still"], "Second sample task") {
		t.Errorf("the flat lanes read %q", full[".gl-still"])
	}
}

func TestGlassShots(t *testing.T) {
	t.Parallel()
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("set BURNMON_SHOTS to a folder to write screenshots")
	}
	// after runs once the page stands: it opens a tab or the full map.
	shot := func(name string, w, h int, o glassOpts, after string) {
		// The whole set takes longer than one test run may last.
		if !strings.Contains(name, os.Getenv("BURNMON_SHOTS_ONLY")) {
			return
		}
		o.full, o.assets = o.sessions > 1, true
		if o.look == "" {
			o.look = "glass"
		}
		if o.scene == "" {
			o.scene = "lanes"
		}
		page := glassTestPage(t, o)
		if after != "" {
			page = strings.Replace(page, "</body>", "<script>setTimeout(function(){"+after+"},2500)</script></body>", 1)
		}
		headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", w, h), "--use-angle=swiftshader",
			"--enable-unsafe-swiftshader", "--run-all-compositor-stages-before-draw", "--virtual-time-budget=9000", "--screenshot="+filepath.Join(out, name+".png"))
	}
	for _, theme := range []string{"dark", "light"} {
		for _, size := range [][2]int{{960, 900}, {1440, 890}, {1536, 864}, {2576, 1400}} {
			w, h := size[0], size[1]
			at := fmt.Sprintf("glass_%s_%dx%d", theme, w, h)
			five := glassOpts{sessions: 5, theme: theme}
			shot(at+"_lanes", w, h, five, "")
			shot(at+"_crew", w, h, glassOpts{sessions: 5, theme: theme, scene: "crew", helpers: 8}, "")
			shot(at+"_station", w, h, glassOpts{sessions: 5, theme: theme, scene: "station", station: true, frames: true, frameMS: 100}, "")
			shot(at+"_map", w, h, glassOpts{sessions: 5, theme: theme, helpers: 8},
				"document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'m',bubbles:true}))")
			for _, tab := range []string{"totals", "now", "waits", "burn", "activity", "turns", "programs", "todo"} {
				shot(at+"_tab_"+tab, w, h, five, `var b=document.querySelector('#glass [data-tab-id="`+tab+`"]');if(b)b.click()`)
			}
			shot(at+"_empty", w, h, glassOpts{sessions: 1, theme: theme}, "")
			shot(at+"_settings", w, h, five, "document.getElementById('glSettings').click()")
		}
	}
	shot("classic_dark_1440x890", 1440, 890, glassOpts{sessions: 5, theme: "dark", look: "classic"}, "")
}

const glassClicks = `<script>window.__errs=[];window.onerror=function(m){window.__errs.push(String(m))};
setTimeout(function(){
  var r={}, d=document;
  function q(s){return d.querySelector(s)}
  function key(k){d.body.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true}))}
  function click(s){var e=q(s); if(e) e.click(); else window.__errs.push('no element '+s)}
  function place(){return q('#pageScroll').closest('#glass')?'bench':'page'}
  try{
    window.__bdevEnterFakeMode(); window.__bdevPaintFake(window.__fixtureSnap);
    key('c'); r.crew=q('html').getAttribute('data-scene'); r.boxes=d.querySelectorAll('#glass .gl-box').length;
    key('m'); r.map=getComputedStyle(q('#mapOverlay')).display; key('Escape');
    key('l'); r.lanes=q('html').getAttribute('data-scene');
    click('#glass [data-tab-id="waits"]'); r.tab=q('#glass').getAttribute('data-tab');
    r.waits=getComputedStyle(q('#pageScroll [data-part="waits"]')).display;
    r.chart=getComputedStyle(q('#pageScroll [data-part="burn_30min"]')).display;
    click('#glass .gl-list [data-row="anthropic|fixture-02"]'); r.card=q('#glass .gl-card h1').textContent;
    click('#glass .gl-card [data-ctl="stop"]');
    click('#glSettings'); r.gear=getComputedStyle(q('#secSettings')).display;
    r.start=place();
    click('[data-look="classic"]'); r.classic=place(); r.header=getComputedStyle(q('body > header')).display;
    r.glassShown=getComputedStyle(q('#glassScope')).display;
    click('[data-look="glass"]'); r.back=place();
  }catch(e){window.__errs.push(String(e&&e.stack||e))}
  setTimeout(function(){
    var c=q('#glass .gl-card .ctlcmd'); r.preview=c?c.textContent:''; r.confirm=!!q('#glass .gl-card [data-ctlgo]'); r.runs=window.__runs;
    r.errors=window.__errs.join(' | ');
    var p=d.createElement('pre');p.id='probe';p.textContent=JSON.stringify(r);d.body.appendChild(p);
  },600);
},3000)</script>`

// TestGlassClicks drives the keys, the tabs, the list, Settings and the look switch.
func TestGlassClicks(t *testing.T) {
	t.Parallel()
	page := strings.Replace(glassTestPage(t, glassOpts{sessions: 5, full: true, stop: true, look: "glass", theme: "dark", scene: "lanes"}), "</body>", glassClicks+"</body>", 1)
	dom := headlessChrome(t, page, "--window-size=1440,890", "--virtual-time-budget=8000", "--dump-dom")
	m := regexp.MustCompile(`(?s)<pre id="probe">(.*?)</pre>`).FindSubmatch(dom)
	if m == nil {
		t.Fatal("the page gave no result")
	}
	var r map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &r); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"errors": "", "crew": "crew", "boxes": float64(4), "map": "flex", "lanes": "lanes", "tab": "waits", "waits": "flex",
		"chart": "none", "card": "Write a sample note", "gear": "flex", "start": "bench", "classic": "page", "header": "flex",
		"glassShown": "none", "back": "bench", "preview": "made-up stop command", "confirm": true, "runs": float64(0)}
	for k, v := range want {
		if r[k] != v {
			t.Errorf("%s = %v, want %v", k, r[k], v)
		}
	}
}
