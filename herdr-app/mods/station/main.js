// station: the Herdr mod of the Station view. One file, two views chosen by props.view:
// "floor" (the centre stack: a room per Herdr space, a desk per agent, three states told
// apart by sprite, word and colour) and "inspector" (the dock: the selected desk, its
// question and the one action that advances it).
//
// This file only applies rules.json: the words, the column bands, the motion periods, the
// sprite paths and the answer argv live there, the colours in tokens/znd.json. It reads
// agents() and spaces(), which Herdr redraws by itself. The inspector reads the BurnMon
// snapshot (folder watch, else a tick) and falls back to znd waits --json. It writes no
// file and makes no network call. Sprites are PNG files in sprites/ (CC0, see
// THIRD-PARTY.md of the repo).
import { View, div, image } from "gpui-kit";
import { v_flex, h_flex } from "gpui-base";
import { appHome, home, exec, readTextFile, watchFolder, checking, theme, run, props, shared, setShared, agents, spaces, terminals, panes, focused } from "herdr";

const SEL_SLOT = "znd.station.selected";
// The child the centre stack shows, written by every mod that switches it (C2). The
// inspector counts the desk selection only while this reads "station".
const VIEW_SLOT = "znd.view";
const DESK_W = 80;
const DESK_H = 55;
const ROW_H = 16;

function fill(text, values) {
  let out = String(text);
  for (const k of Object.keys(values)) out = out.split("{" + k + "}").join(String(values[k]));
  return out;
}

function firstLine(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0)[0] || "";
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
// shown desks keep their order.
function pickVisible(desks, max) {
  if (desks.length <= max) return { shown: desks, hidden: [] };
  const slots = Math.max(1, max - 1);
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
const SCENE_FALLBACK = "station";
const SCENE_NAME = /^[a-z0-9-]{1,40}$/;
const ZONES = ["wall", "corner_tl", "corner_tr", "corner_bl", "corner_br", "edge_left", "edge_right", "front"];
// The sprite names of rules.json and the keys of a scene's desk.sprites.
const SCENE_KEYS = { desk: "desk", desk_empty: "empty", agent_idle: "idle", agent_working_1: "working", agent_working_2: "working_2",
  agent_needs_you: "needs_you", agent_done: "done", bubble: "bubble_needs_you", monitor_glow: "glow" };
const FIGURE_KEYS = { idle: true, working: true, working_2: true, needs_you: true, done: true };

// normScene reads a parsed scene.json. Unknown fields are ignored; null when the scene
// cannot be drawn (no schema 0, no desk sprites).
function normScene(raw) {
  if (!raw || typeof raw !== "object" || raw.schema !== 0) return null;
  const desk = raw.desk || {};
  if (!desk.sprites || typeof desk.sprites.desk !== "string") return null;
  const room = raw.room || {};
  const props = (Array.isArray(raw.props) ? raw.props : [])
    .filter((p) => p && typeof p.sprite === "string" && ZONES.indexOf(p.zone) >= 0 && p.w > 0 && p.h > 0)
    .map((p) => ({ sprite: p.sprite, w: p.w, h: p.h, zone: p.zone, dx: Number(p.dx) || 0, dy: Number(p.dy) || 0,
      priority: Number(p.priority) || 99, hover: String(p.hover || "") }));
  return {
    name: String(raw.name || ""),
    title: String(raw.title || raw.name || ""),
    wall: typeof room.wall === "string" ? room.wall : "",
    wall_h: Number(room.wall_h) > 0 ? Number(room.wall_h) : 0,
    wall_tile_w: Number(room.wall_tile_w) > 0 ? Number(room.wall_tile_w) : 32,
    min: room.min || { w: 0, h: 0 },
    props: props,
    sprites: desk.sprites,
    figures: Array.isArray(raw.figures) ? raw.figures.filter((f) => f && typeof f === "object") : [],
  };
}

// fitProps: the wall props that fit a room roomW px wide, kept in priority order (1 stays
// longest). A prop stays when it lies inside the wall and clear of one already kept. Props
// of the other zones follow the room rule of renderRoom (showPlant), so none sits in the desk area.
function fitProps(props, roomW) {
  const wall = props.filter((p) => p.zone === "wall").slice().sort((a, b) => a.priority - b.priority);
  const kept = [];
  for (const p of wall) {
    if (p.dx < 0 || p.dx + p.w > roomW) continue;
    if (kept.some((k) => p.dx < k.dx + k.w && k.dx < p.dx + p.w)) continue;
    kept.push(p);
  }
  return kept;
}

// fitCorners: the corner and edge props that fit a room roomW by roomH px (the part below
// the bar), in priority order. A prop stays when it lies inside the room below the wall, clear
// of the desk area and clear of a prop already kept, so none covers a desk. The desk area is
// the width left of the right column of the plant rule, down to the bottom of the desk rows.
function fitCorners(props, roomW, roomH, wallH, desks, r) {
  const cellW = r.desk.cell_w + 4, gap = r.desk.gap, pad = r.room.plant_w + 12;
  const perRow = Math.max(1, Math.floor((roomW - 8 - pad + gap) / (cellW + gap)));
  const rows = Math.max(1, Math.ceil(desks / perRow));
  const deskBottom = wallH + 8 + rows * (r.desk.cell_h + 3 * ROW_H + 4) + (rows - 1) * gap + 8;
  const area = { x0: 0, y0: wallH, x1: roomW - pad, y1: deskBottom };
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

export default class Station extends View {
  init(initProps, cx) {
    // The layout props come from props() (herdr.d.ts); the first argument of init did not
    // carry them in a layout block.
    const given = props() || initProps || {};
    this.kind = given.view || "floor";
    this.rules = null;
    this.tokens = {};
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
    this.focus = cx.focus_handle();
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    for (let i = 0; i < 48; i++) this.fhPool.push(cx.focus_handle());
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      await this.syncScene();
      if (this.kind === "inspector") await this.refresh(false);
      cx2.notify();
      if (checking()) return;
      if (this.kind === "inspector") this.startWatching(cx2);
      // A copy that started before the token file was in the app home reads it again
      // until it loads. Once loaded, the tick does nothing, except that a new pick of the
      // scene (the shared value) loads that scene.
      cx2.timer.every(this.rules ? this.rules.poll_ms : 3000, (cx3) => {
        if (this.rules && this.tokensOk && (shared(SCENE_SLOT) || SCENE_FALLBACK) === this.wanted) return;
        cx3.spawn(async (cx4) => {
          if (!this.rules || !this.tokensOk) await this.loadStatic();
          await this.syncScene();
          cx4.notify();
        });
      });
    });
  }

  async loadStatic() {
    this.rules = await readJson(appHome() + "/mods/station/rules.json");
    const tf = await readJson(appHome() + "/tokens/znd.json");
    this.tokens = (tf && tf.tokens) || {};
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
    // The one flag of reduced motion (spec scope 8). Herdr exposes no value for it today.
    this.motion = !!this.rules && !this.rules.reduced_motion;
  }

  // syncScene loads the picked scene. A name outside [a-z0-9-]{1,40}, a missing file or a
  // broken file falls back to "station" and leaves a note for the count line (rule 20).
  async syncScene() {
    const want = String(shared(SCENE_SLOT) || SCENE_FALLBACK);
    this.wanted = want;
    if (!this.rules) return;
    const read = async (name) => (SCENE_NAME.test(name) ? normScene(await readJson(appHome() + "/scenes/" + name + "/scene.json")) : null);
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
        this.state = { items: snap.wait_items, source: "snapshot", loaded: true };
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
          this.state = Object.assign({}, this.state, { slow: fill(this.rules.words.slow_text, { age: age }) });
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
  button(id, label, onClick, enabled, offTip) {
    const on = enabled !== false;
    return div().id(id).h(24).px(10).flex().items_center().rounded(4).track_focus(this.fh(id)).tab_index(0)
      .border_2().border_color(on ? this.tok("button") : this.tok("surface_raised"))
      .bg(on ? this.tok("button") : this.tok("surface_raised"))
      .text_color(on ? this.tok("button_text") : this.tok("text_dim")).text_size(12)
      .focus((s) => s.border_color(this.tok("text")))
      .when(on, (el) => el
        .hover((s) => s.bg(this.tok("accent")))
        .active((s) => s.bg(this.tok("surface_selected")))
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

  // goBack shows Terminals and puts the keyboard in a terminal. It never touches the
  // selection, so Back keeps the desk.
  goBack() {
    setShared(VIEW_SLOT, "terminals");
    run("layout.select", { stack: "centre", child: "terminals" });
    focusTerminal();
  }

  selectDesk(d) {
    setShared(VIEW_SLOT, "station");
    setShared(SEL_SLOT, d.address);
    this.focus.focus();
  }

  // openTerminal: the space and the tab, then Terminals, then the focus. pane.focus
  // {terminal} prefers a visible layout terminal block (herdr.d.ts, DOCUMENTED), so
  // Terminals shows first and the keyboard lands in the terminal (R10).
  openTerminal(a) {
    run("space.select", { id: a.space });
    run("tab.select", { id: a.tab });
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
        s.text = String(r.stdout).trim();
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
      const r = await zndRun(this.rules.confirm_argv.map((x) => fill(x, { id: s.id, verdict: s.verdict })));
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
      return v_flex().size_full().bg(t.surface).p(8).child(div().text_size(13).text_color(t.dim).child("Loading"));
    }
    if (!this.tokensOk) {
      const word = this.rules.words.no_colour_file;
      const path = appHome() + "/tokens/znd.json";
      return h_flex().size_full().bg(t.surface).items_center().px(8)
        .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(word + " " + path).child(word + " " + path));
    }
    if (this.kind === "inspector") return this.renderInspector(cx);
    return this.renderFloor(cx);
  }

  // floorModel: the rooms and desks as the floor draws them (also used by the inspector).
  floorModel() {
    return planFloor(spaces() || [], terminals() || [], agents() || [], panes() || [], this.rules.words.no_terminal);
  }

  renderFloor(_cx) {
    const r = this.rules;
    // Back sits at the top left of the centre zone, in one place (rule 14).
    const back = h_flex().h(r.inspector_row_px + 4).flex_none().px(8).items_center()
      .child(this.button("back", r.words.back, () => this.goBack()));
    const rooms = this.floorModel();
    const cols = columnsFor(r, rooms.length);
    const rowCount = Math.max(1, Math.ceil(rooms.length / cols));
    this.rowCount = rowCount;
    const gap = r.room.gap;
    // Every room is one cell of the same percent size, so all rooms are equally wide and
    // high and the grid fills the zone from its top left (R2). The gap is cell padding.
    const rows = [];
    for (let i = 0; i < rooms.length; i += cols) {
      const cells = rooms.slice(i, i + cols).map((rm) => div().w(100 / cols + "%").h("100%").flex_none().p(gap / 2).child(this.renderRoom(rm, cols)));
      rows.push(h_flex().w("100%").h(100 / rowCount + "%").flex_none().items_start().children(cells));
    }
    const body = v_flex().flex_1().min_h(0).overflow_hidden().p(gap / 2).items_start().children(rows);
    return v_flex().id("station-root").size_full().bg(this.tok("surface")).track_focus(this.focus)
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
      .child(body);
  }

  renderRoom(room, cols) {
    const r = this.rules;
    // Desks over the room's limit become one "+n more" cell with a hover (F2).
    const vis = pickVisible(room.desks, maxDesksFor(r, cols));
    const desks = vis.shown.map((d) => this.renderDesk(d, room.desks.indexOf(d) + 1));
    if (vis.hidden.length) {
      const more = fill(r.words.more, { n: vis.hidden.length });
      const names = vis.hidden.map((d) => deskName(d, r.words.no_name) + (d.status === "blocked" ? " (" + r.words.room_need_you + ")" : "")).join(", ");
      desks.push(div().w(r.desk.cell_w + 4).h(r.desk.cell_h).flex_none().flex().items_center().justify_center()
        .text_size(12).text_color(this.tok("text_muted")).tooltip(names).child(more));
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
      ? Math.floor((this.zoneH - (r.inspector_row_px + 4) - r.room.gap) / (this.rowCount || 1)) - r.room.gap - 2 - r.room.bar_px : 0;
    // The bar counts every desk, shown or not (blind check F1).
    // The empty desk of a room with no terminal is not a desk (R5).
    const realDesks = room.desks.filter((d) => !d.placeholder).length;
    const need = room.desks.filter((d) => d.status === "blocked").length;
    const count = realDesks + " " + (realDesks === 1 ? r.words.room_desk : r.words.room_desks) + (need ? ", " + need + " " + r.words.room_need_you : "");
    // One even floor: the room background. The plant stands in the right corner, and the
    // desk area keeps that column free, so nothing covers a desk (R3).
    return v_flex().w_full().h_full().min_w(0).min_h(0).overflow_hidden().rounded(4)
      .border_1().border_color(this.tok("line")).bg(this.tok("surface_raised"))
      .child(h_flex().h(r.room.bar_px).flex_none().items_center().px(8).border_b_1().border_color(this.tok("line"))
        .child(div().flex_1().min_w(0).truncate().text_size(12).text_color(this.tok("text")).tooltip(room.name).child(room.name))
        .child(div().flex_none().pl(8).text_size(11).text_color(need ? this.tok("state_needs_you") : this.tok("text_dim")).tooltip(count).child(count)))
      .child(div().relative().flex_1().min_h(0).overflow_hidden()
        // The wall strip of the scene sits at the top; the desk area starts below it.
        .when(wallH > 0, (el) => el.child(this.renderWall(roomW)))
        // Corner and edge props of the scene follow the plant rule above: only in a wide room
        // with few desks. A room with no scene draws the plant of rules.json.
        .when(showPlant, (el) => (cornerProps.length
          ? fitCorners(cornerProps, roomW, roomH, wallH, room.desks.length, r).reduce((e, p) => e.child(this.placeProp(p)), el)
          : el.child(this.sprite("plant").absolute().right(4).bottom(4).w(r.room.plant_w).h(r.room.plant_h))))
        .child(h_flex().flex_wrap().gap(r.desk.gap).p(8).pt(8 + wallH).pr(showPlant ? r.room.plant_w + 12 : 8).children(desks)));
  }

  // renderWall: the wall strip of a room, a row of wall tiles and the wall props that fit
  // the room's width, in priority order (fitProps). A room with no known width draws no prop.
  renderWall(roomW) {
    const sc = this.scene;
    const n = Math.ceil((roomW || 800) / sc.wall_tile_w) + 1;
    const tiles = [];
    for (let i = 0; i < n; i++) tiles.push(this.scenePic(sc.wall, sc.wall_tile_w, sc.wall_h).flex_none());
    const strip = div().absolute().left(0).top(0).w_full().h(sc.wall_h).overflow_hidden()
      .child(h_flex().h(sc.wall_h).flex_none().children(tiles));
    for (const p of fitProps(sc.props, roomW)) strip.child(this.placeProp(p));
    return strip;
  }

  // placeProp: one prop at its zone, offset by dx and dy, with its hover text. A picture is
  // drawn at the size of its file.
  placeProp(p) {
    const el = div().absolute().w(p.w).h(p.h).tooltip(p.hover).child(this.scenePic(p.sprite, p.w, p.h));
    switch (p.zone) {
      case "corner_tr": case "edge_right": return el.right(p.dx).top(p.dy);
      case "corner_bl": case "front": return el.left(p.dx).bottom(p.dy);
      case "corner_br": return el.right(p.dx).bottom(p.dy);
      default: return el.left(p.dx).top(p.dy);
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
        .text_size(11).text_color(this.tok("accent_text")).child(String.fromCharCode(10003)));
    }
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
      .child(div().w(r.desk.cell_w).h(ROW_H).truncate().text_size(12).text_color(this.tok(st ? "text" : "text_dim")).child(name))
      .when(!!title, (el) => el.child(div().w(r.desk.cell_w).h(ROW_H).truncate().text_size(11).text_color(this.tok("text_muted")).tooltip(title).child(title)))
      .child(div().w(r.desk.cell_w).h(ROW_H).truncate().text_size(11).text_color(colour).child(word));
  }

  // countLine: the counts, the first line of the count block.
  countLine(list) {
    const w = this.rules.words;
    const working = list.filter((x) => x.status === "working").length;
    const need = list.filter((x) => x.status === "blocked").length;
    return [list.length + " " + w.agents, working + " " + w.working, need + " " + w.need_you].join("  |  ");
  }

  // sourceLine: where the question text comes from, the second line of the count block (rule 20).
  sourceLine() {
    if (!this.state.loaded) return this.rules.source_words.reading;
    const slow = this.state.slow ? "  |  " + this.state.slow : "";
    if (this.state.source === "snapshot") return this.rules.source_words.snapshot + slow;
    if (this.state.source === "foreman") return this.rules.source_words.foreman + slow;
    if (this.state.reject) return this.state.reject;
    return this.rules.source_words.none;
  }


  renderInspector(_cx) {
    const r = this.rules;
    const row = r.inspector_row_px;
    const list = agents() || [];
    // C2: the desk selection counts only while the Station shows. Elsewhere the block shows
    // the agent that has needed you longest, else the counts.
    const sel = shared(VIEW_SLOT) === "station" ? shared(SEL_SLOT) : null;
    const a = sel ? list.find((x) => x.address === sel) : null;
    // A strip of another desk, or of a desk that is gone, goes away with the selection.
    if (this.strip.phase !== "empty" && (!a || this.strip.addr !== a.address)) {
      this.stripSeq++;
      this.strip = emptyStrip();
    }
    // Two rows, each with its hover: the counts, then the source (R8).
    const countRow = r.inspector_count_row_px;
    const line = this.countLine(list);
    // "scene <name> could not be read" joins the source row while a pick fell back to the
    // Station scene, so the count block says why the room looks as it does (rule 20).
    const source = this.sourceLine() + (this.sceneNote ? "  |  " + this.sceneNote : "");
    const counts = v_flex().h(countRow * 2).flex_none()
      .child(div().h(countRow).flex_none().flex().items_center().truncate().text_size(11)
        .text_color(this.tok("text_dim")).tooltip(line).child(line))
      .child(div().h(countRow).flex_none().flex().items_center().truncate().text_size(11)
        .text_color(this.tok("text_dim")).tooltip(source).child(source));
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
      if (longest) return this.renderLongest(box, longest, row, counts);
      return box
        .when(!!sel, (el) => el.child(div().h(row).flex_none().flex().items_center().text_size(13).text_color(this.tok("text")).child(this.rules.words.select_hint)))
        .child(div().flex_1())
        .child(counts);
    }
    const st = r.states[a.status] || r.states.idle;
    const where = this.deskOf(a);
    const name = where.desk ? deskName(where.desk, r.words.no_name) : r.words.no_name;
    const age = fmtAge(r, a.since, Date.now());
    const kicker = fill(r.words.kicker, { space: a.space_name, n: where.n });
    const text = (value, size, token) => div().h(row).flex_none().flex().items_center().truncate().text_size(size)
      .text_color(this.tok(token)).tooltip(value).child(value);
    return box
      .child(text(kicker, 12, "text_muted"))
      .child(text(name, 13, "text"))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(div().text_size(12).text_color(this.tok(st.colour)).child(st.word))
        .when(!!age, (el) => el.child(div().text_size(12).text_color(this.tok("text_dim")).child(age))))
      .child(text(a.title || "", 12, "text_muted"))
      .child(this.strip.phase !== "empty" ? this.renderStrip(row) : this.renderQuestion(a, row))
      .child(div().flex_1())
      .child(counts);
  }

  // renderLongest: the block of the agent that has needed you longest, when no desk is
  // selected: its name, how long, and Open terminal (R9). It is not a selection.
  renderLongest(box, a, row, counts) {
    const r = this.rules;
    const where = this.deskOf(a);
    const name = where.desk ? deskName(where.desk, r.words.no_name) : r.words.no_name;
    const st = r.states[a.status] || r.states.idle;
    const age = fmtAge(r, a.since, Date.now());
    return box
      .child(div().h(row).flex_none().flex().items_center().truncate().text_size(13).text_color(this.tok("text")).tooltip(name).child(name))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(div().text_size(12).text_color(this.tok(st.colour)).child(st.word))
        .when(!!age, (el) => el.child(div().text_size(12).text_color(this.tok("text_dim")).child(age))))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(this.button("btn-open", r.words.open_terminal, () => this.openTerminal(a))))
      .child(div().flex_1())
      .child(counts);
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
        buttons.child(this.button("btn-" + v.id, v.label, (e, cx) => this.pressVerdict(a, q, v.id, cx)));
      }
    }
    buttons.child(this.button("btn-open", r.words.open_terminal, () => this.openTerminal(a)));
    const line = (value, size, token) => div().h(row).flex_none().flex().items_center().truncate().text_size(size)
      .text_color(this.tok(token)).tooltip(value).child(value);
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
      .child(div().h(row).flex_none().flex().items_center().truncate().text_size(13).text_color(this.tok("text")).tooltip(s.title).child(s.title))
      .child(div().h(row).flex_none().flex().items_center().truncate().text_size(12)
        .text_color(s.ok ? this.tok("text_muted") : this.tok("warn")).tooltip(shown).child(shown))
      .child(h_flex().h(row).flex_none().items_center().gap(8)
        .child(this.button("strip-confirm", "Confirm", (e, cx) => this.confirm(cx), s.phase === "dry"))
        .child(this.button("strip-cancel", "Cancel", (e, cx) => this.cancel(cx))));
  }
}
