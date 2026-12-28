// znd-files: the Herdr mod of the Files and Outputs panel. One file, two views chosen by props.view: panel (the
// compact panel in the panel column of the cockpit) and files (the full view in the centre stack).
//
// It runs three read commands, `znd files outputs --json`, `znd files list --json` and `znd files peek --json`,
// and draws the documents: the files the agents wrote lately (Outputs), the folders of the open projects
// (Files), and an overview of the selected file with its first lines. The one button, Open, shows the file in
// a pane at the right through the viewer mod of Herdr. The panel only reads: no button acts, so there is no
// confirm and no audit line. The mod runs only `znd` and writes no file.
//
// The pure rules sit at the top as plain functions (the rows, the words, the count line, the roots, the Open
// state, the redraw rule, the answer order, the grid plan); the Go tests run them in node. The class below only
// draws and calls them. Words, limits and the argument lists live in rules.json. The mod never reads a wall
// term: znd prints a private file with its time only, and the mod shows "private file" for it.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, exec, readTextFile, checking, theme, run, props, shared, setShared, spaces, panes, focused, window, home, pickFolder, settings, fonts } from "herdr";

// The shared slot: the last outputs read, both views read it, with the run bookkeeping.
const SLOT = "znd.files.state";
const PROGRAM = "znd";
const MAX_ROWS = 220;
// One focus handle per listed row and one per button and path part, so Tab reaches every row (a row past the
// pool would share the root handle).
const FOCUS_HANDLES = MAX_ROWS * 2 + 24;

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

// fmtSize: "120 B", "2 KB", "1.5 MB".
function fmtSize(n) {
  const v = Math.max(0, Number(n) || 0);
  const one = (x) => String(Math.round(x * 10) / 10);
  if (v >= 1048576) return one(v / 1048576) + " MB";
  if (v >= 1024) return one(v / 1024) + " KB";
  return v + " B";
}

function fill(text, values) {
  let out = String(text);
  for (const k of Object.keys(values)) out = out.split("{" + k + "}").join(String(values[k]));
  return out;
}

function firstLine(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0)[0] || "";
}

// lastPart: the last folder or file name of a path, with either kind of separator.
function lastPart(p) {
  const s = String(p || "").replace(/[\\/]+$/, "");
  const i = Math.max(s.lastIndexOf("\\"), s.lastIndexOf("/"));
  return i < 0 ? s : s.slice(i + 1);
}

// kindWord, kindMark and kindToken: a file row is a word with a mark in a colour of the theme. The words are
// the ones of internal\statewords (rule 15). A file that is gone takes the muted colour with the word "gone".
function kindWord(rules, kind, exists) {
  return exists === false ? rules.file_words.gone : (rules.file_words[kind] || kind);
}

function kindMark(rules, kind, exists) {
  const name = exists === false ? "gone" : kind;
  return String.fromCodePoint(rules.marks[rules.kind_marks[name] || "round"]);
}

function kindToken(rules, kind, exists) {
  return rules.kind_tokens[exists === false ? "gone" : kind] || "state_idle";
}

function ageSec(iso, nowMs) {
  const t = Date.parse(iso);
  return isNaN(t) ? 0 : (nowMs - t) / 1000;
}

// outputRow: one Outputs row. A private row has its word, its time and the words "private file", and no path.
// It has no id either, so its key holds its place in the list (index).
function outputRow(rules, o, nowMs, index) {
  const base = {
    word: kindWord(rules, o.kind, o.exists), mark: kindMark(rules, o.kind, o.exists), token: kindToken(rules, o.kind, o.exists),
    agent: o.agent || "", age: fmtAge(rules, ageSec(o.at, nowMs)), ageTitle: fmtExact(Date.parse(o.at)),
    exists: o.exists, calls: o.calls, private: !!o.private,
  };
  if (o.private) return Object.assign(base, { key: ["out", "private", o.at, o.agent, index].join("|"), name: o.hidden ? rules.words.name_hidden : rules.words.private, folder: "", path: "", secret: false });
  return Object.assign(base, { key: ["out", o.path].join("|"), name: o.name, folder: lastPart(o.dir), path: o.path, secret: !!o.secret, size: o.size });
}

// entryRow: one Files row. A folder has no size; a private row has its time and the words "private file".
function entryRow(rules, e, nowMs, index) {
  const m = rules.marks;
  const mark = String.fromCodePoint(e.link ? m.link : e.type === "dir" ? m.dir : m.file);
  const hasAge = !!e.mtime;
  return {
    key: ["ent", e.path || "private|" + e.mtime + "|" + index].join("|"), type: e.type, name: e.private ? (e.hidden ? rules.words.name_hidden : rules.words.private) : e.name, path: e.path || "",
    size: e.type === "dir" || e.private || e.link ? "" : fmtSize(e.size), age: hasAge ? fmtAge(rules, ageSec(e.mtime, nowMs)) : "",
    ageTitle: hasAge ? fmtExact(Date.parse(e.mtime)) : "", secret: !!e.secret, private: !!e.private, link: !!e.link, mark: mark,
  };
}

// rowAction: a single click opens a folder and selects a file (rule 13: the file row feeds the Open button).
// A private or link row is never entered.
function rowAction(e) {
  if (e.private || e.link) return "select";
  return e.type === "dir" ? "folder" : "select";
}

// parseDoc: the document of a znd files command, or the reason it cannot be read. key is the array it must hold.
function parseDoc(rules, key, text) {
  if (!String(text || "").trim()) return { doc: null, err: rules.words.no_output };
  let doc = null;
  try {
    doc = JSON.parse(text);
  } catch (e) {
    return { doc: null, err: rules.words.bad_output };
  }
  if (!doc || !Array.isArray(doc[key])) return { doc: null, err: rules.words.bad_output };
  // znd could not read the rules: a private row reads "name hidden".
  if (doc.walls_error) doc[key].forEach((row) => { if (row && typeof row === "object") row.hidden = true; });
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

// errorText: the one line for a non-zero exit of a znd files command.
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

// pathNote: the PATH sentence fits only a znd that was not found; an exit or a timeout has its own words.
function pathNote(rules, err) {
  return String(err || "").indexOf(rules.words.no_znd) === 0 ? rules.words.needs : "";
}

// isBusy: a run is in flight. The flag lives in the shared slot, which outlives a reload or a close of Herdr, so
// a flag older than twice the timeout is stale and counts as no run (a forced read is not blocked for good).
function isBusy(rules, st, nowMs) {
  if (!st || !st.running) return false;
  return nowMs - (st.startMs || 0) <= 2 * rules.timeout_ms;
}

// runDue: a run starts when the view opens, then once the last run ended 15 s ago, and never two at once.
function runDue(rules, st, nowMs) {
  if (!st) return true;
  if (isBusy(rules, st, nowMs)) return false;
  if (!st.endMs) return true;
  return nowMs - st.endMs >= rules.rerun_ms;
}

// nextSlot: the slot after a run. A good run replaces the document and the age. A failed run keeps the last
// good document and its age, so old data never looks fresh, and sets the error; endMs still moves so the rerun
// spacing holds.
function nextSlot(rules, st, res, endMs) {
  const old = st || { doc: null, atMs: 0 };
  let err = "";
  let doc = old.doc;
  let atMs = old.atMs;
  if (res.rejected || res.code !== 0) {
    err = failText(rules, res);
  } else {
    const p = parseDoc(rules, "outputs", res.stdout);
    err = p.err;
    if (p.doc) {
      doc = p.doc;
      atMs = endMs;
    }
  }
  return { doc: doc, err: err, atMs: atMs, endMs: endMs, running: false };
}

// sourceLine: the source of the data in plain words (rule 20).
function sourceLine(rules, st, nowMs) {
  return fill(rules.words.source, { age: st && st.doc ? fmtAge(rules, (nowMs - st.atMs) / 1000) : "-" });
}

// countLine: the one line over the lists: the count with its source, or what is missing and what to do
// (rule 20). A failed newer read keeps the old count and names the error.
function countLine(rules, st, nowMs) {
  const w = rules.words;
  if (!st || (!st.doc && !st.err)) return { text: fill(rules.view_words.loading, { source: w.source_reading.replace(/^from /, "") }), tone: "text_muted" };
  if (!st.doc) return { text: st.err, tone: "warn" };
  const d = st.doc;
  if (d.store && d.store !== "read") return { text: d.store, tone: "text_muted" };
  const src = sourceLine(rules, st, nowMs);
  const hours = d.since_hours || rules.outputs_since_hours;
  const shown = (d.outputs || []).length;
  let text;
  if (d.truncated) text = fill(w.count_truncated, { shown: shown, total: d.total, hours: hours, source: src });
  else if (d.total === 1) text = fill(w.count_one, { hours: hours, source: src });
  else text = fill(w.count, { n: d.total, hours: hours, source: src });
  if (st.err) return { text: fill(w.count_failed, { count: text, err: st.err }), tone: "warn" };
  return { text: text, tone: "text_dim" };
}

// parentOf: the folder that holds a path, with either kind of separator; "" when it has none.
function parentOf(path) {
  const s = String(path || "").replace(/[\\/]+$/, "");
  const i = Math.max(s.lastIndexOf("\\"), s.lastIndexOf("/"));
  if (i < 0) return "";
  if (i === 0) return "/";
  return s.slice(0, i);
}

function isDriveRoot(p) {
  return /^[A-Za-z]:[\\/]?$/.test(p) || p === "/" || p === "";
}

// peekRoot: the root of one peek is the parent folder of the file, never a drive root (spec step 2).
function peekRoot(path) {
  const p = parentOf(path);
  return isDriveRoot(p) ? null : p;
}

function joinPath(dir, name) {
  const sep = dir.indexOf("\\") >= 0 ? "\\" : "/";
  return /[\\/]$/.test(dir) ? dir + name : dir + sep + name;
}

// pathParts: the folder shown as clickable parts, from the root down. A click on a part goes to that folder.
function pathParts(root, dir) {
  const parts = [{ label: lastPart(root), path: root }];
  const rl = root.replace(/[\\/]+$/, "");
  if (dir && dir.toLowerCase().indexOf(rl.toLowerCase()) === 0 && dir.length > rl.length) {
    let cur = rl;
    for (const seg of dir.slice(rl.length).split(/[\\/]+/).filter((x) => x.length > 0)) {
      cur = joinPath(cur, seg);
      parts.push({ label: seg, path: cur });
    }
  }
  return parts;
}

// rootsOf: the project folders of the spaces of this computer, once each. A space with no folder starts at
// the home folder (DOCUMENTED, herdr.d.ts). With no space folder at all, the folder the person picked.
function rootsOf(list, home, picked) {
  const out = [];
  const seen = {};
  for (const s of list || []) {
    if (s.machine !== null && s.machine !== undefined) continue;
    const folder = s.folder ? s.folder : home;
    if (!folder || seen[folder.toLowerCase()]) continue;
    seen[folder.toLowerCase()] = true;
    out.push({ name: s.name || lastPart(folder), folder: folder });
  }
  if (out.length === 0 && picked) out.push({ name: lastPart(picked), folder: picked });
  return out;
}

// openState: whether the button Open is on, and the hover when it is off (rule 19). Each reason has its own
// words. A binary file is off with its reason; a large file is off because the viewer reads up to 1 MiB.
function openState(rules, sel, peek) {
  const w = rules.words;
  const off = (reason) => ({ on: false, reason: reason });
  if (!sel) return off(w.none_selected);
  if (sel.private) return off(w.off_private);
  if (sel.secret) return off(w.off_looks);
  if (sel.link) return off(w.off_link);
  if (sel.type === "dir") return off(w.off_folder);
  if (sel.exists === false || (peek && peek.reason === "gone")) return off(w.off_gone);
  if ((sel.size || 0) > rules.max_file_bytes) return off(w.off_large);
  if (peek && peek.reason === "binary file") return off(w.off_binary);
  // Any other reason is a peek that znd refused or that failed or timed out: the viewer would not read it either.
  if (peek && peek.reason) return off(fill(w.off_peek, { reason: peek.reason }));
  return { on: true, reason: "" };
}

// viewerProps: the props of the viewer for a file: its path.
function viewerProps(path) {
  return { file: path };
}

// viewerSteps: what runs before pane.split opens the viewer. The viewer opens beside a terminal, so while a
// centre view covers the terminals the mod shows Terminals first and keeps that view in znd.view.before, so
// Back returns to it (run B26, step 8). Each mod holds its copy of this function: a mod cannot call another.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
}

// viewOpened: whether this block's view shows now, and whether it just opened (it did not show at the last
// render). The compact panel shows while znd.panel is files; the full view shows while znd.view is files.
function viewOpened(kind, view, wasShown, panel) {
  const shown = kind === "panel" ? panel === "files" : view === "files";
  return { shown: shown, open: shown && !wasShown };
}

// acceptAnswer: a peek or list answer replaces the held one only when it is for the selection that shows now
// and started after the held one started. An older answer never overwrites a newer one.
function acceptAnswer(heldStart, startMs, curKey, answerKey) {
  return curKey === answerKey && startMs > heldStart;
}

// overviewEmpty: the overview with nothing selected: the counts of the outputs read (when there are some) and
// "No file selected". Each line is [text, colour token]. No read, or no store, shows no counts.
function overviewEmpty(rules, st, nowMs) {
  const out = [];
  const d = st && st.doc;
  if (d && (!d.store || d.store === "read")) out.push([compactCounts(rules, d), "text"]);
  out.push([rules.words.select_file, "text_dim"]);
  return out;
}

// overviewRows: the fields of the selected row, each [label, text, colour token, hover]. A private row names no
// path. The age row hovers the exact time (rule 17).
function overviewRows(rules, sel, nowMs) {
  const w = rules.words;
  const out = [];
  if (sel.private) {
    out.push([w.label_name, sel.hidden ? w.name_hidden : w.private, "text"]);
  } else {
    out.push([w.label_name, sel.name, "text"]);
    out.push([w.label_path, sel.path, "text_muted"]);
    if (sel.type !== "dir") out.push([w.label_size, fmtSize(sel.size), "text"]);
  }
  out.push([w.label_age, fmtAge(rules, ageSec(sel.at, nowMs)), "text", fmtExact(Date.parse(sel.at))]);
  if (sel.kind === "output") {
    if (sel.folder) out.push([w.label_folder, sel.folder, "text"]);
    out.push([w.label_agent, sel.agent, "text"]);
    out.push([w.label_calls, String(sel.calls), "text"]);
  }
  return out;
}

// folderTarget: where the button Open folder goes: the root and the folder of the selected file, or why it is off.
// A drive root is never a root (the same rule as the peek).
function folderTarget(rules, sel) {
  const w = rules.words;
  const off = (reason) => ({ on: false, reason: reason, root: "", dir: "" });
  if (!sel) return off(w.none_selected);
  if (sel.private) return off(w.off_private);
  if (!sel.path) return off(w.off_no_folder);
  const dir = sel.type === "dir" ? sel.path : parentOf(sel.path);
  const root = sel.kind === "entry" ? sel.root : peekRoot(sel.path);
  if (!root) return off(w.off_no_folder);
  return { on: true, reason: "", root: root, dir: dir };
}

// previewText: the first lines of the selected file, or why there are none. A secret file reads "not shown".
function previewText(rules, peek) {
  const w = rules.words;
  if (!peek) return w.reading_preview;
  if (peek.reason === "secret file") return w.not_shown;
  if (peek.reason === "gone") return w.gone_preview + (peek.path ? ": " + peek.path : "");
  if (peek.reason) return fill(w.no_preview, { reason: peek.reason });
  return (peek.lines || []).join("\n");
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

// compactRows: the row count of each child of the compact panel: the label row, one card, the foot line.
function compactRows(rules, n) {
  return [1, rules.compact.card_rows, 1];
}

// compactCounts: "1 written | 2 edited | 1 gone" for the rows shown, or the empty state.
function compactCounts(rules, doc) {
  const rows = (doc && doc.outputs) || [];
  if (rows.length === 0) return rules.view_words.empty;
  const n = { written: 0, edited: 0, gone: 0 };
  for (const o of rows) n[o.exists === false ? "gone" : o.kind === "written" ? "written" : "edited"]++;
  return ["written", "edited", "gone"].filter((k) => n[k] > 0)
    .map((k) => fill(rules.words.count_word, { n: n[k], word: rules.file_words[k] })).join(rules.words.counts_sep);
}

// compactLine: one output in the compact card: the word, the name, the age.
function compactLine(rules, o, nowMs) {
  return fill(rules.words.compact_line, { word: kindWord(rules, o.kind, o.exists), name: o.private ? (o.hidden ? rules.words.name_hidden : rules.words.private) : o.name, age: fmtAge(rules, ageSec(o.at, nowMs)) });
}

// selOfOutput and selOfEntry: the one selection shape the overview, the Open button and the peek read.
function selOfOutput(row, o) {
  return { key: row.key, kind: "output", name: o.name, path: o.path || "", type: "file", size: o.size, at: o.at, agent: o.agent, calls: o.calls,
    folder: o.dir ? lastPart(o.dir) : "", exists: o.exists, secret: !!o.secret, private: !!o.private, hidden: !!o.hidden, link: false, root: "" };
}

function selOfEntry(row, e, root) {
  return { key: row.key, kind: "entry", name: e.name, path: e.path || "", type: e.type, size: e.size, at: e.mtime, agent: "", calls: 0,
    exists: true, secret: !!e.secret, private: !!e.private, hidden: !!e.hidden, link: !!e.link, root: root };
}

// firstSelection: the id kept when it is still listed, else the first id, else "" (run B39: a view with rows
// never shows "No ... selected"). Each view mod holds its copy.
function firstSelection(ids, current) {
  const list = ids || [];
  if (current && list.indexOf(current) >= 0) return current;
  return list.length ? list[0] : "";
}

// firstListedSelection: the selection a view with rows starts on. The newest output when outputs are listed,
// else the first entry of the open project folder while the project files show, else null.
function firstListedSelection(rules, outs, listDoc, root, showFiles, nowMs) {
  if (outs.length > 0) {
    const rows = outs.map((o, i) => outputRow(rules, o, nowMs, i));
    const at = rows.findIndex((x) => x.key === firstSelection(rows.map((y) => y.key), ""));
    return at >= 0 ? selOfOutput(rows[at], outs[at]) : null;
  }
  if (!showFiles || !listDoc || !Array.isArray(listDoc.entries) || listDoc.entries.length === 0) return null;
  const rows = listDoc.entries.map((e, i) => entryRow(rules, e, nowMs, i));
  const at = rows.findIndex((x) => x.key === firstSelection(rows.map((y) => y.key), ""));
  return at >= 0 ? selOfEntry(rows[at], listDoc.entries[at], root) : null;
}

// hoverText: the parts of a row hover that are set, joined with " | ".
function hoverText(parts) {
  return parts.filter((p) => p).join(" | ");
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
// with znd on its PATH; otherwise the run is "program not found" and the panel says so.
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

export default class ZndFiles extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "files";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    this.sel = null;
    this.showFiles = false;
    this.peek = null;
    this.peekStart = 0;
    this.peekKey = "";
    this.root = "";
    this.dir = "";
    this.list = null;
    this.listStart = 0;
    this.listKey = "";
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
    const r = await readText(appHome() + "/mods/znd-files/rules.json");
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
    return shared(SLOT) || { outputs: null };
  }

  // maybeRun: one outputs run at a time for both views, kept in the shared slot. force runs it when the view
  // opens, even when the last run is younger than its spacing.
  async maybeRun(force) {
    if (!this.rules) return;
    const st = this.cur();
    const slot = st.outputs;
    if (isBusy(this.rules, slot, Date.now())) return;
    if (!force && !runDue(this.rules, slot, Date.now())) return;
    setShared(SLOT, { outputs: Object.assign({}, slot || { doc: null, err: "", atMs: 0, endMs: 0 }, { running: true, startMs: Date.now() }) });
    const argv = this.rules.argv_outputs.concat(["--since", String(this.rules.outputs_since_hours), "--limit", String(this.rules.outputs_limit)]);
    const res = await znd(this.rules, argv);
    setShared(SLOT, { outputs: nextSlot(this.rules, slot, res, Date.now()) });
  }

  // Redraw: on opening, then 15 s after the last run ended, while a view shows. A 5 s timer only decides whether
  // a run is due (timers are for data only, DOCUMENTED). A hidden window skips the tick, and so does a tick
  // while no view of this mod shows (the on-demand rule: a panel reads only while it shows).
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

  roots() {
    return rootsOf(spaces(), home(), shared("znd.files.picked") || null);
  }

  // loadList: one `znd files list` for a folder of a root, on each folder change. An older answer never
  // overwrites a newer one (start-time compare).
  async loadList(root, dir, cx) {
    if (!this.rules) return;
    const key = root + "|" + dir;
    const start = Date.now();
    this.listKey = key;
    this.root = root;
    this.dir = dir;
    const res = await znd(this.rules, this.rules.argv_list.concat(["--root", root, "--dir", dir]));
    if (!acceptAnswer(this.listStart, start, this.listKey, key)) return;
    this.listStart = start;
    const fail = failText(this.rules, res);
    const p = fail ? { doc: null, err: fail } : parseDoc(this.rules, "entries", res.stdout);
    this.list = { key: key, doc: p.doc, err: p.err };
    cx.notify();
  }

  // loadPeek: one `znd files peek` for the selected file, at most one answer kept, the newest selection wins.
  async loadPeek(sel, cx) {
    this.peek = null;
    this.peekKey = sel.key;
    if (sel.private || sel.secret || sel.link || sel.type === "dir" || !sel.path) {
      this.peek = { lines: [], reason: sel.private ? "private file" : sel.secret ? "secret file" : sel.link ? "link, not followed" : "folder" };
      return;
    }
    const root = sel.kind === "output" ? peekRoot(sel.path) : sel.root;
    if (!root) {
      this.peek = { lines: [], reason: "the folder is a drive root" };
      return;
    }
    const start = Date.now();
    const res = await znd(this.rules, this.rules.argv_peek.concat(["--root", root, "--path", sel.path, "--lines", String(this.rules.peek_lines)]));
    if (!acceptAnswer(this.peekStart, start, (this.sel && this.sel.key) || "", sel.key)) return;
    this.peekStart = start;
    const fail = failText(this.rules, res);
    const p = fail ? { doc: null, err: fail } : parseDoc(this.rules, "lines", res.stdout);
    this.peek = p.doc || { lines: [], reason: p.err };
    cx.notify();
  }

  select(sel, cx) {
    this.sel = sel;
    this.focus.focus();
    cx.spawn(async (cx2) => {
      await this.loadPeek(sel, cx2);
      cx2.notify();
    });
    cx.notify();
  }

  // A single click on an Outputs row selects it, because the row feeds the Open button (rule 13).
  clickOutput(row, o, cx) {
    this.select(selOfOutput(row, o), cx);
  }

  // A single click on a Files row opens a folder and selects a file (rule 13).
  clickEntry(row, e, cx) {
    if (rowAction(e) === "folder") {
      this.sel = null;
      this.peek = null;
      cx.spawn(async (cx2) => {
        await this.loadList(this.root, e.path, cx2);
      });
      cx.notify();
      return;
    }
    this.select(selOfEntry(row, e, this.root), cx);
  }

  enterRoot(folder, cx) {
    this.sel = null;
    this.peek = null;
    this.root = folder;
    this.dir = folder;
    cx.spawn(async (cx2) => {
      await this.loadList(folder, folder, cx2);
    });
    cx.notify();
  }

  leaveRoot(cx) {
    this.sel = null;
    this.peek = null;
    this.root = "";
    this.dir = "";
    this.list = null;
    cx.notify();
  }

  // openFolder shows the folder of the selected file in the project files list, behind the filter chip.
  openFolder(target, cx) {
    if (!target.on) return;
    this.showFiles = true;
    this.root = target.root;
    this.dir = target.dir;
    cx.spawn(async (cx2) => {
      await this.loadList(target.root, target.dir, cx2);
    });
    cx.notify();
  }

  // openFile shows the selected file in a pane at the right. It runs nothing and writes nothing.
  openFile(s) {
    if (!s.on) return;
    this.openInViewer("znd-viewer", s.file);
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
    run("pane.split", { direction: "right", mod: mod, props: viewerProps(file) });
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

  // refresh: the Refresh button. It runs the outputs read at once (a read in flight makes this a no-op, and the
  // button is off then) and reads the folder shown again.
  refresh(cx) {
    cx.spawn(async (cx2) => {
      await this.maybeRun(true);
      cx2.notify();
    });
    if (this.root) {
      cx.spawn(async (cx2) => {
        await this.loadList(this.root, this.dir, cx2);
      });
    }
    cx.notify();
  }

  // back: the view before the full Files view, else Terminals.
  back() {
    const v = String(shared("znd.view.before") || "terminals");
    const child = v !== "files" && ["terminals", "settings", "burn", "git", "rules", "skills", "machine", "run", "world"].indexOf(v) >= 0 ? v : "terminals";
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
    // With one project open its folder is listed at once; several projects give a list of them first.
    const roots = this.roots();
    if (this.kind === "files" && vo.shown && roots.length === 1 && !this.root && this.showFiles) this.enterRoot(roots[0].folder, cx);
    // A first selection: the newest output, so the detail never says "No file selected" while outputs exist.
    const od = this.cur().outputs;
    const outs = od && od.doc && Array.isArray(od.doc.outputs) ? od.doc.outputs : [];
    if (this.kind === "files" && !this.sel) {
      const first = firstListedSelection(this.rules, outs, this.root && this.list ? this.list.doc : null, this.root, this.showFiles, Date.now());
      if (first) {
        this.sel = first;
        cx.spawn(async (cx2) => { await this.loadPeek(first, cx2); cx2.notify(); });
      }
    }
    return this.kind === "panel" ? this.renderCompact(cx) : this.renderFull(cx, roots);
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

  // renderCompact: the compact panel of the cockpit. Three children of whole grid rows (gridPlan): the label
  // row, one card (the counts, the newest outputs), the foot line.
  renderCompact(cx) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const st = this.cur().outputs;
    const now = Date.now();
    const plan = gridPlan(r, compactRows(r, 0));
    const count = countLine(r, st, now);
    const src = st && st.doc ? sourceLine(r, st, now) : "";
    const head = h_flex().h(plan[0].height).items_center().gap(8)
      .child(this.label(w.panel_label, "accent")).child(div().flex_1())
      .child(headState(src, src, (el) => this.ui(el, 11, "text_muted"), (x) => x));
    const card = v_flex().id("files-card").h(plan[1].height).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden();
    const doc = st && st.doc;
    if (!doc || (doc.store && doc.store !== "read")) {
      card.child(fitRow(r.grid.row, this.mono(div().flex_1().min_w(0).truncate().tooltip(count.text), 13, count.tone).child(readingText(count.text, this.tok("text_muted"), !this.rules.reduced_motion))));
      const tail = st && st.err ? pathNote(r, st.err) : "";
      if (tail) card.child(this.ui(div().h(r.grid.row * 2).tooltip(tail), 11, "text_muted").child(tail));
    } else {
      const counts = compactCounts(r, doc);
      card.child(fitRow(r.grid.row, this.mono(div().flex_1().min_w(0).truncate().tooltip(counts), 12, "text").child(counts)));
      doc.outputs.slice(0, r.compact.max_rows).forEach((o) => {
        const row = outputRow(r, o, now);
        const text = compactLine(r, o, now);
        card.child(h_flex().h(r.grid.row).items_center().gap(8)
          .child(this.mono(div().flex_none(), 12, row.token).child(row.mark))
          .child(this.ui(div().flex_1().truncate().tooltip(text), 12, "text").child(text)));
      });
    }
    return v_flex().id("files-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).child(head).child(card)
      .when(!!doc && !!doc.walls_error, (el) => el.child(this.ui(div().tooltip(doc.walls_error), 11, "warn").child(fill(w.names_hidden, { why: doc.walls_error }))))
      .child(fitRow(plan[2].height, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_compact), 11, "text_muted").child(w.foot_compact)));
  }

  // renderFull: the full view, the shared layout of run B27: the head row (Back, the count line, Refresh), the
  // body (the Outputs section, the path row and the Files list left, the overview of the selected row right,
  // each scrolling inside itself) and the foot strip across the full width (Open, or the one muted line).
  renderFull(cx, roots) {
    const r = this.rules;
    const w = r.words;
    const st = this.cur().outputs;
    const now = Date.now();
    const count = countLine(r, st, now);
    const tail = st && st.err ? pathNote(r, st.err) : "";
    const busy = isBusy(r, st, now);
    const head = [
      this.button("files-back", w.back, () => this.back(), true, true),
      this.mono(div().flex_1().truncate().tooltip(count.text + (tail ? " | " + tail : "")), 12, count.tone).child(readingText(count.text, this.tok("text_muted"), !this.rules.reduced_motion)),
      this.button("files-refresh", w.refresh, (e, cx2) => this.refresh(cx2), !busy, true, w.reading),
    ];
    const sel = this.sel;
    const open = sel ? openState(r, sel, this.peek) : null;
    const target = folderTarget(r, sel);
    const foot = open ? [h_flex().h(r.row_px).flex_none().gap(8).items_center()
      .child(this.button("files-open", w.open, () => this.openFile({ on: open.on, file: sel.path }), open.on, false, open.reason))
      .child(this.button("files-open-folder", w.open_folder, (e, cx2) => this.openFolder(target, cx2), target.on, true, target.reason))] : [];
    // The outputs of the last 24 h lead; the project files sit behind the filter chip.
    const filter = h_flex().id("files-filter-row").h(r.chips_px).px(8).items_center().flex_none()
      .child(this.button("files-filter", w.show_files, (e, cx2) => { this.showFiles = !this.showFiles; cx2.notify(); }, true, !this.showFiles));
    const body = [this.renderOutputs(st, now), filter].concat(this.showFiles ? [this.renderPath(roots), this.renderFiles(roots, now)] : []);
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    return fullLayout(ui, r.grid, {
      id: "files", head: head, list: body, detail: this.renderOverview(now),
      foot: foot, footRows: r.foot_rows,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty), 11, "text_muted").child(w.foot_empty),
      listPx: listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW)), onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
      .on_mouse_down("back", () => this.back())
      .on_window_mouse_up("back", () => this.back());
  }

  column(cols) {
    const r = this.rules;
    const row = h_flex().h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"));
    cols.forEach((c) => {
      const d = this.mono(div(), 12, "text_dim").child(String(c[0]).toUpperCase());
      row.child(c[1] ? d.w(c[1]) : d.flex_1());
    });
    return row;
  }

  // renderOutputs: one dense row per output, newest first. A single click selects the row (rule 13).
  renderOutputs(st, now) {
    const r = this.rules;
    const w = r.words;
    const c = r.outputs_columns;
    const doc = st && st.doc;
    const list = v_flex().flex_1().overflow_y_scrollbar();
    const outs = doc && Array.isArray(doc.outputs) ? doc.outputs.slice(0, MAX_ROWS) : [];
    if (doc && doc.walls_error) {
      list.child(this.ui(div().px(8).pt(4).tooltip(doc.walls_error), 12, "warn").child(fill(w.names_hidden, { why: doc.walls_error })));
    }
    if (!doc && st && st.err) {
      list.child(this.ui(div().px(8).pt(4).tooltip(st.err), 13, "warn").child(r.view_words.error));
      list.child(this.ui(div().px(8).tooltip(r.view_words.error_todo), 11, "text_muted").child(r.view_words.error_todo));
    }
    if (doc && outs.length === 0 && (!doc.store || doc.store === "read")) {
      list.child(this.ui(div().px(8).pt(4).tooltip(r.view_words.empty), 13, "text_muted").child(r.view_words.empty));
      list.child(this.ui(div().px(8).tooltip(w.empty_help), 11, "text_muted").child(w.empty_help));
    }
    outs.forEach((o, i) => {
      const row = outputRow(r, o, now, i);
      const selected = this.sel && this.sel.key === row.key;
      const tip = row.private ? row.name : row.path;
      list.child(h_flex().id("files-out-" + row.key).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("row-" + row.key))
        .bg(selected ? this.tok("surface_selected") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .on_click((e, cx2) => this.clickOutput(row, o, cx2))
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter") this.clickOutput(row, o, cx2);
        })
        .child(this.mono(div().w(72).flex_none().tooltip(row.word), 11, row.token).child(row.mark + " " + row.word))
        .child(this.cond(div().flex_1().min_w(0).truncate(), 12, "text").tooltip(hoverText([tip, row.folder, row.agent])).child(row.name))
        .child(this.mono(div().w(52).flex_none().tooltip(row.ageTitle), 11, "text_muted").child(row.age)));
    });
    return v_flex().id("files-outputs").h(r.outputs_px).w_full().flex_none().overflow_hidden()
      .child(h_flex().h(r.row_px).px(8).items_center().child(this.label(w.outputs_label, "accent")))
      .child(this.column([[c[0], 72], [c[1]], [c[2], 52]]))
      .child(list);
  }

  // renderPath: the folder shown as clickable parts, above the Files list. Back leaves the view, so this is how
  // a person goes up (rule 14). The parts are links with the focus ring.
  renderPath(roots) {
    const r = this.rules;
    const w = r.words;
    const row = h_flex().h(r.row_px).px(8).gap(6).items_center().flex_none().overflow_hidden().bg(this.tok("surface_raised"));
    row.child(this.label(w.files_label, "accent"));
    const part = (id, text, onClick) => this.ui(div().id(id).flex_none().truncate().track_focus(this.fh(id))
      .hover((s) => s.text_color(this.tok("accent")))
      .focus((s) => s.border_1().border_color(this.tok("text")))
      .tooltip(text)
      .on_click((e, cx2) => onClick(cx2))
      .on_key_down((e, cx2) => {
        if (e.keystroke === "enter") onClick(cx2);
      }), 12, "text").child(text);
    if (roots.length > 1) {
      row.child(part("files-path-projects", w.projects, (cx2) => this.leaveRoot(cx2)));
    }
    if (this.root) {
      pathParts(this.root, this.dir).forEach((p, i) => {
        row.child(this.ui(div().flex_none(), 12, "text_muted").child("/"));
        row.child(part("files-path-" + i, p.label, (cx2) => {
          this.sel = null;
          this.peek = null;
          cx2.spawn(async (cx3) => { await this.loadList(this.root, p.path, cx3); });
          cx2.notify();
        }));
      });
    }
    return row;
  }

  // renderFiles: the folders of the open projects, or the entries of the folder shown. A folder of 500 or more
  // entries shows 500 and "showing 500 of N".
  renderFiles(roots, now) {
    const r = this.rules;
    const w = r.words;
    const c = r.files_columns;
    const list = v_flex().w_full();
    if (roots.length === 0) {
      list.child(this.ui(div().p(10), 13, "text_muted").child(w.no_project));
      list.child(h_flex().px(10).gap(8).items_center()
        .child(this.button("files-pick", w.pick_folder, (e, cx2) => {
          cx2.spawn(async (cx3) => {
            const p = await pickFolder({ prompt: w.pick_folder });
            if (p) setShared("znd.files.picked", p);
            cx3.notify();
          });
        }, true, true))
        .child(this.ui(div().flex_1().truncate().tooltip(w.pick_hint), 11, "text_muted").child(w.pick_hint)));
    } else if (!this.root) {
      roots.slice(0, MAX_ROWS).forEach((p) => {
        list.child(h_flex().id("files-root-" + p.folder).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("root-" + p.folder))
          .hover((s) => s.bg(this.tok("surface_hover")))
          .on_click((e, cx2) => this.enterRoot(p.folder, cx2))
          .on_key_down((e, cx2) => {
            if (e.keystroke === "enter") this.enterRoot(p.folder, cx2);
          })
          .child(this.mono(div().flex_none(), 12, "text_muted").child(String.fromCodePoint(r.marks.dir)))
          .child(this.cond(div().flex_1().truncate().tooltip(p.folder), 13, "text").child(p.name)));
      });
    } else if (this.list && this.list.err) {
      list.child(this.ui(div().p(10).tooltip(this.list.err), 13, "warn").child(this.list.err));
    } else if (!this.list || !this.list.doc) {
      list.child(this.ui(div().p(10), 13, "text_muted").child(w.reading));
    } else {
      const entries = this.list.doc.entries.slice(0, MAX_ROWS);
      entries.forEach((ent, i) => {
        const row = entryRow(r, ent, now, i);
        const selected = this.sel && this.sel.key === row.key;
        const tip = row.private ? row.name : row.link ? row.path + " (" + w.link_mark + ")" : row.path;
        list.child(h_flex().id("files-ent-" + row.key).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("row-" + row.key))
          .bg(selected ? this.tok("surface_selected") : this.tok("surface"))
          .hover((s) => s.bg(this.tok("surface_hover")))
          .on_click((e, cx2) => this.clickEntry(row, ent, cx2))
          .on_key_down((e, cx2) => {
            if (e.keystroke === "enter") this.clickEntry(row, ent, cx2);
          })
          .child(this.mono(div().flex_none(), 12, "text_muted").child(row.mark))
          .child(this.cond(div().flex_1().truncate().tooltip(tip), 13, "text").child(row.name))
          .child(this.mono(div().w(70).flex_none(), 12, "text_muted").child(row.size))
          .child(this.mono(div().w(60).flex_none().tooltip(row.ageTitle), 12, "text_muted").child(row.age)));
      });
      if (this.list.doc.truncated) {
        const more = "showing " + this.list.doc.entries.length + " of " + this.list.doc.total;
        list.child(this.mono(div().h(r.row_px).px(8).flex().items_center(), 12, "text_muted").child(more));
      }
    }
    return v_flex().w_full().child(this.column([[c[0]], [c[1], 70], [c[2], 60]])).child(list);
  }

  // renderOverview: the children of the detail section, always shown. For the selected row: its fields and the
  // first lines of the file. Nothing selected: "No file selected". The button Open is in the foot strip.
  renderOverview(now) {
    const r = this.rules;
    const w = r.words;
    const box = [];
    const sel = this.sel;
    if (!sel) {
      for (const l of overviewEmpty(r, this.cur().outputs, now)) box.push(this.ui(div().tooltip(l[0] === w.select_file ? w.detail_hover : l[0]), 12, l[1]).child(l[0]));
      return box;
    }
    for (const l of overviewRows(r, sel, now)) {
      box.push(h_flex().min_h(r.row_px).gap(8).items_start()
        .child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(l[0]))
        .child(this.ui(div().flex_1().tooltip(l[3] || l[1]), 12, l[2]).child(l[1])));
    }
    const text = previewText(r, this.peek);
    box.push(this.ui(div().id("files-preview").tooltip(text), 12, this.peek && this.peek.reason ? "text_muted" : "text").child(readingText(text, this.tok("text_muted"), !this.rules.reduced_motion)));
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
