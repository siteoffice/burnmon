// burn: the Herdr mod of the Burn panel. One file, two views chosen by props.view:
// burn (the view in the centre stack: header, one row per unit, a detail of the
// sessions of one unit) and line (the burn line at the bottom of the layout).
//
// It reads the BurnMon snapshot file, and when that file is not fresh it runs one
// fixed program with one fixed argument list (rules.json, collector). It writes no
// file and makes no network call. Every number it shows comes from BurnMon: the
// token and cost figures are read, never worked out here. The pure rules (stale
// factor, collector bound and interval, age and token units, words) live in
// rules.json, which the Go tests check; this file only applies them.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, home, exec, readTextFile, checking, theme, run, props, shared, setShared, terminals, window, spaces, panes, focused, agents, settings, fonts } from "herdr";

// One slot holds the data of the whole mod, so the burn line and the Burn view
// share one read and one collector run.
const SLOT = "znd.burn.state";
// The cockpit demo: the shared value "on <start ms>" that the next-move mod sets (prop cockpit_demo of a
// split pane). The burn line reads it for the 5h and week bars of Main.png. Nothing is written to a file.
const DEMO_SLOT = "znd.cockpit.demo";

// skinName: the name of the skin that shows now, from Herdr's settings (the theme name).
function skinName() {
  return String((settings() || {}).theme || "");
}

// fill puts values into a words template: "{n} sessions, " with { n: 3 }.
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

function fmtTokens(rules, n) {
  const v = Number(n) || 0;
  for (const u of rules.token_units) {
    if (v >= u.min) return (v / u.div).toFixed(u.digits) + u.suffix;
  }
  return String(Math.round(v));
}

// fmtCost: a model with no rate in the price book reads "no price", never 0.00.
// A figure with an unpriced part keeps the figure and says so.
function fmtCost(rules, eur, noPrice) {
  const n = Number(eur) || 0;
  const fig = rules.words.currency + " " + n.toFixed(2);
  if (!noPrice) return fig;
  return n > 0 ? fig + " + " + rules.words.no_price : rules.words.no_price;
}

// costShort is the cost as the cell of a row draws it (run B41): the figure whole, and the remark of a missing
// price as one mark. The hover holds fmtCost, the full text.
function costShort(rules, eur, noPrice) {
  const n = Number(eur) || 0;
  const fig = rules.words.currency + " " + n.toFixed(2);
  if (!noPrice) return fig;
  return n > 0 ? fig + " " + rules.words.no_price_mark : rules.words.no_price;
}

// costLabel is the label of a cost: the one BurnMon wrote, else the rules word.
// It is never empty, so a header with no units still says what the figure is (Q5).
function costLabel(rules, cost) {
  return (cost && cost.label) || rules.words.cost_label;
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

function pad2(n) {
  return (n < 10 ? "0" : "") + n;
}

// fmtExact is the exact local time for a hover (UI rule 17): 24 hours, no AM/PM,
// as the other ZND apps print it. Not a number that came from BurnMon, only a label.
function fmtExact(ms) {
  const d = new Date(ms);
  if (isNaN(d.getTime())) return "";
  return d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate()) + " " +
    pad2(d.getHours()) + ":" + pad2(d.getMinutes()) + ":" + pad2(d.getSeconds());
}

// hhmm is a local clock time, 24 hours, for "resets 11:33" and "as of 10:00" (UI rule 17).
function hhmm(ms) {
  const d = new Date(ms);
  if (isNaN(d.getTime())) return "";
  return pad2(d.getHours()) + ":" + pad2(d.getMinutes());
}

// meterView is what the burn line draws for the 5 hour and week limits, from the `meter` block of the
// document ("znd meter write" figures, session meter spec scope 5). One bar per window the block holds,
// with the percent held to 0..100 and "resets HH:MM"; a figure written more than meter_stale_min ago
// carries "as of HH:MM". With no block, or a block with no window (a team account), `bars` is empty and the
// line says `none`; `tip` is the hover that says how to switch the meter on, or why there is no figure (rule 20).
function meterView(rules, meter, nowMs) {
  const w = rules.words;
  const out = { bars: [], none: w.five_hour_week, tip: meter ? w.meter_no_limits : w.meter_tip };
  if (!meter) return out;
  const staleMs = (Number(rules.meter_stale_min) || 30) * 60000;
  for (const [key, name] of [["five_hour", w.five_hour_short], ["seven_day", w.week_short]]) {
    const l = meter[key];
    if (!l || !isFinite(Number(l.pct))) continue;
    const wrote = Date.parse(l.written_at);
    const resets = Number(l.resets_at) > 0 ? fill(w.meter_resets, { t: hhmm(Number(l.resets_at) * 1000) }) : "";
    out.bars.push({
      name: name,
      pct: Math.max(0, Math.min(100, Math.round(Number(l.pct)))),
      resets: resets,
      as_of: isFinite(wrote) && nowMs - wrote > staleMs ? fill(w.meter_as_of, { t: hhmm(wrote) }) : "",
    });
  }
  return out;
}

// lineSlots: which slots of the burn line fit (run B38). widths holds the estimated px of each slot; the order and the
// slots that give way come from rules.json (line_slots, line_cut). When the slots are wider than the room, the source
// text is cut first, then EUR per hour; the sessions and needs-you slot is never cut. hidden names what was cut.
function lineSlots(rules, room, widths) {
  const hidden = [];
  let total = rules.line_slots.reduce((n, k) => n + (widths[k] || 0), 0);
  for (const k of rules.line_cut) {
    if (total > room) {
      total -= widths[k] || 0;
      hidden.push(k);
    }
  }
  return { shown: rules.line_slots.filter((k) => hidden.indexOf(k) < 0), hidden: hidden };
}

// lineStatus: the world status of the Station at the right end of the burn line (run B49). status is the shared
// value znd.world.status ({agents, working, build, source}, all texts). The parts show in the order counts, source,
// build; when they are wider than room the build figures go first, then the source (rules.status_cut);
// the agent counts are never cut. The needs-you count is not here: it stays in the sessions slot, which is never cut. Widths are
// estimates from the text length (line_char_px), as in lineSlots.
function lineStatus(rules, status, room) {
  if (!status) return { text: "", shown: [], hidden: [] };
  const cp = rules.line_char_px;
  const sep = rules.status_sep;
  const texts = {
    counts: [status.agents, status.working].filter((x) => x).join(sep),
    source: status.source || "",
    build: status.build || "",
  };
  const order = ["counts", "source", "build"].filter((k) => texts[k]);
  const width = (k) => (texts[k].length + sep.length) * cp;
  const hidden = [];
  let total = order.reduce((n, k) => n + width(k), 0);
  for (const k of rules.status_cut) {
    if (total > room && order.indexOf(k) >= 0) {
      total -= width(k);
      hidden.push(k);
    }
  }
  const shown = order.filter((k) => hidden.indexOf(k) < 0);
  return { text: shown.map((k) => texts[k]).join(sep), shown: shown, hidden: hidden };
}

// lineState: the burn line in five states (run B38). No data and an error: BurnMon Dev is closed (with what to do).
// No data yet: "reading BurnMon". No session: "No sessions". A missing 5 h or week figure: the part that is not
// measured. Else full. n is the number of sessions Herdr lists, nowMs the time of the draw.
function lineState(rules, st, n, nowMs) {
  const w = rules.chrome_words;
  if (!st.data) {
    // The cause is the collector's own words (znd missing, timed out), so the line never names the wrong program.
    if (st.err && !isCollecting(rules, st, nowMs)) return { state: "error", text: w.burn_error, todo: w.burn_error_todo, cause: String(st.err), closed: "", parts: "" };
    return { state: "loading", text: w.burn_loading, todo: "", cause: "", closed: "", parts: "" };
  }
  // Data that is not from a fresh BurnMon Dev snapshot (the collector gave it): BurnMon Dev is closed. The sentence
  // is a part of the line that is never cut, whatever state the figures are in.
  const closed = st.source === "file" ? "" : w.burn_error + ": " + w.burn_closed_todo;
  const meter = st.data.meter;
  const missing = Object.keys(rules.line_parts).filter((k) => !(meter && meter[k] && isFinite(Number(meter[k].pct))));
  const parts = missing.length === 0 ? "" : missing.length === Object.keys(rules.line_parts).length ? w.burn_partial : fill(rules.line_part_one, { part: rules.line_parts[missing[0]] });
  if (n === 0) return { state: "empty", text: w.burn_empty, todo: "", cause: "", closed: closed, parts: parts };
  if (parts) return { state: "partial", text: parts, todo: "", cause: "", closed: closed, parts: parts };
  return { state: "full", text: "", todo: "", cause: "", closed: closed, parts: "" };
}

// hostScale: the zoom factor of the host settings (1 when unreadable), the factor logicalWidth divides by.
function hostScale(getSettings) {
  try { return Number((getSettings() || {}).zoom) > 0 ? Number(getSettings().zoom) : 1; } catch (e) { return 1; }
}

// lineRoom: the px the slots of the burn line share. The window width is divided by the zoom factor (run B37 reads
// the same logical width), then the padding and the gaps are taken off.
function lineRoom(rules, winW, zoom) {
  const z = Number(zoom) > 0 ? Number(zoom) : 1;
  return winW / z - 2 * rules.line.pad - 8 * rules.line.gap;
}

// lineFixedPx: the estimated px of the parts that never give way: the gaps, the BURN label, the text
// of a missing 5 h or week figure and the closed sentence (estimate from the text length, line_char_px a character).
function lineFixedPx(rules, label, parts, closed) {
  const cp = rules.line_char_px;
  return 2 * rules.line.gap + (String(label).length + String(parts).length + String(closed).length) * cp;
}

// statusCountsPx: the estimated px of the agent counts of the world status.
function statusCountsPx(rules, status) {
  const t = status ? [status.agents, status.working].filter((x) => x).join(rules.status_sep) : "";
  return t ? (t.length + rules.status_sep.length) * rules.line_char_px : 0;
}

// stateWord is the word of a stage, from rules.json (UI rule 15); a stage the
// file does not know shows as it is.
function stateWord(rules, state) {
  return (rules.state_words && rules.state_words[state]) || String(state || "");
}

// hoverText is the hover of the freshness word: the error, if any, and the exact
// local time of the data.
function hoverText(st, exact) {
  return [st.err || "", exact ? "data from " + exact : ""].filter((x) => x).join(" | ");
}

function firstLine(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0)[0] || "";
}

// lastFolder is the last folder name of a Windows or POSIX path: the key of a unit.
function lastFolder(p) {
  const s = String(p || "").split("\\").join("/").replace(/\/+$/, "");
  return s.slice(s.lastIndexOf("/") + 1);
}

// matchKey is lastFolder with the case rule of the platform (Windows ignores case).
function matchKey(rules, platform, p) {
  const k = lastFolder(p);
  return rules.case_insensitive_platforms.indexOf(platform) >= 0 ? k.toLowerCase() : k;
}

// fileIsFresh: the snapshot file is the source while its written_at is within
// stale_factor ticks (BurnMon's own IsStale rule). A file without burn_units
// (written by an older BurnMon) is no source for this panel.
function fileIsFresh(rules, snap, nowMs) {
  if (!snap || !Array.isArray(snap.burn_units)) return false;
  const written = Date.parse(snap.written_at);
  const tick = Number(snap.tick_seconds);
  if (!isFinite(written) || !(tick > 0)) return false;
  return (nowMs - written) / 1000 <= rules.stale_factor * tick;
}

// isCollecting: a collector run is under way. The mark lives in shared(), which
// Herdr keeps over a reload and a restart, while the task that would clear it
// stops with its copy. So a mark older than the collector bound is no run.
function isCollecting(rules, st, nowMs) {
  return !!st.collecting && nowMs - (st.lastStartMs || 0) < rules.collector.timeout_ms;
}

// mayCollect: one collector run at a time, and the next one min_interval_ms after the
// last run ENDED (Q10), so a slow run never leaves less than the interval before the next.
function mayCollect(rules, st, nowMs) {
  if (isCollecting(rules, st, nowMs)) return false;
  return !st.lastEndMs || nowMs - st.lastEndMs >= rules.collector.min_interval_ms;
}

// windowSec is how long a result counts as current: a file for stale_factor ticks,
// a collector result until the next run, allowed min_interval_ms after this one ended,
// can have finished (F6: the interval alone made every result read stale).
function windowSec(rules, data, source) {
  if (source === "collector") return (rules.collector.min_interval_ms + rules.collector.timeout_ms) / 1000;
  return rules.stale_factor * (Number(data.tick) || 0);
}

// headerWord is the freshness word of the header: the source and the age of the
// data, "stale, <age>" once the result is past its window, and a running collector
// says "collecting".
function headerWord(rules, st, nowMs) {
  let word = "";
  if (st.data) {
    const age = Math.max(0, (nowMs - st.data.atMs) / 1000);
    word = age > windowSec(rules, st.data, st.source) ? rules.words.stale + ", " + fmtAge(rules, age) : rules.words[st.source] + ", " + fmtAge(rules, age);
  }
  if (isCollecting(rules, st, nowMs)) word = word ? word + " | " + rules.words.collecting : rules.words.collecting;
  return word;
}

// collectorRun is the only place a program starts: the fixed collector of
// rules.json. While herdr-app check loads the mod, init runs for real, so
// nothing starts then. The program runs by its bare name, so Herdr must have
// started with znd on its PATH; otherwise the run is "program not found" and
// the panel says so (words.no_znd).
async function collectorRun(rules) {
  if (checking()) return null;
  try {
    return await exec(rules.collector.program, rules.collector.argv, { timeout: rules.collector.timeout_ms });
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

// flatten turns the sessions of either document into one list of rows. The file
// has them flat (id, state, cost as an object with eur). The collector has the live
// shape (session_id, stage, cost as USD, subagents nested); its euro figure is the
// USD figure times the rate of its unit, the one rate BurnMon used for the unit.
function flatten(doc) {
  const fx = {};
  for (const u of doc.burn_units) {
    if (u.cost && u.cost.usd > 0) fx[u.project] = u.cost.eur / u.cost.usd;
  }
  const rows = [];
  const add = (s) => {
    const folder = lastFolder(s.project) || "unknown";
    const live = typeof s.cost === "number";
    rows.push({
      id: s.id || s.session_id || "",
      folder: folder,
      vendor: s.vendor || "",
      agent: s.agent || "",
      model: s.model || "",
      state: s.state || s.stage || "",
      tokens: Number(s.tokens) || 0,
      eur: live ? s.cost * (fx[folder] || 0) : (s.cost && s.cost.eur) || 0,
      noPrice: !!s.no_price,
      live: live,
    });
    for (const sub of s.subagents || []) add(sub);
  };
  for (const s of doc.sessions || []) add(s);
  return rows;
}

// detailRows: the rows of the foot strip for the picked unit. A BurnMon of run B29 or later writes
// burn_units[].sessions[] with the 30 minute figures of each session, built beside the unit row, so the strip
// adds up to the row; the lifetime total travels in the since-start fields. An older BurnMon has no such list:
// the flat sessions of the document are shown with their lifetime figures, as before.
function detailRows(data, detail) {
  const u = (data.units || []).find((x) => x.project === detail);
  if (u && Array.isArray(u.sessions)) {
    return u.sessions.map((s) => ({
      id: s.id || "",
      vendor: s.vendor || "",
      agent: s.agent || "",
      model: s.model || "",
      state: s.state || "",
      tokens: Number(s.tokens) || 0,
      eur: (s.cost && s.cost.eur) || 0,
      noPrice: !!s.no_price,
      // live: BurnMon marks a session of its live list (run B32); an older one writes no mark.
      live: !!s.live,
      // counted: BurnMon wrote the agent count. ended: a closed session, or a subagent that no longer works.
      counted: s.open !== undefined,
      open: !!s.open,
      estimated: !!s.estimated,
      ended: s.open !== undefined && !s.open && !s.active,
      parent: s.parent_id || "",
      sinceTokens: s.tokens_since_start === undefined ? null : Number(s.tokens_since_start) || 0,
      sinceEur: s.cost_since_start ? s.cost_since_start.eur || 0 : null,
    }));
  }
  return data.sessions.filter((s) => s.folder === detail).map((s) => Object.assign({ sinceTokens: null, sinceEur: null }, s));
}

// openText and countText: the agent count in words. BurnMon counts (internal/agentcount), the mod prints: "3 open
// (1 estimated)", and for a unit "3 open, 11 ended, 2 subagents". A file without the counts is of an older BurnMon.
function openText(rules, n, estimated) {
  return fill(rules.words.open_count, { n: n }) + (estimated ? fill(rules.words.estimated_count, { n: estimated }) : "");
}
function countText(rules, u) {
  if (u.open_count === undefined) return rules.words.count_needs_newer;
  const subs = u.subagent_count ? ", " + fill(u.subagent_count === 1 ? rules.words.subagent_count : rules.words.subagents_count, { n: u.subagent_count }) : "";
  return openText(rules, u.open_count, u.estimated_count) + ", " + fill(rules.words.ended_count, { n: u.ended_count }) + subs;
}

// rowName: who a row of the detail is: the agent and the model, after the word "subagent" for a subagent.
function rowName(rules, s) {
  return [s.parent ? rules.words.subagent : "", s.agent || s.vendor, s.model].filter((x) => x).join(", ") || rules.words.no_name_session;
}

// stripRows: the order and the cut of the foot strip (run B32). With the agent count in the file: the open sessions
// first, each with its subagents right under it, then the ended sessions. Groups inside them: a session that asks for a look
// (state "waiting"), a live one at work, a live idle one (state "dormant"), the rest (ended, dormant, unknown;
// a row that is not live counts as the rest, it is not running). Inside a group tokens high first, a tie keeps
// the order of the input. With more rows than detail_rows the last line takes the place of the last row and
// names how many of the hidden rows are live. Words come from rules.json.
function stripRows(rules, all) {
  const group = (s) => {
    if (s.state === "waiting") return 0;
    if (!s.live) return 3;
    return s.state === "dormant" ? 2 : 1;
  };
  const sorted = all.map((s, i) => ({ s: s, i: i, g: group(s) }));
  sorted.sort((a, b) => a.g - b.g || b.s.tokens - a.s.tokens || a.i - b.i);
  let rows = sorted.map((x) => x.s);
  const counted = rows.some((s) => s.counted);
  if (counted) {
    const under = (p) => rows.filter((s) => s.parent === p.id).sort((a, b) => (a.ended ? 1 : 0) - (b.ended ? 1 : 0));
    const tops = rows.filter((s) => !s.parent).sort((a, b) => (a.ended ? 1 : 0) - (b.ended ? 1 : 0));
    const placed = [];
    for (const p of tops) placed.push(p, ...under(p));
    rows = placed.concat(rows.filter((s) => placed.indexOf(s) < 0));
  }
  if (rows.length <= rules.detail_rows) return { shown: rows, more: "" };
  const shown = rows.slice(0, rules.detail_rows - 1);
  const hidden = rows.slice(shown.length);
  const liveHidden = hidden.filter((s) => (counted ? s.open : s.live)).length;
  let more = fill(rules.words.more, { n: hidden.length });
  if (liveHidden > 0) more += fill(rules.words.live_hidden, { k: liveHidden, live: counted ? rules.words.open : rules.words.live });
  return { shown: shown, more: more };
}

// orderUnits: the units of the Burn list, the top spender first (run B41). Cost in euro high first, a tie by tokens
// high first, then the order of the input; a unit with no cost figure sorts last. Returns a new list.
function orderUnits(units) {
  const eur = (u) => (u.cost && isFinite(Number(u.cost.eur)) ? Number(u.cost.eur) : -Infinity);
  const sorted = units.map((u, i) => ({ u: u, i: i }));
  sorted.sort((a, b) => (eur(b.u) === eur(a.u) ? 0 : eur(b.u) > eur(a.u) ? 1 : -1) || (Number(b.u.tokens) || 0) - (Number(a.u.tokens) || 0) || a.i - b.i);
  return sorted.map((x) => x.u);
}

// pickUnit: the unit the detail shows. The one picked, while it is still in the list; else the top unit, so the
// detail is never empty while units exist; else "" (run B41).
function pickUnit(ordered, selected) {
  if (ordered.some((u) => u.project === selected)) return selected;
  return ordered.length ? ordered[0].project : "";
}

// unitCells: the optional cells of a unit row by the width of the list column (run B41). State word, name and cost
// always fit 232 px; the session count needs 300 px, the tokens per minute 360 px. What is left out is on the hover.
function unitCells(listPx) {
  return { sessions: listPx >= 300, tpm: listPx >= 360 };
}

// sparkFor: the 5 h token series of one session from burn_spark, or null when the document has none (an older znd) or
// no entry for the session (run B41).
function sparkFor(spark, id) {
  const s = spark && spark.sessions ? spark.sessions[id] : null;
  return Array.isArray(s) ? s : null;
}

// sparkBars: the bar heights in px for a series, scaled to the busiest bucket; a bucket with tokens is at least 1 px.
// A missing series is null, which the row draws as the word "not measured". The mod scales, BurnMon counts (rule 16).
function sparkBars(series, maxPx) {
  if (!Array.isArray(series)) return null;
  const max = Math.max.apply(null, series.map((v) => Number(v) || 0).concat([0]));
  return series.map((v) => {
    const n = Number(v) || 0;
    return n > 0 && max > 0 ? Math.max(1, Math.round((n / max) * maxPx)) : 0;
  });
}

// emptyWord: the sentence of a Burn list with no unit. "5 h" only when the 5 h series holds no session either, so the
// sentence is never false; with no series (an older znd) the list is a 30 minute list and says so (run B41).
function emptyWord(rules, spark) {
  const none = spark && spark.sessions && Object.keys(spark.sessions).length === 0;
  return none ? rules.words.no_sessions_5h : rules.words.no_sessions;
}

// barText: the text of a plan bar in the Burn detail: the value against its limit, then the reset time and, for an
// old figure, its age (run B41). b is one bar of meterView.
function barText(rules, b) {
  return [fill(rules.words.bar_text, { name: b.name, pct: b.pct }), b.resets, b.as_of].filter((x) => x).join(", ");
}

// burnReads: whether a view of this mod shows, so the data timer may read. The burn line shows all the
// time and keeps its timer, so the needs-you colour needs no panel open. The compact panel shows while the
// panel column holds Burn; the full view shows while the centre stack holds Burn (run B26, step 6).
function burnReads(kind, panel, view) {
  if (kind === "line") return true;
  return kind === "panel" ? String(panel || "") === "burn" : String(view || "") === "burn";
}

// burnFigures: the rate and the cost the Burn panel and the burn line show. A BurnMon of run B27 or later
// writes the 30 minute fields; an older one writes only the 5 minute fields, and the word then says so.
function burnFigures(burn, w) {
  if (!burn) return null;
  if (burn.tokens_per_minute_30min !== undefined && burn.cost_30min) {
    return { perMin: burn.tokens_per_minute_30min, cost: burn.cost_30min, word: w.last_30_min };
  }
  return { perMin: burn.tokens_per_minute, cost: burn.cost, word: w.last_5_min_fallback };
}

function normDoc(doc) {
  return {
    atMs: Date.parse(doc.written_at),
    tick: Number(doc.tick_seconds) || 0,
    units: doc.burn_units,
    // burn_units_total: tokens, cost { eur, label } and no_price over all units, written by BurnMon (Q9).
    total: doc.burn_units_total || null,
    burn: doc.burn || null,
    // agent_counts: the one agent count; null in a file of an older BurnMon.
    agents: doc.agent_counts || null,
    // meter: the 5 hour and week limits and the context fill per session ("znd meter write"); null without a file.
    meter: doc.meter || null,
    // burn_chart: BurnMon's token total per 60 s slot of the last 30 minutes; the strip draws it as it is.
    chart: (doc.burn_chart && Array.isArray(doc.burn_chart.tokens)) ? doc.burn_chart.tokens : null,
    // burn_spark: tokens per session over the last 5 h in 10 minute buckets, in the snapshot file (run B43) and in the
    // document of "znd live --json"; null without it (an older file or znd). The Burn detail draws one sparkline per
    // session from it.
    spark: (doc.burn_spark && doc.burn_spark.sessions) ? doc.burn_spark : null,
    sessions: flatten(doc),
  };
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

export default class Burn extends View {
  init(initProps, cx) {
    // The layout props come from props() (herdr.d.ts); the first argument of init
    // did not carry them in a layout block, so every zone drew the default view.
    const given = props() || initProps || {};
    this.kind = given.view || "burn";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    this.lineW = 1536;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.skins = {};
    this.radiusRef = 9;
    this.tokensOk = false;
    this.missingTokens = {};
    this.busy = false;
    this.lastReadMs = 0;
    this.selected = "";
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    this.focus = cx.focus_handle();
    for (let i = 0; i < 48; i++) this.fhPool.push(cx.focus_handle());
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      await this.refresh(cx2);
      cx2.notify();
      if (checking()) return;
      this.startTimer(cx2);
    });
  }

  async loadStatic() {
    this.rules = await readJson(appHome() + "/mods/burn/rules.json");
    const tf = await readJson(appHome() + "/tokens/znd.json");
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
    this.skins = (tf && tf.skins) || {};
    this.radiusRef = Number(tf && tf.radius_ref) || 9;
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
  }

  // rad: a corner radius of the shared style block scaled to the radius the shown skin sets in the
  // skins table of the token file (night 9, paper 9, arcade 0). A skin with no entry keeps the block's radius.
  rad(base) {
    const e = this.skins[skinName()];
    if (!e || typeof e.radius !== "number") return base;
    return Math.round((base * e.radius) / this.radiusRef);
  }

  // skinLabel: the name the burn line shows for the skin: night, paper or arcade for the ZND skins,
  // the theme's own name for any other.
  skinLabel() {
    const n = skinName();
    const e = this.skins[n];
    return e && e.label ? String(e.label) : n;
  }

  // The data timer: a read every poll_ms, and one per hidden_poll_ms while the
  // window is hidden (window()?.visible, row A16).
  startTimer(cx) {
    cx.timer.every(this.rules.poll_ms, (cx2) => {
      const w = window();
      if (!burnReads(this.kind, shared("znd.panel"), shared("znd.view"))) {
        this.wasShown = false;
        return;
      }
      if (w && w.visible === false && Date.now() - this.lastReadMs < this.rules.hidden_poll_ms) return;
      cx2.spawn(async (cx3) => {
        // A copy that started before the token file was in the app home reads it
        // again here, else it would draw blank for its whole life.
        if (!this.tokensOk) await this.loadStatic();
        await this.refresh(cx3);
        cx3.notify();
      });
    });
  }

  // wakeRead: the first draw after a view starts to show reads at once, so the data is not a tick late.
  wakeRead(cx) {
    if (!this.rules || !burnReads(this.kind, shared("znd.panel"), shared("znd.view"))) {
      this.wasShown = false;
      return;
    }
    if (this.wasShown) return;
    this.wasShown = true;
    cx.spawn(async (cx2) => {
      await this.refresh(cx2);
      cx2.notify();
    });
  }

  cur() {
    return shared(SLOT) || { data: null, source: "", err: "", collecting: false, lastStartMs: 0, lastEndMs: 0 };
  }

  put(patch) {
    setShared(SLOT, Object.assign({}, this.cur(), patch));
  }

  // refresh: the fresh file wins and no collector runs. Otherwise the last result
  // stays on screen (marked stale by its age) and the collector starts when allowed.
  async refresh(cx) {
    if (!this.rules || this.busy) return;
    this.busy = true;
    try {
      const nowMs = Date.now();
      this.lastReadMs = nowMs;
      const snap = await readJson(home() + "/.burnmon/snapshot.json");
      if (fileIsFresh(this.rules, snap, nowMs)) {
        this.put({ data: normDoc(snap), source: "file", err: "" });
        return;
      }
      const st = this.cur();
      if (snap && Array.isArray(snap.burn_units) && (!st.data || st.data.atMs < Date.parse(snap.written_at))) {
        this.put({ data: normDoc(snap), source: "file" });
      }
      if (mayCollect(this.rules, this.cur(), nowMs)) {
        this.put({ collecting: true, lastStartMs: nowMs });
        cx.spawn(async (cx2) => {
          await this.collect();
          cx2.notify();
        });
      }
    } finally {
      this.busy = false;
    }
  }

  // collect runs the fixed collector once. A failed or slow run keeps the last
  // good result, which then reads stale by its age.
  async collect() {
    const r = await collectorRun(this.rules);
    const next = { collecting: false, lastEndMs: Date.now() };
    if (r === null) {
      next.err = "not run while herdr-app check loads the mod";
    } else if (r.rejected) {
      // Plain words plus the first error line. A timeout is not "not found". The host's
      // reason is not documented, so the words are chosen by its text (inferred).
      const w = this.rules.words;
      const s = String(r.stderr || "");
      const words = /time(d)? ?out/i.test(s) ? w.timeout : /not found|no such file|cannot find|not installed/i.test(s) ? w.no_znd : w.znd_failed;
      const line = firstLine(r.stderr);
      next.err = words + (line ? ": " + line : "");
    } else if (r.code !== 0) {
      next.err = this.rules.words.znd_failed + " (exit " + r.code + ")" + (firstLine(r.stderr) ? ": " + firstLine(r.stderr) : "");
    } else {
      try {
        const doc = JSON.parse(r.stdout);
        if (!Array.isArray(doc.burn_units)) throw new Error("no burn_units");
        next.data = normDoc(doc);
        next.source = "collector";
        next.err = "";
      } catch (e) {
        next.err = "the collector gave no JSON";
      }
    }
    this.put(next);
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

  showTerminals() {
    setShared("znd.view", "terminals");
    run("layout.select", { stack: "centre", child: "terminals" });
    focusTerminal();
  }

  // showWorld: the Station floor over the whole body, as the rail entry World does (plan 4.8).
  showWorld() {
    setShared("znd.view", "world");
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: "world" });
  }

  // pressWorld: the World button toggles. It opens the world view; pressed while the world view shows, it
  // goes back to the view before it. The rule is the one of the rail in the next-move mod (the three
  // methods below are copies of its toggleView, keptView and backView, kept the same text, one slot
  // znd.view.before). A mod cannot call another mod, so each mod holds its copy.
  pressWorld() {
    this.toggleView("world", () => this.showWorld());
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

  // restorePanel: the dock shows the panel the rail had before World or Theme took it (znd.panel.child, kept by the
  // next-move mod when a panel entry is pressed). A copy of the method in the next-move and station mods.
  restorePanel() {
    run("layout.select", { stack: "panels", child: String(shared("znd.panel.child") || "panel-waits") });
  }

  // showThemes: the theme picker in the centre stack. Back there returns to the view that showed before it.
  showThemes() {
    const now = shared("znd.view");
    setShared("znd.view.before", now && now !== "themes" ? now : "terminals");
    run("layout.select", { stack: "body", child: "cockpit" });
    setShared("znd.view", "themes");
    run("layout.select", { stack: "centre", child: "themes" });
  }

  // demoOn: the cockpit demo is on while the shared value holds "on <ms>" less than demo_ttl_ms old.
  demoOn() {
    const m = String(shared(DEMO_SLOT) || "").match(/^on (\d+)$/);
    return !!m && !!this.rules && Date.now() - Number(m[1]) < this.rules.demo_ttl_ms;
  }

  // terminalCounts maps each unit key to the number of Herdr terminals whose
  // folder name equals it. A terminal with no unit counts for nobody.
  terminalCounts(units) {
    const w = window();
    const platform = w ? w.platform : "";
    const keys = (terminals() || []).map((t) => matchKey(this.rules, platform, t.cwd));
    const out = {};
    for (const u of units) {
      const k = matchKey(this.rules, platform, u.project);
      out[u.project] = keys.filter((x) => x === k).length;
    }
    return out;
  }

  stateToken(state) {
    const m = this.rules.state_tokens;
    return m[state] || m.other;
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
    this.wakeRead(cx);
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) {
      return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    }
    switch (this.kind) {
      case "line": return this.renderLine(cx);
      case "panel": return this.renderPanel(cx);
      default: return this.renderBurn(cx);
    }
  }

  // label: a group label in the shared "label" style (rules.json style): mono capitals, 11 px.
  label(text, colour) {
    const s = this.rules.style;
    return textMono(div().flex_none(), s, s.label.size, this.tok(colour || s.label.colour)).child(String(text).toUpperCase());
  }

  // renderPanel: the compact Burn panel of the cockpit (cockpit plan 4.6). Head "BURN" with the source
  // word and age of the data. Card 1: one row per unit with its cost, at most panel_rows rows then
  // "+N more". Card 2: "5 h and week: not measured" (BurnMon has no such field) and the 30 minute strip,
  // which opens the full Burn view. It reads the same shared slot as the burn line; it never scrolls.
  renderPanel(cx) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const st = this.cur();
    const now = Date.now();
    const card = () => v_flex().w_full().flex_none().px(s.card.pad_x).py(s.card.pad_y).gap(s.card.gap).rounded(this.rad(s.card.radius))
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour));
    const mono = (el, size, colour) => textMono(el, s, size, this.tok(colour));
    const ui = (el, size, colour) => textUi(el, s, size, this.tok(colour));
    const cond = (el, size, colour) => textCond(el, s, size, this.tok(colour));
    const units = st.data ? st.data.units : [];
    const shown = units.slice(0, r.panel_rows);
    const rows = shown.map((u) => {
      const sess = st.data.sessions.find((x) => x.folder === u.project);
      const raw = sess ? sess.agent || sess.vendor : "";
      const who = (r.agent_words && r.agent_words[raw]) || raw;
      const name = u.project + (who ? ", " + who : "");
      const cost = fmtCost(r, u.cost && u.cost.eur, u.no_price);
      return h_flex().id("unit-row-" + u.project).h(r.row_px).gap(8).items_center()
        .child(div().w(8).h(8).flex_none().rounded(2).bg(this.tok(this.stateToken(u.state))))
        .child(mono(div().w(r.state_cell_px).flex_none().truncate().tooltip(stateWord(r, u.state)), 11, "text_muted").child(stateWord(r, u.state)))
        .child(cond(div().flex_1().truncate().tooltip(name), 12, "text").child(name))
        .child(mono(div().flex_none().tooltip(cost + " (" + costLabel(r, u.cost) + ")"), 12, "text").child(cost));
    });
    let unitsBody;
    if (!st.data) {
      unitsBody = [ui(div().tooltip(st.err || ""), 12, "text_muted").child(isCollecting(r, st, now) ? w.collecting : w.no_burn_data)];
    } else if (units.length === 0) {
      unitsBody = [ui(div(), 12, "text_muted").child(w.no_sessions)];
    } else {
      unitsBody = rows;
      if (units.length > shown.length) {
        unitsBody = rows.concat([mono(div().h(r.row_px).flex().items_center(), 12, "text_muted").child("+" + (units.length - shown.length) + " more")]);
      }
    }
    const word = headerWord(r, st, now);
    return v_flex().id("burn-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(10)
      .child(h_flex().items_center().gap(8)
        .child(this.label(w.panel_label, "accent"))
        .child(div().flex_1())
        .child(headState(word, hoverText(st, st.data ? fmtExact(st.data.atMs) : ""), (el) => mono(el, 11, "text_muted"), (x) => x)))
      .child(card().children(unitsBody))
      .child(card()
        .child(ui(div().truncate().tooltip(w.five_hour_week), 12, "text_muted").child(w.five_hour_week))
        .child(mono(div().truncate().tooltip(st.data && st.data.burn ? fmtTokens(r, burnFigures(st.data.burn, w).perMin) + " " + w.tokens_per_minute + ", " + burnFigures(st.data.burn, w).word : ""), 12, "text").child(st.data && st.data.burn ? fmtTokens(r, burnFigures(st.data.burn, w).perMin) + " " + w.tokens_per_minute + ", " + burnFigures(st.data.burn, w).word : ""))
        // The strip has its own row, so the longer 30 minute words never push it past the card (Wilco, 2026-12-10).
        .child(this.renderStrip(st.data ? st.data.chart : null)))
      // The hint that the strip above opens the full view, on one line (run B41).
      .child(ui(div().min_w(0).truncate().tooltip(w.press_again), 11, "text_muted").child(w.press_again));
  }

  // renderNoTokens: without the token file every tok() is the theme foreground,
  // so the zone would draw text on a background of the same colour. It names the
  // missing file instead, in theme colours by their Herdr names.
  renderNoTokens() {
    const t = theme();
    if (!this.tokensRead) return h_flex().size_full().bg(t.surface);
    const path = appHome() + "/tokens/znd.json";
    const word = (this.rules && this.rules.words.colour_map_missing) || "";
    return h_flex().size_full().items_center().px(8).bg(t.surface)
      .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(word + " " + path).child(word + " " + path));
  }

  // button has the five looks of UI rule 19: default, hover, pressed (active), a 2 px
  // focus ring, and off. An off button still takes the keyboard focus. Enter or Space
  // on a focused button presses it.
  // other true draws the second look of the shared style: no fill and a 1 px line. An off button shows
  // offTip on hover (the cockpit demo says "demo").
  button(id, label, onClick, enabled, other, offTip) {
    const on = enabled !== false;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    const accent = this.tok("accent");
    const fill = tint(accent, "26", this.tok("surface_hover"));
    return div().id(id).h(b.h).min_w(b.min_w).px(b.pad_x).flex().items_center().justify_center().flex_none().rounded(this.rad(b.radius)).track_focus(this.fh(id))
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

  // The burn line: tokens per minute, the cost of those 30 minutes with its label,
  // the source word and the age.
  renderLine(cx) {
    const r = this.rules;
    const w = r.words;
    const st = this.cur();
    const demo = this.demoOn();
    const dm = r.cockpit_demo;
    const now = Date.now();
    const mono = (el, size, colour) => textMono(el, r.style, size, this.tok(colour));
    const ui = (el, size, colour) => textUi(el, r.style, size, this.tok(colour));
    const cond = (el, size, colour) => textCond(el, r.style, size, this.tok(colour));
    // The window width gives the room the slots share; a change redraws (run B38).
    const bar = h_flex().size_full().items_center().gap(r.line.gap).px(r.line.pad).bg(this.tok("surface"))
      .on_size_change((size, cx2) => { if (Math.abs(size.width - this.lineW) >= 1) { this.lineW = size.width; cx2.notify(); } })
      .child(this.label(w.line_label));
    // The right end: a spacer, then the world status the Station writes (run B49). The skin and World buttons are gone.
    const tail = (used) => this.lineTail(r, demo, used || 0);
    // "<N> open" from BurnMon's agent count, "<M> needs you" from Herdr's agents; the second part is red while M is above 0.
    const list = agents() || [];
    const count = demo ? { open: dm.sessions } : st.data ? st.data.agents : null;
    const n = count ? count.open : -1;
    const m = demo ? dm.needs_you : list.filter((a) => a.status === "blocked").length;
    const view = demo ? { state: "full", text: "", todo: "", parts: "" } : lineState(r, st, n, now);
    if (view.state === "error" || view.state === "loading") {
      const said = view.state === "error" ? view.text + ": " + view.todo + (view.cause ? " (" + view.cause + ")" : "") : view.text;
      // The needs-you count is never cut, so it shows in these two states too; the sentence truncates, and the status
      // is sized against what the sentence and the count take (estimates from the text length, as in lineSlots).
      const needs = fill(w.needs_you_line, { m: m });
      return bar.child(ui(div().flex_1().min_w(0).truncate().tooltip(st.err || said), 12, view.state === "error" ? "warn" : "text_muted").child(readingText(said, this.tok("text_muted"), !this.rules.reduced_motion)))
        .child(mono(div().flex_none(), 12, m > 0 ? "state_needs_you" : "text_muted").child(needs))
        .child(tail(said.length * r.line_char_px + needs.length * r.line_char_px));
    }
    // The 5h and week figure: the bars of the `meter` block (meterView), and for a part that is not measured the
    // words of lineState with the hover that says how to switch the meter on. The cockpit demo draws the two
    // fixed bars of Main.png in the accent colour.
    const pct = (name, value, note) => h_flex().flex_none().items_center().gap(8)
      .child(ui(div(), 12, "text_muted").child(name))
      .child(h_flex().w(r.bar.w).h(r.bar.h).flex_none().rounded(r.bar.h / 2).bg(this.tok("line"))
        .child(div().h(r.bar.h).w(Math.round((r.bar.w * value) / 100)).rounded(r.bar.h / 2).bg(this.tok("accent"))))
      .child(mono(div(), 12, "text").child(value + "%"))
      .when(!!note, (el) => el.child(ui(div().flex_none().tooltip(note), 12, "text_dim").child(note)));
    if (demo) {
      bar.child(pct(w.five_hour_short, dm.five_hour_pct)).child(pct(w.week_short, dm.week_pct));
    } else {
      const mv = meterView(r, st.data ? st.data.meter : null, now);
      for (const b of mv.bars) {
        bar.child(pct(b.name, b.pct, [b.resets, b.as_of].filter((x) => x).join(", ")));
      }
      if (view.parts) bar.child(ui(div().flex_none().tooltip(mv.tip), 12, "text_muted").child(view.parts));
    }
    // The cost with its label. With no data the line says so, in the warn colour.
    let costText;
    if (demo) {
      costText = dm.cost;
    } else if (st.data && st.data.burn) {
      const bf = burnFigures(st.data.burn, w);
      costText = fmtCost(r, bf.cost && bf.cost.eur) + " " + bf.word + " (" + costLabel(r, bf.cost) + ")";
    }
    const sessionsText = view.state === "empty" ? view.text + ", " : (count ? openText(r, n, count.estimated) : w.count_needs_newer) + ", ";
    const needsText = fill(w.needs_you_line, { m: m });
    const word = demo ? w.demo : headerWord(r, st, now);
    // When the slots do not fit, the source text is cut first, then EUR per hour; the needs-you count never (run B38).
    // Widths are estimates from the text length (inferred: no text measure in the host API).
    const cp = r.line_char_px;
    const bars = demo ? 2 : meterView(r, st.data ? st.data.meter : null, now).bars.length;
    const widths = {
      bar5: bars >= 1 ? r.bar.w + 60 : 0, barWeek: bars >= 2 ? r.bar.w + 60 : 0,
      eur: String(costText || "").length * cp, sessions: (sessionsText.length + needsText.length) * cp, source: String(word).length * cp,
      // the agent counts of the world status at the right end are never cut, so the slots make room for them
      fixed: lineFixedPx(r, w.line_label, view.parts, view.closed) + (demo ? 0 : statusCountsPx(r, shared("znd.world.status"))),
    };
    // The width from the host is in window px; the host scale makes the text wider than the estimate (run B37).
    const room = lineRoom(r, this.lineW || 1536, hostScale(settings));
    const fit = lineSlots(r, room, widths);
    const hiddenTip = fit.hidden.map((k) => (k === "source" ? word : costText)).filter((x) => x).join(" | ");
    if (fit.shown.indexOf("eur") >= 0) {
      if (costText) {
        bar.child(mono(div().min_w(0).truncate().tooltip(costText), 12, "text_muted").child(costText));
      } else {
        const text = isCollecting(r, st, now) ? w.collecting : w.no_burn_data;
        bar.child(ui(div().min_w(0).truncate().tooltip(st.err || text), 12, "warn").child(text));
      }
    }
    bar.child(h_flex().flex_none().items_center().tooltip(hiddenTip)
      .child(mono(div(), 12, "text_muted").child(sessionsText))
      .child(mono(div(), 12, m > 0 ? "state_needs_you" : "text_muted").child(needsText)));
    // BurnMon Dev closed and what to do: never cut, next to the needs-you count.
    if (view.closed) bar.child(ui(div().flex_none().tooltip(view.closed), 12, "warn").child(view.closed));
    if (fit.shown.indexOf("source") >= 0) {
      bar.child(mono(div().flex_none().tooltip(hoverText(st, st.data ? fmtExact(st.data.atMs) : "")), 12, "text_dim").child(word));
    }
    return bar.child(tail(fit.shown.reduce((n, k) => n + (widths[k] || 0), 0) - (demo ? 0 : statusCountsPx(r, shared("znd.world.status")))));
  }

  // lineTail: the spacer and the world status, right aligned, in muted mono text. The room is what the other slots
  // leave. Off in the demo (the demo reads no sessions). The full text is the hover, so a cut loses nothing.
  lineTail(r, demo, used) {
    const spacer = div().flex_1().min_w(0);
    const status = demo ? null : shared("znd.world.status");
    if (!status) return spacer;
    const room = lineRoom(r, this.lineW || 1536, hostScale(settings)) - used;
    const fit = lineStatus(r, status, room);
    const full = lineStatus(r, status, 1e9).text;
    return h_flex().flex_1().min_w(0).items_center().justify_end()
      .child(textMono(div().id("line-status").flex_none().tooltip(full), r.style, 12, this.tok("text_dim")).child(fit.text));
  }

  // renderStrip is the 30 minute strip of the burn line: strip.bars bars drawn as
  // sized divs, oldest on the left, each as high as its slot's tokens against the
  // busiest slot. A slot with no tokens is a gap (no bar). Under strip.min_points
  // points it says "Collecting history". The width is the same for any data, so no
  // zone moves (UI rule 6). The numbers are BurnMon's burn_chart; this only scales
  // them to pixels. The strip is a button (R12) with the five looks of UI rule 19, 24 px
  // high (the bars are 20 px plus the 2 px border): a click, Enter or Space opens the Burn
  // view; the hover names the window. With no burn_chart it is off, with its reason on hover.
  renderStrip(chart) {
    const r = this.rules;
    const s = r.strip;
    const list = (chart || []).slice(-s.bars);
    const points = list.filter((v) => Number(v) > 0).length;
    const hover = r.words.strip_hover + ", " + points + " " + r.words.points;
    const on = chart !== null;
    const open = () => {
      // Keep the view before the full Burn view, so the next press on Burn in the rail goes back to it.
      const now = String(shared("znd.view") || "terminals");
      if (now !== "burn") setShared("znd.view.before", now);
      setShared("znd.view", "burn");
      run("layout.select", { stack: "centre", child: "burn" });
    };
    // The strip fills its card, up to its full size, so its background never runs past the card edge.
    const box = h_flex().w_full().max_w(s.bars * (s.bar_px + s.gap_px)).h(s.max_px).items_end().gap(s.gap_px);
    let inner;
    if (chart === null) {
      // No burn_chart in the document: an older BurnMon or znd wrote it (UI rule 20).
      inner = box.items_center().child(div().flex_1().truncate().when(true, (el) => textUi(el, this.rules.style, 11, this.tok("warn"))).tooltip(r.words.history_needs_newer).child(r.words.history_needs_newer));
    } else if (points < s.min_points) {
      inner = box.items_center().child(div().flex_1().truncate().when(true, (el) => textUi(el, this.rules.style, 11, this.tok("text_dim"))).tooltip(hover).child(r.words.collecting_history));
    } else {
      const max = Math.max.apply(null, list.map((v) => Number(v) || 0));
      const bars = [];
      for (let i = list.length; i < s.bars; i++) bars.push(div().flex_1().max_w(s.bar_px).h(0));
      for (const v of list) {
        const n = Number(v) || 0;
        bars.push(div().flex_1().max_w(s.bar_px).h(n > 0 ? Math.max(1, Math.round((n / max) * s.max_px)) : 0).bg(this.tok("accent")));
      }
      inner = box.children(bars);
    }
    return div().id("burn-strip").w_full().max_w(s.bars * (s.bar_px + s.gap_px) + 12).px(4).h(s.button_px).flex_none().flex().items_center().justify_center()
      .rounded(this.rules.style.button.radius).track_focus(this.fh("burn-strip")).tab_index(0).border_2()
      .border_color(this.tok(on ? "surface_raised" : "surface"))
      .bg(this.tok(on ? "surface_raised" : "surface")).opacity(on ? 1 : 0.6)
      .focus((st) => st.border_color(this.tok("text")))
      .tooltip(on ? hover : r.words.history_needs_newer)
      .when(on, (el) => el
        .hover((st) => st.bg(this.tok("surface_hover")))
        .active((st) => st.bg(this.tok("surface_selected")))
        .on_click(() => open())
        .on_key_down((e, cx) => {
          if (e.keystroke === "enter" || e.keystroke === "space") {
            cx.stop_propagation();
            open();
          }
        }))
      .child(inner);
  }

  renderBurn(cx) {
    const r = this.rules;
    const w = r.words;
    const st = this.cur();
    const now = Date.now();
    const units = st.data ? st.data.units : [];
    const counts = st.data ? this.terminalCounts(units) : {};
    // The top spender first, and the top unit picked on open, so the detail is never empty (run B41).
    const ordered = orderUnits(units);
    this.selected = pickUnit(ordered, this.selected);
    const listPx = listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW));
    const cells = unitCells(listPx);
    // The total is BurnMon's burn_units_total (Q9); the mod sums nothing. A file from a
    // BurnMon that does not write it has no total, and the header then says there is no data.
    const tot = st.data ? st.data.total : null;
    const tokens = tot ? Number(tot.tokens) || 0 : 0;
    const eur = tot && tot.cost ? tot.cost.eur || 0 : 0;
    const anyNoPrice = !!(tot && tot.no_price);
    // The label shows also with zero units (Q5, J3).
    const label = costLabel(r, tot ? tot.cost : null);
    const headText = tot
      ? w.total + ": " + fmtTokens(r, tokens) + " tokens  |  " + fmtCost(r, eur, anyNoPrice) + " (" + label + ")"
      : (isCollecting(r, st, Date.now()) ? w.collecting : w.no_burn_data) + " (" + label + ")";
    const head = [
      this.button("back", w.back, () => this.showTerminals(), true, true),
      div().flex_1().truncate().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).tooltip(headText).child(headText),
      div().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_dim"))).tooltip(hoverText(st, st.data ? fmtExact(st.data.atMs) : "")).child(headerWord(r, st, now)),
    ];

    let body;
    if (!st.data) {
      body = [
        div().p(10).when(true, (el) => textUi(el, this.rules.style, 13, this.tok("warn"))).child(isCollecting(r, st, Date.now()) ? w.collecting : w.no_burn_data),
        div().px(10).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(st.err || "").child(
          w.needs + "  |  " + home() + "/.burnmon/snapshot.json  |  " + r.collector.program + " " + r.collector.argv.join(" ") + (st.err ? "  |  " + st.err : "")),
      ];
    } else if (units.length === 0) {
      body = [div().p(10).when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text_muted"))).child(emptyWord(r, st.data.spark))];
    } else {
      body = ordered.map((u) => this.renderUnit(u, counts[u.project] || 0, st, now, cells));
    }
    // The shared layout of run B27: the head row, the unit rows left, the sessions of the picked unit right, and the
    // foot strip across the full width (run B41: only the button that names BurnMon Dev).
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    return fullLayout(ui, r.grid, {
      id: "burn", head: head, list: body, detail: this.renderWindow(st, now), foot: this.renderFoot(), footRows: r.foot_rows,
      footEmpty: div().h(r.grid.row).flex().items_center().when(true, (el) => textUi(el, this.rules.style, 11, this.tok("text_muted"))).tooltip(w.foot_empty).child(w.foot_empty),
      listPx: listPx, onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
      .on_mouse_down("back", () => this.showTerminals())
      // Rule 14: the mouse back button acts anywhere in the window while this view shows
      // (on_window_mouse_up, DOCUMENTED in gpui-kit.d.ts; the zone handler above stays).
      .on_window_mouse_up("back", () => this.showTerminals())
      .on_key_down((e, cx2) => {
        // Escape goes back to the top unit.
        if (e.keystroke === "escape") {
          this.selected = "";
          cx2.notify();
        }
      });
  }

  // renderWindow: the children of the detail section (run B41). The 5 h bar and the week bar over the full detail
  // width, each with its value against its limit; under them the sessions of the selected unit (renderDetail). With
  // no meter block the one line "5 h and week: not measured" with the hover that says how to switch the meter on.
  renderWindow(st, now) {
    const r = this.rules;
    const w = r.words;
    if (!st.data) return [div().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_dim"))).child(w.no_burn_data)];
    const mv = meterView(r, st.data.meter, now);
    const bars = mv.bars.map((b) => {
      const text = barText(r, b);
      return v_flex().id("burn-bar-" + b.name).w_full().flex_none().gap(2).py(4)
        .child(div().w_full().truncate().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text"))).tooltip(text).child(text))
        .child(h_flex().w_full().h(r.bar.h).rounded(r.bar.h / 2).bg(this.tok("line"))
          .child(div().h(r.bar.h).w(b.pct + "%").rounded(r.bar.h / 2).bg(this.tok("accent"))));
    });
    const top = bars.length > 0 ? bars : [div().w_full().h(r.row_px).flex().items_center().truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(mv.tip).child(mv.none)];
    return top.concat(this.renderDetail(st));
  }

  renderUnit(u, count, st, now, cells) {
    const r = this.rules;
    const w = r.words;
    const ageSec = (Number(u.age_seconds) || 0) + Math.max(0, (now - st.data.atMs) / 1000);
    const terms = count >= 2 ? count + " " + w.shared : String(count);
    const costText = fmtCost(r, u.cost && u.cost.eur, u.no_price);
    const perMinFig = fmtTokens(r, (Number(u.tokens) || 0) / 30);
    const perMin = perMinFig + " " + w.tokens_per_minute;
    const perMinShort = perMinFig + w.per_min_short;
    // What a narrow list leaves out of the row is on the hover: sessions, terminals, tokens per minute, last activity.
    const tip = (u.estimated_count ? [w.estimated_tip] : []).concat([u.project, costText + " (" + ((u.cost && u.cost.label) || "") + ")", perMin, countText(r, u), terms + " " + w.terminals, fmtAge(r, ageSec)]).join(" | ");
    // Look 2026-12-14 (Wilco, "Burn centre view gives not all information"): one row left the name 0 px at a 232 or
    // 300 px list column (dot 8, state 84, sessions 28, cost 104, gaps). The unit now takes two grid rows: the name
    // and the cost on top, the state word, the agent count and tokens per minute under it (a cut takes the last first). The state word is never cut.
    const line1 = h_flex().w_full().h(r.row_px).gap(8).items_center()
      .child(div().w(8).h(8).flex_none().rounded(2).bg(this.tok(this.stateToken(u.state))))
      .child(textCond(div().flex_1().min_w(0).truncate(), this.rules.style, 13, this.tok("text")).tooltip(u.project).child(u.project))
      .child(div().w(r.cost_cell_px).flex_none().truncate().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text"))).tooltip(costText).child(costShort(r, u.cost && u.cost.eur, u.no_price)));
    const line2 = h_flex().w_full().h(r.row_px).gap(8).items_center()
      .child(div().w(8).flex_none())
      .child(div().w(r.state_cell_px).flex_none().when(true, (el) => textMono(el, this.rules.style, 11, this.tok("text_muted"))).child(stateWord(r, u.state)))
      .child(div().flex_1().min_w(0).truncate().when(true, (el) => textMono(el, this.rules.style, 11, this.tok("text_muted"))).tooltip(tip).child(countText(r, u) + "  " + perMinShort));
    return v_flex().id("unit-" + u.project).w_full().flex_none().h(r.row_px * 2).px(8).tooltip(tip)
      .bg(this.selected === u.project ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      // A single click shows the sessions of the unit in the detail (rule 13).
      .on_click((e, cx2) => {
        this.selected = u.project;
        this.focus.focus();
        cx2.notify();
      })
      .child(line1)
      .child(line2);
  }

  // renderFoot: the children of the foot strip (run B41). Empty since run B43: no mod starts a program besides the
  // collector, so the old "Open BurnMon Dev" button did nothing and left. A closed BurnMon Dev is said by the burn
  // line and the Burn empty sentence; the strip shows its one muted line (footEmpty).
  renderFoot() {
    return [];
  }

  // The session rows of the detail (run B41): the sessions of the selected unit in the B32 order, each as one row:
  // the state word first, the sparkline of its tokens over the last 5 h, the tokens and the cost of the last 30
  // minutes. The vendor, agent and model are on the hover. The section ends with "{n} more below" when rows are
  // hidden. With no unit selected, or no session, the one muted sentence.
  renderDetail(st) {
    const r = this.rules;
    const w = r.words;
    if (!this.selected || !st.data) {
      return [div().h(r.grid.row).flex().items_center().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_dim"))).child(w.detail_empty)];
    }
    const strip = stripRows(r, detailRows(st.data, this.selected));
    if (strip.shown.length === 0) {
      return [div().h(r.grid.row).flex().items_center().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).child(emptyWord(r, st.data.spark))];
    }
    const rows = strip.shown.map((s) => {
      const cost = fmtCost(r, s.eur, s.noPrice);
      // The hover of a figure holds the lifetime total with the words "since start" when BurnMon wrote one.
      const tokTip = s.sinceTokens === null ? String(s.tokens) : String(s.tokens) + " (" + fmtTokens(r, s.sinceTokens) + " " + w.since_start + ")";
      const costTip = s.sinceEur === null ? cost : cost + " (" + fmtCost(r, s.sinceEur, s.noPrice) + " " + w.since_start + ")";
      const heights = sparkBars(sparkFor(st.data.spark, s.id), r.spark.max_px);
      const who = [s.vendor, s.agent, s.model, s.estimated ? w.estimated_tip : ""].filter((x) => x).join(" | ");
      const spark = heights === null
        ? div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 11, this.tok("text_dim"))).tooltip(w.spark_none).child(w.spark_none)
        : h_flex().flex_1().min_w(0).h(r.spark.max_px).items_end().gap(r.spark.gap_px).tooltip(w.spark_hover)
          .children(heights.map((px) => div().flex_1().h(px).bg(this.tok("accent"))));
      // Look 2026-12-14: the session says who it is (agent, model, vendor) in its own column, not only on the hover.
      const whoText = rowName(r, s);
      const word = s.ended ? w.ended : stateWord(r, s.state);
      return h_flex().h(r.row_px).gap(8).items_center().pl(s.parent ? r.sub_indent_px : 0).when(s.ended, (el) => el.opacity(r.ended_opacity)).tooltip(who)
        .child(div().w(8).h(8).flex_none().rounded(2).bg(this.tok(this.stateToken(s.state))))
        .child(div().w(r.state_cell_px).flex_none().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_muted"))).child(word))
        .child(textCond(div().w(r.who_cell_px).flex_none().truncate(), this.rules.style, 13, this.tok("text")).tooltip(who || whoText).child(whoText))
        .child(spark)
        .child(div().w(r.tokens_cell_px).flex_none().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text"))).tooltip(tokTip).child(fmtTokens(r, s.tokens)))
        .child(div().w(r.cost_cell_px).flex_none().truncate().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text"))).tooltip(costTip).child(costShort(r, s.eur, s.noPrice)));
    });
    // Look 2026-12-14: a head line names the selected unit and its figures above its sessions.
    const unit = (st.data.units || []).find((x) => x.project === this.selected);
    if (unit) {
      const head = fill(w.detail_head, { unit: unit.project, n: countText(r, unit), tpm: fmtTokens(r, (Number(unit.tokens) || 0) / 30), cost: fmtCost(r, unit.cost && unit.cost.eur, unit.no_price) });
      rows.unshift(div().w_full().h(r.row_px).mt(8).flex().items_center().truncate().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).tooltip(head).child(head));
    }
    if (strip.more) {
      rows.push(div().h(r.row_px).flex().items_center().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_dim"))).child(strip.more));
    }
    return rows;
  }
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
