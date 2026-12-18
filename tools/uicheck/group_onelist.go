package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// panes/one-list, rowh, three-rows and fixed (U.4 of lane A, spec
// 2026-12-01_settings_and_panes_spec.md D-S1, D-P6, D-P8, D-P9) and gear/g14
// (D-P7). The page is frozen with the example snapshot plus a sessions_list of
// invented rows; nothing reads a real session.

// onelistInstallPct is the install layout of Standard (sections.DefaultSectionsPct
// and DefaultPanesPct): uicheck is its own module and cannot import internal\.
const onelistInstallPct = `{"sections_pct":{"standard":{"status":20,"sessions_30min":40,"processes_30min":40,"todo":10},"plain":{"status":20,"sessions_30min":40,"processes_30min":40,"todo":10}},
"panes_pct":{"standard":{"status_row1":100,"burn_30min":30,"sessions_list":30,"vendor_strip":15,"activity_heatmap":10,"turn_ticker":15,"system":50,"process_groups":50,"processes":20},
"plain":{"status_row1":100,"burn_30min":35,"sessions_list":40,"vendor_strip":25,"activity_heatmap":20,"turn_ticker":20,"system":100,"process_groups":50,"processes":20}}}`

// onelistInstallOff are the parts that are off at install in Standard.
var onelistInstallOff = map[string]bool{"outcomes": true, "burn": true, "git": true, "processes": true, "todo": true}

// withSessionsList returns snap with a sessions_list of n invented rows and the
// agent count, the way the snapshot writer writes them.
func withSessionsList(snap []byte, n int) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(snap, &m); err != nil {
		return nil, err
	}
	now := time.Now()
	states := []string{"running", "running", "idle", "idle", "ended", "ended"}
	var rows []map[string]any
	open := 0
	for i := 0; i < n; i++ {
		st := states[i%len(states)]
		if st != "ended" {
			open++
		}
		rows = append(rows, map[string]any{
			"vendor": "anthropic", "session_id": fmt.Sprintf("example-list-%d", i), "agent": "claude-code",
			"project": fmt.Sprintf("example-project-%d", i), "model": "claude-example", "kind": []string{"interactive", "unattended"}[i%2],
			"state": st, "last_turn": now.Add(-time.Duration(i+1) * 3 * time.Minute).UTC().Format(time.RFC3339),
			"agent_state": map[string]string{"running": "working", "idle": "your_turn", "ended": "ended"}[st], "open": st != "ended",
			"turns": i + 2, "tokens": 12000 * (i + 1), "cost_usd": 0.5 * float64(i+1), "no_price": i == 3, "subagents": i % 3,
		})
	}
	m["sessions_list"] = rows
	openRows := []map[string]any{}
	counts := map[string]int{"open": open, "ended_30min": n - open}
	for _, r := range rows {
		if r["open"] == true {
			openRows = append(openRows, r)
			counts[r["agent_state"].(string)]++
		}
	}
	m["open_sessions"] = openRows
	m["agent_counts"] = map[string]int{"open": open, "working": counts["working"], "your_turn": counts["your_turn"], "blocked": 0,
		"ended_30min": n - open, "subagents": 0, "estimated": 0}
	return json.Marshal(m)
}

// errOnelistScreenTooSmall is returned when the screen cannot hold the window
// the case needs. A case that gets it prints SKIPPED and is not a pass or a
// fail, as d48 and d51 do (B20.6).
var errOnelistScreenTooSmall = errors.New("this screen is too small for the window")

// onelistSkipped reports whether err is the too-small-screen error, and prints
// the SKIPPED line for the case if so.
func onelistSkipped(name string, err error) bool {
	if !errors.Is(err, errOnelistScreenTooSmall) {
		return false
	}
	fmt.Printf("uicheck: %s: SKIPPED, this screen is too small (%v)\n", name, err)
	return true
}

// onelistPage freezes the page at 1600x900 with the install layout and the
// install part list (Standard), n list rows.
func onelistPage(hwnd uintptr, n int, w, h int32) error {
	if err := ensureWindowSizeWH(hwnd, w, h); err != nil {
		return err
	}
	if windowCapped {
		return fmt.Errorf("%w: %dx%d", errOnelistScreenTooSmall, w, h)
	}
	time.Sleep(500 * time.Millisecond)
	snap, err := d34Snapshot(false)
	if err != nil {
		return err
	}
	if snap, err = withSessionsList(snap, n); err != nil {
		return err
	}
	var extra map[string]any
	if err := json.Unmarshal([]byte(onelistInstallPct), &extra); err != nil {
		return err
	}
	payload, err := d41Payload(d29Opts{Status: "ok", Snap: snap, StandardOff: onelistInstallOff}, extra)
	if err != nil {
		return err
	}
	_, err = d34Apply(payload, snap)
	return err
}

type onelistRead struct {
	ListShown   bool               `json:"listShown"`
	Rows        int                `json:"rows"`
	Gone        []string           `json:"gone"`
	OrderOK     bool               `json:"orderOK"`
	Heights     []float64          `json:"heights"`
	ItemHeights []float64          `json:"itemHeights"`
	ListRect    []float64          `json:"listRect"`
	WaitRows    int                `json:"waitRows"`
	WaitVisible int                `json:"waitVisible"`
	ListVisible int                `json:"listVisible"`
	PaneH       map[string]float64 `json:"paneH"`
	ListGap     float64            `json:"listGap"`
	StatusH     float64            `json:"statusH"`
	HeadH       float64            `json:"headH"`
}

const onelistReadJS = `(function(){
  var q = function(s){ return document.querySelector(s); }, qa = function(s){ return Array.prototype.slice.call(document.querySelectorAll(s)); };
  var vis = function(e){ if(!e) return false; var c = getComputedStyle(e); return c.display !== 'none' && c.visibility !== 'hidden' && e.getClientRects().length > 0; };
  var list = q('#sessionsList'), gone = [];
  ['#sessionCards', '#secPanels > [data-sec="sessions"]', '#secPanels > [data-sec="recent_unattended"]'].forEach(function(s){ if(q(s)) gone.push(s); });
  var rows = qa('#sessionsList tbody tr.sesrow');
  var lr = list ? list.getBoundingClientRect() : { top: 0, bottom: 0, left: 0, right: 0 };
  var lg = q('#burnLegend'), vs = q('#vendorStripPanel');
  var below = list && lg && vs && lg.getBoundingClientRect().bottom <= lr.top + 1 && lr.bottom <= vs.getBoundingClientRect().top + 1;
  var visRows = rows.filter(function(r){ return vis(r) && r.getBoundingClientRect().bottom <= lr.bottom + 1; });
  var waits = qa('#secPanels [data-sec="waits"] .secitem'), wp = q('#secPanels [data-sec="waits"]');
  var wb = wp ? wp.getBoundingClientRect().bottom : 0;
  var fit = window.__bdevFit || {}, panes = fit.panes || {}, paneH = {};
  Object.keys(panes).forEach(function(k){ paneH[k] = panes[k].px; });
  var hd = q('#sessionsList thead th');
  var lastVis = visRows.length ? visRows[visRows.length - 1].getBoundingClientRect().bottom : lr.top;
  var row1 = q('#secRow1');
  return {
    listShown: !!list && vis(list), rows: rows.length, gone: gone, orderOK: !!below,
    heights: rows.concat(qa('#vendorStrip tr')).filter(vis).map(function(r){ return r.getBoundingClientRect().height; }),
    itemHeights: waits.filter(vis).map(function(r){ return r.getBoundingClientRect().height; }),
    listRect: [lr.top, lr.bottom, lr.left, lr.right],
    waitRows: waits.length, waitVisible: waits.filter(function(r){ return vis(r) && r.getBoundingClientRect().bottom <= wb + 1; }).length,
    listVisible: visRows.length, paneH: paneH, headH: hd ? hd.getBoundingClientRect().height : 0,
    listGap: lr.bottom - lastVis, statusH: row1 ? row1.getBoundingClientRect().height : 0
  };
})()`

func onelistRows(hwnd uintptr, n int, w, h int32) (onelistRead, error) {
	var r onelistRead
	if err := onelistPage(hwnd, n, w, h); err != nil {
		return r, err
	}
	err := evalInto(onelistReadJS, &r)
	return r, err
}

// onelistCheck returns the problems of one read for the one-list case; pure.
func onelistCheck(r onelistRead, want int) []string {
	var bad []string
	if !r.ListShown {
		bad = append(bad, "the sessions list is not shown")
	}
	if len(r.Gone) > 0 {
		bad = append(bad, "still on the page: "+strings.Join(r.Gone, ", "))
	}
	if r.Rows != want {
		bad = append(bad, fmt.Sprintf("%d list rows in the DOM, want %d", r.Rows, want))
	}
	if !r.OrderOK {
		bad = append(bad, "the list does not sit between the chart legend and the vendor strip")
	}
	return bad
}

// onelistRowHeights returns the rows that are not 28 px high (one px of rounding allowed); pure.
func onelistRowHeights(hs []float64) []string {
	var bad []string
	for i, h := range hs {
		if math.Abs(h-28) > 1 {
			bad = append(bad, fmt.Sprintf("row %d is %.1f px", i, h))
		}
	}
	return bad
}

func caseOneList(hwnd uintptr, args []string) error {
	r, err := onelistRows(hwnd, 6, 1600, 900)
	if onelistSkipped("panes/one-list", err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("panes/one-list: %w", err)
	}
	if bad := onelistCheck(r, 6); len(bad) > 0 {
		return fmt.Errorf("panes/one-list: %s", strings.Join(bad, "; "))
	}
	fmt.Println("uicheck: panes/one-list: PASS (one list under the chart, no Sessions pane, no Recent unattended pane, no bars)")
	return nil
}

func caseRowHeight(hwnd uintptr, args []string) error {
	r, err := onelistRows(hwnd, 6, 1600, 900)
	if onelistSkipped("panes/rowh", err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("panes/rowh: %w", err)
	}
	if len(r.Heights) == 0 {
		return fmt.Errorf("panes/rowh: no row was measured")
	}
	bad := onelistRowHeights(r.Heights)
	for i, h := range r.ItemHeights {
		if h < 27 {
			bad = append(bad, fmt.Sprintf("wait row %d is %.1f px", i, h))
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("panes/rowh: rows must be 28 px: %s", strings.Join(bad, ", "))
	}
	fmt.Printf("uicheck: panes/rowh: PASS (%d table rows and %d wait rows)\n", len(r.Heights), len(r.ItemHeights))
	return nil
}

// caseThreeRows is D-P8 at the install layout: the sessions list shows its head
// and at least three rows, and the Waits list shows at least three rows when it
// has them. The Vendor strip and the Turn ticker rows come from the fake paint,
// which this case does not feed (named in the turn log).
func caseThreeRows(hwnd uintptr, args []string) error {
	r, err := onelistRows(hwnd, 8, 1600, 900)
	if onelistSkipped("panes/three-rows", err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("panes/three-rows: %w", err)
	}
	var bad []string
	if r.ListVisible < 3 {
		bad = append(bad, fmt.Sprintf("the sessions list shows %d of 8 rows (list box %.0f px, pane %v px)", r.ListVisible, r.ListRect[1]-r.ListRect[0], r.PaneH["sessions_list"]))
	}
	if r.WaitRows >= 3 && r.WaitVisible < 3 {
		bad = append(bad, fmt.Sprintf("the Waits list shows %d of %d rows", r.WaitVisible, r.WaitRows))
	}
	if len(bad) > 0 {
		return fmt.Errorf("panes/three-rows: %s", strings.Join(bad, "; "))
	}
	fmt.Printf("uicheck: panes/three-rows: PASS (sessions list %d rows, waits list %d of %d)\n", r.ListVisible, r.WaitVisible, r.WaitRows)
	return nil
}

// caseFixed is D-P9: no pane grows or shrinks with its content. The pane heights
// with 8 list rows and with 1 row are the same, and at the install layout a pane
// with one row of content does not hold more than the head, the row and two
// more rows of room.
func caseFixed(hwnd uintptr, args []string) error {
	many, err := onelistRows(hwnd, 8, 1600, 900)
	if onelistSkipped("panes/fixed", err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("panes/fixed: %w", err)
	}
	one, err := onelistRows(hwnd, 1, 1600, 900)
	if err != nil {
		return fmt.Errorf("panes/fixed: %w", err)
	}
	var bad []string
	for id, a := range many.PaneH {
		if b, ok := one.PaneH[id]; ok && math.Abs(a-b) > 1 {
			bad = append(bad, fmt.Sprintf("pane %s is %.1f px with 8 rows and %.1f px with 1", id, a, b))
		}
	}
	if len(many.PaneH) == 0 {
		bad = append(bad, "the layout pass reported no pane heights")
	}
	// No empty room at the install layout. A fixed box cannot shrink to its
	// content, so this is measured where the content fills it: the 8-row list
	// leaves less than one row of room under its last shown row, and the Status
	// top row is no taller than its head, three rows and a margin.
	if many.Rows > many.ListVisible && many.ListGap >= 28 {
		bad = append(bad, fmt.Sprintf("the list leaves %.0f px of empty room under its last shown row", many.ListGap))
	}
	if many.StatusH > 28*4+64 {
		bad = append(bad, fmt.Sprintf("the Status top row is %.0f px, more than its head and three rows need (%d px)", many.StatusH, 28*4+64))
	}
	if len(bad) > 0 {
		return fmt.Errorf("panes/fixed: %s", strings.Join(bad, "; "))
	}
	fmt.Printf("uicheck: panes/fixed: PASS (%d panes held their height with 8 rows and with 1)\n", len(many.PaneH))
	return nil
}
