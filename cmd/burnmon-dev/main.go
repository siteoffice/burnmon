//go:build windows || (darwin && cgo)

// Command burnmon-dev is BurnMon Dev: a second window (WebView2 on Windows,
// WKWebView via webview_go on macOS), alongside
// burnmon.exe, that shows what running AI agents does to the token/cost
// side (burn) and the machine (system) on one screen, one time axis.
// 04_assets\2026-09-24_burnmon_dev_design.md is the design this follows.
// Phase 1 wired the system-side sampler and both viewports' empty panels;
// phase 2 starts the same live watch and adapter polls cmd\burnmon\app.go
// runs, into the same shared burnmon.db, and wires the burn zone (chart,
// session cards, vendor strip, turn ticker) against it. Phase 2b (this
// pass) adds the token-monitor items: headline running total, tok/min,
// the activity heatmap and cache-hit breakdown, design doc section 9.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"burnmon/internal/controls"
	"burnmon/internal/devexport"
	"burnmon/internal/fatalbox"
	"burnmon/internal/history"
	"burnmon/internal/historyadmin"
	"burnmon/internal/live"
	"burnmon/internal/pricing"
	"burnmon/internal/snapshot"
	"burnmon/internal/store"
	"burnmon/internal/sysmon"
	"burnmon/internal/toolswitch"
	"burnmon/internal/todo"
	"burnmon/internal/uistyle"
	"burnmon/internal/vendorstrip"
	"burnmon/internal/winbind"
)

const stationMarker = "<!--BM_STATION-->"

// assemblePage returns page.html with the Station scripts at its marker:
// both atlases, window.BM_STATION_THEME, then station.js. The theme lands
// in a script string, so only the two known names pass and anything else
// becomes "space". The page keeps working without the scripts
// (window.BMStation is checked before use), so a missing marker only costs
// the secret screen.
func assemblePage(theme, uiTheme string) string {
	if theme != "site" {
		theme = "space"
	}
	page := uistyle.Inject(pageHTML)
	if sk := skinNow(); sk.Applied {
		// A followed skin decides light or dark and sets its colours before the first paint (skins spec scope 6).
		page = strings.Replace(page, `<style id="bm-skin"></style>`, `<style id="bm-skin">`+sk.CSS+`</style>`, 1)
		uiTheme = map[bool]string{true: "light", false: "dark"}[sk.Light]
	}
	if uiTheme == "light" {
		// Light is set in the markup, so it is there before the first paint.
		page = strings.Replace(page, `<html lang="en">`, `<html lang="en" data-theme="light">`, 1)
	}
	page = withGlass(page)
	return strings.Replace(page, stationMarker,
		"<script>\n"+stationAtlasJS+"\n</script>\n<script>\n"+stationAtlasSiteJS+"\n</script>\n"+
			`<script>window.BM_STATION_THEME = "`+theme+`";</script>`+"\n"+
			"<script>\n"+stationJS+"\n</script>", 1)
}

func init() {
	// go-webview2 pumps a Win32 message loop tied to the thread that
	// created the window; keep that on one OS thread for the life of the
	// process, same as cmd\burnmon\main.go.
	runtime.LockOSThread()

	// Same fix as cmd\burnmon\app.go's own init() (v0.2.1 hang patch,
	// SESSION_LOG.md): measured live against this build, WorkingSet passed
	// 1 GB within a couple of minutes of 2s polling (bdevBurnNow's
	// live.BuildSnapshot/ApplySessionTotals, bdevSysmonHistory) before the
	// default GC pacer (GOGC 100, no soft limit) ever collected. A 400 MB
	// soft memory limit makes the runtime collect proactively as usage
	// approaches it, matching this workstream's own under-250-MB target,
	// rather than waiting for the heap to double from whatever the last
	// collection's live size happened to be.
	debug.SetMemoryLimit(400 << 20)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "export" {
		os.Exit(runExport(os.Args[2:]))
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "lamp" {
		os.Exit(runLamp(os.Args[2:]))
		return
	}

	dataDir := appDataDir()
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return
	}
	setupLog(dataDir)
	log.Printf("burnmon-dev %s starting", version)
	// setDir holds this app's own settings files (settingsDir in app.go);
	// dataDir keeps the shared stores, the config and the log.
	setDir := settingsDir()
	if setDir != dataDir {
		log.Println("settings folder:", setDir)
	}

	if alreadyRunning() {
		log.Println("another instance is already running; bringing it to the front")
		bringExistingToFront()
		return
	}

	sysPath, err := sysmon.DefaultPath()
	if err != nil {
		log.Println("could not resolve the sysmon store path:", err)
		fatalbox.Show(windowTitle, fatalbox.StorePathMessage(windowTitle, err))
		return
	}
	sys, err := sysmon.Open(sysPath)
	if err != nil {
		log.Println("could not open the sysmon store at", sysPath, ":", err)
		fatalbox.Show(windowTitle, fatalbox.StoreOpenMessage(windowTitle, sysPath, err))
		return
	}
	defer sys.Close()

	// The shared store: same file burnmon.exe reads and writes (design doc
	// section 1). Opening it here, with its own writer connection, is safe
	// whether or not burnmon.exe is running at the same time (WAL, 5s busy
	// timeout, idempotent upsert; see store.Open's own doc comment and the
	// design doc's ingest decision).
	storePath, err := store.DefaultPath()
	if err != nil {
		log.Println("could not resolve the burnmon store path:", err)
		fatalbox.Show(windowTitle, fatalbox.StorePathMessage(windowTitle, err))
		return
	}
	st, err := store.Open(storePath)
	if err != nil {
		log.Println("could not open the burnmon store at", storePath, ":", err)
		fatalbox.Show(windowTitle, fatalbox.StoreOpenMessage(windowTitle, storePath, err))
		return
	}
	defer st.Close()
	startupMark("store open and migrations done")

	cfg, cfgFile := loadConfig(dataDir)
	if cfgFile != "" {
		log.Println("using config overrides from", cfgFile)
	}

	devCfg := loadDevConfig(setDir)
	devCfg.MicrosoftTodoEnabled = todoEnabledForRun(devCfg.MicrosoftTodoEnabled, uicheckActive())

	a := &app{
		sys: sys, sampler: sysmon.NewSampler(), procSampler: sysmon.NewProcessSampler(),
		st: st, cfg: cfg, loadedCfg: cfgFile, initialCollectDone: make(chan struct{}), started: progStart,
	}
	a.cache.Store = st
	a.cfgBad = configFails(cfgFile)
	a.cloudCfgPath = cfgFile
	if a.cloudCfgPath == "" {
		a.cloudCfgPath = filepath.Join(dataDir, "burnmon.json")
	}
	// Before the first read of any tool.
	toolswitch.Apply(a.cloudCfgPath, st)
	a.followTools(st)
	// A uicheck run is a test window: it never starts the CLI.
	if !uicheckActive() {
		a.startCloudPull()
	}
	a.perf.startPerfLog()
	a.startSampling()
	a.startSnapshotWriter(st)
	a.startRetentionPrune(devCfg.RetentionDays)
	// Backgrounded (found by review, 2026-09-25): startSlowRefreshers' own
	// first pass per cache runs synchronously before that cache's own
	// ticker starts (app.go's own doc comment), which is exactly right for
	// ordering between the To Do status and task loops, but wrong called
	// straight from main() - it ran a full 182-day activityHeatmapRows scan
	// (3.34s against a cold cache, closedDayRows' own comment) plus a
	// vendor-strip build, a process-groups query and up to two Microsoft
	// Graph calls before the window even existed, silently reintroducing
	// the same "blocks window creation" problem section 11 moved the
	// native-root scan and startup backfill off of. bdevSnapshotNow below
	// tolerates empty caches fine (the loading screen covers the gap, the
	// same as any other startBackgroundIngest step), so there is nothing
	// here the window needs to wait for.
	go a.startSlowRefreshers(st, devCfg)

	// Section 11 steps 2-3: the native-root scan (measured this session at
	// ~13.7s of this app's own ~17.4s "watcher and pollers started" mark,
	// almost all of the gap before the pre-patch window even appeared) and
	// the startup backfill both move into startBackgroundIngest below,
	// launched only once the window and its loading screen already exist,
	// instead of blocking window creation itself. bdevSnapshotNow below only
	// ever needs a.st/a.cache/a.sys/a.slowMu's own caches, all already set
	// up by the time it is bound, so none of the bindings below need to
	// wait for this (startSlowRefreshers above is likewise backgrounded, for
	// the same reason).

	w, hooks, ok := openDevWindow(setDir)
	if !ok {
		return
	}
	startupMark("window created")

	snapPath, snapPathErr := snapshot.DefaultPath()
	if snapPathErr != nil {
		log.Println("snapshot path:", snapPathErr)
	}
	stopToasts := startToasts(snapPath, setDir, a.initialCollectDone, hooks)
	defer stopToasts()
	ctlSvc := newControlService(cfg, setDir, snapPath, storePath)
	// The lamp child follows lamp_enabled; a uicheck run is a test window and
	// never starts it.
	// A preview of the gear's Lamp tab that was never saved or discarded (the window
	// closed with it open) must not outlive the window.
	_ = previewLampKeys(setDir, map[string]any{})
	lampKid := newLampChildForApp()
	defer lampKid.Stop()
	if !uicheckActive() {
		// The child itself starts after SetHtml (startLampAsync below), never on
		// the window thread.
		// A lamp that still runs while the saved lamp_enabled is false is
		// stopped within one tick (a lamp that did not end from its menu).
		go func() {
			for range time.Tick(2 * time.Second) {
				lampKid.Tick()
			}
		}()
	}
	// Closing the window with a change held in the gear asks first: the guard swallows the close and asks the page.
	guard := &winbind.CloseGuard{Ask: func() { w.Dispatch(func() { w.Eval("window.bdevAskClose && window.bdevAskClose()") }) }}
	if !winbind.InstallCloseGuard(w, guard) {
		guard = nil
	}
	bindDev(devBindEnv{
		w: w, a: a, st: st, sys: sys,
		setDir: setDir, dataDir: dataDir, snapPath: snapPath,
		ctlSvc: ctlSvc, devCfg: devCfg, hooks: hooks, lampKid: lampKid, guard: guard,
	})

	// Dispatch heartbeat (alpha.7): why it exists is in winbind.StartHeartbeat.
	winbind.StartHeartbeat(w)

	startUICheckServer(w, func() string { return startPage(setDir, devCfg.StationTheme) })

	w.SetHtml(startPage(setDir, devCfg.StationTheme))
	go startBackgroundIngest(a, st, w)
	if !uicheckActive() {
		startLampAsync(setDir, lampKid)
	}
	w.Run()
}

// devBindEnv is what the bindings read from main(): the window, the app, the
// stores, the folders, the control service, the config and the window hooks.
type devBindEnv struct {
	w        winbind.Window
	a        *app
	st       *store.Store
	sys      *sysmon.Store
	setDir   string
	dataDir  string
	snapPath string
	ctlSvc   *controls.Service
	devCfg   devConfig
	hooks    windowHooks
	lampKid  *lampChild // the lamp process of the gear's Lamp group
	guard    *winbind.CloseGuard // nil when the window cannot be guarded
}

// bindDev registers every bdev binding on the window, in the order of
// devBindingNames (binding_names.go).
func bindDev(e devBindEnv) {
	w, a, st, sys := e.w, e.a, e.st, e.sys
	setDir, snapPath := e.setDir, e.snapPath
	ctlSvc, devCfg, hooks := e.ctlSvc, e.devCfg, e.hooks
	// True tells the page that the window did it; false makes it use the browser's.
	if err := w.Bind("bdevToggleFullscreen", func() bool {
		return hooks.toggleFullscreen()
	}); err != nil {
		log.Println("could not bind bdevToggleFullscreen:", err)
	}
	if err := w.Bind("bdevExitFullscreen", func() {
		hooks.exitFullscreen()
	}); err != nil {
		log.Println("could not bind bdevExitFullscreen:", err)
	}

	// bdevMarkFirstRender: page.html calls this once, as soon as its very
	// first shared render tick's bdevSnapshotNow call resolves (section 5;
	// the actual paint follows immediately after, in the same
	// requestAnimationFrame), so "first full render" is measured from the
	// page's own perspective rather than guessed at from the Go side.
	// bdevSetHeld: the gear tells the window a change is held; bdevCloseNow: Save or Discard ended, close.
	if err := w.Bind("bdevSetHeld", func(on bool) {
		if e.guard != nil {
			e.guard.SetHeld(on)
		}
	}); err != nil {
		log.Println("could not bind bdevSetHeld:", err)
	}
	if err := w.Bind("bdevCloseNow", func() {
		if e.guard != nil {
			e.guard.CloseNow()
		}
	}); err != nil {
		log.Println("could not bind bdevCloseNow:", err)
	}
	if err := w.Bind("bdevMarkFirstRender", func() {
		startupMark("first full render")
		e.a.markFirstRender()
	}); err != nil {
		log.Println("could not bind bdevMarkFirstRender:", err)
	}

	// bdevSetHidden (WS2 item 2, "pause when nobody looks"): page.html
	// calls this from its own document.visibilitychange listener, which
	// WebView2 and WKWebView already fire when this app's own window is
	// minimized (the same page-visibility signal a real browser tab gets,
	// tied here to the host window rather than a background tab). a.hidden
	// is read by startSampling's merged system/process-walk ticker (app.go,
	// WS2 alpha.3 item 3) to slow it to a fixed 10s while true; the page
	// itself stops calling
	// bdevSnapshotNow at all while hidden, so there is nothing here to do
	// on the "becoming visible again" edge - the page's own listener fires
	// one immediate tick then resumes its normal cadence, both client-side.
	if err := w.Bind("bdevSetHidden", func(hidden bool) {
		// One log line per change, so a long hidden=true can be matched to the
		// window state afterwards (B20p.2, R3).
		if a.hidden.Swap(hidden) != hidden {
			log.Printf("page hidden=%v, %.1f s after start", hidden, time.Since(a.started).Seconds())
		}
	}); err != nil {
		log.Println("could not bind bdevSetHidden:", err)
	}

	// bdevSetUITheme: the L key's choice (light or dark), remembered in
	// burnmon-dev-view.json (viewstate.go) and applied at the next start by
	// assemblePage. Anything but the two names is ignored.
	if err := w.Bind("bdevSetUITheme", func(theme string) {
		if err := saveUITheme(setDir, theme); err != nil {
			log.Println("bdevSetUITheme:", err)
		}
	}); err != nil {
		log.Println("could not bind bdevSetUITheme:", err)
	}

	// bdevSkin: the ZND skin state the page applies (CSS, light or dark, the gear line), read at
	// start and every 5 s. bdevSetSkinFollow: the gear's opt out, written to znd.json (skin.go).
	if err := w.Bind("bdevSkin", func() skinReply {
		return skinFor(setDir)
	}); err != nil {
		log.Println("could not bind bdevSkin:", err)
	}
	if err := w.Bind("bdevSetSkinFollow", func(follow bool) error {
		err := setSkinFollow(follow)
		if err != nil {
			log.Println("bdevSetSkinFollow:", err)
		}
		return err
	}); err != nil {
		log.Println("could not bind bdevSetSkinFollow:", err)
	}

	// bdevSetStationTheme: the "Station starts as" setting, saved to
	// burnmon-dev.json (station_theme.go) and used at the next start. It does
	// not touch devCfg or the Station that is open now.
	if err := w.Bind("bdevSetStationTheme", func(theme string) error {
		err := saveStationTheme(setDir, theme)
		if err != nil {
			log.Println("bdevSetStationTheme:", err)
		}
		return err
	}); err != nil {
		log.Println("could not bind bdevSetStationTheme:", err)
	}

	if err := w.Bind("bdevSetToast", func(on bool) error {
		err := saveDevConfigKey(setDir, "toast_enabled", on)
		if err != nil {
			log.Println("bdevSetToast:", err)
		}
		return err
	}); err != nil {
		log.Println("could not bind bdevSetToast:", err)
	}

	// bdevSetCloudPull saves the switch "Read Cowork (Cloud) sessions"
	// (cloud_pull in the shared burnmon.json). The supervisor of either app
	// sees it within 30 seconds.
	if err := w.Bind("bdevSetCloudPull", func(on bool) error {
		err := pricing.WriteConfigKey(a.cloudCfgPath, "cloud_pull", on)
		if err != nil {
			log.Println("bdevSetCloudPull:", err)
			return err
		}
		a.mu.Lock()
		a.cfg.CloudPull = on
		a.mu.Unlock()
		// The strip's marker follows the switch now, not at the next minute.
		go a.refreshVendorStrip(st)
		return nil
	}); err != nil {
		log.Println("could not bind bdevSetCloudPull:", err)
	}
	// bdevToolSwitch: the gear switches per tool.
	if err := w.Bind("bdevToolSwitch", func(agent string, on bool) ([]toolswitch.Row, error) {
		rows, err := a.toolSwitch(st, agent, on)
		if err != nil {
			log.Println("bdevToolSwitch:", err)
		}
		return rows, err
	}); err != nil {
		log.Println("could not bind bdevToolSwitch:", err)
	}
	// bdevClaudeLogin: the gear list of further Claude logins.
	if err := w.Bind("bdevClaudeLogin", func(op, dir string) ([]pricing.ClaudeLogin, error) {
		list, err := a.claudeLogins(op, dir)
		if err != nil {
			log.Println("bdevClaudeLogin:", err)
		}
		return list, err
	}); err != nil {
		log.Println("could not bind bdevClaudeLogin:", err)
	}
	// bdevSetLamp saves one of the twelve keys of the gear's Lamp group
	// (lamp_enabled, lamp_position, lamp_language, lamp_lines,
	// lamp_foreman_items, lamp_ticker_rows, lamp_size, lamp_theme,
	// lamp_motion, lamp_quiet, lamp_backdrop, and lamp_monitor, which only
	// takes the empty name) and starts or stops the lamp child to match.
	if err := w.Bind("bdevSetLamp", func(key string, value any) error {
		err := setLampKey(setDir, key, value, e.lampKid)
		if err != nil {
			log.Println("bdevSetLamp:", err)
		}
		return err
	}); err != nil {
		log.Println("could not bind bdevSetLamp:", err)
	}
	// bdevPreviewLamp shows the Lamp tab's unsaved keys on the lamp: it writes
	// lamp-preview.json only, never burnmon-dev.json, and starts or stops nothing.
	// An empty object puts the lamp back to the saved values.
	if err := w.Bind("bdevPreviewLamp", func(keys map[string]any) error {
		err := previewLampKeys(setDir, keys)
		if err != nil {
			log.Println("bdevPreviewLamp:", err)
		}
		return err
	}); err != nil {
		log.Println("could not bind bdevPreviewLamp:", err)
	}
	// bdevSections (B2): the part switches per mode, the overall scrollbar flag, and the
	// newest snapshot reading. bdevSetSections saves one change from the page
	// (Plain Mode, the scrollbar flag, or one part switch). Both read and write files only.
	if err := w.Bind("bdevSections", func() sectionsPayload {
		p := sectionsPayloadWith(setDir, snapPath, time.Now(), ctlSvc.Availability, a.snapStatus.View)
		p.CloudPull = pricing.ReadCloudPull(a.cloudCfgPath)
		p.CloudLine = cloudLine(time.Now(), p.CloudPull)
		p.ConfigNotes = a.configNotes(setDir)
		p.Lamp = lampGear(setDir)
		p.Waiting = waitingFor(a.cfgSnapshot().ForemanRoot, p.Reading, time.Now())
		return p
	}); err != nil {
		log.Println("could not bind bdevSections:", err)
	}
	// bdevSnapshotStamp (B8): the page asks every second whether the snapshot
	// file changed and only then calls bdevSections. It runs on the UI thread,
	// so it is one os.Stat and nothing else.
	if err := w.Bind("bdevSnapshotStamp", func() string {
		return snapshotStamp(snapPath)
	}); err != nil {
		log.Println("could not bind bdevSnapshotStamp:", err)
	}
	if err := w.Bind("bdevSetSections", func(c sectionsChange) error {
		err := applySectionsChange(setDir, c)
		if err != nil {
			log.Println("bdevSetSections:", err)
		}
		return err
	}); err != nil {
		log.Println("could not bind bdevSetSections:", err)
	}
	// bdevControlPreview and bdevControlRun (R10): the page sends a control name
	// plus a target id, then only the preview token. Everything else (argv,
	// checks, audit) stays in internal/controls. The page input is untrusted.
	// Both return at once: a decision or a Stop can take seconds, and a binding
	// runs on the window thread. The page's wrappers keep the promise shape.
	if err := w.Bind("bdevControlPreviewStart", func(key string, req controls.PreviewRequest) {
		bdevControlStart(w.Dispatch, w.Eval, key, func() (any, error) { return bdevControlPreview(ctlSvc, req) })
	}); err != nil {
		log.Println("could not bind bdevControlPreviewStart:", err)
	}
	if err := w.Bind("bdevControlRunStart", func(key, token string) {
		bdevControlStart(w.Dispatch, w.Eval, key, func() (any, error) { return bdevControlRun(ctlSvc, token) })
	}); err != nil {
		log.Println("could not bind bdevControlRunStart:", err)
	}
	// bdevOpenItemFile (R9): opens a spec or result file only when the current
	// snapshot lists that exact path (item_files.go). The page input is untrusted.
	if err := w.Bind("bdevOpenItemFile", func(path string) error {
		a.mu.Lock()
		root := a.cfg.ForemanRoot
		a.mu.Unlock()
		return bdevOpenItemFile(snapPath, path, root)
	}); err != nil {
		log.Println("could not bind bdevOpenItemFile:", err)
	}
	// bdevAgentMap (R7): the full agent map as boxes and lines, live from the
	// snapshot file or for the last N hours from the store. The small overview
	// rides in bdevSections. Read-only, no port.
	// go-webview2 runs a binding on the UI thread, and the history build
	// takes seconds (more on a busy machine), so the window froze for all of
	// it. bdevAgentMapStart returns at once and builds on a goroutine; the
	// page's bdevAgentMap wraps it in a promise keyed by call (page.html).
	if err := w.Bind("bdevAgentMapStart", func(key string, req agentMapRequest) {
		a.mu.Lock()
		root := a.cfg.ForemanRoot
		a.mu.Unlock()
		go func() {
			p, err := agentMapFor(agentMapEnv{DataDir: setDir, SnapPath: snapPath, St: st, ForemanRoot: root, Writer: a.snapStatus.View, Logins: a.cfgSnapshot().ClaudeConfigDirs}, req, time.Now())
			if err != nil {
				log.Println("bdevAgentMap:", err)
			}
			js, err := agentMapResolveJS(key, p, err)
			if err != nil {
				log.Println("bdevAgentMap: encode result:", err)
				return
			}
			w.Dispatch(func() { w.Eval(js) })
		}()
	}); err != nil {
		log.Println("could not bind bdevAgentMapStart:", err)
	}

	// sysmonNowPayload adds the header pressure chip's score (internal/sysmon
	// .PressureScore, phase 3) and the CPU box's static base clock (UI review
	// patch section 6) alongside the raw sample: Sample is embedded
	// anonymously so every one of its fields still flattens into the same
	// JSON object the page already reads, plus these two extra keys.
	type sysmonNowPayload struct {
		sysmon.Sample
		PressureScore int     `json:"pressure_score"`
		BaseClockGHz  float64 `json:"base_clock_ghz"`
		// NotOn names the platform that has no source for the pressure score
		// and wifi box; empty on Windows, so the payload is unchanged there.
		NotOn string `json:"not_on,omitempty"`
	}

	// snapshotPayload is bdevSnapshotNow's own return shape (no-scroll patch
	// section 5): one call, once per render tick, carries everything every
	// panel needs, so the page renders all of them inside a single
	// requestAnimationFrame instead of each panel resolving its own
	// independent poll. Now is the tick's own shared instant, computed once
	// here and reused for every time-axis field below (Burn, SysmonHistory),
	// so the burn chart and system history both shift left together rather
	// than each reading a slightly different time.Now(). SysmonHistory and
	// ProcessGroupsHistory (the harness heatmap's own source too) are read
	// from app.go's own in-memory sysHistBuf/groupsHistBuf, a true 1s
	// resolution (WS2 alpha.3 item 3); VendorStrip/ActivityHeatmap/Todo/
	// TodoTasks are still read from app's own slower background-refresh
	// caches (startSlowRefreshers, app.go), so those can lag by up to their
	// own refresh cadence - page.html still anchors their right edge to
	// this same Now (passed through the snapshot) so they visibly shift on
	// the same beat even between refreshes, rather than each reading a
	// slightly different time.Now().
	type snapshotPayload struct {
		Now                  int64                       `json:"now"`
		RefreshMs            int                         `json:"refresh_ms"`
		// HistGapMs (v0.4.0-alpha.5) is app.go's own histGapThreshold in
		// milliseconds - the System chart/sparkline gap-break threshold,
		// derived from hiddenSampleInterval so page.html never hard-codes a
		// second number that has to be kept in sync by hand.
		HistGapMs int64 `json:"hist_gap_ms"`
		Sysmon               sysmonNowPayload            `json:"sysmon"`
		SysmonHistory        []sysmon.Sample             `json:"sysmon_history"`
		ProcessGroupsNow     []sysmon.ProcessGroupSample `json:"process_groups_now"`
		ProcessGroupsHistory []sysmon.ProcessGroupSample `json:"process_groups_history"`

		// SysmonHistoryDelta/ProcessGroupsDelta (alpha.7 item 1): true when
		// the matching history field holds only samples after the page's own
		// cursor, to append to its ring; false means replace the ring.
		// uicheck's fake snapshots omit both, so they stay full replaces.
		SysmonHistoryDelta bool `json:"sysmon_history_delta"`
		ProcessGroupsDelta bool `json:"process_groups_history_delta"`

		Burn                 live.Snapshot               `json:"burn"`
		VendorStrip          vendorstrip.Payload         `json:"vendor_strip"`
		ActivityHeatmap      heatmapPayload              `json:"activity_heatmap"`
		Todo                 todoStatusPayload           `json:"todo"`
		TodoTasks            todoTasksPayload            `json:"todo_tasks"`
		// Faults: panel name to the words of its failed build (rule 20);
		// page only, not part of snapshot.json.
		Faults map[string]string `json:"faults,omitempty"`
		// HeadlineToday (2026-09-26 phase 5 fix) is vendorStrip.Total.Today
		// plus tokens ingested since that cache's own GeneratedAt, from the
		// events this same tick already fetched below for Burn - see
		// headline.go's headlineTodayTokens, wrapped by
		// a.headlineTodayMonotonic so a stalled vendor_strip refresh can
		// never make this dip. The header no longer waits on vendorStrip's
		// own 60s refresh to move.
		HeadlineToday int64 `json:"headline_today"`
		// Lanes and Titles are for the new look only and never leave the page.
		Lanes  map[string][]int64 `json:"lanes"`
		Titles map[string]string  `json:"titles,omitempty"`
	}
	var titles titleCache
	var startFolders live.StartFolders // a session keeps the project it started in
	if err := w.Bind("bdevSnapshotNow", func(cursor snapshotCursor) (snapshotPayload, error) {
		now := time.Now()

		a.mu.Lock()
		cfg := a.cfg
		latest := a.latest
		latestGroups := a.latestGroups
		a.mu.Unlock()

		a.slowMu.Lock()
		vendorStrip := a.vendorStripCache
		heatmapRows := a.heatmapRowsCache
		todoStatus := a.todoStatusCache
		todoTasks := a.todoTasksCache
		a.slowMu.Unlock()

		// sysHistory/groupsHistory: WS2 alpha.3 item 3's own fix (found by
		// review, 2026-09-27) - these used to come from burnmon-dev.db
		// (sys.RecentSamples/RecentProcessGroups), which only gains a new
		// row every persistInterval (10s), so the main chart and the
		// process-groups sparklines/harness heatmap still moved on a 10s
		// beat even after the live sample itself moved to 1s. Now read
		// straight from app.go's own in-memory sysHistBuf/groupsHistBuf
		// (appended every systemSampleInterval tick, alongside a.latest/
		// a.latestGroups), a true 1s resolution; sysHistBuf is trimmed
		// further down to live.ChartWindow here (groupsHistBuf's own
		// window already matches what the sparklines/heatmap want, see
		// sysHistWindow's doc comment).
		// alpha.7 item 1: only what the page does not hold yet
		// (history_delta.go), so the payload stays constant instead of
		// growing with the buffers.
		a.sysHistMu.Lock()
		sysHistory, sysFull := sysHistSince(a.sysHistBuf, cursor.SysSince, now.Add(-live.ChartWindow))
		groupsHistory, groupsFull := groupsHistSince(a.groupsHistBuf, cursor.GroupsSince)
		a.sysHistMu.Unlock()

		tEvents := time.Now()
		events, err := st.EventsSince(now.Add(-live.ChartWindow))
		if err != nil {
			return snapshotPayload{}, err
		}
		tBurn := time.Now()
		burn := live.BuildSnapshot(events, &cfg, now)
		tTotals := time.Now()
		if err := live.ApplySessionTotals(burn.Sessions, st, &cfg); err != nil {
			log.Println("bdevSnapshotNow: session totals:", err)
		}
		// Only while the Station is open (the page sets cursor.Stages), so a
		// closed Station adds no store read to the tick.
		if cursor.Stages || cursor.Glass {
			if err := live.ApplyStages(burn.Sessions, st, now); err != nil {
				log.Println("bdevSnapshotNow: stages:", err)
			}
		}
		if err := startFolders.Apply(st, &burn, nil, events); err != nil {
			log.Println("bdevSnapshotNow: starting folders:", err)
		}
		tDone := time.Now()

		payload := snapshotPayload{
			Now:       now.UnixMilli(),
			RefreshMs: devCfg.RefreshMs,
			HistGapMs: histGapThreshold.Milliseconds(),
			Sysmon: sysmonNowPayload{
				Sample: latest, PressureScore: sysmon.PressureScore(latest),
				BaseClockGHz: sysmon.BaseClockGHz(), NotOn: platformNotOn,
			},
			SysmonHistory:        sysHistory,
			SysmonHistoryDelta:   !sysFull,
			ProcessGroupsNow:     latestGroups,
			ProcessGroupsHistory: groupsHistory,
			ProcessGroupsDelta:   !groupsFull,
			Burn:                 burn,
			VendorStrip:          vendorStrip,
			ActivityHeatmap:      heatmapPayload{Rows: heatmapRows},
			Todo:                 todoStatus,
			TodoTasks:            todoTasks,
			Faults:               a.slowFaults(),
			HeadlineToday:       a.headlineTodayMonotonic(vendorStrip.Total, vendorStrip.GeneratedAt, events, now),
		}
		if cursor.Glass {
			payload.Lanes = laneSums(burn.Chart, burn.WindowStart, parentsOf(events))
			payload.Titles = titles.get(st, cursor.TitlesFor)
		}
		if a.perf.record(time.Since(now), tBurn.Sub(tEvents), tTotals.Sub(tBurn), tDone.Sub(tTotals), len(sysHistory), len(groupsHistory)) {
			a.perf.setSize(payload)
		}
		return payload, nil
	}); err != nil {
		log.Println("could not bind bdevSnapshotNow:", err)
	}

	// bdevPerfReport (WS2 alpha.7 measurement): page.html's own once-a-minute
	// round-trip and dropped-paint summary, written to the app log.
	if err := w.Bind("bdevPerfReport", func(r pagePerfReport) {
		logPagePerf(r)
	}); err != nil {
		log.Println("could not bind bdevPerfReport:", err)
	}

	// bdevTurnDetail: the turn ticker's click-through popup (UI review patch
	// section 5, "the equivalent of burnmon.exe's turn drawer"), same
	// live.BuildTurnDetail cmd\burnmon\main.go's own bmTurn binding calls,
	// off the UI thread for the same reason bmTurn's own N1 fix gives (a
	// full-session EventsForSession re-read must not block the window from
	// responding to the drawer's own Close/Esc while it runs). turnDetailPayload
	// wraps the result with an Error string (found by review, 2026-09-25: the
	// original version silently sent back a zero-value TurnDetail on error,
	// which the popup then rendered as "Turn 0" / an invalid date instead of
	// surfacing the failure) rather than TurnDetail bare.
	type turnDetailPayload struct {
		live.TurnDetail
		Error string `json:"error,omitempty"`
	}
	if err := w.Bind("bdevTurnDetail", func(sessionID string, turn int) {
		go func() {
			a.mu.Lock()
			cfg := a.cfg
			a.mu.Unlock()
			detail, err := live.BuildTurnDetail(st, &cfg, sessionID, turn)
			payload := turnDetailPayload{TurnDetail: detail}
			if err != nil {
				log.Println("bdevTurnDetail:", sessionID, turn, ":", err)
				payload.Error = err.Error()
			}
			key := fmt.Sprintf("%s:%d", sessionID, turn)
			js, err := bdevAsyncResolveJSWithKey("__bdevTurnDetailResolve", key, payload)
			if err != nil {
				log.Println("bdevTurnDetail: encode result:", err)
				return
			}
			w.Dispatch(func() { w.Eval(js) })
		}()
	}); err != nil {
		log.Println("could not bind bdevTurnDetail:", err)
	}

	// bdevVendorStrip/bdevActivityHeatmap are gone: no-scroll patch section 5
	// moves both onto startSlowRefreshers' own background cadence (app.go),
	// read from a.vendorStripCache/a.heatmapRowsCache by bdevSnapshotNow
	// above instead of recomputed per call. activityHeatmapRows (app.go) is
	// this binding's own former body, moved verbatim.

	// bdevCacheBreakdown: phase 2b's click-to-expand cache-hit breakdown,
	// scoped to vendor-strip (harness) rows, design doc section 9. Today's
	// events for that vendor through the same history.Build, returning its
	// Totals (Fresh/CacheW/CacheR/Out) directly rather than a new struct.
	// "Today" is local (WS2 item 5), matching vendorstrip.Total.Today's own
	// boundary: this is that same row's click-through detail, so it must
	// agree with it on which events count as "today", not disagree for
	// part of every day the way a UTC boundary here would have.
	if err := w.Bind("bdevCacheBreakdown", func(vendor string) (history.Totals, error) {
		a.mu.Lock()
		cfg := a.cfg
		a.mu.Unlock()
		now := time.Now().In(time.Local)
		dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		events, err := st.EventsSince(dayStart)
		if err != nil {
			return history.Totals{}, err
		}
		today := now.Format("2006-01-02")
		payload := history.Build(events, &cfg, history.Filter{Period: "day", From: today, To: today, Vendor: vendor})
		return payload.Totals, nil
	}); err != nil {
		log.Println("could not bind bdevCacheBreakdown:", err)
	}

	// bdevAdvisorNow (phase 4's "TODAY'S READ" panel) is gone: UI review
	// patch section 8 deletes the panel outright. The advisor rules
	// themselves (internal/advisor) stay, since buildExportBundle
	// (export_run.go) calls advisor.Analyze directly for summary.md,
	// independent of this binding.

	// bdevExport is the header EXPORT button (design doc "Export (AI-ready
	// bundle)"): the last 24 hours, not redacted (the CLI's --redact flag
	// covers the redacted case), written to setDir\exports\. Shares
	// buildExportBundle (export_run.go) with the `export` CLI subcommand
	// so the two paths can never disagree on what an export contains.
	type exportResultPayload struct {
		OK            bool   `json:"ok"`
		Error         string `json:"error,omitempty"`
		Dir           string `json:"dir,omitempty"`
		SummaryBytes  int    `json:"summary_bytes,omitempty"`
		DataJSONBytes int    `json:"data_json_bytes,omitempty"`
		DailyCSVBytes int    `json:"daily_csv_bytes,omitempty"`
	}
	if err := w.Bind("bdevExport", func() {
		go func() {
			a.mu.Lock()
			cfg := a.cfg
			a.mu.Unlock()
			until := time.Now()
			since := until.Add(-24 * time.Hour)

			var payload exportResultPayload
			b, err := buildExportBundle(st, sys, &cfg, since, until)
			if err == nil {
				err = bundleRules(&cfg, b)
			}
			if err != nil {
				payload = exportResultPayload{OK: false, Error: err.Error()}
			} else {
				outDir := filepath.Join(setDir, "exports")
				res, werr := devexport.Write(outDir, b)
				if werr != nil {
					payload = exportResultPayload{OK: false, Error: werr.Error()}
				} else {
					payload = exportResultPayload{
						OK: true, Dir: res.Dir,
						SummaryBytes: res.SummaryBytes, DataJSONBytes: res.DataJSONBytes, DailyCSVBytes: res.DailyCSVBytes,
					}
				}
			}
			js, jerr := bdevAsyncResolveJS("__bdevExportResolve", payload)
			if jerr != nil {
				log.Println("bdevExport: encode result:", jerr)
				return
			}
			w.Dispatch(func() { w.Eval(js) })
		}()
	}); err != nil {
		log.Println("could not bind bdevExport:", err)
	}

	// bdevDeleteHistory, bdevExportHistory and bdevHistoryInfo (B1): the gear
	// dialog's History block. Delete is quick and returns its counts (a
	// Promise); export reads the whole store, so it returns at once and
	// resolves through bdevAsyncResolveJS. The rules (confirm, absolute folder)
	// live in a.deleteHistory and a.exportHistory, not in the page.
	if err := w.Bind("bdevDeleteHistory", func(req historyadmin.DeleteRequest) (historyadmin.DeleteResult, error) {
		return a.deleteHistory(st, req)
	}); err != nil {
		log.Println("could not bind bdevDeleteHistory:", err)
	}
	if err := w.Bind("bdevExportHistory", func(req historyadmin.ExportRequest) {
		go func() {
			js, err := bdevAsyncResolveJS("__bdevExportHistoryResolve", a.historyExportOutcome(st, req))
			if err != nil {
				log.Println("bdevExportHistory: encode result:", err)
				return
			}
			w.Dispatch(func() { w.Eval(js) })
		}()
	}); err != nil {
		log.Println("could not bind bdevExportHistory:", err)
	}
	// bdevBurnReport (OF15): the 14 day Burn Report zip. Reads the store, so
	// it returns at once and resolves through bdevAsyncResolveJS.
	if err := w.Bind("bdevBurnReport", func(req burnReportRequest) {
		go func() {
			cfg := a.cfgSnapshot()
			out := writeBurnReport(st, sys, &cfg, req, time.Now(), loadOrCreateRedactSalt(appDataDir()))
			js, err := bdevAsyncResolveJS("__bdevBurnReportResolve", out)
			if err != nil {
				log.Println("bdevBurnReport: encode result:", err)
				return
			}
			w.Dispatch(func() { w.Eval(js) })
		}()
	}); err != nil {
		log.Println("could not bind bdevBurnReport:", err)
	}
	if err := w.Bind("bdevHistoryInfo", func() historyInfoPayload {
		return a.historyInfo()
	}); err != nil {
		log.Println("could not bind bdevHistoryInfo:", err)
	}

	// Microsoft To Do panel (section 9), off unless burnmon-dev.json sets
	// microsoft_todo_enabled. Read-only, own token cache under
	// %LOCALAPPDATA%\burnmon\ (internal/todo's own doc comment), never
	// touched by the export bundle or any log line - task titles are
	// personal data the design doc's "never in exports, logs or
	// screenshots" line covers by this package simply never being imported
	// from that path, not by a redaction rule. bdevTodoStatus is gone: its
	// periodic poll moves onto startSlowRefreshers' own 30s cadence
	// (app.go), read from a.todoStatusCache by bdevSnapshotNow above.

	// bdevTodoLogin: StartLogin is one fast HTTP call, so this returns
	// synchronously with the code/URL to show; the browser opens
	// immediately, and FinishLogin's own slow polling loop (the
	// interactive "type this code in your browser" wait) runs in a
	// goroutine, resolving through bdevAsyncResolveJS once the user
	// actually approves it (or it times out), the same pattern every other
	// slow bdev* binding in this file already uses. On success this also
	// updates a.todoStatusCache and fetches tasks immediately, so the very
	// next render tick already shows signed-in with real tasks rather than
	// waiting on startSlowRefreshers' own 30s status loop to notice.
	if err := w.Bind("bdevTodoLogin", func() (todoLoginStartPayload, error) {
		if !devCfg.MicrosoftTodoEnabled {
			return todoLoginStartPayload{}, fmt.Errorf("Microsoft To Do is not enabled")
		}
		info, err := todo.StartLogin()
		if err != nil {
			return todoLoginStartPayload{}, err
		}
		openBrowser(info.VerificationURI)
		go func() {
			loginErr := todo.FinishLogin(info)
			payload := todoLoginDonePayload{OK: loginErr == nil}
			if loginErr != nil {
				payload.Error = loginErr.Error()
			} else {
				a.slowMu.Lock()
				a.todoStatusCache = todoStatusPayload{Enabled: true, SignedIn: true}
				a.todoStatusGen++
				a.slowMu.Unlock()
				a.refreshTodoTasks()
			}
			js, jerr := bdevAsyncResolveJS("__bdevTodoLoginResolve", payload)
			if jerr != nil {
				log.Println("bdevTodoLogin: encode result:", jerr)
				return
			}
			w.Dispatch(func() { w.Eval(js) })
		}()
		return todoLoginStartPayload{UserCode: info.UserCode, VerificationURI: info.VerificationURI, Message: info.Message}, nil
	}); err != nil {
		log.Println("could not bind bdevTodoLogin:", err)
	}

	// bdevTodoTasks is gone: the page no longer calls it directly. On a
	// successful sign-in, bdevTodoLogin above already calls
	// a.refreshTodoTasks() itself, and every other refresh comes from
	// startSlowRefreshers' own 300s background loop (app.go); either way,
	// the page just paints whatever bdevSnapshotNow's own todo_tasks field
	// carries on its next tick.

	bindGlass(e)
}

// startBackgroundIngest is section 11 steps 2-3: everything that used to run
// synchronously before the window was created (the native-root scan, the
// live watcher, the adapter pollers, the startup backfill) now runs here
// instead, after the window and its own loading screen already exist, so
// "time to window" no longer includes any of it. Progress reaches the page
// through the same w.Eval mechanism bdevAsyncResolveJS already uses
// elsewhere in this file, not a bound function: the loading screen has
// nothing to call, only something to listen for.
func startBackgroundIngest(a *app, st *store.Store, w winbind.Window) {
	// "Opening store" already finished, synchronously, before the window
	// was created (it is fast: 24ms measured this session); shown here
	// anyway so the loading screen's own step list reads as one coherent
	// narrative from 0%, not starting partway through.
	pushLoadingStep(w, "Opening store", 5)
	pushLoadingStep(w, "Sampling system", 15)

	// The Hermes/Copilot pollers (app.go) never touch the native Claude/
	// Codex roots below; starting them first means those vendors show up
	// as soon as this goroutine runs, rather than being delayed behind the
	// ~13s native-root scan for no reason (found by review, 2026-09-25).
	startHermesPoll(a, st)
	startCopilotCLIPoll(a, st)
	startCopilotVSCPoll(a, st)

	pushLoadingStep(w, "Starting watchers", 30)
	nativeClaudeRoots, nativeCodexRoots := a.nativeRoots()
	a.cache.SeedNativeRoots(nativeClaudeRoots, nativeCodexRoots)
	a.startLiveWatch(nativeClaudeRoots, nativeCodexRoots)
	startupMark("watcher and pollers started")

	pushLoadingStep(w, "Reading sessions", 45)
	// Throttled to at most 4 pushes/second: dataset.Cache.Collect calls
	// this once per file, including skipped ones, so an unthrottled push
	// (two w.Dispatch/w.Eval round trips each) could reach thousands of
	// calls against a large trail, competing with the UI thread's own
	// message queue for no visible benefit once the loading screen only
	// updates a few times a second anyway (found by review, 2026-09-25).
	var lastProgressPush time.Time
	a.startInitialCollect(func(done, total int) {
		now := time.Now()
		last := done == total
		if !last && now.Sub(lastProgressPush) < 250*time.Millisecond {
			return
		}
		lastProgressPush = now
		pct := 45
		if total > 0 {
			pct = 45 + int(50*float64(done)/float64(total))
		}
		pushHeaderStatus(w, fmt.Sprintf("backfilling: %d of %d files", done, total))
		pushLoadingStep(w, fmt.Sprintf("Reading sessions: %d of %d files", done, total), pct)
	})
	a.awaitFirstRead(st)
	startupMark("initial collect and backfill done")
	pushLoadingStep(w, "Ready", 100)
	pushHeaderStatus(w, "")
}

// pushLoadingStep and pushHeaderStatus both just run JS in the page, the
// same w.Dispatch/w.Eval pattern every async bdev* binding in this file
// already uses to deliver a result computed off the UI thread; neither is a
// bound function since the page never calls either of these itself.
func pushLoadingStep(w winbind.Window, text string, pct int) {
	textJSON, err := json.Marshal(text)
	if err != nil {
		return
	}
	js := fmt.Sprintf("window.__bdevLoadingStep && window.__bdevLoadingStep(%s, %d)", textJSON, pct)
	w.Dispatch(func() { w.Eval(js) })
}

func pushHeaderStatus(w winbind.Window, text string) {
	textJSON, err := json.Marshal(text)
	if err != nil {
		return
	}
	js := fmt.Sprintf("window.__bdevHeaderStatus && window.__bdevHeaderStatus(%s)", textJSON)
	w.Dispatch(func() { w.Eval(js) })
}

// openBrowser opens url in the default browser (cmd\burnmon-cli\main.go's
// own Windows branch, ported here; startBrowser has a Windows and a macOS
// variant). Only ever called with Microsoft's own
// device-code verification_uri (internal/todo.StartLogin), never anything
// page- or user-supplied, but still checked for an https scheme before
// shelling out (found by review, 2026-09-25: cheap, and rules out this
// call site ever being repurposed later with a less trusted URL).
// startBrowser (openurl_windows.go) does the platform launch.
func openBrowser(rawURL string) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" {
		log.Println("openBrowser: refusing a non-https URL:", rawURL)
		return
	}
	if err := startBrowser(rawURL); err != nil {
		log.Println("openBrowser: could not start:", err)
	}
}

// bdevAsyncResolveJS mirrors cmd\burnmon\main.go's own asyncResolveJS: a
// binding that returns immediately and finishes its real work in a
// goroutine hands the result to a page-side resolver this way instead of
// through go-webview2's own per-call Promise, which only resolves with
// whatever the bound function returns synchronously. encoding/json's
// default HTML escaping rules out a literal "</script>" in the marshalled
// JSON. No reqID here (unlike bmHistory): bdevActivityHeatmap is a fixed
// periodic poll with no filter to correlate against, so the latest
// resolved call simply overwrites whatever the page is showing.
func bdevAsyncResolveJS(resolverName string, data any) (string, error) {
	return winbind.AsyncResolveJS(resolverName, data)
}

// agentMapReply is one bdevAgentMapStart answer: the payload, or the error
// text when the build failed (the page rejects the promise on it).
type agentMapReply struct {
	agentMapPayload
	Error string `json:"error,omitempty"`
}

// agentMapResolveJS is the script that hands one map answer to the page.
func agentMapResolveJS(key string, p agentMapPayload, buildErr error) (string, error) {
	r := agentMapReply{agentMapPayload: p}
	if buildErr != nil {
		r.Error = buildErr.Error()
	}
	return bdevAsyncResolveJSWithKey("__bdevAgentMapResolve", key, r)
}

// bdevAsyncResolveJSWithKey mirrors cmd\burnmon\main.go's own asyncResolveJS:
// a keyed variant of bdevAsyncResolveJS for a binding more than one call to
// which can be in flight at once (bdevTurnDetail: a fast second ticker
// click before the first resolves), so the resolver can tell which call a
// result belongs to.
func bdevAsyncResolveJSWithKey(resolverName, key string, data any) (string, error) {
	return winbind.AsyncResolveJS(resolverName, key, data)
}
