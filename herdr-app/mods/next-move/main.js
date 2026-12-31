// next-move: the Herdr mod of the groundwork layout. One file, five views chosen by
// props.view: banner, waits (the view "Waits on you"), views, dock and burn.
//
// It reads files and runs one program, znd. It writes no file and makes no
// network call. The pure rules (stale factor, argv, exit texts, age units, words)
// live in rules.json, which the Go tests check; this file only applies them.
import { View, div, svg } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, home, exec, readTextFile, watchFolder, checking, theme, run, props, shared, setShared, agents, terminals, spaces, panes, focused, settings, fonts } from "herdr";

const CMD_SLOT = "znd.next-move.command";
const SEL_SLOT = "znd.next-move.selected";
const OPEN_SETTINGS_SLOT = "znd.settings.open";
const WAITS_SLOT = "znd.next-move.waits-read";
// The cockpit demo: a shared value "on <start ms>" (or "off <ms>"), set by the prop cockpit_demo of a split
// pane. The burn mod reads the same value for the burn line. It holds a time, so a restart finds it off.
const DEMO_SLOT = "znd.cockpit.demo";
// The nearest open date, written by the Hub pass panel after each deadlines read (run B47).
const DEADLINE_SLOT = "znd.deadline.next";
let demoStamp = 0;
// A run of znd waits that has not answered after this long is no run (the exec timeout of zndRun).
const WAITS_PENDING_MS = 20000;

function fill(text, values) {
  let out = String(text);
  for (const k of Object.keys(values)) out = out.split("{" + k + "}").join(String(values[k]));
  return out;
}

function fmtAge(rules, sec) {
  const s = Math.max(0, Math.floor(Number(sec) || 0));
  for (const u of rules.age_units) {
    if (s >= u.min) return Math.floor(s / u.div) + " " + u.unit;
  }
  return s + " s";
}

// focusTerminal puts the keyboard in a terminal once Terminals shows: the terminal that
// holds the focus now (focused()), else the first terminal of the active tab (R10).
function focusTerminal() {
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

// longestWaiting: of the agents that need you, the one waiting longest (the oldest since;
// an agent with no since comes last). Null when nobody needs you (R11).
function longestWaiting(list) {
  let best = null;
  for (const a of list) {
    if (a.status !== "blocked") continue;
    if (!best || (a.since != null && (best.since == null || a.since < best.since))) best = a;
  }
  return best;
}

// unitLine: the state line of one unit and the token of its colour, from the statuses of its
// agents (cockpit plan 4.2). Parts in the order "<n> needs you", working, done, each only above 0;
// all idle reads idle, no agent reads no agents. The colour is the strongest state: needs you
// (Herdr's blocked), then working, then done, then idle. Words and tokens come from rules.json.
function unitLine(rules, statuses) {
  const w = rules.unit_words;
  const k = rules.unit_tokens;
  if (statuses.length === 0) return { text: w.none, token: k.none };
  const n = { working: 0, blocked: 0, done: 0, idle: 0 };
  for (const s of statuses) n[s] = (n[s] || 0) + 1;
  const parts = [];
  if (n.blocked > 0) parts.push(fill(w.blocked, { n: n.blocked }));
  if (n.working > 0) parts.push(w.working);
  if (n.done > 0) parts.push(w.done);
  const token = n.blocked > 0 ? k.blocked : n.working > 0 ? k.working : n.done > 0 ? k.done : k.idle;
  return { text: parts.length ? parts.join(", ") : w.idle, token: token };
}

// bannerState: what the banner draws, in one of five states (run B38, rule 15 words from chrome_words).
// item is the move the Foreman list names, last the move drawn before (kept while the list is read again).
// error: the sentence and what to do, never a hidden wait. loading: the last move with "reading Foreman".
// empty: the muted sentence and the next gate or date when the list gives one (st.nextLine). partial: the move
// with its buttons off and the reason as hover. full: move, unit, age and the buttons (a spec gate: the
// verdict buttons of rules.json, Approve the one main action; any other item: Open).
// bannerNextLine (run B47): the second line of the empty banner, "Next <date> <project>", from the date the Hub pass
// wrote to its shared slot. Empty when the slot holds no date, so the banner shows nothing under the sentence.
function bannerNextLine(rules, slot) {
  const line = String(slot == null ? "" : slot).trim();
  return line ? fill(rules.chrome_words.banner_next, { line: line }) : "";
}

function bannerState(rules, st, item, last) {
  const w = rules.chrome_words;
  const sentence = (m) => (m.project && m.project !== m.title ? fill(rules.sentence_form, { project: m.project, title: m.title }) : m.title);
  // The head stays "Foreman not reached"; what to do comes from the cause (znd missing, timed out), the fixed words only when there is none.
  if (st.err) return { state: "error", text: w.banner_error, todo: st.err.text || w.banner_error_todo, secondary: "", off: true, tip: st.err.text || "", buttons: [] };
  if (!st.loaded) return { state: "loading", text: last ? sentence(last) : "", todo: "", secondary: w.banner_loading, off: true, tip: "", buttons: [] };
  if (!item) return { state: "empty", text: w.banner_empty, todo: "", secondary: st.nextLine || "", off: false, tip: "", buttons: [] };
  const spec = new RegExp(rules.gate_id_pattern).test(String(item.id));
  const buttons = spec ? rules.verdicts.map((v) => ({ id: v.id, label: v.label, main: v.id === "approve" })) : [{ id: "open", label: "Open", main: true }];
  const reason = st.slowNote || st.staleNote || "";
  return {
    state: reason ? "partial" : "full", text: sentence(item), todo: "", off: !!reason, tip: reason,
    secondary: (item.kind_word || "") + ", " + fmtAge(rules, item.age_seconds), buttons: buttons,
  };
}

// orderUnits: the units column order (run B38, chosen by the hub chat, rule 8): needs you, working, done, idle;
// inside a state the unit whose agent has been in that state longest first. A unit with no agent counts as idle
// and comes last among the idle ones, in host order. The folded strip draws the same list.
function orderUnits(units, agents) {
  const rank = { blocked: 0, working: 1, done: 2, idle: 3 };
  const list = agents || [];
  const keyed = units.map((u, i) => {
    const mine = list.filter((a) => a.space === u.id);
    let best = 3;
    for (const a of mine) if (rank[a.status] !== undefined && rank[a.status] < best) best = rank[a.status];
    let since = Infinity;
    for (const a of mine) if (rank[a.status] === best && a.since != null && a.since < since) since = a.since;
    return { u: u, i: i, best: best, since: since };
  });
  keyed.sort((x, y) => x.best - y.best || (x.since === y.since ? 0 : x.since < y.since ? -1 : 1) || x.i - y.i);
  return keyed.map((k) => k.u);
}

// unitsView: the units column in five states (run B38). spaces null: the Herdr snapshot is not read (error, with
// what to do). No spaces: empty. Agents not read yet: the names with the state "reading". An agent with a status
// outside the four: that unit shows "not measured" (partial). Else the ordered rows, each with its word and the
// token of its mark.
function unitsView(rules, sps, ags) {
  const w = rules.chrome_words;
  const k = rules.unit_tokens;
  if (sps == null) return { state: "error", text: w.units_error, todo: w.units_error_todo, rows: [] };
  if (sps.length === 0) return { state: "empty", text: w.units_empty, todo: "", rows: [] };
  if (ags == null) {
    return { state: "loading", text: "", todo: "", rows: sps.map((sp) => ({ id: sp.id, sp: sp, state: "reading", text: w.units_loading, token: k.none })) };
  }
  let partial = false;
  const rows = orderUnits(sps, ags).map((sp) => {
    const sts = ags.filter((a) => a.space === sp.id).map((a) => a.status);
    if (sts.some((s) => rules.state_order.indexOf(s) < 0)) {
      partial = true;
      return { id: sp.id, sp: sp, state: "not measured", text: w.units_partial, token: k.none };
    }
    const line = unitLine(rules, sts);
    const state = sts.indexOf("blocked") >= 0 ? "blocked" : sts.indexOf("working") >= 0 ? "working" : sts.indexOf("done") >= 0 ? "done" : "idle";
    return { id: sp.id, sp: sp, state: state, text: line.text, token: line.token };
  });
  return { state: partial ? "partial" : "full", text: "", todo: "", rows: rows };
}

// agentsView: the agents list of the selected unit in five states (run B38). src says which sources were read:
// panes (the unit's terminals) and agents (their states). No panes: the Herdr snapshot is not read. No rows: empty.
// No agents source: every row "reading". Else the agent that has needed you longest first, then working, done,
// idle, a status outside the four ("unknown") and last a terminal with no agent. Each row gets its word and mark.
function agentsView(rules, rows, src) {
  const w = rules.chrome_words;
  if (!src.panes) return { state: "error", text: w.units_error, todo: w.units_error_todo, rows: [] };
  if (rows.length === 0) return { state: "empty", text: w.agents_empty, todo: "", rows: [] };
  if (!src.agents) {
    return { state: "loading", text: "", todo: "", rows: rows.map((r) => Object.assign({}, r, { word: w.agents_loading, token: "text_muted" })) };
  }
  const rank = { blocked: 0, working: 1, done: 2, idle: 3 };
  const keyed = rows.map((r, i) => {
    if (r.noAgent) return { r: Object.assign({}, r, { word: "", token: "text_muted" }), rk: 5, i: i };
    const hw = rules.head_words[r.status];
    if (!hw || rank[r.status] === undefined) return { r: Object.assign({}, r, { word: w.agents_unknown, token: "text_muted" }), rk: 4, i: i };
    return { r: Object.assign({}, r, { word: hw.word, token: hw.colour }), rk: rank[r.status], i: i };
  });
  const age = (r) => (r.age == null ? -1 : r.age);
  keyed.sort((x, y) => x.rk - y.rk || age(y.r) - age(x.r) || x.i - y.i);
  return { state: "full", text: "", todo: "", rows: keyed.map((k) => k.r) };
}

// orderWaits: the waits of the Waits view, oldest first (run B39): the largest age first, a wait with no age last,
// the host order kept among equal ages.
function orderWaits(items) {
  const age = (i) => (i.age_seconds == null ? -1 : Number(i.age_seconds) || 0);
  return (items || []).map((it, n) => ({ it: it, n: n })).sort((a, b) => age(b.it) - age(a.it) || a.n - b.n).map((x) => x.it);
}

// firstSelection: the id kept when it is still listed, else the first id, else "" (run B39: a view with rows
// never shows "No ... selected"). Each view mod holds its copy.
function firstSelection(ids, current) {
  const list = ids || [];
  if (current && list.indexOf(current) >= 0) return current;
  return list.length ? list[0] : "";
}

// pad2 and hhmm: a local clock time, 24 hours, for the hover of a context figure (UI rule 17).
function pad2(n) {
  return (n < 10 ? "0" : "") + n;
}

function hhmm(ms) {
  const d = new Date(ms);
  return isNaN(d.getTime()) ? "" : pad2(d.getHours()) + ":" + pad2(d.getMinutes());
}

// unitContext: the context fill of the sessions of one unit, from the `meter` block the Burn mod keeps in
// shared (run B24, "znd meter write" figures). A session belongs to the unit whose folder name equals its
// project, ignoring case. The text is the highest fill of the unit (Herdr's agent gives no session id, so a
// desk cannot be matched to one session: chosen by lane A, for the gate); the hover says what the figure
// measures, lists each session with the time of its figure, and notes that a claude -p run has none.
// No meter, no session of the unit or a null fill gives null: no figure and no guess. A session whose figure is
// older than rules.context_max_age_min minutes (an ended session) is left out, so it cannot set the figure of a
// unit (chosen by lane A, for the gate: 30 minutes, the rule of the burn line). nowMs is the time of the draw.
function unitContext(rules, meter, folder, nowMs) {
  const key = lastFolder(folder).toLowerCase();
  const maxAge = rules.context_max_age_min * 60000;
  const rows = key && meter && Array.isArray(meter.sessions)
    ? meter.sessions.filter((s) => String(s.project || "").toLowerCase() === key && s.context_pct != null && isFinite(Number(s.context_pct))
      && nowMs - Date.parse(s.written_at) <= maxAge)
    : [];
  if (rows.length === 0) return null;
  const pct = Math.round(Math.max(...rows.map((s) => Number(s.context_pct))));
  const text = fill(rules.context_line, { p: pct });
  const lines = rows.map((s) => fill(rules.context_session_line, {
    id: String(s.session_id || "").slice(0, 8), p: Math.round(Number(s.context_pct)), t: hhmm(Date.parse(s.written_at)),
  }));
  return { text: text, warn: pct >= rules.context_warn_at, tip: [text + " " + rules.context_tip].concat(lines, [rules.context_unattended]).join(" | ") };
}

// snapRows: a height rounded up to whole grid rows. grid is the token file of the app home (znd.json),
// which holds grid_row and grid_gap once (rule 16). n rows are n * grid_row + (n - 1) * grid_gap high.
// The compact views of the later panel builds size their children with it.
function snapRows(grid, h) {
  const row = grid.grid_row;
  const gap = grid.grid_gap;
  if (!(h > 0)) return 0;
  const n = Math.max(1, Math.ceil((h + gap) / (row + gap)));
  return n * row + (n - 1) * gap;
}

// lastFolder: the last folder of a path, with either slash and no trailing slash.
function lastFolder(p) {
  const s = String(p || "").replace(/\\/g, "/").replace(/\/+$/, "");
  return s.slice(s.lastIndexOf("/") + 1);
}

// unitMarks: a second mark for each unit whose name another unit also has (finding U1): the last folder
// of its folder when that differs from the name and no other unit of the group has the same one, else
// its number in the list, from 1. Units with a name of their own get no mark. Keyed by space id.
function unitMarks(list) {
  const out = {};
  list.forEach((sp, i) => {
    const same = list.filter((x) => x.name === sp.name);
    if (same.length < 2) return;
    const f = lastFolder(sp.folder);
    const clash = same.filter((x) => lastFolder(x.folder) === f).length;
    out[sp.id] = f && f !== sp.name && clash === 1 ? f : "#" + (i + 1);
  });
  return out;
}

// agentName: the tab name when someone named the tab, else the pane name, else the program name.
function agentName(a, fallback) {
  for (const sp of spaces() || []) {
    const tb = (sp.tabs || []).find((x) => x.id === a.tab);
    if (tb && tb.named) return tb.name;
  }
  if (a.pane_name) return a.pane_name;
  if (a.program && a.program.name) return a.program.name;
  return fallback;
}

function firstLine(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0)[0] || "";
}

// cutPlan: a dry run of znd answer ends with "# plan <hash>". The strip shows the text without that line
// and Confirm passes the hash back.
function cutPlan(stdout) {
  const lines = String(stdout || "").trim().split("\n").map((l) => l.replace(/\s+$/, ""));
  const plan = lines.filter((l) => l.indexOf("# plan ") === 0)[0];
  return { text: lines.filter((l) => l !== plan).join("\n"), seen: plan ? plan.slice(7) : "" };
}

// withSeen: the argument list with the hash of the plan that was shown, unchanged without one.
function withSeen(argv, seen) {
  return seen ? argv.concat(["--seen", seen]) : argv;
}

// pickSource: a fresh snapshot is the source. A missing, unreadable or stale one
// (older than stale_factor ticks, BurnMon's own IsStale rule) sends the mod to
// znd waits --json.
function pickSource(rules, snap, nowMs) {
  if (!snap || !Array.isArray(snap.wait_items)) return "waits";
  const written = Date.parse(snap.written_at);
  const tick = Number(snap.tick_seconds);
  if (!isFinite(written) || !(tick > 0)) return "waits";
  const age = (nowMs - written) / 1000;
  return age > rules.stale_factor * tick ? "waits" : "snapshot";
}

// rejectWords picks the plain words of a run that Herdr rejected: a timeout, a
// program that is not there, or any other failure to start. The reason of the host
// is not documented, so the choice reads its text (inferred, not measured).
function rejectWords(rules, r) {
  const s = String(r.stderr || "");
  if (/time(d)? ?out/i.test(s)) return rules.timeout_text;
  if (/not found|no such file|cannot find|not installed/i.test(s)) return rules.no_znd_text;
  return rules.znd_failed_text;
}

// rejectText is those words plus the first line of the error (UI rule 20).
function rejectText(rules, r) {
  const line = firstLine(r.stderr);
  return rejectWords(rules, r) + (line ? ": " + line : "");
}

// zndRun is the only place a program starts. While herdr-app check loads the
// mod, init runs for real, so nothing starts then. znd runs by its bare name,
// so Herdr must have started with znd on its PATH; otherwise the run is
// rejected and the mod shows no_znd_text.
async function zndRun(rules, args) {
  if (checking()) return null;
  try {
    return await exec("znd", args, { timeout: 20000 });
  } catch (e) {
    return { code: -1, stdout: "", stderr: String(e), rejected: true };
  }
}

async function readJson(path) {
  try {
    const text = await readTextFile(path);
    if (text == null) return null;
    return JSON.parse(text);
  } catch (e) {
    return null;
  }
}

// waitsReads: whether a view that reads the waits shows. The banner shows all the time and keeps its timer, so
// the needs-you colour comes on with no panel open. The compact panel shows while the panel column holds
// Waits (run B26, step 6).
function waitsReads(kind, panel, view) {
  if (kind === "panel") return String(panel || "waits") === "waits"; // none chosen yet: Waits shows, as the rail says
  // The full view is the centre child "waits" (run B27): it reads only while it shows.
  if (kind === "waits") return String(view || "") === "waits";
  return true;
}

// viewerSteps: what runs before pane.split opens the viewer. The viewer opens beside a terminal, so while
// a centre view covers the terminals the mod shows Terminals first and keeps that view in znd.view.before,
// so Back returns to it (run B26, step 8). Each mod holds its copy of this function: a mod cannot call another.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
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

// foldPx: the width of the units column for a window (run B37). The logical width is the window width divided by the
// zoom factor; under the fold line the column is the folded strip, else the full one. layout is the layout block of the
// token file, fold its breakpoint (1400).
function foldPx(layout, fold, windowPx, zoom) {
  const z = zoom > 0 ? zoom : 1;
  const logical = windowPx / z;
  const folded = logical < fold;
  return { logical: logical, folded: folded, px: folded ? layout.units_folded || 48 : layout.units || 190 };
}

// foldCrossing: "folded" or "wide" when the fold result is on the other side of the line than side, else "".
// The units view sends one layout.resize per crossing, never one per frame.
function foldCrossing(f, side) {
  const now = f.folded ? "folded" : "wide";
  return now === side ? "" : now;
}

// initialsOf: one or two capital letters of a unit name for the folded strip; "?" for a name with none.
function initialsOf(name) {
  const words = String(name || "").match(/[A-Za-z0-9]+/g) || [];
  return words.length ? words.slice(0, 2).map((w) => w.charAt(0).toUpperCase()).join("") : "?";
}

// railWidths: the width of the rail and of the side column (rail plus dock) with the icons-only toggle on or off.
function railWidths(layout, iconsOnly) {
  const rail = iconsOnly ? layout.rail_icons_only : layout.rail;
  return { rail: rail, side: rail + layout.dock };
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

export default class NextMove extends View {
  init(initProps, cx) {
    // The layout props come from props() (herdr.d.ts); the first argument of init
    // did not carry them in a layout block, so every zone drew the default view.
    const given = props() || initProps || {};
    this.kind = given.view || "waits";
    // A split pane may start the cockpit demo (props.cockpit_demo), for a look beside the design.
    if (typeof given.cockpit_demo === "boolean" && !checking()) this.toggleDemo(given.cockpit_demo);
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    // The side of the fold line and the rail width the layout file starts with; a resize goes out only on a change.
    this.foldSide = "";
    this.railSide = "";
    this.fold = 1400;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.grid = {};
    this.skins = {};
    this.radiusRef = 9;
    this.tokensOk = false;
    this.catalogOk = false;
    this.missingTokens = {};
    this.views = [];
    this.state = { items: [], counts: null, nextMove: null, source: "", staleNote: "", slowNote: "", err: null, loaded: false };
    this.failStreak = 0;
    this.lastRunId = 0;
    this.good = null;
    this.strip = { phase: "empty", text: "", title: "", id: "", verdict: "", ok: true };
    this.stripSeq = 0;
    this.busy = false;
    this.seenCmd = 0;
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    this.focus = cx.focus_handle();
    for (let i = 0; i < 48; i++) this.fhPool.push(cx.focus_handle());
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      if (this.kind === "banner" || this.kind === "waits" || this.kind === "panel") await this.refresh();
      // The agents list reads the key agents_list once at the start and shows Herdr's own block for herdr.
      if (this.kind === "agents" && this.rules) await this.applyAgentsList();
      cx2.notify();
      if (checking()) return;
      if (this.kind === "banner" || this.kind === "waits" || this.kind === "panel") this.startWatching(cx2);
      // A copy that started before the token file or the catalog was in the app
      // home reads them again until they load, else it draws blank for its life.
      // Once loaded, the tick does nothing.
      cx2.timer.every(this.rules ? this.rules.poll_ms : 3000, (cx3) => {
        // The units, the agents list, the head line, the rail and the soon panel read live Herdr state and shared values, so they draw again each tick.
        if (this.kind === "units" || this.kind === "agents" || this.kind === "head" || this.kind === "rail" || this.kind === "soon") cx3.spawn(async (cx4) => cx4.notify());
        if (!this.staticMissing()) return;
        cx3.spawn(async (cx4) => {
          await this.loadStatic();
          cx4.notify();
        });
      });
    });
  }

  // zoomNow: the zoom factor of the window (1 is 100 percent).
  zoomNow() {
    try {
      const z = Number((settings() || {}).zoom);
      return z > 0 ? z : 1;
    } catch (e) {
      return 1;
    }
  }

  // windowPx: the window width in window pixels, read in render; 0 when there is no window (herdr-app check).
  windowPx() {
    try {
      const w = window.viewport_size().width;
      return w > 0 ? w : 0;
    } catch (e) {
      return 0;
    }
  }

  // logicalW: the window width divided by the zoom. It is the width the fold rule and the list column read, so a zoom
  // step re-applies both. Before the first frame it falls back to the width the waits list last measured.
  logicalW() {
    const w = this.windowPx() || this.winW;
    return w / this.zoomNow();
  }

  // zoomWheel: Ctrl plus wheel runs the host zoom command. Over a terminal the host decides; the keys are bound by
  // the host already (keys.json), so this mod binds only the wheel.
  zoomWheel() {
    return zoomWheelHandler(settings, this.base.zoom, run);
  }

  // foldNow: the fold result of this window, or null while the window has no width.
  foldNow() {
    const w = this.windowPx();
    return w > 0 ? foldPx(this.base.layout, this.fold, w, this.zoomNow()) : null;
  }

  // syncFold: the units view sends layout.resize on units-col once when the window crosses the fold line.
  syncFold(f, cx) {
    const side = foldCrossing(f, this.foldSide);
    if (!side || checking()) return;
    this.foldSide = side;
    cx.spawn(async () => {
      run("layout.resize", { id: "units-col", px: f.px });
    });
  }

  // rad: a corner radius of the shared style block scaled to the radius the shown skin sets in the
  // skins table of the token file (night 9, paper 9, arcade 0). A skin with no entry keeps the block's radius.
  rad(base) {
    const e = this.skins[String((settings() || {}).theme || "")];
    if (!e || typeof e.radius !== "number") return base;
    return Math.round((base * e.radius) / this.radiusRef);
  }

  // monoUi: true when the shown skin sets every text in the mono face (skins table, flag mono_ui; arcade).
  monoUi() {
    const e = this.skins[String((settings() || {}).theme || "")];
    return !!(e && e.mono_ui);
  }

  staticMissing() {
    return !this.rules || !this.tokensOk || (this.kind === "views" && !this.catalogOk);
  }

  async loadStatic() {
    this.rules = await readJson(appHome() + "/mods/next-move/rules.json");
    const tf = await readJson(appHome() + "/tokens/znd.json");
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    this.fold = Number(tf && tf.breakpoints && tf.breakpoints.fold) || 1400;
    applyBase(this.rules, this.base);
    // The two grid numbers sit at the top level of the token file; snapRows(this.grid, h) reads them.
    this.grid = {
      grid_row: tf ? tf.grid_row : undefined,
      grid_gap: tf ? tf.grid_gap : undefined,
    };
    this.skins = (tf && tf.skins) || {};
    this.radiusRef = Number(tf && tf.radius_ref) || 9;
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
    if (this.kind === "views") await this.loadViews();
    if (this.kind === "rail" && this.rules) await this.loadInstalled();
  }

  // loadInstalled: which mods of the rail entries are in the app home (their mod.json reads back).
  // A mod that is not there makes its entry off, with the words "<mod> not installed" (rule 20).
  async loadInstalled() {
    const out = {};
    for (const e of this.rules.rail) {
      if (!e.mod || out[e.mod] !== undefined) continue;
      let text = null;
      try {
        text = await readTextFile(appHome() + "/mods/" + e.mod + "/mod.json");
      } catch (err) {
        text = null;
      }
      out[e.mod] = text != null;
    }
    this.installed = out;
  }

  // The Views list: a catalog row with a view whose mod.json reads back.
  async loadViews() {
    const cat = await readJson(appHome() + "/catalog.json");
    this.catalogOk = Array.isArray(cat);
    const rows = cat || [];
    const out = [];
    for (const c of rows) {
      if (!c.view) continue;
      const mod = await readTextFile(appHome() + "/mods/" + c.id + "/mod.json");
      if (mod != null) out.push({ id: c.id, title: c.title, child: c.view });
      // A row may list more views of the same mod (Git lists Review): each is a row of the Views list.
      if (mod != null && Array.isArray(c.views)) for (const v of c.views) out.push({ id: c.id + "-" + v.id, title: v.title, child: v.id });
    }
    this.views = out;
  }

  startWatching(cx) {
    const dir = home() + "/.burnmon";
    cx.spawn(async (cx2) => {
      for (;;) {
        try {
          await watchFolder(dir);
        } catch (e) {
          return;
        }
        if (!waitsReads(this.kind, shared("znd.panel"), shared("znd.view"))) continue;
        await this.refresh();
        cx2.notify();
      }
    });
    // A Foreman change writes no snapshot, and a closed BurnMon writes nothing, so the
    // data tick runs for every source: refresh re-reads the snapshot and its age.
    cx.timer.every(this.rules ? this.rules.poll_ms : 3000, (cx2) => {
      if (!waitsReads(this.kind, shared("znd.panel"), shared("znd.view"))) {
        this.wasShown = false;
        return;
      }
      cx2.spawn(async (cx3) => {
        await this.refresh();
        cx3.notify();
      });
    });
  }

  // wakeRead: the first draw after the panel starts to show reads at once, so the list is not a tick late.
  wakeRead(cx) {
    if (!this.rules || this.kind === "banner" || !waitsReads(this.kind, shared("znd.panel"), shared("znd.view"))) {
      this.wasShown = false;
      return;
    }
    if (this.wasShown) return;
    this.wasShown = true;
    cx.spawn(async (cx2) => {
      await this.refresh();
      cx2.notify();
    });
  }

  // force: a Confirm needs the list as it is after the answer, so it skips the waits spacing.
  // A force asked while a read is busy is kept and runs once that read ends.
  async refresh(force) {
    if (!this.rules) return;
    if (this.busy) {
      if (force) this.again = true;
      return;
    }
    this.busy = true;
    try {
      const snap = await readJson(home() + "/.burnmon/snapshot.json");
      const now = Date.now();
      const st = { items: [], counts: null, nextMove: null, source: "", staleNote: "", slowNote: "", err: null, loaded: true, readAtMs: now };
      let failed = false;
      let runId = now;
      if (pickSource(this.rules, snap, now) === "snapshot") {
        st.source = "snapshot";
        st.items = snap.wait_items;
        st.counts = snap.wait_counts || null;
        st.nextMove = snap.next_move == null ? null : snap.next_move;
      } else {
        st.source = "waits";
        const r = await this.waitsRead(now, force);
        // Another copy has a run under way: keep the last state this tick.
        if (r === undefined) return;
        const slot = shared(WAITS_SLOT);
        runId = slot && slot.endMs ? slot.endMs : now;
        if (r === null) {
          st.err = { text: "not run while herdr-app check loads the mod" };
        } else if (r.rejected) {
          failed = true;
          st.err = { text: rejectWords(this.rules, r), detail: firstLine(r.stderr) };
        } else if (r.code !== 0) {
          failed = true;
          st.err = { text: this.rules.no_list_banner, detail: "znd waits exit " + r.code + ": " + firstLine(r.stderr) };
        } else {
          try {
            const j = JSON.parse(r.stdout);
            if (j.no_list) st.err = { text: this.rules.no_list_banner, detail: "no snapshot yet and no foreman_root" };
            st.items = j.wait_items || [];
            st.counts = j.wait_counts || null;
            st.nextMove = j.next_move == null ? null : j.next_move;
          } catch (e) {
            failed = true;
            st.err = { text: this.rules.no_list_banner, detail: "znd waits gave no JSON" };
          }
          if (String(r.stderr).indexOf("snapshot is stale") >= 0) {
            const ageSec = snap && Date.parse(snap.written_at) ? (now - Date.parse(snap.written_at)) / 1000 : 0;
            st.staleNote = "stale, " + fmtAge(this.rules, ageSec);
          }
        }
      }
      this.state = this.keepOnFailure(st, failed, runId, now) || st;
    } finally {
      this.busy = false;
    }
    if (this.again) {
      this.again = false;
      await this.refresh(true);
    }
  }

  // keepOnFailure (C1): the first failed run of `znd waits` keeps the last good state and
  // adds "znd is slow, <age>"; the red error shows after two failed runs in a row. The same
  // finished run is read on several ticks (waits_min_interval_ms), so a failure counts once
  // per run, by the end time of the run in the shared slot. Returns null when the new state
  // stands.
  keepOnFailure(st, failed, runId, now) {
    if (!failed) {
      this.failStreak = 0;
      this.good = { st: st, at: now };
      return null;
    }
    if (runId !== this.lastRunId) {
      this.lastRunId = runId;
      this.failStreak = (this.failStreak || 0) + 1;
    }
    if (this.failStreak >= 2 || !this.good) return null;
    const age = fmtAge(this.rules, (now - this.good.at) / 1000);
    return Object.assign({}, this.good.st, { slowNote: fill(this.rules.slow_text, { age: age }) });
  }

  // waitsRead runs `znd waits` once per tick for all copies of this mod. The banner and the
  // Waits view are separate copies. The first to tick starts the run and keeps its raw result
  // in shared(); the other copy uses that result (Q20, F9). A run still under way gives no
  // second process: the caller gets the last finished result, or undefined before the first.
  async waitsRead(nowMs, force) {
    const slot = shared(WAITS_SLOT);
    if (slot) {
      // A finished run serves every tick for waits_min_interval_ms after it ended (RS.2: each
      // run costs 0.5 to 0.9 CPU s, and under load it outlasts the 3 s tick).
      if (!force && slot.r && Date.now() - slot.endMs < this.rules.waits_min_interval_ms) return slot.r;
      // A pending run: this copy takes the last finished result, so it still updates (F4).
      if (!force && !slot.r && nowMs - slot.startMs < WAITS_PENDING_MS) return slot.last == null ? undefined : slot.last; // Herdr gives an undefined field back as null
    }
    const last = slot ? slot.r || slot.last : undefined;
    setShared(WAITS_SLOT, { startMs: nowMs, last: last });
    const r = await zndRun(this.rules, this.rules.waits_argv);
    // A read that started before another one (a forced read after a Confirm) never overwrites
    // it: the slot keeps the newer result, and this caller gets that result once it is in.
    const cur = shared(WAITS_SLOT);
    if (cur && cur.startMs > nowMs) return cur.r !== undefined ? cur.r : r;
    if (r !== null) setShared(WAITS_SLOT, { startMs: nowMs, endMs: Date.now(), r: r });
    return r;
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

  wordFor(item) {
    const w = this.rules.kind_words[item.kind];
    if (w) return w;
    return item.group === "your_turn" ? this.rules.group_fallback.your_turn : this.rules.group_fallback.other;
  }

  isSpecGate(item) {
    return new RegExp(this.rules.gate_id_pattern).test(String(item.id));
  }

  itemFile(item) {
    return item.spec_path || item.result_path || "";
  }

  // agentFor: the Herdr agent a wait belongs to, for a wait that has no file. An agentview wait carries the pid of its
  // session in its id: the agent whose terminal runs that pid. Any other wait that names a project finds an agent
  // in the unit of that project (its folder or its name), the one that needs you first.
  agentFor(item) {
    if (!item) return null;
    const list = agents() || [];
    const id = String(item.id || "");
    const prefix = this.rules.agentview_prefix;
    if (id.indexOf(prefix) === 0) {
      const pid = id.slice(prefix.length);
      for (const a of list) {
        const t = (terminals() || []).find((x) => x.address === a.address);
        if (t && ((t.foreground && String(t.foreground.pid) === pid) || String(t.pid) === pid)) return a;
      }
    }
    const project = String(item.project || "").toLowerCase();
    if (!project) return null;
    const mine = list.filter((a) => {
      const sp = (spaces() || []).find((x) => x.id === a.space);
      const folder = sp && sp.folder ? String(sp.folder).replace(/[\\/]+$/, "").split(/[\\/]/).pop() : "";
      return folder.toLowerCase() === project || String(a.space_name || "").toLowerCase() === project;
    });
    return mine.find((a) => a.status === "blocked") || mine[0] || null;
  }

  // openable: Open does something for this wait: it has a file for the viewer, or an agent to focus.
  openable(item) {
    return !!item && (!!this.itemFile(item) || !!this.agentFor(item));
  }

  // openItem: a wait with a file opens it in the viewer; any other wait focuses the terminal of its agent.
  openItem(item) {
    const file = this.itemFile(item);
    if (file) {
      this.openInViewer("znd-viewer", file);
      return;
    }
    const a = this.agentFor(item);
    if (a) this.openAgent(a);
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

  showCentre(child) {
    setShared("znd.view", child);
    run("layout.select", { stack: "centre", child: child });
    if (child === "terminals") focusTerminal();
  }

  // openAgent: the space and the tab of an agent, then Terminals, then the focus, so the
  // keyboard lands in its terminal (pane.focus {terminal} prefers a visible terminal block).
  openAgent(a) {
    run("space.select", { id: a.space });
    run("tab.select", { id: a.tab });
    setShared("znd.view", "terminals");
    run("layout.select", { stack: "centre", child: "terminals" });
    run("pane.focus", { terminal: a.address });
  }

  // The answer buttons. The dry run text is the confirm; Confirm runs --yes.
  pressVerdict(item, verdictId, cx) {
    if (this.demoOn()) return;
    const v =this.rules.verdicts.find((x) => x.id === verdictId);
    if (!v) return;
    const seq = ++this.stripSeq;
    this.strip = { phase: "dry-running", text: "", title: fill(v.title, { title: item.title }), id: item.id, verdict: v.id, ok: true };
    cx.notify();
    cx.spawn(async (cx2) => {
      const r = await zndRun(this.rules, this.rules.dry_run_argv.map((x) => fill(x, { id: item.id, verdict: v.id })));
      if (seq !== this.stripSeq) return;
      if (r === null) {
        this.strip = { phase: "result", text: "not run while herdr-app check loads the mod", title: this.strip.title, id: item.id, verdict: v.id, ok: false };
      } else if (r.rejected) {
        this.strip = { phase: "result", text: rejectText(this.rules, r), title: this.strip.title, id: item.id, verdict: v.id, ok: false };
      } else if (r.code !== 0) {
        this.strip = { phase: "result", text: this.exitText(r), title: this.strip.title, id: item.id, verdict: v.id, ok: false };
      } else {
        const plan = cutPlan(r.stdout);
        this.strip = { phase: "dry", text: plan.text, seen: plan.seen, title: this.strip.title, id: item.id, verdict: v.id, ok: true };
      }
      cx2.notify();
    });
  }

  confirm(cx) {
    if (this.demoOn() || this.strip.phase !== "dry") return;
    const s = this.strip;
    const seq = ++this.stripSeq;
    this.strip = { phase: "running", text: "", title: s.title, id: s.id, verdict: s.verdict, ok: true };
    cx.notify();
    cx.spawn(async (cx2) => {
      const r = await zndRun(this.rules, withSeen(this.rules.confirm_argv.map((x) => fill(x, { id: s.id, verdict: s.verdict })), s.seen));
      if (seq !== this.stripSeq) return;
      let text;
      if (r === null) text = "not run while herdr-app check loads the mod";
      else if (r.rejected) text = rejectText(this.rules, r);
      else text = this.exitText(r);
      this.strip = { phase: "result", text: text, title: s.title, id: s.id, verdict: s.verdict, ok: r !== null && !r.rejected && r.code === 0 };
      await this.refresh(true);
      cx2.notify();
    });
  }

  cancel(cx) {
    this.stripSeq++;
    this.strip = { phase: "empty", text: "", title: "", id: "", verdict: "", ok: true };
    cx.notify();
  }

  exitText(r) {
    const tpl = this.rules.exit_text[String(r.code)] || this.rules.exit_text.other;
    // An empty stderr leaves no dangling colon.
    return fill(tpl, { stderr: firstLine(r.stderr), code: r.code }).replace(/:\s*$/, "");
  }

  // A command from another copy (the banner button): select the row and start the dry run.
  takeCommand(cx) {
    const cmd = shared(CMD_SLOT);
    if (!cmd || cmd.n === this.seenCmd) return;
    this.seenCmd = cmd.n;
    if (this.kind !== "panel" || !this.rules) return;
    const item = this.state.items.find((i) => i.id === cmd.id);
    if (item && this.isSpecGate(item)) this.pressVerdict(item, cmd.verdict || "approve", cx);
  }

  // fh gives one focus handle per button id. Handles are made in init only, as herdr's
  // gpui-kit.d.ts asks (never in render). A button that stops rendering gives its handle back
  // at the next render. With the pool empty a button shares the mod's own handle.
  fh(id) {
    this.fhSeen[id] = true;
    if (!this.fhs[id]) this.fhs[id] = this.fhPool.pop() || this.focus;
    return this.fhs[id];
  }

  // fhRelease returns the handles of buttons the last render did not draw.
  fhRelease() {
    const seen = this.fhSeen;
    this.fhSeen = {};
    for (const id of Object.keys(this.fhs)) {
      if (seen[id]) continue;
      if (this.fhs[id] !== this.focus) this.fhPool.push(this.fhs[id]);
      delete this.fhs[id];
    }
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    if (this.kind === "waits" || this.kind === "panel") this.wakeRead(cx);
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) {
      return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    }
    // Ctrl plus wheel zooms from every root of the cockpit (run B37, F3): one handler on the root of each view.
    return this.renderKind(cx).on_scroll_wheel(this.zoomWheel());
  }

  renderKind(cx) {
    switch (this.kind) {
      case "banner": return this.renderBanner(cx);
      case "views": return this.renderViews(cx);
      case "dock": return this.renderDock(cx);
      case "burn": return this.renderBurn(cx);
      case "units": return this.renderUnits(cx);
      case "agents": return this.renderAgents(cx);
      case "head": return this.renderHead(cx);
      case "rail": return this.renderRail(cx);
      case "panel": return this.renderPanel(cx);
      case "soon": return this.renderSoon(cx);
      default: return this.renderWaits(cx);
    }
  }

  // styled applies one entry of the shared style block (rules.json "style") to an element: the
  // size, the weight, the mono or UI face and the colour token. font_ui "" means Herdr's own face.
  styled(el, spec) {
    const s = this.rules.style;
    let out = el.text_size(spec.size);
    if (spec.weight) out = out.font_weight(spec.weight);
    if ((spec.mono || this.monoUi()) && s.font_mono) out = out.font_family(s.font_mono);
    else if (!spec.mono && !this.monoUi() && s.font_ui) out = out.font_family(s.font_ui);
    if (spec.colour) out = out.text_color(this.tok(spec.colour));
    return out;
  }

  // label draws a group label: the shared "label" style, in capitals.
  label(text) {
    return this.styled(div().flex_none(), this.rules.style.label).child(String(text).toUpperCase());
  }

  renderPlaceholder() {
    return v_flex().size_full().p(12).bg(this.tok("surface_raised")).child(this.label(this.rules.placeholder_labels[this.kind]));
  }

  // renderNoTokens: without the token file every tok() is the theme foreground,
  // so the zone would draw text on a background of the same colour. It names the
  // missing file instead, in theme colours by their Herdr names.
  renderNoTokens() {
    const t = theme();
    if (!this.tokensRead) return h_flex().size_full().bg(t.surface);
    const path = appHome() + "/tokens/znd.json";
    const word = (this.rules && this.rules.colour_map_missing) || "";
    return h_flex().size_full().items_center().px(8).bg(t.surface)
      .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(word + " " + path).child(word + " " + path));
  }

  groupMark(item) {
    const name = "group_" + (item.group || "blocked");
    return div().w(8).h(8).rounded(2).bg(this.tok(name)).tooltip(String(item.group || ""));
  }

  // button has the five looks of UI rule 19: default, hover, pressed (active), a 2 px
  // focus ring, and off. An off button still takes the keyboard focus; offTip is its
  // hover text. Enter or Space on a focused button presses it.
  // main false draws a button of the second kind: no fill, a 1 px line (cockpit plan 5, button_other).
  // The size, radius, weight and the two fills come from the shared style block (cockpit plan 5).
  button(id, label, onClick, enabled, offTip, main) {
    const on = enabled !== false;
    const other = main !== true;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    const m = this.rules.style.button_main;
    const accent = this.tok("accent");
    const fill = tint(accent, "26", this.tok("surface_hover"));
    return div().id(id).min_h(b.min_h).min_w(b.min_w).px(b.pad_x).flex().items_center().justify_center().rounded(this.rad(b.radius)).track_focus(this.fh(id))
      .when(!other, (el) => el.bg(fill).border_1().border_color(accent))
      .when(other, (el) => el.border_1().border_color(this.tok(o.line_colour)))
      .when(!on, (el) => el.opacity(this.rules.button_off_opacity))
      .when(true, (el) => textUi(el, this.rules.style, b.size, other ? this.tok(o.text) : accent)).font_weight(b.weight)
      .focus((s) => s.border(b.focus_ring).border_color(this.tok("text")))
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
      .when(!on && !!offTip, (el) => el.tooltip(offTip))
      .child(label);
  }

  // mark: the 8 px square that goes with a state word (rule 15: a state is a word and a mark, never colour alone).
  mark(token) {
    return div().w(8).h(8).flex_none().rounded(4).bg(this.tok(token));
  }

  // bannerLine: the colour of the 2 px line under the banner. state_needs_you while a wait or an
  // agent needs you, else line (cockpit plan 4.1). An error never hides a waiting agent.
  bannerLine() {
    if (this.demoOn()) return this.tok("state_needs_you");
    const waiting = !this.state.err && this.state.items.length > 0;
    return this.tok(waiting || longestWaiting(agents() || []) ? "state_needs_you" : "line");
  }

  // bannerBar: the 64 px banner (the layout sets the height): padding 16, gap 16, the line as a
  // bottom border inside the block.
  bannerBar() {
    return h_flex().size_full().items_center().gap(16).px(16).bg(this.tok("surface"))
      .border_b(2).border_color(this.bannerLine());
  }

  renderBanner(cx) {
    // The cockpit demo draws the banner of Main.png: the oldest wait of the cast, no error, no slow note.
    const demo = this.demoOn();
    const dm = this.rules.cockpit_demo;
    const st = demo ? Object.assign({}, this.state, { err: null, slowNote: "", staleNote: "", loaded: true }) : this.state;
    const s = this.rules.style;
    const bar = this.bannerBar().child(this.label(this.rules.banner_label));
    const raw = demo ? Object.assign({ id: dm.waits[0].id, detail: "" }, dm.banner) : st.nextMove ? st.items.find((i) => i.id === st.nextMove) : null;
    if (!raw) {
      // No Foreman item: an agent that needs you comes first, also when the list failed, so an
      // error never hides it (F7); the empty words only show when nobody waits (R11).
      const need = longestWaiting(agents() || []);
      if (need) return this.renderAgentsNeedYou(bar, need);
    }
    const item = raw ? Object.assign({}, raw, { kind_word: raw.kind_word || this.wordFor(raw) }) : null;
    // The five states and their sentences come from bannerState (run B38); the last move stays while the list is read again.
    const view = bannerState(this.rules, Object.assign({}, st, { nextLine: bannerNextLine(this.rules, shared(DEADLINE_SLOT)) }), item, this.lastMove || null);
    if (item && view.state !== "error") this.lastMove = item;
    if (view.state === "error") {
      // The words, what to do and the first error line (UI rule 20); the hover holds the same.
      const msg = view.text + ": " + view.todo + (st.err.detail ? " | " + st.err.detail : "");
      return bar.child(this.styled(div().flex_1().truncate().tooltip(msg), Object.assign({}, s.body, { colour: "warn" })).child(view.text + ": " + view.todo));
    }
    if (view.state === "loading" || view.state === "empty") {
      const head = view.text || view.secondary;
      const sub = view.text ? view.secondary : "";
      return bar
        .child(this.styled(div().flex_1().truncate().tooltip(head), Object.assign({}, s.sentence, { colour: "text_muted" })).child(readingText(head, this.tok("text_muted"), !this.rules.reduced_motion)))
        .when(!!sub, (el) => el.child(this.styled(div().flex_none().tooltip(sub), Object.assign({}, s.meta, { colour: "text_muted" })).child(readingText(sub, this.tok("text_muted"), !this.rules.reduced_motion))))
        .when(!!st.slowNote, (el) => el.child(this.slowChild()));
    }
    // The sentence "<project> asks: <title>", or the title alone with no project; the kind word
    // and the age after it, muted (R3: a label, not a wait colour).
    const buttons = view.buttons.map((b) => {
      const id = b.id === "open" ? "banner-act" : "banner-" + b.id;
      const press = () => {
        if (b.id === "open") return this.openItem(item);
        // The banner answers through the Waits panel: select the row, the panel makes the dry run and shows its confirm strip. One press never records a verdict.
        setShared(SEL_SLOT, item.id);
        setShared(CMD_SLOT, { n: Date.now(), id: item.id, verdict: b.id });
        this.showPanel("waits", "panel-waits");
      };
      const spec = this.isSpecGate(item);
      const on = !demo && !view.off && (b.id === "open" ? this.openable(item) : spec || !!this.itemFile(item));
      const tip = demo ? this.rules.demo_tip : view.off ? view.tip : this.rules.no_file_text;
      return this.button(id, b.label, press, on, tip, b.main);
    });
    return bar
      .child(this.styled(div().flex_1().truncate().tooltip(view.text + " | " + (item.detail || "")), Object.assign({}, s.sentence, { colour: "text" })).child(view.text))
      .child(this.styled(div().flex_none().tooltip(view.tip || item.since || ""), Object.assign({}, s.meta, { size: 12 })).child(view.secondary))
      .when(!!st.slowNote, (el) => el.child(this.slowChild()))
      .when(demo, (el) => el.child(this.demoTag()))
      // A button is off, with its reason on hover, when the item has no file (Q4, rule 19 off look), when the move is
      // partial, or in the demo ("demo").
      .children(buttons);
  }

  // demoTag: the word "demo" in muted mono, drawn in each view that shows the cockpit demo cast (plan 7).
  demoTag() {
    return this.styled(div().flex_none().tooltip(this.rules.demo_tip), this.rules.style.meta).child(this.rules.demo_word);
  }

  // demoOn: the cockpit demo cast draws in place of the real one. It is a shared value, so it is gone
  // after a Herdr restart; nothing of it is written to a file. It ends demo_ttl_ms after its start.
  demoOn() {
    if (!this.rules) return false;
    const m = String(shared(DEMO_SLOT) || "").match(/^on (\d+)$/);
    return !!m && Date.now() - Number(m[1]) < this.rules.demo_ttl_ms;
  }

  // The flag is the shared value, so every copy sees it change. Each call writes a new word, since an
  // unchanged value does not wake the copies (SE.5). The words "off <ms>" end the demo.
  toggleDemo(on) {
    demoStamp = Math.max(Date.now(), demoStamp + 1);
    setShared(DEMO_SLOT, (on ? "on " : "off ") + demoStamp);
  }

  // slowChild: "znd is slow, <age>" in the muted colour (C1), next to the last good banner.
  slowChild() {
    const text = this.state.slowNote;
    return div().flex_none().truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(text).child(text);
  }

  // renderAgentsNeedYou: "<n> agent(s) need you: <name>, <age>" for the agent waiting
  // longest, and Open terminal (R11). The count is every agent in the blocked state.
  renderAgentsNeedYou(bar, a) {
    const r = this.rules;
    const n = (agents() || []).filter((x) => x.status === "blocked").length;
    const words = fill(n === 1 ? r.agents_need_you.one : r.agents_need_you.many, { n: n });
    const age = a.since == null ? "" : fmtAge(r, (Date.now() - a.since) / 1000);
    const text = words + ": " + agentName(a, r.words.no_name) + (age ? ", " + age : "");
    return bar
      .child(div().w(8).h(8).rounded(2).bg(this.tok("state_needs_you")))
      .child(div().flex_1().truncate().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).tooltip(text).child(text))
      .when(!!this.state.slowNote, (el) => el.child(this.slowChild()))
      .child(this.button("banner-open-agent", r.words.open_terminal, () => this.openAgent(a), true, "", true));
  }

  // renderUnits: the units rail (cockpit plan 4.2). One entry per Herdr space: the name, and under it
  // the state line in the colour of its strongest state. The active space is a card. A click runs
  // space.select, the "+" at the bottom runs space.new. More spaces than units_max end in "+N more"
  // with the names on hover (no scroll, rule 11).
  renderUnits(cx) {
    const r = this.rules;
    const s = r.style;
    // The cockpit demo lists the cast of Main.png: entries that do nothing, a "+" that is off.
    const demo = this.demoOn();
    // The ordered rows with their words and marks come from unitsView (run B38): needs you, working, done, idle.
    // The demo cast keeps its own statuses and order.
    const view = demo ? null : unitsView(r, spaces(), agents());
    const all = demo ? this.rules.cockpit_demo.units : view.rows.map((x) => x.sp);
    const rowOf = {};
    if (view) for (const x of view.rows) rowOf[x.id] = x;
    const shown = all.slice(0, r.units_max);
    const rest = all.slice(r.units_max);
    // Under the fold line the column is 48 px and draws initials with the state mark (run B37, D7), in the same order.
    const fold = this.foldNow();
    if (fold) this.syncFold(fold, cx);
    if (fold && fold.folded) return this.renderUnitsFolded(shown, demo, rowOf, view);
    // Two units with one name get a second mark after the name (U1); the demo cast has unique names.
    const marks = demo ? {} : unitMarks(all);
    // The meter block the Burn mod keeps in its slot: the context fill per unit (run B24). The demo has none.
    const burn = demo ? null : shared("znd.burn.state");
    const meter = burn && burn.data ? burn.data.meter : null;
    const entries = shown.map((sp) => {
      const mark = marks[sp.id] || "";
      const ctx = demo ? null : unitContext(r, meter, sp.folder, Date.now());
      const line = demo ? unitLine(r, sp.statuses) : rowOf[sp.id];
      const id = "unit-" + (demo ? "demo-" + sp.name : sp.id);
      const go = () => {
        if (!demo) run("space.select", { id: sp.id });
      };
      return v_flex().id(id).w_full().min_h(46).px(10).py(9).gap(2).rounded(this.rad(s.card.radius)).track_focus(this.fh(id))
        .when(sp.active, (el) => el.bg(this.tok("surface_raised")).border_1().border_color(this.tok(s.card.line_colour)))
        .when(!demo, (el) => el.hover((st) => st.bg(this.tok("surface_hover"))).active((st) => st.bg(this.tok("surface_selected"))))
        .focus((st) => st.border_2().border_color(this.tok("text")))
        .on_click(go)
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter" || e.keystroke === "space") {
            cx2.stop_propagation();
            go();
          }
        })
        .child(h_flex().w_full().items_center().gap(6)
          .child(this.styled(div().flex_1().truncate().tooltip(sp.name + (mark ? ", " + mark : "")), Object.assign({}, this.rules.style.unit, { colour: "text" })).child(sp.name))
          .when(!!mark, (el) => el.child(this.styled(div().flex_none().tooltip(sp.folder || mark), { size: 12, mono: true, colour: "text_muted" }).child(mark)))
          .when(!!ctx, (el) => el.child(this.styled(div().flex_none().tooltip(ctx.tip), { size: 11, mono: true, colour: ctx.warn ? "warn" : "text_muted" }).child(ctx.text))))
        .child(h_flex().w_full().items_center().gap(6)
          .child(this.mark(line.token))
          .child(this.styled(div().flex_1().min_w(0).tooltip(line.text), { size: 11, mono: true, colour: line.token }).child(readingText(line.text, this.tok("text_muted"), !this.rules.reduced_motion))));
    });
    // Empty and error: the sentence of the word file in place of the rows, with what to do (rule 20).
    const note = view && (view.state === "empty" || view.state === "error")
      ? [this.styled(div().flex_none().tooltip(view.text + (view.todo ? ": " + view.todo : "")), Object.assign({}, s.body, { colour: view.state === "error" ? "warn" : "text_muted" }))
        .child(view.text + (view.todo ? ": " + view.todo : ""))]
      : [];
    const more = rest.length
      ? [this.styled(div().truncate().tooltip(rest.map((sp) => sp.name).join(", ")), Object.assign({}, s.meta, { size: 12 })).child(fill(r.unit_more, { n: rest.length }))]
      : [];
    return v_flex().size_full().px(10).py(12).gap(6)
      .child(h_flex().items_center().gap(8).child(this.label(this.rules.units_label)).child(div().flex_1()).when(demo, (el) => el.child(this.demoTag())))
      .children(note)
      .children(entries)
      .children(more)
      .child(div().flex_1())
      // Look 2026-12-13: a divider above the "+", the same 1 px line as the rail divider.
      .child(div().w_full().h(1).flex_none().bg(this.tok("line")))
      .child(h_flex().child(this.button("units-new", "+", () => run("space.new", {}), !demo, r.demo_tip, false).tooltip(demo ? r.demo_tip : r.new_space_tip)));
  }

  // renderUnitsFolded: the 48 px strip of the units view. One cell per unit: its initials and the state mark in the
  // colour of its strongest state; the name and the state word are the hover. A click selects the unit.
  renderUnitsFolded(shown, demo, rowOf, view) {
    const r = this.rules;
    // Empty and error: one cell with the mark and the sentence (with what to do) on hover; 48 px has no room for the words.
    const said = view && (view.state === "empty" || view.state === "error") ? view.text + (view.todo ? ": " + view.todo : "") : "";
    const note = said
      ? [h_flex().w_full().min_h(40).flex_none().items_center().justify_center().tooltip(said).child(this.mark(view.state === "error" ? "warn" : "text_muted"))]
      : [];
    const cells = shown.map((sp) => {
      const line = demo ? unitLine(r, sp.statuses) : rowOf[sp.id];
      const id = "unit-fold-" + (demo ? "demo-" + sp.name : sp.id);
      const go = () => {
        if (!demo) run("space.select", { id: sp.id });
      };
      return v_flex().id(id).w_full().min_h(40).flex_none().items_center().justify_center().gap(2).rounded(this.rad(r.style.card.radius)).track_focus(this.fh(id))
        .tooltip(sp.name + ": " + line.text)
        .when(sp.active, (el) => el.bg(this.tok("surface_raised")).border_1().border_color(this.tok(r.style.card.line_colour)))
        .when(!demo, (el) => el.hover((st) => st.bg(this.tok("surface_hover"))).active((st) => st.bg(this.tok("surface_selected"))))
        .focus((st) => st.border_2().border_color(this.tok("text")))
        .on_click(go)
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter" || e.keystroke === "space") {
            cx2.stop_propagation();
            go();
          }
        })
        .child(this.styled(div().flex_none(), Object.assign({}, r.style.unit, { colour: "text" })).child(initialsOf(sp.name)))
        .child(this.mark(line.token));
    });
    return v_flex().size_full().px(4).py(10).gap(4)
      .children(note)
      .children(cells)
      .child(div().flex_1())
      .child(div().id("units-new-fold").w_full().h(32).flex_none().flex().items_center().justify_center().rounded(this.rad(r.style.card.radius))
        .tooltip(demo ? r.demo_tip : r.new_space_tip)
        .when(!demo, (el) => el.hover((st) => st.bg(this.tok("surface_hover"))).on_click(() => run("space.new", {})))
        .child(this.styled(div(), { size: 14, mono: true, colour: demo ? "text_dim" : "text_muted" }).child("+")));
  }

  // openTerminal: the space and the tab of a terminal, then Terminals, then the focus, so the keyboard
  // lands in that terminal (the same route as openAgent, for a terminal that may have no agent).
  openTerminal(row) {
    run("space.select", { id: row.space });
    run("tab.select", { id: row.tab });
    setShared("znd.view", "terminals");
    run("layout.select", { stack: "centre", child: "terminals" });
    run("pane.focus", { terminal: row.terminal });
  }

  // applyAgentsList: the value of the key agents_list is applied at the start. A value of herdr shows
  // Herdr's own agents block in the stack under the units; own (the default) leaves our list. A change
  // on the settings page selects the child at once (znd-settings). Nothing runs while herdr-app check loads.
  async applyAgentsList() {
    const res = await zndRun(this.rules, ["settings", "show", "--json"]);
    if (!res || res.code !== 0) return;
    let value = "";
    try {
      for (const e of JSON.parse(res.stdout).settings || []) {
        if (e.key === this.rules.agents_list.key) value = String(e.current || "");
      }
    } catch (e) {
      return;
    }
    const child = this.rules.agents_list.children[value];
    if (child && value !== "own") run("layout.select", { stack: this.rules.agents_list.stack, child: child });
  }

  // renderAgents: the agents list under the units rail (decision D1). The label "AGENTS IN <space>", then one row per
  // terminal of the selected unit: the agent name (the words of the Burn panel), its state word in the
  // colour of that state and its age; a terminal with no agent reads "<name>, no agent". A unit with no
  // terminal reads "no agents". The height is fixed: at most agents_max rows, then "+N more" (rule 6).
  // A click shows that terminal with the keyboard in it. The cockpit demo lists the cast of the design.
  renderAgents(cx) {
    const r = this.rules;
    // The folded strip (48 px) has no room for the agents list; the units view shows the state mark (run B37).
    const fold = this.foldNow();
    if (fold && fold.folded) return v_flex().size_full();
    const demo = this.demoOn();
    const sp = (spaces() || []).find((x) => x.active);
    const list = agents() || [];
    // Which sources were read: the unit's terminals (panes) and the states of their agents (run B38).
    const src = { panes: demo || (spaces() != null && panes() != null), agents: demo || agents() != null };
    let rows = [];
    if (demo) {
      rows = r.cockpit_demo.agents.map((d, i) => ({ id: "demo-" + i, name: d.name, status: d.no_agent ? "" : d.status, age: d.no_agent ? null : d.age_seconds, noAgent: !!d.no_agent }));
    } else if (sp) {
      const tabs = (sp.tabs || []).map((tb) => tb.id);
      rows = (panes() || []).filter((p) => p.terminal && tabs.indexOf(p.tab) >= 0).map((p) => {
        const a = list.find((x) => x.address === p.terminal);
        const base = { id: p.terminal, space: sp.id, tab: p.tab, terminal: p.terminal };
        if (!a) return Object.assign(base, { name: p.name || p.title || r.words.no_name, status: "", age: null, noAgent: true });
        const name = r.agent_words[a.app] || (a.program && a.program.name) || r.words.no_name;
        return Object.assign(base, { name: name, status: a.status, age: a.since == null ? null : (Date.now() - a.since) / 1000, noAgent: false });
      });
    }
    // The longest need first, then the words and marks (agentsView, run B38).
    const view = agentsView(r, rows, src);
    rows = view.rows;
    const shown = rows.slice(0, r.agents_max);
    const rest = rows.length - shown.length;
    const entries = shown.map((row) => {
      const id = "agent-row-" + row.id;
      const text = row.noAgent ? fill(r.agents_no_agent, { name: row.name }) : row.name;
      const go = () => {
        if (!demo) this.openTerminal(row);
      };
      return h_flex().id(id).w_full().flex_none().h(r.row_px).px(8).gap(8).items_center().rounded(6).track_focus(this.fh(id))
        .when(!demo, (el) => el.hover((st) => st.bg(this.tok("surface_hover"))).active((st) => st.bg(this.tok("surface_selected"))))
        .focus((st) => st.border_2().border_color(this.tok("text")))
        .on_click(go)
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter" || e.keystroke === "space") {
            cx2.stop_propagation();
            go();
          }
        })
        .child(this.styled(div().flex_1().truncate().tooltip(text), Object.assign({}, r.style.body, { colour: row.noAgent ? "text_muted" : "text" })).child(text))
        .when(!row.noAgent || view.state === "loading", (el) => el
          .child(this.mark(row.token))
          .child(this.styled(div().flex_none().tooltip(row.word), Object.assign({}, r.style.label, { colour: row.token })).child(readingText(String(row.word).toUpperCase(), this.tok("text_muted"), !this.rules.reduced_motion)))
          .when(row.age != null, (e2) => e2.child(this.styled(div().flex_none(), r.style.meta).child(fmtAge(r, row.age)))));
    });
    const body = [];
    if (view.state === "empty" || view.state === "error") {
      const said = view.text + (view.todo ? ": " + view.todo : "");
      body.push(this.styled(div().flex_none().tooltip(said), Object.assign({}, r.style.body, { colour: view.state === "error" ? "warn" : "text_muted" })).child(said));
    } else body.push(...entries);
    if (rest > 0) body.push(this.styled(div().flex_none().truncate().tooltip(rows.slice(r.agents_max).map((x) => x.name).join(", ")), Object.assign({}, r.style.meta, { size: 12 })).child(fill(r.agents_more, { n: rest })));
    // The label names the space, so a number smaller than BurnMon's count explains itself.
    const title = sp && sp.name && !demo ? fill(r.agents_label_in, { space: sp.name }) : r.agents_label;
    // Look 2026-12-13: a divider above the AGENTS label, the same 1 px line as the rail divider.
    return v_flex().size_full().px(10).pb(12).gap(4)
      .child(div().w_full().h(1).flex_none().mb(8).bg(this.tok("line")))
      .child(h_flex().items_center().gap(8).child(this.label(title).flex_1().min_w(0).truncate().tooltip(title)).when(demo, (el) => el.child(this.demoTag())))
      .children(body);
  }

  // renderHead: the head line over the terminals (cockpit plan 4.3), 28 px in the layout. Left
  // "<program>, <space name>" of the focused terminal in mono 12; right the state word of its agent in
  // mono capitals in the colour of that state. A terminal with no agent shows its title and "no agent".
  // It stays real in the cockpit demo (the terminals do).
  renderHead(cx) {
    const r = this.rules;
    const s = r.style;
    const f = focused();
    const a = f && f.terminal ? (agents() || []).find((x) => x.address === f.terminal) : null;
    const sp = f ? (spaces() || []).find((x) => x.id === f.space) : null;
    const pane = !a && f && f.terminal ? (panes() || []).find((p) => p.terminal === f.terminal) : null;
    const program = a ? agentName(a, r.words.no_name) : pane && pane.title ? pane.title : "";
    const space = a ? a.space_name : sp ? sp.name : "";
    const left = [program, space].filter((x) => x).join(", ");
    const hw = a ? r.head_words[a.status] : null;
    const word = a ? (hw ? hw.word : a.status) : r.head_no_agent;
    const token = hw ? hw.colour : "text_muted";
    return h_flex().size_full().items_center().gap(8).px(12).bg(this.tok("surface")).border_b(1).border_color(this.tok("line"))
      .child(div().flex_1().truncate().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text"))).tooltip(left).child(left))
      .child(this.styled(div().flex_none().tooltip(word), Object.assign({}, s.label, { colour: token })).child(String(word).toUpperCase()));
  }

  // renderPanelCard: one wait as a card (cockpit plan 4.5): the label line with the group mark, the
  // question on two lines at most, the meta line, and the buttons as built (Approve and Send back on a
  // spec gate, Open on a row with a file). A click selects the card (rule 13 exception).
  renderPanelCard(item) {
    const r = this.rules;
    const s = r.style;
    const c = s.card;
    const demo = this.demoOn();
    const spec = this.isSpecGate(item);
    const sel = !demo && shared(SEL_SLOT) === item.id;
    const label = (item.kind_word || this.wordFor(item)) + (item.project ? ", " + item.project : "");
    const meta = "waits " + fmtAge(r, item.age_seconds) + (item.detail ? ", " + item.detail : "");
    const buttons = h_flex().gap(8).items_center();
    // In the demo every button is off with the hover "demo" (the cast is not your waits).
    if (spec) {
      for (const v of r.verdicts) {
        buttons.child(this.button("btn-" + v.id + "-" + item.id, v.label, (e, cx2) => this.pressVerdict(item, v.id, cx2), !demo, demo ? r.demo_tip : "", v.id === "approve"));
      }
    }
    buttons.child(this.button("btn-open-" + item.id, "Open", () => this.openItem(item), !demo && this.openable(item), demo ? r.demo_tip : r.no_file_text, !spec));
    return v_flex().id("card-" + item.id).w_full().flex_none().px(c.pad_x).py(c.pad_y).gap(c.gap).rounded(this.rad(c.radius))
      .bg(this.tok(c.bg)).border_1().border_color(this.tok(sel ? "accent" : c.line_colour))
      .on_click(() => {
        if (demo) return;
        setShared(SEL_SLOT, item.id);
        this.focus.focus();
      })
      .child(h_flex().gap(6).items_center().child(this.groupMark(item)).child(this.label(label)))
      .child(this.styled(div().max_h(40).overflow_hidden().tooltip(item.title + " | " + (item.detail || "")), Object.assign({}, s.question, { colour: "text" })).child(item.title))
      .child(this.styled(div().truncate().tooltip(meta), s.meta).child(meta))
      .child(buttons);
  }

  // renderPanel: the Waits panel (cockpit plan 4.5): "WAITS ON YOU" with the count, the source words,
  // at most panel_max_cards cards then "+N more", and the confirm strip fixed at the bottom. It reads
  // through the same waitsRead slot as the banner, so there is one run for every copy (rule 16).
  renderPanel(cx) {
    this.takeCommand(cx);
    // The cockpit demo lists the three waits of Main.png, with no error and no strip text.
    const demo = this.demoOn();
    const st = demo ? Object.assign({}, this.state, { items: this.rules.cockpit_demo.waits, err: null, loaded: true }) : this.state;
    const r = this.rules;
    const s = r.style;
    const shown = st.items.slice(0, r.panel_max_cards);
    const rest = st.items.slice(r.panel_max_cards);
    let body;
    if (st.err) {
      body = [this.styled(div().tooltip(st.err.text + ": " + (st.err.detail || "")), Object.assign({}, s.body, { colour: "warn" })).child(st.err.text),
        this.styled(div().truncate().tooltip(st.err.detail || ""), s.meta).child("znd waits --json: " + (st.err.detail || ""))];
    } else if (shown.length === 0) {
      body = [this.styled(div(), Object.assign({}, s.body, { colour: "text_muted" })).child(st.loaded ? r.empty_banner : "Loading")];
    } else {
      body = shown.map((item) => this.renderPanelCard(item));
      if (rest.length) {
        body.push(this.styled(div().truncate().tooltip(rest.map((i) => i.title).join(" | ")), Object.assign({}, s.meta, { size: 12 })).child(fill(r.panel_more, { n: rest.length })));
      }
    }
    return v_flex().id("panel-root").size_full().track_focus(this.focus)
      .on_key_down((e, cx2) => {
        if (e.keystroke === "escape") this.cancel(cx2);
        else if (e.keystroke === "enter") this.confirm(cx2);
      })
      .child(v_flex().flex_1().p(12).gap(10)
        .child(h_flex().items_center().gap(8)
          .child(this.styled(div().flex_1(), Object.assign({}, s.label, { colour: "accent" })).child(r.panel_title))
          .when(demo, (el) => el.child(this.demoTag()))
          .child(this.styled(div().flex_none(), s.meta).child(String(st.items.length))))
        .child(this.styled(div().truncate().tooltip(this.countLine()), Object.assign({}, s.meta, { colour: "text_dim" })).child(readingText(this.countLine(), this.tok("text_muted"), !this.rules.reduced_motion)))
        .children(body)
        .child(this.styled(div().truncate().tooltip(r.words.press_again), Object.assign({}, s.meta, { colour: "text_muted" })).child(r.words.press_again)))
      .child(this.renderStrip(cx, st.items));
  }

  // renderRail: the panel rail (cockpit plan 4.4). Eleven panel entries, a divider, then World, Theme and
  // Settings. The chosen entry is a card in the accent colour. An entry whose mod is not installed is
  // off, with its reason on hover (rule 20).
  renderRail(cx) {
    const r = this.rules;
    const re = r.style.rail_entry;
    const panel = String(shared("znd.panel") || "waits");
    const view = String(shared("znd.view") || "terminals");
    const views = { world: "world", theme: "themes", settings: "settings" };
    const iconsOnly = shared("znd.rail.icons") === "on";
    const want = iconsOnly ? "icons" : "text";
    // The layout file starts the rail at 72 px; the stored choice sizes it once per change (run B37).
    if (this.railSide !== want && !checking()) {
      this.railSide = want;
      const w = railWidths(this.base.layout, iconsOnly);
      cx.spawn(async () => {
        run("layout.resize", { id: "rail", px: w.rail });
        run("layout.resize", { id: "side", px: w.side });
      });
    }
    const entry = (e) => {
      const on = this.railOn(e);
      const chosen = this.railLit(e, panel, view);
      const id = "rail-" + e.id;
      return v_flex().id(id).w_full().min_h(re.min_h).flex_none().items_center().justify_center().gap(2).rounded(this.rad(re.radius)).track_focus(this.fh(id))
        .when(chosen, (el) => el.bg(this.tok("surface_raised")).border_1().border_color(this.tok("line")))
        .focus((st) => st.border_2().border_color(this.tok("text")))
        .when(on, (el) => el
          .hover((st) => st.bg(this.tok("surface_hover")))
          .active((st) => st.bg(this.tok("surface_selected")))
          .on_click((ev, cx2) => this.pressRail(e, cx2))
          .on_key_down((ev, cx2) => {
            if (ev.keystroke === "enter" || ev.keystroke === "space") {
              cx2.stop_propagation();
              this.pressRail(e, cx2);
            }
          }))
        .when(!on, (el) => el.tooltip(fill(r.not_installed, { mod: e.mod })))
        .when(on && iconsOnly, (el) => el.tooltip(e.label))
        .child(svg("mods/next-move/icons/" + e.id + ".svg").w(18).h(18).flex_none().text_color(this.tok(!on ? "text_dim" : chosen ? "accent" : "text_muted")))
        .when(!iconsOnly, (el) => el.child(this.styled(div(), Object.assign({}, re, { colour: !on ? "text_dim" : chosen ? "accent" : "text_muted" })).child(e.label)));
    };
    const cut = this.rules.rail.findIndex((e) => e.id === "divider");
    const work = this.rules.rail.slice(0, cut < 0 ? this.rules.rail.length : cut).map(entry);
    const fixed = cut < 0 ? [] : this.rules.rail.slice(cut + 1).map(entry);
    const tip = iconsOnly ? r.rail_toggle_tips.text : r.rail_toggle_tips.icons;
    const flip = (cx2) => {
      setShared("znd.rail.icons", iconsOnly ? "off" : "on");
      cx2.notify();
    };
    const toggle = div().id("rail-toggle").w_full().h(32).flex_none().flex().items_center().justify_center().rounded(this.rad(re.radius)).track_focus(this.fh("rail-toggle"))
      .tooltip(tip)
      .hover((st) => st.bg(this.tok("surface_hover")))
      .focus((st) => st.border_2().border_color(this.tok("text")))
      .on_click((ev, cx2) => flip(cx2))
      .on_key_down((ev, cx2) => {
        if (ev.keystroke === "enter" || ev.keystroke === "space") {
          cx2.stop_propagation();
          flip(cx2);
        }
      })
      .child(svg("mods/next-move/icons/toggle.svg").w(16).h(16).flex_none().text_color(this.tok("text_muted")));
    // The eleven work entries scroll inside the rail with the thin bar; World, Theme and Settings, and the toggle, are a
    // fixed group under them that never scrolls away (run B37).
    return v_flex().id("rail-list").size_full()
      .child(v_flex().id("rail-scroll").flex_1().min_h(0).px(6).pt(10).pb(4).gap(4).overflow_y_scrollbar().children(work))
      .child(div().w_full().h(1).flex_none().bg(this.tok("line")))
      .child(v_flex().id("rail-fixed").flex_none().px(6).py(6).gap(4).children(fixed).child(toggle));
  }

  // renderSoon: the panel of an entry that is not built: its name and the run it comes with.
  renderSoon(cx) {
    const r = this.rules;
    const id = String(shared("znd.panel") || "");
    const entry = r.rail.find((e) => e.id === id);
    const name = entry ? entry.label : r.placeholder_labels.soon;
    const runId = this.rules.soon[id];
    return v_flex().size_full().p(12).gap(8)
      .child(this.styled(div().tooltip(name), Object.assign({}, this.rules.style.unit, { colour: "text" })).child(name))
      .when(!!runId, (el) => el.child(this.styled(div(), Object.assign({}, r.style.body, { colour: "text_muted" })).child(fill(r.soon_text, { run: runId }))));
  }

  // showPanel: the panel column shows one child and remembers it in znd.panel. It shows the cockpit
  // first. The world view is a centre child, so it keeps showing beside the dock.
  showPanel(panel, child) {
    setShared("znd.panel", panel);
    setShared("znd.panel.child", child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "panels", child: child });
  }

  // restorePanel: the dock shows the panel the rail had before World or Theme took it (znd.panel.child, kept by
  // showPanel). A copy of the method in the burn and station mods.
  restorePanel() {
    run("layout.select", { stack: "panels", child: String(shared("znd.panel.child") || "panel-waits") });
  }

  // railLit: whether the rail entry is the lit one. Exactly one entry is lit: the one whose view is open. World, Theme and
  // Settings are views of their own and keep their panel entry dark while they show; a panel entry is lit when its
  // panel is the one in the dock and none of those three views covers the centre.
  railLit(e, panel, view) {
    const views = { world: "world", theme: "themes", settings: "settings" };
    if (e.act) return views[e.act] === view;
    return panel === e.id && Object.values(views).indexOf(view) < 0;
  }

  railOn(e) {
    return !e.mod || !this.installed || this.installed[e.mod] !== false;
  }

  // pressRail: a panel entry shows its panel (the Soon panel for the ones not built). An entry with the
  // field centre, pressed a second time while its panel shows, opens that full view in the stack centre
  // (Burn is the first user). World shows its centre child world; Theme and Settings show
  // their centre child, as the dock buttons did.
  pressRail(e, cx) {
    if (e.act === "world") {
      // One press opens the centre world, the dock keeps its panel; the next press goes back. A click on a desk in
      // the world shows the inspector (panel-world).
      // The small world itself is always in the dock block dock-world (run B49).
      this.toggleView("world", () => {
        setShared("znd.view", "world");
        run("layout.select", { stack: "body", child: "cockpit" });
        run("layout.select", { stack: "centre", child: "world" });
      });
    } else if (e.act === "theme") {
      this.toggleView("themes", () => {
        run("layout.select", { stack: "body", child: "cockpit" });
        this.showCentre("themes");
        run("layout.select", { stack: "panels", child: "panel-theme" });
      });
    } else if (e.act === "settings") {
      this.toggleView("settings", () => {
        setShared(OPEN_SETTINGS_SLOT, Date.now());
        run("layout.select", { stack: "body", child: "cockpit" });
        this.showCentre("settings");
      });
    } else if (e.centre && !e.child) {
      // An entry with a centre view and no panel of its own (Review): one press opens the view, the next goes back.
      this.toggleView(e.centre, () => {
        run("layout.select", { stack: "body", child: "cockpit" });
        this.showCentre(e.centre);
      });
    } else if (e.centre && shared("znd.panel") === e.id) {
      this.toggleView(e.centre, () => this.showCentre(e.centre));
    } else {
      this.showPanel(e.id, e.child || "panel-soon");
    }
    cx.notify();
  }

  // toggleView: the one toggle rule of the rail. An entry whose own view shows goes back to the view
  // before it; otherwise the view showing now is kept in the one slot znd.view.before (Station's Theme
  // Back reads it too) and open() shows the entry's view.
  toggleView(own, open) {
    const now = String(shared("znd.view") || "terminals");
    if (now === own) {
      this.backView(own);
      return;
    }
    setShared("znd.view.before", now);
    open();
  }

  // keptView: the view kept in znd.view.before, as a view that exists. A kept view that is the entry's
  // own view, the scene picker (it would loop) or one the layout lacks (Station's own "station") reads
  // Terminals.
  keptView(own) {
    const v = String(shared("znd.view.before") || "terminals");
    return v !== own && ["terminals", "waits", "review", "plan", "hub-pass", "settings", "burn", "git", "rules", "skills", "machine", "browser", "files", "run", "world"].indexOf(v) >= 0 ? v : "terminals";
  }

  // backView: show the view kept before an entry's view, else Terminals.
  backView(own) {
    const child = this.keptView(own);
    setShared("znd.view", child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
    if (own === "world" || own === "themes") this.restorePanel();
    if (child === "terminals") focusTerminal();
  }

  renderViews(cx) {
    const rows = this.views.length
      ? this.views.map((v) =>
          h_flex().id("view-" + v.id).h(this.rules.row_px).px(10).items_center()
            .hover((s) => s.bg(this.tok("surface_hover")))
            .on_click(() => this.showCentre(v.child))
            .child(div().flex_1().truncate().when(true, (el) => textCond(el, this.rules.style, 13, this.tok("text"))).tooltip(v.title).child(v.title)))
      : [div().px(10).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_dim"))).child("No views installed")];
    return v_flex().size_full().bg(this.tok("surface_raised"))
      .child(div().h(this.rules.row_px).px(10).flex().items_center().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).child("Views"))
      .children(rows);
  }

  renderDock(cx) {
    return h_flex().size_full().items_center().px(8).gap(4).bg(this.tok("surface_raised"))
      .child(this.button("dock-station", "Station", () => this.showCentre("station")))
      // Theme opens the scene picker; Back there returns to the view that showed before it.
      .child(this.button("dock-theme", "Theme", () => {
        const now = shared("znd.view");
        setShared("znd.view.before", now && now !== "themes" ? now : "terminals");
        this.showCentre("themes");
      }))
      .child(this.button("dock-terminals", "Terminals", () => this.showCentre("terminals")))
      .child(div().flex_1())
      // The settings gear (spec of znd-settings, scope step 8). The stamp tells the page to read again.
      .child(this.button("dock-settings", "Settings", () => {
        setShared(OPEN_SETTINGS_SLOT, Date.now());
        this.showCentre("settings");
      }));
  }

  renderBurn(cx) {
    return h_flex().size_full().items_center().px(12).bg(this.tok("surface"))
      .child(div().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_dim"))).child(this.rules.burn_line_text));
  }

  countLine() {
    const c = this.state.counts;
    const w = this.rules.source_words;
    if (this.demoOn()) {
      const g = {};
      for (const i of this.rules.cockpit_demo.waits) g[i.group] = (g[i.group] || 0) + 1;
      const k = this.rules.count_words;
      return [k.blocked + " " + (g.blocked || 0), k.your_turn + " " + (g.your_turn || 0), k.done + " " + (g.done || 0), this.rules.demo_word].join("  |  ");
    }
    // Until the first read has named its source the line says so, not a guess (H5).
    if (!this.state.loaded) return w.reading;
    const src = this.state.source === "snapshot" ? w.snapshot : this.state.staleNote ? w.stale_snapshot : w.foreman;
    const cw = this.rules.count_words;
    const parts = c ? [cw.blocked + " " + c.blocked, cw.your_turn + " " + c.your_turn, cw.done + " " + c.done] : ["no counts"];
    if (this.state.staleNote) parts.push(this.state.staleNote);
    if (this.state.slowNote) parts.push(this.state.slowNote);
    // The source and the age of the last read (run B39).
    parts.push(this.state.readAtMs ? src + ", " + fmtAge(this.rules, Math.max(0, (Date.now() - this.state.readAtMs) / 1000)) : src);
    return parts.join("  |  ");
  }

  // renderWaits: the full view of Waits, the shared layout of run B27: the head row (Back, the count line,
  // Refresh), the body (the waits left, the selected wait right, each scrolling inside itself) and the foot
  // strip across the full width (Open, the answer buttons, and the change that waits for Confirm).
  renderWaits(cx) {
    this.takeCommand(cx);
    const st = this.state;
    const r = this.rules;
    // Oldest first, and a first selection: the oldest wait, so the detail never says "No wait selected" while waits exist.
    const ordered = orderWaits(st.items);
    const sel = firstSelection(ordered.map((i) => i.id), shared(SEL_SLOT));
    const chosen = ordered.find((i) => i.id === sel) || null;
    const rows = ordered.map((item) => {
      return h_flex().id("row-" + item.id).h(r.row_px).px(8).gap(8).items_center()
        .bg(sel === item.id ? this.tok("surface_selected") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        // A row that feeds action buttons: a click selects, the Open button of the foot strip opens (rule 13 exception).
        .on_click(() => {
          setShared(SEL_SLOT, item.id);
          this.focus.focus();
        })
        .child(this.groupMark(item))
        // The kind word and the age are never cut: only the title gives way. The unit leads the title.
        .child(div().flex_none().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(this.wordFor(item)).child(this.wordFor(item)))
        .child(div().flex_1().min_w(0).truncate().when(true, (el) => textCond(el, this.rules.style, 13, this.tok("text"))).tooltip((item.project ? item.project + " | " : "") + item.title + " | " + (item.detail || "")).child((item.project ? item.project + "  " : "") + item.title))
        .child(div().flex_none().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_dim"))).tooltip(item.since || "").child(fmtAge(r, item.age_seconds)));
    });
    let list;
    if (st.err) {
      list = [div().p(10).when(true, (el) => textUi(el, this.rules.style, 13, this.tok("warn"))).child(r.view_words.error + ": " + st.err.text),
        div().px(10).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).child(r.view_words.error_todo),
        div().px(10).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).child("znd waits --json: " + (st.err.detail || ""))];
    } else if (rows.length === 0) {
      list = [div().p(10).when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text_muted"))).child(readingText(st.loaded ? r.empty_banner : fill(r.view_words.loading, { source: "Foreman" }), this.tok("text_muted"), !this.rules.reduced_motion))];
    } else {
      list = rows;
    }
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    const count = this.countLine();
    const head = [
      this.button("back", "Back", () => this.showCentre("terminals")),
      div().flex_none().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).child(r.words.title),
      div().flex_1().truncate().when(true, (el) => textMono(el, this.rules.style, 13, this.tok("text"))).tooltip(count).child(readingText(count, this.tok("text_muted"), !this.rules.reduced_motion)),
      this.button("waits-refresh", r.refresh_label, (e, cx2) => { cx2.spawn(async (cx3) => { await this.refresh(true); cx3.notify(); }); }, !this.busy, r.refresh_tip),
    ];
    return fullLayout(ui, r.grid, {
      id: "waits", head: head, list: list, detail: this.renderWaitDetail(chosen), foot: this.renderWaitsFoot(cx, chosen), footRows: r.foot_rows,
      footEmpty: div().h(r.grid.row).flex().items_center().truncate().when(true, (el) => textUi(el, this.rules.style, 11, this.tok("text_muted"))).tooltip(r.empty_strip).child(r.empty_strip),
      listPx: listColumnPx(this.base.layout, this.logicalW()), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
      .on_mouse_down("back", () => this.showCentre("terminals"))
      // Rule 14: the mouse back button acts anywhere in the window while this view shows
      // (on_window_mouse_up, DOCUMENTED in gpui-kit.d.ts; the zone handler above stays).
      .on_window_mouse_up("back", () => this.showCentre("terminals"))
      .on_key_down((e, cx2) => {
        if (e.keystroke === "escape") this.cancel(cx2);
        else if (e.keystroke === "enter") this.confirm(cx2);
      });
  }

  // renderWaitDetail: the children of the detail section: the selected wait, line by line.
  renderWaitDetail(item) {
    const r = this.rules;
    if (!item) return [div().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_dim"))).child(r.pick_wait)];
    const line = (label, text, colour) => h_flex().min_h(r.row_px).gap(8).items_start()
      .child(div().w(70).flex_none().when(true, (el) => textMono(el, this.rules.style, 11, this.tok("text_muted"))).child(label))
      .child(div().flex_1().when(true, (el) => textUi(el, this.rules.style, 12, this.tok(colour || "text"))).tooltip(text).child(text));
    const kids = [line("KIND", this.wordFor(item)), line("PROJECT", item.project || "-"), line("TITLE", item.title),
      line("WAITS", fmtAge(r, item.age_seconds), "text_muted")];
    if (item.detail) kids.push(line("DETAIL", item.detail, "text_muted"));
    kids.push(line("FILE", this.itemFile(item) || r.no_file_text, "text_muted"));
    return kids;
  }

  // renderWaitsFoot: the children of the foot strip: the button row for the selected wait (Open, and the answer
  // buttons on a spec gate), then the strip text of a change that waits for Confirm, and Confirm and Cancel.
  renderWaitsFoot(cx, item) {
    const r = this.rules;
    const s = this.strip;
    const spec = !!item && this.isSpecGate(item);
    const buttons = h_flex().h(r.row_px).flex_none().gap(8).items_center();
    // Foot order of run B39: Approve, Send back, then Open.
    if (spec) {
      for (const v of r.verdicts) {
        buttons.child(this.button("btn-" + v.id + "-" + item.id, v.label, (e, cx2) => this.pressVerdict(item, v.id, cx2), true, "", v.id === "approve"));
      }
    }
    if (item) buttons.child(this.button("btn-open-" + item.id, "Open", () => this.openItem(item), this.openable(item), r.no_file_text, !spec));
    else buttons.child(this.button("btn-open-none", "Open", () => {}, false, r.pick_wait));
    const kids = [buttons];
    if (s.phase === "empty") return kids;
    kids.push(div().h(18).flex_none().truncate().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).tooltip(s.title).child(s.title));
    const text = s.phase === "dry-running" || s.phase === "running" ? "Working" : s.text;
    kids.push(div().h(18).flex_none().truncate().when(true, (el) => textUi(el, this.rules.style, 12, s.ok ? this.tok("text_muted") : this.tok("warn"))).tooltip(s.text).child(text));
    kids.push(h_flex().h(r.row_px).flex_none().gap(8).items_center()
      .child(this.button("strip-confirm", "Confirm", (e, cx2) => this.confirm(cx2), s.phase === "dry", "", true))
      .child(this.button("strip-cancel", "Cancel", (e, cx2) => this.cancel(cx2))));
    return kids;
  }

  // renderStrip: the confirm strip, fixed height (rule 6). Empty, it shows its hint only while a spec
  // gate row is listed, so a panel with nothing to pick shows no instruction (rule 8).
  renderStrip(cx, items) {
    const r = this.rules;
    const s = this.strip;
    const box = v_flex().h(r.row_px * r.strip_rows).px(10).py(4).gap(2).border_t_1().border_color(this.tok(r.style.card.line_colour));
    if (s.phase === "empty") {
      // Nothing to confirm and nothing to pick: no strip, so no line and no empty room above the small world.
      if (!(items || []).some((i) => this.isSpecGate(i))) return div().h(0);
      return box.child(div().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_dim"))).child(r.empty_strip));
    }
    box.child(div().truncate().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).tooltip(s.title).child(s.title));
    box.child(div().truncate().when(true, (el) => textUi(el, this.rules.style, 12, s.ok ? this.tok("text_muted") : this.tok("warn"))).tooltip(s.text).child(
      s.phase === "dry-running" || s.phase === "running" ? "Working" : s.text));
    const buttons = h_flex().gap(8)
      .child(this.button("strip-confirm", "Confirm", (e, cx2) => this.confirm(cx2), s.phase === "dry", "", true))
      .child(this.button("strip-cancel", "Cancel", (e, cx2) => this.cancel(cx2)));
    return box.child(buttons);
  }
}
