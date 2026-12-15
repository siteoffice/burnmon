// rules: the Herdr mod of the Rules panel. One file, two views chosen by props.view: panel (the compact
// panel in the panel column of the cockpit) and rules (the full view in the centre stack).
//
// It runs one read command, `znd rules --json`, and draws the document: every rule ZND keeps, its state
// (guarded, by hand, hook missing or off), who guards it and what it caught. Disable and Enable (run B31)
// switch one of the user's own hook rules through `znd rules disable|enable`: the dry run shows the change
// as a snippet, Confirm runs it with --yes, and znd writes the audit line and the settings.json.prev copy.
// Only a row that znd marks switchable has the buttons; any other row says "switch by hand" with the file.
// The mod runs only `znd` and writes no file. Open source opens the source file of the selected rule in the
// viewer of Herdr through pane.split.
//
// The pure rules sit at the top as plain functions (stateWord, sortRules, countLine, runDue, gridPlan,
// the error words); the Go tests run them in node. The class below only draws and calls them. Words,
// limits and the argument list live in rules.json. The mod never reads a wall term: znd prints the wall
// name and the count of terms only.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, exec, readTextFile, checking, theme, run, props, shared, setShared, spaces, panes, focused, window, settings, fonts } from "herdr";

// The shared slot: the last report both views read, with the run bookkeeping.
const SLOT = "znd.rules.state";
const PROGRAM = "znd";
const MAX_ROWS = 100;

function pad2(n) {
  return (n < 10 ? "0" : "") + n;
}

// fmtExact is the exact local time for a hover (UI rule 17): 24 hours, as the other ZND apps print it.
function fmtExact(ms) {
  const d = new Date(ms);
  if (isNaN(d.getTime())) return "";
  return d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate()) + " " +
    pad2(d.getHours()) + ":" + pad2(d.getMinutes()) + ":" + pad2(d.getSeconds());
}

// fmtAge: "45 s", "12 min", "5 h", "19 d" from the units of rules.json.
function fmtAge(rules, sec) {
  const s = Math.max(0, Math.floor(Number(sec) || 0));
  for (const u of rules.age_units) {
    if (s >= u.min) return Math.floor(s / u.div) + " " + u.unit;
  }
  return s + " s";
}

function fill(text, values) {
  let out = String(text);
  for (const k of Object.keys(values)) out = out.split("{" + k + "}").join(String(values[k]));
  return out;
}

function firstLine(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0)[0] || "";
}

// stateWord, stateMark and stateToken: a state is a word with a mark in a colour of the theme (A6). The
// words are the ones of internal\statewords (rule 15); a state with no entry keeps its name.
function stateWord(rules, state) {
  return rules.state_words[state] || state;
}

function stateMark(rules, state) {
  return rules.marks[rules.state_marks[state] || "round"];
}

function stateToken(rules, state) {
  return rules.state_tokens[state] || "state_idle";
}

// sortRules: hook missing first, then by hand, then guarded, then off; the list order stays inside a state.
// It returns a new list.
function sortRules(list) {
  const rank = { "hook missing": 0, "by hand": 1, "guarded": 2, "off": 3 };
  const key = (r) => (r.state in rank ? rank[r.state] : 3);
  return list.map((r, i) => ({ r: r, i: i })).sort((a, b) => (key(a.r) - key(b.r)) || (a.i - b.i)).map((x) => x.r);
}

// countLine: "12 rules, 4 guarded, 7 by hand, 1 hook missing", and ", 2 off" while a rule is switched off.
function countLine(rules, counts) {
  const w = rules.words;
  const parts = [fill(w.rules_n, { n: counts.rules }), counts.guarded + " " + stateWord(rules, "guarded"),
    counts.by_hand + " " + stateWord(rules, "by hand"), counts.hook_missing + " " + stateWord(rules, "hook missing")];
  if (counts.off > 0) parts.push(counts.off + " " + stateWord(rules, "off"));
  return parts.join(", ");
}

// sourceLine: the source of the data in plain words (rule 20), with the age of the last read.
function sourceLine(rules, ageSec) {
  return fill(rules.words.source, { age: fmtAge(rules, ageSec) });
}

// guardText: the hook file name that guards the rule, or "by hand".
function guardText(rules, rule) {
  return rule.guarded_by ? rule.guarded_by : rules.words.by_hand;
}

// catchesText: "no log" while no log is read, else the count of catches in 30 days.
function catchesText(rules, rule) {
  const c = rule.catches || {};
  return c.state === "no log" ? rules.words.no_log : String(c.count || 0);
}

// lastCatchText: the age of the last catch, "" when there is none.
function lastCatchText(rules, rule, nowMs) {
  const c = rule.catches || {};
  const at = c.last ? Date.parse(c.last) : NaN;
  return isNaN(at) ? "" : fmtAge(rules, (nowMs - at) / 1000);
}

// wallText: a wall rule shows its name and the count of terms, never a term.
function wallText(rules, rule) {
  if (rule.kind !== "wall" || !rule.wall) return "";
  return fill(rules.words.wall, { wall: rule.wall, n: rule.term_count || 0 });
}

// openSource: whether the button Open source is on, the hover when it is off, and the file to open.
function openSource(rules, rule) {
  if (!rule) return { on: false, reason: rules.words.no_rule, path: "" };
  if (!rule.source) return { on: false, reason: rules.words.no_source, path: "" };
  return { on: true, reason: "", path: rule.source };
}

// parseReport: the document of znd rules --json, or the reason it cannot be read.
function parseReport(rules, text) {
  if (!String(text || "").trim()) return { doc: null, err: rules.words.no_output };
  let doc = null;
  try {
    doc = JSON.parse(text);
  } catch (e) {
    return { doc: null, err: rules.words.bad_output };
  }
  if (!doc || !Array.isArray(doc.rules) || !doc.counts) return { doc: null, err: rules.words.bad_output };
  return { doc: doc, err: "" };
}

// reportProblem: the line for a rules.json that znd could not read, with its path.
function reportProblem(rules, doc) {
  const e = doc && doc.rules_file_error;
  return e ? fill(rules.words.bad_rules_file, { message: e.message, file: e.file }) : "";
}

// rejectedText: a refused start in plain words plus the first error line (a timeout is not "not found").
function rejectedText(rules, stderr) {
  const w = rules.words;
  const s = String(stderr || "");
  const words = /time(d)? ?out/i.test(s) ? w.timeout : /not found|no such file|cannot find|not installed/i.test(s) ? w.no_znd : w.znd_failed;
  const line = firstLine(s);
  return words + (line ? ": " + line : "");
}

// errorText: the one line for a non-zero exit of znd rules.
function errorText(rules, res) {
  const t = rules.exit_text;
  const line = firstLine(res.stderr);
  if (res.code === 1) return t["1"] + (line ? ": " + line : "");
  if (res.code === 2) return t["2"] + (line ? ": " + line : "");
  return fill(t.other, { code: res.code }) + (line ? ": " + line : "");
}

// switchArgv: the argument list of the switch, from the one list of rules.json. flag is --dry-run or --yes.
function switchArgv(rules, verb, id, flag) {
  return rules.switch_argv.map((a) => (a === "{verb}" ? verb : a === "{id}" ? id : a === "{flag}" ? flag : a));
}

// switchInfo: what the foot strip offers for the selected rule. kind "buttons": znd marks the row switchable
// (every guard is the user's own settings file), so Disable and Enable show; a rule that is on can be disabled,
// one that is off can be enabled, the other button says why it is off, and while a switch runs both are off.
// kind "hand": the rule has guards that this panel never switches (a plugin, a project file, Groundwork), so
// the strip says "switch by hand" with the file and shows no button. kind "none": no rule or no guard.
function switchInfo(rules, rule, busy) {
  const w = rules.words;
  if (!rule) return { kind: "none", text: "" };
  if (rule.switchable) {
    const off = { on: false, reason: w.switch_working };
    const isOff = !!rule.disabled;
    return {
      kind: "buttons", text: "",
      disable: busy ? off : isOff ? { on: false, reason: w.already_off } : rule.state === "hook missing" ? { on: false, reason: w.no_hook } : { on: true, reason: "" },
      enable: busy ? off : isOff ? { on: true, reason: "" } : { on: false, reason: w.already_on },
    };
  }
  const guards = rule.guards || [];
  if (guards.length === 0) return { kind: "none", text: "" };
  return { kind: "hand", text: fill(w.switch_by_hand, { file: rule.switch_file || guards[0].scope }) };
}

// stripShown: the strip belongs to the row it was asked for. For any other row, or no row, nothing shows.
function stripShown(strip, rule) {
  return rule && strip && strip.id === rule.id ? strip : null;
}

// stripLines: the lines of a dry run the foot strip shows: the change and the hook entries it moves. The "runs
// in", "file" and record-file lines that znd prints stay in the hover.
function stripLines(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0
    && !l.startsWith("# runs in:") && !l.startsWith("# file:") && !l.startsWith("# they are kept in:") && !l.startsWith("# they come from:"));
}

// switchResult: the strip text after a znd run. A good run shows its stdout (the snippet of a dry run, the saved
// line of a real one); a failed run shows the plain words of rules.json and the first error line.
function switchResult(rules, res) {
  if (res.rejected) return { ok: false, text: rejectedText(rules, res.stderr) };
  if (res.code === 0) return { ok: true, text: String(res.stdout || "").trim() };
  const t = rules.switch_exit_text;
  return { ok: false, text: fill(t[String(res.code)] || t.other, { code: res.code, stderr: firstLine(res.stderr) }) };
}

// runDue: znd rules runs when the view opens, then once the last run ended rerun_after_ms ago, and never
// two at once. st is the shared slot: { running, endMs }.
function runDue(rules, st, nowMs) {
  if (!st) return true;
  if (st.running) return false;
  if (!st.endMs) return true;
  return nowMs - st.endMs >= rules.rerun_after_ms;
}

// nextSlot: the shared slot after one run of znd rules. A good run replaces the report and the age. A failed
// run keeps the last good report and its age, so old data never looks fresh, and sets the error; endMs
// still moves so the rerun spacing holds.
function nextSlot(rules, st, res, endMs) {
  const old = st || { doc: null, atMs: 0 };
  let err = "";
  let doc = old.doc;
  let atMs = old.atMs;
  if (res.rejected) {
    err = rejectedText(rules, res.stderr);
  } else if (res.code !== 0) {
    err = errorText(rules, res);
  } else {
    const p = parseReport(rules, res.stdout);
    err = p.err;
    if (p.doc) {
      doc = p.doc;
      atMs = endMs;
    }
  }
  return { doc: doc, err: err, atMs: atMs, endMs: endMs, running: false };
}

// noticeOf: what the panel says instead of rules: an error first (also when an old report is held), then
// reading, then no rules. null when the rules show.
function noticeOf(rules, st) {
  const w = rules.words;
  // An error shows the five-state words: the heading, the reason, and the to-do only when znd was not found.
  if (st && st.err) return { head: rules.view_words.error, tail: String(st.err).indexOf(w.no_znd) === 0 ? st.err + " | " + rules.view_words.error_todo : st.err, token: "warn" };
  if (!st || !st.doc) return { head: fill(rules.view_words.loading, { source: "znd rules" }), tail: w.needs, token: "text_muted" };
  if (st.doc.rules.length === 0) return { head: rules.view_words.empty, tail: w.empty_help, token: "text_muted" };
  return null;
}

// viewerSteps: what runs before pane.split opens the viewer. The viewer opens beside a terminal, so while
// a centre view covers the terminals the mod shows Terminals first and keeps that view in znd.view.before,
// so Back returns to it (run B26, step 8). Each mod holds its copy of this function: a mod cannot call another.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
}

// viewOpened: whether this block's view shows now, and whether it just opened (it did not show at the last
// render). The compact panel shows while znd.panel is rules; the full view shows while znd.view is rules.
function viewOpened(kind, view, wasShown, panel) {
  const shown = kind === "panel" ? panel === "rules" : view === "rules";
  return { shown: shown, open: shown && !wasShown };
}

// gridH: the height of n whole grid rows (n rows and n-1 gaps).
function gridH(rules, n) {
  return n * rules.grid.row + Math.max(0, n - 1) * rules.grid.gap;
}

// gridPlan: the compact panel as children of whole grid rows. Each child is {rows, top, height}; the
// top and the height are whole rows plus gaps, so a card spans whole rows (A9).
function gridPlan(rules, rowCounts) {
  const out = [];
  let top = 0;
  for (const rows of rowCounts) {
    const height = gridH(rules, rows);
    out.push({ rows: rows, top: top, height: height });
    top += height + rules.grid.gap;
  }
  return out;
}

// compactRows: the row count of each child of the compact panel: the label row, one card (the count
// line and at most max_rules rules of two rows each), the foot line. The card has a fixed size.
function compactRows(rules, ruleCount) {
  return [1, rules.compact.card_rows, 1];
}

// pickRule: the selected rule, else the first one, else null.
function pickRule(list, id) {
  return list.find((r) => r.id === id) || list[0] || null;
}

// logLines: where the catches were looked for (the detail of "no log", spec row R1).
function logLines(rules, doc) {
  const w = rules.words;
  const looked = (doc && doc.log && doc.log.looked) || [];
  if (looked.length === 0) return [w.log_none];
  return looked.map((l) => l.exists
    ? fill(w.log_found, { path: l.path, last: l.last_line || w.last_none })
    : fill(w.log_missing, { path: l.path }));
}

// firstSelection: the id kept when it is still listed, else the first id, else "" (run B39: a view with rows
// never shows "No ... selected"). Each view mod holds its copy.
function firstSelection(ids, current) {
  const list = ids || [];
  if (current && list.indexOf(current) >= 0) return current;
  return list.length ? list[0] : "";
}

async function readText(path) {
  try {
    const text = await readTextFile(path);
    return { text: text, err: text == null ? "file not found" : "" };
  } catch (e) {
    return { text: null, err: String(e) };
  }
}

function parseJson(text) {
  try {
    return JSON.parse(text);
  } catch (e) {
    return null;
  }
}

// znd is the only place a program starts: the program znd with the one fixed argument list of rules.json.
// While herdr-app check loads the mod nothing starts. The program runs by its bare name, so Herdr must have
// started with znd on its PATH; otherwise the run is "program not found" and the panel says so.
async function znd(rules) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  try {
    return await exec(PROGRAM, rules.argv, { timeout: rules.timeout_ms });
  } catch (e) {
    return { code: -1, stdout: "", stderr: String(e), rejected: true };
  }
}

// zndSwitch: the one switch call, Disable or Enable, with --dry-run or --yes. The change is made by znd, which
// writes the audit line and keeps the settings file as settings.json.prev; this mod writes no file.
async function zndSwitch(rules, verb, id, flag) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  try {
    return await exec(PROGRAM, switchArgv(rules, verb, id, flag), { timeout: rules.switch_timeout_ms });
  } catch (e) {
    return { code: -1, stdout: "", stderr: String(e), rejected: true };
  }
}

// fullLayout: the one layout of every full view (run B27, step 2). Three parts in this order: a head row, a
// body with the list left and the detail right, and a foot strip across the whole width at the bottom, footRows
// grid rows high. The list and the detail each scroll inside themselves, both ways; the page never scrolls
// (rule 11). parts: id, head (children of the head row), list, detail, foot (children of the foot strip),
// footEmpty (the one muted line when foot is empty), footRows, listPx. ui holds the gpui builders and tok.
function fullLayout(ui, grid, parts) {
  const foot = parts.foot && parts.foot.length > 0 ? parts.foot : [parts.footEmpty];
  const more = moreBelow(parts.listScroll, grid.row + grid.gap);
  const list = ui.v_flex().id(parts.id + "-list").flex_1().min_h(0).w_full().gap(grid.gap).overflow_y_scrollbar().children(parts.list);
  if (parts.listScroll) list.track_scroll(parts.listScroll).on_scroll_wheel((e, cx) => cx.notify());
  const detail = ui.v_flex().id(parts.id + "-detail").flex_1().min_w(0).h_full().overflow_y_scrollbar().children(parts.detail);
  if (parts.detailScroll) detail.track_scroll(parts.detailScroll);
  const col = ui.v_flex().id(parts.id + "-listcol").w(parts.listPx).flex_none().h_full().min_h(0).child(list);
  if (more) col.child(textMono(ui.h_flex().id(parts.id + "-more").h(grid.row).flex_none().items_center().px(8), ui.style, 11, ui.tok("text_muted")).child(more));
  return ui.v_flex().id(parts.id + "-root").size_full().bg(ui.tok("surface"))
    .on_scroll_wheel((e, cx) => { if (parts.onWheel) parts.onWheel(e, cx); })
    .on_size_change((size, cx) => { if (parts.onWidth) parts.onWidth(size.width, cx); })
    .child(ui.h_flex().id(parts.id + "-head").h(grid.row + grid.gap).flex_none().px(grid.gap).gap(grid.gap).items_center().children(parts.head))
    .child(ui.h_flex().id(parts.id + "-body").flex_1().min_h(0).gap(grid.gap).px(grid.gap).child(col).child(detail))
    .child(ui.v_flex().id(parts.id + "-foot").w_full().h((parts.footRows || 6) * grid.row).flex_none().px(grid.gap).pt(grid.gap)
      .bg(ui.tok("surface_raised")).overflow_hidden().children(foot));
}

// Base helpers of run B36: sizes, fonts and the button colour come from the ZND token file, never from rules.json.
// One copy per mod; the Go test TestBaseHelpersAreTheSameInEveryMod keeps the copies equal.
function pickFont(list, known) {
  const names = Array.isArray(list) ? list : [];
  const have = Array.isArray(known) ? known : [];
  for (const n of names) if (have.indexOf(n) >= 0) return n;
  return names.length ? names[names.length - 1] : "";
}
// BASE_LAYOUT is the fallback for a token file with no layout block (an old znd.json in the app home). A Go test keeps
// every value equal to the layout block of the token file.
const BASE_LAYOUT = { grid_row: 22, grid_gap: 8, button_h: 24, button_min_w: 72, button_text: 12, radius_sm: 5, radius_card: 9 };
// BASE_ZOOM is the fallback for a token file with no zoom block; a Go test keeps it equal to that block.
const BASE_ZOOM = { min: 80, max: 150, step: 10 };
function baseOf(tf) {
  let known = [];
  try { known = fonts() || []; } catch (e) { known = []; }
  const f = (tf && tf.fonts) || {};
  return { layout: Object.assign({}, BASE_LAYOUT, (tf && tf.layout) || {}), zoom: Object.assign({}, BASE_ZOOM, (tf && tf.zoom) || {}), ui: pickFont(f.ui, known), condensed: pickFont(f.condensed, known), mono: pickFont(f.mono, known) };
}
function applyBase(rules, base) {
  const L = base.layout;
  if (!rules) return;
  rules.row_px = L.grid_row;
  rules.chips_px = L.button_h + L.grid_gap;
  const form = { h: L.button_h, min_h: L.button_h, min_w: L.button_min_w, radius: L.radius_sm, size: L.button_text };
  const s = rules.style || (rules.style = {});
  s.button = Object.assign({}, s.button, form);
  s.chip = Object.assign({}, s.chip, form);
  if (s.card) s.card.radius = L.radius_card;
  s.font_mono = base.mono;
  s.font_ui = base.ui;
  s.font_cond = base.condensed;
  if (rules.strip) rules.strip.button_px = L.button_h;
}
// Text kinds of the design (run B43, DESIGN.md Type): ui for what people read (sentences, labels, empty sentences),
// condensed for list titles, mono for numbers, ages, counts, state words and region labels. A mod draws text through
// one of these three and never names a font itself. style is rules.style, colour a resolved colour.
function textUi(el, style, size, colour) { return el.text_size(size).font_family(style.font_ui).text_color(colour); }
function textCond(el, style, size, colour) { return el.text_size(size).font_family(style.font_cond).text_color(colour); }
function textMono(el, style, size, colour) { return el.text_size(size).font_family(style.font_mono).text_color(colour); }
function listColumnPx(layout, width) {
  const cols = (layout && layout.list_column) || [];
  for (const c of cols) if (c.below === undefined || width < c.below) return c.px;
  return cols.length ? cols[cols.length - 1].px : 300;
}
// logicalWidth: the window width divided by the zoom factor (run B37), the width every list column and the fold rule
// read. win holds viewport_size, getSettings returns the settings with the zoom factor; fallback serves while the
// window has no width (herdr-app check).
function logicalWidth(win, getSettings, fallback) {
  let w = 0;
  let z = 1;
  try { w = win.viewport_size().width; } catch (e) { w = 0; }
  try { z = Number((getSettings() || {}).zoom); } catch (e) { z = 1; }
  return (w > 0 ? w : fallback) / (z > 0 ? z : 1);
}
// zoomStepCommand: the host command for one Ctrl plus wheel step, or "" at the end of the range. range is the zoom
// block of the token file (percent); zoom is the host factor (1 is 100 percent).
function zoomStepCommand(deltaY, ctrl, zoom, range) {
  if (!ctrl || !deltaY) return "";
  const lo = ((range && range.min) || 80) / 100;
  const hi = ((range && range.max) || 150) / 100;
  if (deltaY > 0) return zoom < hi - 0.001 ? "app.zoom_in" : "";
  return zoom > lo + 0.001 ? "app.zoom_out" : "";
}
// zoomWheelHandler: the wheel handler every root of the cockpit carries, so Ctrl plus wheel zooms the whole cockpit.
// The deltas are gathered (run B43): one step per notch (a line delta of 1) or per 120 px of pixel delta, at most one
// step per 100 ms, and a turn of the wheel the other way starts a new count. The count lives outside the handler, keyed
// by getSettings, because a render makes a new handler. nowFn is the clock; a test passes its own.
const zoomGathers = new Map();
function zoomWheelHandler(getSettings, range, runCmd, nowFn) {
  const clock = nowFn || (() => Date.now());
  let g = zoomGathers.get(getSettings);
  if (!g) { g = { sum: 0, lastMs: -1e9 }; zoomGathers.set(getSettings, g); }
  return (e, cx) => {
    if (!(e.modifiers && e.modifiers.control)) return;
    const lines = e.delta_lines ? Number(e.delta_lines.y) : 0;
    const dy = lines ? lines * 120 : (e.delta ? Number(e.delta.y) || 0 : 0);
    if (!dy) return;
    cx.stop_propagation();
    if (g.sum !== 0 && (g.sum > 0) !== (dy > 0)) g.sum = 0;
    g.sum += dy;
    if (Math.abs(g.sum) < 120) return;
    const dir = g.sum > 0 ? 1 : -1;
    g.sum = 0;
    const now = clock();
    if (now - g.lastMs < 100) return;
    let z = 1;
    try { z = Number((getSettings() || {}).zoom); } catch (err) { z = 1; }
    const c = zoomStepCommand(dir, true, z > 0 ? z : 1, range);
    if (c) {
      g.lastMs = now;
      runCmd(c);
    }
  };
}
function tint(colour, alpha, fallback) {
  return /^#[0-9a-fA-F]{6}$/.test(colour || "") ? colour + alpha : fallback;
}
function moreBelow(handle, pitch) {
  if (!handle || !(pitch > 0)) return "";
  let left = 0;
  try { left = handle.content_size().height - handle.offset().y - handle.viewport_size().height; } catch (e) { return ""; }
  if (!(left > 1)) return "";
  return "{n} more below".replace("{n}", String(Math.ceil(left / pitch)));
}

// readingMark (run B44): a small mark that moves next to the words "reading <source>" while a read is open. It moves by
// opacity only, which reduced motion keeps (DESIGN.md, Motion); with reduced motion on it stands still. It sits beside
// the words and never over a whole section (DESIGN.md, never list). The caller passes its motion flag (this.motion).
function isReading(text) { return /^reading\b/i.test(String(text || "")); }
function readingMark(colour, motion) {
  return div().w(6).h(6).flex_none().rounded(3).bg(colour)
    .when(!motion, (el) => el.opacity(0.6))
    // this.motion, passed in
    .when(motion, (el) => el.opacity(0.25).loop("opacity", { from: 0.25, to: 1, period: 900, easing: "ease-out" }));
}
function readingText(text, colour, motion) {
  return isReading(text) ? h_flex().gap(6).items_center().child(readingMark(colour, motion)).child(String(text)) : text;
}

export default class Rules extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "rules";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    this.selected = "";
    this.strip = { phase: "empty", verb: "", id: "", title: "", text: "", ok: true };
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    this.focus = cx.focus_handle();
    for (let i = 0; i < MAX_ROWS + 4; i++) this.fhPool.push(cx.focus_handle());
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      await this.maybeRun(true);
      cx2.notify();
      if (checking()) return;
      this.startTimer(cx2);
    });
  }

  async loadStatic() {
    const r = await readText(appHome() + "/mods/rules/rules.json");
    this.rules = r.text ? parseJson(r.text) : null;
    const t = await readText(appHome() + "/tokens/znd.json");
    const tf = t.text ? parseJson(t.text) : null;
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
  }

  cur() {
    return shared(SLOT) || { doc: null, err: "", atMs: 0, endMs: 0, running: false };
  }

  // maybeRun: one `znd rules --json` run at a time for both views, kept in the shared slot. force runs it
  // when the view opens, even when the last run is younger than rerun_after_ms.
  async maybeRun(force) {
    if (!this.rules) return;
    const st = this.cur();
    if (st.running) return;
    if (!force && !runDue(this.rules, st, Date.now())) return;
    setShared(SLOT, Object.assign({}, st, { running: true }));
    const res = await znd(this.rules);
    setShared(SLOT, nextSlot(this.rules, st, res, Date.now()));
  }

  // Redraw: on opening, then 60 s after the last run ended. A 5 s timer only decides whether a run is due
  // (timers are for data only, DOCUMENTED). A hidden window skips the tick.
  startTimer(cx) {
    cx.timer.every(this.rules.tick_ms, (cx2) => {
      const w = window();
      if (w && w.visible === false) return;
      if (!this.wasShown) return; // no view of this mod shows: no run (run B26)
      cx2.spawn(async (cx3) => {
        if (!this.tokensOk) await this.loadStatic();
        await this.maybeRun(false);
        cx3.notify();
      });
    });
  }

  tok(name) {
    const t = theme();
    const themeName = this.tokens[name];
    if (!themeName || !t[themeName]) {
      if (!this.missingTokens[name]) {
        this.missingTokens[name] = true;
        console.log("znd token missing: " + name);
      }
      return t.foreground;
    }
    return t[themeName];
  }

  fh(id) {
    this.fhSeen[id] = true;
    if (!this.fhs[id]) this.fhs[id] = this.fhPool.pop() || this.focus;
    return this.fhs[id];
  }

  fhRelease() {
    const seen = this.fhSeen;
    this.fhSeen = {};
    for (const id of Object.keys(this.fhs)) {
      if (seen[id]) continue;
      if (this.fhs[id] !== this.focus) this.fhPool.push(this.fhs[id]);
      delete this.fhs[id];
    }
  }

  list() {
    const doc = this.cur().doc;
    return doc ? sortRules(doc.rules) : [];
  }

  selectRule(id, cx) {
    // A change that waits for Confirm belongs to the row it was asked for.
    if (id !== this.selected && this.strip.phase !== "empty") this.cancelSwitch(cx);
    this.selected = id;
    this.focus.focus();
    cx.notify();
  }

  // pressSwitch: Disable or Enable on the selected rule. The dry run shows the change as a snippet; nothing is
  // written until Confirm.
  pressSwitch(verb, rule, cx) {
    const info = switchInfo(this.rules, rule, false);
    if (info.kind !== "buttons" || !info[verb].on) return;
    const title = fill(this.rules.words.switch_title, { verb: verb === "enable" ? this.rules.words.enable : this.rules.words.disable, id: rule.id });
    const mine = { phase: "dry-running", verb: verb, id: rule.id, title: title, text: "", ok: true };
    this.strip = mine;
    cx.notify();
    cx.spawn(async (cx2) => {
      const res = await zndSwitch(this.rules, verb, rule.id, "--dry-run");
      // A row picked, Cancel or Escape while the dry run ran replaced the strip: its reply is dropped.
      if (this.strip !== mine) return;
      const r = switchResult(this.rules, res);
      this.strip = { phase: r.ok ? "dry" : "done", verb: verb, id: rule.id, title: title, text: r.text, ok: r.ok };
      cx2.notify();
    });
  }

  // confirmSwitch: run the shown change with --yes, then read the rules again.
  confirmSwitch(cx) {
    const st = this.strip;
    if (st.phase !== "dry") return;
    const mine = Object.assign({}, st, { phase: "running" });
    this.strip = mine;
    cx.notify();
    cx.spawn(async (cx2) => {
      const res = await zndSwitch(this.rules, st.verb, st.id, "--yes");
      const r = switchResult(this.rules, res);
      // The change was written or refused either way. The result shows only while the strip is still this one.
      if (this.strip === mine) this.strip = { phase: "done", verb: st.verb, id: st.id, title: st.title, text: r.text, ok: r.ok };
      cx2.notify();
      if (r.ok) {
        await this.maybeRun(true);
        cx2.notify();
      }
    });
  }

  // cancelSwitch: drop the shown change. Nothing was written.
  cancelSwitch(cx) {
    this.strip = { phase: "empty", verb: "", id: "", title: "", text: "", ok: true };
    cx.notify();
  }

  // openSource opens the source file of the selected rule in the viewer. It runs nothing and writes nothing.
  openSource(rule) {
    const s = openSource(this.rules, rule);
    if (!s.on) return;
    this.openInViewer("znd-viewer", s.path);
  }

  // openInViewer: show Terminals first when a centre view covers them, then open the viewer beside a terminal.
  openInViewer(mod, file) {
    const p = viewerSteps(shared("znd.view"));
    setShared("znd.view.before", p.before);
    if (p.terminals) {
      setShared("znd.view", "terminals");
      run("layout.select", { stack: "body", child: "cockpit" });
      run("layout.select", { stack: "centre", child: "terminals" });
    }
    run("pane.split", { direction: "right", mod: mod, props: { file: file } });
  }

  focusTerminal() {
    const f = focused();
    let address = f && f.terminal ? f.terminal : null;
    if (!address) {
      const sp = (spaces() || []).find((s) => s.active);
      const tab = sp ? (sp.tabs || []).find((tb) => tb.active) : null;
      const pane = tab ? (panes() || []).find((p) => p.tab === tab.id && p.terminal) : null;
      address = pane ? pane.terminal : null;
    }
    if (address) run("pane.focus", { terminal: address });
  }

  // back: the view before the full Rules view, else Terminals.
  back() {
    const v = String(shared("znd.view.before") || "terminals");
    const child = v !== "rules" && ["terminals", "settings", "burn", "git", "skills", "machine", "files", "run", "world"].indexOf(v) >= 0 ? v : "terminals";
    setShared("znd.view", child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
    if (child === "terminals") this.focusTerminal();
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    // A run starts when the view opens, not only when the mod loads (a run in flight makes this a no-op).
    const vo = viewOpened(this.kind, String(shared("znd.view") || "terminals"), this.wasShown, String(shared("znd.panel") || ""));
    this.wasShown = vo.shown;
    if (vo.open) cx.spawn(async (cx2) => { await this.maybeRun(true); cx2.notify(); });
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    return this.kind === "panel" ? this.renderCompact(cx) : this.renderFull(cx);
  }

  renderNoTokens() {
    const t = theme();
    if (!this.tokensRead) return h_flex().size_full().bg(t.surface);
    const path = appHome() + "/tokens/znd.json";
    return h_flex().size_full().items_center().px(8).bg(t.surface)
      .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(path).child("The ZND token file is missing: " + path));
  }

  // ui: what people read, cond: a list title, mono: a number, an age, a count or a state word (run B43).
  ui(el, size, colour) {
    return textUi(el, this.rules.style, size, this.tok(colour));
  }

  cond(el, size, colour) {
    return textCond(el, this.rules.style, size, this.tok(colour));
  }

  mono(el, size, colour) {
    return textMono(el, this.rules.style, size, this.tok(colour));
  }

  label(text, colour) {
    const s = this.rules.style;
    return textMono(div().flex_none(), s, s.label.size, this.tok(colour || s.label.colour)).child(String(text).toUpperCase());
  }

  // button: the five looks of UI rule 19 (default, hover, pressed, focus ring, off). An off button shows
  // its reason on hover and still takes the keyboard focus.
  button(id, label, onClick, enabled, other, offTip) {
    const on = enabled !== false;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    const accent = this.tok("accent");
    const fill = tint(accent, "26", this.tok("surface_hover"));
    return div().id(id).h(b.h).min_w(b.min_w).px(b.pad_x).flex().items_center().justify_center().flex_none().rounded(b.radius).track_focus(this.fh(id))
      .border_1().border_color(other ? this.tok(o.line_colour) : accent)
      .when(!other, (el) => el.bg(fill))
      .when(!on, (el) => el.opacity(this.rules.button_off_opacity))
      .when(true, (el) => textUi(el, this.rules.style, b.size, other ? this.tok(o.text) : accent))
      .focus((s) => s.border_2().border_color(this.tok("text")))
      .when(!on && !!offTip, (el) => el.tooltip(offTip))
      .when(on, (el) => el
        .hover((s) => s.bg(other ? this.tok("surface_hover") : tint(accent, "40", this.tok("surface_hover"))))
        .active((s) => s.bg(other ? this.tok("surface_selected") : tint(accent, "59", this.tok("surface_selected"))))
        .on_click((e, cx) => onClick(e, cx))
        .on_key_down((e, cx) => {
          if (e.keystroke === "enter" || e.keystroke === "space") {
            cx.stop_propagation();
            onClick(e, cx);
          }
        }))
      .child(label);
  }

  // What the panel has to say instead of rules: reading, an error, a problem with rules.json, or no rules.
  // Plain words (rule 20): the source and what is missing.
  notice() {
    return noticeOf(this.rules, this.cur());
  }

  // renderCompact: the compact panel of the cockpit. Three children of whole grid rows (gridPlan): the label
  // row, one card with the count line and at most max_rules rules of two rows each, the foot line.
  renderCompact(cx) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const st = this.cur();
    const plan = gridPlan(r, compactRows(r, st.doc ? st.doc.rules.length : 0));
    const age = st.atMs ? sourceLine(r, (Date.now() - st.atMs) / 1000) : "";
    const head = h_flex().h(plan[0].height).items_center().gap(8)
      .child(this.label(w.panel_label, "accent")).child(div().flex_1())
      .child(headState(age, age + (st.atMs ? " | " + fmtExact(st.atMs) : ""), (el) => this.mono(el, 11, "text_muted"), (x) => x));
    const card = v_flex().id("rules-card").h(plan[1].height).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden();
    const note = this.notice();
    if (note) {
      card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(note.head), 13, note.token).child(readingText(note.head, this.tok("text_muted"), !this.rules.reduced_motion))));
      if (note.tail) card.child(this.ui(div().h(r.grid.row * 2).tooltip(note.tail), 11, "text_muted").child(note.tail));
    } else {
      const counts = st.doc.counts;
      const problem = reportProblem(r, st.doc);
      const line = problem || countLine(r, counts);
      card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(line), 13, problem ? "warn" : "text").child(line)));
      sortRules(st.doc.rules).slice(0, r.compact.max_rules).forEach((rule) => {
        const sentence = rule.sentence;
        const sub = guardText(r, rule) + " | " + catchesText(r, rule);
        card.child(h_flex().h(r.grid.row).items_center().gap(8)
          .child(this.ui(div().flex_1().truncate().tooltip(sentence), 13, "text").child(sentence))
          .child(this.mono(div().flex_none().tooltip(rule.state), 12, stateToken(r, rule.state)).child(stateMark(r, rule.state) + " " + stateWord(r, rule.state))));
        card.child(h_flex().h(r.grid.row).items_center()
          .child(this.ui(div().flex_1().truncate().tooltip(sub), 11, "text_muted").child(sub)));
      });
    }
    return v_flex().id("rules-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).child(head).child(card)
      .child(fitRow(plan[2].height, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_compact), 11, "text_muted").child(w.foot_compact)));
  }

  // renderFull: the full view, the shared layout of run B27: the head row (Back, the count line, the source and
  // age, Refresh), the body (the rule rows left, the detail of the selected rule right, each scrolling inside
  // itself) and the foot strip across the full width (Open source, or the one muted line when no rule is picked).
  renderFull(cx) {
    const r = this.rules;
    const w = r.words;
    const st = this.cur();
    const list = this.list();
    const note = this.notice();
    const count = st.doc ? countLine(r, st.doc.counts) : "";
    const age = st.atMs ? sourceLine(r, (Date.now() - st.atMs) / 1000) : "";
    const problem = st.doc ? reportProblem(r, st.doc) : "";
    const firstId = firstSelection(list.map((x) => x.id), this.selected);
    const sel = firstId ? list.find((x) => x.id === firstId) : null;
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    const head = [
      this.button("rules-back", w.back, () => this.back(), true, true),
      this.mono(div().flex_1().truncate().tooltip(count), 13, "text").child(count),
      this.mono(div().flex_none().tooltip(age + (st.atMs ? " | " + fmtExact(st.atMs) : "")), 12, "text_dim").child(age),
      this.button("rules-refresh", w.refresh, (e, cx2) => { cx2.spawn(async (cx3) => { await this.maybeRun(true); cx3.notify(); }); }, !st.running, true),
    ];
    let rows = [];
    if (problem) rows.push(this.ui(div().h(r.row_px).px(8).flex().items_center().truncate().tooltip(problem), 12, "warn").child(problem));
    if (note) {
      rows.push(this.ui(div().p(10).tooltip(note.head), 13, note.token).child(readingText(note.head, this.tok("text_muted"), !this.rules.reduced_motion)));
      rows.push(this.ui(div().px(10).tooltip(note.tail), 12, "text_muted").child(note.tail));
    } else {
      rows = rows.concat([this.renderColumns()]).concat(list.map((rule) => this.renderRow(rule, sel)));
    }
    return fullLayout(ui, r.grid, {
      id: "rules", head: head, list: rows, detail: this.renderDetail(sel), foot: this.renderFoot(sel, cx), footRows: r.foot_rows,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty), 11, "text_muted").child(w.foot_empty),
      listPx: listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW)), onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
      .on_mouse_down("back", () => this.back())
      .on_window_mouse_up("back", () => this.back())
      .on_key_down((e) => { if (e.keystroke === "escape" && this.strip.phase !== "empty") this.cancelSwitch(this.rcx); });
  }

  // renderFoot: the children of the foot strip. Nothing shows while no rule is picked (the layout draws its
  // muted line). For a rule: the button row (Disable and Enable only for a row znd marks switchable, then Open
  // source), a "switch by hand" line for a row this panel never switches, and below that the change that waits
  // for Confirm (the snippet of the dry run) or the result of the last run.
  renderFoot(sel, cx) {
    const r = this.rules;
    const w = r.words;
    if (!sel) return [];
    const s = openSource(r, sel);
    const shown = stripShown(this.strip, sel);
    const busy = !!shown && (shown.phase === "dry-running" || shown.phase === "running");
    const info = switchInfo(r, sel, busy);
    let row = h_flex().h(r.row_px).flex_none().gap(8).items_center();
    if (info.kind === "buttons") {
      row = row.child(this.button("rules-disable", w.disable, (e, cx2) => this.pressSwitch("disable", sel, cx2), info.disable.on, true, info.disable.reason))
        .child(this.button("rules-enable", w.enable, (e, cx2) => this.pressSwitch("enable", sel, cx2), info.enable.on, true, info.enable.reason));
    }
    row = row.child(this.button("rules-open-source", w.open_source, () => this.openSource(sel), s.on, false, s.reason));
    const kids = [row];
    if (info.kind === "hand") kids.push(this.ui(div().h(18).flex_none().truncate().tooltip(info.text), 12, "text_muted").child(info.text));
    const st = stripShown(this.strip, sel);
    if (info.kind !== "buttons" || !st || st.phase === "empty") return kids;
    kids.push(this.ui(div().h(18).flex_none().truncate().tooltip(st.title), 13, "text").child(st.title));
    if (busy) return kids.concat([this.ui(div().h(18).flex_none(), 12, "text_muted").child(w.switch_working)]);
    const text = st.text || "";
    const lines = st.phase === "dry" ? stripLines(text) : [text];
    for (const l of lines) kids.push(this.ui(div().h(18).flex_none().truncate().tooltip(text), 12, st.ok ? "text_muted" : "warn").child(l));
    if (st.phase === "dry") {
      kids.push(h_flex().h(r.row_px).flex_none().gap(8).items_center()
        .child(this.button("rules-confirm", w.confirm, (e, cx2) => this.confirmSwitch(cx2), true))
        .child(this.button("rules-cancel", w.cancel, (e, cx2) => this.cancelSwitch(cx2), true, true)));
    }
    return kids;
  }

  renderColumns() {
    const r = this.rules;
    const cell = (text, width) => {
      const d = this.ui(div(), 12, "text_dim").child(text);
      return width ? d.w(width) : d.flex_1();
    };
    const c = r.columns;
    return h_flex().h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"))
      .child(cell(c[0], 96)).child(cell(c[1]));
  }

  // renderRow: one dense row. The state is a mark and a word, so colour is never the only signal. A single
  // click selects the row, because the row feeds the button Open source (rule 13).
  renderRow(rule, sel) {
    const r = this.rules;
    const state = stateMark(r, rule.state) + " " + stateWord(r, rule.state);
    return h_flex().id("rules-row-" + rule.id).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("row-" + rule.id))
      .bg(sel && sel.id === rule.id ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .on_click((e, cx2) => this.selectRule(rule.id, cx2))
      .on_key_down((e, cx2) => {
        if (e.keystroke === "enter") this.selectRule(rule.id, cx2);
      })
      .child(this.ui(div().w(104).flex_none().tooltip(rule.state), 11, stateToken(r, rule.state)).child(state))
      .child(this.cond(div().flex_1().min_w(0).truncate(), 12, "text").tooltip(rule.sentence).child(rule.sentence));
  }

  // renderDetail: the children of the detail section. For the selected rule: the full sentence, the state, the
  // source file and line, each enforcer with found or not found, the wall line, the note and where the catches
  // were looked for. The button Open source is in the foot strip.
  renderDetail(rule) {
    const r = this.rules;
    const w = r.words;
    const box = [];
    if (!rule) return [this.ui(div().tooltip(w.detail_hover), 12, "text_dim").child(w.no_rule)];
    const line = (a, b, c) => h_flex().min_h(r.row_px).gap(8).items_start()
      .child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(a))
      .child(this.ui(div().flex_1().tooltip(b), 12, c || "text").child(b));
    box.push(this.ui(div().tooltip(rule.sentence), 13, "text").child(rule.sentence));
    box.push(line(w.label_state, stateMark(r, rule.state) + " " + stateWord(r, rule.state), stateToken(r, rule.state)));
    const src = rule.source ? rule.source + (rule.source_line ? ":" + rule.source_line : "") : w.no_source;
    box.push(line(w.label_source, src, rule.source ? "text" : "text_muted"));
    const wall = wallText(r, rule);
    if (wall) box.push(line("", wall, "text_muted"));
    if ((rule.guards || []).length === 0) box.push(line(w.label_guards, w.by_hand, "text_muted"));
    for (const g of (rule.guards || [])) {
      const text = g.match + " (" + g.scope + ", " + (g.found ? w.found : w.not_found) + ")";
      box.push(line(w.label_guards, text, g.found ? "text" : "warn").tooltip(g.where));
    }
    box.push(line("", w.found_note + " " + w.harness_note, "text_muted"));
    if (rule.note) box.push(line(w.label_note, rule.note, "text_muted"));
    box.push(line(w.label_catches, catchesText(r, rule), "text"));
    for (const l of logLines(r, this.cur().doc)) box.push(line("", l, "text_muted"));
    return box;
  }
}

// fitRow (run B47): one text row of a compact panel. The row is a flex container of fixed height and the width of
// its parent; the text child is flex_1, min_w(0) and truncate, so a long line cuts with an ellipsis and never
// pushes the dock wider.
function fitRow(height, child) {
  return h_flex().h(height).w_full().min_w(0).overflow_hidden().items_center().child(child);
}

// splitState: a head line as the part that may be cut (the source, the name) and the part that never is (the age, the
// counts, the next date). A line with neither mark is all state while it is short; a long one (an error sentence) may
// be cut as a whole, so it cannot push the panel wider.
function splitState(text) {
  const t = String(text || "");
  const max = 44;
  let at = t.indexOf(". ");
  if (at >= 0) at += 1;
  else if (t.indexOf(", read ") >= 0) at = t.indexOf(", read ") + 1;
  if (at > 0 && t.length - at - 1 <= max) return { name: t.slice(0, at), state: t.slice(at + 1) };
  return t.length <= max ? { name: "", state: t } : { name: t, state: "" };
}

// headState: that line in the head of a panel. On a narrow panel the name is cut, never the state (DESIGN.md, never
// list). paint sets the font and colour, show may wrap the words; the hover holds the whole line. One copy per mod.
function headState(text, tip, paint, show) {
  const p = splitState(text);
  return h_flex().min_w(0).items_center().gap(6)
    .when(!!p.name, (el) => el.child(paint(div().min_w(0).truncate().tooltip(tip)).child(show(p.name))))
    .when(!!p.state, (el) => el.child(paint(div().flex_none().tooltip(tip)).child(show(p.state))));
}
