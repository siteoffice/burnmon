package main

import (
	"fmt"
	"strings"
	"time"
)

// Run B21 (Control Centre press and Back), cases against the real controlcentre.exe window, started by
// scripts\uicheck-centre.ps1 on its fixture: three unit folders (alpha, with beta and gamma under it) and
// a small plan file. Real mouse input, not a scripted .click(): the faults came from a held button and
// from the restore after Back, and a page-text test saw neither.
//
//	centre/boxpress   press and hold a Plan map box: it stays put; release: it is selected.
//	centre/unitpress  the same on the Units map; a unit box also has an open target, so its click opens the unit.
//	gitpage/back      click a repo row, Back shows the Git page with that row selected, Back again leaves Git.
//	centre/backfile   open a unit, open a file with a click, Back shows the unit page with that file selected.

func init() {
	checks["centre/boxpress"] = caseCentreBoxPress
	centreNames["centre/boxpress"] = true
	checks["centre/unitpress"] = caseCentreUnitPress
	centreNames["centre/unitpress"] = true
	checks["centre/backfile"] = caseCentreBackFile
	centreNames["centre/backfile"] = true
}

// centreWaitMenu waits for the page to draw its menu: the port opens before the page has loaded.
func centreWaitMenu() error {
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if ok, err := evalBool(`!!document.querySelector('#sidem button[title="Git"]')`); err == nil && ok {
			return nil
		}
	}
	return fmt.Errorf("the Control Centre page never showed its menu in 30 s")
}

// centreMapOpen opens the Overview page on its Plan or Units tab and waits for at least two map boxes.
func centreMapOpen(hwnd uintptr, view string) error {
	if err := centreWaitMenu(); err != nil {
		return err
	}
	if err := ensureWindowSizeWH(hwnd, 1280, 800); err != nil {
		return err
	}
	if err := clickSelector(hwnd, `#sidem button[title="Overview"]`); err != nil {
		return err
	}
	// The map is drawn for the pane size at that moment; a resize makes it draw again at the final size.
	if _, err := evalRaw(`(function(){ window.dispatchEvent(new Event('resize')); return true; })()`); err != nil {
		return err
	}
	time.Sleep(800 * time.Millisecond)
	if err := clickSelector(hwnd, `.seg button[data-view="`+view+`"]`); err != nil {
		return err
	}
	var n int
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if err := evalInto(`document.querySelectorAll('svg.map g.node').length`, &n); err == nil && n >= 2 {
			return nil
		}
	}
	return fmt.Errorf("the %s map shows %d boxes, want at least 2", view, n)
}

// centreBoxRead names the box with the given label: its screen box, its class and the detail title, and the
// screen box of the first column title above the map.
const centreBoxJS = `(function(label){
  var g = null;
  document.querySelectorAll('svg.map g.node').forEach(function(x){ if (x.getAttribute('aria-label') === label) g = x; });
  var d = document.querySelector('#det h3'), ch = document.querySelector('svg.map text.colh');
  if (!g) return {found:false, det: d ? d.textContent : '', crumb: document.getElementById('crumb').textContent};
  var r = g.getBoundingClientRect(), c = ch ? ch.getBoundingClientRect() : null;
  return {found:true, x:r.x, y:r.y, w:r.width, h:r.height, sel:g.classList.contains('sel'), active:g.matches(':active'),
    det: d ? d.textContent : '', crumb: document.getElementById('crumb').textContent,
    colx: c ? c.x : 0, coly: c ? c.y : 0, colr: c ? c.right : 0, colb: c ? c.bottom : 0};
})(%s)`

type centreBoxRead struct {
	Found  bool    `json:"found"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"w"`
	H      float64 `json:"h"`
	Sel    bool    `json:"sel"`
	Active bool    `json:"active"`
	Det    string  `json:"det"`
	Crumb  string  `json:"crumb"`
	ColX   float64 `json:"colx"`
	ColY   float64 `json:"coly"`
	ColR   float64 `json:"colr"`
	ColB   float64 `json:"colb"`
}

func centreBox(label string) (centreBoxRead, error) {
	var r centreBoxRead
	err := evalInto(fmt.Sprintf(centreBoxJS, jsString(label)), &r)
	return r, err
}

// centreLastColumnBox returns the aria-label of the box with the largest x, scrolled into view.
func centreLastColumnBox() (string, error) {
	return evalString(`(function(){ var best = null, bx = -1;
  document.querySelectorAll('svg.map g.node').forEach(function(g){ var r = g.getBoundingClientRect(); if (r.x > bx) { bx = r.x; best = g; } });
  if (!best) return '';
  best.scrollIntoView({block:'center', inline:'center'});
  return best.getAttribute('aria-label'); })()`)
}

// centrePressProblems compares the box before the press with the box while the button is held: the box
// stays within 2 px of its place and does not cover the column title above the first column.
func centrePressProblems(before, held centreBoxRead) []string {
	var p []string
	if !held.Active {
		p = append(p, "the box is not :active while the button is held, so the press did not land on it")
	}
	if dx, dy := held.X-before.X, held.Y-before.Y; dx > 2 || dx < -2 || dy > 2 || dy < -2 {
		p = append(p, fmt.Sprintf("the box moved from %.0f,%.0f to %.0f,%.0f while pressed (more than 2 px)", before.X, before.Y, held.X, held.Y))
	}
	if held.ColB > 0 && held.X < held.ColR && held.X+held.W > held.ColX && held.Y < held.ColB && held.Y+held.H > held.ColY {
		p = append(p, fmt.Sprintf("the pressed box (%.0f,%.0f, %.0fx%.0f) covers the column title (%.0f..%.0f, %.0f..%.0f)",
			held.X, held.Y, held.W, held.H, held.ColX, held.ColR, held.ColY, held.ColB))
	}
	return p
}

// centrePress presses and holds the last-column box of the open map, reads it, releases, reads again.
func centrePress(hwnd uintptr, name string) (before, held, after centreBoxRead, label string, err error) {
	if label, err = centreLastColumnBox(); err != nil || label == "" {
		return before, held, after, label, fmt.Errorf("%s: no box to press (%v)", name, err)
	}
	time.Sleep(300 * time.Millisecond)
	if before, err = centreBox(label); err != nil || !before.Found {
		return before, held, after, label, fmt.Errorf("%s: box %q not found before the press (%v)", name, label, err)
	}
	if err = pressHold(hwnd, before.X+before.W/2, before.Y+before.H/2); err != nil {
		return
	}
	released := false
	defer func() {
		if !released {
			_ = pressRelease()
		}
	}()
	time.Sleep(250 * time.Millisecond)
	if held, err = centreBox(label); err != nil || !held.Found {
		return before, held, after, label, fmt.Errorf("%s: box %q not found while held (%v)", name, label, err)
	}
	_, _ = screenshot(hwnd, name+"-held")
	released = true
	if err = pressRelease(); err != nil {
		return
	}
	time.Sleep(500 * time.Millisecond)
	after, err = centreBox(label)
	return
}

// caseCentreBoxPress: Plan tab. A plan item has no unit, so its click only selects.
func caseCentreBoxPress(hwnd uintptr, args []string) error {
	if err := centreMapOpen(hwnd, "plan"); err != nil {
		return err
	}
	before, held, after, label, err := centrePress(hwnd, "centre-boxpress")
	if err != nil {
		return err
	}
	bad := centrePressProblems(before, held)
	if !after.Found {
		bad = append(bad, fmt.Sprintf("after the release box %q is gone (detail %q, crumb %q)", label, after.Det, after.Crumb))
	} else {
		if !after.Sel {
			bad = append(bad, fmt.Sprintf("after the release box %q is not selected (the click was lost)", label))
		}
		if !centreTitleMatches(after.Det, label) {
			bad = append(bad, fmt.Sprintf("after the release the detail title is %q, want the box title (label %q)", after.Det, label))
		}
	}
	if err := failed("centre/boxpress", bad); err != nil {
		return err
	}
	fmt.Printf("uicheck: centre/boxpress ok: %q stayed in place while pressed and is selected\n", label)
	return nil
}

// caseCentreUnitPress: Units tab. A unit box has an open target and no other action, so by rule 13 a
// click selects and opens: after the release the unit page of that box shows (chosen by lane A, for the gate:
// spec scope step 4 reads "selected", which cannot be read once the page has moved on).
func caseCentreUnitPress(hwnd uintptr, args []string) error {
	if err := centreMapOpen(hwnd, "units"); err != nil {
		return err
	}
	before, held, after, label, err := centrePress(hwnd, "centre-unitpress")
	if err != nil {
		return err
	}
	bad := centrePressProblems(before, held)
	title := centreBoxTitle(label)
	selected := after.Found && after.Sel && centreTitleMatches(after.Det, label)
	opened := !after.Found && strings.HasSuffix(after.Crumb, "\u203a"+title)
	if !selected && !opened {
		bad = append(bad, fmt.Sprintf("after the release box %q is neither selected nor opened (found %v, sel %v, detail %q, crumb %q): the click was lost",
			label, after.Found, after.Sel, after.Det, after.Crumb))
	}
	if err := failed("centre/unitpress", bad); err != nil {
		return err
	}
	fmt.Printf("uicheck: centre/unitpress ok: %q stayed in place while pressed (selected %v, opened %v)\n", label, selected, opened)
	return nil
}

const centrePageJS = `(function(){
  var rows = document.querySelectorAll('#pane .rw[data-repo]');
  var sel = document.querySelector('#pane .rw[data-repo].sel');
  var d = document.querySelector('#det h3');
  return {crumb: document.getElementById('crumb').textContent, rows: rows.length,
    sel: sel ? sel.getAttribute('data-repo') : '', det: d ? d.textContent : ''};
})()`

type centrePageRead struct {
	Crumb string `json:"crumb"`
	Rows  int    `json:"rows"`
	Sel   string `json:"sel"`
	Det   string `json:"det"`
}

// centreBack presses the Back button and waits for the page to settle: the crumb changes (up to 15 s, so a
// slow Git page load is not read half drawn), then a short pause for the restored selection (F6 of the B21
// blind check; it was a fixed 1200 ms).
func centreBack(hwnd uintptr) error {
	before, _ := evalString(`document.getElementById('crumb').textContent`)
	if err := clickSelector(hwnd, `#back`); err != nil {
		return err
	}
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		if now, err := evalString(`document.getElementById('crumb').textContent`); err == nil && now != before {
			break
		}
	}
	time.Sleep(600 * time.Millisecond)
	return nil
}

// caseGitpageBack: a click on a repo row opens the repo page; Back shows the Git page with that row
// selected and does not open the repo again; a second Back leaves the Git page.
func caseGitpageBack(hwnd uintptr, args []string) error {
	// Start from the Overview, so the page before Git is a known one whatever case ran before this one.
	if err := centreWaitMenu(); err != nil {
		return err
	}
	if err := clickSelector(hwnd, `#sidem button[title="Overview"]`); err != nil {
		return err
	}
	time.Sleep(800 * time.Millisecond)
	overview, err := evalString(`document.getElementById('crumb').textContent`)
	if err != nil {
		return err
	}
	if _, err := gitpageOpen(hwnd, 1280, 800); err != nil {
		return err
	}
	const row = `#pane .rw[data-repo="pub"]`
	if err := clickSelector(hwnd, row); err != nil {
		return err
	}
	var r centrePageRead
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if err := evalInto(centrePageJS, &r); err == nil && strings.HasSuffix(r.Crumb, "\u203apub") {
			break
		}
	}
	var bad []string
	if !strings.HasSuffix(r.Crumb, "\u203apub") {
		return fmt.Errorf("gitpage/back: a click on the pub row did not open the repo page (crumb %q)", r.Crumb)
	}
	if err := centreBack(hwnd); err != nil {
		return err
	}
	if err := evalInto(centrePageJS, &r); err != nil {
		return err
	}
	if strings.HasSuffix(r.Crumb, "\u203apub") || r.Rows == 0 {
		bad = append(bad, fmt.Sprintf("Back did not show the Git page: crumb %q, %d rows (the restored selection opened the repo again)", r.Crumb, r.Rows))
	} else {
		if r.Sel != "pub" {
			bad = append(bad, fmt.Sprintf("Back showed the Git page but the selected row is %q, want pub", r.Sel))
		}
		if !strings.HasSuffix(r.Crumb, "\u203aGit") {
			bad = append(bad, fmt.Sprintf("the crumb after Back is %q, want it to end in Git with no repo", r.Crumb))
		}
	}
	if err := failed("gitpage/back", bad); err != nil {
		return err
	}
	if err := centreBack(hwnd); err != nil {
		return err
	}
	if err := evalInto(centrePageJS, &r); err != nil {
		return err
	}
	if r.Rows != 0 || r.Crumb != overview {
		return fmt.Errorf("gitpage/back: a second Back did not show the page before Git (crumb %q, want %q; %d rows)", r.Crumb, overview, r.Rows)
	}
	fmt.Println("uicheck: gitpage/back ok: Back shows the Git page with the repo selected, a second Back leaves it")
	return nil
}

const centreFileJS = `(function(){
  var sel = document.querySelector('#pane .rw.sel .fn');
  var d = document.querySelector('#det h3');
  return {crumb: document.getElementById('crumb').textContent, rows: document.querySelectorAll('#pane .rw .fn').length,
    sel: sel ? sel.textContent : '', det: d ? d.textContent : ''};
})()`

// caseCentreBackFile: open the unit alpha, open its file siteoffice.json with a click, press Back: the unit
// page shows with that file selected and the file page does not open again.
func caseCentreBackFile(hwnd uintptr, args []string) error {
	if err := centreMapOpen(hwnd, "units"); err != nil {
		return err
	}
	// A unit box is open-only (rule 13), so a click on it selects and opens the unit.
	if _, err := evalRaw(`(function(){ var g = document.querySelector('svg.map g.node[aria-label^="alpha,"]'); if (g) g.scrollIntoView({block:'center', inline:'center'}); return !!g; })()`); err != nil {
		return err
	}
	if err := clickSelector(hwnd, `svg.map g.node[aria-label^="alpha,"]`); err != nil {
		return err
	}
	var r centrePageRead
	var f struct {
		Crumb string `json:"crumb"`
		Rows  int    `json:"rows"`
		Sel   string `json:"sel"`
		Det   string `json:"det"`
	}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if err := evalInto(centreFileJS, &f); err == nil && f.Rows > 0 {
			break
		}
	}
	if f.Rows == 0 {
		return fmt.Errorf("centre/backfile: a click on the alpha box did not open the unit page (crumb %q)", f.Crumb)
	}
	if err := clickSelector(hwnd, `#pane .rw:has(.fn)`); err != nil {
		return err
	}
	time.Sleep(1200 * time.Millisecond)
	if err := evalInto(centrePageJS, &r); err != nil {
		return err
	}
	if !strings.HasSuffix(r.Crumb, "siteoffice.json") {
		return fmt.Errorf("centre/backfile: a click on the file row did not open the file page (crumb %q)", r.Crumb)
	}
	if err := centreBack(hwnd); err != nil {
		return err
	}
	if err := evalInto(centreFileJS, &f); err != nil {
		return err
	}
	var bad []string
	if f.Rows == 0 || strings.HasSuffix(f.Crumb, "siteoffice.json") {
		bad = append(bad, fmt.Sprintf("Back did not show the unit page: crumb %q, %d file rows (the restored selection opened the file again)", f.Crumb, f.Rows))
	} else {
		if f.Sel != "siteoffice.json" {
			bad = append(bad, fmt.Sprintf("Back showed the unit page but the selected file is %q, want siteoffice.json", f.Sel))
		}
		if f.Det != "siteoffice.json" {
			bad = append(bad, fmt.Sprintf("the detail title after Back is %q, want siteoffice.json", f.Det))
		}
	}
	if err := failed("centre/backfile", bad); err != nil {
		return err
	}
	fmt.Println("uicheck: centre/backfile ok: Back shows the unit page with the file selected")
	return nil
}

// centreBoxTitle cuts a box label ("title, detail") at the first comma.
func centreBoxTitle(label string) string {
	if i := strings.Index(label, ","); i >= 0 {
		return label[:i]
	}
	return label
}

// centreTitleMatches: the detail title is the title of the box, not just a prefix of its label.
func centreTitleMatches(det, label string) bool {
	return det != "" && det == centreBoxTitle(label)
}
