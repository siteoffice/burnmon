// machine: the Herdr mod of the Machine and Lanes panel. One file, two views chosen by props.view: panel (the
// compact panel in the panel column of the cockpit) and machine (the full view in the centre stack).
//
// It runs two read commands, `znd machine --json` and `znd machine --json --full`, and draws the documents:
// one verdict (is the machine the problem), the checks with a verdict word each, and the lanes that hold the
// machine (night lanes, test runs, headless browsers). The panel only shows. Show fix and Show stop open the
// text of a snippet in the viewer of Herdr; they never run it. No button acts, so there is no confirm and no
// audit line. The mod runs only `znd` and writes no file.
//
// The pure rules sit at the top as plain functions (verdictWord, sortChecks, mergeChecks, worstOf, headline,
// runDue, nextSlot, the error words, gridPlan); the Go tests run them in node. The class below only draws and
// calls them. Words, limits and the argument lists live in rules.json. The mod never reads a command line or a
// wall term: znd prints a private lane with its wall name only, and the mod shows "private lane" for it.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, exec, readTextFile, checking, theme, run, props, shared, setShared, spaces, panes, focused, window, settings, fonts } from "herdr";

// The shared slot: the last quick and the last full report, both views read it, with the run bookkeeping.
const SLOT = "znd.machine.state";
const PROGRAM = "znd";
// LANE_BAR_COLOUR: the colour name of the lane bars in the lane detail (a named const keeps the save scan quiet).
const LANE_BAR_COLOUR = "state_working";
const MAX_ROWS = 220;
// One focus handle per listed row and one per button, so Tab reaches every row (a row past the pool would
// share the root handle).
const FOCUS_HANDLES = MAX_ROWS + 6;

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

// verdictWord, verdictMark and verdictToken: a verdict is a word with a mark in a colour of the theme. The
// words are the ones of internal\statewords (rule 15); a verdict with no entry keeps its name.
function verdictWord(rules, verdict) {
  return rules.verdict_words[verdict] || rules.kind_words[verdict] || verdict;
}

function verdictMark(rules, verdict) {
  return rules.marks[rules.verdict_marks[verdict] || "round"];
}

function verdictToken(rules, verdict) {
  return rules.verdict_tokens[verdict] || "state_idle";
}

// rankOf: how bad a verdict is. "not measured" is below "ok": it never wins the verdict.
function rankOf(verdict) {
  const rank = { "critical": 3, "watch": 2, "ok": 1, "not measured": 0 };
  return verdict in rank ? rank[verdict] : 0;
}

// orderOf: the place of a check in the order of the spec (W1 to W10, then D1 to D6).
function orderOf(rules, id) {
  const i = rules.order.indexOf(id);
  return i < 0 ? rules.order.length : i;
}

// sortChecks: critical, then watch, then ok, then not measured; ties keep the order of the spec. It returns
// a new list.
function sortChecks(rules, list) {
  return list.slice().sort((a, b) => {
    if (rankOf(a.verdict) !== rankOf(b.verdict)) return rankOf(b.verdict) - rankOf(a.verdict);
    return orderOf(rules, a.id) - orderOf(rules, b.id);
  });
}

// sortLanes: the most cores first; ties by the order given. It returns a new list.
function sortLanes(lanes) {
  return lanes.map((l, i) => ({ l: l, i: i })).sort((a, b) => {
    if ((a.l.cpu_cores || 0) !== (b.l.cpu_cores || 0)) return (b.l.cpu_cores || 0) - (a.l.cpu_cores || 0);
    return a.i - b.i;
  }).map((x) => x.l);
}

// mergeChecks: the checks the panel shows. The fast checks come from the quick report, the slow ones
// (rules.slow_checks) from the full report; without a full report the quick report's placeholders stay. A
// check the full report leaves out (W10 with one GPU) does not show. The result is in the order of the spec.
function mergeChecks(rules, quick, full) {
  const q = quick && Array.isArray(quick.checks) ? quick.checks : [];
  const f = full && Array.isArray(full.checks) ? full.checks : [];
  const slow = (c) => rules.slow_checks.indexOf(c.id) >= 0;
  const fast = (q.length ? q : f).filter((c) => !slow(c));
  const slowList = (full ? f : q).filter((c) => slow(c));
  return fast.concat(slowList).sort((a, b) => orderOf(rules, a.id) - orderOf(rules, b.id));
}

// worstOf: the verdict of the merged checks: the worst wins, ties go to the first check of the order; no
// measured check gives "not measured", never "ok".
function worstOf(rules, checks) {
  let best = null;
  for (const c of checks) {
    if (rankOf(c.verdict) === 0) continue;
    if (!best || rankOf(c.verdict) > rankOf(best.verdict) || (rankOf(c.verdict) === rankOf(best.verdict) && orderOf(rules, c.id) < orderOf(rules, best.id))) best = c;
  }
  if (!best) return { verdict: "not measured", worst: "" };
  return { verdict: best.verdict, worst: rankOf(best.verdict) > 1 ? best.id : "" };
}

function numText(v) {
  const n = Number(v) || 0;
  return Number.isInteger(n) ? String(n) : String(Math.round(n * 10) / 10);
}

// coresText: cores of a lane with two decimals ("1.25"), because a lane's load is small.
function coresText(v) {
  return String(Math.round((Number(v) || 0) * 100) / 100);
}

// valueText: the value of a check with its unit; a check not measured reads "-"; the state checks show their
// detail.
function valueText(rules, check) {
  if (check.verdict === "not measured") return rules.words.no_value;
  if (rules.text_value.indexOf(check.id) >= 0) return check.detail || rules.words.no_value;
  return numText(check.value) + " " + check.unit;
}

// lineText: the two lines of a check in plain words; a check with no number has none.
function lineText(rules, check) {
  if (rules.no_line.indexOf(check.id) >= 0) return "";
  const kind = rules.lower_worse.indexOf(check.id) >= 0 ? "line_under" : rules.inclusive.indexOf(check.id) >= 0 ? "line_from" : "line_above";
  return fill(rules.words[kind], { watch: numText(check.threshold_watch), critical: numText(check.threshold_critical) });
}

// barModel: the bar of a check: its value against its lines. The scale is the larger of 1.25 times the line that
// matters (the fail line, or the watch line when lower is worse) and 1.05 times the value, so the marks stay
// inside the bar. fill, watch and fail are percents of the bar. A state check and a check not measured draw no
// bar. The word and the token come from the verdict (rule A6: the state word sits beside the bar).
function barModel(rules, check) {
  if (check.verdict === "not measured" || rules.no_line.indexOf(check.id) >= 0) return { on: false };
  const lowerWorse = rules.lower_worse.indexOf(check.id) >= 0;
  const watch = Number(check.threshold_watch) || 0;
  const fail = Number(check.threshold_critical) || 0;
  const value = Number(check.value) || 0;
  const line = lowerWorse ? watch : fail;
  const scale = Math.max(line * 1.25, value * 1.05);
  if (!(scale > 0)) return { on: false };
  const pct = (v) => Math.round(Math.min(100, (v / scale) * 100) * 10) / 10;
  return { on: true, fill: pct(value), watch: pct(watch), fail: pct(fail), word: verdictWord(rules, check.verdict), token: verdictToken(rules, check.verdict) };
}

// shortValue: the value against its limit for the list row ("12.7/7"); the limit is the fail line, or the watch
// line when lower is worse. A check with no bar reads "-". The bar itself sits in the detail.
function shortValue(rules, check) {
  if (!barModel(rules, check).on) return rules.words.no_value;
  const line = rules.lower_worse.indexOf(check.id) >= 0 ? check.threshold_watch : check.threshold_critical;
  return numText(check.value) + "/" + numText(line);
}

// valueCellPx: the width of the value cell of the checks list: wide enough for the longest value against its limit
// on one line ("139.3/150"), never less than the least cell. A value that wraps onto two lines breaks the dense row.
function valueCellPx(rules, checks) {
  let chars = 0;
  for (const c of checks || []) chars = Math.max(chars, shortValue(rules, c).length);
  return Math.max(rules.value_cell_min_px, Math.ceil(chars * rules.value_char_px) + 4);
}

// laneBarModel: the pair of bars of a lane, CPU cores and memory, each scaled to the biggest lane of the list
// (at least 1 core and 100 MB, so a small machine load never fills a bar). chosen by lane A, for the gate: a
// lane has no line of its own, so its bars compare lanes.
function laneBarModel(rules, lane, lanes) {
  let maxCpu = 1;
  let maxMem = 100;
  for (const l of lanes) {
    maxCpu = Math.max(maxCpu, Number(l.cpu_cores) || 0);
    maxMem = Math.max(maxMem, Number(l.mem_mb) || 0);
  }
  const pct = (v, max) => Math.round(Math.min(100, ((Number(v) || 0) / max) * 100) * 10) / 10;
  return {
    cpu: { pct: pct(lane.cpu_cores, maxCpu), text: coresText(lane.cpu_cores) + " cores" },
    mem: { pct: pct(lane.mem_mb, maxMem), text: numText(lane.mem_mb) + " MB" },
  };
}

// worstBars: the n worst checks that draw a bar, the worst verdict first, ties in the order of the spec. The
// compact panel shows these.
function worstBars(rules, checks, n) {
  return checks.filter((c) => barModel(rules, c).on).sort((a, b) => rankOf(b.verdict) - rankOf(a.verdict) || orderOf(rules, a.id) - orderOf(rules, b.id)).slice(0, n);
}

// headline: the worst check in one sentence, or the plain words when nothing is over its line or nothing
// could be read.
function headline(rules, checks, wv) {
  const w = rules.words;
  if (wv.verdict === "not measured") return w.headline_none;
  const c = checks.find((x) => x.id === wv.worst);
  if (!c) return w.headline_ok;
  return fill(w.headline_row, { name: c.name, value: valueText(rules, c), verdict: verdictWord(rules, c.verdict) });
}

// laneName: the label of a lane, "private lane" for a wall lane, else its kind (a test run has no label).
function laneName(rules, lane) {
  if (lane.private) return lane.hidden ? rules.words.name_hidden : rules.words.private;
  return lane.label || lane.kind;
}

function checkKey(check) {
  return "check|" + check.id;
}

function laneKey(lane) {
  return "lane|" + lane.pid + "|" + lane.started_at;
}

// allOk: true when there is a check, none is off and no lane runs; the list then says "All checks ok" (run B40).
function allOk(checks, lanes) {
  const list = checks || [];
  return list.length > 0 && list.every((c) => c.verdict === "ok") && (lanes || []).length === 0;
}

function pickCheck(list, key) {
  return list.find((c) => checkKey(c) === key) || list[0] || null;
}

function pickLane(list, key) {
  return list.find((l) => laneKey(l) === key) || list[0] || null;
}

// showFix and showStop: whether the button is on, the hover when it is off (rule 19), and the text and the
// title for the viewer. A snippet is text for a hand step; nothing runs it.
function showFix(rules, check, doc) {
  const w = rules.words;
  if (!check) return { on: false, reason: w.no_pick, text: "", title: "" };
  const text = check.fix_snippet_id && doc && doc.snippets ? doc.snippets[check.fix_snippet_id] : "";
  if (!text) return { on: false, reason: w.no_fix, text: "", title: "" };
  return { on: true, reason: "", text: text, title: "Fix " + check.id };
}

function showStop(rules, lane) {
  const w = rules.words;
  if (!lane) return { on: false, reason: w.no_pick, text: "", title: "" };
  if (!lane.stop_snippet) return { on: false, reason: w.no_stop, text: "", title: "" };
  return { on: true, reason: "", text: lane.stop_snippet, title: "Stop lane " + lane.pid };
}

// viewerProps: the props of the viewer for a snippet: its text and a title, not a file (a snippet is not one).
function viewerProps(text, title) {
  return { text: text, title: title };
}

// sourceLine: the source of the data in plain words (rule 20): the quick read and the slow checks.
function sourceLine(rules, quick, full, nowMs) {
  const w = rules.words;
  const ago = (s) => fmtAge(rules, (nowMs - s.atMs) / 1000);
  // A failed full run is named: with an older report beside its age, without one instead of "not read yet".
  let slow = w.slow_none;
  if (full && full.doc) slow = full.err ? fill(w.slow_ago_failed, { age: ago(full), err: full.err }) : fill(w.slow_ago, { age: ago(full) });
  else if (full && full.err) slow = fill(w.slow_failed, { err: full.err });
  return fill(w.source, { age: quick && quick.doc ? ago(quick) : "-", slow: slow });
}

// parseReport: the document of znd machine --json, or the reason it cannot be read.
function parseReport(rules, text) {
  if (!String(text || "").trim()) return { doc: null, err: rules.words.no_output };
  let doc = null;
  try {
    doc = JSON.parse(text);
  } catch (e) {
    return { doc: null, err: rules.words.bad_output };
  }
  if (!doc || !Array.isArray(doc.checks) || !Array.isArray(doc.lanes)) return { doc: null, err: rules.words.bad_output };
  // znd could not read the rules: a private lane reads "name hidden".
  if (doc.walls_error) doc.lanes.forEach((l) => { l.hidden = true; });
  return { doc: doc, err: "" };
}

// rejectedText: a refused start in plain words plus the first error line (a timeout is not "not found").
function rejectedText(rules, stderr) {
  const w = rules.words;
  const s = String(stderr || "");
  const words = /time(d)? ?out/i.test(s) ? w.timeout : /not found|no such file|cannot find|not installed/i.test(s) ? w.no_znd : w.znd_failed;
  const line = firstLine(s);
  return words + (line ? ": " + line : "");
}

// errorText: the one line for a non-zero exit of znd machine.
function errorText(rules, res) {
  const t = rules.exit_text;
  const line = firstLine(res.stderr);
  if (res.code === 1) return t["1"] + (line ? ": " + line : "");
  if (res.code === 2) return t["2"] + (line ? ": " + line : "");
  return fill(t.other, { code: res.code }) + (line ? ": " + line : "");
}

// runDue: a run of one kind starts when the view opens, then once the last run of that kind ended 60 s ago
// (quick) or 10 minutes ago (full), and never two of a kind at once. st is the slot of that kind.
function runDue(rules, kind, st, nowMs) {
  if (!st) return true;
  if (st.running) return false;
  if (!st.endMs) return true;
  return nowMs - st.endMs >= (kind === "full" ? rules.rerun_full_ms : rules.rerun_quick_ms);
}

// nextSlot: the slot of one kind after a run. A good run replaces the report and the age. A failed run keeps
// the last good report and its age, so old data never looks fresh, and sets the error; endMs still moves so
// the rerun spacing holds.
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

// noticeOf: what the panel says instead of checks: an error first (also when an old report is held), then
// reading. null when the checks show. state is the shared slot { quick, full }.
function noticeOf(rules, state) {
  const w = rules.words;
  const q = state ? state.quick : null;
  // The PATH sentence fits only a znd that was not found; an exit or a timeout has its own words in the head.
  // An error shows the five-state words: the heading, the reason, and the to-do only when znd was not found.
  if (q && q.err) return { head: rules.view_words.error, tail: String(q.err).indexOf(w.no_znd) === 0 ? q.err + " | " + rules.view_words.error_todo : q.err, token: "warn" };
  if (!q || !q.doc) return { head: fill(rules.view_words.loading, { source: "znd machine" }), tail: w.needs, token: "text_muted" };
  return null;
}

// viewerSteps: what runs before pane.split opens the viewer. The viewer opens beside a terminal, so while a
// centre view covers the terminals the mod shows Terminals first and keeps that view in znd.view.before, so
// Back returns to it (run B26, step 8). Each mod holds its copy of this function: a mod cannot call another.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
}

// viewOpened: whether this block's view shows now, and whether it just opened (it did not show at the last
// render). The compact panel shows while znd.panel is machine; the full view shows while znd.view is machine.
function viewOpened(kind, view, wasShown, panel) {
  const shown = kind === "panel" ? panel === "machine" : view === "machine";
  return { shown: shown, open: shown && !wasShown };
}

// gridH: the height of n whole grid rows (n rows and n-1 gaps).
function gridH(rules, n) {
  return n * rules.grid.row + Math.max(0, n - 1) * rules.grid.gap;
}

// gridPlan: the compact panel as children of whole grid rows. Each child is {rows, top, height}.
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

// compactRows: the row count of each child of the compact panel: the label row, one card (the verdict line,
// at most max_checks checks, the lanes line, at most max_lanes lanes), the foot line. The card has a fixed size.
function compactRows(rules, n) {
  return [1, rules.compact.card_rows, 1];
}

// laneCount: "7 lanes", "1 lane", or the empty state.
function laneCount(rules, doc) {
  const n = (doc && doc.lane_total) || 0;
  if (n === 0) return rules.words.no_lanes;
  return n === 1 ? rules.words.lanes_one : fill(rules.words.lanes_n, { n: n });
}

function compactLane(rules, lane) {
  return fill(rules.words.compact_lane, { kind: verdictWord(rules, lane.kind), label: laneName(rules, lane), cores: coresText(lane.cpu_cores) });
}

function compactCheck(rules, check) {
  return fill(rules.words.compact_check, { id: check.id, name: check.name, value: valueText(rules, check) });
}

// checkDetail: the rows of the detail for one check, each [label, text, colour token].
function checkDetail(rules, check) {
  const w = rules.words;
  const out = [];
  out.push([w.label_name, check.id + " " + check.name, "text"]);
  out.push([w.label_verdict, verdictMark(rules, check.verdict) + " " + verdictWord(rules, check.verdict), verdictToken(rules, check.verdict)]);
  out.push([w.label_value, valueText(rules, check), "text"]);
  const line = lineText(rules, check);
  if (line) out.push([w.label_line, line, "text_muted"]);
  out.push([w.label_source, check.source || "", "text_muted"]);
  if (check.detail) out.push([w.label_detail, check.detail, "text_muted"]);
  if (check.fix_snippet_id) out.push(["", w.fix_note, "text_muted"]);
  return out;
}

// laneDetail: the rows of the detail for one lane. A private lane has its wall name and no label.
function laneDetail(rules, lane) {
  const w = rules.words;
  const out = [];
  out.push([w.label_name, laneName(rules, lane), "text"]);
  if (lane.private && lane.wall) out.push(["", fill(w.wall, { wall: lane.wall }), "text_muted"]);
  out.push([w.label_kind, verdictWord(rules, lane.kind), "text"]);
  out.push([w.label_verdict, verdictMark(rules, lane.verdict) + " " + verdictWord(rules, lane.verdict), verdictToken(rules, lane.verdict)]);
  out.push([w.label_owner, lane.owner, "text"]);
  out.push([w.label_pid, String(lane.pid), "text"]);
  out.push([w.label_started, lane.started_at ? fmtExact(Date.parse(lane.started_at)) : w.no_value, "text"]);
  out.push([w.label_cpu, fill(w.cores, { n: coresText(lane.cpu_cores) }), "text"]);
  out.push([w.label_mem, fill(w.mem, { n: numText(lane.mem_mb) }), "text"]);
  out.push(["", w.stop_note, "text_muted"]);
  return out;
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

// znd is the only place a program starts: the program znd with one of the two fixed argument lists of
// rules.json. While herdr-app check loads the mod nothing starts. The program runs by its bare name, so Herdr
// must have started with znd on its PATH; otherwise the run is "program not found" and the panel says so.
async function znd(rules, kind) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  const argv = kind === "full" ? rules.argv_full : rules.argv_quick;
  const timeout = kind === "full" ? rules.timeout_full_ms : rules.timeout_quick_ms;
  try {
    return await exec(PROGRAM, argv, { timeout: timeout });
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

export default class Machine extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "machine";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    this.selCheck = "";
    this.selLane = "";
    this.detailOf = "check";
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    this.focus = cx.focus_handle();
    for (let i = 0; i < FOCUS_HANDLES; i++) this.fhPool.push(cx.focus_handle());
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      cx2.notify();
      if (checking()) return;
      this.startTimer(cx2);
    });
  }

  async loadStatic() {
    const r = await readText(appHome() + "/mods/machine/rules.json");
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
    return shared(SLOT) || { quick: null, full: null };
  }

  // maybeRun: one run of a kind at a time for both views, kept in the shared slot. force runs it when the view
  // opens, even when the last run of that kind is younger than its spacing.
  async maybeRun(kind, force) {
    if (!this.rules) return;
    const st = this.cur();
    const slot = st[kind];
    if (slot && slot.running) return;
    if (!force && !runDue(this.rules, kind, slot, Date.now())) return;
    setShared(SLOT, Object.assign({}, st, { [kind]: Object.assign({}, slot || { doc: null, err: "", atMs: 0, endMs: 0 }, { running: true }) }));
    const res = await znd(this.rules, kind);
    setShared(SLOT, Object.assign({}, this.cur(), { [kind]: nextSlot(this.rules, slot, res, Date.now()) }));
  }

  // runBoth: the quick run first, so the verdict shows soon, then the full run for the slow checks.
  async runBoth(force) {
    await this.maybeRun("quick", force);
    await this.maybeRun("full", force);
  }

  // Redraw: on opening, then 60 s (quick) and 10 min (full) after the last run of that kind ended. A 5 s timer
  // only decides whether a run is due (timers are for data only, DOCUMENTED). A hidden window skips the tick,
  // and so does a tick while no view of this mod shows (the on-demand rule: a panel reads only while it shows).
  startTimer(cx) {
    cx.timer.every(this.rules.tick_ms, (cx2) => {
      const w = window();
      if (w && w.visible === false) return;
      if (!this.wasShown) return;
      cx2.spawn(async (cx3) => {
        if (!this.tokensOk) await this.loadStatic();
        await this.runBoth(false);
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

  // The merged view of the two reports: the checks, the verdict, the lanes and the document that holds the
  // snippets (the freshest one that has them).
  merged() {
    const st = this.cur();
    const q = st.quick && st.quick.doc;
    const f = st.full && st.full.doc;
    const checks = mergeChecks(this.rules, q, f);
    const wv = worstOf(this.rules, checks);
    const laneDoc = q || f || { lanes: [], lane_total: 0 };
    const snippets = Object.assign({}, f && f.snippets, q && q.snippets);
    return { checks: sortChecks(this.rules, checks), wv: wv, lanes: sortLanes(laneDoc.lanes || []).slice(0, MAX_ROWS), laneDoc: laneDoc, doc: { snippets: snippets }, ready: !!(q || f) };
  }

  selectRow(kind, key, cx) {
    if (kind === "lane") this.selLane = key;
    else this.selCheck = key;
    this.detailOf = kind;
    this.focus.focus();
    cx.notify();
  }

  // openSnippet opens the text of a snippet in the viewer. It runs nothing and writes nothing.
  openSnippet(s) {
    if (!s.on) return;
    this.openInViewer("znd-viewer", s.text, s.title);
  }

  // copyFix: the fix snippet goes to the clipboard. A host with no clipboard call opens the snippet in the viewer.
  copyFix(s, cx) {
    if (!s.on) return;
    if (cx && typeof cx.write_to_clipboard === "function") cx.write_to_clipboard(s.text);
    else this.openSnippet(s);
  }

  // openInViewer: show Terminals first when a centre view covers them, then open the viewer beside a terminal.
  openInViewer(mod, text, title) {
    const p = viewerSteps(shared("znd.view"));
    setShared("znd.view.before", p.before);
    if (p.terminals) {
      setShared("znd.view", "terminals");
      run("layout.select", { stack: "body", child: "cockpit" });
      run("layout.select", { stack: "centre", child: "terminals" });
    }
    run("pane.split", { direction: "right", mod: mod, props: viewerProps(text, title) });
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

  // back: the view before the full Machine view, else Terminals.
  back() {
    const v = String(shared("znd.view.before") || "terminals");
    const child = v !== "machine" && ["terminals", "settings", "burn", "git", "rules", "skills", "files", "run", "world"].indexOf(v) >= 0 ? v : "terminals";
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
    if (vo.open) cx.spawn(async (cx2) => { await this.maybeRun("quick", true); cx2.notify(); await this.maybeRun("full", true); cx2.notify(); });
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

  // button: the five looks of UI rule 19 (default, hover, pressed, focus ring, off). An off button shows its
  // reason on hover and still takes the keyboard focus.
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

  verdictCell(verdict, width) {
    const r = this.rules;
    const d = this.mono(div().flex_none().tooltip(verdict), 12, verdictToken(r, verdict)).child(verdictMark(r, verdict) + " " + verdictWord(r, verdict));
    return width ? d.w(width) : d;
  }

  // bar: the track, the fill in the colour of the state and the two marks (watch and fail), w px wide. The marks
  // sit on the bar, not under it.
  bar(model, w, h) {
    const t = div().relative().w(w).h(h).flex_none().rounded(h / 2).bg(this.tok("line")).overflow_hidden();
    t.child(div().absolute().left(0).top(0).h(h).w(Math.max(1, Math.round((w * model.fill) / 100))).bg(this.tok(model.token)));
    for (const p of [model.watch, model.fail]) {
      t.child(div().absolute().left(Math.max(0, Math.round((w * p) / 100) - 1)).top(0).h(h).w(2).bg(this.tok("text")));
    }
    return t;
  }

  // renderCompact: the compact panel of the cockpit. Three children of whole grid rows (gridPlan): the label
  // row, one card (the verdict line, the worst checks, the lanes line and the heaviest lanes), the foot line.
  renderCompact(cx) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const m = this.merged();
    const st = this.cur();
    const plan = gridPlan(r, compactRows(r, m.checks.length));
    const age = m.ready ? sourceLine(r, st.quick, st.full, Date.now()) : "";
    const head = h_flex().h(plan[0].height).items_center().gap(8)
      .child(this.label(w.panel_label, "accent")).child(div().flex_1())
      .child(headState(age, age, (el) => this.mono(el, 11, "text_muted"), (x) => x));
    const card = v_flex().id("machine-card").h(plan[1].height).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden();
    const note = noticeOf(r, st);
    if (note) {
      card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(note.head), 13, note.token).child(readingText(note.head, this.tok("text_muted"), !this.rules.reduced_motion))));
      if (note.tail) card.child(this.ui(div().h(r.grid.row * 2).tooltip(note.tail), 11, "text_muted").child(note.tail));
    } else {
      const line = headline(r, m.checks, m.wv);
      card.child(h_flex().h(r.grid.row).items_center().gap(8)
        .child(this.verdictCell(m.wv.verdict))
        .child(this.ui(div().flex_1().truncate().tooltip(line), 12, "text").child(line)));
      worstBars(r, m.checks, r.compact.max_checks).forEach((c) => {
        const bm = barModel(r, c);
        card.child(h_flex().h(r.grid.row).items_center().gap(8)
          .child(this.cond(div().w(r.compact.name_px).flex_none().truncate().tooltip(compactCheck(r, c)), 12, "text").child(c.id + " " + c.name))
          .child(this.bar(bm, r.bar.w, r.bar.h))
          .child(this.mono(div().flex_none().tooltip(compactCheck(r, c)), 12, bm.token).child(bm.word)));
      });
      const count = laneCount(r, m.laneDoc);
      card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(count), 12, "text_muted").child(w.lanes_label + " | " + count)));
      m.lanes.slice(0, r.compact.max_lanes).forEach((l) => {
        const text = compactLane(r, l);
        card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(text), 12, "text").child(text)));
      });
    }
    return v_flex().id("machine-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).overflow_y_scrollbar().child(head).child(card)
      .when(!!m.laneDoc && !!m.laneDoc.walls_error, (el) => el.child(this.ui(div().tooltip(m.laneDoc.walls_error), 11, "warn").child(fill(w.names_hidden, { why: m.laneDoc.walls_error }))))
      .child(fitRow(plan[2].height, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_compact), 11, "text_muted").child(w.foot_compact)));
  }

  // renderFull: the full view, the shared layout of run B27: the head row (Back, the verdict with the counts, the
  // source and age, Refresh), the body (the verdict box, the checks as bars and the lanes as bar pairs on the
  // left; the detail of the selected row on the right; each scrolling inside itself) and the foot strip across
  // the full width (Show fix, Show stop).
  renderFull(cx) {
    const r = this.rules;
    const w = r.words;
    const st = this.cur();
    const m = this.merged();
    const note = noticeOf(r, st);
    const age = m.ready ? sourceLine(r, st.quick, st.full, Date.now()) : "";
    const firstKey = firstSelection(m.checks.map(checkKey), this.selCheck);
    const check = firstKey ? m.checks.find((c) => checkKey(c) === firstKey) : null;
    const lane = pickLane(m.lanes, this.selLane);
    const fix = showFix(r, check, m.doc);
    const showLane = this.detailOf === "lane" && lane;
    const stop = showStop(r, showLane ? lane : null);
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    const count = m.ready ? fill(w.full_count, { checks: m.checks.length, lanes: m.lanes.length }) : "";
    const head = [
      this.button("machine-back", w.back, () => this.back(), true, true),
      this.mono(div().flex_1().truncate().tooltip(count), 13, "text").child(count),
      this.mono(div().flex_none().truncate().tooltip(age + (st.quick && st.quick.atMs ? " | " + fmtExact(st.quick.atMs) : "")), 12, "text_dim").child(age),
      this.button("machine-refresh", w.refresh, (e, cx2) => { cx2.spawn(async (cx3) => { await this.maybeRun("quick", true); cx2.notify(); await this.maybeRun("full", true); cx3.notify(); }); }, !st.running, true, w.reading),
    ];
    let list;
    if (note) {
      list = [this.ui(div().p(10).truncate().tooltip(note.head), 13, note.token).child(readingText(note.head, this.tok("text_muted"), !this.rules.reduced_motion)),
        this.ui(div().px(10).truncate().tooltip(note.tail), 12, "text_muted").child(note.tail)];
    } else {
      const line = allOk(m.checks, m.lanes) ? r.view_words.empty : headline(r, m.checks, m.wv);
      list = [h_flex().h(r.row_px).px(8).gap(8).items_center().flex_none()
        .child(this.mono(div().flex_none(), 12, verdictToken(r, m.wv.verdict)).child(verdictMark(r, m.wv.verdict) + " " + verdictWord(r, m.wv.verdict)))
        .child(this.ui(div().flex_1().min_w(0).truncate().tooltip(line), 12, "text").child(line))]
        .concat(this.renderChecks(m.checks, check), this.renderLanes(m, lane));
    }
    if (m.laneDoc.walls_error) {
      list = [this.ui(div().p(10).tooltip(m.laneDoc.walls_error), 12, "warn").child(fill(w.names_hidden, { why: m.laneDoc.walls_error }))].concat(list);
    }
    return fullLayout(ui, r.grid, {
      id: "machine", head: head, list: list, detail: this.renderDetail(check, lane, m),
      foot: [h_flex().h(r.row_px).flex_none().gap(8).items_center()
        .child(this.button("machine-show-fix", w.show_fix, () => this.openSnippet(fix), fix.on, true, fix.reason))
        .child(this.button("machine-copy-fix", w.copy_fix, (e, cx2) => this.copyFix(fix, cx2), fix.on, false, fix.reason))
        .child(this.button("machine-show-stop", w.show_stop, () => this.openSnippet(stop), stop.on, true, stop.reason))],
      footRows: r.foot_rows,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty), 11, "text_muted").child(w.foot_empty),
      listPx: listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW)), onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
      .on_mouse_down("back", () => this.back())
      .on_window_mouse_up("back", () => this.back());
  }

  column(headText, cols) {
    const r = this.rules;
    const cell = (text, width) => {
      const d = this.ui(div(), 12, "text_dim").child(text);
      return width ? d.w(width) : d.flex_1();
    };
    const row = h_flex().h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"));
    cols.forEach((c) => row.child(cell(c[0], c[1])));
    return row;
  }

  // renderChecks: one dense row per check, the worst first. A single click selects the row, because the row
  // feeds the button Show fix (rule 13).
  renderChecks(checks, sel) {
    const r = this.rules;
    const c = r.checks_columns;
    const cell = valueCellPx(r, checks);
    const rows = checks.map((check) => {
      const key = checkKey(check);
      const selected = sel && checkKey(sel) === key && this.detailOf === "check";
      const value = valueText(r, check);
      return h_flex().id("machine-check-" + check.id).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("row-" + key))
        .bg(selected ? this.tok("surface_selected") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .on_click((e, cx2) => this.selectRow("check", key, cx2))
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter") this.selectRow("check", key, cx2);
        })
        .tooltip(lineText(r, check) ? value + " | " + lineText(r, check) : value)
        .child(this.mono(div().w(104).flex_none().tooltip(check.verdict), 11, verdictToken(r, check.verdict)).child(verdictMark(r, check.verdict) + " " + verdictWord(r, check.verdict)))
        .child(this.cond(div().flex_1().min_w(0).truncate(), 12, "text").child(check.id + " " + check.name))
        .child(this.mono(div().w(cell).flex_none().whitespace_nowrap().tooltip(value), 11, "text_muted").child(shortValue(r, check)));
    });
    return [this.column(c, [[c[0].toUpperCase(), 104], [c[1].toUpperCase()], [c[2].toUpperCase(), cell]])].concat(rows);
  }

  // renderLanes: one dense row per lane, the most cores first. The list scrolls inside itself.
  renderLanes(m, sel) {
    const r = this.rules;
    const w = r.words;
    const cols = r.lanes_columns;
    const head = this.column(cols, [[cols[0].toUpperCase(), 104], [cols[1].toUpperCase()], [cols[2].toUpperCase(), 44]]);
    const list = [];
    if (m.lanes.length === 0) {
      list.push(this.ui(div().p(10), 13, "text_muted").child(w.no_lanes));
    }
    m.lanes.forEach((l) => {
      const key = laneKey(l);
      const selected = sel && laneKey(sel) === key && this.detailOf === "lane";
      const name = laneName(r, l);
      const age = l.started_at ? fmtAge(r, (Date.now() - Date.parse(l.started_at)) / 1000) : "-";
      list.push(h_flex().id("machine-lane-" + key).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("row-" + key))
        .bg(selected ? this.tok("surface_selected") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .on_click((e, cx2) => this.selectRow("lane", key, cx2))
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter") this.selectRow("lane", key, cx2);
        })
        .tooltip(l.kind + " | " + l.owner + " | " + age)
        .child(this.mono(div().w(104).flex_none().tooltip(l.verdict), 11, verdictToken(r, l.verdict)).child(verdictMark(r, l.verdict) + " " + verdictWord(r, l.verdict)))
        .child(this.cond(div().flex_1().min_w(0).truncate(), 12, "text").child(name))
        .child(this.mono(div().w(44).flex_none().tooltip(l.started_at ? fmtExact(Date.parse(l.started_at)) : ""), 11, "text_muted").child(coresText(l.cpu_cores))));
    });
    return [head].concat(list);
  }

  // renderDetail: the children of the detail section. For the selected check or lane: its rows. Show fix and
  // Show stop sit in the foot strip.
  renderDetail(check, lane, m) {
    const r = this.rules;
    const w = r.words;
    const showLane = this.detailOf === "lane" && lane;
    const item = showLane ? lane : check;
    if (!item) return [this.ui(div().tooltip(w.detail_hover), 12, "text_dim").child(w.no_pick)];
    const rows = (showLane ? laneDetail(r, lane) : checkDetail(r, check)).map((l) => h_flex().min_h(r.row_px).gap(8).items_start()
      .child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(l[0]))
      .child(this.ui(div().flex_1().tooltip(l[1]), 12, l[2]).child(l[1])));
    if (!showLane) {
      // The bar of a check left the list row (the value text took its place); it sits in the detail.
      const bm = barModel(r, check);
      if (bm.on) {
        rows.push(h_flex().min_h(r.row_px).gap(8).items_center()
          .child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(w.label_value))
          .child(this.bar(bm, r.bar.w, r.bar.h))
          .child(this.mono(div().flex_none().tooltip(valueText(r, check)), 12, "text_muted").child(shortValue(r, check))));
      }
    }
    if (showLane) {
      // The CPU and memory bars of a lane left the list row (a 232 px column has no room); they sit in its detail.
      const lb = laneBarModel(r, lane, m.lanes);
      for (const [label, part, shown] of [[w.label_cpu, lb.cpu, coresText(lane.cpu_cores)], [w.label_mem, lb.mem, numText(lane.mem_mb)]]) {
        rows.push(h_flex().min_h(r.row_px).gap(8).items_center()
          .child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(label))
          .child(this.bar({ fill: part.pct, watch: 100, fail: 100, token: LANE_BAR_COLOUR }, r.bar.w, r.bar.h))
          .child(this.mono(div().flex_none().tooltip(part.text), 12, "text_muted").child(shown)));
      }
    }
    return rows;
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
