// plan: the Herdr mod of the Plan view, the child plan of the centre stack of the cockpit.
//
// It runs one read command, `znd plan show --json`, and draws the document: for the open project, the plan file
// as a grid of two or four weeks, each week as its seven days, with today marked, the next fixed date named and
// its distance. A click on a date, a day or a week shows its full text in the detail. One button shows the plan
// file in a pane at the right through the viewer mod of Herdr; a second, Refresh, reads again at once. The view
// only reads: no button changes a file, so there is no confirm and no audit line. The mod runs only `znd` and
// writes no file.
//
// A title can name a client. It stays in this instance: the mod never puts the document into a shared value, a
// log line or another mod. The view reads only while it shows (the on-demand rule).
//
// The pure rules sit at the top as plain functions (the count line, the cells, the detail, the Open state, the
// redraw rule, the answer order); the Go tests run them in node. The class below only draws and calls them.
// Words, limits and the argument list live in rules.json.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, exec, readTextFile, checking, theme, run, props, shared, setShared, spaces, panes, focused, window, pickFolder, settings, fonts } from "herdr";

const PROGRAM = "znd";
const VIEW = "plan";
const MAX_ROOTS = 12;
// One focus handle per chip of the grid, per day, per week and per button, so Tab reaches each of them (an
// element past the pool would share the root handle).
const FOCUS_HANDLES = 4 * 7 * 8 + 4 * 7 + 4 + 12 * 2 + 24;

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

// fmtAge: "45 s", "12 min", "47 h", "2 d": hours under two days, else days (rule 17), from the units of rules.json.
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

function lastPart(p) {
  const s = String(p || "").replace(/[\\/]+$/, "");
  const i = Math.max(s.lastIndexOf("\\"), s.lastIndexOf("/"));
  return i < 0 ? s : s.slice(i + 1);
}

function joinPath(dir, name) {
  const sep = dir.indexOf("\\") >= 0 ? "\\" : "/";
  return /[\\/]$/.test(dir) ? dir + name : dir + sep + name;
}

// parseDoc: the document of znd plan show, or the reason it cannot be read.
function parseDoc(rules, text) {
  if (!String(text || "").trim()) return { doc: null, err: rules.words.no_output };
  let doc = null;
  try {
    doc = JSON.parse(text);
  } catch (e) {
    return { doc: null, err: rules.words.bad_output };
  }
  if (!doc || !Array.isArray(doc.roots)) return { doc: null, err: rules.words.bad_output };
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

// errorText: the one line for a non-zero exit of znd plan show.
function errorText(rules, res) {
  const t = rules.exit_text;
  const line = firstLine(res.stderr);
  if (res.code === 1) return t["1"] + (line ? ": " + line : "");
  if (res.code === 2) return t["2"] + (line ? ": " + line : "");
  return fill(t.other, { code: res.code }) + (line ? ": " + line : "");
}

// failText: the words for a run that did not work, or "" for a run that did.
function failText(rules, res) {
  if (res.rejected) return rejectedText(rules, res.stderr);
  if (res.code !== 0) return errorText(rules, res);
  return "";
}

// errorTail: the words of a failed run while a good document is still held. With no document the wait line holds
// them already, so they are not drawn twice.
function errorTail(rules, err, hasDoc) {
  return hasDoc && err ? String(err) : "";
}

// pathNote: the PATH sentence fits only a znd that was not found; an exit or a timeout has its own words.
function pathNote(rules, err) {
  return String(err || "").indexOf(rules.words.no_znd) === 0 ? rules.words.needs : "";
}

// isBusy: a run is in flight. A flag older than twice the timeout is stale and counts as no run, so a forced
// read is not blocked for good.
function isBusy(rules, st, nowMs) {
  if (!st || !st.running) return false;
  return nowMs - (st.startMs || 0) <= 2 * rules.timeout_ms;
}

// runDue: a run starts when the view opens, then once the last run ended 60 s ago, and never two at once.
function runDue(rules, st, nowMs) {
  if (!st) return true;
  if (isBusy(rules, st, nowMs)) return false;
  if (!st.endMs) return true;
  return nowMs - st.endMs >= rules.rerun_ms;
}

// nextSlot: the slot after a run. A good run replaces the document and the age. A failed run keeps the last good
// document and its age, so old data never looks fresh, and sets the error; endMs still moves so the spacing holds.
function nextSlot(rules, st, res, endMs) {
  const old = st || { doc: null, atMs: 0 };
  let err = "";
  let doc = old.doc;
  let atMs = old.atMs;
  if (res.rejected || res.code !== 0) {
    err = failText(rules, res);
  } else {
    const p = parseDoc(rules, res.stdout);
    err = p.err;
    if (p.doc) {
      doc = p.doc;
      atMs = endMs;
    }
  }
  return { doc: doc, err: err, atMs: atMs, endMs: endMs, running: false };
}

// acceptAnswer: an answer replaces the held one only when its run started after the held one started. An older
// answer never overwrites a newer one.
function acceptAnswer(heldStart, startMs) {
  return startMs > heldStart;
}

// rootsOf: the chips, one per space of this computer, once each by folder. A space with no folder stays as a
// muted chip and is never passed to znd (row P2 is not measured; the empty folder of herdr.d.ts means home).
// A folder the person picked joins as a chip when no space has a folder.
function rootsOf(list, picked) {
  const out = [];
  const seen = {};
  for (const s of list || []) {
    if (s.machine !== null && s.machine !== undefined) continue;
    const folder = s.folder ? String(s.folder) : "";
    if (folder) {
      if (seen[folder.toLowerCase()]) continue;
      seen[folder.toLowerCase()] = true;
    }
    out.push({ name: s.name || lastPart(folder), folder: folder });
  }
  if (picked && !out.some((c) => c.folder)) out.push({ name: lastPart(picked), folder: String(picked) });
  return out;
}

// chipState: a chip of a space with no folder or of a folder with no plan file is muted, with its hover.
function chipState(rules, chip, rootDoc) {
  if (!chip.folder) return { muted: true, hover: rules.words.no_folder };
  if (rootDoc && rootDoc.has_plan === false) return { muted: true, hover: rules.words.chip_no_plan };
  return { muted: false, hover: "" };
}

// waitLine: the line while no document shows: a failed run keeps its words, no space and spaces with no folder
// each have their own sentence, else the first read is going. Never "reading" for good.
function waitLine(rules, ctx) {
  const w = rules.words;
  if (ctx.err) return { text: ctx.err, token: "warn" };
  const chips = ctx.chips || [];
  if (!chips.length) return { text: w.no_space, token: "text_muted" };
  if (!chips.some((c) => c.folder)) return { text: w.no_folders, token: "text_muted" };
  return { text: w.reading, token: "text_muted" };
}

function midnightOf(dateStr) {
  const p = String(dateStr || "").split("-");
  const t = new Date(Number(p[0]), Number(p[1]) - 1, Number(p[2])).getTime();
  return isNaN(t) ? NaN : t;
}

// dayText: "Fri 11 Dec" for a date "2026-12-11", or "" for a date that does not parse.
function dayText(rules, dateStr) {
  const t = midnightOf(dateStr);
  if (isNaN(t)) return "";
  const d = new Date(t);
  return rules.weekdays[d.getDay()] + " " + d.getDate() + " " + rules.months[d.getMonth()];
}

// dateTime: the date with its time when it has one: "2026-12-11 10:00".
function dateTime(d) {
  return d.date + (d.time ? " " + d.time : "");
}

// distanceText: how far a date is, in plain words (rule 17: hours under two days, else days). A date on today
// reads "today", even when its time has passed.
function distanceText(rules, dateStr, timeStr, nowMs) {
  const w = rules.words;
  const day = midnightOf(dateStr);
  if (isNaN(day)) return "";
  const n = new Date(nowMs);
  if (day <= new Date(n.getFullYear(), n.getMonth(), n.getDate()).getTime()) return w.line_today;
  let target = day;
  const m = String(timeStr || "").match(/^(\d{1,2}):(\d{2})$/);
  if (m) target = day + (Number(m[1]) * 60 + Number(m[2])) * 60000;
  return fill(w.line_in, { age: fmtAge(rules, Math.max(0, (target - nowMs) / 1000)) });
}

// countLine: the one row at the top: the project, the horizon, the source in plain words (rule 20) and the next
// fixed date with its distance. Without a fixed date it says so; with no date at all in the horizon it says
// "Nothing planned". The hover holds the exact time of the next fixed date and of the read (rule 17).
function countLine(rules, name, root, weeks, readMs, nowMs) {
  const w = rules.words;
  const age = readMs ? fmtAge(rules, Math.max(0, (nowMs - readMs) / 1000)) : fmtAge(rules, 0);
  const counts = root.counts || { dates: 0, fixed: 0 };
  const next = root.next_fixed || null;
  let tail = counts.dates === 0 ? w.line_nothing : w.line_none;
  if (root.problem) tail = root.problem;
  else if (next) tail = fill(w.line_next, { date: dayText(rules, next.date), distance: distanceText(rules, next.date, next.time, nowMs) });
  const head = [name, fill(w.line_weeks, { n: weeks }), fill(w.line_source, { age: age })].join(w.line_sep);
  const hover = [next ? fill(w.hover_next, { time: dateTime(next) }) : "", readMs ? fill(w.hover_read, { time: fmtExact(readMs) }) : ""].filter((x) => x).join(" | ");
  return { text: head + ". " + tail, token: "text", hover: hover };
}

// chipsFit: how many chips one cell holds, from the height of the grid zone in px. A zone size that is not known
// gives the fixed count of the spec (6 at two weeks, 2 at four weeks). At least one chip.
function chipsFit(rules, weeks, zoneH) {
  const fallback = rules.fallback_chips[String(weeks)] || rules.fallback_chips["2"];
  if (!zoneH || zoneH <= 0) return fallback;
  const cell = (zoneH - rules.head_px) / weeks;
  const room = cell - rules.cell_head_px - 2 * rules.cell_pad_px;
  return Math.max(1, Math.floor(room / rules.chip_px));
}

// chipText: what a chip says: the pin mark of a fixed date, the time when there is one, then short, else title.
function chipText(rules, d, withPin) {
  const pin = d.fixed && withPin ? String.fromCodePoint(rules.marks.pin) + " " : "";
  return pin + (d.time ? d.time + " " : "") + (d.short || d.title);
}

// chipView: the word, the colour token and the text of one date. A fixed date is never colour alone: the pin
// mark and the word "fixed" say it too.
function chipView(rules, d) {
  const word = d.fixed ? rules.date_words.fixed : rules.date_words.planned;
  return { word: word, token: d.fixed ? rules.date_tokens.fixed : rules.date_tokens.planned, text: chipText(rules, d, true), hover: chipText(rules, d, false) + (d.title && d.short ? " - " + d.title : ""), key: d.date + "|" + d.title };
}

// cellPlan: the chips one cell draws and the line "+N more". A cell with more dates than fit shows one fewer
// chip and the line, whose hover lists all of them in order.
function cellPlan(rules, dates, fit) {
  const list = dates || [];
  if (list.length <= fit) return { chips: list.slice(), more: 0, moreText: "", moreHover: "" };
  const shown = Math.max(0, fit - 1);
  const more = list.length - shown;
  return { chips: list.slice(0, shown), more: more, moreText: fill(rules.words.more, { n: more }), moreHover: list.map((d) => chipText(rules, d, true)).join("\n") };
}

// dayView: the colour of a day cell: today has the accent outline, a weekend day and a past day are dim.
function dayView(rules, day, todayStr) {
  const t = rules.day_tokens;
  if (day.today) return { token: t.today, outline: true, dim: false };
  const dim = !!day.weekend || String(day.date) < String(todayStr);
  return { token: dim ? t.dim : t.normal, outline: false, dim: dim };
}

// weekHead: the label of a week row and the first line of its note; the whole note is its hover.
function weekHead(rules, row) {
  const notes = row.notes || [];
  return { label: row.label, week: row.week, first: firstLine(notes[0]), full: notes.join("\n") };
}

function daysOf(root) {
  const out = [];
  for (const row of (root.planning && root.planning.rows) || []) for (const d of row.days || []) out.push(d);
  return out;
}

// detailRows: the fields of the selection, each [label, text, colour token, hover]. Nothing selected shows the
// next fixed date, the counts and "No date selected".
function detailRows(rules, root, sel, nowMs) {
  const w = rules.words;
  const days = daysOf(root);
  if (sel && sel.kind === "chip") {
    const day = days.find((d) => d.date === sel.date);
    const d = day ? (day.dates || []).find((x) => x.title === sel.title) : null;
    if (d) {
      const v = chipView(rules, d);
      return [[w.label_title, d.title, "text"], [w.label_date, dateTime(d), "text"], [w.label_note, d.note || w.no_value, "text"],
        [w.label_ids, (d.ids || []).join(", ") || w.no_value, "text_muted"], [w.label_source, d.source || w.no_value, "text_muted"], [w.label_state, v.word, v.token]];
    }
  }
  if (sel && sel.kind === "day") {
    const day = days.find((d) => d.date === sel.date);
    if (day) {
      if (!(day.dates || []).length) return [["", fill(w.nothing_on, { date: dayText(rules, day.date) }), "text_muted"]];
      return [[w.label_date, dayText(rules, day.date), "text"]].concat(day.dates.map((d) => ["", chipView(rules, d).text, chipView(rules, d).token]));
    }
  }
  if (sel && sel.kind === "week") {
    const row = ((root.planning && root.planning.rows) || []).find((r) => r.week === sel.week);
    if (row) return [[w.label_week, (row.notes || []).join("\n") || w.no_week_note, "text"]];
  }
  const next = root.next_fixed || null;
  const counts = root.counts || { dates: 0, fixed: 0 };
  const rows = [[w.label_next, next ? dayText(rules, next.date) + ", " + distanceText(rules, next.date, next.time, nowMs) : w.line_none, "text", next ? dateTime(next) : ""],
    [w.label_counts, fill(w.counts_text, counts), "text"]];
  // A project with no plan file of its own reads the company file: the view says so and lists the items of the unit.
  if (root.from_company) {
    rows.push([w.label_source, w.company_plan, "text_muted"]);
    const items = Array.isArray(root.items) ? root.items : [];
    if (items.length === 0) rows.push([w.label_items, w.no_items, "text_muted"]);
    items.forEach((it, i) => rows.push([i === 0 ? w.label_items : "", String(it.title || it.id || ""), "text", String(it.note || "")]));
  }
  rows.push(["", w.select_date, "text_dim"]);
  return rows;
}

// openState: whether Open plan file is on, and the hover when it is off (rule 19). A project with no plan file
// and a refused plan file both read "no plan file in this project".
function openState(rules, root) {
  if (!root || root.has_plan !== true || root.problem) return { on: false, reason: rules.words.off_plan };
  return { on: true, reason: "" };
}

function planFile(rules, folder) {
  return joinPath(String(folder), rules.plan_file);
}

function viewerProps(path) {
  return { file: path };
}

// viewerSteps: what runs before pane.split opens the viewer. The viewer opens beside a terminal, so while a
// centre view covers the terminals the mod shows Terminals first and keeps this view in znd.view.before, so Back
// returns to it. Each mod holds its copy of this function: a mod cannot call another.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
}

// viewOpened: whether this view shows now, and whether it just opened (it did not show at the last render).
// The compact panel (kind panel) shows while the panel column holds Plan (znd.panel), the full view (kind plan)
// while the centre stack holds Plan (znd.view); a hidden view reads nothing.
function viewOpened(view, wasShown, kind, panel) {
  const shown = kind === "panel" ? String(panel || "") === VIEW : view === VIEW;
  return { shown: shown, open: shown && !wasShown };
}

// gridH: the height of n whole grid rows with the gaps between them (rule 21).
function gridH(rules, n) {
  return n * rules.grid.row + Math.max(0, n - 1) * rules.grid.gap;
}

// keepSelection: the selection survives a redraw when its date, day or week still exists in the grid, else it is
// cleared.
function keepSelection(sel, root) {
  if (!sel || !root) return null;
  const days = daysOf(root);
  if (sel.kind === "chip") {
    return days.some((d) => d.date === sel.date && (d.dates || []).some((x) => x.title === sel.title)) ? sel : null;
  }
  if (sel.kind === "day") return days.some((d) => d.date === sel.date) ? sel : null;
  if (sel.kind === "week") return ((root.planning && root.planning.rows) || []).some((r) => r.week === sel.week) ? sel : null;
  return null;
}

// planState: which of the five states the Plan view is in (run B43, rule 20) and its sentence. waiting: the first read is
// going; err: the words of a failed run; doc: an earlier document is still held; root: the shown folder's plan answer;
// weeksNote: the plan weeks setting could not be used. A held document with a failed run is partial: what was read
// stays, the rest is not measured. todo is the what-to-do part of an error.
function planState(rules, ctx) {
  const v = rules.view_words;
  if (ctx.err && !ctx.doc) return { state: "error", text: v.error, todo: v.error_todo };
  if (ctx.err) return { state: "partial", text: v.partial, todo: "" };
  if (ctx.waiting) return { state: "loading", text: fill(v.loading, { source: "znd plan" }), todo: "" };
  if (ctx.root && ctx.root.has_plan === false) return { state: "empty", text: v.empty, todo: "" };
  if (ctx.weeksNote) return { state: "partial", text: v.partial, todo: "" };
  return { state: "full", text: "", todo: "" };
}

// planLine: the head line of a view under the state of planState: the first read and a failed first run say their
// sentence; a partial one adds it to the figures that were read.
function planLine(rules, line, vs) {
  if (vs.state === "loading") return Object.assign({}, line, { text: vs.text, token: "text_muted" });
  if (vs.state === "error") return Object.assign({}, line, { text: vs.text + (vs.todo ? " | " + vs.todo : ""), hover: line.text, token: "warn" });
  if (vs.state === "partial") return Object.assign({}, line, { text: line.text + " | " + vs.text });
  return line;
}

// emptyText: the sentence of an empty view: no project, no plan file, or a refused file. "" means the grid shows
// or the first read is still going.
function emptyText(rules, ctx) {
  const w = rules.words;
  if (!ctx.spaces) return w.no_space;
  const root = ctx.root;
  if (!root) return "";
  if (root.has_plan === false) return w.no_plan;
  if (root.problem) return root.problem + ". " + w.problem_tail;
  return "";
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

// znd is the only place a program starts: the program znd with an argument list built from rules.json. While
// herdr-app check loads the mod nothing starts. The program runs by its bare name, so Herdr must have started
// with znd on its PATH; otherwise the run is "program not found" and the view says so.
async function znd(rules, argv) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  try {
    return await exec(PROGRAM, argv, { timeout: rules.timeout_ms });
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

// planLayout: the Plan view (run B42, rule 9 wins over rule 21). Four parts in this order: a head row, the weeks grid
// filling the body, the items of the selected day below it (dayRows grid rows high, scrolling inside itself) and a
// foot strip across the whole width. parts: id, head, grid (children of the grid zone: notes, chips, the grid),
// day (children), foot, footEmpty, footRows, dayRows, onWheel, onWidth.
function planLayout(ui, grid, parts) {
  const foot = parts.foot && parts.foot.length > 0 ? parts.foot : [parts.footEmpty];
  // The day items scroll inside their section; the count row under them says how many rows hide below.
  const more = moreBelow(parts.dayScroll, grid.row);
  const day = ui.v_flex().id(parts.id + "-day").flex_1().min_h(0).w_full().overflow_y_scrollbar().children(parts.day);
  if (parts.dayScroll) day.track_scroll(parts.dayScroll).on_scroll_wheel((e, cx) => cx.notify());
  const dayBox = ui.v_flex().id(parts.id + "-daybox").flex_none().h((parts.dayRows || 5) * grid.row).w_full().px(grid.gap).child(day);
  if (more) dayBox.child(textMono(ui.h_flex().id(parts.id + "-daymore").h(grid.row).flex_none().items_center(), ui.style, 11, ui.tok("text_muted")).child(more));
  return ui.v_flex().id(parts.id + "-root").size_full().bg(ui.tok("surface"))
    .on_scroll_wheel((e, cx) => { if (parts.onWheel) parts.onWheel(e, cx); })
    .on_size_change((size, cx) => { if (parts.onWidth) parts.onWidth(size.width, cx); })
    .child(ui.h_flex().id(parts.id + "-head").h(grid.row + grid.gap).flex_none().px(grid.gap).gap(grid.gap).items_center().children(parts.head))
    .child(ui.v_flex().id(parts.id + "-grid").flex_1().min_h(0).w_full().px(grid.gap).gap(grid.gap).children(parts.grid))
    .child(dayBox)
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

export default class Plan extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "plan";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.dayScroll = ScrollHandle.new();
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    this.st = null;
    this.heldStart = 0;
    this.runFolders = [];
    this.chipFolder = "";
    this.picked = "";
    this.sel = null;
    this.zoneH = 0;
    this.chipClickAt = 0;
    this.wasShown = false;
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
    const r = await readText(appHome() + "/mods/plan/rules.json");
    this.rules = r.text ? parseJson(r.text) : null;
    const t = await readText(appHome() + "/tokens/znd.json");
    const tf = t.text ? parseJson(t.text) : null;
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
  }

  chips() {
    return rootsOf(spaces(), this.picked);
  }

  // maybeRun: one run at a time, kept in this instance. force runs it when the view opens or on Refresh, even
  // when the last run is younger than its spacing. Only spaces with a folder go to znd, at most twelve.
  async maybeRun(force) {
    if (!this.rules) return;
    const now = Date.now();
    if (isBusy(this.rules, this.st, now)) return;
    if (!force && !runDue(this.rules, this.st, now)) return;
    const folders = this.chips().filter((c) => c.folder).slice(0, MAX_ROOTS).map((c) => c.folder);
    if (folders.length === 0) return;
    const prev = this.st;
    this.st = Object.assign({}, prev || { doc: null, err: "", atMs: 0, endMs: 0 }, { running: true, startMs: now });
    let argv = this.rules.argv.slice();
    folders.forEach((f) => { argv = argv.concat(["--root", f]); });
    const res = await znd(this.rules, argv);
    if (!acceptAnswer(this.heldStart, now)) return;
    this.heldStart = now;
    this.runFolders = folders;
    this.st = nextSlot(this.rules, prev, res, Date.now());
  }

  // Redraw: on opening, then 60 s after the last run ended, while the view shows. A 5 s timer only decides
  // whether a run is due (timers are for data only). A hidden window skips the tick, and so does a tick while
  // the view does not show (the on-demand rule: a panel reads only while it shows).
  startTimer(cx) {
    cx.timer.every(this.rules.tick_ms, (cx2) => {
      const w = window();
      if (w && w.visible === false) return;
      if (!this.wasShown) return;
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

  // shown: the chip shown and its document. The shown chip is the one the person picked, else the first with a
  // plan file, else the first chip. A chip with no folder has no document.
  shown(chips) {
    const docs = (this.st && this.st.doc && this.st.doc.roots) || [];
    const docOf = (c) => {
      const i = this.runFolders.indexOf(c.folder);
      return c.folder && i >= 0 ? docs[i] || null : null;
    };
    let pick = chips.find((c) => c.folder && c.folder === this.chipFolder);
    if (!pick) pick = chips.find((c) => docOf(c) && docOf(c).has_plan) || chips[0] || null;
    return { chip: pick, doc: pick ? docOf(pick) : null, docOf: docOf };
  }

  // openInViewer: show Terminals first when a centre view covers them, then open the viewer beside a terminal.
  openInViewer(file) {
    const p = viewerSteps(shared("znd.view"));
    setShared("znd.view.before", p.before);
    if (p.terminals) {
      setShared("znd.view", "terminals");
      run("layout.select", { stack: "body", child: "cockpit" });
      run("layout.select", { stack: "centre", child: "terminals" });
    }
    run("pane.split", { direction: "right", mod: "znd-viewer", props: viewerProps(file) });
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

  // back: the view before this one, else Terminals. Every value is a centre child of the cockpit.
  back() {
    const v = String(shared("znd.view.before") || "terminals");
    const child = v !== VIEW && ["terminals", "settings", "burn", "git", "rules", "skills", "machine", "files", "review", "hub-pass", "run", "world"].indexOf(v) >= 0 ? v : "terminals";
    setShared("znd.view", child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
    if (child === "terminals") this.focusTerminal();
  }

  refresh(cx) {
    cx.spawn(async (cx2) => {
      await this.maybeRun(true);
      cx2.notify();
    });
    cx.notify();
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    // A run starts when the view opens, not only when the mod loads (a run in flight makes this a no-op).
    const vo = viewOpened(String(shared("znd.view") || "terminals"), this.wasShown, this.kind, String(shared("znd.panel") || ""));
    this.wasShown = vo.shown;
    if (vo.open) cx.spawn(async (cx2) => { await this.maybeRun(true); cx2.notify(); });
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("reading plan"));
    const chips = this.chips();
    const sh = this.shown(chips);
    if (sh.doc) this.sel = keepSelection(this.sel, sh.doc);
    return this.kind === "panel" ? this.renderCompact(cx, chips, sh) : this.renderFull(cx, chips, sh);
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

  // chipButton: one space chip. The shown chip has the selected look; a muted chip shows its hover. A single
  // click shows that project (the chip feeds the grid below, rule 13).
  chipButton(chip, selected, st, cx) {
    const c = this.rules.style.chip;
    const pick = () => {
      this.chipFolder = chip.folder;
      this.sel = null;
      cx.notify();
    };
    return div().id("plan-chip-" + chip.name + "-" + chip.folder).h(c.h).px(c.pad_x).flex().items_center().flex_none().rounded(c.radius)
      .track_focus(this.fh("chip-" + chip.name + "-" + chip.folder))
      .bg(selected ? this.tok("surface_selected") : this.tok("surface_raised"))
      .when(st.muted, (el) => el.opacity(this.rules.button_off_opacity).tooltip(st.hover))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .active((s) => s.bg(this.tok("surface_selected")))
      .focus((s) => s.border_1().border_color(this.tok("text")))
      .when(true, (el) => textUi(el, this.rules.style, c.size, this.tok(selected ? "text" : "text_dim")))
      .on_click(() => pick())
      .on_key_down((e) => {
        if (e.keystroke === "enter") pick();
      })
      .child(chip.name);
  }

  label(text, colour) {
    const s = this.rules.style;
    return textMono(div().flex_none(), s, s.label.size, this.tok(colour || s.label.colour)).child(String(text).toUpperCase());
  }

  // renderCompact: the compact panel of the cockpit, as the picture shows it. Three children of whole grid rows:
  // the label row with the count line, one card with the fields the detail shows with nothing selected (the
  // next fixed date, the counts) and at most max_rows of them, the foot line. No plan file: one sentence.
  renderCompact(cx, chips, sh) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const now = Date.now();
    const doc = sh.doc;
    const note = emptyText(r, { spaces: chips.length, root: doc });
    let line = Object.assign({ hover: "" }, waitLine(r, { chips: chips, err: this.st ? this.st.err : "" }));
    const weeks = this.st && this.st.doc ? this.st.doc.weeks : 2;
    if (doc && doc.has_plan) line = countLine(r, sh.chip.name, doc, weeks, this.st.atMs, now);
    else if (doc && !doc.has_plan) line = { text: w.no_plan, token: "text_muted", hover: "" };
    line = planLine(r, line, planState(r, { waiting: line.text === w.reading, err: this.st ? this.st.err : "", doc: !!(this.st && this.st.doc), root: doc, weeksNote: this.st && this.st.doc ? this.st.doc.weeks_note : "" }));
    const rows = doc && doc.has_plan ? detailRows(r, doc, null, now).slice(0, r.compact.max_rows) : [];
    const cardRows = r.compact.card_rows;
    const head = h_flex().h(r.grid.row).items_center().gap(8)
      .child(this.label(w.panel_label, "accent")).child(div().flex_1())
      .child(headState(line.text, line.text + (line.hover ? " | " + line.hover : ""), (el) => this.ui(el, 11, "text_muted"), (x) => readingText(x, this.tok("text_muted"), !this.rules.reduced_motion)));
    const card = v_flex().id("plan-card").h(gridH(r, cardRows)).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden();
    if (note) {
      card.child(this.ui(div().h(r.grid.row * 2).tooltip(note), 12, "text_muted").child(note));
    } else {
      rows.forEach((l) => {
        card.child(h_flex().h(r.grid.row).gap(8).items_center()
          .child(this.ui(div().w(80).flex_none(), 11, "text_muted").child(l[0]))
          .child(this.ui(div().flex_1().truncate().tooltip(l[3] || l[1]), 12, l[2]).child(l[1])));
      });
    }
    return v_flex().id("plan-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).overflow_y_scrollbar().child(head).child(card)
      .child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_compact), 11, "text_muted").child(w.foot_compact)));
  }

  // renderFull: the full view, the shared layout of run B27: the head row (Back, the count line, Refresh), the
  // body (the space chips and the grid left, the detail right, each scrolling inside itself) and the foot strip
  // across the full width (Open plan, or the one muted line). The page never scrolls.
  renderFull(cx, chips, sh) {
    const r = this.rules;
    const w = r.words;
    const now = Date.now();
    const busy = isBusy(r, this.st, now);
    const doc = sh.doc;
    let line = Object.assign({ hover: "" }, waitLine(r, { chips: chips, err: this.st ? this.st.err : "" }));
    const weeks = this.st && this.st.doc ? this.st.doc.weeks : 2;
    if (doc && doc.has_plan) line = countLine(r, sh.chip.name, doc, weeks, this.st.atMs, now);
    else if (doc && !doc.has_plan) line = { text: w.no_plan, token: "text_muted", hover: "" };
    line = planLine(r, line, planState(r, { waiting: line.text === w.reading, err: this.st ? this.st.err : "", doc: !!(this.st && this.st.doc), root: doc, weeksNote: this.st && this.st.doc ? this.st.doc.weeks_note : "" }));
    const tail = this.st && this.st.err ? pathNote(r, this.st.err) : "";
    const weeksNote = this.st && this.st.doc && this.st.doc.weeks_note ? this.st.doc.weeks_note + ". " + w.weeks_note_tail : "";
    const refreshTip = busy ? w.reading : "";
    const head = [
      this.button("plan-back", w.back, () => this.back(), true, true),
      this.ui(div().flex_1().truncate().tooltip(line.text + (line.hover ? " | " + line.hover : "") + (tail ? " | " + tail : "")), 12, line.token).child(readingText(line.text, this.tok("text_muted"), !this.rules.reduced_motion)),
      this.button("plan-refresh", w.refresh, (e, cx2) => this.refresh(cx2), !busy, true, refreshTip),
    ];
    const held = errorTail(r, this.st ? this.st.err : "", !!(this.st && this.st.doc));
    const extra = [weeksNote, held, tail].filter((x) => x).join(" ");
    const extraRow = this.ui(div().h(r.row_px).px(8).flex().items_center().truncate().tooltip(extra), 12, "warn").child(extra);
    const chipRow = h_flex().id("plan-chips").h(r.chips_px).px(8).gap(6).items_center().flex_none().overflow_hidden().bg(this.tok("surface_raised"));
    chips.slice(0, MAX_ROOTS).forEach((c) => {
      chipRow.child(this.chipButton(c, !!sh.chip && c.folder === sh.chip.folder && c.name === sh.chip.name, chipState(r, c, sh.docOf(c)), cx));
    });
    if (!chips.some((c) => c.folder)) {
      chipRow.child(this.button("plan-pick", w.pick_folder, (e, cx2) => {
        cx2.spawn(async (cx3) => {
          const p = await pickFolder({ prompt: w.pick_folder });
          if (p) this.picked = String(p);
          this.st = null;
          cx3.notify();
        });
      }, true, true, w.pick_hint));
    }
    const note = emptyText(r, { spaces: chips.length, root: doc });
    const list = [];
    if (extra) list.push(extraRow);
    list.push(chipRow);
    if (note) list.push(this.ui(div().p(10).tooltip(note), 13, "text_muted").child(note));
    else if (doc && doc.has_plan) list.push(this.renderGrid(doc));
    const open = openState(r, doc);
    const folder = sh.chip ? sh.chip.folder : "";
    const foot = doc && doc.has_plan ? [h_flex().h(r.row_px).flex_none().gap(8).items_center()
      .child(this.button("plan-open", w.open_plan, () => this.openInViewer(planFile(r, folder)), open.on && !!folder, true, open.reason))] : [];
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    return planLayout(ui, r.grid, {
      id: "plan", head: head, grid: list, day: this.renderDetail(doc, sh, now), foot: foot, footRows: r.foot_rows, dayRows: r.day_rows, dayScroll: this.dayScroll,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty), 11, "text_muted").child(w.foot_empty),
      onWheel: zoomWheelHandler(settings, this.base.zoom, run),
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
      .on_mouse_down("back", () => this.back())
      .on_window_mouse_up("back", () => this.back())
      .on_key_down((e, cx2) => {
        if (e.keystroke === "escape") {
          this.sel = null;
          cx2.notify();
        }
      });
  }

  selectIs(kind, key) {
    const s = this.sel;
    if (!s || s.kind !== kind) return false;
    return kind === "chip" ? s.date + "|" + s.title === key : kind === "day" ? s.date === key : s.week === key;
  }

  // renderGrid: one row per week, seven day cells per row, Monday first, all cells of one size (rule 6). A cell
  // draws as many chips as fit its height, then "+N more". The zone reports its size, so the count follows it.
  renderGrid(doc) {
    const r = this.rules;
    const g = doc.planning;
    const fit = chipsFit(r, g.weeks, this.zoneH);
    const grid = v_flex().id("plan-grid").flex_1().min_h(0).overflow_hidden()
      .on_size_change((size, cx) => {
        if (Math.abs(size.height - this.zoneH) >= 1) {
          this.zoneH = size.height;
          cx.notify();
        }
      });
    const names = h_flex().h(r.head_px).flex_none().items_center().bg(this.tok("surface_raised"));
    names.child(div().w(r.week_label_px).flex_none());
    (g.rows[0] ? g.rows[0].days : []).forEach((d) => names.child(this.mono(div().flex_1().min_w(0).px(r.cell_pad_px), 11, "text_dim").child(d.weekday)));
    grid.child(names);
    g.rows.forEach((row) => {
      const wk = weekHead(r, row);
      const wkSel = this.selectIs("week", wk.week);
      const pickWeek = (cx2) => { this.sel = { kind: "week", week: wk.week }; cx2.notify(); };
      const line = h_flex().id("plan-row-" + wk.week).flex_1().min_h(0).items_start();
      line.child(v_flex().id("plan-week-" + wk.week).w(r.week_label_px).h_full().flex_none().p(r.cell_pad_px).gap(2).overflow_hidden().track_focus(this.fh("week-" + wk.week))
        .bg(wkSel ? this.tok("surface_selected") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .tooltip(wk.full)
        .on_click((e, cx2) => pickWeek(cx2))
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter") pickWeek(cx2);
        })
        .child(this.mono(div(), 12, "accent").child(wk.label))
        .child(this.mono(div().truncate(), 11, "text_muted").child(wk.first)));
      row.days.forEach((day) => line.child(this.renderDay(day, g.today, fit)));
      grid.child(line);
    });
    return grid;
  }

  renderDay(day, todayStr, fit) {
    const r = this.rules;
    const dv = dayView(r, day, todayStr);
    const plan = cellPlan(r, day.dates, fit);
    const sel = this.selectIs("day", day.date);
    const pickDay = (cx2) => {
      // A click on a chip inside this cell reaches here too; the chip marks its own click, so the day ignores it.
      if (Date.now() - this.chipClickAt < 60) return;
      this.sel = { kind: "day", date: day.date };
      cx2.notify();
    };
    const cell = v_flex().id("plan-day-" + day.date).flex_1().min_w(0).h_full().p(r.cell_pad_px).overflow_hidden().track_focus(this.fh("day-" + day.date))
      .border_1().border_color(dv.outline ? this.tok(dv.token) : this.tok("line"))
      .bg(sel ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .on_click((e, cx2) => pickDay(cx2))
      .on_key_down((e, cx2) => {
        if (e.keystroke === "enter") pickDay(cx2);
      });
    cell.child(this.mono(div().h(r.cell_head_px).flex_none().truncate(), 11, dv.token).child(day.label));
    plan.chips.forEach((d, i) => {
      const v = chipView(r, d);
      const picked = this.selectIs("chip", v.key);
      const pickChip = (cx2) => {
        this.chipClickAt = Date.now();
        this.sel = { kind: "chip", date: d.date, title: d.title };
        cx2.notify();
      };
      cell.child(this.ui(div().id("plan-chip-" + day.date + "-" + i).h(r.chip_px).flex_none().px(3).rounded(3).truncate().track_focus(this.fh("dchip-" + day.date + "-" + i))
        .bg(picked ? this.tok("surface_raised") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .tooltip(v.hover)
        .on_click((e, cx2) => pickChip(cx2))
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter") pickChip(cx2);
        }), 11, dv.dim && !d.fixed ? "text_dim" : v.token).child(v.text));
    });
    if (plan.more > 0) cell.child(this.mono(div().h(r.chip_px).flex_none().px(3).truncate().tooltip(plan.moreHover), 11, "text_muted").child(plan.moreText));
    return cell;
  }

  // renderDetail: the children of the detail section, always shown. For the selected date, day or week its
  // fields; nothing selected shows the next fixed date, the counts and "No date selected". Open plan is in the foot strip.
  renderDetail(doc, sh, now) {
    const r = this.rules;
    const w = r.words;
    const box = [];
    if (!doc || !doc.has_plan) {
      box.push(this.ui(div().tooltip(w.detail_hover), 12, "text_dim").child(w.select_date));
    } else {
      for (const l of detailRows(r, doc, this.sel, now)) {
        box.push(h_flex().min_h(r.row_px).gap(8).items_start()
          .child(this.ui(div().w(80).flex_none(), 11, "text_muted").child(l[0]))
          .child(this.ui(div().flex_1().min_w(0).tooltip(l[3] || l[1]), 12, l[2]).child(l[1])));
      }
    }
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
