// station: the Herdr mod of the Station view. One file, two views chosen by props.view:
// "floor" (the centre stack: a room per Herdr space, a desk per agent, three states told
// apart by sprite, word and colour) and "inspector" (the dock: the selected desk, its
// question and the one action that advances it).
//
// This file only applies rules.json: the words, the column bands, the motion periods, the
// sprite paths and the answer argv live there, the colours in tokens/znd.json. It reads
// agents() and spaces(), which Herdr redraws by itself. The inspector reads the BurnMon
// snapshot (folder watch, else a tick) and falls back to znd waits --json. It writes one
// file, skin-current.json in the app home (the colours of the picked skin, for the apps),
// and makes no network call. Sprites are PNG files in sprites/ (CC0, see
// THIRD-PARTY.md of the repo).
import { View, div, image, svg } from "gpui-kit";
import { v_flex, h_flex, ScrollHandle } from "gpui-base";
import { appHome, home, exec, readTextFile, writeTextFile, watchFolder, checking, theme, themes, settings, run, props, shared, setShared, agents, spaces, terminals, panes, layout, focused, window, fonts } from "herdr";

const SEL_SLOT = "znd.station.selected";
// The child the centre stack shows, written by every mod that switches it (C2). The
// inspector counts the desk selection only while this reads "world".
const VIEW_SLOT = "znd.view";
// The build time and the image count of the scene in use, "<scene> <ms> <images>". The inspector shows it.
const BUILD_SLOT = "znd.station.build";
const DESK_W = 80;
const DESK_H = 55;
const ROW_H = 16;
// The height kept above No.Far for its line, so the line never reaches a desk name.
const NOFAR_LINE_H = 20;
// One card of the theme picker: a 16:9 preview, the title row and the credit row, in a fixed box.
const PICK_W = 240;
const PICK_IMG_H = 128;
// The button row of a place scene (the demo preview) is in every card, so all cards keep one size.
const PICK_H = PICK_IMG_H + 3 * ROW_H + 2 + 4 * 2 + 12 + 4 + 28 + 4;
// One card of the Skins section: a swatch (name line and five colour chips) and the label row.
const SKIN_W = 160;
const SKIN_CHIP_W = 20;
const SKIN_CHIP_H = 12;
const SKIN_SWATCH_H = 6 * 2 + ROW_H + 4 + SKIN_CHIP_H;
const SKIN_H = SKIN_SWATCH_H + ROW_H + 2 + 4 + 6 * 2 + 4;
// One card of the Theme gallery: a picture (miniature cockpit or scene preview) and the title row.
const THEME_W = 224;
const THEME_ART_H = 112;
const THEME_H = THEME_ART_H + ROW_H + 2 + 4 + 6 * 2 + 4;

// floorReads: whether the floor shows, so its data tick may read. The floor is the world view; while another
// view covers the body the tick reads nothing (run B26, step 6).
function floorReads(view) {
  return String(view || "") === "world";
}

function fill(text, values) {
  let out = String(text);
  for (const k of Object.keys(values)) out = out.split("{" + k + "}").join(String(values[k]));
  return out;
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

async function readJson(path) {
  try {
    const text = await readTextFile(path);
    if (text == null) return null;
    return JSON.parse(text);
  } catch (e) {
    return null;
  }
}

// zndRun is the only place a program starts. While herdr-app check loads the mod, init
// runs for real, so nothing starts then. znd runs by its bare name (as next-move does).
async function zndRun(args) {
  if (checking()) return null;
  try {
    return await exec("znd", args, { timeout: 20000 });
  } catch (e) {
    return { code: -1, stdout: "", stderr: String(e), rejected: true };
  }
}

// fmtAge: "45 s", "12 min", "5 h", "19 d" (UI rule 17). Nothing when the age is unknown.
function fmtAge(rules, sinceMs, nowMs) {
  if (sinceMs == null || !isFinite(sinceMs)) return "";
  const s = Math.max(0, Math.floor((nowMs - sinceMs) / 1000));
  for (const u of rules.age_units) {
    if (s >= u.min) return Math.floor(s / u.div) + " " + u.unit;
  }
  return s + " s";
}

// pad2, hhmm and lastFolder: a local clock time (24 hours, UI rule 17) and the last folder of a path with
// either slash, for the context figure of the inspector.
function pad2(n) {
  return (n < 10 ? "0" : "") + n;
}

function hhmm(ms) {
  const d = new Date(ms);
  return isNaN(d.getTime()) ? "" : pad2(d.getHours()) + ":" + pad2(d.getMinutes());
}

function lastFolder(p) {
  const s = String(p || "").split("\\").join("/").replace(/\/+$/, "");
  return s.slice(s.lastIndexOf("/") + 1);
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
  const w = rules.words;
  const key = lastFolder(folder).toLowerCase();
  const maxAge = rules.context_max_age_min * 60000;
  const rows = key && meter && Array.isArray(meter.sessions)
    ? meter.sessions.filter((s) => String(s.project || "").toLowerCase() === key && s.context_pct != null && isFinite(Number(s.context_pct))
      && nowMs - Date.parse(s.written_at) <= maxAge)
    : [];
  if (rows.length === 0) return null;
  const pct = Math.round(Math.max(...rows.map((s) => Number(s.context_pct))));
  const text = fill(w.context_line, { p: pct });
  const lines = rows.map((s) => fill(w.context_session_line, {
    id: String(s.session_id || "").slice(0, 8), p: Math.round(Number(s.context_pct)), t: hhmm(Date.parse(s.written_at)),
  }));
  return { text: text, warn: pct >= rules.context_warn_at, tip: [text + " " + w.context_tip].concat(lines, [w.context_unattended]).join(" | ") };
}

// planFloor: one room per space, one desk per terminal of that space (an agent or not),
// desks in order of tab_index then seq. A terminal's space comes from its agent, its own
// record, or the tab of its pane. A space with no terminal keeps its room with one empty
// desk (placeholder, the words no_terminal). A terminal of an unknown space has no room.
function planFloor(spaceList, termList, agentList, paneList, no_terminal) {
  const tabInfo = {};
  const tabSpace = {};
  for (const sp of spaceList) {
    for (const tb of sp.tabs || []) {
      tabInfo[tb.id] = tb;
      tabSpace[tb.id] = sp.id;
    }
  }
  const paneOf = {};
  for (const p of paneList) if (p.terminal) paneOf[p.terminal] = p;
  const agentOf = {};
  for (const a of agentList) agentOf[a.address] = a;
  const all = [];
  const seen = {};
  const add = (address, t, a) => {
    if (seen[address]) return;
    seen[address] = true;
    const pane = paneOf[address] || null;
    const tabId = (a && a.tab) || (t && t.tab) || (pane && pane.tab) || "";
    const space = (a && a.space) || (t && t.space) || tabSpace[tabId] || "";
    const tb = tabInfo[tabId] || null;
    all.push({
      address: address,
      space: space,
      tab: tabId,
      tabInfo: tb,
      tab_index: a ? a.tab_index : tb ? tb.index : 0,
      seq: a ? a.seq : 0,
      agent: a,
      status: a ? a.status : null,
      since: a ? a.since : null,
      pane_name: (a && a.pane_name) || (pane && pane.name) || null,
      program: (a && a.program) || (t && t.program) || (pane && pane.program) || null,
      title: (a && a.title) || (t && t.title) || (pane && pane.title) || "",
      placeholder: false,
    });
  };
  for (const t of termList) add(t.address, t, agentOf[t.address] || null);
  for (const a of agentList) add(a.address, null, a);
  return spaceList.map((sp) => {
    const mine = all
      .filter((d) => d.space === sp.id)
      .sort((a, b) => (a.tab_index - b.tab_index) || (a.seq - b.seq));
    if (mine.length === 0) {
      mine.push({ address: "empty:" + sp.id, space: sp.id, tab: "", tabInfo: null, tab_index: 0, seq: 0, agent: null,
        status: null, since: null, pane_name: null, program: null, title: "", placeholder: true, label: no_terminal });
    }
    return { id: sp.id, name: sp.name, desks: mine };
  });
}

// deskName: the tab name when someone named the tab, else the pane name, else the program
// name. A tab nobody named shows its position, so that is never the desk name (R4).
function deskName(d, fallback) {
  if (d.placeholder) return d.label;
  if (d.tabInfo && d.tabInfo.named) return d.tabInfo.name;
  if (d.pane_name) return d.pane_name;
  if (d.program && d.program.name) return d.program.name;
  return fallback;
}

// columnsFor: the first band that holds the room count (spec scope 2).
function columnsFor(rules, rooms) {
  for (const g of rules.grid) {
    if (rooms <= g.max_rooms) return g.columns;
  }
  return rules.grid[rules.grid.length - 1].columns;
}

// pickVisible: a room shows at most max desks. Over that, the last slot is a "+n more" cell
// and the desks that need you take the other slots first, so one cannot hide (F2). The
// shown desks keep their order. With full set, every slot stays a desk and the "+n" chip sits outside them
// (a stage scene with units.chip).
function pickVisible(desks, max, full) {
  if (desks.length <= max) return { shown: desks, hidden: [] };
  const slots = full ? max : Math.max(1, max - 1);
  const keep = {};
  let n = 0;
  desks.forEach((d, i) => { if (d.status === "blocked" && n < slots) { keep[i] = true; n++; } });
  desks.forEach((d, i) => { if (!keep[i] && n < slots) { keep[i] = true; n++; } });
  return { shown: desks.filter((d, i) => keep[i]), hidden: desks.filter((d, i) => !keep[i]) };
}

function maxDesksFor(rules, columns) {
  const band = rules.room.max_desks.find((b) => b.columns === columns);
  return band ? band.n : rules.room.max_desks[rules.room.max_desks.length - 1].n;
}

// focusTerminal puts the keyboard in a terminal once Terminals shows: the terminal that
// holds the focus now (focused()), else the first terminal of the active tab (R10). Typing
// then goes to a terminal at once. While a mod block has the focus, focused().terminal is null.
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
// an agent with no since comes last). Null when nobody needs you (R9).
function longestWaiting(list) {
  let best = null;
  for (const a of list) {
    if (a.status !== "blocked") continue;
    if (!best || (a.since != null && (best.since == null || a.since < best.since))) best = a;
  }
  return best;
}

// pickSource: a fresh snapshot is the source. A missing, unreadable or stale one (older
// than stale_factor ticks, BurnMon's own IsStale rule) sends the mod to znd waits --json.
function pickSource(rules, snap, nowMs) {
  if (!snap || !Array.isArray(snap.wait_items)) return "waits";
  const written = Date.parse(snap.written_at);
  const tick = Number(snap.tick_seconds);
  if (!isFinite(written) || !(tick > 0)) return "waits";
  const age = (nowMs - written) / 1000;
  return age > rules.stale_factor * tick ? "waits" : "snapshot";
}

// elsewhereCount: the open sessions of BurnMon's agent count that run in no Herdr terminal. open is open_sessions
// of a fresh snapshot, pids the process ids of every Herdr terminal. A session without a process id (Codex, Copilot)
// may run in a Herdr terminal, so it is left out. Null when the file does not say.
function elsewhereCount(open, pids) {
  if (!Array.isArray(open)) return null;
  return open.filter((s) => s.pid != null && pids.indexOf(String(s.pid)) < 0).length;
}

// pickQuestion: the entry whose id is agentview:pid:<pid>, else the first entry of this
// project whose kind is a gate or a session wait, else null (spec scope 4).
function pickQuestion(rules, items, pid, project) {
  const list = Array.isArray(items) ? items : [];
  if (pid) {
    const hit = list.find((i) => i.id === rules.agentview_prefix + pid);
    if (hit) return hit;
  }
  return list.find((i) => i.project === project && rules.question_kinds.indexOf(i.kind) >= 0) || null;
}

function emptyStrip() {
  return { phase: "empty", text: "", title: "", id: "", addr: "", verdict: "", ok: true };
}

// ---- scenes (scene format, version 0: scenes/<name>/scene.json plus PNG sprites) ----
// The picked scene name is a shared value (the picker of a later turn sets it); the default
// is "station". A name that is not [a-z0-9-]{1,40}, a missing file or a broken file falls
// back to "station" and the count line says so. The loader never throws.
const SCENE_SLOT = "znd.scene";
// The settings page writes "<key> <time>" here after a save, so a change shows within seconds.
const SAVED_SLOT = "znd.settings.saved";
// The look of a scene that has part sets: "day" or "night" fixes it for a look, "auto" or empty leaves it to
// the settings key scene_light and the clock. A probe pane prop (light) writes it.
const LIGHT_SLOT = "znd.scene.light";
const SCENE_FALLBACK = "station";
// An empty scene slot reads the default of the settings key scene (NR.03, F9).
const SCENE_DEFAULT = "site-place";
const SCENE_NAME = /^[a-z0-9-]{1,40}$/;
const ZONES = ["wall", "corner_tl", "corner_tr", "corner_bl", "corner_br", "edge_left", "edge_right", "front"];
// The sprite names of rules.json and the keys of a scene's desk.sprites.
const SCENE_KEYS = { desk: "desk", desk_empty: "empty", agent_idle: "idle", agent_working_1: "working", agent_working_2: "working_2",
  agent_needs_you: "needs_you", agent_done: "done", bubble: "bubble_needs_you", monitor_glow: "glow" };
const FIGURE_KEYS = { idle: true, working: true, working_2: true, needs_you: true, done: true };

// normNoFar reads the nofar block of a scene file; null when the scene has no robot.
function normNoFar(n) {
  if (!n || !Array.isArray(n.frames) || n.frames.length < 2 || !(n.w > 0) || !(n.h > 0)) return null;
  return { frames: [String(n.frames[0]), String(n.frames[1])], w: Number(n.w), h: Number(n.h),
    say_every: Number(n.say_every) || 6, lines: (Array.isArray(n.lines) ? n.lines : []).map(String).filter((l) => l) };
}

// normPlaceScene reads the scene.json of a place scene (kind place). It names the place file; the
// other fields are the empty values the room code reads, so a place scene never breaks it.
function normPlaceScene(raw) {
  const file = /^[a-z0-9._-]{1,40}$/.test(String(raw.place || "place.json")) ? String(raw.place || "place.json") : "";
  if (!file) return null;
  return { kind: "place", name: String(raw.name || ""), title: String(raw.title || raw.name || ""), place: file, data: null,
    wall: "", wall_h: 0, wall_tile_w: 32, min: { w: 0, h: 0 }, floor_seam: 0, props: [], gags: [], nofar: null, sprites: {}, figures: [] };
}

// normScene reads a parsed scene.json. Unknown fields are ignored; null when the scene
// cannot be drawn (no schema 0, no desk sprites).
function normScene(raw) {
  if (!raw || typeof raw !== "object" || raw.schema !== 0) return null;
  // A place scene is drawn by the place engine from its place.json (kit of parts), not by rooms.
  if (raw.kind === "place") return normPlaceScene(raw);
  if (raw.kind === "stage") return normStageScene(raw);
  const desk = raw.desk || {};
  if (!desk.sprites || typeof desk.sprites.desk !== "string") return null;
  const room = raw.room || {};
  const props = (Array.isArray(raw.props) ? raw.props : [])
    .filter((p) => p && typeof p.sprite === "string" && ZONES.indexOf(p.zone) >= 0 && p.w > 0 && p.h > 0)
    .map((p) => ({ sprite: p.sprite, w: p.w, h: p.h, zone: p.zone, dx: Number(p.dx) || 0, dy: Number(p.dy) || 0,
      fx: p.fx >= 0 && p.fx <= 1 ? Number(p.fx) : -1,
      priority: Number(p.priority) || 99, hover: String(p.hover || "") }));
  return {
    name: String(raw.name || ""),
    title: String(raw.title || raw.name || ""),
    wall: typeof room.wall === "string" ? room.wall : "",
    wall_h: Number(room.wall_h) > 0 ? Number(room.wall_h) : 0,
    wall_tile_w: Number(room.wall_tile_w) > 0 ? Number(room.wall_tile_w) : 32,
    min: room.min || { w: 0, h: 0 },
    floor_seam: Number(room.floor_seam) > 0 ? Number(room.floor_seam) : 0,
    props: props,
    gags: normGags(raw.gags),
    nofar: normNoFar(raw.nofar),
    sprites: desk.sprites,
    figures: Array.isArray(raw.figures) ? raw.figures.filter((f) => f && typeof f === "object") : [],
  };
}

// spreadDx: the left edge of a wall prop. A prop with fx (0 to 1) stands at that share of the free
// width, so the wall props use the whole wall; a prop without fx keeps its fixed dx.
function spreadDx(p, roomW) {
  return p.fx >= 0 ? Math.round(p.fx * Math.max(0, roomW - p.w)) : p.dx;
}

// fitProps: the wall props that fit a room roomW px wide, kept in priority order (1 stays
// longest). A prop stays when it lies inside the wall and clear of one already kept. Props
// of the other zones follow the room rule of renderRoom (showPlant), so none sits in the desk area.
function fitProps(props, roomW) {
  const wall = props.filter((p) => p.zone === "wall").map((p) => Object.assign({}, p, { dx: spreadDx(p, roomW) }))
    .sort((a, b) => a.priority - b.priority);
  const kept = [];
  for (const p of wall) {
    if (p.dx < 0 || p.dx + p.w > roomW) continue;
    if (kept.some((k) => p.dx < k.dx + k.w && k.dx < p.dx + p.w)) continue;
    kept.push(p);
  }
  return kept;
}

// deskBottom: the lowest px of the desk rows of a room roomW px wide with that many desks,
// counted from the room's top (the wall strip, the padding, the rows of desks and their text).
// The corner props and No.Far both stay below it, so none covers a desk or a name.
function deskBottom(roomW, wallH, desks, r) {
  const cellW = r.desk.cell_w + 4, gap = r.desk.gap, pad = r.room.plant_w + 12;
  const perRow = Math.max(1, Math.floor((roomW - 8 - pad + gap) / (cellW + gap)));
  const rows = Math.max(1, Math.ceil(desks / perRow));
  return wallH + 8 + rows * (r.desk.cell_h + 3 * ROW_H + 4) + (rows - 1) * gap + 8;
}

// fitCorners: the corner and edge props that fit a room roomW by roomH px (the part below
// the bar), in priority order. A prop stays when it lies inside the room below the wall, clear
// of the desk area and clear of a prop already kept, so none covers a desk. The desk area is
// the width left of the right column of the plant rule, down to the bottom of the desk rows.
function fitCorners(props, roomW, roomH, wallH, desks, r) {
  const pad = r.room.plant_w + 12;
  const area = { x0: 0, y0: wallH, x1: roomW - pad, y1: deskBottom(roomW, wallH, desks, r) };
  const hit = (a, b) => a.x0 < b.x1 && b.x0 < a.x1 && a.y0 < b.y1 && b.y0 < a.y1;
  const kept = [];
  const rects = [];
  for (const p of props.filter((q) => q.zone !== "wall").slice().sort((a, b) => a.priority - b.priority)) {
    let rc;
    switch (p.zone) {
      case "corner_tr": case "edge_right": rc = { x0: roomW - p.dx - p.w, y0: p.dy, x1: roomW - p.dx, y1: p.dy + p.h }; break;
      case "corner_bl": case "front": rc = { x0: p.dx, y0: roomH - p.dy - p.h, x1: p.dx + p.w, y1: roomH - p.dy }; break;
      case "corner_br": rc = { x0: roomW - p.dx - p.w, y0: roomH - p.dy - p.h, x1: roomW - p.dx, y1: roomH - p.dy }; break;
      default: rc = { x0: p.dx, y0: p.dy, x1: p.dx + p.w, y1: p.dy + p.h };
    }
    if (rc.x0 < 0 || rc.x1 > roomW || rc.y0 < wallH || rc.y1 > roomH || hit(rc, area)) continue;
    if (rects.some((k) => hit(rc, k))) continue;
    kept.push(p);
    rects.push(rc);
  }
  return kept;
}

// figureIndex: a stable pick of a figure set from the terminal address, so an agent keeps its face.
function figureIndex(address, n) {
  let h = 0;
  const s = String(address || "");
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0;
  return n > 0 ? h % n : 0;
}

// ---- No.Far and the gags ----
// No.Far walks along the front of one room and enters the next when it reaches the edge. One
// data tick moves it step px. An unknown room width keeps it where it is.
// roomW is the end of the lane and x0 its start (nofarLane), 0 when the whole front is free.
function nofarAdvance(pos, rooms, roomW, w, step, x0) {
  const start = x0 > 0 ? x0 : 0;
  if (rooms < 1) return { room: 0, x: start };
  if (!(roomW > 0)) return pos;
  const x = Math.max(start, pos.x) + step;
  if (x + w > roomW) return { room: (pos.room + 1) % rooms, x: start };
  return { room: pos.room, x: x };
}

// nofarLane: the part of the front strip of a room that no bottom prop covers, [x0, x1]. The kept
// props of the bottom left stand at x0 and the corner at the bottom right ends x1, with 6 px of air.
function nofarLane(kept, roomW) {
  let x0 = 0, x1 = roomW;
  for (const p of kept) {
    if (p.zone === "corner_bl" || p.zone === "front") x0 = Math.max(x0, p.dx + p.w + 6);
    else if (p.zone === "corner_br") x1 = Math.min(x1, roomW - p.dx - p.w - 6);
  }
  return { x0: x0, x1: x1 };
}

// nofarSay: a line shows for `ticks` data ticks in every `every`, and the next window shows the
// next line of the pool.
function nofarSay(tick, every, ticks, pool) {
  if (!(every >= 1) || pool.length === 0 || tick % every >= ticks) return "";
  return pool[Math.floor(tick / every) % pool.length];
}

// deskGagKeys: the gag keys of one desk. A desk idle for an hour has both mugs, so a later
// key includes the earlier one. g is the gags block of rules.json, ageS the age in seconds.
function deskGagKeys(g, status, ageS) {
  const out = [];
  if (status === "idle") {
    if (ageS >= g.idle_10min) out.push("idle_10min");
    if (ageS >= g.idle_60min) out.push("idle_60min");
  } else if (status === "blocked") {
    if (ageS >= g.needs_you_5min) out.push("needs_you_5min");
    if (ageS >= g.needs_you_20min) out.push("needs_you_20min");
  }
  return out;
}

// stateGagKeys: the gag keys of the whole Station. list is [{status, ageS}], tpm the burn
// rate (tokens a minute), weekday 0 to 6 (5 is Friday) and hour 0 to 23 in local time.
function stateGagKeys(g, list, tpm, weekday, hour) {
  const out = [];
  if (list.length === 0) {
    out.push("no_agents");
  } else {
    if (list.every((a) => a.status === "idle")) out.push("all_idle");
    if (list.every((a) => a.status === "working")) out.push("all_working");
    if (list.some((a) => a.status === "done" && a.ageS <= g.done_just_now)) out.push("done_just_now");
  }
  if (tpm >= g.burn_high_tpm) out.push("burn_high");
  if (weekday === 5 && hour >= g.friday_from) out.push("friday_late");
  if (hour >= g.night_from || hour < g.night_to) out.push("night");
  return out;
}

// placeClockKeys: the keys of life by the clock (block L). list is [{status, ageS}], g the gags block
// of rules.json, d is {month 0 to 11, weekday 0 to 6 (1 is Monday), hour 0 to 23} in local time.
// december: the month. monday_am: Monday before g.monday_before. lunch: from g.lunch_from up to
// g.lunch_to. long_run: an agent has worked g.long_run_s seconds or more. all_done: no agent works and
// at least one is done.
function placeClockKeys(g, list, d) {
  const out = [];
  if (d.month === 11) out.push("december");
  if (d.weekday === 1 && d.hour < g.monday_before) out.push("monday_am");
  if (d.hour >= g.lunch_from && d.hour < g.lunch_to) out.push("lunch");
  if (list.some((a) => a.status === "working" && a.ageS >= g.long_run_s)) out.push("long_run");
  if (list.length > 0 && !list.some((a) => a.status === "working") && list.some((a) => a.status === "done")) out.push("all_done");
  return out;
}

// gagPos: where a gag picture of height h sits when it is attached to a prop. dx moves right
// and dy moves down from the prop's top left corner; the answer uses the same edges as the
// prop (placeProp), so the gag follows its prop in every zone.
function gagPos(p, dx, dy, h) {
  const right = p.zone === "corner_tr" || p.zone === "edge_right" || p.zone === "corner_br";
  const bottom = p.zone === "corner_bl" || p.zone === "front" || p.zone === "corner_br";
  return {
    x: right ? "right" : "left", xv: right ? p.dx - dx : p.dx + dx,
    y: bottom ? "bottom" : "top", yv: bottom ? p.dy + p.h - dy - h : p.dy + dy,
  };
}

const GAG_KEYS = ["idle_10min", "idle_60min", "needs_you_5min", "needs_you_20min", "all_idle", "all_working",
  "done_just_now", "burn_high", "no_agents", "friday_late", "night"];

// normGags reads the gags[] of a scene file. A gag with an unknown key or nothing to show is
// dropped; a gag shows one of a picture, a line of No.Far or a motion of a prop.
function normGags(raw) {
  return (Array.isArray(raw) ? raw : [])
    .filter((g) => g && GAG_KEYS.indexOf(g.when) >= 0 && g.show && typeof g.show === "object")
    .map((g) => ({ when: g.when, hover: String(g.hover || ""), sprite: String(g.show.sprite || ""), line: String(g.show.line || ""),
      motion: String(g.show.motion || ""), text: String(g.show.text || ""), swap: String(g.show.swap || ""), at: String(g.show.at || ""),
      w: Number(g.show.w) || 0, h: Number(g.show.h) || 0, dx: Number(g.show.dx) || 0, dy: Number(g.show.dy) || 0 }))
    .filter((g) => g.sprite || g.line || g.motion);
}

// sceneZoomStep: the scene zoom after one wheel step (a positive deltaY zooms in), kept between lo and hi.
function sceneZoomStep(zoom, deltaY, lo, hi) {
  const step = 0.25;
  const next = deltaY > 0 ? zoom + step : deltaY < 0 ? zoom - step : zoom;
  return Math.min(hi, Math.max(lo, next));
}

// scenePan: the scene offset after a drag of delta. rect is the scene body in window pixels and point the pointer;
// a pointer outside the body changes nothing, so a drag never moves the scene from the banner or the rail. The offset
// stays within half the body on each axis, so the scene can never be dragged out of sight.
function scenePan(off, delta, rect, point) {
  const inside = point.x >= rect.x && point.x <= rect.x + rect.w && point.y >= rect.y && point.y <= rect.y + rect.h;
  if (!inside) return [off[0], off[1]];
  const lim = [rect.w / 2, rect.h / 2];
  return [0, 1].map((i) => Math.min(lim[i], Math.max(-lim[i], off[i] + delta[i])));
}

// sceneMoves: only a place or a stage scene has a picture to zoom and pan; the grid floor has none.
function sceneMoves(scene) {
  return !!scene && (scene.kind === "place" || scene.kind === "stage");
}

// worldIsEmpty: no space is open (no room) and no demo cast draws, so the world shows its empty sentence.
function worldIsEmpty(roomCount, demo) {
  return roomCount === 0 && !demo;
}

// themeCards: the gallery model. skins are the Herdr themes, shown in the order of first (the ZND skins), each with
// its label from labels and the word "in use" or "ready"; scenes are the scene names, each with its preview picture.
function themeCards(skins, currentSkin, sceneNames, currentScene, first, labels) {
  const rank = {};
  (first || []).forEach((n, i) => { rank[n] = i + 1; });
  // Look 2026-12-13 (Wilco): the ZND skins first, in the order of `first`, then every other Herdr theme by name
  // (graphite, ink, moss, paper, theme files). A Herdr theme whose name is also a ZND label reads "<name> (Herdr)".
  const zndLabels = (first || []).map((n) => String((labels || {})[n] || n));
  const list = skins.filter((t) => rank[t.name]).sort((a, b) => rank[a.name] - rank[b.name])
    .concat(skins.filter((t) => !rank[t.name]).sort((a, b) => String(a.name).localeCompare(String(b.name))));
  const labelOf = (t) => rank[t.name] ? String((labels || {})[t.name] || t.name) : (zndLabels.indexOf(String(t.name)) >= 0 ? t.name + " (Herdr)" : String(t.name));
  return {
    skins: list.map((t) => ({ name: t.name, label: labelOf(t), word: t.name === currentSkin ? "in use" : "ready", light: !!t.light, colors: t.colors || {} })),
    scenes: sceneNames.map((n) => ({ name: n, word: n === currentScene ? "in use" : "ready", image: "scenes/" + n + "/preview.png" })),
  };
}

// Kept, not drawn: since run B42 the Theme gallery (renderThemes) and the dock samples (renderSkinPanel) replace the
// old picker. pickerCards, skinCards, renderSkins and the PICK_ and SKIN_ size constants stay because the tests of the
// earlier picker and skin runs still pin them; a run that retires those tests removes them with this comment.
// pickerCards: one card per scene folder of scenes/index.json, the current one marked.
function pickerCards(names, current) {
  return names.map((n) => ({ name: n, current: n === current }));
}

// skinCards: one card per Herdr theme. The ZND skins come first, in the order of `first`, then
// the other themes by name. A card holds the theme's own colours named by `keys` (surface,
// text, accent, the four states) and marks the current skin.
function skinCards(list, current, first, keys) {
  const rank = {};
  (first || []).forEach((n, i) => { rank[n] = i + 1; });
  return list.slice().sort((a, b) => {
    const ra = rank[a.name] || 0;
    const rb = rank[b.name] || 0;
    if (ra && rb) return ra - rb;
    if (ra) return -1;
    if (rb) return 1;
    return a.name < b.name ? -1 : a.name > b.name ? 1 : 0;
  }).map((t) => ({ name: t.name, current: t.name === current, light: !!t.light,
    swatch: keys.map((k) => String((t.colors && t.colors[k]) || "")) }));
}

// ---- the place engine (scene kind "place") ----
// A place scene is one picture seen from above: the ground inside an edge with a gate, a room per
// Herdr space, a desk per terminal, a worker per agent, landmarks placed by rule. All of it is drawn
// at one whole scale (placePickLayout) on a tile grid. Positions here are 1x pixels; the renderer
// multiplies by the scale. This code knows only neutral words (room, desk, worker, landmark, edge,
// gate, mover): every part, size, anchor, key of life and word of a place comes from place.json.
const DEMO_SLOT = "znd.scene.demo";
const DEMO_TTL_MS = 30 * 60000;
let demoStamp = 0;

// placeRoomFor: the smallest room of the place with a slot for each desk. More desks than any room
// holds takes the largest room.
function placeRoomFor(P, desks) {
  let best = -1;
  P.rooms.forEach((r, i) => { if (r.desks >= desks && (best < 0 || r.desks < P.rooms[best].desks)) best = i; });
  if (best >= 0) return best;
  best = 0;
  P.rooms.forEach((r, i) => { if (r.desks > P.rooms[best].desks) best = i; });
  return best;
}

// placeMaxDesks: the desks of the largest room; over that the last slot is "plus n more".
function placeMaxDesks(P) {
  return Math.max.apply(null, P.rooms.map((r) => r.desks));
}

// placeRef: a tile number from an anchor ref such as "left+1", "right-8", "bottom-4", "centre+8" or
// "gate-6". size is the plan width (for x) or height (for y) in tiles, inset the edge inset. left and
// top are the inset, right and bottom the size less the inset, centre and gate half of the size.
function placeRef(ref, size, inset) {
  const m = String(ref).match(/^(left|right|top|bottom|centre|gate)?([+-][0-9]+)?$/);
  if (!m) return 0;
  let base = 0;
  if (m[1] === "left" || m[1] === "top") base = inset;
  else if (m[1] === "right" || m[1] === "bottom") base = size - inset;
  else if (m[1] === "centre" || m[1] === "gate") base = Math.floor(size / 2);
  return base + (m[2] ? Number(m[2]) : 0);
}

function placeRows(rooms, rows) {
  const per = Math.ceil(rooms.length / rows);
  const out = [];
  for (let i = 0; i < rooms.length; i += per) {
    const idx = [];
    for (let k = i; k < Math.min(rooms.length, i + per); k++) idx.push(k);
    out.push(idx);
  }
  return out;
}

function placeRowWidth(rooms, idx, gap) {
  let w = 0;
  for (const i of idx) w += rooms[i].w;
  return w + gap * (idx.length - 1);
}

// placePickLayout: from scale 6 down to 1, from one row of rooms to one row each, the first plan that
// fits the zone wins (fewer rows win a tie). L is the layout block of place.json plus h (the tallest
// room), inset and tile. A one row plan is h + one_row_extra tiles high, a plan of R rows
// (h + 1) R + rows_extra; the inset adds 2 * inset to both sides. It reads room widths only, never a
// state, so the place does not jump when a state changes (rule 6).
function placePickLayout(rooms, zoneW, zoneH, cap, L) {
  const n = rooms.length;
  const edge2 = 2 * L.inset;
  const topExtra = L.top_extra || 0;
  if (n === 0) return { scale: 1, rows: [[]], pw: L.margin + edge2, ph: L.h + L.one_row_extra + edge2 + topExtra };
  let last = null;
  for (let s = Math.min(6, cap || 6); s >= 1; s--) {
    for (let r = 1; r <= n; r++) {
      const rows = placeRows(rooms, r);
      let maxW = 0;
      for (const idx of rows) maxW = Math.max(maxW, placeRowWidth(rooms, idx, L.room_gap));
      const pw = maxW + L.margin + edge2;
      const ph = (rows.length > 1 ? (L.h + 1) * rows.length + L.rows_extra : L.h + L.one_row_extra) + edge2 + topExtra;
      last = { scale: 1, rows: rows, pw: pw, ph: ph };
      if (pw * L.tile * s <= zoneW && ph * L.tile * s <= zoneH) return { scale: s, rows: rows, pw: pw, ph: ph };
    }
  }
  return last;
}

// placeDeskPose: what the worker at a desk does. W is the workers block of place.json: the state of
// the agent (its poses, where it stands, its mark) and the idle steps (a later step overrides the
// mark of an earlier one). A terminal with no agent has state null.
function placeDeskPose(W, agent, status, ageS) {
  if (!agent) return { state: null, mark: "" };
  const st = W.state[status] || W.state.idle;
  let mark = st.mark || "";
  for (const step of st.steps || []) if (ageS >= step.after_s) mark = step.mark;
  return { state: st, mark: mark };
}

// placeLife: what the place shows of the agents. any: one works; all: at least one agent and all work;
// idle: every agent idles; working: how many work. Desks without an agent count for nothing. cabs is
// one entry per room from placeRooms.
function placeLife(cabs) {
  let n = 0;
  let working = 0;
  let idle = 0;
  const see = (agent, status) => {
    if (!agent) return;
    n++;
    if (status === "working") working++;
    if (status === "idle") idle++;
  };
  for (const c of cabs) {
    for (const d of c.desks) see(d.agent, d.status);
    for (const d of c.hidden) see(d.agent, d.status);
  }
  return { any: working > 0, all: n > 0 && working === n, idle: n > 0 && idle === n, working: working };
}

// placeKeys: the keys of the clock and the burn rate (night, burn_high, friday_late, no_agents) from
// the data tick, and from the agents of the rooms (any_working, all_working, all_idle). The real keys
// all_idle and all_working are replaced by the ones of the rooms, so the demo cast drives them too.
function placeKeys(base, life) {
  const out = base.filter((k) => k !== "all_idle" && k !== "all_working" && k !== "any_working");
  if (life.any) out.push("any_working");
  if (life.all) out.push("all_working");
  if (life.idle) out.push("all_idle");
  return out;
}

// placeCountPart: the part of a growing stack, one part per count up to max (working_count).
function placeCountPart(stem, max, n) {
  return stem + Math.min(Math.max(0, n), max);
}

// placeLandmarkLife: the part a landmark shows now and what moves. stem is the part (or the variant
// stem) frames are added to. A life entry has a key and one of frames (suffixes stepped on the data
// tick, still when the key is off), swap (another part while the key is on), loop (a second part
// that fades by a native loop while the key is on), overlay (a part drawn over the landmark at dx, dy
// from the landmark picture's top left corner while the key is on; its texts are drawn too) or count
// (the part grows with working_count), and may have hover (the gag key of the hover text while it is on).
function placeLandmarkLife(lm, stem, keys, working, tick) {
  let part = lm.variants ? stem + "_0" : lm.part;
  let tip = "";
  const loops = [];
  const overlays = [];
  for (const e of lm.life || []) {
    // working_count is a number, not a flag: a count entry is always on
    // a count entry with no key is always on as well (the growing stack names no key)
    const on = e.key === "working_count" || (e.count && !e.key) || keys.indexOf(e.key) >= 0;
    if (e.frames) part = stem + (on ? e.frames[tick % e.frames.length] : e.still || e.frames[0]);
    if (e.swap && on) part = e.swap;
    if (e.count) part = placeCountPart(e.count.stem, e.count.max, working);
    if (e.loop && on) loops.push(e.loop);
    if (e.overlay && on) overlays.push(e.overlay);
    if (e.hover && on) tip = e.hover;
  }
  return { part: part, tip: tip, loops: loops, overlays: overlays };
}

// placeWalkIndex: the stop No.Far is at after `tick` data ticks, a ping-pong over n stops.
function placeWalkIndex(tick, n) {
  if (n < 2) return 0;
  const period = 2 * (n - 1);
  const k = ((tick % period) + period) % period;
  return k < n ? k : period - k;
}

// placeNofarNodes: the stops of No.Far on the main path row, as tile columns, sorted, once each:
// the doors and the foot of the gate, or every second tile from x0 to x1 when it sweeps.
function placeNofarNodes(doors, gx, x0, x1, sweep) {
  const set = {};
  if (sweep) {
    for (let x = x0; x <= x1; x += 2) set[x] = true;
  } else {
    for (const d of doors) set[d] = true;
    set[gx] = true;
  }
  return Object.keys(set).map(Number).sort((a, b) => a - b);
}

// placeMoverIndex: the mover stays on one spot for `stay` data ticks, then goes to another: the spot is
// a sum of hashed steps, each 1 to n-1 spots.
function placeMoverIndex(tick, n, stay) {
  if (n < 2) return 0;
  const bucket = Math.floor(Math.max(0, tick) / stay);
  let i = 0;
  for (let b = 1; b <= bucket; b++) i = (i + 1 + ((Math.imul(b, 2654435761) >>> 0) % (n - 1))) % n;
  return i;
}

// placeTextPx: the font size of a text box of w by h 1x px at scale s, small enough that the
// words fit the width (the host cannot measure text), never under 8. With drop (the small world) a text under
// STAGE_MIN_PX is not drawn: 0.
function placeTextPx(txt, w, h, s, drop) {
  const byH = h * s * 0.92;
  const byW = (w * s) / Math.max(1, String(txt).length * 0.56);
  const raw = Math.floor(Math.min(byH, byW));
  if (drop && raw < STAGE_MIN_PX) return 0;
  return Math.max(8, raw);
}

// placeBuild: the whole picture as a list of items in 1x pixels, in drawing order. An item is an img
// (a part of place.json), a text, a rect or a hit (the click area of a desk, a name board, the
// "plus n more" slot or the gate sign). cabs is one entry per room from placeRooms. ctx holds keys
// (the gag keys), hhmm, demo, the word file blocks and the image budget.
// The scale pick reads the room widths only, so the main landmark and the open ground it leaves never
// depend on a state (rule 6). From the largest scale that fits, the build goes one scale smaller until
// the main landmark has its place and the open ground (tiles inside the edge free of rooms and paths)
// is a third of the inside.
function placeBuild(P, pr, cabs, zoneW, zoneH, ctx) {
  let cap = 6;
  for (;;) {
    const r = placeBuildAt(P, pr, cabs, zoneW, zoneH, ctx, cap);
    if ((r.main && r.open >= 1 / 3) || r.scale <= 1) return r;
    cap = r.scale - 1;
  }
}

// placeCastSig: what the rooms show now, part of the key of a kept place picture.
function placeCastSig(cabs) {
  return JSON.stringify(cabs.map((c) => [c.id, c.room, c.boardText, c.hiddenNames, c.desks.map((d) => [d.address, d.status, d.plate, d.word])]));
}

function placeBuildAt(P, pr, cabs, zoneW, zoneH, ctx, cap) {
  const T = P.tile;
  const ins = P.edge.inset || 0;
  // E.top.rows: how many tiles high the top edge is (a wall of windows is more than one), default 1
  const E = P.edge;
  const topH = Math.max(1, Number(E.top.rows) || 1);
  const H = Math.max.apply(null, P.rooms.map((r) => r.h));
  const gap = P.layout.room_gap;
  const L = Object.assign({}, P.layout, { h: H, inset: ins, tile: T, top_extra: topH - 1 });
  const widths = cabs.map((c) => ({ w: P.rooms[c.room].w }));
  const lay = placePickLayout(widths, zoneW, zoneH, cap, L);
  const s = lay.scale;
  const wt = Math.max(lay.pw, Math.floor(zoneW / (T * s)));
  const ht = Math.max(lay.ph, Math.floor(zoneH / (T * s)));
  const nrows = lay.rows.length;
  const lo = ins;
  const hx = wt - 1 - ins;
  const hy = ht - 1 - ins;
  const items = [];
  // occ: one cell per tile, 1 is taken. A number grid, not text keys: the build must end well inside Herdr's render limit.
  const occ = new Uint8Array(wt * ht);
  const take = (x, y) => { if (x >= 0 && x < wt && y >= 0 && y < ht) occ[y * wt + x] = 1; };
  const block = (x, y, w, h) => { for (let i = x; i < x + w; i++) for (let j = y; j < y + h; j++) take(i, j); };
  const free = (x, y, w, h) => {
    for (let j = Math.max(0, y); j < Math.min(ht, y + h); j++) for (let i = Math.max(0, x); i < Math.min(wt, x + w); i++) if (occ[j * wt + i]) return false;
    return true;
  };
  const img = (part, x, y, cls, extra) => {
    const p = P.parts[part];
    if (p) items.push(Object.assign({ t: "img", part: part, x: x, y: y, w: p.w, h: p.h, cls: cls }, extra || {}));
  };
  const text = (x, y, w, h, txt, col, tok, bold, cls) => items.push({ t: "text", x: x, y: y, w: w, h: h, txt: txt, col: col, tok: tok, bold: bold, cls: cls });
  const demo = ctx.demo;
  // life: the agents of the rooms and the clock give the keys. Read after the layout, so none of it
  // moves a room (rule 6).
  const life = placeLife(cabs);
  const keys = placeKeys(ctx.keys, life);
  const night = keys.indexOf("night") >= 0;
  const tick = ctx.tick || 0;
  // outside: what lies beyond the edge, over the whole zone first. The ground comes over it, over the
  // whole zone when there is no inset, else in whole pieces inside the edge.
  if (P.outside) {
    const op = P.parts[night ? P.outside.night : P.outside.day];
    if (op) for (let y = 0; y < Math.ceil(zoneH / s); y += op.h) for (let x = 0; x < Math.ceil(zoneW / s); x += op.w) img(night ? P.outside.night : P.outside.day, x, y, "ground");
    for (const ex of P.outside.extra || []) {
      const ep = P.parts[ex.part];
      if (!ep) continue;
      const right = ex.corner === "tr" || ex.corner === "br";
      const bottom = ex.corner === "bl" || ex.corner === "br";
      img(ex.part, right ? Math.ceil(zoneW / s) - ep.w : 0, bottom ? Math.ceil(zoneH / s) - ep.h : 0, "ground");
    }
  }
  const gname = night ? P.ground.night : P.ground.day;
  const gp = P.parts[gname];
  if (ins === 0) {
    for (let y = 0; y < Math.ceil(zoneH / s); y += gp.h) for (let x = 0; x < Math.ceil(zoneW / s); x += gp.w) img(gname, x, y, "ground");
  } else {
    for (let y = lo * T; y + gp.h <= (ht - lo) * T; y += gp.h) for (let x = lo * T; x + gp.w <= (wt - lo) * T; x += gp.w) img(gname, x, y, "groundin");
  }
  // room boxes, rows centred in the plan
  const boxes = [];
  lay.rows.forEach((idx, r) => {
    let x = Math.floor((wt - placeRowWidth(widths, idx, gap)) / 2);
    const y = nrows === 1 ? ht - ins - (H + P.layout.one_row_extra) : 1 + ins + (topH - 1) + (H + 1) * r;
    for (const i of idx) {
      const rw = widths[i].w;
      boxes.push({ i: i, x: x, y: y, w: rw, h: H, row: r, door: x + Math.floor(rw / 2) - 1 });
      x += rw + gap;
    }
  });
  for (let tx = lo; tx <= hx; tx++) { block(tx, hy, 1, 1); for (let k = 0; k < topH; k++) block(tx, lo + k, 1, 1); }
  for (let ty = lo; ty <= hy; ty++) { block(lo, ty, 1, 1); block(hx, ty, 1, 1); }
  for (const b of boxes) block(b.x - 1, b.y - 1, b.w + 2, b.h + 1);
  // paths: along the door of each row, between rooms, and down to the gate
  const gx = Math.floor(wt / 2);
  const ph = {};
  const pv = {};
  const addP = (set, x, y) => { const k = x + "," + y; if (!ph[k] && !pv[k]) { set[k] = [x, y]; take(x, y); } };
  const hspan = (y, x0, x1) => { for (let x = x0; x <= x1; x++) addP(ph, x, y); };
  const vspan = (x, y0, y1) => { for (let y = y0; y <= y1; y++) addP(pv, x, y); };
  lay.rows.forEach((idx, r) => {
    const rb = boxes.filter((b) => b.row === r);
    const y = rb[0].y + H;
    let x0 = rb[0].door;
    let x1 = rb[rb.length - 1].door + 1;
    if (r === nrows - 1) { x0 = Math.min(x0, gx); x1 = Math.max(x1, gx + 1); }
    hspan(y, x0, x1);
    if (nrows === 1) hspan(y + 1, x0, x1);
    for (let k = 0; k < rb.length - 1; k++) { vspan(rb[k].x + rb[k].w, rb[k].y + 1, y - 1); vspan(rb[k].x + rb[k].w + 1, rb[k].y + 1, y - 1); }
    if (r === nrows - 1) { vspan(gx, y + (nrows === 1 ? 2 : 1), hy - 1); vspan(gx + 1, y + (nrows === 1 ? 2 : 1), hy - 1); }
  });
  for (const b of boxes) { vspan(b.door, b.y + b.h, b.y + b.h); vspan(b.door + 1, b.y + b.h, b.y + b.h); }
  // run: a line of n tiles as strips of eight, then single tiles
  const run = (p8, p1, tx, ty, n, horiz) => {
    while (n >= 8) { img(p8, tx * T, ty * T, "core"); if (horiz) tx += 8; else ty += 8; n -= 8; }
    while (n > 0) { img(p1, tx * T, ty * T, "core"); if (horiz) tx++; else ty++; n--; }
  };
  const runs = (set, horiz) => {
    const lines = {};
    for (const k of Object.keys(set)) { const [x, y] = set[k]; const key = horiz ? y : x; (lines[key] = lines[key] || []).push(horiz ? x : y); }
    const pp = horiz ? P.paths.h : P.paths.v;
    for (const key of Object.keys(lines)) {
      const v = lines[key].sort((a, b) => a - b);
      let i = 0;
      while (i < v.length) {
        let j = i;
        while (j + 1 < v.length && v[j + 1] === v[j] + 1) j++;
        if (horiz) run(pp.eight, pp.one, v[i], Number(key), j - i + 1, true);
        else run(pp.eight, pp.one, Number(key), v[i], j - i + 1, false);
        i = j + 1;
      }
    }
  };
  runs(ph, true);
  runs(pv, false);
  // the edge ring, with the gate gap at the bottom (shut when no agent exists)
  const G = E.gate;
  const shut = keys.indexOf("no_agents") >= 0 && !demo;
  const strip = (e) => (night && e.night_one ? [e.night_eight, e.night_one] : [e.eight, e.one]);
  const gapFrom = gx + G.from;
  const gapTo = gapFrom + G.w - 1;
  run(strip(E.top)[0], strip(E.top)[1], lo, lo, wt - 2 * ins, true);
  if (shut) run(strip(E.bottom)[0], strip(E.bottom)[1], lo, hy, wt - 2 * ins, true);
  else { run(strip(E.bottom)[0], strip(E.bottom)[1], lo, hy, gapFrom - lo, true); run(strip(E.bottom)[0], strip(E.bottom)[1], gapTo + 1, hy, hx - gapTo, true); }
  run(strip(E.side)[0], strip(E.side)[1], lo, lo + topH, hy - lo - topH, false);
  run(strip(E.side)[0], strip(E.side)[1], hx, lo + topH, hy - lo - topH, false);
  if (E.corner) { img(E.corner.tl, lo * T, lo * T, "core"); img(E.corner.tr, hx * T, lo * T, "core"); img(E.corner.bl, lo * T, hy * T, "core"); img(E.corner.br, hx * T, hy * T, "core"); }
  img(shut ? G.shut : G.open, gapFrom * T, (hy - 1) * T, "core");
  // the open ground: the share of the inside still free of the edge, rooms and paths (read by placeBuild)
  const open = 1 - occ.reduce((n, v) => n + v, 0) / ((wt - 2 * ins) * (ht - 2 * ins));
  // nothing is placed on or past the edge ring
  const inside = (x, y) => x > lo && x < hx && y >= lo + topH && y < hy;
  // landmarks, placed by rule in the first free rectangle near their anchor
  // (one pass, the nearest free spot, the top left one on a tie: Herdr stops a render that takes too long, and a
  // sorted list of every tile per landmark took a large zone over that limit)
  const scan = (ax, ay, w, h) => {
    let best = null;
    let bd = Infinity;
    for (let j = lo + topH; j <= hy - h; j++) {
      const dy = Math.abs(j - ay);
      if (dy >= bd) continue;
      for (let i = lo + 1; i <= hx - w; i++) {
        const d = Math.abs(i - ax) + dy;
        if (d < bd && free(i, j, w, h)) { bd = d; best = [i, j]; }
      }
    }
    return best;
  };
  const which = nrows === 1 ? "row" : "rows";
  const placed = {};
  let mainOk = true;
  for (const lm of P.landmarks.slice().sort((a, b) => a.order - b.order)) {
    if (lm.main) mainOk = false;
    if (lm.when && keys.indexOf(lm.when) < 0) continue;
    const v = lm.variants && lm.variants[which];
    const tiles = v ? v.tiles : lm.tiles;
    const an = lm.anchor[which];
    const pos = scan(placeRef(an[0], wt, ins), placeRef(an[1], ht, ins), tiles[0], tiles[1]);
    if (!pos) continue;
    block(pos[0], pos[1], tiles[0], tiles[1]);
    placed[lm.name] = { x: pos[0], y: pos[1], w: tiles[0], h: tiles[1] };
    if (lm.main) mainOk = true;
    const lf = placeLandmarkLife(lm, v ? v.stem : lm.part, keys, life.working, tick);
    const p = P.parts[lf.part];
    if (!p) continue;
    const oy = pos[1] * T + Math.max(0, tiles[1] * T - p.h);
    const cls = lm.cls || "landmark";
    const tipped = lf.tip ? P.gags[lf.tip] : lm.hover ? P.gags[lm.hover] : "";
    img(lf.part, pos[0] * T, oy, cls, tipped ? { id: "place-lm-" + lm.name, tip: tipped } : null);
    for (const lp of lf.loops) img(lp.part, pos[0] * T, oy, "life", { loop: { from: 0, to: 1, period: lp.period } });
    for (const ov of lf.overlays) {
      const op = P.parts[ov.part];
      if (!op) continue;
      img(ov.part, pos[0] * T + ov.dx, oy + ov.dy, "life");
      for (const t of op.texts || []) text(pos[0] * T + ov.dx + t[0], oy + ov.dy + t[1] + t[3] / 2 - pr.text_px.small / 2, t[2], pr.text_px.small, t[4], t[5], "", false, "life");
    }
    let texts = p.texts || [];
    let gate = null;
    if (lm.role === "gate_sign") {
      gate = { x: pos[0] * T, y: oy, w: p.w, h: p.h };
      // the sign keeps the inks of the part's own two lines
      if (demo) texts = [[4, 6, 56, 8, ctx.backLabel, texts[0][5]]];
      else if (shut) {
        const g = String(P.gags[G.sign]).replace("HH:MM", ctx.hhmm).split(" (");
        texts = [[4, 6, 56, 8, g[0], texts[0][5]], [4, 14, 56, 8, g.length > 1 ? "(" + g[1] : "", texts[1][5]]];
      }
    }
    for (const t of texts) text(pos[0] * T + t[0], oy + t[1] + t[3] / 2 - pr.text_px.small / 2, t[2], pr.text_px.small, t[4], t[5], "", false, cls);
    if (gate && demo) items.push({ t: "hit", act: "gate", id: "place-gate", x: gate.x, y: gate.y, w: gate.w, h: gate.h, tip: ctx.backLabel, cls: "core" });
  }
  // props gather round the landmarks of a cluster, never on a path or a landmark
  const PR = P.props;
  for (const cl of Object.keys(PR.clusters)) {
    const list = [];
    const kindsOf = PR.kinds[cl];
    for (const name of PR.clusters[cl]) {
      const pl = placed[name];
      if (!pl) continue;
      const cands = [];
      for (let j = pl.y - 3; j < pl.y + pl.h + 3; j++) {
        for (let i = pl.x - 3; i < pl.x + pl.w + 3; i++) {
          if (!inside(i, j) || !free(i, j, 1, 1)) continue;
          cands.push([Math.max(Math.abs(i - (pl.x + pl.w / 2)), Math.abs(j - (pl.y + pl.h / 2))), j, i]);
        }
      }
      cands.sort((a, b) => a[0] - b[0] || a[1] - b[1] || a[2] - b[2]);
      let put = 0;
      for (const k of cands) {
        // props stand against their landmark (no lone prop out in the open)
        if (put >= PR.per_landmark || k[0] > Math.max(pl.w, pl.h) / 2 + 1 || !free(k[2] - 1, k[1], 3, 1)) continue;
        block(k[2], k[1], 1, 1);
        img(PR.part.replace("{kind}", kindsOf[(list.length + put) % kindsOf.length]), k[2] * T, k[1] * T, "prop");
        list.push(1);
        put++;
      }
    }
  }
  // lamps at the corners of the block of rooms; they glow at night
  const LP = P.lamps;
  const cx0 = Math.min.apply(null, boxes.map((b) => b.x));
  const cx1 = Math.max.apply(null, boxes.map((b) => b.x + b.w));
  const cy0 = Math.min.apply(null, boxes.map((b) => b.y));
  const mainRow = cy0 + H;
  [[cx0 - 2, cy0 - 1], [cx1 + 1, cy0 - 1], [cx0 - 2, mainRow], [cx1 + 1, mainRow]].forEach((f, k) => {
    if (!free(f[0], f[1], LP.tiles[0], LP.tiles[1])) return;
    block(f[0], f[1], LP.tiles[0], LP.tiles[1]);
    if (night) img(LP.pool.part, f[0] * T + LP.pool.dx, f[1] * T + LP.pool.dy, "life");
    img(night ? LP.night : LP.day, f[0] * T, f[1] * T, "life", night ? { id: "place-lamp-" + k, tip: P.gags[LP.hover] } : null);
  });
  // rooms, desks, workers
  const D = P.desk;
  const W = P.workers;
  const MK = P.marks;
  const marks = [];
  const freeChairs = [];
  for (const b of boxes) {
    const c = cabs[b.i];
    const rd = P.rooms[c.room];
    const ox = b.x * T;
    const oy = (b.y + H - rd.h) * T;
    const fy = (rd.h - 1) * T;
    if (night && rd.door_glow) img(rd.door_glow.part, ox + rd.door_x + rd.door_glow.dx, oy + rd.h * T + (rd.door_glow.dy || 0), "life");
    img(night ? rd.picture.night : rd.picture.day, ox, oy, "core");
    for (const f of rd.furniture || []) img(f.part, ox + f.x, oy + fy + f.y, "furniture");
    const bd = rd.board;
    text(ox + bd[0] + 3, oy + bd[1] + 3, bd[2] - 6, pr.text_px.board, c.boardText, P.ink.board, "", true, "core");
    if (demo) text(ox + bd[0] + 3, oy + bd[1] + 3 + pr.text_px.board, bd[2] - 6, pr.text_px.small, ctx.words.demo_line, P.ink.small, "", false, "core");
    items.push({ t: "hit", act: "board", id: "place-board-" + c.id, space: c.id, x: ox + bd[0], y: oy + bd[1], w: bd[2], h: bd[3], tip: (demo ? ctx.words.demo_hover : ctx.words.open_room) + " / " + c.boardText, cls: "core" });
    if (c.desks.length === 0) text(ox + rd.slots[0][0] + D.none.x, oy + rd.slots[0][1] + D.none.y, D.none.w, pr.text_px.small, ctx.words.no_terminal, "", "text_muted", false, "core");
    c.desks.forEach((d, k) => {
      const sx = ox + rd.slots[k][0];
      const sy = oy + rd.slots[k][1];
      const at = (nm) => [sx + D.at[nm][0], sy + D.at[nm][1]];
      const po = placeDeskPose(W, d.agent, d.status, d.ageS);
      if (po.state) {
        const ch = at("chair");
        img(D.parts.chair, ch[0], ch[1], "core");
        const wa = at(po.state.at);
        img(W.part.replace("{look}", String(d.look)).replace("{pose}", po.state.poses[k % po.state.poses.length]), wa[0], wa[1], "core");
      } else if (W.no_agent.chair !== false) {
        const ch = at("chair");
        img(D.parts.chair, ch[0], ch[1], "core");
      }
      const da = at("desk");
      img(D.parts.desk, da[0], da[1], "core");
      // long_run: an agent that has worked an hour or more has one small thing by its desk (workers.long_run:
      // after_s, part, at (a spot of desk.at), dx, dy, hover), and the desk's hover text says why
      const LR = W.long_run;
      const longRun = !!(LR && d.agent && d.status === "working" && d.ageS >= LR.after_s);
      if (longRun) img(LR.part, at(LR.at)[0] + LR.dx, at(LR.at)[1] + LR.dy, "core");
      const ma = at("monitor");
      // a state may name its own screen part (data key workers.state.<status>.screen), else the lit or the dark one
      img(po.state && po.state.screen ? po.state.screen : po.state && po.state.monitor ? D.parts.monitor_on[k % D.parts.monitor_on.length] : D.parts.monitor_off, ma[0], ma[1], "core");
      // a terminal with no agent: its object stands where the data says, in front of the desk edge
      if (!po.state) {
        const na = at(W.no_agent.at);
        img(W.no_agent.part, na[0], na[1], "core");
        freeChairs.push(na);
      }
      items.push({ t: "rect", x: sx + D.keyboard.x, y: sy + D.keyboard.y, w: D.keyboard.w, h: D.keyboard.h, col: P.ink.keyboard, tok: "", cls: "core" });
      if (po.mark && MK[po.mark]) marks.push([MK[po.mark].part, sx + MK[po.mark].at[0], sy + MK[po.mark].at[1]]);
      const pl = D.plate;
      items.push({ t: "rect", x: sx + pl.x, y: sy + pl.y, w: pl.w, h: pl.h, col: "", tok: "surface", cls: "core" });
      text(sx + pl.x + 1, sy + pl.y, pl.w - 2, pr.text_px.small, d.plate, "", "text_muted", false, "core");
      text(sx + pl.x + 1, sy + pl.y + pr.text_px.small, pl.w - 2, pr.text_px.small, d.word, "", d.tok, false, "core");
      items.push({ t: "hit", act: "desk", id: "place-desk-" + d.address, address: d.address, ref: d, x: sx + D.hit.x, y: sy + D.hit.y, w: D.hit.w, h: D.hit.h, tip: longRun ? d.tip + " / " + P.gags[LR.hover] : d.tip, cls: "core" });
    });
    if (c.hidden.length) {
      const k = rd.slots.length - 1;
      const sx = ox + rd.slots[k][0];
      const sy = oy + rd.slots[k][1];
      const more = String(ctx.words.plus_more).replace("{n}", c.hidden.length);
      text(sx + D.more.x, sy + D.more.y, D.more.w, pr.text_px.small, more, "", "text_muted", false, "core");
      items.push({ t: "hit", act: "more", id: "place-more-" + c.id, space: c.id, x: sx + D.more.hit.x, y: sy + D.more.hit.y, w: D.more.hit.w, h: D.more.hit.h, tip: c.hiddenNames, cls: "core" });
    }
  }
  // the mover changes spot on the data tick: an edge spot (every n tiles along an edge), a landmark
  // spot (beside a placed landmark, skipped when it was not placed) or a free_desk spot (the object of
  // a terminal with no agent)
  const MV = P.mover;
  if (MV) {
    const spots = [];
    for (const spot of MV.spots) {
      if (spot.edge) {
        const horiz = spot.edge === "top" || spot.edge === "bottom";
        const end = spot.to != null ? placeRef(spot.to, horiz ? wt : ht, ins) : (horiz ? hx : hy) - 1;
        for (let n = spot.from; n <= end; n += spot.every) {
          if (horiz) spots.push([n * T + spot.dx, (spot.edge === "top" ? lo : hy) * T + spot.dy]);
          else spots.push([(spot.edge === "left" ? lo : hx) * T + spot.dx, n * T + spot.dy]);
        }
      } else if (spot.landmark) {
        const pl = placed[spot.landmark];
        if (pl) spots.push([pl.x * T + spot.dx, pl.y * T + spot.dy]);
      } else if (spot.free_desk) {
        for (const fc of freeChairs) spots.push([fc[0] + (spot.dx || 0), fc[1] + (spot.dy || 0)]);
      }
    }
    if (spots.length) {
      const sp = spots[placeMoverIndex(tick, spots.length, MV.stay_ticks)];
      img(MV.frames[tick % MV.frames.length], sp[0], sp[1], "life", { id: "place-mover", tip: P.gags[MV.hover] });
    }
  }
  for (const m of marks) img(m[0], m[1], m[2], "mark");
  // No.Far rolls along the main path row (the row of the gate), one stop per data tick with a native
  // glide between the stops, and sweeps along it when the sweep key is on. It is never an agent: no
  // desk, no click, no focus. Its line is a gag line of an active key, a sweep line or a theme line.
  const NF = P.nofar;
  const mainBoxes = boxes.filter((b) => b.row === nrows - 1);
  if (mainBoxes.length) {
    const sweep = keys.indexOf(NF.sweep_key) >= 0;
    const doors = mainBoxes.map((b) => b.door);
    const nodes = placeNofarNodes(doors, gx, Math.min(doors[0], gx), Math.max(doors[doors.length - 1] + 1, gx + 1), sweep);
    const stop = nodes[placeWalkIndex(tick, nodes.length)];
    const frame = NF.frames[tick % NF.frames.length];
    const np = P.parts[frame];
    if (np) {
      const nx = (stop + 1) * T - Math.floor(np.w / 2);
      const ny = (mainBoxes[0].y + H + (nrows === 1 ? 2 : 1)) * T - np.h;
      img(frame, nx, ny, "life", { id: "place-nofar", glide: true, tip: ctx.words.nofar_hover });
      const keyLines = keys.filter((k) => NF.key_lines[k] && P.gags[NF.key_lines[k]]).map((k) => P.gags[NF.key_lines[k]]);
      const pool = sweep ? NF.sweep_lines : keyLines.length ? keyLines : ctx.nofar.fixed_lines.concat(P.lines);
      const say = nofarSay(tick, pr.nofar.say_every, ctx.nofar.say_ticks, pool);
      if (say) {
        const bw = Math.ceil((say.length * 6 + 12) / s);
        const bh = Math.ceil(16 / s);
        const bx = Math.max(T, Math.min(nx + Math.floor(np.w / 2) - Math.floor(bw / 2), wt * T - T - bw));
        items.push({ t: "say", id: "place-nofar-say", x: bx, y: ny - bh - 2, w: bw, h: bh, txt: say, glide: true, cls: "life" });
      }
    }
  }
  // the plan is centred in the zone; the ground is not shifted
  const padX = Math.floor((zoneW - wt * T * s) / (2 * s));
  const padY = Math.floor((zoneH - ht * T * s) / (2 * s));
  for (const it of items) if (it.cls !== "ground") { it.x += padX; it.y += padY; }
  // over the image budget the marks go first, then props, life, landmarks and furniture
  let count = items.filter((it) => it.t === "img").length;
  const dropped = [];
  for (const cls of ctx.drop) {
    if (count <= ctx.budget) break;
    for (let i = items.length - 1; i >= 0; i--) {
      if (items[i].cls !== cls) continue;
      if (items[i].t === "img") { count--; dropped.push(items[i].part); }
      items.splice(i, 1);
    }
  }
  return { scale: s, wt: wt, ht: ht, rows: nrows, items: items, images: count, dropped: dropped, main: mainOk, open: open };
}

// ---- stage scenes (scene kind stage) ----
// A stage scene is one drawing cut into parts (scenes/<name>/stage.json): fixed layers, a floor per unit,
// a figure and a bubble per agent, one signal, one meter and No.Far. The functions below are pure: they
// take the stage file and a cast and return a list of items in the design's pixels, in drawing order. A
// cast is { units: [{ id, name, desks: [{ address, status, agent, slot, variant, text, tip, space }] }],
// order, meter }, from the real spaces or from a demo cast of the stage file. No name of a scene and no
// name of a part is in this code: they come from the stage file.
const STAGE_MIN_PX = 9;
// The small world grows with the width of its block, in the shape of its scene, between DOCK_BLOCK_H (the height in
// the layout file) and DOCK_BLOCK_MAX, so the panels above keep their room.
const DOCK_BLOCK_H = 248;
const DOCK_BLOCK_MAX = 420;
// The dock world (run B48): it redraws at most twice a second (DOCK_TICK_MS), reads the data every
// DOCK_DATA_EVERY steps (3 s) and the setting every DOCK_MODE_EVERY steps (60 s), and stops while Herdr is hidden.
const DOCK_TICK_MS = 500;
const DOCK_DATA_EVERY = 6;
const DOCK_MODE_EVERY = 120;
const DOCK_MIN_H = 60;
const DOCK_HEAD_H = 22;
// The small world of a place scene is built at scale 1 into this zone (16:9) and drawn with one factor (run B49).
const DOCK_PLACE_W = 800;
const DOCK_PLACE_H = 450;
const STAGE_FROM_STATE = { needs_you: "blocked", working: "working", done: "done", idle: "idle" };

// stageValid: the keys a stage file must carry, else the scene falls back to station (rule 20).
function stageValid(st) {
  return !!st && st.schema === 0 && st.kind === "stage" && !!st.design && !!st.parts && Array.isArray(st.layers) && !!st.units
    && !!st.slots && !!st.figures && !!st.demo && !!st.demo.artboard;
}

// normStageScene reads the scene.json of a stage scene (kind stage). It names the stage file; the other
// fields are the empty values the room code reads.
function normStageScene(raw) {
  const file = /^[a-z0-9._-]{1,40}$/.test(String(raw.stage || "stage.json")) ? String(raw.stage || "stage.json") : "";
  if (!file) return null;
  return { kind: "stage", name: String(raw.name || ""), title: String(raw.title || raw.name || ""), stage: file, data: null,
    wall: "", wall_h: 0, wall_tile_w: 32, min: { w: 0, h: 0 }, floor_seam: 0, props: [], gags: [], nofar: null, sprites: {}, figures: [] };
}

// stagePartFile: the file of a part inside the scene folder. A stage with sets reads it from the folder of
// the light (an unknown light takes the day set); a stage with no sets keeps the path of the part.
function stagePartFile(S, p, light) {
  const sets = S && S.sets;
  if (!sets || typeof sets !== "object") return String(p.file);
  const dir = typeof sets[light] === "string" ? sets[light] : sets.day;
  return dir ? String(dir) + "/" + String(p.file) : String(p.file);
}

// stagePickLight: the set a stage draws now. The shared slot wins when it holds day or night (a look turn
// sets it), then the settings key scene_light, then auto takes night when the life key the scene names
// (light.by) is on. A stage with no sets has one look.
function stagePickLight(S, slot, setting, keys) {
  if (!S || !S.sets) return "day";
  if (slot === "day" || slot === "night") return slot;
  if (setting === "day" || setting === "night") return setting;
  return keys.indexOf((S.light && S.light.by) || "night") >= 0 ? "night" : "day";
}

// stageFilmHasCounts: true when the stage's own texts draw the counts for this light (a text with the source
// counts, for that light or for every light). The world bar then leaves them out, so they stand once (F8).
function stageFilmHasCounts(S, light) {
  return !!S && Array.isArray(S.texts) && S.texts.some((x) => x.source === "counts" && (!x.set || x.set === light));
}

// stageElId: the id of an image or mask box, from its part and place. Pure, so a rebuild after a switch of
// cast or light gives the same element the same id and the host can keep it.
function stageElId(it) {
  return "stage-el-" + it.part + "-" + Math.round(it.x * 10) + "-" + Math.round(it.y * 10);
}

// stageCut: a text up to cut characters stays; a longer one keeps its first cut - 1 and gets the mark.
function stageCut(text, cut, mark) {
  const t = String(text);
  return t.length <= cut ? t : t.slice(0, cut - 1) + (mark || "");
}

// stageSign: the sign that hangs from the beam above an agent's place, in design pixels. It is centred on
// the place (cx), its top is G.dy under top (the beam line of the floor), the style gives its height (the
// centre stays when the height differs) and its width follows the text, between min_w and max_w.
function stageSign(S, P, text, cx, top) {
  const G = S.sign;
  let t = stageCut(text, G.cut, G.mark);
  if (P.upper) t = t.toUpperCase();
  const w = Math.min(G.max_w, Math.max(P.min_w, Math.floor(t.length * P.per + P.pad)));
  return { txt: t, x: cx - w / 2, y: top + G.dy + (G.h - P.h) / 2, w: w, h: P.h };
}

// stageFit: one scale for the whole stage so its height fills the zone, centred; a zone narrower than the
// stage crops both sides equally (ox is then negative).
function stageFit(S, zoneW, zoneH) {
  const s = zoneH / S.design.h;
  return { s: s, ox: (zoneW - S.design.w * s) / 2 };
}

function stageHasAgent(u) {
  return u.desks.some((d) => !!d.agent);
}

// stageTextPx: the font size of a live text of design size px at scale s, never under STAGE_MIN_PX, small
// enough that the words fit the width w (the host cannot measure text).
// With drop (the dock world) a text that would be under STAGE_MIN_PX gives 0: it is not drawn.
function stageTextPx(txt, w, px, s, k, drop) {
  const raw = Math.floor(Math.min(px * s, (w * s) / Math.max(1, String(txt).length * (k || 0.56))));
  if (drop && raw < STAGE_MIN_PX) return 0;
  return Math.max(STAGE_MIN_PX, raw);
}

// stageUnits: where each unit lives. Units with an agent come first (order agents_first) or the cast keeps
// its order (as_listed). The first max units are floors, stacked from the origin up; the next ones take
// the hut spots in order. With more units than floors and spots, the last spot reads "+N more units" (N =
// units minus the floors and the spots before it). A used spot clears the layers it names.
function stageUnits(S, cast) {
  const U = S.units;
  const list = cast.order === "as_listed" ? cast.units.slice()
    : cast.units.filter(stageHasAgent).concat(cast.units.filter((u) => !stageHasAgent(u)));
  // mode plots (a drawn 3D ground): no floors and no huts, stageBuild places the units on their plots
  if (U.mode === "plots") return { floors: [], huts: [], clears: {}, count: list.length, plots: list };
  const spots = U.more.spots;
  const overflow = list.length > U.max + spots.length;
  const floors = [];
  const huts = [];
  const clears = {};
  list.forEach((u, i) => {
    if (i < U.max) {
      floors.push({ unit: u, i: i, base: U.origin.y - U.step * i, empty: !stageHasAgent(u) });
      return;
    }
    const k = i - U.max;
    if (k >= spots.length) return;
    const more = overflow && k === spots.length - 1 ? list.length - (U.max + spots.length - 1) : 0;
    huts.push({ k: k, unit: more ? null : u, more: more });
    for (const id of spots[k].clears || []) clears[id] = true;
  });
  return { floors: floors, huts: huts, clears: clears, count: list.length };
}

// stageFigure: the part of a figure by state; a working figure has one or two variants (a stable pick by
// the address, or the cast's own) and steps its frames on the data tick; a stand-in (the hut) replaces it.
function stageFigure(S, d, tick, stand) {
  const F = S.figures;
  if (F.masks_under) return stageFigureSet(S, d, tick);
  if (!d.agent) return { part: F.empty, mask: null };
  if (d.status === "blocked") return { part: F.needs_you, mask: F.needs_you_mask };
  if (d.status === "done") return { part: F.done, mask: F.done_mask };
  if (d.status === "working") {
    if (stand) return { part: stand, mask: null };
    const v = F.working[d.variant != null ? d.variant % F.working.length : figureIndex(d.address, F.working.length)];
    return { part: v[tick % v.length], mask: null };
  }
  return { part: F.idle, mask: null };
}

// stageFigureSet: the figure of a scene whose figures are lists of frames with masks under them. A state
// has one part or a list of variants (a working agent takes the cast's own variant, else a stable pick by
// its address), each with one or two frames that step on the data tick and an optional glow that follows
// the same frame. The hat and the flag or tick are masks tinted by the token of the state; a terminal with
// no agent is the empty figure and has no mask. Returns { part, masks, tint, glow, state }.
function stageFigureSet(S, d, tick) {
  const F = S.figures;
  let state = "empty";
  if (d.agent) state = d.status === "blocked" ? "needs_you" : d.status === "done" ? "done" : d.status === "working" ? "working" : "idle";
  let v = F[state];
  if (state === "working") v = F.working[d.variant != null ? d.variant % F.working.length : figureIndex(d.address, F.working.length)];
  const part = v.frames[tick % v.frames.length];
  const glow = v.glow ? { part: v.glow.frames[tick % v.glow.frames.length], dx: v.glow.dx, dy: v.glow.dy, w: v.glow.w, h: v.glow.h } : null;
  const masks = state === "empty" ? [] : [F.hat].concat(v.masks || []);
  return { part: part, masks: masks, tint: F.tint[state] || "", glow: glow, state: state };
}

// stageFloorPlaces: which places of a floor hold a figure and which agents sit beyond them (the chip),
// the same pick the build draws. place[j] is the 0-based place of shown[j].
function stageFloorPlaces(S, f) {
  const SU = S.units;
  const SL = S.slots;
  if (f.empty) return { vis: { shown: [], hidden: [] }, place: [] };
  const vis = pickVisible(f.unit.desks, SL.count, !!SU.chip);
  const bySlot = !(SU.chip && vis.hidden.length);
  return { vis: vis, place: vis.shown.map((d, j) => Math.min(d.slot && bySlot ? d.slot - 1 : j, SL.count - 1)) };
}

// stageHutDesk: the desk a hut shows for its unit: the first agent, else the first terminal with no agent,
// else a desk of no terminal at all (it draws the empty figure and its click shows the unit).
function stageHutDesk(unit) {
  const withAgent = unit.desks.filter((d) => d.agent);
  if (withAgent.length) return withAgent[0];
  if (unit.desks.length) return unit.desks[0];
  return { address: "hut:" + unit.id, space: unit.id, status: null, agent: null, text: "", tip: unit.name };
}

// stageBubbleText: the agent's own title when it says something (not empty, not the program's own name),
// cut to the bubble's length, else the state word and the age.
function stageBubbleText(S, title, word) {
  const t = String(title || "").trim();
  // a place has no signs and no bubbles: its small world reads the cast only to see a change, with the whole title
  const B = S.sign || S.bubble || {};
  if (t && (B.generic || []).indexOf(t.toLowerCase()) < 0) return S.sign ? stageCut(t, B.cut, B.mark) : t.slice(0, B.cut);
  return word;
}

// stageCounts: the agents of the whole cast by state, for the top bar and the signal.
function stageCounts(cast) {
  const c = { working: 0, needs: 0, idle: 0, done: 0, all: 0 };
  for (const u of cast.units) {
    for (const d of u.desks) {
      if (!d.agent) continue;
      c.all++;
      if (d.status === "working") c.working++;
      else if (d.status === "blocked") c.needs++;
      else if (d.status === "done") c.done++;
      else if (d.status === "idle") c.idle++;
    }
  }
  return c;
}

// stageOldestWait: the agent that has waited longest on you: the smallest since, a desk with no since after
// those that have one, the first listed on a tie. Null when nobody waits. Returns { unit, title }.
function stageOldestWait(cast) {
  let best = null;
  for (const u of cast.units) {
    for (const d of u.desks) {
      if (!d.agent || d.status !== "blocked") continue;
      if (!best || (d.since != null && (best.since == null || d.since < best.since))) best = { unit: u.name, title: d.ask || d.text || "", since: d.since };
    }
  }
  return best;
}

// stageCountSegments: the counts line of the top bar as segments of words, each with the token it takes
// ("" for the plain colour of the line). A word names its count ({working}, {needs}, {done}, {idle}); a
// done count of zero is left out; the wait count takes needs_tok only above zero (a red zero would
// signal a wait that is not there); join is the tail of the word before it, so no comma floats alone.
// The words come from T.words, or T.counts_words for the top bar of the world view.
function stageCountSegments(T, c) {
  const out = [];
  for (const w of T.words || T.counts_words) {
    const n = w.indexOf("{done}") >= 0 ? c.done : w.indexOf("{needs}") >= 0 ? c.needs : w.indexOf("{idle}") >= 0 ? c.idle : c.working;
    if (w.indexOf("{working}") < 0 && n === 0) continue;
    if (out.length) out[out.length - 1].txt += T.join || ", ";
    out.push({ txt: fill(w, { working: c.working, needs: c.needs, done: c.done, idle: c.idle }), tok: w.indexOf("{needs}") >= 0 && n > 0 ? T.needs_tok || "" : "" });
  }
  return out;
}

// stageOrder: the draw order of a stage with a front: every picture first (the robot apart), then the front,
// then No.Far (so the night ground does not hide him), then every live item, then every hit last, so no
// picture takes a click. The order inside each group is kept.
function stageOrder(items, front, robotId) {
  const pic = (it) => it.t === "img" || it.t === "mask";
  return items.filter((it) => pic(it) && it.id !== robotId).concat(front, items.filter((it) => it.id === robotId),
    items.filter((it) => !pic(it) && it.t !== "hit"), items.filter((it) => it.t === "hit"));
}

// stageCastSig: what the picture shows of the cast, so the build cache sees a state change.
function stageCastSig(cast) {
  return cast.units.map((u) => u.id + ":" + u.name + ":" + u.desks.map((d) => d.address + "." + d.status + "." + d.text).join(",")).join(";");
}

// stageSplit: one line of words as two, cut at the space nearest the middle; a line with no space stays one.
function stageSplit(text) {
  const t = String(text);
  let at = -1;
  for (let i = t.indexOf(" "); i >= 0; i = t.indexOf(" ", i + 1)) if (at < 0 || Math.abs(i - t.length / 2) < Math.abs(at - t.length / 2)) at = i;
  return at < 0 ? [t] : [t.slice(0, at), t.slice(at + 1)];
}

// worldState: which of the five states the World view is in (run B43, rule 20) and its sentence. loaded: the first read of
// the waits ended; reject: the words of a refused read; slow: the words of a slow read; spaces: how many rooms the floor
// holds. A refused read is an error with its what-to-do; a slow one is partial; no room is the empty sentence.
function worldState(rules, ctx) {
  const w = rules.words;
  if (!ctx.loaded) return { state: "loading", text: fill(w.loading, { source: "Foreman" }), todo: "" };
  if (ctx.reject) return { state: "error", text: w.world_error, todo: w.world_error_todo };
  if (ctx.slow) return { state: "partial", text: w.world_partial, todo: "" };
  if (!(ctx.spaces > 0)) return { state: "empty", text: w.world_empty, todo: "" };
  return { state: "full", text: "", todo: "" };
}

// themeState: the same for the Theme gallery. partsLoaded: the scene list was read; unreadable: scenes named in the
// index that could not be read; scenes: cards that were. Nothing readable is an error, some unreadable is partial.
function themeState(rules, ctx) {
  const w = rules.words;
  if (!ctx.partsLoaded) return { state: "loading", text: fill(w.loading, { source: "the scene files" }), todo: "" };
  if (ctx.unreadable > 0 && !(ctx.scenes > 0)) return { state: "error", text: w.theme_error, todo: w.theme_error_todo };
  if (ctx.unreadable > 0) return { state: "partial", text: w.theme_partial, todo: "" };
  if (!(ctx.scenes > 0)) return { state: "empty", text: w.theme_empty, todo: "" };
  return { state: "full", text: "", todo: "" };
}

// stageBuild: the whole picture as a list of items in the design's pixels, in drawing order: the wing
// strips, the layers, the floors and huts, then the live things (labels, figures, bubbles, signal, meter,
// No.Far, legend). An item is an img, a mask (tinted by a token), a text, a rect, a bubble, a say or a hit.
// ctx holds keys (the life keys), tick, say_every, nofar (the word file block) and words.
function stageBuild(S, cast, zoneW, zoneH, ctx) {
  const fit = stageFit(S, zoneW, zoneH);
  const s = fit.s;
  const left = fit.ox / s;
  const items = [];
  const img = (part, x, y, w, h, extra) => items.push(Object.assign({ t: "img", part: part, x: x, y: y, w: w, h: h }, extra || {}));
  const mask = (part, x, y, w, h, tint) => items.push({ t: "mask", part: part, x: x, y: y, w: w, h: h, tint: tint });
  // grow: a live text never gets a box smaller than the text at the smallest size (a small zone scales the
  // box down but not the type). The box grows to the right for a left text, to both sides for a centred
  // one, and in height; o.pad is the padding of a chip, in design pixels.
  const grow = (o) => {
    const mpx = Math.max(ctx.dock ? 0 : STAGE_MIN_PX, Math.floor(o.px * s));
    const need = (String(o.txt).length * mpx * (o.bold ? 0.7 : 0.56) + 2) / s + 2 * (o.pad || 0);
    const w = Math.max(o.w, need);
    const h = Math.max(o.h, (mpx * 1.4) / s);
    return Object.assign({}, o, { x: o.x - (o.left ? 0 : (w - o.w) / 2), y: o.y - (h - o.h) / 2, w: w, h: h });
  };
  // bubbleW: a bubble is as wide as its text needs, never wider than the design width, in design pixels
  const bubbleW = (text, sc) => {
    const mpx = Math.max(ctx.dock ? 0 : STAGE_MIN_PX, Math.floor(S.bubble.px * sc * s));
    return Math.min(S.bubble.w * sc, Math.max(40 * sc, (String(text).length * mpx * 0.56 + 14) / s));
  };
  const txt = (o) => items.push(grow(Object.assign({ t: "text" }, o)));
  const hit = (o) => items.push(Object.assign({ t: "hit" }, o));
  const U = stageUnits(S, cast);
  const SU = S.units;
  // the look in use: the paint of signs, plates and texts comes from S.style (scene data, N5); a scene with
  // sign mode hang puts a sign under the beam above each agent instead of a bubble over the figure
  const light = ctx.light || "day";
  const ST = (S.style && S.style[light]) || null;
  const hang = !!(S.sign && S.sign.mode === "hang" && ST);
  const F = S.figures;
  const glows = [];
  // the wing strips repeat to the left and to the right of the stage until the zone is full
  const wing = (S.fit && S.fit.wing) || [];
  if (wing.length) {
    const ww = wing[0].w;
    const nl = Math.max(0, Math.ceil(left / ww));
    const nr = Math.max(0, Math.ceil((zoneW / s - left - S.design.w) / ww));
    for (let k = 1; k <= nl; k++) for (const p of wing) img(p.part, p.x - k * ww, p.y, p.w, p.h);
    for (let k = 0; k < nr; k++) for (const p of wing) img(p.part, S.design.w + k * ww + p.x, p.y, p.w, p.h);
  }
  // the fixed layers; a layer with a when key and frames shows its first frame while the key is off
  for (const L of S.layers) {
    if (L.front || (L.id && U.clears[L.id]) || (L.set && L.set !== light)) continue;
    const on = !L.when || ctx.keys.indexOf(L.when) >= 0;
    if (!on && !L.frames) continue;
    const part = L.frames ? (on ? L.frames[ctx.tick % L.frames.length] : L.frames[0]) : L.part;
    img(part, L.x, L.y, L.w, L.h);
  }
  // the floors, their extras and the huts that are drawn here, before anything live
  for (const f of U.floors) {
    const M = f.empty ? SU.module_empty : (SU.module_by_index && SU.module_by_index[f.i]) || SU.module;
    img(M.part, SU.origin.x + M.dx, f.base + M.dy, M.w, M.h);
    // an extra (the site box, the brick pile) shows in its own set and only while its place is free
    for (const e of SU.extras || []) {
      if (e.unit !== f.i || (e.set && e.set !== light)) continue;
      if (e.free_slot && stageFloorPlaces(S, f).place.indexOf(e.free_slot - 1) >= 0) continue;
      img(e.part, SU.origin.x + e.dx, f.base + e.dy, e.w, e.h);
    }
  }
  // units.link: a joint on each seam between two stacked units, drawn only when both exist (floor i and the
  // floor under it, i - 1). The part is placed against the base of the upper floor.
  if (SU.link) for (const f of U.floors) if (f.i > 0) img(SU.link.part, SU.origin.x + SU.link.dx, f.base + SU.link.dy, SU.link.w, SU.link.h);
  // the roof beam sits on the highest built floor
  if (SU.roof) {
    let top = null;
    for (const f of U.floors) if (!f.empty && (top === null || f.i > top.i)) top = f;
    if (top) img(SU.roof.part, SU.origin.x + SU.roof.dx, top.base + SU.roof.dy, SU.roof.w, SU.roof.h);
  }
  // the front layers: pictures that stand on a floor (the brick pile), drawn after the floors
  for (const L of S.layers) if (L.front && !(L.set && L.set !== light)) img(L.part, L.x, L.y, L.w, L.h);
  const hutPart = S.parts[SU.more.part];
  const hutAt = {};
  for (const h of U.huts) hutAt[h.k] = h;
  SU.more.spots.forEach((sp, k) => {
    if (!hutAt[k] || sp.drawn) return;
    img(SU.more.part, sp.x, sp.y, sp.w, sp.h);
  });
  // one agent: its figure, a hit area over it, and its bubble with a pointer. The bubble is kept and drawn
  // after every figure ("bubbles on top"), so no figure of the floor above covers it. lb is the box of the
  // unit label on this floor: a bubble that meets it moves right of it and its pointer stays inside it.
  const bubbles = [];
  const figBoxes = [];
  const glowAt = items.length;
  // paint: a name plate, a chip or a label of the look in use: a filled box with its text, or the text alone
  // when the style has no plate. The colours are the style's own; id gives it a click (the unit).
  const paint = (id, u, x, y, w, h, text, P, tip, left) => {
    if (P.plate) items.push({ t: "plate", x: x, y: y, w: w, h: h, txt: text, fill_col: P.plate, text_col: P.text, line_col: P.line, line_w: P.line ? (P.line_w || 1) : 0, radius: P.radius || 0, px: P.px, bold: true, tip: tip || text });
    else items.push({ t: "text", x: x, y: y, w: w, h: h, txt: text, col: P.text, px: P.px, bold: true, left: !!left, tip: tip || text });
    if (id) hit({ id: id, act: "unit", x: x, y: y, w: w, h: h, tip: tip || text, space: u.id, address: "" });
  };
  // signAt: the sign of one agent, hung from the beam line at top (two ticks by day, one at night), with a
  // pointer under it for a hut agent. A wait has a filled sign in the wait colour and bold text (N6).
  const signAt = (d, cx, top, pointer, act) => {
    const G = S.sign;
    const P = ST.sign;
    const g = stageSign(S, P, d.text, cx, top);
    const need = d.status === "blocked";
    if (!pointer) {
      const two = P.hang === "two";
      // sign.cord_dy: the cord starts that far under the beam line and ends at the sign top (a sign that
      // hangs inside a cabin); with no key it is the short tick at the beam line
      const cy = G.cord_dy != null ? top + G.cord_dy : top;
      const ch = G.cord_dy != null ? Math.max(1, g.y - cy) : two ? 2 : 3;
      for (const tx of two ? [g.x + 12, g.x + g.w - 12] : [cx]) items.push({ t: "rect", x: tx - (two ? 1.25 : 0.5), y: cy, w: two ? 2.5 : 1, h: ch, col: P.hang_col });
    }
    items.push(Object.assign({ t: "plate", x: g.x, y: g.y, w: g.w, h: g.h, txt: g.txt, line_w: P.line_w, radius: P.radius, px: P.px, bold: need, tip: d.tip },
      need ? Object.assign({ fill_tok: G.fill_needs_you }, G.text_needs_col ? { text_col: G.text_needs_col } : { text_tok: G.text_needs_you }) : { fill_col: P.fill, text_col: P.text },
      need && P.line_needs_tok ? { line_tok: P.line_needs_tok } : { line_col: P.line }));
    if (pointer) items.push({ t: "text", x: cx - 6, y: g.y + g.h - 3, w: 12, h: 10, txt: String.fromCharCode(9660), tok: need ? G.fill_needs_you : "", col: P.fill, px: 9 });
    hit(Object.assign({ id: "stage-bub-" + d.address, x: g.x, y: g.y, w: g.w, h: g.h, tip: d.tip, address: d.address, space: d.space }, act));
  };
  const agent = (d, cx, base, lift, sc, stand, lb, signTop, pointer) => {
    const f = stageFigure(S, d, ctx.tick, stand);
    const p = S.parts[f.part];
    const w = p.w * sc;
    const h = p.h * sc;
    const x = cx - w / 2;
    const y = base - h;
    if (f.masks) {
      // the glow under the figure (kept for the front of the list), then the masks, then the figure itself
      const ox = cx;
      const oy = y + F.box.feet_dy * sc;
      const glow = (part, g, tint) => glows.push(Object.assign({ t: tint ? "mask" : "img", part: part, x: ox + g.dx * sc, y: oy + g.dy * sc, w: g.w * sc, h: g.h * sc }, tint ? { tint: tint } : {}));
      const SG = S.slots.glow || {};
      if (d.agent && SG.all && (!SG.all.set || SG.all.set === light)) glow(SG.all.part, SG.all);
      if (f.state === "needs_you" && SG.needs_you) glow(SG.needs_you.part, SG.needs_you, SG.needs_you.tint);
      if (f.glow) glow(f.glow.part, f.glow);
    }
    // the masks lie under the figure (a hole in the picture shows them), or over it with figures.masks_over
    const tinted = () => { for (const m of f.masks || []) mask(m, x, y, S.parts[m].w * sc, S.parts[m].h * sc, f.tint); };
    if (!F.masks_over) tinted();
    img(f.part, x, y, w, h);
    if (F.masks_over) tinted();
    figBoxes.push({ x: x, y: y, w: w, h: h, own: d.address });
    if (f.mask) {
      const m = S.parts[f.mask.part];
      mask(f.mask.part, x + f.mask.dx * sc, y + f.mask.dy * sc, m.w * sc, m.h * sc, f.mask.tint);
      figBoxes.push({ x: x + f.mask.dx * sc, y: y + f.mask.dy * sc, w: m.w * sc, h: m.h * sc, own: "" });
    }
    const act = d.agent ? { act: "agent", ref: d.agent } : { act: "unit", ref: null };
    // the click area of a figure: the whole picture, or figures.hit (a box on the body, under the sign)
    const hb = f.masks && F.hit ? { x: cx - (F.hit.w * sc) / 2, y: y + (F.box.feet_dy + 2) * sc - F.hit.h * sc, w: F.hit.w * sc, h: F.hit.h * sc } : { x: x, y: y, w: w, h: h };
    hit(Object.assign({ id: "stage-fig-" + d.address, x: hb.x, y: hb.y, w: hb.w, h: hb.h, tip: d.tip, address: d.address, space: d.space }, act));
    if (!d.agent) return;
    if (hang) {
      signAt(d, cx, signTop, !!pointer, act);
      return;
    }
    const B = S.bubble;
    const need = d.status === "blocked";
    const line = need ? B.fill_needs_you : B.line_tok[d.status] || B.line_tok.idle;
    const bw = bubbleW(d.text, sc);
    const bh = B.h * sc;
    let bx = cx - bw / 2;
    const by = y - (B.pointer * sc) - bh + lift * sc;
    if (lb && by < lb.y + lb.h && by + bh > lb.y && bx < lb.x + lb.w + 4 && bx + bw > lb.x) bx = Math.max(bx, lb.x + lb.w + 4);
    bubbles.push({ d: d, act: act, need: need, line: line, cx: cx, bx: bx, by: by, bw: bw, bh: bh, sc: sc, by0: by - lift * sc });
  };
  // labelBox: the unit label of a floor, grown to its text; its chip, its text and its hit area share the box
  const label = (id, u, x, y, w, h, text, px, tok, bg) => {
    const g = grow({ x: x, y: y, w: w, h: h, txt: text, px: px, bold: true, left: true, pad: bg ? SU.label.pad : 0 });
    if (bg) items.push({ t: "rect", x: g.x, y: g.y, w: g.w, h: g.h, tok: bg });
    items.push({ t: "text", x: g.x, y: g.y, w: g.w, h: g.h, txt: text, tok: tok, px: px, bold: true, left: true, pad: g.pad });
    hit({ id: id, act: "unit", x: g.x, y: g.y, w: g.w, h: g.h, tip: text, space: u.id, address: "" });
    return g;
  };
  const SL = S.slots;
  for (const f of U.floors) {
    const u = f.unit;
    const mx = SU.origin.x + (f.empty ? SU.module_empty.dx : SU.module.dx);
    const my = f.base + (f.empty ? SU.module_empty.dy : SU.module.dy);
    const name = String(u.name).toUpperCase().slice(0, 24);
    if (f.empty) {
      const L = SU.label_empty;
      if (hang && L.cx != null) {
        // an open frame: its name and "not built" on a plate (or as text) in the middle of the frame
        const LP = ST.label_empty;
        const words = fill(L.words, { name: name });
        const text = LP.upper ? words.toUpperCase() : words;
        const w = text.length * LP.per + 2 * LP.pad;
        paint("stage-unit-" + u.id, u, L.cx - w / 2, f.base + L.dy, w, L.h, text, LP, words, false);
      } else {
        label("stage-unit-" + u.id, u, mx + L.dx, my + L.dy, L.w, L.h, fill(L.words, { name: name }), 12, "text_muted", "surface");
      }
      continue;
    }
    const L = SU.label;
    let lb = null;
    if (hang && SU.label.on === "beam") {
      // the unit name stands on the beam under its floor, from units.label.x
      const LP = ST.label;
      paint("stage-unit-" + u.id, u, SU.label.x, f.base + L.dy, L.pad * 2 + name.length * LP.per, L.h, name, LP, u.name, true);
    } else {
      lb = label("stage-unit-" + u.id, u, mx + L.dx, my + L.dy, L.pad * 2 + name.length * L.px * 0.65, L.h, name, L.px, L.tok, L.bg);
      figBoxes.push({ x: lb.x, y: lb.y, w: lb.w, h: lb.h, own: "" });
    }
    // with units.chip every place stays a figure and the "+n" chip sits beside the last one
    const vis = pickVisible(u.desks, SL.count, !!SU.chip);
    const bySlot = !(SU.chip && vis.hidden.length);
    const slotOf = vis.shown.map((d, j) => Math.min(d.slot && bySlot ? d.slot - 1 : j, SL.count - 1));
    vis.shown.forEach((d, j) => {
      const k = slotOf[j];
      agent(d, mx + SL.list[k].dx + SL.w / 2, f.base - (SL.foot_dy || 0), 0, 1, null, lb, f.base - SU.step, false);
    });
    if (vis.hidden.length && hang && SU.chip) {
      const C = SU.chip;
      const names = vis.hidden.map((d) => d.tip).join(", ");
      paint(null, u, C.x, f.base + C.dy, C.w, C.h, fill(C.words, { n: vis.hidden.length }), ST.chip, names, false);
      figBoxes.push({ x: C.x, y: f.base + C.dy, w: C.w, h: C.h, own: "" });
    } else if (vis.hidden.length) {
      const tail = SL.list[SL.count - 1];
      const names = vis.hidden.map((d) => d.tip).join(", ");
      // the chip stays off the front layers (the brick pile) and is an obstacle for the bubbles
      const chip = { x: mx + tail.dx, y: f.base - 34, w: SL.w, h: 24 };
      for (const L of S.layers) if (L.front && chip.x < L.x + L.w && chip.x + chip.w > L.x && chip.y < L.y + L.h && chip.y + chip.h > L.y) chip.y = L.y - chip.h - 2;
      figBoxes.push({ x: chip.x, y: chip.y, w: chip.w, h: chip.h, own: "" });
      txt({ x: chip.x, y: chip.y, w: chip.w, h: chip.h, txt: fill(SL.more_words, { n: vis.hidden.length }), tok: "text", px: 18, bold: true, tip: names });
    }
  }
  // the huts: the unit in a hut shows one figure; the first spot is part of the layers and is always
  // there, the others only while a unit lives in them
  SU.more.spots.forEach((sp, k) => {
    const h = hutAt[k];
    if (!h && (k > 0 || hang)) return;
    const hs = sp.w / hutPart.w;
    const L = SU.more.label;
    const name = h && h.unit ? String(h.unit.name).toUpperCase().slice(0, 18) : "";
    const free = SU.more.words_free;
    const text = h && h.more ? fill(SU.more.words_more, { n: h.more }) : name && free ? name + ", " + free : name || free;
    if (hang && L.on === "roof") {
      // the name stands on the roof of the hut, centred on it
      const HP = ST.hut_label;
      const w = text.length * HP.per + 18;
      const rx = sp.x + L.cx * hs - w / 2;
      paint(h.unit ? "stage-hut-" + h.unit.id : null, h.unit, rx, HP.y, w, L.h, text, HP, text, false);
      figBoxes.push({ x: rx, y: HP.y, w: w, h: L.h, own: "" });
    } else {
      const bx = sp.x + L.dx * hs;
      const by = sp.y + L.dy * hs;
      const hl = grow({ x: bx, y: by, w: L.w * hs, h: L.h * hs, txt: text, px: L.px * hs, bold: true, left: true });
      items.push({ t: "text", x: hl.x, y: hl.y, w: hl.w, h: hl.h, txt: text, tok: "text_muted", px: L.px * hs, bold: true, left: true });
      figBoxes.push({ x: hl.x, y: hl.y, w: hl.w, h: hl.h, own: "" });
      if (h && h.unit) hit({ id: "stage-hut-" + h.unit.id, act: "unit", x: hl.x, y: hl.y, w: hl.w, h: hl.h, tip: text, space: h.unit.id, address: "" });
    }
    if (h && h.unit && (hang || stageHasAgent(h.unit))) {
      // a hut unit with no agent shows the empty figure (a hat on a crate), never a stand-in
      const agents = h.unit.desks.filter((d) => d.agent);
      const vis = agents.length || !hang ? pickVisible(agents, 1) : { shown: [stageHutDesk(h.unit)], hidden: [] };
      const d = vis.shown[0];
      const foot = SU.more.slot.foot_y != null ? SU.more.slot.foot_y : sp.y + sp.h;
      const signTop = hang ? S.sign.hut.y - S.sign.dy : 0;
      if (d) agent(d, sp.x + SU.more.slot.dx * hs, foot, SU.more.slot.bubble_dy, hs, SU.more.figure_working, null, signTop, !!(hang && S.sign.hut.pointer));
      if (vis.hidden.length) txt({ x: sp.x + 6, y: sp.y + sp.h - 24, w: 40 * hs, h: 18 * hs, txt: fill(SL.more_words, { n: vis.hidden.length }), tok: "text", px: 14 * hs, bold: true });
    }
  });
  // mode plots: each unit has a plot on a drawn 3D ground, with its own spots for figures. Everything that stands
  // on the ground (the objects of a plot and the figures) is drawn from back to front by its depth (the y of its
  // foot), so what stands in front covers what is behind it. A free spot shows the empty figure; a unit over the
  // last plot counts in the "+N more units" plate.
  if (U.plots) {
    const stand = [];
    SU.plots.forEach((p, i) => {
      const u = U.plots[i] || null;
      const lit = !!u && stageHasAgent(u);
      for (const o of p.objects || []) stand.push({ depth: o.depth, draw: () => img(lit || !o.off ? o.part : o.off, o.x, o.y, o.w, o.h) });
      const vis = u ? pickVisible(u.desks, p.spots.length, true) : { shown: [], hidden: [] };
      const at = {};
      vis.shown.forEach((d, j) => {
        const k = d.slot && !vis.hidden.length && d.slot <= p.spots.length ? d.slot - 1 : j;
        at[at[k] ? p.spots.findIndex((_, n) => !at[n]) : k] = d;
      });
      p.spots.forEach((sp, k) => {
        const d = at[k];
        if (d) stand.push({ depth: sp.y, draw: () => agent(d, sp.x, sp.y, 0, 1, null, null, sp.y - SU.sign_dy, true) });
        else if (SU.free) stand.push({ depth: sp.y, draw: () => img(SU.free, sp.x - S.parts[SU.free].w / 2, sp.y - S.parts[SU.free].h, S.parts[SU.free].w, S.parts[SU.free].h) });
      });
      if (!u) return;
      const name = String(u.name).toUpperCase().slice(0, 24);
      const w = SU.label.pad * 2 + name.length * ST.label.per;
      paint("stage-unit-" + u.id, u, p.label.x - w / 2, p.label.y, w, SU.label.h, name, ST.label, u.name, false);
      if (vis.hidden.length) paint(null, u, p.label.x - w / 2 - SU.chip.w - 4, p.label.y, SU.chip.w, SU.label.h, fill(SU.chip.words, { n: vis.hidden.length }), ST.chip, vis.hidden.map((d) => d.tip).join(", "), false);
    });
    stand.sort((a, b) => a.depth - b.depth);
    for (const o of stand) o.draw();
    const over = U.plots.length - SU.plots.length;
    if (over > 0) {
      const words = fill(SU.more.words_more, { n: over });
      paint(null, null, SU.more.x, SU.more.y, words.length * ST.label.per + 18, SU.label.h, words, ST.label, U.plots.slice(SU.plots.length).map((u) => u.name).join(", "), false);
    }
  }
  // the glows of the figures lie under every figure of the picture (a welder's flare crosses its neighbours)
  items.splice(glowAt, 0, ...glows);
  // bubbles on top: every bubble after every figure, then its pointer and its hit area
  // A bubble that still meets one placed before it moves right of it when its pointer stays inside the
  // bubble, else above it; the pointer follows the figure as far as the bubble reaches.
  const placed = [];
  const meets = (b, q) => b.bx < q.x + q.w + 2 && b.bx + b.bw + 2 > q.x && b.by < q.y + q.h + 2 && b.by + b.bh + 2 > q.y;
  for (const b of bubbles) {
    for (let n = 0; n < 6; n++) {
      const p = placed.find((q) => b.bx < q.bx + q.bw + 2 && b.bx + b.bw + 2 > q.bx && b.by < q.by + q.bh + 2 && b.by + b.bh + 2 > q.by);
      if (!p) break;
      const nx = p.bx + p.bw + 3;
      if (b.cx >= nx + 8 * b.sc && b.cx <= nx + b.bw - 8 * b.sc) b.bx = nx;
      else b.by = p.by - b.bh - 3;
    }
    // a bubble never covers a figure of another agent: cands are positions near the one found, sideways
    // while the pointer stays inside the bubble, from the unlifted height up; the nearest
    // one that meets no figure, no chip and no placed bubble wins, else the bubble stays where it is
    const clash = (c) => {
      const t = { bx: c.bx, by: c.by, bw: b.bw, bh: b.bh };
      return figBoxes.some((q) => q.own !== b.d.address && meets(t, q)) || placed.some((q) => meets(t, { x: q.bx, y: q.by, w: q.bw, h: q.bh }));
    };
    if (clash(b)) {
      const reach = Math.max(0, b.bw / 2 - 8 * b.sc);
      const cands = [];
      for (let dy = -64; dy <= 0; dy += 6) {
        for (let dx = -reach; dx <= reach; dx += 6) {
          const c = { bx: b.cx - b.bw / 2 + dx, by: b.by0 + dy };
          cands.push({ bx: c.bx, by: c.by, cost: Math.abs(c.by - b.by) + Math.abs(c.bx - b.bx) * 0.5 });
        }
      }
      cands.sort((u, v) => u.cost - v.cost);
      const ok = cands.find((c) => !clash(c));
      if (ok) { b.bx = ok.bx; b.by = ok.by; }
    }
    placed.push(b);
  }
  for (const b of bubbles) {
    const B = S.bubble;
    const px = Math.min(Math.max(b.cx, b.bx + 8 * b.sc), b.bx + b.bw - 8 * b.sc);
    items.push({ t: "bubble", x: b.bx, y: b.by, w: b.bw, h: b.bh, txt: b.d.text, fill: b.need ? B.fill_needs_you : "surface", line: b.line, text: b.need ? "surface" : "text", px: B.px * b.sc, tip: b.d.tip });
    items.push({ t: "text", x: px - 6 * b.sc, y: b.by + b.bh - 3 * b.sc, w: 12 * b.sc, h: Math.max(B.pointer, 9) * b.sc, txt: String.fromCharCode(9660), tok: b.line, px: 9 * b.sc });
    hit(Object.assign({ id: "stage-bub-" + b.d.address, x: b.bx, y: b.by, w: b.bw, h: b.bh, tip: b.d.tip, address: b.d.address, space: b.d.space }, b.act));
  }
  // the signal: one light; dark while nothing waits on you
  const c = stageCounts(cast);
  const G = S.signal;
  const part = (name) => S.parts[name];
  if (G.on && G.on.masks) {
    // a lamp of two pictures: off is dark with no text; on glows by masks tinted with the state token, a lit
    // picture over them, and "N needs you" at the place of the look in use (on a plate or bare)
    if (c.needs > 0) {
      for (const m of G.on.masks) mask(m.part, m.x, m.y, part(m.part).w, part(m.part).h, m.tint);
      img(G.on.over.part, G.on.over.x, G.on.over.y, part(G.on.over.part).w, part(G.on.over.part).h);
      const LP = ST && ST.lamp_text;
      if (LP) {
        const words = fill(G.text.words, { n: c.needs });
        const shown = LP.upper ? words.toUpperCase() : words;
        if (LP.plate) items.push({ t: "plate", x: LP.x, y: LP.y, w: LP.w, h: LP.h, txt: shown, fill_tok: G.text.plate_tok, text_tok: G.text.plate_text_col ? "" : G.text.plate_text, text_col: G.text.plate_text_col || "", line_w: 0, radius: LP.radius || 0, px: LP.px, bold: true, tip: shown });
        else txt({ x: LP.x, y: LP.y, w: LP.w, h: LP.h, txt: shown, tok: G.text.tok, px: LP.px, left: true, bold: true });
      }
    } else {
      img(G.off.part, G.off.x, G.off.y, part(G.off.part).w, part(G.off.part).h);
    }
  } else {
    if (G.base) img(G.base.part, G.base.x, G.base.y, part(G.base.part).w, part(G.base.part).h);
    if (c.needs > 0) {
      mask(G.on.part, G.on.x, G.on.y, part(G.on.part).w, part(G.on.part).h, G.on.tint);
      txt({ x: G.text.x, y: G.text.y, w: G.text.w, h: G.text.h, txt: fill(G.text.words, { n: c.needs }), tok: G.text.tok, px: G.text.px, left: true, bold: true });
    } else if (G.off) {
      img(G.off.part, G.off.x, G.off.y, part(G.off.part).w, part(G.off.part).h);
    }
  }
  // the meter board: the label, the cost figure and the line under it
  const M = S.meter;
  const mp = part(M.part);
  img(M.part, M.x, M.y, mp.w, mp.h);
  // the line under the figure: one line when it fits the board, two when that fits its height, else none;
  // the value then carries all the words as hover text (meterTip). A look with ST.meter sets the places and
  // the colours of the three texts itself (a board of its own); else they follow the stage file's keys.
  // a measured cost carries the window of its figure in front of the second line, as the burn line does
  const subText = (cast.meter && cast.meter.sub) || (cast.meter && cast.meter.value && M.window ? M.window + ", " : "") + ctx.words.five_hour_week;
  const valueText = (cast.meter && cast.meter.value) || M.none;
  const meterTip = valueText + ", " + subText;
  const lineH = (px) => (Math.max(STAGE_MIN_PX, Math.floor(px * s)) * 1.3) / s;
  if (ST && ST.meter) {
    const PM = ST.meter;
    // three texts, each on one line: the title, the value and one sub line. The sub line is the cast's own
    // 5h and week figures, else the short window of the cost figure (F6); like the value it shrinks to the
    // board and never wraps.
    const subOne = (cast.meter && cast.meter.sub) || M.sub_short || subText;
    const subPx = Math.min(PM.sub_px, Math.floor((PM.w - 4) / (subOne.length * 0.56)));
    const subTop = Math.max(PM.sub_y, PM.value_y + lineH(PM.value_px));
    txt({ x: PM.x, y: PM.label_y, w: PM.w, h: lineH(PM.label_px), txt: M.label, col: PM.label_col, px: PM.label_px, bold: true });
    // the value shrinks to fit the board ("not measured" is wider than "EUR 8.21/h" at full size)
    const valuePx = Math.min(PM.value_px, Math.floor((PM.w - 4) / (valueText.length * 0.6)));
    txt({ x: PM.x, y: PM.value_y, w: PM.w, h: lineH(PM.value_px), txt: valueText, col: PM.value_col, px: valuePx, bold: true, tip: meterTip });
    if (subTop + lineH(subPx) <= ST.meter.board.y + ST.meter.board.h) {
      txt({ x: PM.x, y: subTop, w: PM.w, h: lineH(subPx), txt: subOne, col: PM.sub_col, px: subPx, tip: subText });
    }
  } else {
    txt({ x: M.x, y: M.y + M.label_box.dy, w: mp.w, h: M.label_box.h, txt: M.label, tok: "text_muted", px: M.label_box.px });
    const subPx = Math.max(STAGE_MIN_PX, Math.floor(M.sub.px * s));
    const subLines = (subText.length * subPx * 0.56 + 2) / s > M.sub.w ? stageSplit(subText) : [subText];
    const subTop = Math.max(M.sub.dy, M.value.dy + lineH(M.value.px));
    const subFits = subTop + subLines.length * lineH(M.sub.px) <= M.board_h;
    txt({ x: M.x + M.value.dx, y: M.y + M.value.dy, w: M.value.w, h: M.value.h, txt: valueText, tok: "text", px: M.value.px, bold: true, tip: meterTip });
    if (subFits) subLines.forEach((ln, i) => txt({ x: M.x + M.sub.dx, y: M.y + subTop + i * lineH(M.sub.px), w: M.sub.w, h: M.sub.h, txt: ln, tok: "text_muted", px: M.sub.px, tip: subText }));
  }
  // No.Far walks the street, one step on each data tick, there and back
  const N = S.nofar;
  const stops = Math.floor((N.x1 - N.x0) / N.step) + 1;
  const nx = N.x0 + placeWalkIndex(ctx.tick, stops) * N.step;
  // nofar.slope: how far he goes down per px to the right (a path along an edge of a drawn 3D ground)
  img(N.frames[ctx.tick % N.frames.length], nx, N.y + (nx - N.x0) * (N.slope || 0), N.w, N.h, { id: "stage-nofar", glide: true, tip: ctx.words.nofar_hover });
  const robot = items[items.length - 1];
  const say = nofarSay(ctx.tick, ctx.say_every, ctx.nofar.say_ticks, N.lines);
  const NS = ST && ST.nofar_say;
  if (say && NS) {
    // his line in the paint of the look: a white box with a dark line by day, bare upper case text at night.
    // It is a child of the robot's item at fixed offsets inside his box, so it has his left: a new line
    // cannot land one step ahead of a robot that still glides, and the two never part (B2 of run DN).
    const words = NS.upper ? say.toUpperCase() : say;
    const lw = Math.min(NS.w, words.length * (NS.per || 7.3) + (NS.pad || 0));
    const at = { id: "stage-nofar-say", x: NS.dx, y: NS.dy, w: lw, h: NS.h, txt: words, px: NS.px };
    if (NS.box) robot.kid = Object.assign({ t: "plate", fill_col: NS.fill, text_col: NS.text, line_col: NS.line, line_w: 2, radius: 12, bold: false, tip: say }, at);
    else robot.kid = Object.assign({ t: "text", col: NS.text, left: true, tip: say }, at);
  } else if (say) robot.kid = { t: "say", id: "stage-nofar-say", x: N.w / 2 - N.say.w / 2, y: N.say.dy, w: N.say.w, h: N.say.h, txt: say };
  const LG = S.legend;
  if (S.texts) {
    // live texts at fixed places, each for one look: a source gives the words (legend, scene_title, counts,
    // oldest_wait). The counts are segments, the wait count in its own token, laid from the right edge.
    const oldest = stageOldestWait(cast);
    for (const T of S.texts) {
      if (T.set && T.set !== light) continue;
      const base = { x: T.x, y: T.y, w: T.w, h: T.h, px: T.px, col: T.col };
      if (T.source === "counts") {
        const segs = stageCountSegments(T, c);
        const widths = segs.map((g) => g.txt.length * T.px * 0.62);
        let x = T.x + T.w - widths.reduce((a, b) => a + b, 0);
        segs.forEach((g, i) => {
          txt(Object.assign({}, base, { x: x, w: widths[i], txt: g.txt, left: true, tok: g.tok || undefined, col: g.tok ? undefined : T.col }));
          x += widths[i];
        });
        continue;
      }
      let words = "";
      if (T.source === "legend") words = LG.text;
      else if (T.source === "scene_title") words = fill(T.words, { title: String(S.title).toUpperCase() });
      else if (T.source === "oldest_wait" && oldest) words = fill(T.words, { unit: String(oldest.unit).toUpperCase().slice(0, 24), title: stageCut(oldest.title, T.cut || 60, S.sign.mark) });
      if (words) txt(Object.assign({}, base, { txt: words, left: T.align === "left" || !T.align }));
    }
  } else {
    // the legend on a clear band, so the fence posts do not run through the words
    const lg = grow({ x: LG.x, y: LG.y, w: LG.w, h: LG.h, txt: LG.text, px: LG.px, left: true, pad: 6 });
    if (LG.bg) items.push({ t: "rect", x: lg.x, y: lg.y, w: lg.w, h: lg.h, tok: LG.bg });
    items.push({ t: "text", x: lg.x, y: lg.y, w: lg.w, h: lg.h, txt: LG.text, tok: "text_muted", px: LG.px, left: true, pad: lg.pad });
  }
  // a stage with a front draws it after every picture and before every live text, hits last
  if (S.front) {
    const front = S.front.filter((L) => !L.set || L.set === light).map((L) => ({ t: "img", part: L.part, x: L.x, y: L.y, w: L.w, h: L.h }));
    const ordered = stageOrder(items, front, "stage-nofar");
    items.length = 0;
    items.push(...ordered);
  }
  for (const it of items) it.x += left;
  const images = items.filter((it) => it.t === "img" || it.t === "mask").length;
  return { items: items, scale: s, images: images };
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

export default class Station extends View {
  init(initProps, cx) {
    // The layout props come from props() (herdr.d.ts); the first argument of init did not
    // carry them in a layout block.
    const given = props() || initProps || {};
    this.kind = given.view || "floor";
    // A layout block may start the demo (props.demo), for a look at the place with the demo cast.
    // A string names the demo cast of a stage scene (artboard, one, seven); true means the artboard cast.
    if (given.demo === true && !checking()) this.toggleDemo(true);
    else if (typeof given.demo === "string" && SCENE_NAME.test(given.demo) && !checking()) this.toggleDemo(true, given.demo);
    else if (given.demo === false && !checking()) this.toggleDemo(false);
    // A layout block may pick the scene (props.scene), for a look at a scene that is not listed. The view
    // "parts" reads that prop itself and leaves the shared value znd.scene alone.
    this.propScene = typeof given.scene === "string" ? given.scene : "";
    // A layout block may pick the look of a scene with part sets (props.light, day or night), for a look turn.
    this.propLight = given.light === "night" ? "night" : "day";
    this.stageLight = this.propLight;
    // The same prop also fixes the look of a stage scene with part sets in every Station view (the shared
    // slot), "auto" gives the choice back to the setting and the clock. The view parts reads only propLight.
    if ((given.light === "day" || given.light === "night" || given.light === "auto") && given.view !== "parts" && !checking()) setShared(LIGHT_SLOT, given.light);
    this.sceneLight = "auto";
    this.lightReadMs = 0;
    if (typeof given.scene === "string" && given.view !== "parts" && !checking()) {
      cx.spawn(async (cx2) => {
        await this.sceneFromProp(given.scene);
        cx2.notify();
      });
    }
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    this.state = { items: [], source: "none", loaded: false };
    this.strip = emptyStrip();
    this.stripSeq = 0;
    this.busy = false;
    this.again = false;
    this.waitsMs = 0;
    this.failStreak = 0;
    this.goodMs = 0;
    this.scene = null;
    this.sceneName = "";
    this.wanted = "";
    this.sceneNote = "";
    this.zoneW = 0;
    this.zoneH = 0;
    this.rowCount = 1;
    // No.Far: its room and px, the data ticks seen, the newest snapshot and burn state seen, and
    // the last time an agent existed (the door sign reads it). Nothing here is written to a file.
    this.nofar = { room: 0, x: 0 };
    this.nofarRooms = 0;
    this.nofarRoomW = 0;
    this.nofarLane = { x0: 0, x1: 0 };
    this.tick = 0;
    this.demoSeen = false;
    this.flipLite = false;
    // The stage build cache (one build per data tick), the counts of the top bar and the last build word.
    this.stageCache = null;
    this.placeCache = null;
    this.savedDock = String(shared(SAVED_SLOT) || "");
    this.savedLight = this.savedDock;
    this.stateH = 0;
    this.dockCache = null;
    this.dockDraw = false;
    this.dockFileScale = 0;
    this.dockMode = "show";
    this.dockSel = "";
    this.dockSteps = 0;
    this.dockSigSeen = "";
    this.stageCounts = { working: 0, needs: 0, idle: 0, all: 0 };
    this.buildWord = "";
    this.buildScene = "";
    this.buildImages = -1;
    this.buildTick = -1;
    this.lastSnap = 0;
    this.lastBurn = 0;
    this.lastAgentMs = 0;
    this.stateKeys = [];
    this.themes = [];
    this.themesLoaded = false;
    this.themesUnreadable = 0;
    this.themeNote = "";
    this.skinList = [];
    this.skinCurrent = "";
    this.skinFollow = "follow";
    this.skinNote = "";
    this.sceneZoom = 1;
    this.sceneOff = [0, 0];
    this.themesScroll = ScrollHandle.new();
    this.dragLast = null;
    this.themeSel = null;
    this.focus = cx.focus_handle();
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    for (let i = 0; i < 48; i++) this.fhPool.push(cx.focus_handle());
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      await this.syncScene();
      if (this.kind === "inspector" || this.kind === "mini") {
        await this.refresh(false);
      }
      if (this.kind === "mini") {
        this.dockMode = (await this.readSkinSettings()).dock;
        this.applyDockMode();
      }
      if (this.kind === "parts") await this.loadParts();
      if (this.kind === "themes" || this.kind === "skins") {
        await this.loadThemes();
        await this.loadSkins();
      }
      if (this.kind === "floor") {
        await this.loadThemes();
        await this.refresh(false);
      }
      cx2.notify();
      if (this.kind === "floor") await this.reapplySkin();
      if (checking()) return;
      if (this.kind === "inspector" || this.kind === "mini") this.startWatching(cx2);
      if (this.kind === "mini") {
        cx2.timer.every(DOCK_TICK_MS, (cx3) => {
          cx3.spawn(async (cx4) => { await this.dockStep(cx4); });
        });
      }
      // The data tick of the floor: a new snapshot or burn state moves No.Far one step.
      if (this.kind === "floor") {
        cx2.timer.every(this.rules ? this.rules.poll_ms : 3000, (cx3) => {
          if (!floorReads(shared(VIEW_SLOT))) return;
          cx3.spawn(async (cx4) => {
            // the line under the bar goes away once a read that failed or was slow works again
            const bad = !this.state.loaded || !!this.state.reject || !!this.state.slow;
            if (bad) await this.refresh(false);
            if ((await this.tickData()) || bad) cx4.notify();
          });
        });
      }
      // A copy that started before the token file was in the app home reads it again
      // until it loads. Once loaded, the tick does nothing, except that a new pick of the
      // scene (the shared value) loads that scene.
      cx2.timer.every(this.rules ? this.rules.poll_ms : 3000, (cx3) => {
        if (this.rules && this.tokensOk && (shared(SCENE_SLOT) || SCENE_DEFAULT) === this.wanted) return;
        cx3.spawn(async (cx4) => {
          if (!this.rules || !this.tokensOk) await this.loadStatic();
          await this.syncScene();
          cx4.notify();
        });
      });
    });
  }

  // rad: a corner radius scaled to the radius the shown skin sets in the skins table of the token file
  // (night 9, paper 9, arcade 0). A skin with no entry keeps the given radius.
  rad(base) {
    const e = (this.skins || {})[String((settings() || {}).theme || "")];
    if (!e || typeof e.radius !== "number") return base;
    return Math.round((base * e.radius) / (this.radiusRef || 9));
  }

  // skinLabel: the name the picker shows for a skin: night, paper or arcade for the ZND skins, the
  // theme's own name for any other.
  skinLabel(name) {
    const e = (this.skins || {})[name];
    return e && e.label ? String(e.label) : name;
  }

  async loadStatic() {
    this.rules = await readJson(appHome() + "/mods/station/rules.json");
    const tf = await readJson(appHome() + "/tokens/znd.json");
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
    this.skins = (tf && tf.skins) || {};
    this.radiusRef = Number(tf && tf.radius_ref) || 9;
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
    // The one flag of reduced motion (spec scope 8). Herdr exposes no value for it today.
    this.motion = !!this.rules && !this.rules.reduced_motion;
  }

  // syncScene loads the picked scene. A name outside [a-z0-9-]{1,40}, a missing file or a
  // broken file falls back to "station" and leaves a note for the count line (rule 20).
  async syncScene() {
    const want = String(shared(SCENE_SLOT) || SCENE_DEFAULT);
    this.wanted = want;
    if (!this.rules) return;
    const read = async (name) => {
      if (!SCENE_NAME.test(name)) return null;
      const sc = normScene(await readJson(appHome() + "/scenes/" + name + "/scene.json"));
      if (sc && sc.kind === "place") {
        const pl = await readJson(appHome() + "/scenes/" + name + "/" + sc.place);
        if (!pl || pl.schema !== 0 || pl.kind !== "place" || !pl.parts || !pl.rooms || !pl.edge || !pl.demo) return null;
        sc.data = pl;
      }
      if (sc && sc.kind === "stage") {
        const st = await readJson(appHome() + "/scenes/" + name + "/" + sc.stage);
        if (!stageValid(st)) return null;
        sc.data = st;
      }
      return sc;
    };
    let used = want;
    let scene = await read(want);
    this.sceneNote = "";
    if (!scene) {
      this.sceneNote = fill(this.rules.words.scene_unreadable, { name: want.slice(0, 40) });
      if (want !== SCENE_FALLBACK) {
        used = SCENE_FALLBACK;
        scene = await read(SCENE_FALLBACK);
      }
    }
    this.scene = scene;
    this.sceneName = scene ? used : "";
    if (scene && scene.kind === "stage" && scene.data && scene.data.sets) await this.readSceneLight();
  }

  // readSceneLight: the settings key scene_light (auto, day or night) for a stage with part sets, read with
  // the same call as the skin. It runs when such a scene loads and then at most once a minute (tickData); a
  // failed read or an unknown value counts as auto.
  async readSceneLight() {
    this.lightReadMs = Date.now();
    const s = await this.readSkinSettings();
    this.sceneLight = s.light;
  }

  // tickData: true when a newer BurnMon snapshot or collector burn state has arrived. That is
  // the data tick: No.Far steps once and the floor redraws (its gags see the new time). With
  // BurnMon Dev and the collector both off nothing is newer, so No.Far stands still.
  async tickData() {
    if (!this.rules || !this.scene) return false;
    // a stage with part sets reads the setting scene_light again once a minute and after a save; a change redraws at once
    const saved = String(shared(SAVED_SLOT) || "");
    if (this.scene.kind === "stage" && this.scene.data && this.scene.data.sets && (Date.now() - this.lightReadMs > 60000 || saved !== this.savedLight)) {
      this.savedLight = saved;
      const before = this.sceneLight;
      await this.readSceneLight();
      if (this.sceneLight !== before) return true;
    }
    const snap = await readJson(home() + "/.burnmon/snapshot.json");
    const written = snap ? Date.parse(snap.written_at) : NaN;
    const burn = shared("znd.burn.state");
    const at = burn && burn.data ? Number(burn.data.atMs) : 0;
    let fresh = false;
    if (isFinite(written) && written > this.lastSnap) {
      this.lastSnap = written;
      fresh = true;
    }
    if (isFinite(at) && at > this.lastBurn) {
      this.lastBurn = at;
      fresh = true;
    }
    // The demo cast has no data of its own: while it shows, each poll is its data tick.
    const dem = this.demoOn();
    const flipped = dem !== this.demoSeen;
    this.demoSeen = dem;
    // A flip loads a few hundred new pictures; Herdr cut that render short ("could not be re-rendered").
    // So a flip draws once with half the image budget, and the next poll draws the full set (NR.03, F7).
    if (flipped) { this.flipLite = true; return true; }
    if (this.flipLite) { this.flipLite = false; return true; }
    if (!fresh && !dem) return false;
    this.tick++;
    const nf = this.scene.nofar;
    if (nf) {
      const l = this.nofarLane;
      this.nofar = nofarAdvance(this.nofar, this.nofarRooms, l.x1 > 0 ? l.x1 : this.nofarRoomW, nf.w, this.rules.nofar.step_px, l.x0);
    }
    return true;
  }

  // loadThemes: the cards of the picker. The scene folders are listed in scenes/index.json (the
  // host has no folder listing); each card reads its scene.json for the title and credit line.
  async loadThemes() {
    const idx = await readJson(appHome() + "/scenes/index.json");
    const names = idx && Array.isArray(idx.scenes) ? idx.scenes.filter((n) => SCENE_NAME.test(String(n))) : [];
    const out = [];
    for (const name of names) {
      const sc = await readJson(appHome() + "/scenes/" + name + "/scene.json");
      if (!sc || sc.schema !== 0) continue;
      const credit = [];
      for (const c of Array.isArray(sc.credits) ? sc.credits : []) {
        const who = String(c.source || "").split(" (")[0];
        if (who && credit.indexOf(who) < 0) credit.push(who);
      }
      // demo: the card shows the demo preview button when the scene has a demo cast: a place scene, or a
      // stage scene whose stage file holds the cast artboard (F7)
      let demo = sc.kind === "place";
      if (sc.kind === "stage") {
        const file = /^[a-z0-9._-]{1,40}$/.test(String(sc.stage || "stage.json")) ? String(sc.stage || "stage.json") : "";
        const st = file ? await readJson(appHome() + "/scenes/" + name + "/" + file) : null;
        demo = !!(st && st.demo && st.demo.artboard);
      }
      out.push({ name: name, title: String(sc.title || name), blurb: String(sc.blurb || ""), credit: credit.join("; "), kind: sc.kind === "place" ? "place" : "rooms", demo: demo });
    }
    this.themes = out;
    this.themesUnreadable = names.length - out.length;
    this.themesLoaded = true;
  }

  // readSkinSettings: the saved skin and the follow switch of Herdr, from znd settings show.
  // set is true only when znd.json holds a pick. Any failure gives the defaults.
  async readSkinSettings() {
    const out = { skin: "znd-dark", follow: "follow", set: false, light: "auto", dock: "show" };
    const r = await zndRun(["settings", "show", "--json"]);
    if (!r || r.code !== 0) return out;
    try {
      for (const e of JSON.parse(r.stdout).settings || []) {
        if (e.key === "skin") {
          out.skin = String(e.current || out.skin);
          out.set = !!e.set;
        }
        if (e.key === "theme_follow_herdr") out.follow = String(e.current || out.follow);
        if (e.key === "world_in_dock") out.dock = e.current === "hide" ? "hide" : "show";
        if (e.key === "scene_light") out.light = e.current === "day" || e.current === "night" ? e.current : "auto";
      }
    } catch (e) {
      return out;
    }
    return out;
  }

  // loadSkins: the cards of the Skins section are every theme Herdr lists (presets, then files).
  async loadSkins() {
    let list = [];
    try {
      list = themes();
    } catch (e) {
      list = [];
    }
    this.skinList = (Array.isArray(list) ? list : []).filter((t) => t && SCENE_NAME.test(String(t.name)));
    const s = await this.readSkinSettings();
    this.skinCurrent = s.skin;
    if (!s.set) {
      // No pick saved (or an older znd): mark the theme Herdr shows now.
      try {
        const now = String(settings().theme || "");
        if (this.skinList.some((t) => t.name === now)) this.skinCurrent = now;
      } catch (e) {
        // keep the default name
      }
    }
    this.skinFollow = s.follow;
  }

  // reapplySkin: Herdr shows its own saved theme after a restart, not the pick. Applies the
  // saved skin once when znd.json holds a pick, Herdr follows, the theme exists and differs.
  async reapplySkin() {
    if (checking()) return;
    const entry = await this.readSkinSettings();
    if (!entry.set || entry.follow === "opt_out") return;
    let now = "";
    let list = [];
    try {
      now = String(settings().theme || "");
      list = themes();
    } catch (e) {
      return;
    }
    if (now === entry.skin || !list.some((t) => t && t.name === entry.skin)) return;
    try {
      run("app.theme", { name: entry.skin });
    } catch (e) {
      console.log("znd skin not applied: " + e);
    }
  }

  // writeSkinCurrent: the colours of the picked skin for BurnMon Dev and the Control Centre,
  // one file in the app home (row K3). The apps read themes/<name>.json first; this file is
  // for a preset Herdr ships without a file.
  async writeSkinCurrent(name) {
    if (checking()) return;
    const t = this.skinList.find((x) => x.name === name);
    if (!t) return;
    try {
      await writeTextFile(appHome() + "/skin-current.json", JSON.stringify({ name: t.name, light: !!t.light, colors: t.colors }), null);
    } catch (e) {
      console.log("skin-current.json not written: " + e);
    }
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
        await this.refresh(false);
        cx2.notify();
      }
    });
    // A Foreman change writes no snapshot, and a closed BurnMon Dev writes nothing, so the
    // tick re-reads the snapshot and its age for every source.
    cx.timer.every(this.rules ? this.rules.poll_ms : 3000, (cx2) => {
      cx2.spawn(async (cx3) => {
        await this.refresh(false);
        cx3.notify();
      });
    });
  }

  // refresh reads the snapshot; a missing or stale one sends it to znd waits --json, no
  // more often than waits_min_interval_ms. A force (after a Confirm) skips that spacing.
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
      if (pickSource(this.rules, snap, now) === "snapshot") {
        this.state = { items: snap.wait_items, source: "snapshot", loaded: true, open: snap.agent_counts ? snap.open_sessions : null, old: !snap.agent_counts };
        this.failStreak = 0;
        this.goodMs = now;
      } else if (force || now - this.waitsMs >= this.rules.waits_min_interval_ms || !this.state.loaded) {
        this.waitsMs = now;
        const st = { items: [], source: "none", loaded: true, reject: "", slow: "" };
        const r = await zndRun(this.rules.waits_argv);
        let failed = !!r && (r.rejected || r.code !== 0);
        if (r && r.rejected) st.reject = this.rejectWords(r);
        if (r && !r.rejected && r.code === 0) {
          try {
            const j = JSON.parse(r.stdout);
            if (!j.no_list) {
              st.items = j.wait_items || [];
              st.source = "foreman";
            }
          } catch (e) {
            failed = true;
            st.source = "none";
          }
        }
        // C1: the first failed run keeps the last good list and adds "znd is slow, <age>";
        // the red words show after two failed runs in a row.
        this.failStreak = failed ? this.failStreak + 1 : 0;
        if (failed && this.failStreak < 2 && this.goodMs && this.state.source !== "none") {
          const age = fmtAge(this.rules, this.goodMs, now);
          this.state = Object.assign({}, this.state, { slow: fill(this.rules.words.slow_text, { age: age }), open: null });
        } else {
          this.state = st;
          if (st.source !== "none") this.goodMs = now;
        }
      }
    } finally {
      this.busy = false;
    }
    if (this.again) {
      this.again = false;
      await this.refresh(true);
    }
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

  // sprite: a picture of the scene when it names one, else the file of rules.json. The
  // figures come from the figure set an address hashes to. Drawn at the size of the file
  // (row S2 of SC.1: a stretched picture is smoothed).
  sprite(name, address) {
    const sc = this.scene;
    const key = SCENE_KEYS[name];
    if (sc && key) {
      const figs = sc.figures;
      const file = FIGURE_KEYS[key] && figs.length && figs[figureIndex(address, figs.length)][key]
        ? figs[figureIndex(address, figs.length)][key]
        : sc.sprites[key];
      if (file) return image("scenes/" + this.sceneName + "/" + file);
    }
    return image(this.rules.sprites[name]);
  }

  scenePic(file, w, h) {
    return image("scenes/" + this.sceneName + "/" + file).w(w).h(h);
  }

  isSpecGate(item) {
    return new RegExp(this.rules.gate_id_pattern).test(String(item.id));
  }

  // fh gives one focus handle per element id. Handles are made in init only, as herdr's
  // gpui-kit.d.ts asks (never in render). An element that stops rendering gives its handle
  // back at the next render. With the pool empty an element shares the mod's own handle.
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

  // button has the five looks of UI rule 19: default, hover, pressed (active), a 2 px
  // focus ring, and off. An off button still takes the keyboard focus; offTip is its
  // hover text. Enter or Space on a focused button presses it.
  button(id, label, onClick, enabled, offTip, main) {
    const on = enabled !== false;
    const other = main !== true;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    const accent = this.tok("accent");
    const fill = tint(accent, "26", this.tok("surface_hover"));
    return div().id(id).h(b.h).min_w(b.min_w).px(b.pad_x).flex().items_center().justify_center().flex_none().rounded(this.rad(b.radius)).track_focus(this.fh(id))
      .border_2().border_color(other ? this.tok(o.line_colour) : accent)
      .when(!other, (el) => el.bg(fill))
      .when(!on, (el) => el.opacity(this.rules.button_off_opacity))
      .when(true, (el) => textUi(el, this.rules.style, b.size, other ? this.tok(o.text) : accent))
      .focus((s) => s.border_color(this.tok("text")))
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

  // goBack leaves the world view for the view that showed before it (Terminals when none is kept) and,
  // for Terminals, puts the keyboard in a terminal. It never touches the selection, so Back keeps the desk.
  // The button, Escape and the mouse back button all come here.
  goBack() {
    this.resetScene();
    this.backView("world");
  }

  // resetScene: zoom 1 and no pan, as at the first open. Back and a new scene pick come here.
  resetScene() {
    this.sceneZoom = 1;
    this.sceneOff = [0, 0];
  }

  // restorePanel: the dock shows the panel the rail had before World or Theme took it (znd.panel.child, kept by the
  // next-move mod when a panel entry is pressed). A copy of the method in the next-move mod and in the burn mod.
  restorePanel() {
    run("layout.select", { stack: "panels", child: String(shared("znd.panel.child") || "panel-waits") });
  }

  // keptView and backView are copies of the methods of the same names in the next-move mod, kept the same
  // text (one slot znd.view.before, one rule). A mod cannot call another mod, so each mod holds its copy.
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

  // showCockpit: the body stack shows its child cockpit (the world view covers it). Every way out of
  // the world view goes through it, so Back and a click on a figure land in the terminals.
  showCockpit() {
    run("layout.select", { stack: "body", child: "cockpit" });
  }

  selectDesk(d) {
    setShared(VIEW_SLOT, "world");
    setShared(SEL_SLOT, d.address);
    run("layout.select", { stack: "panels", child: "panel-world" });
    this.focus.focus();
  }

  // openTerminal: the space and the tab, then Terminals, then the focus. pane.focus
  // {terminal} prefers a visible layout terminal block (herdr.d.ts, DOCUMENTED), so
  // Terminals shows first and the keyboard lands in the terminal (R10).
  openTerminal(a) {
    run("space.select", { id: a.space });
    run("tab.select", { id: a.tab });
    this.showCockpit();
    setShared(VIEW_SLOT, "terminals");
    run("layout.select", { stack: "centre", child: "terminals" });
    run("pane.focus", { terminal: a.address });
  }

  // pidsOf: the process ids a terminal may report, the foreground program first, then the
  // terminal's own. Which one equals the pid of agentview:pid:<pid> is not measured yet
  // (run RA, turn RA.2: no agent item existed), so matchPid tries both.
  pidsOf(a) {
    const t = (terminals() || []).find((x) => x.address === a.address);
    if (!t) return [];
    const out = [];
    if (t.foreground && t.foreground.pid != null) out.push(String(t.foreground.pid));
    if (t.pid != null && out.indexOf(String(t.pid)) < 0) out.push(String(t.pid));
    return out;
  }

  // matchPid: the first candidate pid that has an agentview item, else "" (then
  // pickQuestion falls back to the project).
  matchPid(a, items) {
    const list = Array.isArray(items) ? items : [];
    for (const pid of this.pidsOf(a)) {
      if (list.some((i) => i.id === this.rules.agentview_prefix + pid)) return pid;
    }
    return "";
  }

  // deskOf: the desk the floor draws for an agent, and its number in its room.
  deskOf(a) {
    const room = this.floorModel().find((r) => r.id === a.space);
    const i = room ? room.desks.findIndex((d) => d.address === a.address) : -1;
    return { desk: i >= 0 ? room.desks[i] : null, n: i + 1 };
  }

  rejectWords(r) {
    const s = String(r.stderr || "");
    if (/time(d)? ?out/i.test(s)) return this.rules.words.timeout;
    if (/not found|no such file|cannot find|not installed/i.test(s)) return this.rules.words.no_znd;
    return this.rules.words.znd_failed;
  }

  rejectText(r) {
    const line = firstLine(r.stderr);
    return this.rejectWords(r) + (line ? ": " + line : "");
  }

  exitText(r) {
    const tpl = this.rules.exit_text[String(r.code)] || this.rules.exit_text.other;
    return fill(tpl, { stderr: firstLine(r.stderr), code: r.code }).replace(/:\s*$/, "");
  }

  // The answer buttons. The dry run text is the confirm; Confirm runs --yes.
  pressVerdict(a, item, verdictId, cx) {
    const v = this.rules.verdicts.find((x) => x.id === verdictId);
    if (!v) return;
    const seq = ++this.stripSeq;
    const title = fill(v.title, { title: item.title });
    this.strip = { phase: "dry-running", text: "", title: title, id: item.id, addr: a.address, verdict: v.id, ok: true };
    cx.notify();
    cx.spawn(async (cx2) => {
      const r = await zndRun(this.rules.dry_run_argv.map((x) => fill(x, { id: item.id, verdict: v.id })));
      if (seq !== this.stripSeq) return;
      const s = { phase: "result", text: "", title: title, id: item.id, addr: a.address, verdict: v.id, ok: false };
      if (r === null) s.text = this.rules.words.not_run;
      else if (r.rejected) s.text = this.rejectText(r);
      else if (r.code !== 0) s.text = this.exitText(r);
      else {
        s.phase = "dry";
        const plan = cutPlan(r.stdout);
        s.text = plan.text;
        s.seen = plan.seen;
        s.ok = true;
      }
      this.strip = s;
      cx2.notify();
    });
  }

  confirm(cx) {
    if (this.strip.phase !== "dry") return;
    const s = this.strip;
    const seq = ++this.stripSeq;
    this.strip = { phase: "running", text: "", title: s.title, id: s.id, addr: s.addr, verdict: s.verdict, ok: true };
    cx.notify();
    cx.spawn(async (cx2) => {
      const r = await zndRun(withSeen(this.rules.confirm_argv.map((x) => fill(x, { id: s.id, verdict: s.verdict })), s.seen));
      if (seq !== this.stripSeq) return;
      let text;
      if (r === null) text = this.rules.words.not_run;
      else if (r.rejected) text = this.rejectText(r);
      else text = this.exitText(r);
      this.strip = { phase: "result", text: text, title: s.title, id: s.id, addr: s.addr, verdict: s.verdict, ok: r !== null && !r.rejected && r.code === 0 };
      await this.refresh(true);
      cx2.notify();
    });
  }

  cancel(cx) {
    this.stripSeq++;
    this.strip = emptyStrip();
    cx.notify();
  }

  render(cx) {
    this.fhRelease();
    const t = theme();
    if (!this.tokensRead || !this.rules) {
      return v_flex().size_full().bg(t.surface);
    }
    if (!this.tokensOk) {
      const word = this.rules.words.no_colour_file;
      const path = appHome() + "/tokens/znd.json";
      return h_flex().size_full().bg(t.surface).items_center().px(8)
        .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(word + " " + path).child(word + " " + path));
    }
    switch (this.kind) {
      case "mini": return this.renderMini(cx);
      case "inspector": return this.renderInspector(cx);
      case "themes": return this.renderThemes(cx);
      case "skins": return this.renderSkinPanel(cx);
      case "parts": return this.renderParts(cx);
      default: return this.renderFloor(cx);
    }
  }

  // floorModel: the rooms and desks as the floor draws them (also used by the inspector).
  floorModel() {
    return planFloor(spaces() || [], terminals() || [], agents() || [], panes() || [], this.rules.words.no_terminal);
  }

  renderFloor(_cx) {
    const r = this.rules;
    let body;
    // No space open and no demo cast: every scene kind says the room is still there (the check follows the branches).
    const empty = worldIsEmpty(this.floorModel().length, this.demoOn());
    const ws = worldState(this.rules, { loaded: this.state.loaded, reject: this.state.reject, slow: this.state.slow, spaces: empty ? 0 : 1 });
    const wsLine = ws.state === "loading" || ws.state === "error" || ws.state === "partial"
      ? h_flex().id("world-state").h(r.inspector_row_px).flex_none().w_full().min_w(0).overflow_hidden().px(8).items_center()
        .child(div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok(ws.state === "error" ? "warn" : "text_muted")))
          .tooltip(ws.text + (ws.todo ? " | " + ws.todo : "")).child(readingText(ws.text + (ws.todo ? " | " + ws.todo : ""), this.tok("text_muted"), !this.rules.reduced_motion)))
      : null;
    this.stateH = wsLine ? r.inspector_row_px : 0;
    if (this.scene && this.scene.kind === "stage") {
      body = this.renderStage();
    } else if (this.scene && this.scene.kind === "place") {
      body = this.renderPlace();
    } else {
      const rooms = this.floorModel();
      this.stageCounts = stageCounts({ units: rooms });
      const cols = columnsFor(r, rooms.length);
      const rowCount = Math.max(1, Math.ceil(rooms.length / cols));
      this.rowCount = rowCount;
      this.nofarRooms = rooms.length;
      this.stateKeys = this.readStateKeys();
      const gap = r.room.gap;
      // Every room is one cell of the same percent size, so all rooms are equally wide and
      // high and the grid fills the zone from its top left (R2). The gap is cell padding.
      const rows = [];
      for (let i = 0; i < rooms.length; i += cols) {
        const cells = rooms.slice(i, i + cols).map((rm, j) => div().w(100 / cols + "%").h("100%").flex_none().p(gap / 2).child(this.renderRoom(rm, cols, i + j)));
        rows.push(h_flex().w("100%").h(100 / rowCount + "%").flex_none().items_start().children(cells));
      }
      body = v_flex().flex_1().min_h(0).overflow_hidden().p(gap / 2).items_start().children(rows);
    }
    if (empty) body = this.renderEmptyRoom();
    // The bar is the same for every scene and Back sits in one place (rule 14). It is made after the body, which counts.
    const back = this.renderStageBar();
    return v_flex().id("station-root").size_full().on_scroll_wheel(this.sceneWheel(zoomWheelHandler(settings, this.base.zoom, run))).bg(this.tok("surface")).track_focus(this.focus)
      // Ctrl plus wheel zooms the cockpit; the wheel alone zooms the scene, a drag pans it, both only inside the scene body (D6).
      .on_mouse_down("left", (e) => {
        const rect = this.sceneRect(e);
        const inside = rect && e.position && e.position.x >= rect.x && e.position.x <= rect.x + rect.w && e.position.y >= rect.y && e.position.y <= rect.y + rect.h;
        this.dragLast = inside ? { x: e.position.x, y: e.position.y } : null;
      })
      .on_mouse_move((e, cx2) => {
        if (!this.dragLast || e.pressed_button !== "left") { this.dragLast = null; return; }
        const rect = this.sceneRect(e);
        if (!rect) return;
        const next = scenePan(this.sceneOff, [e.position.x - this.dragLast.x, e.position.y - this.dragLast.y], rect, e.position);
        this.dragLast = { x: e.position.x, y: e.position.y };
        if (next[0] !== this.sceneOff[0] || next[1] !== this.sceneOff[1]) { this.sceneOff = next; cx2.notify(); }
      })
      .on_mouse_up("left", () => { this.dragLast = null; })
      // The zone's width tells a room how many wall props fit (fitProps).
      .on_size_change((size, cx) => {
        if (Math.abs(size.width - this.zoneW) >= 1 || Math.abs(size.height - this.zoneH) >= 1) {
          this.zoneW = size.width;
          this.zoneH = size.height;
          cx.notify();
        }
      })
      .on_key_down((e) => { if (e.keystroke === "escape") this.goBack(); })
      .on_mouse_down("back", () => this.goBack())
      // Rule 14: the mouse back button acts anywhere in the window while this view shows.
      .on_window_mouse_up("back", () => this.goBack())
      .child(back)
      .when(!!wsLine, (el) => el.child(wsLine))
      .child(body)
      .child(this.renderScenePicker());
  }

  // sceneWheel: the wheel handler of the world view. Ctrl plus wheel goes to the cockpit zoom (ctrlZoom); the wheel
  // alone zooms the scene, only while the pointer is inside the scene body.
  sceneWheel(ctrlZoom) {
    return (e, cx2) => {
      if (e.modifiers && e.modifiers.control) { ctrlZoom(e, cx2); return; }
      if (!sceneMoves(this.scene)) return;
      const rect = this.sceneRect(e);
      if (!rect || !e.position) return;
      const moved = scenePan([0, 0], [1, 0], rect, e.position);
      if (moved[0] === 0) return;
      this.sceneZoom = sceneZoomStep(this.sceneZoom, e.delta ? e.delta.y : 0, this.rules.scene_zoom.min, this.rules.scene_zoom.max);
      cx2.notify();
    };
  }

  // sceneRect: the scene body in window pixels from a mouse or wheel event of the root: the root less the Back row
  // (or the top bar of a stage scene). null while the event has no bounds.
  sceneRect(e) {
    const b = e.bounds;
    if (!b) return null;
    const top = this.worldBar().h + this.stateH;
    return { x: b.x, y: b.y + top, w: b.width, h: b.height - top - this.pickerH() };
  }

  // renderEmptyRoom: no space is open. The sentence says the room is still there, with empty desks under it.
  renderEmptyRoom() {
    const r = this.rules;
    const desks = [0, 1, 2, 3].map((i) => div().id("empty-desk-" + i).w(DESK_W).h(DESK_H).flex_none().rounded(this.rad(4)).border_1().border_color(this.tok("surface_raised")).bg(this.tok("surface")));
    return v_flex().flex_1().min_h(0).items_center().justify_center().gap(12)
      .child(div().h(ROW_H + 4).flex_none().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text_muted"))).child(r.words.world_empty))
      .child(h_flex().flex_none().gap(8).children(desks));
  }

  // pickerH: the height of the scene buttons: one row, or more when the window is too narrow for all of them (the host
  // cannot measure text, so the width of a button is estimated from its words).
  pickerH() {
    return pickerRows(this.themes.map((t) => t.title), this.zoneW) * (this.rules.scene_picker_px - 4) + 4;
  }

  // renderScenePicker: the foot of the world view, one button per scene of scenes/index.json; the scene in use is
  // the main button. A click applies it at once, as the Theme gallery does.
  renderScenePicker() {
    const r = this.rules;
    const current = String(shared(SCENE_SLOT) || SCENE_DEFAULT);
    const buttons = this.themes.map((t) => this.button("pick-" + t.name, t.title, (e, cx2) => { this.resetScene(); this.pickScene(t.name, cx2); }, true, "", t.name === current));
    return h_flex().id("scene-picker").h(this.pickerH()).flex_none().px(8).py(6).gap(8).flex_wrap().items_center().overflow_hidden().bg(this.tok("surface_raised"))
      .child(div().flex_none().when(true, (el) => textMono(el, this.rules.style, 11, this.tok("text_muted"))).child(r.words.scene_picker_label))
      .children(buttons);
  }

  // demoOn: the demo cast draws in place of the real one, only for a place scene. It is a shared
  // value, so it is gone after a Herdr restart; nothing of it is written to a file.
  demoOn() {
    if (!this.scene || (this.scene.kind !== "place" && this.scene.kind !== "stage")) return false;
    const m = String(shared(DEMO_SLOT) || "").match(/^on (\d+)(?: [a-z0-9-]+)?$/);
    return !!m && Date.now() - Number(m[1]) < DEMO_TTL_MS;
  }

  // demoCast: the cast name a stage demo shows ("on <ms> <cast>"); no name means the artboard cast.
  demoCast() {
    const m = String(shared(DEMO_SLOT) || "").match(/^on \d+ ([a-z0-9-]+)$/);
    return m ? m[1] : "artboard";
  }

  // The flag is the shared value, so every Station copy sees it change (a module variable is one per
  // copy, SE.7 finding 1). Herdr may save shared values, so the word carries its time and the demo
  // ends after DEMO_TTL_MS: a restart later than that finds it off. Nothing is written to a file.
  // Each call writes a new word, since SE.5 measured that an unchanged value does not wake the copies.
  // A stage scene reads a cast name after the stamp; with no cast the word is the one of a place scene.
  toggleDemo(on, cast) {
    demoStamp = Math.max(Date.now(), demoStamp + 1);
    setShared(DEMO_SLOT, (on ? "on " : "off ") + demoStamp + (on && cast && cast !== "artboard" ? " " + cast : ""));
  }

  // sceneFromProp: props.scene sets the shared value znd.scene when that scene folder exists (it has a
  // scene.json), listed in index.json or not. The saved scene setting is not touched.
  async sceneFromProp(name) {
    if (!SCENE_NAME.test(name)) return;
    if (await readJson(appHome() + "/scenes/" + name + "/scene.json")) setShared(SCENE_SLOT, name);
  }

  // demoOffButton: from the demo agents back to the real ones, in the bar of every scene and of the small world.
  demoOffButton(id) {
    return this.button(id, this.rules.place.words.back_to_agents, () => this.toggleDemo(false), true, "", true);
  }

  // pickPlace: the picker button of a scene with a demo cast (the demo preview). It shows the scene with the
  // demo cast (the artboard cast of a stage scene) in the Station view; the saved scene setting is not touched.
  pickPlace(name, cx) {
    setShared(SCENE_SLOT, name);
    this.toggleDemo(true);
    setShared(VIEW_SLOT, "world");
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: "world" });
    cx.notify();
  }

  // placeRooms: one room per space with a desk per terminal, or the demo cast of place.json. A room
  // holds at most placeMaxDesks desks; over that the last slot is "plus n more" (agents that need
  // you keep a slot first, pickVisible). A space with no terminal keeps its room and has no desk.
  placeRooms() {
    const r = this.rules;
    const pr = r.place;
    const w = r.words;
    const now = Date.now();
    const demo = this.demoOn();
    const rooms = demo
      ? this.scene.data.demo.rooms.map((c) => ({ id: "demo:" + c.name, name: c.name, desks: c.desks.map((d) => ({ address: d.addr, agent: d.agent ? {} : null,
        status: d.agent ? d.status : null, since: d.agent && d.mins ? now - d.mins * 60000 : null, pane_name: d.plate, tabInfo: null, program: null, placeholder: false })) }))
      : this.floorModel();
    const looks = this.scene.data.workers.looks;
    return rooms.map((room) => {
      const real = room.desks.filter((d) => !d.placeholder);
      const vis = pickVisible(real, placeMaxDesks(this.scene.data));
      const need = real.filter((d) => d.status === "blocked").length;
      const count = real.length + " " + (real.length === 1 ? w.room_desk : w.room_desks) + (need ? ", " + need + " " + w.room_need_you : "");
      const desks = vis.shown.map((d) => {
        const st = d.agent ? r.states[d.status] || r.states.idle : null;
        // UI rule 17: a needs-you or idle plate says for how long.
        const age = d.status === "blocked" || d.status === "idle" ? fmtAge(r, d.since, now) : "";
        const word = st ? st.word + (age ? " " + age : "") : pr.words.no_agent;
        const n = real.indexOf(d) + 1;
        const name = deskName(d, w.no_name);
        return { address: d.address, ref: d, plate: name, agent: !!d.agent, status: d.status, look: figureIndex(d.address, looks),
          ageS: d.since != null ? Math.max(0, (now - d.since) / 1000) : 0, word: word, tok: st ? st.colour : "text_muted",
          tip: name + " / " + w.desk_hover + " " + n + " / " + word + (demo ? " / " + pr.words.demo_hover : "") };
      });
      const hiddenNames = vis.hidden.map((d) => deskName(d, w.no_name) + (d.status === "blocked" ? " (" + w.room_need_you + ")" : "")).join(", ");
      return { id: room.id, name: room.name, room: placeRoomFor(this.scene.data, desks.length + (vis.hidden.length ? 1 : 0)), desks: desks, hidden: vis.hidden,
        hiddenNames: hiddenNames, boardText: fill(pr.words.board_count, { name: room.name, desks: count }), demo: demo };
    });
  }

  // renderPlace: the whole centre zone is one picture. The zone's size comes from on_size_change.
  renderPlace() {
    const r = this.rules;
    const pr = r.place;
    const root = div().relative().flex_1().min_h(0).overflow_hidden().bg(this.tok("surface"));
    const bodyH = Math.max(0, this.zoneH - this.worldBar().h - this.stateH - this.pickerH());
    if (!(this.zoneW > 0) || !(bodyH > 0)) return root;
    const demo = this.demoOn();
    const zw = this.zoneW * this.sceneZoom;
    const zh = bodyH * this.sceneZoom;
    const layer = div().absolute().left(this.sceneOff[0] + (this.zoneW - zw) / 2).top(this.sceneOff[1] + (bodyH - zh) / 2).w(zw).h(zh);
    try {
      // The demo sets the keys of place.json (demo.keys); night follows the real clock in both.
      const real = this.readStateKeys();
      this.stateKeys = demo ? this.scene.data.demo.keys.concat(real.filter((k) => pr.clock_keys.indexOf(k) >= 0)) : real;
      const t = new Date(this.lastAgentMs > 0 ? this.lastAgentMs : Date.now());
      const hhmm = String(t.getHours()).padStart(2, "0") + ":" + String(t.getMinutes()).padStart(2, "0");
      // Built once per data tick and kept, as a stage is: a redraw with the same key draws the kept items.
      const cabs = this.placeRooms();
      this.stageCounts = stageCounts({ units: cabs.map((c) => ({ desks: c.desks.map((d) => d.ref).concat(c.hidden) })) });
      const key = [this.sceneName, this.tick, Math.round(zw), Math.round(zh), demo ? "demo" : "real", this.flipLite ? "lite" : "", this.stateKeys.join(","), placeCastSig(cabs)].join("|");
      if (!this.placeCache || this.placeCache.key !== key) {
        const t0 = Date.now();
        const fresh = placeBuild(this.scene.data, pr, cabs, zw, zh, { keys: this.stateKeys, demo: demo, hhmm: hhmm,
          backLabel: pr.words.back_to_agents, words: Object.assign({ no_terminal: r.words.no_terminal, nofar_hover: r.words.nofar_hover }, pr.words), gags: r.gags, drop: pr.drop_order, budget: this.flipLite ? Math.floor(pr.image_budget / 2) : pr.image_budget,
          tick: this.tick, nofar: r.nofar });
        this.placeCache = { key: key, built: fresh };
        this.noteBuild(this.sceneName, Date.now() - t0, fresh.images);
      }
      const built = this.placeCache.built;
      for (const it of built.items) {
        const el = this.placeItem(it, built.scale);
        if (el) layer.child(el);
      }
    } catch (e) {
      // The view is never blank: say what failed, in the word file's words (rule 20).
      const why = fill(pr.words.draw_failed, { why: String(e).slice(0, 160) });
      console.log(why);
      return root.child(div().absolute().left(8).top(8).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("warn"))).child(why));
    }
    // The layer joins its parent last: the host consumes an element when it is added (run B44).
    return root.child(layer);
  }

  placeItem(it, s) {
    switch (it.t) {
      case "img": return this.placeImage(it, s);
      case "rect": return div().absolute().left(it.x * s).top(it.y * s).w(it.w * s).h(it.h * s).bg(it.tok ? this.tok(it.tok) : it.col);
      case "text": {
        // A stage text names its design size (px); a place text is sized by its box.
        const px = it.px ? stageTextPx(it.txt, it.w, it.px, s, 0, this.dockDraw) : placeTextPx(it.txt, it.w, it.h, s, this.dockDraw);
        if (!(px > 0)) return null;
        const el = div().absolute().left(it.x * s).top(it.y * s).w(it.w * s).h(it.h * s).flex().items_center().when(!it.left, (e) => e.justify_center()).truncate()
          .when(!!it.pad, (e) => e.px(Math.round(it.pad * s)))
          .when(!!it.id, (e) => e.id(it.id))
          .when(!!it.glide, (e) => e.when(this.motion, (e2) => e2.transition("left", { duration: this.rules.nofar.glide_ms, easing: "linear" })))
          .when(true, (el) => textUi(el, this.rules.style, px, it.tok ? this.tok(it.tok) : it.col)).tooltip(it.tip || it.txt).child(it.txt);
        return it.bold ? el.font_bold() : el;
      }
      // A stage mask: a drawing that takes the colour of a token (the lamp glow, the card, the tick).
      case "mask": return div().id(stageElId(it)).absolute().left(it.x * s).top(it.y * s).w(it.w * s).h(it.h * s)
        .child(svg("scenes/" + this.sceneName + "/" + stagePartFile(this.scene.data, this.scene.data.parts[it.part], this.stageLight)).w(it.w * s).h(it.h * s).text_color(this.tok(it.tint)));
      // A stage bubble: what an agent does, in a rounded box; the box is filled for an agent that needs you.
      case "bubble": {
        const bpx = stageTextPx(it.txt, it.w - 8, it.px, s, 0, this.dockDraw);
        return div().absolute().left(it.x * s).top(it.y * s).w(it.w * s).h(it.h * s).px(4).flex().items_center().justify_center().rounded(Math.round(6 * s))
          .bg(this.tok(it.fill)).border_1().border_color(this.tok(it.line)).truncate().when(bpx > 0, (el) => textUi(el, this.rules.style, bpx, this.tok(it.text))).tooltip(it.tip || it.txt).child(bpx > 0 ? it.txt : "");
      }
      // A stage plate: a sign, a name plate or a chip of the look in use. Its colours are the scene's own
      // (it.fill_col, it.text_col, it.line_col) or a token when the state decides (it.fill_tok and so on).
      case "plate": {
        const ppx = stageTextPx(it.txt, it.w - 8, it.px, s, it.bold ? 0.85 : 0.76, this.dockDraw);
        return div().absolute().left(it.x * s).top(it.y * s).w(it.w * s).h(it.h * s).flex().items_center().justify_center().truncate()
        .when(!!it.id, (e) => e.id(it.id))
        .when(!!it.glide, (e) => e.when(this.motion, (e2) => e2.transition("left", { duration: this.rules.nofar.glide_ms, easing: "linear" })))
        .rounded(Math.round((it.radius || 0) * s)).tooltip(it.tip || it.txt).when(ppx > 0, (el) => textUi(el, this.rules.style, ppx, it.text_tok ? this.tok(it.text_tok) : it.text_col))
        .bg(it.fill_tok ? this.tok(it.fill_tok) : it.fill_col)
        .when(it.line_w > 0, (e) => (it.line_w >= 2 ? e.border_2() : e.border_1()).border_color(it.line_tok ? this.tok(it.line_tok) : it.line_col))
        .when(!!it.bold, (e) => e.font_bold()).child(ppx > 0 ? it.txt : "");
      }
      case "hit": return this.placeHit(it, s);
      // No.Far's line: a small bubble above the robot, glides with it, no click, no focus.
      // In the small world the box takes the size its 10 px words need, centred above the robot, or the line is cut.
      case "say": return div().id(it.id).absolute().when(true, (e) => {
        const w = this.dockDraw ? it.txt.length * 6 + 12 : it.w * s;
        const h = this.dockDraw ? 16 : it.h * s;
        return e.left((it.x + it.w / 2) * s - w / 2).top((it.y + it.h) * s - h).w(w).h(h);
      }).px(3).flex().items_center().rounded(4)
        .bg(this.tok("surface")).border_1().border_color(this.tok("line")).truncate().when(true, (el) => textUi(el, this.rules.style, 10, this.tok("text"))).tooltip(it.txt)
        .when(this.motion, (e) => e.transition("left", { duration: this.rules.nofar.glide_ms, easing: "linear" })).child(it.txt);
      default: return null;
    }
  }

  // placeImage: a part of the kit at its natural size for the scale (a stretched picture is smoothed,
  // SE.1), inside an absolute div (SE.1: a bare absolute image may not draw).
  placeImage(it, s) {
    const p = this.scene.data.parts[it.part];
    const file = (this.scene.data.sets ? stagePartFile(this.scene.data, p, this.stageLight) : String(p.file)).replace("{s}", String(this.dockDraw && this.dockFileScale ? this.dockFileScale : s));
    // A life part (E6) may carry an id and a hover text, glide to its next left (No.Far), or fade in and
    // out by a native loop (the mixer). With motion off a looped part stays hidden.
    const pic = image("scenes/" + this.sceneName + "/" + file).w(it.w * s).h(it.h * s)
      .when(!!it.loop, (e) => e.opacity(0).when(this.motion, (e2) => e2.loop("opacity", { from: it.loop.from, to: it.loop.to, period: it.loop.period, easing: "ease-in-out" })));
    return div().absolute().left(it.x * s).top(it.y * s).w(it.w * s).h(it.h * s)
      .id(it.id || stageElId(it))
      .when(!!it.tip, (e) => e.tooltip(it.tip))
      .when(!!it.glide, (e) => e.when(this.motion, (e2) => e2.transition("left", { duration: this.rules.nofar.glide_ms, easing: "linear" }).transition("top", { duration: this.rules.nofar.glide_ms, easing: "linear" })))
      .child(pic)
      // a kid (No.Far's line) sits inside this box at its own offsets, so it moves with the box
      .when(!!it.kid, (e) => e.child(this.placeItem(it.kid, s)));
  }

  // placeHit: the click area of a desk (selects it), a name board or "plus n more" (shows that
  // space in Terminals with the keyboard in its terminal) and the gate board of the demo (back to
  // the real agents). The five looks of rule 19: at rest, hover, pressed, focus ring, and off. In
  // the demo a desk and a board are off: hover text only, no focus, no click (not your sessions).
  placeHit(it, s) {
    const demo = this.demoOn();
    const on = it.act === "gate" || !demo;
    const el = div().id(it.id).absolute().left(it.x * s).top(it.y * s).w(it.w * s).h(it.h * s).tooltip(it.tip);
    if (!on) return el;
    const selected = it.act === "desk" && shared(SEL_SLOT) === it.address;
    // The dock world (run B48): a click on a figure selects it for the inspector below, a double click opens its
    // terminal; a unit or a gate does nothing there, so the dock stays where it is.
    if (this.dockDraw) {
      // a desk of a place carries the desk of the floor model in its own ref: that one knows its space and tab
      const fig = it.act === "agent" ? it.ref : it.act === "desk" ? (it.ref && it.ref.ref) || it.ref : null;
      if (!fig || !fig.address) return el;
      const dsel = shared(SEL_SLOT) === fig.address;
      return el.border_2().when(dsel, (e) => e.border_color(this.tok("accent"))).track_focus(this.fh(it.id)).tab_index(0)
        .focus((st) => st.border_color(this.tok("text")))
        .hover((st) => st.border_color(this.tok("accent")))
        .on_click((e) => this.dockPick(fig, (e && e.click_count) || 1))
        .on_key_down((e, cx) => {
          if (e.keystroke === "enter") {
            cx.stop_propagation();
            this.dockPick(fig, 2);
          }
        });
    }
    const go = () => {
      if (it.act === "desk") this.selectDesk(it.ref);
      else if (it.act === "agent") this.openTerminal(it.ref);
      else if (it.act === "gate") this.toggleDemo(false);
      else {
        run("space.select", { id: it.space });
        this.showCockpit();
        setShared(VIEW_SLOT, "terminals");
        run("layout.select", { stack: "centre", child: "terminals" });
        focusTerminal();
      }
    };
    return el.border_2().when(selected, (e) => e.border_color(this.tok("accent"))).track_focus(this.fh(it.id)).tab_index(0)
      .focus((st) => st.border_color(this.tok("text")))
      .hover((st) => st.border_color(this.tok("accent")))
      .active((st) => st.border_color(this.tok("text")))
      .on_click(() => go())
      .on_key_down((e, cx) => {
        if (e.keystroke === "enter") {
          cx.stop_propagation();
          go();
        }
      });
  }

  // readStateKeys: the gag keys of the whole Station now (all idle, night, burn high and so on).
  // It also remembers the last time an agent existed, for the door sign.
  readStateKeys() {
    const now = Date.now();
    const list = (agents() || []).map((a) => ({ status: a.status, ageS: a.since != null ? Math.max(0, (now - a.since) / 1000) : 0 }));
    if (list.length) this.lastAgentMs = now;
    const burn = shared("znd.burn.state");
    const tpm = burn && burn.data && burn.data.burn ? Number(burn.data.burn.tokens_per_minute) || 0 : 0;
    const d = new Date(now);
    return stateGagKeys(this.rules.gags, list, tpm, d.getDay(), d.getHours())
      .concat(placeClockKeys(this.rules.gags, list, { month: d.getMonth(), weekday: d.getDay(), hour: d.getHours() }));
  }

  // activeGags: the gags of the scene whose key is on, from the keys of the Station and of one desk.
  activeGags(keys) {
    return this.scene ? this.scene.gags.filter((g) => keys.indexOf(g.when) >= 0) : [];
  }

  // gagLinesFor: the lines No.Far says while a gag with a line is on. They come before its theme lines.
  gagLinesFor(keys) {
    return this.activeGags(keys).filter((g) => g.line).map((g) => g.line);
  }

  renderRoom(room, cols, roomIndex) {
    const r = this.rules;
    // Desks over the room's limit become one "+n more" cell with a hover (F2).
    const vis = pickVisible(room.desks, maxDesksFor(r, cols));
    const desks = vis.shown.map((d) => this.renderDesk(d, room.desks.indexOf(d) + 1));
    if (vis.hidden.length) {
      const more = fill(r.words.more, { n: vis.hidden.length });
      const names = vis.hidden.map((d) => deskName(d, r.words.no_name) + (d.status === "blocked" ? " (" + r.words.room_need_you + ")" : "")).join(", ");
      desks.push(div().w(r.desk.cell_w + 4).h(r.desk.cell_h).flex_none().flex().items_center().justify_center()
        .when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(names).child(more));
    }
    // The plant column is kept only in a wide room with few desks (F3).
    const showPlant = cols <= r.room.plant_max_columns && room.desks.length <= r.room.plant_max_desks;
    const sc = this.scene;
    const wallH = sc ? sc.wall_h : 0;
    const cornerProps = sc ? sc.props.filter((p) => p.zone !== "wall") : [];
    // The room's width in px, from the size of the floor zone (0 until the first size report).
    const roomW = this.zoneW > 0 ? Math.floor(this.zoneW / cols - r.room.gap) : 0;
    // Its height below the bar: the zone less the Back row, split over the rows (0 until the first report).
    const roomH = this.zoneH > 0
      ? Math.floor((this.zoneH - this.worldBar().h - this.stateH - this.pickerH() - r.room.gap) / (this.rowCount || 1)) - r.room.gap - 2 - r.room.bar_px : 0;
    // The bar counts every desk, shown or not (blind check F1).
    // The empty desk of a room with no terminal is not a desk (R5).
    const realDesks = room.desks.filter((d) => !d.placeholder).length;
    const need = room.desks.filter((d) => d.status === "blocked").length;
    const count = realDesks + " " + (realDesks === 1 ? r.words.room_desk : r.words.room_desks) + (need ? ", " + need + " " + r.words.room_need_you : "");
    // The props that fit this room, the gags that are on, the night swap of a wall picture, the
    // props that hum, and No.Far when its strip below the desk rows is free.
    this.nofarRoomW = roomW;
    const keptWall = sc && wallH > 0 ? fitProps(sc.props, roomW) : [];
    const keptCorners = sc && showPlant && cornerProps.length ? fitCorners(cornerProps, roomW, roomH, wallH, room.desks.length, r) : [];
    // No.Far walks only in the lane between the bottom props (F2).
    const lane = nofarLane(keptCorners, roomW);
    if (roomIndex === this.nofar.room) this.nofarLane = lane;
    const gags = this.activeGags(this.stateKeys);
    const gagSwaps = {};
    for (const g of gags) if (g.swap) gagSwaps[g.swap] = g;
    const hum = gags.filter((g) => g.motion === "hum").map((g) => g.at.replace("prop:", ""));
    const propGags = this.renderPropGags(gags, keptWall.concat(keptCorners));
    const zoneGags = this.renderZoneGags(gags);
    const nofarEls = this.renderNoFar(roomIndex, roomW, roomH, wallH, room.desks.length, lane);
    const seams = this.renderFloorSeams(roomW, roomH, wallH);
    // One even floor: the room background. The plant stands in the right corner, and the
    // desk area keeps that column free, so nothing covers a desk (R3).
    return v_flex().w_full().h_full().min_w(0).min_h(0).overflow_hidden().rounded(4)
      .border_1().border_color(this.tok("line")).bg(this.tok("surface_raised"))
      .child(h_flex().h(r.room.bar_px).flex_none().items_center().px(8).border_b_1().border_color(this.tok("line"))
        .child(div().flex_1().min_w(0).truncate().when(true, (el) => textCond(el, this.rules.style, 12, this.tok("text"))).tooltip(room.name).child(room.name))
        .child(div().flex_none().pl(8).when(true, (el) => textMono(el, this.rules.style, 11, need ? this.tok("state_needs_you") : this.tok("text_dim"))).tooltip(count).child(count)))
      .child(div().relative().flex_1().min_h(0).overflow_hidden()
        // The wall strip of the scene sits at the top; the desk area starts below it.
        .when(wallH > 0, (el) => el.child(this.renderWall(roomW, gagSwaps, hum)))
        // Seams in the floor, a second tone drawn as thin lines (F1).
        .when(seams.length > 0, (el) => seams.reduce((e, c) => e.child(c), el))
        // Corner and edge props of the scene follow the plant rule above: only in a wide room
        // with few desks. A room with no scene draws the plant of rules.json.
        .when(showPlant, (el) => (cornerProps.length
          ? keptCorners.reduce((e, p) => e.child(this.placeProp(p, gagSwaps, hum)), el)
          : el.child(this.sprite("plant").absolute().right(4).bottom(4).w(r.room.plant_w).h(r.room.plant_h))))
        .child(h_flex().flex_wrap().gap(r.desk.gap).p(8).pt(8 + wallH).pr(showPlant ? r.room.plant_w + 12 : 8).children(desks))
        // Gag pictures sit above the props they belong to; No.Far walks along the front, last.
        .when(propGags.length > 0, (el) => propGags.reduce((e, c) => e.child(c), el))
        .when(zoneGags.length > 0, (el) => zoneGags.reduce((e, c) => e.child(c), el))
        .when(!!nofarEls, (el) => (nofarEls || []).reduce((e, c) => e.child(c), el)));
  }

  // renderFloorSeams: one thin line every floor_seam px below the wall, in the line colour at low
  // strength. A room with no scene seam or no known size draws none.
  renderFloorSeams(roomW, roomH, wallH) {
    const sc = this.scene;
    const out = [];
    if (!sc || !(sc.floor_seam > 0) || !(roomW > 0) || !(roomH > wallH)) return out;
    for (let x = sc.floor_seam; x < roomW; x += sc.floor_seam) {
      out.push(div().absolute().left(x).top(wallH).w(1).h(roomH - wallH).bg(this.tok("line")).opacity(0.45));
    }
    return out;
  }

  // renderPropGags: the pictures of the gags that are attached to a prop that this room kept
  // (the smoke over the generator, the sign on the crates), placed with gagPos.
  renderPropGags(gags, kept) {
    const out = [];
    for (const g of gags) {
      if (!g.sprite || g.swap || g.at.indexOf("prop:") !== 0) continue;
      const p = kept.find((k) => k.sprite === g.at.slice(5));
      if (!p) continue;
      const pos = gagPos(p, g.dx, g.dy, g.h);
      let el = div().absolute().w(g.w).h(g.h).tooltip(g.hover).child(this.scenePic(g.sprite, g.w, g.h));
      el = pos.x === "left" ? el.left(pos.xv) : el.right(pos.xv);
      out.push(pos.y === "top" ? el.top(pos.yv) : el.bottom(pos.yv));
    }
    return out;
  }

  // renderZoneGags: the gags placed at a zone of the room, as props are (the door sign). A gag
  // with a text adds it under the picture; "{time}" is the last time an agent was seen.
  renderZoneGags(gags) {
    const out = [];
    for (const g of gags) {
      if (!g.sprite || g.swap || ZONES.indexOf(g.at) < 0) continue;
      out.push(this.placeProp({ sprite: g.sprite, w: g.w, h: g.h, zone: g.at, dx: g.dx, dy: g.dy, hover: g.hover }));
      if (g.text) {
        // The words are always there; the time of the last agent is added once one was seen (F3).
        let label = g.text;
        if (this.lastAgentMs > 0) {
          const t = new Date(this.lastAgentMs);
          const hhmm = String(t.getHours()).padStart(2, "0") + ":" + String(t.getMinutes()).padStart(2, "0");
          label += ", " + fill(this.rules.words.door_since, { time: hhmm });
        }
        out.push(div().absolute().right(g.dx).top(g.dy + g.h + 1).px(3).rounded(2).bg(this.tok("surface")).when(true, (el) => textMono(el, this.rules.style, 10, this.tok("text_muted"))).tooltip(g.hover + " (" + label + ")").child(label));
      }
    }
    return out;
  }

  // renderNoFar: the robot and its line, drawn in the room it walks in now, along the front below
  // the desk rows. When the strip below the rows (and the line above the robot) does not fit, it is
  // not drawn in that room. It has no id, click or focus: it is never selected and never counted.
  renderNoFar(roomIndex, roomW, roomH, wallH, deskCount, lane) {
    const r = this.rules;
    const nf = this.scene ? this.scene.nofar : null;
    if (!nf || roomIndex !== this.nofar.room || !(roomW > 0) || !(roomH > 0)) return null;
    if (deskBottom(roomW, wallH, deskCount, r) + nf.h + 4 + NOFAR_LINE_H > roomH) return null;
    const l = lane || { x0: 0, x1: roomW };
    // Two robot widths is the least lane that counts; with less, the props fill the front.
    if (l.x1 - l.x0 < 2 * nf.w) return null;
    const x = Math.max(l.x0, Math.min(this.nofar.x, l.x1 - nf.w));
    const glide = (el) => el.when(this.motion, (e) => e.transition("left", { duration: r.nofar.glide_ms, easing: "linear" }));
    const out = [glide(div().absolute().left(x).bottom(4).w(nf.w).h(nf.h).tooltip(r.words.nofar_hover)
      .child(this.scenePic(nf.frames[this.tick % 2], nf.w, nf.h)))];
    const gagLines = this.gagLinesFor(this.stateKeys);
    const pool = gagLines.length ? gagLines : r.nofar.fixed_lines.concat(nf.lines);
    const say = nofarSay(this.tick, nf.say_every, r.nofar.say_ticks, pool);
    if (say) {
      const w = Math.min(roomW, say.length * 6 + 12);
      const bx = Math.max(0, Math.min(x, roomW - w));
      out.push(glide(div().absolute().left(bx).bottom(nf.h + 6).w(w).h(NOFAR_LINE_H - 4).px(5).flex().items_center().rounded(4)
        .bg(this.tok("surface")).border_1().border_color(this.tok("line")).truncate().when(true, (el) => textUi(el, this.rules.style, 10, this.tok("text")))
        .tooltip(say).child(say)));
    }
    return out;
  }

  // renderWall: the wall strip of a room, a row of wall tiles and the wall props that fit
  // the room's width, in priority order (fitProps). A room with no known width draws no prop.
  renderWall(roomW, gagSwaps, hum) {
    const sc = this.scene;
    const n = Math.ceil((roomW || 800) / sc.wall_tile_w) + 1;
    const tiles = [];
    for (let i = 0; i < n; i++) tiles.push(this.scenePic(sc.wall, sc.wall_tile_w, sc.wall_h).flex_none());
    const strip = div().absolute().left(0).top(0).w_full().h(sc.wall_h).overflow_hidden()
      .child(h_flex().h(sc.wall_h).flex_none().children(tiles));
    for (const p of fitProps(sc.props, roomW)) strip.child(this.placeProp(p, gagSwaps, hum));
    return strip;
  }

  // placeProp: one prop at its zone, offset by dx and dy, with its hover text. A picture is
  // drawn at the size of its file. swaps names a picture a gag puts in its place (the night
  // window); hum lists the pictures that shake a pixel while every desk works (the generator).
  placeProp(p, swaps, hum) {
    const swap = swaps && swaps[p.sprite] ? swaps[p.sprite] : null;
    const pic = swap ? swap.sprite : p.sprite;
    const shake = !!hum && hum.indexOf(p.sprite) >= 0 && (p.zone === "corner_bl" || p.zone === "front" || p.zone === "wall");
    const el = div().absolute().w(p.w).h(p.h).tooltip(swap && swap.hover ? swap.hover : p.hover).child(this.scenePic(pic, p.w, p.h))
      .when(this.motion && shake, (e) => e.loop("left", { from: p.dx, to: p.dx + 1, period: 160, easing: "ease-in-out" }));
    switch (p.zone) {
      case "corner_tr": case "edge_right": return el.right(p.dx).top(p.dy);
      case "corner_bl": case "front": return el.left(p.dx).bottom(p.dy);
      case "corner_br": return el.right(p.dx).bottom(p.dy);
      default: return el.left(p.dx).top(p.dy);
    }
  }

  // renderGagsOnDesk: the gags of one desk (the mug, the sign, the cobweb, the lamp) as pictures on
  // top of its cell. The keys come from the desk's state and age and from the whole Station.
  renderGagsOnDesk(cell, d) {
    if (!this.scene) return;
    const ageS = d.since != null ? Math.max(0, (Date.now() - d.since) / 1000) : 0;
    const keys = deskGagKeys(this.rules.gags, d.status, ageS).concat(this.stateKeys);
    for (const g of this.activeGags(keys)) {
      if (!g.sprite || (g.at !== "desk" && g.at !== "bubble")) continue;
      if (g.at === "bubble" && d.status !== "blocked") continue;
      const left = g.dx + (g.at === "bubble" ? 50 : 0);
      const top = g.dy + (g.at === "bubble" ? 2 : 0);
      cell.child(div().absolute().left(left).top(top).w(g.w).h(g.h).tooltip(g.hover).child(this.scenePic(g.sprite, g.w, g.h)));
    }
  }

  // renderDesk: the desk sprite with its agent, the state mark and the name under it.
  // The state differs by shape (sprite, bubble, check), word and colour (rule 15). A click
  // or Enter selects the desk; the selection is a border colour, so no desk changes size.
  renderDesk(d, n) {
    const r = this.rules;
    // A desk with no agent is an empty desk: the desk sprite, dim, no figure, no state word.
    const st = d.agent ? r.states[d.status] || r.states.idle : null;
    const name = deskName(d, r.words.no_name);
    // A title that only repeats the desk name adds nothing (F13).
    const title = d.title && d.title !== name ? d.title : "";
    const colour = st ? this.tok(st.colour) : this.tok("text_dim");
    const age = d.status === "blocked" ? fmtAge(r, d.since, Date.now()) : "";
    const word = st ? st.word + (age ? " " + age : "") : "";
    const selected = shared(SEL_SLOT) === d.address;
    const cell = div().relative().w(r.desk.cell_w).h(r.desk.cell_h).flex_none();
    cell.child(this.sprite(st ? "desk" : "desk_empty").absolute().left(4).top(38).w(DESK_W).h(DESK_H).opacity(st ? 1 : 0.4));
    if (st) cell.child(this.sprite(st.sprite, d.address).absolute().left(16).top(6).w(34).h(53));
    if (st && st.motion === "working") {
      cell.child(this.sprite("agent_working_2", d.address).absolute().left(16).top(6).w(34).h(53).opacity(0)
        .when(this.motion, (el) => el.loop("opacity", { from: 0, to: 1, period: r.motion.working_ms, easing: "linear" })));
      cell.child(this.sprite("monitor_glow").absolute().left(50).top(44).w(20).h(20).opacity(0.3)
        .when(this.motion, (el) => el.loop("opacity", { from: 0.2, to: 0.9, period: r.motion.working_ms, easing: "ease-in-out" })));
    }
    if (st && st.motion === "blocked") {
      cell.child(this.sprite("bubble").absolute().left(50).top(2).w(24).h(24)
        .when(this.motion, (el) => el.loop("opacity", { from: 0.55, to: 1, period: r.motion.blocked_ms, easing: "ease-in-out" })));
    }
    if (d.status === "done") {
      cell.child(div().absolute().left(52).top(6).w(16).h(16).rounded_full().bg(colour).flex().items_center().justify_center()
        .when(true, (el) => textUi(el, this.rules.style, 11, this.tok("accent_text"))).child(String.fromCharCode(10003)));
    }
    if (st) this.renderGagsOnDesk(cell, d);
    const id = "desk-" + d.address;
    // One fixed height for every desk (rule 6): the sprite cell, three text rows, the border.
    // A desk with no title of its own has no empty row (C3); its state word moves up.
    return v_flex().id(id).w(r.desk.cell_w + 4).h(r.desk.cell_h + 3 * ROW_H + 4).flex_none().rounded(4).border_2()
      .border_color(selected ? this.tok("accent") : this.tok("surface_raised"))
      .bg(selected ? this.tok("surface_selected") : this.tok("surface_raised"))
      .track_focus(this.fh(id)).tab_index(0)
      .focus((s) => s.border_color(this.tok("text")))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .tooltip(name + (d.placeholder ? "" : " / " + r.words.desk_hover + " " + n + (word ? " / " + word : "")))
      .on_click(() => this.selectDesk(d))
      .on_key_down((e, cx) => {
        if (e.keystroke === "enter") {
          cx.stop_propagation();
          this.selectDesk(d);
        }
      })
      .child(cell)
      .child(div().w(r.desk.cell_w).h(ROW_H).truncate().when(true, (el) => textCond(el, this.rules.style, 12, this.tok(st ? "text" : "text_dim"))).child(name))
      .when(!!title, (el) => el.child(div().w(r.desk.cell_w).h(ROW_H).truncate().when(true, (el) => textUi(el, this.rules.style, 11, this.tok("text_muted"))).tooltip(title).child(title)))
      .child(div().w(r.desk.cell_w).h(ROW_H).truncate().when(true, (el) => textMono(el, this.rules.style, 11, colour)).child(word));
  }

  // goBackThemes: back to the view that was showing before the Theme button, else Terminals.
  goBackThemes() {
    let child = String(shared("znd.view.before") || "terminals");
    if (child === "themes") child = "terminals";
    setShared(VIEW_SLOT, child);
    this.resetScene();
    this.showCockpit();
    run("layout.select", { stack: "centre", child: child });
    this.restorePanel();
    if (child === "terminals") focusTerminal();
  }

  // pickScene: one click applies the scene at once (the shared value every Station copy reads)
  // and saves it through znd. No confirm: a look is undone with one more click. When znd cannot
  // save it, the scene still changes and the picker says so.
  async pickScene(name, cx) {
    setShared(SCENE_SLOT, name);
    this.themeNote = "";
    const r = await zndRun(this.rules.scene_set_argv.map((x) => fill(x, { name: name })));
    if (r && (r.rejected || r.code !== 0)) this.themeNote = this.rules.words.scene_not_saved;
    cx.notify();
  }

  // setAppearance: Herdr shows the light or the dark half of a theme by its appearance (the key
  // appearance of settings.json, live; DOCUMENTED in the app home AGENTS.md). Nothing is written
  // while herdr-app check loads the mod, or when Herdr already shows the wanted appearance
  // (settings().dark). Only that one key changes; the text read is the expected text of the
  // write, so a file that changed in between is refused. A failure leaves a note under Skins.
  async setAppearance(light) {
    if (checking()) return;
    try {
      const dark = settings().dark;
      if (typeof dark === "boolean" && dark === !light) return;
      const path = appHome() + "/settings.json";
      const raw = await readTextFile(path);
      const obj = raw == null ? {} : JSON.parse(raw);
      if (!obj || typeof obj !== "object" || Array.isArray(obj)) throw new Error("settings.json is not an object");
      obj.appearance = light ? "light" : "dark";
      await writeTextFile(path, JSON.stringify(obj, null, 2), raw);
    } catch (e) {
      console.log("appearance not set: " + e);
      this.skinNote = this.rules.words.skin_appearance_not_set;
    }
  }

  // applySkinBackground: the window background of a skin (token entry `background`: a gradient of two colours, or an
  // image under the app home) goes on the root node of the shown layout through layout.set. A skin with no
  // background writes the name "canvas" back, which is what the shipped layout holds, so the theme colour shows again.
  // layout.set on a shipped layout takes click and look fields only (herdr.d.ts); background is one of them.
  applySkinBackground(name) {
    if (checking()) return;
    try {
      const entry = (this.skins || {})[name] || {};
      const tree = layout();
      if (!tree || typeof tree !== "object") return;
      tree.background = entry.background ? entry.background : "canvas";
      run("layout.set", { layout: tree });
    } catch (e) {
      console.log("background not set: " + e);
    }
  }

  // pickSkin: one click applies the skin in Herdr at once (unless Herdr opted out), saves the
  // name through znd and writes skin-current.json. No confirm: a look is undone with one more
  // click. When znd cannot save it, the skin still changes and the picker says so.
  async pickSkin(name, cx) {
    const w = this.rules.words;
    this.skinNote = "";
    this.skinCurrent = name;
    if (this.skinFollow !== "opt_out") {
      try {
        run("app.theme", { name: name });
      } catch (e) {
        this.skinNote = fill(w.skin_unreadable, { name: name });
      }
      // E8: a light theme shows only under a light appearance, so the pick sets the appearance too.
      const card = this.skinList.find((x) => x.name === name);
      if (card) await this.setAppearance(!!card.light);
      this.applySkinBackground(name);
    }
    await this.writeSkinCurrent(name);
    const r = await zndRun(this.rules.skin_set_argv.map((x) => fill(x, { name: name })));
    if (r && (r.rejected || r.code !== 0)) this.skinNote = w.skin_not_saved;
    cx.notify();
  }

  // renderSkins: the section Skins of the picker. One card per theme: a swatch drawn with that
  // theme's own colours (surface, text, accent, the four states), its name, the word light or
  // dark, and the current one marked. Every card has one fixed size (rule 6).
  renderSkins(cx) {
    const r = this.rules;
    const w = r.words;
    const cards = skinCards(this.skinList, this.skinCurrent, r.skin_znd_first, r.skin_swatch).map((c) => {
      const id = "skin-" + c.name;
      const label = this.skinLabel(c.name);
      const word = c.light ? w.skin_light : w.skin_dark;
      const chip = (col) => div().w(SKIN_CHIP_W).h(SKIN_CHIP_H).flex_none().rounded(this.rad(2)).when(!!col, (el) => el.bg(col));
      const swatch = v_flex().w(SKIN_W - 16).h(SKIN_SWATCH_H).flex_none().rounded(this.rad(3)).p(6).gap(4).bg(c.swatch[0] || this.tok("surface_raised"))
        .child(div().h(ROW_H).flex_none().truncate().when(true, (el) => textUi(el, this.rules.style, 12, c.swatch[1] || this.tok("text"))).child("Aa " + label))
        .child(h_flex().h(SKIN_CHIP_H).flex_none().gap(3).children(c.swatch.slice(2).map(chip)));
      return v_flex().id(id).w(SKIN_W).h(SKIN_H).flex_none().rounded(this.rad(4)).border_2().p(6).gap(4)
        .border_color(c.current ? this.tok("accent") : this.tok("surface_raised"))
        .bg(c.current ? this.tok("surface_selected") : this.tok("surface_raised"))
        .track_focus(this.fh(id)).tab_index(0)
        .focus((s) => s.border_color(this.tok("text")))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .active((s) => s.bg(this.tok("surface_selected")))
        .tooltip(label + ", " + word)
        .on_click((e, cx2) => this.pickSkin(c.name, cx2))
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter") {
            cx2.stop_propagation();
            this.pickSkin(c.name, cx2);
          }
        })
        .child(swatch)
        .child(h_flex().h(ROW_H + 2).flex_none().items_center().gap(6)
          .child(div().flex_1().min_w(0).truncate().when(true, (el) => textCond(el, this.rules.style, 12, this.tok("text"))).child(label))
          .child(div().flex_none().when(true, (el) => textMono(el, this.rules.style, 11, this.tok("text_muted"))).child(word))
          .when(c.current, (el) => el.child(div().flex_none().when(true, (el) => textMono(el, this.rules.style, 11, this.tok("accent"))).child(w.skin_current))));
    });
    return v_flex().flex_none().gap(4)
      .when(this.skinFollow === "opt_out", (el) => el.child(div().h(ROW_H).flex_none().truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(w.skin_herdr_keeps).child(w.skin_herdr_keeps)))
      .child(div().h(ROW_H).flex_none().truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(w.skin_light_note).child(w.skin_light_note))
      .child(h_flex().flex_wrap().gap(8).children(cards));
  }

  // loadParts: the data of the view "parts". It reads the stage file of the scene named by props.scene
  // (else the saved scene) and the tint token of each mask part. A scene that is not a stage scene
  // leaves partsNone set. Nothing is written.
  async loadParts() {
    const want = String(this.propScene || shared(SCENE_SLOT) || SCENE_DEFAULT);
    this.partsScene = want;
    this.partsData = null;
    this.partsNone = true;
    this.partsTint = {};
    if (SCENE_NAME.test(want)) {
      const sc = await readJson(appHome() + "/scenes/" + want + "/scene.json");
      if (sc && sc.kind === "stage") {
        const st = await readJson(appHome() + "/scenes/" + want + "/" + String(sc.stage || "stage.json"));
        if (st && st.schema === 0 && st.kind === "stage" && st.parts) {
          const walk = (v) => {
            if (Array.isArray(v)) v.forEach(walk);
            else if (v && typeof v === "object") {
              if (typeof v.part === "string" && typeof v.tint === "string") this.partsTint[v.part] = v.tint;
              Object.keys(v).forEach((k) => walk(v[k]));
            }
          };
          walk(st);
          this.partsData = st;
          this.partsNone = false;
        }
      }
    }
    this.partsLoaded = true;
  }

  // renderParts: the view "parts", for look turns in a probe pane (never in the layout). It reads only
  // stage.json (loadParts) and draws every part of the stage scene in one cell with its name, sorted
  // by name, the masks tinted with their token. The cell size is the largest 4 by 3 cell that lets all
  // cells fit the pane, so one shot shows every part.
  renderParts(_cx) {
    // Only the data loadParts took from stage.json is drawn here; no file is read or written.
    const root = v_flex().id("parts-root").size_full().bg(this.tok("surface")).p(8).gap(6)
      .on_size_change((size, cx) => {
        if (Math.abs(size.width - this.zoneW) >= 1 || Math.abs(size.height - this.zoneH) >= 1) {
          this.zoneW = size.width;
          this.zoneH = size.height;
          cx.notify();
        }
      });
    if (!this.partsLoaded) return root.child(div().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).child(readingText(fill(this.rules.words.loading, { source: "the scene parts" }), this.tok("text_muted"), !this.rules.reduced_motion)));
    if (this.partsNone || !this.partsData) {
      return root.child(div().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text_muted"))).child(this.rules.words.parts_not_stage));
    }
    const names = Object.keys(this.partsData.parts).sort();
    const gap = 6;
    const labelH = 16;
    const zw = (this.zoneW > 0 ? this.zoneW : 1000) - 16;
    const zh = (this.zoneH > 0 ? this.zoneH : 600) - 16 - 20 - 6;
    let cw = 80;
    for (let c = 200; c >= 80; c -= 8) {
      const cols = Math.max(1, Math.floor((zw + gap) / (c + gap)));
      const rows = Math.ceil(names.length / cols);
      if (rows * (Math.round(c * 0.75) + labelH + gap) - gap <= zh) { cw = c; break; }
    }
    const ch = Math.round(cw * 0.75) + labelH;
    const cells = names.map((name) => {
      const p = this.partsData.parts[name];
      const s = Math.min((cw - 8) / p.w, (ch - labelH - 6) / p.h, 4);
      const pw = Math.max(1, Math.round(p.w * s));
      const ph = Math.max(1, Math.round(p.h * s));
      const path = "scenes/" + this.partsScene + "/" + stagePartFile(this.partsData, p, this.propLight);
      const tint = this.partsTint[name];
      const pic = p.mask ? svg(path).w(pw).h(ph).text_color(this.tok(tint || "text")) : image(path).w(pw).h(ph);
      return v_flex().id("part-" + name).w(cw).h(ch).flex_none().rounded(4).border_1().border_color(this.tok("line")).overflow_hidden()
        .tooltip(name + ", " + p.w + " by " + p.h + (p.mask ? ", mask" + (tint ? " " + tint : "") : ""))
        .child(div().w("100%").h(ch - labelH).flex().items_center().justify_center().child(pic))
        .child(div().w("100%").h(labelH).px(4).truncate().when(true, (el) => textMono(el, this.rules.style, 10, this.tok("text_muted"))).child(name));
    });
    return root
      .child(div().h(20).flex_none().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text"))).child(fill(this.rules.words.parts_count, { n: String(names.length) }) + ", " + String(this.partsData.title || this.partsScene)))
      .child(h_flex().flex_wrap().gap(gap).children(cells));
  }

  // themeModel: the gallery model of the Theme view and the Skins panel: the four ZND skins and the scenes.
  themeModel() {
    const r = this.rules;
    const labels = {};
    Object.keys(this.skins || {}).forEach((k) => { labels[k] = this.skins[k].label || k; });
    const current = String(shared(SCENE_SLOT) || SCENE_DEFAULT);
    return themeCards(this.skinList, this.skinCurrent, this.themes.map((t) => t.name), current, r.skin_znd_first, labels);
  }

  // miniCockpit: a small drawing of the cockpit in one skin's own colours: banner, units strip, centre rows, rail,
  // dock and burn line. c holds the colours of the theme file; a missing one falls back to the shown skin's token.
  miniCockpit(c, w, h) {
    const col = (k, fb) => (c && c[k]) || this.tok(fb);
    const canvas = col("canvas", "surface");
    const chrome = col("chrome", "surface_raised");
    const raised = col("raised", "surface_raised");
    const accent = col("accent", "accent");
    const blocks = (n, bg, ww) => Array.from({ length: n }, (_, i) => div().h(5).w(ww).flex_none().rounded(1).bg(i === 0 ? accent : bg));
    return v_flex().w(w).h(h).flex_none().rounded(this.rad(3)).overflow_hidden().bg(canvas)
      .child(div().h(9).flex_none().bg(chrome).child(div().w(30).h(3).mt(3).ml(4).rounded(1).bg(accent)))
      .child(h_flex().flex_1().min_h(0)
        .child(v_flex().w(34).flex_none().p(3).gap(3).bg(chrome).children(blocks(3, raised, 26)))
        .child(v_flex().flex_1().min_w(0).p(4).gap(3).children(blocks(5, col("surface", "surface"), w - 100)))
        .child(div().w(12).flex_none().bg(chrome))
        .child(div().w(30).flex_none().bg(raised)))
      .child(div().h(7).flex_none().bg(chrome).child(div().w(46).h(3).mt(2).ml(4).rounded(1).bg(col("working", "accent"))));
  }

  // themeSelection: the card the gallery has selected; the skin in use until a card is clicked.
  themeSelection() {
    return this.themeSel || { kind: "skin", name: this.skinCurrent };
  }

  // useSelected: the foot button Use applies the selected card at once, as before.
  useSelected(cx) {
    const sel = this.themeSelection();
    if (sel.kind === "skin") this.pickSkin(sel.name, cx);
    else this.pickScene(sel.name, cx);
  }

  // renderThemes: the view "themes", the gallery (D12). One card per skin with a miniature cockpit in that skin's
  // colours, one card per scene with its preview picture, each with the word "in use" or "ready"; the selected
  // card has an accent outline. Every card has one fixed size (rule 6). The foot holds Use and the demo preview button.
  renderThemes(cx) {
    const r = this.rules;
    const w = r.words;
    const back = h_flex().h(r.inspector_row_px + 4).flex_none().px(8).items_center()
      .child(this.button("back", w.back, () => this.goBackThemes()));
    const model = this.themeModel();
    const ts = themeState(this.rules, { partsLoaded: this.themesLoaded, unreadable: this.themesUnreadable, scenes: model.scenes.length });
    const tsLine = ts.state === "full" ? null
      : h_flex().id("themes-state").h(r.inspector_row_px).flex_none().w_full().min_w(0).overflow_hidden().px(8).items_center()
        .child(div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok(ts.state === "error" ? "warn" : "text_muted")))
          .tooltip(ts.text + (ts.todo ? " | " + ts.todo : "")).child(readingText(ts.text + (ts.todo ? " | " + ts.todo : ""), this.tok("text_muted"), !this.rules.reduced_motion)));
    const sel = this.themeSelection();
    const card = (kind, c, title, tip, art) => {
      const on = sel.kind === kind && sel.name === c.name;
      const id = kind + "-" + c.name;
      return v_flex().id(id).w(THEME_W).h(THEME_H).flex_none().rounded(this.rad(4)).border_2().p(6).gap(4)
        .border_color(on ? this.tok("accent") : this.tok("surface_raised")).bg(this.tok("surface_raised"))
        .track_focus(this.fh(id)).tab_index(0)
        .focus((s2) => s2.border_color(this.tok("text")))
        .hover((s2) => s2.bg(this.tok("surface_hover")))
        .active((s2) => s2.bg(this.tok("surface_selected")))
        .tooltip(tip)
        .on_click((e, cx2) => { this.themeSel = { kind: kind, name: c.name }; cx2.notify(); })
        .on_key_down((e, cx2) => {
          if (e.keystroke === "enter") { cx2.stop_propagation(); this.themeSel = { kind: kind, name: c.name }; cx2.notify(); }
        })
        .child(art)
        .child(h_flex().h(ROW_H + 2).flex_none().items_center().gap(8)
          .child(div().flex_1().min_w(0).truncate().when(true, (el) => textCond(el, this.rules.style, 13, this.tok("text"))).child(title))
          .child(div().flex_none().when(true, (el) => textMono(el, this.rules.style, 11, this.tok(c.word === "in use" ? "accent" : "text_muted"))).child(c.word === "in use" ? w.theme_in_use : w.theme_ready)));
    };
    const skinCards = model.skins.map((c) => card("skin", c, c.label, c.label, this.miniCockpit(c.colors, THEME_W - 16, THEME_ART_H)));
    const sceneCards = model.scenes.map((c) => {
      const t = this.themes.find((x) => x.name === c.name);
      return card("scene", c, t.title, t.blurb || t.title, image(c.image).w(THEME_W - 16).h(THEME_ART_H));
    });
    // The count row under the thin bar: cards still hidden below, counted in card rows (rule: a scrolling section ends with its count).
    const gridRow = (this.base.layout && this.base.layout.grid_row) || 22;
    const more = moreBelow(this.themesScroll, THEME_H + 12);
    const heading = (text) => div().h(ROW_H + 8).flex_none().flex().items_center().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).child(text);
    const selScene = sel.kind === "scene" ? this.themes.find((x) => x.name === sel.name) : null;
    const inUse = sel.kind === "skin" ? sel.name === this.skinCurrent : sel.name === String(shared(SCENE_SLOT) || SCENE_DEFAULT);
    const foot = h_flex().id("themes-foot").h(r.theme_foot_px).flex_none().px(8).gap(8).items_center().bg(this.tok("surface_raised"))
      .child(this.button("theme-use", w.theme_use, (e, cx2) => this.useSelected(cx2), !inUse, w.theme_use_off, true))
      .child(this.button("theme-preview", r.place.words.preview_demo, (e, cx2) => { cx2.stop_propagation(); this.pickPlace(sel.name, cx2); }, !!(selScene && selScene.demo), w.theme_preview_off))
      .child(div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("warn"))).tooltip(this.themeNote || this.skinNote).child(this.themeNote || this.skinNote));
    return v_flex().id("themes-root").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).bg(this.tok("surface")).track_focus(this.focus)
      .on_key_down((e) => { if (e.keystroke === "escape") this.goBackThemes(); })
      .on_mouse_down("back", () => this.goBackThemes())
      // Rule 14: the mouse back button acts anywhere in the window while this view shows.
      .on_window_mouse_up("back", () => this.goBackThemes())
      .child(back)
      .when(!!tsLine, (el) => el.child(tsLine))
      .child(v_flex().id("themes-body").flex_1().min_h(0).px(8).gap(4).overflow_y_scrollbar().track_scroll(this.themesScroll).on_scroll_wheel((e, cx2) => cx2.notify())
        .child(heading(w.skins_title))
        .child(h_flex().flex_wrap().gap(12).children(skinCards))
        .child(div().h(8).flex_none())
        .child(heading(w.themes_title))
        .child(h_flex().flex_wrap().gap(12).children(sceneCards)))
      .when(!!more, (el) => el.child(h_flex().id("themes-more").h(gridRow).flex_none().items_center().px(8).when(true, (el) => textMono(el, this.rules.style, 11, this.tok("text_muted"))).child(more)))
      .child(foot);
  }

  // renderSkinPanel: the compact Theme panel in the dock, the four skins as colour samples. A click applies the skin.
  renderSkinPanel(cx) {
    const r = this.rules;
    const w = r.words;
    const model = this.themeModel();
    const gridRow = (this.base.layout && this.base.layout.grid_row) || 22;
    const rows = model.skins.map((c) => {
      const id = "sample-" + c.name;
      const chip = (k) => div().w(SKIN_CHIP_W).h(SKIN_CHIP_H).flex_none().rounded(this.rad(2)).when(!!c.colors[k], (el) => el.bg(c.colors[k]));
      return h_flex().id(id).h(gridRow).flex_none().px(8).gap(8).items_center().rounded(this.rad(3)).track_focus(this.fh(id)).tab_index(0)
        .hover((s2) => s2.bg(this.tok("surface_hover")))
        .tooltip(c.label)
        .on_click((e, cx2) => this.pickSkin(c.name, cx2))
        .on_key_down((e, cx2) => { if (e.keystroke === "enter") { cx2.stop_propagation(); this.pickSkin(c.name, cx2); } })
        .child(div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text"))).tooltip(c.label).child(c.label))
        .child(h_flex().gap(3).flex_none().children(r.skin_swatch.map(chip)))
        .child(div().flex_none().whitespace_nowrap().when(true, (el) => textMono(el, this.rules.style, 11, this.tok(c.word === "in use" ? "accent" : "text_muted"))).child(c.word === "in use" ? w.theme_in_use : w.theme_ready));
    });
    return v_flex().id("skins-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(4).bg(this.tok("surface_raised"))
      .child(div().h(gridRow).flex_none().when(true, (el) => textMono(el, this.rules.style, 11, this.tok("accent"))).child(String(w.skins_title).toUpperCase()))
      .children(rows)
      .child(div().h(gridRow).flex_none().truncate().when(true, (el) => textUi(el, this.rules.style, 11, this.tok("text_muted"))).child(w.foot_compact));
  }

  // hereText: "2 here, 3 elsewhere": Herdr's own agents, and the open sessions outside Herdr. Without a fresh
  // snapshot of a BurnMon that counts, only "2 here".
  hereText(list) {
    const w = this.rules.words;
    const pids = [];
    for (const t of terminals() || []) pids.push(...this.pidsOf(t));
    const out = elsewhereCount(this.state && this.state.open, pids);
    return fill(w.here, { n: list.length }) + (out === null ? "" : ", " + fill(w.elsewhere, { n: out }));
  }

  // countLine: the counts, the first line of the count block.
  countLine(list) {
    const w = this.rules.words;
    // The demo cast is not your sessions: its counts carry the demo line (rule 20).
    if (this.demoOn()) {
      const demoList = [];
      if (this.scene.kind === "stage") {
        for (const u of this.stageDemoCast(this.demoCast()).units) for (const d of u.desks) if (d.agent) demoList.push({ status: d.status });
      } else {
        const cast = this.scene && this.scene.data && this.scene.data.demo ? this.scene.data.demo.rooms : [];
        for (const c of cast) for (const d of c.desks) if (d.agent) demoList.push({ status: d.status });
      }
      // The demo line leads: a cut at the edge takes the counts, never the warning.
      // Two rows, each short enough for the pane: the warning, then the counts (NR.03, F8).
      return [this.rules.place.words.demo_line, [demoList.length + " " + (demoList.length === 1 ? w.agent : w.agents), demoList.filter((x) => x.status === "working").length + " " + w.working,
        demoList.filter((x) => x.status === "blocked").length + " " + w.need_you, this.buildText()].join("  |  ")];
    }
    const working = list.filter((x) => x.status === "working").length;
    const need = list.filter((x) => x.status === "blocked").length;
    return [[this.hereText(list), working + " " + w.working, need + " " + w.need_you, this.buildText()].join("  |  ")];
  }

  // buildText: the build time and the image count of the scene in use, from the shared value the floor
  // writes after each build (BUILD_SLOT); before the first build it says so.
  buildText() {
    const m = String(shared(BUILD_SLOT) || "").match(/^(\S+) (\d+) (\d+)$/);
    return m ? fill(this.rules.words.build_line, { scene: m[1], ms: m[2], images: m[3] }) : this.rules.words.build_none;
  }

  // noteBuild: writes "<scene> <ms> <images>" to BUILD_SLOT, only when it differs from the last word, and
  // at most once per data tick for the same scene and image count (no write loop, a place scene builds on
  // every render). Nothing is written while herdr-app check loads the mod.
  noteBuild(scene, ms, images) {
    if (checking()) return;
    const word = scene + " " + ms + " " + images;
    if (word === this.buildWord) return;
    if (scene === this.buildScene && images === this.buildImages && this.tick === this.buildTick) return;
    this.buildWord = word;
    this.buildScene = scene;
    this.buildImages = images;
    this.buildTick = this.tick;
    try {
      if (shared(BUILD_SLOT) !== word) setShared(BUILD_SLOT, word);
    } catch (e) {
      console.log("build figures not written: " + e);
    }
  }

  // stageDesk: one terminal of a space as the stage draws it. Its bubble says the agent's own title when it
  // has a useful one, else the state word and the age.
  stageDesk(d, spaceId, now) {
    const r = this.rules;
    const S = this.scene.data;
    const st = d.agent ? r.states[d.status] || r.states.idle : null;
    const age = fmtAge(r, d.since, now);
    const word = st ? st.word + (age ? " " + age : "") : "";
    // ask: the agent's own words for the subtitle of the oldest wait (the whole title, not cut for a sign)
    return { address: d.address, space: spaceId, status: d.agent ? d.status : null, agent: d.agent || null, since: d.agent ? d.since : null,
      text: d.agent ? stageBubbleText(S, d.title, word) : "", ask: d.agent ? stageBubbleText({ sign: { generic: (S.sign || {}).generic, cut: 200, mark: "" } }, d.title, word) : "",
      tip: deskName(d, r.words.no_name) + " / " + (word || r.place.words.no_agent) };
  }

  // stageMeter: the cost figure of the burn line for the meter board, from the shared value the burn mod
  // writes; no value gives the words of the stage file ("not measured").
  stageMeter() {
    const b = shared("znd.burn.state");
    const eur = b && b.data && b.data.burn && b.data.burn.cost ? Number(b.data.burn.cost.eur) : NaN;
    return { value: isFinite(eur) ? "EUR " + eur.toFixed(2) : "", sub: "" };
  }

  // stageRealCast: one unit per Herdr space with a desk per terminal; a space with no terminal has none.
  stageRealCast() {
    const now = Date.now();
    const units = this.floorModel().map((room) => ({ id: room.id, name: room.name,
      desks: room.desks.filter((d) => !d.placeholder).map((d) => this.stageDesk(d, room.id, now)) }));
    return { units: units, order: "agents_first", meter: this.stageMeter() };
  }

  // stageDemoCast: a named cast of the stage file. It reads no session and writes nothing.
  stageDemoCast(name) {
    const S = this.scene.data;
    const c = S.demo[name] || S.demo.artboard;
    const hover = this.rules.place.words.demo_hover;
    const units = c.units.map((u) => ({ id: "demo:" + u.name, name: u.name,
      // the state "empty" is a terminal with no agent (the hat on a crate)
      desks: u.agents.map((a) => ({ address: "demo:" + u.name + ":" + a.slot, slot: a.slot, status: a.state === "empty" ? null : STAGE_FROM_STATE[a.state] || "idle",
        agent: a.state === "empty" ? null : {}, variant: a.variant != null ? a.variant : null, text: a.text, ask: a.text, since: null, tip:u.name + " / " + a.text + " / " + hover })) }));
    return { units: units, order: c.order || "agents_first", meter: c.meter || null };
  }

  // worldBar: the words and the height of the top bar: a stage file carries its own, every other scene takes world_bar.
  worldBar() {
    return (this.scene && this.scene.data && this.scene.data.topbar) || this.rules.world_bar;
  }

  // renderStageBar: the 44 px top bar of every scene, not scaled: the title, the counts and Back (rule 14).
  renderStageBar() {
    const T = this.worldBar();
    const demo = this.demoOn();
    const c = this.stageCounts;
    const title = fill(T.title, { title: String((this.scene && ((this.scene.data && this.scene.data.title) || this.scene.title)) || "").toUpperCase() }) + (demo ? T.demo_title : "");
    // one count line for both places: a scene with counts_words takes the segments of the stage texts (done
    // included), the others keep the plain template
    const counts = (T.counts_words ? stageCountSegments(T, c).map((g) => g.txt).join("") : fill(T.counts, { working: c.working, needs: c.needs, idle: c.idle })) + (demo ? T.demo_counts : "  |  " + this.hereText(agents() || []));
    return v_flex().h(T.h).flex_none()
      .child(h_flex().flex_1().min_h(0).px(12).items_center().gap(12)
        .child(div().flex_1().min_w(0).truncate().when(true, (el) => textCond(el, this.rules.style, 11, this.tok("text_muted"))).tooltip(title).child(title))
        .when(!stageFilmHasCounts(this.scene && this.scene.data, this.stageLight), (el) => el.child(div().flex_none().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_muted"))).child(counts)))
        .when(demo, (el) => el.child(this.demoOffButton("demo-off")))
        .child(this.button("to-dock", this.rules.words.to_dock, () => this.goToDock()))
        .child(this.button("back", T.back, () => this.goBack())))
      .child(div().w("100%").h(1).flex_none().bg(this.tok("line")));
  }

  // renderStage: the whole zone is one drawing. The stage is built once per data tick and kept: the same
  // key (scene, tick, zone, cast, life keys, what the cast shows) draws from the kept items.
  renderStage() {
    const S = this.scene.data;
    const root = div().relative().flex_1().min_h(0).overflow_hidden().bg(this.tok("surface"));
    const bodyH = Math.max(0, this.zoneH - S.topbar.h - this.stateH - this.pickerH());
    if (!(this.zoneW > 0) || !(bodyH > 0)) return root;
    const zw = this.zoneW * this.sceneZoom;
    const zh = bodyH * this.sceneZoom;
    const layer = div().absolute().left(this.sceneOff[0] + (this.zoneW - zw) / 2).top(this.sceneOff[1] + (bodyH - zh) / 2).w(zw).h(zh);
    try {
      const demo = this.demoOn();
      const castName = demo ? this.demoCast() : "real";
      const cast = demo ? this.stageDemoCast(castName) : this.stageRealCast();
      this.stageCounts = stageCounts(cast);
      const life = { any: this.stageCounts.working > 0, all: this.stageCounts.all > 0 && this.stageCounts.working === this.stageCounts.all,
        idle: this.stageCounts.all > 0 && this.stageCounts.idle === this.stageCounts.all };
      const keys = placeKeys(this.readStateKeys(), life);
      this.stateKeys = keys;
      // the look: the slot, then the setting, then the clock; the part files and the paint follow it
      this.stageLight = stagePickLight(S, shared(LIGHT_SLOT), this.sceneLight, keys);
      const castSig = stageCastSig(cast);
      const key = [this.sceneName, this.tick, Math.round(zw), Math.round(zh), castName, keys.join(","), this.stageLight, castSig].join("|");
      if (!this.stageCache || this.stageCache.key !== key) {
        const t0 = Date.now();
        const built = stageBuild(S, cast, zw, zh, { keys: keys, tick: this.tick, say_every: this.rules.place.nofar.say_every,
          nofar: this.rules.nofar, words: this.rules.words, light: this.stageLight });
        this.stageCache = { key: key, built: built };
        this.noteBuild(this.sceneName, Date.now() - t0, built.images);
      }
      const kept = this.stageCache.built;
      for (const it of kept.items) {
        const el = this.placeItem(it, kept.scale);
        if (el) layer.child(el);
      }
    } catch (e) {
      // The view is never blank: say what failed, in the word file's words (rule 20).
      const why = fill(this.rules.place.words.draw_failed, { why: String(e).slice(0, 160) });
      console.log(why);
      return root.child(div().absolute().left(8).top(8).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("warn"))).child(why));
    }
    // The layer joins its parent last: the host consumes an element when it is added (run B44).
    return root.child(layer);
  }

  // sourceLine: where the question text comes from, the second line of the count block (rule 20).
  sourceLine() {
    if (!this.state.loaded) return this.rules.source_words.reading;
    const slow = this.state.slow ? "  |  " + this.state.slow : "";
    if (this.state.source === "snapshot") return this.rules.source_words.snapshot + (this.state.old ? "  |  " + this.rules.words.count_needs_newer : "") + slow;
    if (this.state.source === "foreman") return this.rules.source_words.foreman + slow;
    if (this.state.reject) return this.state.reject;
    return this.rules.source_words.none;
  }

  // dockShows: the small world draws only in the view mini, with the setting Small world on Show and a scene the
  // engine can draw (stage or place). A scene of the old kind rooms has no small world (the block says so).
  dockShows() {
    if (this.kind !== "mini" || this.dockMode === "hide" || !this.scene || !this.scene.data) return false;
    return this.scene.kind === "stage" || this.scene.kind === "place";
  }

  // miniKind: what the block draws below its head row: "stage", "place", "none" (a scene of the old kind rooms) or
  // "" (no scene read yet).
  miniKind() {
    if (!this.scene) return "";
    if (this.scene.data && (this.scene.kind === "stage" || this.scene.kind === "place")) return this.scene.kind;
    return this.scene.kind === "place" || this.scene.kind === "stage" ? "" : "none";
  }

  // applyDockMode: the setting Small world moves the block. Hide takes it out of the layout so the panels get its
  // room, Show brings it back (layout.hide and layout.show of the Herdr guide, P-R3). Nothing while herdr-app check
  // loads the mod.
  applyDockMode() {
    if (checking()) return;
    run(this.dockMode === "hide" ? "layout.hide" : "layout.show", { id: "dock-world" });
  }

  // dockVisible: false only when Herdr says its window is hidden (window()?.visible, DOCUMENTED, row A16).
  dockVisible() {
    const w = window();
    return !(w && w.visible === false);
  }

  // dockTextPx: the font size the small world draws a live text at; 0 means the text is not drawn (under 9 px).
  dockTextPx(it, s) {
    if (it.t === "text") return it.px ? stageTextPx(it.txt, it.w, it.px, s, 0, true) : placeTextPx(it.txt, it.w, it.h, s, true);
    if (it.t === "bubble") return stageTextPx(it.txt, it.w - 8, it.px, s, 0, true);
    if (it.t === "plate") return stageTextPx(it.txt, it.w - 8, it.px, s, it.bold ? 0.85 : 0.76, true);
    return 0;
  }

  // dockItemOk: an item that would be under 1 px in either size is not drawn.
  dockItemOk(it, s) {
    if (it.t === "img" || it.t === "mask") return it.w * s >= 1 && it.h * s >= 1;
    return true;
  }

  // dockCastSig: what the stage shows now, to see whether a redraw is needed.
  dockCastSig() {
    return this.demoOn() ? "demo " + this.demoCast() : stageCastSig(this.stageRealCast());
  }

  // dockKeptPlace: a place scene for the small world, built once per data tick in the dock cache. It is built at the
  // smallest whole scale (1, the files _s1) into a zone of DOCK_PLACE_W by DOCK_PLACE_H px, then drawn with one
  // fractional factor so that zone fits the block. The factor is the draw scale, the whole scale is the file scale
  // (only the files _s1 to _s6 exist). Chosen by lane A, for the gate (P-R1).
  dockKeptPlace(zw, zh) {
    const f = Math.min(zw / DOCK_PLACE_W, zh / DOCK_PLACE_H);
    // The build zone takes the shape of the block, so the ground fills it and the plan sits in the middle.
    const bw = Math.max(DOCK_PLACE_W, Math.floor(zw / f));
    const bh = Math.max(DOCK_PLACE_H, Math.floor(zh / f));
    const P = this.scene.data;
    const pr = this.rules.place;
    const demo = this.demoOn();
    const real = this.readStateKeys();
    const keys = demo ? P.demo.keys.concat(real.filter((k) => pr.clock_keys.indexOf(k) >= 0)) : real;
    this.stateKeys = keys;
    const cabs = this.placeRooms();
    // No room at all (the real cast with no space): nothing to build, an empty picture (the place engine needs a room).
    if (!cabs.length) return { items: [], scale: f, fileScale: 1, images: 0, fits: true };
    const castSig = placeCastSig(cabs);
    const key = [this.sceneName, this.tick, Math.round(zw), Math.round(zh), demo ? "demo" : "real", keys.join(","), castSig].join("|");
    if (!this.dockCache || this.dockCache.key !== key) {
      const t0 = Date.now();
      const t = new Date(this.lastAgentMs > 0 ? this.lastAgentMs : Date.now());
      const hhmm = String(t.getHours()).padStart(2, "0") + ":" + String(t.getMinutes()).padStart(2, "0");
      const r = placeBuildAt(P, pr, cabs, bw, bh, { keys: keys, demo: demo, hhmm: hhmm,
        backLabel: pr.words.back_to_agents, words: Object.assign({ no_terminal: this.rules.words.no_terminal, nofar_hover: this.rules.words.nofar_hover }, pr.words),
        gags: this.rules.gags, drop: pr.drop_order, budget: pr.image_budget, tick: this.tick, nofar: this.rules.nofar }, 1);
      const built = { items: r.items, scale: f, fileScale: r.scale, images: r.images, fits: r.wt * P.tile <= bw && r.ht * P.tile <= bh };
      this.dockCache = { key: key, built: built };
      this.noteBuild(this.sceneName, Date.now() - t0, built.images);
    }
    return this.dockCache.built;
  }

  // dockKept: the small world's picture, built once per data tick and kept in its own cache (this.dockCache), at the
  // block's size with dock set so no text under 9 px is made. A stage uses the key rule of renderStage.
  dockKept(zw, zh) {
    if (this.scene.kind === "place") return this.dockKeptPlace(zw, zh);
    const S = this.scene.data;
    const demo = this.demoOn();
    const castName = demo ? this.demoCast() : "real";
    const cast = demo ? this.stageDemoCast(castName) : this.stageRealCast();
    this.stageCounts = stageCounts(cast);
    const life = { any: this.stageCounts.working > 0, all: this.stageCounts.all > 0 && this.stageCounts.working === this.stageCounts.all,
      idle: this.stageCounts.all > 0 && this.stageCounts.idle === this.stageCounts.all };
    const keys = placeKeys(this.readStateKeys(), life);
    this.stateKeys = keys;
    // the look: the slot, then the setting, then the clock; the part files and the paint follow it
    this.stageLight = stagePickLight(S, shared(LIGHT_SLOT), this.sceneLight, keys);
    const castSig = stageCastSig(cast);
    const key = [this.sceneName, this.tick, Math.round(zw), Math.round(zh), castName, keys.join(","), this.stageLight, castSig].join("|");
    if (!this.dockCache || this.dockCache.key !== key) {
      const t0 = Date.now();
      const built = stageBuild(S, cast, zw, zh, { dock: true, keys: keys, tick: this.tick, say_every: this.rules.place.nofar.say_every,
        nofar: this.rules.nofar, words: this.rules.words, light: this.stageLight });
      this.dockCache = { key: key, built: built };
      this.noteBuild(this.sceneName, Date.now() - t0, built.images);
    }
    return this.dockCache.built;
  }

  // miniAspect: height over width of the scene in use (a place is 16:9).
  miniAspect() {
    return this.scene && this.scene.kind === "stage" && this.scene.data ? this.scene.data.design.h / this.scene.data.design.w : 9 / 16;
  }

  // miniZone: the size of the world under the head row. A place fills the block (its ground reaches every edge); a
  // stage is never higher than its own shape, so its sides are not cut.
  miniZone() {
    const zw = Math.floor(this.zoneW);
    const room = Math.floor(this.zoneH - DOCK_HEAD_H);
    return { zw: zw, zh: this.scene && this.scene.kind === "stage" ? Math.min(Math.round(zw * this.miniAspect()), room) : room };
  }

  // fitDock: the block's height follows its width and scene, asked once per new height, so a wider right pane gives
  // a bigger world.
  fitDock(cx) {
    if (checking() || !this.dockShows() || !(this.zoneW > 0)) return;
    const px = dockBlockH(this.zoneW, this.miniAspect());
    if (px === this.dockPx) return;
    this.dockPx = px;
    cx.spawn(async () => { run("layout.resize", { id: "dock-world", px: px }); });
  }

  // miniStats: what the world draws now, for the tests: the kind, the width of the picture, the block width, the
  // font size of every text drawn and the size of every image drawn.
  miniStats() {
    const kind = this.miniKind();
    const out = { kind: this.dockShows() ? kind : kind === "none" ? "none" : "", items: 0, w: 0, blockW: Math.floor(this.zoneW), texts: [], imgs: [] };
    if (!this.dockShows()) return out;
    const z = this.miniZone();
    if (!(z.zw > 0 && z.zh >= DOCK_MIN_H)) return out;
    const kept = this.dockKept(z.zw, z.zh);
    out.w = z.zw;
    for (const it of kept.items) {
      if (!this.dockItemOk(it, kept.scale)) continue;
      out.items++;
      if (it.t === "text" || it.t === "bubble" || it.t === "plate") {
        const px = this.dockTextPx(it, kept.scale);
        if (px > 0) out.texts.push(px);
      }
      if (it.t === "img" || it.t === "mask") out.imgs.push([Math.floor(it.w * kept.scale), Math.floor(it.h * kept.scale)]);
    }
    return out;
  }

  // writeStatus: the world status for the burn line (run B49): the agent counts, the build figures and the source,
  // as the old dock foot said them. Written to the shared slot znd.world.status only when it changed.
  writeStatus() {
    if (checking() || !this.rules || !this.state) return;
    const lines = this.countLine(agents() || []);
    const parts = lines[lines.length - 1].split("  |  ");
    const status = { agents: parts[0], working: parts[1], need: parts[2], build: parts.slice(3).join("  |  "), source: this.demoOn() ? "" : this.sourceLine() + (this.sceneNote ? "  |  " + this.sceneNote : "") };
    const sig = JSON.stringify(status);
    if (sig === this.statusSig) return;
    this.statusSig = sig;
    setShared("znd.world.status", status);
  }

  // dockStep: one step of the dock timer (every DOCK_TICK_MS). Nothing while Herdr is hidden; the setting every
  // DOCK_MODE_EVERY steps and right after a save on the settings page (a change moves the block);
  // the status for the burn line every step (written on a change);
  // the data every DOCK_DATA_EVERY steps while the world shows; a redraw only when the cast changed. True when the
  // world was stepped.
  async dockStep(cx) {
    if (!this.dockVisible()) return false;
    this.dockSteps++;
    let draw = false;
    const saved = String(shared(SAVED_SLOT) || "");
    if (this.dockSteps % DOCK_MODE_EVERY === 0 || saved !== this.savedDock) {
      this.savedDock = saved;
      const before = this.dockMode;
      this.dockMode = (await this.readSkinSettings()).dock;
      if (this.dockMode !== before) {
        this.applyDockMode();
        draw = true;
      }
    }
    this.writeStatus();
    if (!this.dockShows()) {
      if (draw) cx.notify();
      return false;
    }
    if (this.dockSteps % DOCK_DATA_EVERY === 0 && (await this.tickData())) draw = true;
    const sig = this.dockCastSig();
    if (sig !== this.dockSigSeen) {
      this.dockSigSeen = sig;
      draw = true;
    }
    if (draw) cx.notify();
    return true;
  }

  // dockToCentre: the full world in the centre, the same calls as the rail's World entry (the view before is kept
  // in the one slot znd.view.before); the panel in the dock stays. A second press goes back, as the rail's World does.
  dockToCentre() {
    const now = String(shared(VIEW_SLOT) || "terminals");
    if (now === "world") { this.goToDock(); return; }
    setShared("znd.view.before", now);
    setShared(VIEW_SLOT, "world");
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: "world" });
  }

  // goToDock: back to the view that was open before the centre world, and the panel that was open before World.
  goToDock() {
    this.resetScene();
    const child = this.keptView("world");
    setShared(VIEW_SLOT, child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
    this.restorePanel();
    if (child === "terminals") focusTerminal();
  }

  // dockPick: a click on a figure of the dock world selects its agent for the inspector below (the view stays);
  // a double click (click_count 2) opens its terminal with the keyboard in it (rule of 2026-12-06).
  dockPick(a, clicks) {
    if (!a || !a.address) return;
    this.dockSel = a.address;
    setShared(SEL_SLOT, a.address);
    if (clicks >= 2) this.openTerminal(a);
  }

  // renderMini: the dock-world block: a head row (the scene title left, a quiet Centre button right) and under it the
  // small world of the scene in use, as wide as the block. A scene of the old kind rooms says so in one line.
  renderMini(cx) {
    const r = this.rules;
    const root = v_flex().id("mini-root").size_full().bg(this.tok("surface_raised"))
      .on_size_change((size, cx2) => {
        if (Math.abs(size.width - this.zoneW) >= 1 || Math.abs(size.height - this.zoneH) >= 1) {
          this.zoneW = size.width;
          this.zoneH = size.height;
          cx2.notify();
        }
      });
    this.fitDock(cx);
    const title = this.scene ? this.scene.title || this.sceneName : "";
    root.child(h_flex().h(DOCK_HEAD_H).flex_none().items_center().px(8).gap(8)
      .child(div().id("mini-title").flex_1().min_w(0).truncate().tooltip(title).when(true, (el) => textUi(el, r.style, 12, this.tok("text_muted"))).child(title))
      .when(this.demoOn(), (el) => el.child(this.demoOffButton("dock-demo-off")))
      .child(this.button("dock-centre", r.words.centre, () => this.dockToCentre())));
    const kind = this.miniKind();
    if (kind === "none") {
      return root.child(div().id("mini-none").px(8).py(4).when(true, (el) => textUi(el, r.style, 12, this.tok("text_dim"))).child(r.words.mini_none));
    }
    if (!this.dockShows()) return root;
    const z = this.miniZone();
    if (z.zw > 0 && z.zh >= DOCK_MIN_H) root.child(v_flex().flex_1().min_h(0).justify_center().child(this.renderDockWorld(z.zw, z.zh)));
    return root;
  }

  // renderDockWorld: the picture at the block's size, built once per data tick in its own cache. Text under 9 px and
  // images under 1 px are not drawn; the state colours, the needs-you lamp and the signs' colours always are.
  renderDockWorld(zw, zh) {
    const root = div().id("dock-stage").relative().w(zw).h(zh).flex_none().overflow_hidden().bg(this.tok("surface"));
    const layer = div().absolute().left(0).top(0).w(zw).h(zh);
    try {
      const kept = this.dockKept(zw, zh);
      this.dockDraw = true;
      // The small world draws a place built at a whole scale with one fractional factor: the files follow the whole
      // scale (run B49).
      this.dockFileScale = kept.fileScale || 0;
      try {
        for (const it of kept.items) {
          if (!this.dockItemOk(it, kept.scale)) continue;
          const el = this.placeItem(it, kept.scale);
          if (el) layer.child(el);
        }
      } finally {
        this.dockDraw = false;
      }
    } catch (e) {
      const why = fill(this.rules.place.words.draw_failed, { why: String(e).slice(0, 160) });
      console.log(why);
      return root.child(div().absolute().left(8).top(8).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("warn"))).child(why));
    }
    return root.child(layer);
  }

  renderInspector(_cx) {
    const r = this.rules;
    const row = r.inspector_row_px;
    const list = agents() || [];
    // C2: the desk selection counts only while the Station shows. Elsewhere the block shows
    // the agent that has needed you longest, else the counts.
    // A figure picked in the dock world (run B48) counts too: it is the selection the dock itself wrote.
    const sel = shared(VIEW_SLOT) === "world" || (this.dockSel && shared(SEL_SLOT) === this.dockSel) ? shared(SEL_SLOT) : null;
    const a = sel ? list.find((x) => x.address === sel) : null;
    // A strip of another desk, or of a desk that is gone, goes away with the selection.
    if (this.strip.phase !== "empty" && (!a || this.strip.addr !== a.address)) {
      this.stripSeq++;
      this.strip = emptyStrip();
    }
    const box = v_flex().id("inspector-root").size_full().bg(this.tok("surface_raised")).px(10).py(4)
      .track_focus(this.focus)
      .on_key_down((e, cx) => {
        if (e.keystroke === "escape") this.cancel(cx);
        else if (e.keystroke === "enter") this.confirm(cx);
      });
    if (!a) {
      // No agent selected (nothing, or an empty desk): the block shows the agent that has
      // needed you longest (R9, F4). With nobody waiting, an empty-desk selection keeps the
      // hint and a bare view shows the counts only.
      const longest = longestWaiting(list);
      if (longest) return this.renderLongest(box, longest, row);
      return box
        .when(!!sel, (el) => el.child(div().h(row).flex_none().flex().items_center().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).child(this.rules.words.select_hint)))
        .child(div().flex_1());
    }
    const st = r.states[a.status] || r.states.idle;
    const where = this.deskOf(a);
    const name = where.desk ? deskName(where.desk, r.words.no_name) : r.words.no_name;
    const age = fmtAge(r, a.since, Date.now());
    const kicker = fill(r.words.kicker, { space: a.space_name, n: where.n });
    // The context fill of the unit of this agent, from the meter block of the Burn mod's slot (run B24).
    const sp = (spaces() || []).find((x) => x.id === a.space);
    const burn = shared("znd.burn.state");
    const ctx = unitContext(r, burn && burn.data ? burn.data.meter : null, sp && sp.folder ? sp.folder : a.space_name, Date.now());
    const text = (value, size, token) => fitCell(row, div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, size, this.tok(token))).tooltip(value).child(value));
    return box
      .child(text(kicker, 12, "text_muted"))
      .child(text(name, 13, "text"))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(div().when(true, (el) => textMono(el, this.rules.style, 12, this.tok(st.colour))).child(st.word))
        .when(!!age, (el) => el.child(div().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_dim"))).child(age)))
        .when(!!ctx, (el) => el.child(div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 12, this.tok(ctx.warn ? "warn" : "text_muted"))).tooltip(ctx.tip).child(ctx.text))))
      .child(text(a.title || "", 12, "text_muted"))
      .child(this.strip.phase !== "empty" ? this.renderStrip(row) : this.renderQuestion(a, row))
      .child(div().flex_1());
  }

  // renderLongest: the block of the agent that has needed you longest, when no desk is
  // selected: its name, how long, and Open terminal (R9). It is not a selection.
  renderLongest(box, a, row) {
    const r = this.rules;
    const where = this.deskOf(a);
    const name = where.desk ? deskName(where.desk, r.words.no_name) : r.words.no_name;
    const st = r.states[a.status] || r.states.idle;
    const age = fmtAge(r, a.since, Date.now());
    return box
      .child(fitCell(row, div().flex_1().min_w(0).truncate().when(true, (el) => textCond(el, this.rules.style, 13, this.tok("text"))).tooltip(name).child(name)))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(div().when(true, (el) => textMono(el, this.rules.style, 12, this.tok(st.colour))).child(st.word))
        .when(!!age, (el) => el.child(div().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_dim"))).child(age))))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(this.button("btn-open", r.words.open_terminal, () => this.openTerminal(a))))
      .child(div().flex_1());
  }

  // renderQuestion: three rows. The question belongs to a desk that needs you; any other
  // state shows only Open terminal. Approve and Send back show for a spec gate item only.
  renderQuestion(a, row) {
    const r = this.rules;
    const blocked = a.status === "blocked";
    const q = blocked ? pickQuestion(r, this.state.items, this.matchPid(a, this.state.items), a.space_name) : null;
    const title = !blocked ? "" : q ? q.title : this.rules.words.no_match;
    const detail = q ? q.detail || "" : "";
    const buttons = h_flex().h(row).flex_none().items_center().gap(8);
    if (q && this.isSpecGate(q)) {
      for (const v of r.verdicts) {
        buttons.child(this.button("btn-" + v.id, v.label, (e, cx) => this.pressVerdict(a, q, v.id, cx), true, "", v.id === "approve"));
      }
    }
    buttons.child(this.button("btn-open", r.words.open_terminal, () => this.openTerminal(a)));
    const line = (value, size, token) => fitCell(row, div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, size, this.tok(token))).tooltip(value).child(value));
    return v_flex().h(row * 3).flex_none()
      .child(line(title, 13, "text"))
      .child(line(detail, 12, "text_muted"))
      .child(buttons);
  }

  // renderStrip: the dry run of znd answer, then Confirm and Cancel, in the same three
  // rows as the question, so nothing in the dock moves.
  renderStrip(row) {
    const r = this.rules;
    const s = this.strip;
    const busy = s.phase === "dry-running" || s.phase === "running";
    const shown = busy ? r.words.working_text : s.text;
    return v_flex().h(row * 3).flex_none()
      .child(fitCell(row, div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).tooltip(s.title).child(s.title)))
      .child(fitCell(row, div().flex_1().min_w(0).truncate().when(true, (el) => textUi(el, this.rules.style, 12, s.ok ? this.tok("text_muted") : this.tok("warn"))).tooltip(shown).child(shown)))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(this.button("strip-confirm", "Confirm", (e, cx) => this.confirm(cx), s.phase === "dry", "", true))
        .child(this.button("strip-cancel", "Cancel", (e, cx) => this.cancel(cx))));
  }
}

// pickerRows: how many rows the scene buttons need at this width, filled from the left as the host wraps them.
function pickerRows(titles, width) {
  if (!(width > 0)) return 1;
  let rows = 1;
  let x = 8 + 52;
  for (const t of titles) {
    const w = Math.max(72, String(t).length * 7.2 + 26) + 8;
    if (x + w > width - 8 && x > 8) { rows++; x = 8; }
    x += w;
  }
  return rows;
}

// dockBlockH: the height of the small world's block for its width and the scene's height over width.
function dockBlockH(width, aspect) {
  return Math.max(DOCK_BLOCK_H, Math.min(DOCK_HEAD_H + Math.round(width * aspect), DOCK_BLOCK_MAX));
}

// fitCell (run B47): one text row of the dock. The row is a flex container of fixed height and the width of its
// parent; the text child is flex_1, min_w(0) and truncate, so a long line cuts with an ellipsis and never pushes
// the dock wider.
function fitCell(height, child) {
  return h_flex().h(height).flex_none().w_full().min_w(0).overflow_hidden().items_center().child(child);
}
