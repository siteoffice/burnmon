package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// gear/g1 to g13 and rule19/size: the settings gear of BurnMon Dev with four
// tabs, a Save per tab (U.3 of lane A, spec 2026-12-01_settings_and_panes_spec.md
// D-G2 to D-G17 and D-B4). The page is frozen with the example snapshot, as the
// pct group does. The six write bindings are replaced by recorders, so a case
// reads what the gear sends and never writes a settings file. A case that
// presses Save thaws the page first (window.__bdevSections.thaw) so the real
// write path runs against the recorders.

// gearLib is the helper block every case body runs inside. A case body is the
// statements between the braces of an async function and fills `fail` through ck.
const gearLib = `(async function(){
  var fail = [], calls = [];
  function ck(c, m){ if(!c) fail.push(m); }
  ['bdevSetSections', 'bdevSetToast', 'bdevSetCloudPull', 'bdevSetStationTheme', 'bdevSetLamp', 'bdevPreviewLamp'].forEach(function(n){
    try{ Object.defineProperty(window, n, { value: function(){ calls.push([n].concat([].slice.call(arguments))); return Promise.resolve(); }, configurable: true, writable: true }); }catch(e){}
  });
  function $(s){ return document.querySelector(s); }
  function $$(s){ return Array.prototype.slice.call(document.querySelectorAll(s)); }
  function fire(el, type){ el.dispatchEvent(new Event(type, { bubbles: true })); }
  function tick(el, on){ if(el.checked !== on){ el.checked = on; fire(el, 'input'); fire(el, 'change'); } }
  function typeIn(el, v){ el.value = v; fire(el, 'input'); }
  function pick(el, v){ el.value = v; fire(el, 'input'); fire(el, 'change'); }
  function state(t){ return $('[data-gear-state="' + t + '"]').textContent; }
  function off(sel){ return $(sel).getAttribute('aria-disabled') === 'true'; }
  function wait(ms){ return new Promise(function(r){ setTimeout(r, ms); }); }
  function open(){ if(!$('#secSettings').classList.contains('open')) $('#secGear').click(); }
  function tab(t){ $('[data-gear-tab="' + t + '"]').click(); }
  function writes(){ return calls.filter(function(c){ return c[0] !== 'bdevPreviewLamp'; }); }
  function box(kind, id, mode){ return $('#secSizeGrid input[data-pct-kind="' + kind + '"][data-pct-id="' + id + '"][data-mode="' + mode + '"]'); }
  function firstTick(){ return $$('#secSizeGrid input[data-sw][data-mode="standard"]')[0]; }
  open();
  tab('layout');
  await wait(100);
` + "\n"

const gearLibEnd = `
  return fail.join('; ');
})()`

// gearStubs is the statement that replaces the six write bindings with recorders.
const gearStubs = `['bdevSetSections', 'bdevSetToast', 'bdevSetCloudPull', 'bdevSetStationTheme', 'bdevSetLamp', 'bdevPreviewLamp'].forEach(function(n){
    try{ Object.defineProperty(window, n, { value: function(){ calls.push([n].concat([].slice.call(arguments))); return Promise.resolve(); }, configurable: true, writable: true }); }catch(e){}
  });`

// gearLibReal is gearLib without the recorders: a Save reaches the real binding and so the settings
// file in the run's temp folder (BURNMON_DEV_SETTINGS_DIR). RP.3, Q19.
var gearLibReal = strings.Replace(gearLib, gearStubs, "", 1)

// gearCase runs body inside gearLib on the frozen example page at 1600x900.
func gearCase(name, body string, scrollbar bool, extra map[string]any) func(hwnd uintptr, args []string) error {
	return gearCaseLib(gearLib, name, body, scrollbar, extra)
}

func gearCaseLib(lib, name, body string, scrollbar bool, extra map[string]any) func(hwnd uintptr, args []string) error {
	return func(hwnd uintptr, args []string) error {
		snap, err := d34Snapshot(false)
		if err != nil {
			return err
		}
		payload, err := d41Payload(d29Opts{Status: "ok", Snap: snap, Scrollbar: scrollbar}, extra)
		if err != nil {
			return err
		}
		if _, err := d34Apply(payload, snap); err != nil {
			return err
		}
		var res string
		if err := evalAwait(lib+body+gearLibEnd, &res); err != nil {
			return fmt.Errorf("gear/%s: %w", name, err)
		}
		if res != "" {
			return fmt.Errorf("gear/%s: %s", name, res)
		}
		fmt.Printf("uicheck: gear/%s: PASS\n", name)
		return nil
	}
}

const gearThaw = `window.__bdevSections.thaw();`

var gearBodies = map[string]string{
	// D-G2: no control writes before Save, of any kind.
	"g1": `
  tick(firstTick(), !firstTick().checked);
  typeIn(box('panes', 'burn_30min', 'standard'), '27');
  tab('controls');
  tick($('#secScrollbar'), !$('#secScrollbar').checked);
  tick($('#secToast'), !$('#secToast').checked);
  tick($('#secCloudPull'), !$('#secCloudPull').checked);
  var other = $$('input[name="secStationStart"]').filter(function(r){ return !r.checked; })[0];
  tick(other, true);
  tab('lamp');
  typeIn($('#secLampSize'), '170');
  pick($('#secLampMotion'), 'calm');
  tick($('#secLampLines'), !$('#secLampLines').checked);
  tab('history');
  typeIn($('#hist_dir'), 'C:\\scratch');
  ck(writes().length === 0, 'a control wrote before Save: ' + JSON.stringify(writes()));
  ck(calls.some(function(c){ return c[0] === 'bdevPreviewLamp'; }), 'the lamp got no preview');
`,
	// D-G3: each tab keeps its changes when the tab changes.
	"g2": `
  typeIn(box('panes', 'burn_30min', 'standard'), '27');
  tab('controls');
  tick($('#secToast'), !$('#secToast').checked);
  tab('layout');
  ck(box('panes', 'burn_30min', 'standard').value === '27', 'the layout change was lost on a tab change');
  ck(/change/.test(state('layout')) && /^[1-9]/.test(state('layout')), 'layout state ' + state('layout'));
  tab('controls');
  ck(/^1 change not saved/.test(state('controls')), 'controls state ' + state('controls'));
`,
	// D-G5: Save is off until the tab has a change, and off again after a save.
	"g3": `
  ck(off('[data-gear-save="layout"]'), 'Save layout is on with no change');
  ck(off('[data-gear-discard="layout"]'), 'Discard is on with no change');
  typeIn(box('panes', 'burn_30min', 'standard'), '27');
  typeIn(box('panes', 'vendor_strip', 'standard'), '15');
  ck(!off('[data-gear-save="layout"]'), 'Save layout is off with a valid change: ' + state('layout'));
  ` + gearThaw + `
  $('[data-gear-save="layout"]').click();
  await wait(400);
  var sets = calls.filter(function(c){ return c[0] === 'bdevSetSections'; });
  ck(sets.length === 1 && sets[0].length === 2 && sets[0][1].layout && sets[0][1].layout.parts && sets[0][1].layout.pct, 'Save layout sent ' + JSON.stringify(sets).slice(0, 200) + ' (a binding takes exactly one argument)');
  ck(off('[data-gear-save="layout"]'), 'Save layout stays on after a save');
`,
	// D-G6: the four states of the state line.
	"g4": `
  ck(state('layout') === 'No changes', 'first state ' + state('layout'));
  typeIn(box('panes', 'burn_30min', 'standard'), '27');
  typeIn(box('panes', 'vendor_strip', 'standard'), '15');
  ck(/^2 changes not saved$/.test(state('layout')), 'second state ' + state('layout'));
  typeIn(box('sections', 'status', 'standard'), '60');
  typeIn(box('sections', 'sessions_30min', 'standard'), '52');
  ck(/^Standard: Sections add up to/.test(state('layout')), 'third state ' + state('layout'));
  ck(off('[data-gear-save="layout"]'), 'Save is on while a rule is broken');
  typeIn(box('sections', 'status', 'standard'), '20');
  typeIn(box('sections', 'sessions_30min', 'standard'), '40');
  ` + gearThaw + `
  $('[data-gear-save="layout"]').click();
  await wait(400);
  ck(state('layout') === 'Saved', 'fourth state ' + state('layout'));
  await wait(3300);
  ck(state('layout') === 'No changes', 'after 3 s ' + state('layout'));
`,
	// D-G7: an off Save is aria-disabled, keeps focus and ignores a click.
	"g5": `
  var b = $('[data-gear-save="layout"]');
  ck(!b.disabled && b.getAttribute('aria-disabled') === 'true', 'Save is not aria-disabled only');
  b.focus();
  ck(document.activeElement === b, 'an off Save cannot take focus');
  b.click();
  ck(calls.length === 0 && state('layout') === 'No changes', 'a click on an off Save did something');
`,
	// D-G8: a tab with changes shows a dot on its name.
	"g6": `
  var d = $('[data-gear-tab="layout"] .gdot');
  ck(getComputedStyle(d).display === 'none', 'a dot shows with no change');
  typeIn(box('panes', 'burn_30min', 'standard'), '27');
  ck(getComputedStyle(d).display !== 'none', 'no dot with a change');
  ck(getComputedStyle($('[data-gear-tab="controls"] .gdot')).display === 'none', 'the Controls tab shows a dot');
`,
	// D-G9: closing with changes keeps the gear open and asks; no browser dialog.
	"g7": `
  var asked = false; window.confirm = function(){ asked = true; return true; };
  typeIn(box('panes', 'burn_30min', 'standard'), '27');
  $('#gearClose').click();
  ck($('#secSettings').classList.contains('open'), 'the gear closed with changes');
  ck(!$('#gearCloseCheck').hidden, 'no close check');
  ck(/^Layout has \d+ changes? not saved/.test($('#gearCloseText').textContent), 'close text ' + $('#gearCloseText').textContent);
  ck(!asked, 'a browser dialog was used');
  $('#gearCloseKeep').click();
  ck($('#gearCloseCheck').hidden && $('#secSettings').classList.contains('open'), 'Keep editing did not keep editing');
  $('#gearClose').click();
  $('#gearCloseDiscard').click();
  ck(!$('#secSettings').classList.contains('open'), 'Discard in the close check did not close the gear: ' + $('#gearCloseText').textContent + ' ' + $$('#gpanel_lamp input, #gpanel_lamp select').filter(function(e){ var v = (e.type === 'checkbox' || e.type === 'radio') ? (e.checked ? '1' : '0') : String(e.value); return e.__gs !== undefined && v !== e.__gs; }).map(function(e){ return e.id + '=' + e.value + '/' + e.__gs; }).join(','));
`,
	// D-G10: Discard puts every control of the tab back.
	"g8": `
  var snapVals = function(){ return $$('#gpanel_layout input').map(function(i){ return i.type === 'checkbox' ? String(i.checked) : i.value; }).join('|'); };
  var before = snapVals();
  typeIn(box('panes', 'burn_30min', 'standard'), '27');
  tick(firstTick(), !firstTick().checked);
  ck(snapVals() !== before, 'the change did not show');
  $('[data-gear-discard="layout"]').click();
  ck(snapVals() === before, 'Discard did not put every control back');
  ck(state('layout') === 'No changes', 'state after Discard ' + state('layout'));
`,
	// D-G11: the gear opens on the tab it had last.
	"g9": `
  tab('lamp');
  $('#gearClose').click();
  ck(!$('#secSettings').classList.contains('open'), 'the gear did not close');
  $('#secGear').click();
  ck($('[data-gear-tab="lamp"]').getAttribute('aria-selected') === 'true', 'the gear did not reopen on Lamp');
`,
	// D-G12: every tab fits 1600 x 900 at the default layout with no scrollbar.
	"g10": `
  ['layout', 'controls', 'lamp', 'history'].forEach(function(t){
    tab(t);
    var g = $('#secSettings');
    ck(g.scrollHeight <= g.clientHeight + 1, t + ' scrolls: ' + g.scrollHeight + ' over ' + g.clientHeight);
    ck(g.scrollWidth <= g.clientWidth + 1, t + ' scrolls sideways');
  });
`,
	// D-G13: the Lamp tab previews on the real lamp, writes on Save, restores on Discard.
	"g11": `
  tab('lamp');
  typeIn($('#secLampSize'), '170');
  pick($('#secLampMotion'), 'calm');
  await wait(200);
  var prev = calls.filter(function(c){ return c[0] === 'bdevPreviewLamp'; });
  var last = prev[prev.length - 1] || [];
  ck(last[1] && last[1].lamp_size === 170 && last[1].lamp_motion === 'calm', 'preview keys ' + JSON.stringify(last));
  ck(writes().length === 0, 'the lamp tab wrote before Save');
  ck(/^2 changes not saved \(preview on the lamp\)$/.test(state('lamp')), 'lamp state ' + state('lamp'));
  $('[data-gear-discard="lamp"]').click();
  await wait(200);
  prev = calls.filter(function(c){ return c[0] === 'bdevPreviewLamp'; });
  ck(prev.length && Object.keys(prev[prev.length - 1][1]).length === 0, 'Discard did not clear the preview');
  typeIn($('#secLampSize'), '170');
  ` + gearThaw + `
  $('[data-gear-save="lamp"]').click();
  await wait(400);
  ck(calls.some(function(c){ return c[0] === 'bdevSetLamp' && c.length === 3 && c[1] === 'lamp_size' && c[2] === 170; }), 'Save lamp did not write the size with exactly two arguments');
  var p2 = calls.filter(function(c){ return c[0] === 'bdevPreviewLamp'; });
  ck(Object.keys(p2[p2.length - 1][1]).length === 0, 'Save lamp did not clear the preview');
`,
	// D-G14: the History tab stores nothing, so nothing on it is a change and it
	// has no Save. A bad date is still refused, at Export.
	"g12": `
  tab('history');
  typeIn($('#hist_days'), '30');
  typeIn($('#hist_session'), 'abc');
  typeIn($('#hist_dir'), 'C:\\scratch');
  typeIn($('#hist_since'), '2026-13');
  ck(!$('[data-gear-save="history"]') && !$('[data-gear-discard="history"]') && !$('[data-gear-state="history"]'), 'the History tab has a Save, a Discard or a state line');
  $('#hist_export').click();
  ck(/YYYY-MM-DD/.test($('#hist_export_result').textContent), 'a bad date was not refused: ' + $('#hist_export_result').textContent);
  $('#gearClose').click();
  ck(!$('#secSettings').classList.contains('open'), 'the History tab held the gear open');
`,
	// D-P7: a list pane that cannot show its head and two rows turns Save layout off, with a sentence that names the pane.
	"g14": `
  var list = box('panes', 'sessions_list', 'standard');
  ck(list, 'no sessions list box in the table');
  typeIn(box('panes', 'burn_30min', 'standard'), '50');
  typeIn(list, '1');
  typeIn(box('panes', 'vendor_strip', 'standard'), '14');
  typeIn(box('panes', 'activity_heatmap', 'standard'), '20');
  typeIn(box('panes', 'turn_ticker', 'standard'), '15');
  ck(off('[data-gear-save="layout"]'), 'Save layout is on with a one percent list: ' + state('layout'));
  ck(/Sessions list is too small to show its head and two rows/.test(state('layout')), 'the sentence does not name the pane: ' + state('layout'));
  typeIn(box('panes', 'burn_30min', 'standard'), '35');
  typeIn(list, '25');
  typeIn(box('panes', 'vendor_strip', 'standard'), '20');
  typeIn(box('panes', 'activity_heatmap', 'standard'), '10');
  typeIn(box('panes', 'turn_ticker', 'standard'), '10');
  ck(!/too small/.test(state('layout')), 'a list that fits is still refused: ' + state('layout'));
  ck(!off('[data-gear-save="layout"]'), 'Save layout is off for a list that fits: ' + state('layout'));
`,
	// D-G17: one totals line per mode and a Default layout button that fills the install values as a change.
	"g13": `
  ck($('#secSizeTotals').children.length === 2, 'totals lines: ' + $('#secSizeTotals').children.length);
  var b = box('sections', 'status', 'standard');
  ck(b.value !== '17', 'the frozen status number is already 17');
  $('#secSizeDefault').click();
  ck(b.value === '17', 'Default layout did not fill the install number: ' + b.value);
  ck(!off('[data-gear-save="layout"]') || /change|add up/.test(state('layout')), 'Default layout is not a change: ' + state('layout'));
`,
}

// gearDefaultsExtra is the payload's "defaults" for g13: the install values, with one number the frozen payload does not have.
func gearDefaultsExtra() map[string]any {
	parts := map[string]bool{}
	for _, id := range d29Parts {
		parts[id] = true
	}
	return map[string]any{"defaults": map[string]any{
		"parts_standard": parts, "parts_plain": parts,
		"sections_pct": map[string]any{"standard": map[string]int{"status": 17, "sessions_30min": 40, "processes_30min": 33, "todo": 10}, "plain": map[string]int{"status": 20, "sessions_30min": 40, "processes_30min": 40, "todo": 10}},
		"panes_pct": map[string]any{
			"standard": map[string]int{"status_row1": 100, "burn_30min": 30, "sessions_list": 30, "vendor_strip": 15, "activity_heatmap": 10, "turn_ticker": 15, "system": 50, "process_groups": 50, "processes": 20},
			"plain":    map[string]int{"status_row1": 100, "burn_30min": 35, "sessions_list": 40, "vendor_strip": 25, "activity_heatmap": 20, "turn_ticker": 20, "system": 100, "process_groups": 50, "processes": 20}},
	}}
}

// gear/g15 (RP.3, Q19, run U F4 and F11): a real Save of the Controls tab reaches the settings file.
// The page presses Save with the real binding; this process then reads burnmon-dev.json in the temp
// folder and compares toast_enabled with what the page saved. It flips the switch twice, so the
// file is read after a change in each direction. Only the toast switch changes: the cloud switch
// writes the shared burnmon.json, which a check never touches.
const gearRealToastBody = `
  tab('controls');
  var cb = $('#secToast');
  var want = !cb.checked;
  tick(cb, want);
  ck(/^1 change not saved/.test(state('controls')), 'controls state before Save: ' + state('controls'));
  ` + gearThaw + `
  $('[data-gear-save="controls"]').click();
  await wait(900);
  ck(state('controls') === 'Saved', 'state after Save: ' + state('controls'));
  window.__rp3Want = want;
`

func caseGearRealWrite(hwnd uintptr, args []string) error {
	dir, err := devSettingsDir()
	if err != nil {
		return err
	}
	for step := 1; step <= 2; step++ {
		if step == 1 {
			// Step 1 loads the example page and presses Save for real.
			if err := gearCaseLib(gearLibReal, "g15", gearRealToastBody, true, nil)(hwnd, args); err != nil {
				return fmt.Errorf("gear/g15 step %d: %w", step, err)
			}
		} else {
			// Step 2 stays on the thawed page, so its baseline is what step 1 saved: the flip goes the other way.
			var res string
			if err := evalAwait(gearLibReal+gearRealToastBody+gearLibEnd, &res); err != nil {
				return fmt.Errorf("gear/g15 step %d: %w", step, err)
			}
			if res != "" {
				return fmt.Errorf("gear/g15 step %d: %s", step, res)
			}
		}
		want, err := evalBool(`window.__rp3Want === true`)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(filepath.Join(dir, "burnmon-dev.json"))
		if err != nil {
			return fmt.Errorf("gear/g15 step %d: the settings file was not written: %w", step, err)
		}
		var got struct {
			Toast *bool `json:"toast_enabled"`
		}
		if err := json.Unmarshal(raw, &got); err != nil || got.Toast == nil {
			return fmt.Errorf("gear/g15 step %d: burnmon-dev.json has no toast_enabled: %v %s", step, err, raw)
		}
		if *got.Toast != want {
			return fmt.Errorf("gear/g15 step %d: the page saved toast %v, the file holds %v", step, want, *got.Toast)
		}
	}
	fmt.Println("uicheck: gear/g15: PASS (the file followed two real saves)")
	return nil
}

// gear/g16 (RP.3, Q19, run U F4): a write that fails says "Not saved: <reason>", keeps the change and
// leaves Save on, so nothing is lost without a sign. The failing binding is a stub; the state line,
// the tab mark and the Save button are the real page.
const gearFailedWriteBody = `
  Object.defineProperty(window, 'bdevSetToast', { value: function(){ return Promise.reject(new Error('disk full')); }, configurable: true, writable: true });
  tab('controls');
  tick($('#secToast'), !$('#secToast').checked);
  ` + gearThaw + `
  $('[data-gear-save="controls"]').click();
  await wait(700);
  ck(/^Not saved: disk full/.test(state('controls')), 'state after a failed write: ' + state('controls'));
  ck(!off('[data-gear-save="controls"]'), 'Save is off after a failed write: the change cannot be tried again');
  ck($('[data-gear-tab="controls"]').classList.contains('changed'), 'the tab lost its changed mark after a failed write');
`

// gearPanes are the Standard panes every gear case starts from: the frozen
// payload's 16 percent list is 79 px in a stacked window (1550 CSS px), under
// the 88 px the gear needs, so every case that changes a number was refused
// (gear/g2 and g3, B20.6). Same sum as the frozen numbers, 100; the list takes
// the heatmap's room.
var gearPanes = map[string]int{
	"status_row1": 100, "burn_30min": 28, "sessions_list": 30, "vendor_strip": 14, "activity_heatmap": 12, "turn_ticker": 16,
	"system": 50, "process_groups": 30, "processes": 20,
}

func gearCases() []devCase {
	var out []devCase
	for _, n := range []string{"g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8", "g9", "g10", "g11", "g12", "g13", "g14"} {
		// The frozen layout numbers add up to 160, which only the Overall scrollbar allows; g4 needs the rule to bite.
		scrollbar := true
		extra := map[string]any{"panes_pct": map[string]any{"standard": gearPanes, "plain": frozenPanesPct["plain"]}}
		switch n {
		case "g13":
			for k, v := range gearDefaultsExtra() {
				extra[k] = v
			}
		case "g4":
			scrollbar = false
			extra["sections_pct"] = map[string]any{"standard": map[string]int{"status": 20, "sessions_30min": 40, "processes_30min": 30, "todo": 10}, "plain": map[string]int{}}
		}
		out = append(out, devCase{n, gearCase(n, gearBodies[n], scrollbar, extra)})
	}
	out = append(out, devCase{"g15", caseGearRealWrite}, devCase{"g16", gearCase("g16", gearFailedWriteBody, true, nil)})
	return out
}

// rule19/size (D-B4): every button on the page that has a box is at least 24 by 24 px, with the gear open on each tab.
const rule19SizeBody = `
  var small = [];
  function scan(where){
    $$('button').forEach(function(b){
      var r = b.getBoundingClientRect();
      if(!b.getClientRects().length || getComputedStyle(b).visibility === 'hidden') return;
      if(r.width < 23.5 || r.height < 23.5) small.push(where + ':' + (b.id || b.className || b.textContent.trim().slice(0, 20)) + ' ' + Math.round(r.width) + 'x' + Math.round(r.height));
    });
  }
  scan('page');
  ['layout', 'controls', 'lamp', 'history'].forEach(function(t){ tab(t); scan('gear-' + t); });
  ck(small.length === 0, small.length + ' button(s) under 24 x 24: ' + small.slice(0, 8).join(', '));
`

func caseRule19Size(hwnd uintptr, args []string) error {
	return gearCase("rule19-size", rule19SizeBody, true, nil)(hwnd, args)
}


