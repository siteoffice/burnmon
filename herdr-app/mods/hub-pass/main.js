// hub-pass: the Herdr mod of the Hub pass view, the child hub-pass of the centre stack of the cockpit.
//
// It runs one read command, `znd hub show --json`, and draws the document: for the open project that is a hub,
// how many briefs are new or changed, how many per project, how old the oldest one is, and when the last pass
// ran. It says in one look whether today's pass is done, waiting or late. Two buttons show a brief or the inbox
// file in a pane at the right through the viewer mod of Herdr; a third, Refresh, reads again at once. The view
// only reads: no button changes a file, runs the sweep or marks a brief, so there is no confirm and no audit
// line. The mod runs only `znd` and writes no file.
//
// A headline can name a person or a client. It stays in this instance: the mod never puts the document into a
// shared value, a log line or another mod. The view reads only while it shows (the on-demand rule).
//
// A second read command, `znd hub deadlines --json --root <hub>`, lists the open rows of DEADLINES.md of the shown
// hub. The full view draws them as a Deadlines section under the briefs; the compact card shows the nearest open
// date with its project. It only reads, as the first one does.
//
// The pure rules sit at the top as plain functions (the state, the state line, the rows, the detail, the Open
// state, the redraw rule, the answer order); the Go tests run them in node. The class below only draws and
// calls them. Words, limits and the argument list live in rules.json.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, exec, readTextFile, checking, theme, run, props, shared, setShared, spaces, panes, focused, window, settings, fonts } from "herdr";

const PROGRAM = "znd";
const VIEW = "hub-pass";
const PANEL = "pass";
// The nearest open date, written after each deadlines read for the banner of next-move (run B47).
const DEADLINE_SLOT = "znd.deadline.next";
const MAX_ROOTS = 12;
// One focus handle per listed row, per chip and per button, so Tab reaches every row (a row past the pool would
// share the root handle).
const FOCUS_HANDLES = 200 * 2 + 12 * 2 + 24;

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

function joinPath(dir, name) {
  const sep = dir.indexOf("\\") >= 0 ? "\\" : "/";
  return /[\\/]$/.test(dir) ? dir + name : dir + sep + name;
}

// parseDoc: the document of znd hub show, or the reason it cannot be read.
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

// errorText: the one line for a non-zero exit of znd hub show.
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
// muted chip and is never passed to znd (row H3 is not measured; the empty folder of herdr.d.ts means home).
function rootsOf(list) {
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
  return out;
}

// chipState: a chip of a space with no folder or of a folder that is not a hub is muted, with its hover.
function chipState(rules, chip, rootDoc) {
  if (!chip.folder) return { muted: true, hover: rules.words.no_folder };
  if (rootDoc && rootDoc.has_hub === false) return { muted: true, hover: rules.words.chip_not_hub };
  return { muted: false, hover: "" };
}

// waitLine: the state line while no document shows: a failed run keeps its words, no space and spaces with no
// folder each have their own sentence, else the first read is going. Never "reading" for good.
function waitLine(rules, ctx) {
  const w = rules.words;
  if (ctx.err) return { text: rules.view_words.error + ": " + ctx.err, token: "warn", hover: rules.view_words.error_todo };
  const chips = ctx.chips || [];
  if (!chips.length) return { text: w.no_space, token: "text_muted" };
  if (!chips.some((c) => c.folder)) return { text: w.no_folders, token: "text_muted" };
  return { text: fill(rules.view_words.loading, { source: "znd hub" }), token: "text_muted" };
}

// stateView: the word, the shape and the colour token of a pass state. A state is never colour alone.
function stateView(rules, s) {
  const shape = rules.state_shapes[s] || "question";
  return { word: rules.state_words[s] || rules.state_words.unknown, shape: shape, mark: rules.marks[shape], token: rules.state_tokens[s] || "text_muted" };
}

function midnightOf(dateStr) {
  const p = String(dateStr || "").split("-");
  const t = new Date(Number(p[0]), Number(p[1]) - 1, Number(p[2])).getTime();
  return isNaN(t) ? NaN : t;
}

// ageOfDate: the age of a date as text, from the start of that local day, or "" for a date that does not parse.
function ageOfDate(rules, dateStr, nowMs) {
  const t = midnightOf(dateStr);
  return isNaN(t) ? "" : fmtAge(rules, (nowMs - t) / 1000);
}

// exactIso: the exact time of an ISO string znd printed in local time, as "2026-12-10 09:00:00" (rule 17).
function exactIso(iso) {
  return String(iso || "").slice(0, 19).replace("T", " ");
}

// countsText: "3 new, 1 changed"; a zero count of changed is left out.
function countsText(rules, n, c) {
  const w = rules.words;
  const parts = [fill(w.count_new, { n: n || 0 })];
  if (c > 0) parts.push(fill(w.count_changed, { n: c }));
  return parts.join(w.line_sep);
}

// lastPassText: the last pass in plain words: its age in hours or days (rule 17); an older znd that gives only the
// date reads today, yesterday or N d ago; or none recorded.
function lastPassText(rules, root, nowMs) {
  const w = rules.words;
  const t = midnightOf(root.last_pass);
  if (!root.last_pass || isNaN(t)) return w.pass_none;
  // The exact time of the pass, when znd gives it: rule 17 reads hours under two days, else days.
  const at = root.last_pass_at ? Date.parse(root.last_pass_at) : NaN;
  if (!isNaN(at) && nowMs >= at) return fill(w.pass_ago, { age: fmtAge(rules, (nowMs - at) / 1000) });
  const today = new Date(nowMs);
  const days = Math.round((new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime() - t) / 86400000);
  if (days <= 0) return w.pass_today;
  if (days === 1) return w.pass_yesterday;
  return fill(w.pass_days, { n: days });
}

// snapshotAgeSec: the age znd reported plus the time since the read. readMs 0 means no time has passed.
function snapshotAgeSec(root, nowMs, readMs) {
  const since = readMs ? Math.max(0, (nowMs - readMs) / 1000) : 0;
  return Math.max(0, Number(root.snapshot_age_seconds) || 0) + since;
}

// stateLine: the one row of the state: the word with its shape, the project, the facts in plain words and the
// source (rule 20). Past 24 hours the extra line says the inbox file is old. The hover holds the exact time of
// the snapshot (rule 17).
function stateLine(rules, name, root, nowMs, readMs) {
  const w = rules.words;
  const sv = stateView(rules, root.pass_state);
  const age = snapshotAgeSec(root, nowMs, readMs);
  const old = age > rules.old_snapshot_hours * 3600;
  const facts = [];
  if (root.pass_state !== "empty") facts.push(countsText(rules, root.counts.new, root.counts.changed));
  facts.push(lastPassText(rules, root, nowMs));
  // A snapshot with no time has no age: say so, never "as of 0 s ago".
  facts.push(root.generated_at ? fill(w.line_source, { age: fmtAge(rules, age) }) : w.line_nosource);
  facts.push(w.line_from);
  const extra = [old ? w.old_file : "", root.problem || ""].filter((x) => x).join(" ");
  return {
    text: sv.word + " " + String.fromCodePoint(sv.mark) + " | " + name + ": " + facts.join(w.line_sep),
    token: sv.token,
    hover: (root.generated_at ? w.line_source.replace("{age} ago", "") + exactIso(root.generated_at) : "") +
      (root.last_pass_at ? (root.generated_at ? " | " : "") + fill(w.hover_pass, { time: exactIso(root.last_pass_at) }) : ""),
    old: old,
    extra: extra,
  };
}

// projectRows: one row per project that has new or changed briefs, in the order znd returns them, with the age
// of its oldest brief.
function projectRows(rules, root, nowMs) {
  return (root.projects || []).map((p) => ({
    key: p.project, project: p.project, new: p.new, changed: p.changed,
    age: ageOfDate(rules, p.oldest, nowMs), ageTitle: p.oldest || "",
  }));
}

// briefKey: the project is part of the key, because two projects can each list a brief with one file name.
function briefKey(project, file, kind) {
  return project + "|" + file + "|" + kind;
}

// briefRows: the briefs in one list, newest first; on one day the new ones come first, each in the file order.
// At most max_rows rows.
function briefRows(rules, root) {
  const rows = [];
  for (const kind of ["new", "changed"]) {
    for (const it of root[kind] || []) {
      rows.push({
        key: briefKey(it.project, it.file, kind), kind: kind, date: it.date, project: it.project, file: it.file, rel: it.rel, headline: it.headline,
        word: rules.brief_words[kind], token: rules.brief_tokens[kind],
      });
    }
  }
  rows.sort((a, b) => (a.date < b.date ? 1 : a.date > b.date ? -1 : 0));
  return rows.slice(0, rules.max_rows);
}

// listFooter: "showing 200 of N" when the list holds fewer rows than the counts say, else "".
function listFooter(rules, root, shown) {
  const total = (root.counts.new || 0) + (root.counts.changed || 0);
  return total > shown ? fill(rules.words.footer, { shown: shown, total: total }) : "";
}

// firstBrief: the selection a hub with briefs starts on: the one kept when set, else the newest brief, else null.
function firstBrief(rules, root, sel) {
  if (sel) return sel;
  const first = firstSelection(briefRows(rules, root).map((b) => b.key), "");
  return first ? { kind: "brief", key: first } : null;
}

// previewLines: the first lines of a brief for the detail (run B43): at most brief_preview.max_lines lines and
// brief_preview.max_bytes bytes (UTF-8), the text cut at the byte limit, trailing empty lines dropped. A missing text is [].
function previewLines(rules, text) {
  const cap = rules.brief_preview;
  let t = text == null ? "" : String(text);
  let bytes = 0;
  let end = 0;
  for (; end < t.length; end++) {
    const c = t.charCodeAt(end);
    bytes += c < 0x80 ? 1 : c < 0x800 ? 2 : c >= 0xd800 && c < 0xdc00 ? 4 : c >= 0xdc00 && c < 0xe000 ? 0 : 3;
    if (bytes > cap.max_bytes) break;
  }
  t = t.slice(0, end);
  const lines = t.split(/\r?\n/);
  while (lines.length && lines[lines.length - 1] === "") lines.pop();
  return lines.slice(0, cap.max_lines);
}

// canPreview: a brief is read for the preview only when it has a file and its headline is not the hidden word: the wall
// hides a headline with a wall term, and the first lines of that file would show the term (B43.3 F1).
function canPreview(rules, b) {
  return !!(b && b.rel && b.headline !== rules.words.hidden);
}

// previewRows: the detail rows of the preview for the brief with this key: the lines, the reading sentence while the
// read runs, or the error sentence. [] for another brief or no preview (run B43). pv is { key, state, lines, err }.
function previewRows(rules, pv, key) {
  const w = rules.words;
  if (!pv || pv.key !== key) return [];
  if (pv.state === "reading") return [["", w.preview_reading, "text_dim"]];
  if (pv.state === "error") return [["", w.preview_error + ": " + pv.err, "warn"]];
  return pv.lines.map((l) => ["", l, "text_muted"]);
}

// detailRows: the fields of the selection, each [label, text, colour token, hover]. Nothing selected shows the
// counts, the last pass date, the oldest waiting age and "No brief selected". A brief shows its preview under the
// headline (run B43); pv is the preview slot of the view.
function detailRows(rules, root, sel, nowMs, pv) {
  const w = rules.words;
  const rows = briefRows(rules, root);
  if (sel && sel.kind === "brief") {
    const b = rows.find((r) => r.key === sel.key);
    if (b) {
      return [[w.label_date, b.date, "text"], [w.label_project, b.project, "text"], [w.label_headline, b.headline, "text"]]
        .concat(previewRows(rules, pv, b.key))
        .concat([[w.label_file, b.file, "text_muted"], [w.label_state, b.word, b.token]]);
    }
  }
  if (sel && sel.kind === "project") {
    const p = (root.projects || []).find((x) => x.project === sel.key);
    if (p) {
      return [[w.label_project, p.project, "text"], [w.label_counts, countsText(rules, p.new, p.changed), "text"],
        [w.label_oldest, p.oldest, "text", ageOfDate(rules, p.oldest, nowMs)]];
    }
  }
  const oldest = oldestWaiting(rules, root, nowMs);
  return [[w.label_counts, countsText(rules, root.counts.new, root.counts.changed), "text"],
    [w.label_last_pass, root.last_pass || w.pass_none, "text", root.last_pass_at ? exactIso(root.last_pass_at) : ""],
    [w.label_waiting, oldest[0], "text", oldest[1]], ["", w.select_brief, "text_dim"]];
}

// oldestWaiting: the age of the oldest new brief as [text, hover] (rule 17: hours under two days, the date on hover).
// An older znd with only whole days still reads; no new brief reads a dash.
function oldestWaiting(rules, root, nowMs) {
  if (root.oldest_new) {
    const a = ageOfDate(rules, root.oldest_new, nowMs);
    if (a) return [a, root.oldest_new];
  }
  if (root.oldest_new_days !== null && root.oldest_new_days !== undefined) return [root.oldest_new_days + " d", ""];
  return ["-", ""];
}

// openState: whether Open brief is on, and the hover when it is off (rule 19). A project row is not a brief.
function openState(rules, root, sel) {
  const w = rules.words;
  const off = (reason) => ({ on: false, reason: reason });
  if (!sel || sel.kind !== "brief") return off(w.off_select);
  const b = briefRows(rules, root).find((r) => r.key === sel.key);
  if (!b) return off(w.off_select);
  if (!b.rel) return off(w.off_outside);
  return { on: true, reason: "" };
}

// inboxState: Open inbox file is off with its hover when the root is not a hub.
function inboxState(rules, root) {
  if (!root || root.has_hub !== true) return { on: false, reason: rules.words.off_inbox };
  return { on: true, reason: "" };
}

// briefFile: the dev root (the parent of the hub folder) joined with the rel of a brief, in the separators of
// the folder.
function briefFile(folder, rel) {
  const sep = String(folder).indexOf("\\") >= 0 ? "\\" : "/";
  return joinPath(parentOf(folder), String(rel).split("/").join(sep));
}

function inboxFile(folder) {
  return joinPath(joinPath(folder, "03_logs"), "hub_inbox.md");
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
// The compact panel (kind panel) shows while the panel column holds Pass (znd.panel), the full view (kind
// hub-pass) while the centre stack holds it (znd.view); a hidden view reads nothing.
function viewOpened(view, wasShown, kind, panel) {
  const shown = kind === "panel" ? String(panel || "") === PANEL : view === VIEW;
  return { shown: shown, open: shown && !wasShown };
}

// gridH: the height of n whole grid rows with the gaps between them (rule 21).
function gridH(rules, n) {
  return n * rules.grid.row + Math.max(0, n - 1) * rules.grid.gap;
}

// dayOf: the local day of a time as YYYY-MM-DD, the form a deadline date has.
function dayOf(ms) {
  const d = new Date(ms);
  return d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate());
}

// deadlineRows: the rows of the deadlines document in the order znd returns them (date, nearest first). A row dated
// today or earlier needs you now: the needs-you colour and the square mark (rule A6). Other rows get the round mark
// and the text colour. A state is never colour alone: each row shows its state word and its mark.
function deadlineRows(rules, doc, todayStr) {
  const w = rules.words;
  return ((doc && doc.rows) || []).map((r) => {
    const needs = !!r.date && r.date <= todayStr;
    const item = r.item === "private row" ? w.private_row : r.item;
    return {
      key: "dl|" + r.line, date: r.date || w.no_date, rawDate: r.date || "", state: r.state, word: w["deadline_" + r.state] || r.state,
      project: r.project || "", item: item, line: r.line, needs: needs,
      mark: rules.deadline_marks[needs ? "square" : "round"], token: needs ? "state_needs_you" : "text",
      hover: item + " | " + fill(w.line_hover, { line: r.line }),
    };
  });
}

// nearestDeadline: the one line of the compact card: the nearest open date with its project, or the sentence that
// says no row has a date. A date of today or earlier takes the needs-you colour.
function nearestDeadline(rules, doc, todayStr) {
  const w = rules.words;
  let best = null;
  for (const r of (doc && doc.rows) || []) {
    if (r.date && (!best || r.date < best.date)) best = r;
  }
  if (!best) return { text: w.compact_none, token: "text_muted" };
  return { text: fill(w.next_deadline, { date: best.date, project: best.project || "" }).trim(), token: best.date <= todayStr ? "state_needs_you" : "text" };
}

// nextDateLine (run B47): the nearest dated row as its date alone (no project name leaves the panel), or "" when no row has a date on or after today. The Hub pass
// writes it to the shared slot DEADLINE_SLOT after each deadlines read; the banner of next-move shows it.
function nextDateLine(rules, doc, todayStr) {
  let best = null;
  for (const r of (doc && doc.rows) || []) {
    if (todayStr && r.date && r.date < todayStr) continue;
    if (r.date && (!best || r.date < best.date)) best = r;
  }
  return best ? best.date : "";
}

// deadlineState: what the Deadlines section shows for the shown hub folder: its rows, one note line and the
// footer. A list that belongs to another folder is not shown. A failed run keeps the last good list and the note
// says why, so old data never looks fresh.
function deadlineState(rules, dl, folder, todayStr) {
  const w = rules.words;
  if (!dl || dl.folder !== folder) return { rows: [], note: w.reading, footer: "" };
  if (!dl.doc) return { rows: [], note: dl.err || w.reading, footer: "" };
  const rows = deadlineRows(rules, dl.doc, todayStr);
  const total = dl.doc.total || 0;
  return {
    rows: rows,
    note: dl.err || dl.doc.problem || (rows.length ? "" : w.no_deadlines),
    footer: total > rows.length ? fill(w.footer, { shown: rows.length, total: total }) : "",
  };
}

// nextDeadlines: the slot of the deadlines list after a run for one folder. A good run replaces the list. A failed
// run keeps the last good list of the same folder and sets the error; a list of another folder is dropped.
function nextDeadlines(rules, dl, folder, res, endMs) {
  const old = dl && dl.folder === folder ? dl : { doc: null, atMs: 0 };
  let err = "";
  let doc = old.doc;
  let atMs = old.atMs;
  if (res.rejected) {
    err = rejectedText(rules, res.stderr);
  } else if (res.code !== 0) {
    const line = firstLine(res.stderr);
    err = rules.words.deadlines_err + (line ? ": " + line : "");
  } else {
    const p = parseDeadlines(rules, res.stdout);
    err = p.err;
    if (p.doc) {
      doc = p.doc;
      atMs = endMs;
    }
  }
  return { folder: folder, doc: doc, err: err, atMs: atMs, endMs: endMs, running: false };
}

// deadlinesStale: true when the deadlines slot holds another folder than the shown one, which happens when a run for hub
// A ends after the chip of hub B was picked. The list of B then has to run once more.
function deadlinesStale(dl, shownFolder) {
  return !!(dl && shownFolder && dl.folder !== shownFolder);
}

// parseDeadlines: the document of znd hub deadlines, or the reason it cannot be read.
function parseDeadlines(rules, text) {
  if (!String(text || "").trim()) return { doc: null, err: rules.words.no_output };
  let doc = null;
  try {
    doc = JSON.parse(text);
  } catch (e) {
    return { doc: null, err: rules.words.bad_output };
  }
  if (!doc || !Array.isArray(doc.rows)) return { doc: null, err: rules.words.bad_output };
  return { doc: doc, err: "" };
}

// keepSelection: the selection survives a redraw when its brief or project still exists, else it is cleared.
function keepSelection(sel, root) {
  if (!sel || !root) return null;
  if (sel.kind === "brief") {
    const has = ["new", "changed"].some((k) => (root[k] || []).some((it) => briefKey(it.project, it.file, k) === sel.key));
    return has ? sel : null;
  }
  return (root.projects || []).some((p) => p.project === sel.key) ? sel : null;
}

// emptyText: the sentence of an empty list: no project, not a hub, a refused or unreadable file, or nothing
// waiting. "" means the list has rows or the first read is still going.
function emptyText(rules, ctx) {
  const w = rules.words;
  if (!ctx.spaces) return w.no_space;
  const root = ctx.root;
  if (!root) return "";
  if (root.has_hub === false) return w.not_hub;
  const none = (root.new || []).length + (root.changed || []).length === 0;
  if (root.problem && none) return root.problem + ". " + w.problem_tail;
  if (none && root.pass_state === "empty") return rules.view_words.empty;
  return "";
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

export default class HubPass extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "hub-pass";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    this.st = null;
    this.heldStart = 0;
    this.dl = null;
    this.dlHeld = 0;
    this.runFolders = [];
    this.chipFolder = "";
    this.sel = null;
    this.preview = null;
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
      // One read at load, so the banner has a date before this panel is first shown (run B47).
      await this.maybeRun(true);
      cx2.notify();
      this.startTimer(cx2);
    });
  }

  async loadStatic() {
    const r = await readText(appHome() + "/mods/hub-pass/rules.json");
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
    return rootsOf(spaces());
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
    await this.runDeadlines();
  }

  // runDeadlines: the second read command, for the hub folder that shows: one run at a time, the answer of a later
  // run is never overwritten by an earlier one. A shown chip that is no hub has no list to read.
  async runDeadlines() {
    if (!this.rules) return;
    const sh = this.shown(this.chips());
    const folder = sh.chip && sh.doc && sh.doc.has_hub ? sh.chip.folder : "";
    if (!folder) return;
    const now = Date.now();
    const prev = this.dl;
    if (isBusy(this.rules, prev, now)) return;
    this.dl = Object.assign({}, prev || { folder: folder, doc: null, err: "", atMs: 0, endMs: 0 }, { running: true, startMs: now });
    const res = await znd(this.rules, this.rules.deadlines_argv.concat(["--root", folder]));
    if (!acceptAnswer(this.dlHeld, now)) return;
    this.dlHeld = now;
    this.dl = nextDeadlines(this.rules, prev, folder, res, Date.now());
    // The banner of next-move shows the nearest open date under "Nothing waits on you" (run B47). A failed read
    // with no list yet leaves the slot as it was.
    if (this.dl.doc) setShared(DEADLINE_SLOT, nextDateLine(this.rules, this.dl.doc, dayOf(Date.now())));
    // The chip may have changed while this run went; read the list of the hub that shows now (once per change).
    const sh2 = this.shown(this.chips());
    if (deadlinesStale(this.dl, sh2.chip && sh2.doc && sh2.doc.has_hub ? sh2.chip.folder : "")) await this.runDeadlines();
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

  // shown: the chip shown and its document. The shown chip is the one the person picked, else the first hub,
  // else the first chip. A chip with no folder has no document.
  shown(chips) {
    const docs = (this.st && this.st.doc && this.st.doc.roots) || [];
    const docOf = (c) => {
      const i = this.runFolders.indexOf(c.folder);
      return c.folder && i >= 0 ? docs[i] || null : null;
    };
    let pick = chips.find((c) => c.folder && c.folder === this.chipFolder);
    if (!pick) pick = chips.find((c) => docOf(c) && docOf(c).has_hub) || chips[0] || null;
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
    const child = v !== VIEW && ["terminals", "settings", "burn", "git", "rules", "skills", "machine", "files", "review", "run", "world"].indexOf(v) >= 0 ? v : "terminals";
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
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    const chips = this.chips();
    const sh = this.shown(chips);
    if (sh.doc) this.sel = keepSelection(this.sel, sh.doc);
    // A first selection: the newest brief, so the detail never says "No brief selected" while briefs wait.
    if (sh.doc && sh.doc.has_hub && !this.sel) this.sel = firstBrief(this.rules, sh.doc, this.sel);
    if (this.kind !== "panel") this.wantPreview(cx, sh);
    return this.kind === "panel" ? this.renderCompact(cx, chips, sh) : this.renderFull(cx, chips, sh);
  }

  // wantPreview: reads the selected brief once, read only, through readTextFile (run B43). The read starts when the
  // selection changes; an answer for a brief that is no longer selected is dropped.
  wantPreview(cx, sh) {
    const sel = this.sel;
    if (!sel || sel.kind !== "brief" || !sh.doc || !sh.doc.has_hub || !sh.chip || !sh.chip.folder || checking()) return;
    if (this.preview && this.preview.key === sel.key && this.preview.folder === sh.chip.folder) return;
    const b = briefRows(this.rules, sh.doc).find((x) => x.key === sel.key);
    if (!canPreview(this.rules, b)) return;
    const folder = sh.chip.folder;
    this.preview = { key: sel.key, folder: folder, state: "reading", lines: [], err: "" };
    cx.spawn(async (cx2) => {
      const res = await readText(briefFile(folder, b.rel));
      if (this.preview && this.preview.key === sel.key && this.preview.folder === folder) {
        this.preview = res.text == null
          ? { key: sel.key, folder: folder, state: "error", lines: [], err: res.err }
          : { key: sel.key, folder: folder, state: "ok", lines: previewLines(this.rules, res.text), err: "" };
      }
      cx2.notify();
    });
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

  // chipButton: one space chip. The shown chip has the selected look; a muted chip shows its hover. A single
  // click shows that project (the chip feeds the list below, rule 13).
  chipButton(chip, selected, st, cx) {
    const c = this.rules.style.chip;
    const pick = () => {
      this.chipFolder = chip.folder;
      this.sel = null;
      cx.spawn(async (cx2) => {
        await this.runDeadlines();
        cx2.notify();
      });
      cx.notify();
    };
    return div().id("hub-chip-" + chip.name + "-" + chip.folder).h(c.h).px(c.pad_x).flex().items_center().flex_none().rounded(c.radius)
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

  // renderCompact: the compact panel of the cockpit, as the picture shows it. Three children of whole grid rows:
  // the label row, one card with the state line and at most max_rows projects with waiting briefs (one row
  // each) and the button Open inbox file, the foot line. It runs no pass.
  renderCompact(cx, chips, sh) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const now = Date.now();
    const doc = sh.doc;
    const note = emptyText(r, { spaces: chips.length, root: doc });
    let line = Object.assign({ hover: "", extra: "" }, waitLine(r, { chips: chips, err: this.st ? this.st.err : "" }));
    if (doc && doc.has_hub) line = stateLine(r, sh.chip.name, doc, now, this.st.atMs);
    else if (doc && !doc.has_hub) line = { text: w.not_hub, token: "text_muted", hover: "", extra: "" };
    const rows = doc && doc.has_hub ? projectRows(r, doc, now).slice(0, r.compact.max_rows) : [];
    const head = h_flex().h(r.grid.row).items_center().gap(8)
      .child(this.label(w.panel_label, "accent")).child(div().flex_1());
    const card = v_flex().id("hub-card").h(gridH(r, r.compact.card_rows)).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden();
    card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(line.text + (line.hover ? " | " + line.hover : "")), 12, line.token).child(readingText(line.text, this.tok("text_muted"), !this.rules.reduced_motion))));
    if (note) {
      card.child(this.ui(div().h(r.grid.row * 2).tooltip(note), 12, "text_muted").child(note));
    } else {
      rows.forEach((p) => {
        card.child(h_flex().id("hub-panel-" + p.key).h(r.grid.row).items_center().gap(8)
          .child(this.cond(div().flex_1().truncate().tooltip(p.project), 12, "text").child(p.project))
          .child(this.mono(div().flex_none().tooltip(p.ageTitle), 12, "text_muted").child(p.new + " " + w.new_word)));
      });
    }
    const inbox = inboxState(r, doc);
    const folder = sh.chip ? sh.chip.folder : "";
    if (doc && doc.has_hub) {
      const ds = deadlineState(r, this.dl, folder, dayOf(now));
      const near = ds.rows.length ? nearestDeadline(r, this.dl.doc, dayOf(now)) : { text: ds.note || w.compact_none, token: "text_muted" };
      card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(near.text), 12, near.token).child(near.text)));
      card.child(h_flex().h(r.grid.row).items_center().gap(6)
        .child(this.button("hub-panel-inbox", w.open_inbox, () => this.openInViewer(inboxFile(folder)), inbox.on && !!folder, true, inbox.reason)));
    }
    return v_flex().id("hub-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).overflow_y_scrollbar().child(head).child(card)
      .child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_compact), 11, "text_muted").child(w.foot_compact)));
  }

  // renderFull: the full view, the shared layout of run B27: the head row (Back, the state line, Refresh), the
  // body (the space chips, the project rows and the briefs left, the detail right, each scrolling inside
  // itself) and the foot strip across the full width (Open brief, Open inbox file).
  renderFull(cx, chips, sh) {
    const r = this.rules;
    const w = r.words;
    const now = Date.now();
    const busy = isBusy(r, this.st, now);
    const doc = sh.doc;
    let line = Object.assign({ hover: "", extra: "" }, waitLine(r, { chips: chips, err: this.st ? this.st.err : "" }));
    if (doc && doc.has_hub) line = stateLine(r, sh.chip.name, doc, now, this.st.atMs);
    else if (doc && !doc.has_hub) line = { text: w.not_hub, token: "text_muted", hover: "", extra: "" };
    const tail = this.st && this.st.err ? pathNote(r, this.st.err) : "";
    const refreshTip = busy ? w.reading : "";
    const head = [
      this.button("hub-back", this.rules.words.back, () => this.back(), true, true),
      this.ui(div().flex_1().truncate().tooltip(line.text + (line.hover ? " | " + line.hover : "") + (tail ? " | " + tail : "")), 12, line.token).child(readingText(line.text, this.tok("text_muted"), !this.rules.reduced_motion)),
      this.button("hub-refresh", w.refresh, (e, cx2) => this.refresh(cx2), !busy, true, refreshTip),
    ];
    const extra = [line.extra, tail].filter((x) => x).join(" ");
    const extraRow = this.ui(div().h(r.row_px).px(8).flex().items_center().truncate().tooltip(extra), 12, "warn").child(extra);
    const chipRow = h_flex().id("hub-chips").h(r.chips_px).px(8).gap(6).items_center().flex_none().overflow_hidden().bg(this.tok("surface_raised"));
    chips.slice(0, MAX_ROOTS).forEach((c) => {
      const d = sh.docOf(c);
      chipRow.child(this.chipButton(c, !!sh.chip && c.folder === sh.chip.folder && c.name === sh.chip.name, chipState(r, c, d), cx));
    });
    const list = [];
    if (extra) list.push(extraRow);
    list.push(chipRow, this.renderBriefs(doc, chips, now), this.renderProjects(doc, now), this.renderDeadlines(doc, sh, now));
    const open = openState(r, doc || { new: [], changed: [], counts: { new: 0, changed: 0 } }, this.sel);
    const inbox = inboxState(r, doc);
    const folder = sh.chip ? sh.chip.folder : "";
    const picked = this.sel && this.sel.kind === "brief" ? briefRows(r, doc || { new: [], changed: [] }).find((b) => b.key === this.sel.key) : null;
    const foot = doc && doc.has_hub ? [h_flex().h(r.row_px).flex_none().gap(8).items_center()
      .child(this.button("hub-open-brief", w.open_brief, () => this.openInViewer(briefFile(folder, picked.rel)), open.on && !!picked, false, open.reason))
      .child(this.button("hub-open-inbox", w.open_inbox, () => this.openInViewer(inboxFile(folder)), inbox.on && !!folder, true, inbox.reason))] : [];
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    return fullLayout(ui, r.grid, {
      id: "hub", head: head, list: list, detail: this.renderDetail(doc, sh, now), foot: foot, footRows: r.foot_rows,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty), 11, "text_muted").child(w.foot_empty),
      listPx: listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW)), onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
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

  column(cols) {
    const r = this.rules;
    const row = h_flex().h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"));
    cols.forEach((c) => {
      const d = this.mono(div(), 12, "text_dim").child(String(c[0]).toUpperCase());
      row.child(c[1] ? d.w(c[1]) : d.flex_1());
    });
    return row;
  }

  // renderProjects: one dense row per project with waiting briefs, in the order znd returns them. A single click
  // selects the row, because the row feeds the detail (rule 13).
  renderProjects(doc, now) {
    const r = this.rules;
    const w = r.words;
    const list = v_flex().flex_1().overflow_y_scrollbar();
    if (doc && doc.has_hub) {
      projectRows(r, doc, now).forEach((p) => {
        const selected = this.sel && this.sel.kind === "project" && this.sel.key === p.key;
        const pick = (cx2) => { this.sel = { kind: "project", key: p.key }; cx2.notify(); };
        list.child(h_flex().id("hub-proj-" + p.key).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("proj-" + p.key))
          .bg(selected ? this.tok("surface_selected") : this.tok("surface"))
          .hover((s) => s.bg(this.tok("surface_hover")))
          .on_click((e, cx2) => pick(cx2))
          .on_key_down((e, cx2) => {
            if (e.keystroke === "enter") pick(cx2);
          })
          .child(this.cond(div().flex_1().truncate().tooltip(p.project), 13, "text").child(p.project))
          .tooltip(p.age ? p.project + " | " + p.age : p.project)
          .child(this.mono(div().w(52).flex_none(), 12, "accent").child(String(p.new)))
          .child(this.mono(div().w(52).flex_none(), 12, "state_idle").child(String(p.changed))));
      });
    }
    return v_flex().id("hub-projects").h(r.project_rows_px).w_full().flex_none().overflow_hidden()
      .child(h_flex().h(r.row_px).px(8).items_center().child(this.label(w.projects_label, "accent")))
      .child(this.column([[w.col_project], [w.col_new, 52], [w.col_changed, 52]]))
      .child(list);
  }

  // renderBriefs: the briefs in one list, newest first, at most 200 rows and then the line "showing 200 of N".
  renderBriefs(doc, chips, now) {
    const r = this.rules;
    const w = r.words;
    const list = v_flex().w_full();
    const note = emptyText(r, { spaces: chips.length, root: doc });
    if (note) list.child(this.ui(div().p(10).tooltip(note), 13, "text_muted").child(note));
    let shownRows = 0;
    if (doc && doc.has_hub) {
      const rows = briefRows(r, doc);
      shownRows = rows.length;
      rows.forEach((b) => {
        const selected = this.sel && this.sel.kind === "brief" && this.sel.key === b.key;
        const pick = (cx2) => { this.sel = { kind: "brief", key: b.key }; cx2.notify(); };
        list.child(h_flex().id("hub-brief-" + b.key).h(r.row_px).px(8).gap(8).items_center().track_focus(this.fh("brief-" + b.key))
          .bg(selected ? this.tok("surface_selected") : this.tok("surface"))
          .hover((s) => s.bg(this.tok("surface_hover")))
          .on_click((e, cx2) => pick(cx2))
          .on_key_down((e, cx2) => {
            if (e.keystroke === "enter") pick(cx2);
          })
          .child(this.mono(div().w(72).flex_none().tooltip(b.word), 11, b.token).child(b.word))
          .child(this.cond(div().flex_1().min_w(0).truncate(), 12, "text").tooltip(b.project + " | " + b.headline).child(b.project))
          .child(this.mono(div().w(52).flex_none().tooltip(b.date), 11, "text_muted").child(ageOfDate(r, b.date, now))));
      });
      const foot = listFooter(r, doc, shownRows);
      if (foot) list.child(this.ui(div().h(r.row_px).px(8).flex().items_center(), 12, "text_muted").child(foot));
    }
    return v_flex().w_full().child(this.column([[w.col_state, 72], [w.col_project], [w.col_age, 52]])).child(list);
  }

  // renderDeadlines: the open rows of DEADLINES.md of the shown hub, under the briefs, in a section of its own that
  // keeps its size and scrolls inside itself (rules 6 and 11). A row dated today or earlier uses the needs-you
  // colour and the square mark. A hub only; a space that is no hub has no list.
  renderDeadlines(doc, sh, now) {
    const r = this.rules;
    const w = r.words;
    const list = v_flex().flex_1().overflow_y_scrollbar();
    if (doc && doc.has_hub) {
      const ds = deadlineState(r, this.dl, sh.chip ? sh.chip.folder : "", dayOf(now));
      if (ds.note) list.child(this.ui(div().h(r.row_px).px(8).flex().items_center().truncate().tooltip(ds.note), 12, ds.rows.length ? "warn" : "text_muted").child(ds.note));
      ds.rows.forEach((d) => {
        list.child(h_flex().id("hub-dl-" + d.key).h(r.row_px).px(8).gap(8).items_center()
          .child(this.mono(div().w(14).flex_none().tooltip(d.word), 12, d.token).child(String.fromCodePoint(d.mark)))
          .child(this.mono(div().w(90).flex_none().tooltip(d.rawDate), 12, d.needs ? d.token : "text_muted").child(d.date))
          .child(this.mono(div().w(80).flex_none().tooltip(d.word), 12, d.state === "partial" ? "state_idle" : "text_muted").child(d.word))
          .child(this.cond(div().w(120).flex_none().truncate().tooltip(d.project), 12, "text_muted").child(d.project))
          .child(this.ui(div().flex_1().truncate().tooltip(d.hover), 13, "text").child(d.item)));
      });
      if (ds.footer) list.child(this.ui(div().h(r.row_px).px(8).flex().items_center(), 12, "text_muted").child(ds.footer));
    }
    return v_flex().id("hub-deadlines").h(r.deadlines_px).w_full().flex_none().overflow_hidden()
      .child(h_flex().h(r.row_px).px(8).items_center().child(this.label(w.deadlines_label, "accent")))
      .child(this.column([[w.col_due, 104], [w.col_state, 80], [w.col_project, 120], [w.col_item]]))
      .child(list);
  }

  // renderDetail: the children of the detail section, always shown. For the selected brief or project its fields;
  // nothing selected shows the counts and "No brief selected". The buttons Open brief and Open inbox file are in the
  // foot strip.
  renderDetail(doc, sh, now) {
    const r = this.rules;
    const w = r.words;
    const box = [];
    if (!doc || !doc.has_hub) {
      box.push(this.ui(div().tooltip(w.detail_hover), 12, "text_dim").child(w.select_brief));
    } else {
      for (const l of detailRows(r, doc, this.sel, now, this.preview)) {
        box.push(h_flex().min_h(r.row_px).gap(8).items_start()
          .child(this.ui(div().w(110).flex_none(), 11, "text_muted").child(l[0]))
          .child(this.ui(div().flex_1().tooltip(l[3] || l[1]), 12, l[2]).child(readingText(l[1], this.tok("text_muted"), !this.rules.reduced_motion))));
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
