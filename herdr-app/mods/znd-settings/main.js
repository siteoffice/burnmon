// znd-settings: the settings page of the groundwork layout. It shows every ZND
// setting that znd.json carries, and changes one after a confirm.
//
// It reads files and runs one program, znd. It writes no file and makes no
// network call: only `znd settings set` writes znd.json (spec call C1). It
// reads through `znd settings show --json` (call C4), so the table, the place
// rule and the defaults stay in znd. The words and argv live in rules.json,
// which the Go tests check; this file only applies them. The page redraws when
// it opens and after each Confirm, with no timer and no folder watch (call C9).
import { View, div } from "gpui-kit";
import { v_flex, h_flex } from "gpui-base";
import { appHome, home, exec, readTextFile, checking, theme, run, shared, setShared, settings, fonts } from "herdr";

// The dock button of next-move puts a stamp here, so a reopened page reads again.
const OPEN_SLOT = "znd.settings.open";

// viewerSteps: what runs before pane.split opens the viewer. The viewer opens beside a terminal, so while
// a centre view covers the terminals the mod shows Terminals first and keeps that view in znd.view.before,
// so Back returns to it (run B26, step 8). Each mod holds its copy of this function: a mod cannot call another.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
}

// versionParts: the version line of the page. zndText is the answer of `znd --version` ("znd 0.1.0 (7485df6,
// 2026-12-09)" or "... (no stamp)"), stamps maps a mod name to its stamp.json ({commit, date}) or null. A mod
// whose commit differs from znd's is "older" or "newer" by date (else "differs"); a mod with no stamp is
// "nostamp". The square mark goes on every state that is not "same" (rule A6 of the cockpit spec).
function versionParts(rules, zndText, stamps, layout) {
  const m = String(zndText || "").trim().match(/^znd\s+(\S+)(?:\s+\(([0-9a-f]+),\s*([0-9-]+)\))?/);
  const zv = m ? m[1] : "";
  const zc = m && m[2] ? m[2] : "";
  const zd = m && m[3] ? m[3] : "";
  const mods = [];
  for (const name of Object.keys(stamps || {})) {
    const s = stamps[name];
    let state = "same";
    if (!s || !s.commit) state = "nostamp";
    else if (zc && s.commit !== zc) state = s.date && zd && s.date < zd ? "older" : s.date && zd && s.date > zd ? "newer" : "differs";
    const word = state === "same" ? (s ? s.commit : "") : state === "nostamp" ? rules.version_words.nostamp : rules.version_words[state] + (s && s.commit ? " " + s.commit : "");
    mods.push({ name: name, state: state, mark: state !== "same", text: name + " " + word });
  }
  const head = zv ? (zc ? "znd " + zv + " (" + zc + ", " + zd + ")" : "znd " + zv + " (" + rules.version_words.nostamp + ")") : rules.version_words.unknown;
  const text = [head].concat(mods.map((x) => (x.mark ? rules.marks.square + " " : "") + x.text)).concat(layout ? [rules.version_words.layout + " " + layout] : []).join("  |  ");
  return { text: text, mods: mods };
}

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

// saveLabel: the text of the foot button, "Save <tab>" (rule 19: Save names what it saves).
function saveLabel(template, tab) {
  return fill(template, { tab: tab });
}

// saveTabName: the tab Save writes: the tab that holds the waiting change, else the selected tab.
function saveTabName(pending, tab) {
  return pending || tab;
}

function firstLine(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0)[0] || "";
}

// settingsState: which of the five states the Settings view is in (run B43, rule 20) and its sentence. loaded: the first
// read of znd settings ended; err: it failed; settings: the list of the report or null; versionsRead: znd --version
// answered. A failed read is an error with its what-to-do; a report whose versions are not read is partial.
function settingsState(rules, ctx) {
  const v = rules.view_words;
  if (ctx.err) return { state: "error", text: v.error, todo: v.error_todo };
  if (!ctx.loaded) return { state: "loading", text: fill(v.loading, { source: "znd settings" }), todo: "" };
  if (Array.isArray(ctx.settings) && ctx.settings.length === 0) return { state: "empty", text: v.empty, todo: "" };
  if (!ctx.versionsRead) return { state: "partial", text: v.partial, todo: "" };
  return { state: "full", text: "", todo: "" };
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

// columnWidths: one width per value column and the width of the whole button group (run B28). A column is as
// wide as the widest label any row puts in it (characters times label_char_px, plus the button padding and the
// focus ring on both sides, rounded up to the grid), never under value_col_px. A row with no values holds one button, the picker,
// in column 0. The hint starts one column_gap_px after the group.
function columnWidths(r, settings) {
  const need = (label) => Math.ceil((Math.ceil(String(label).length * r.label_char_px) + 2 * r.pad_px + 2 * r.focus_ring_px) / r.grid_px) * r.grid_px;
  const cols = [r.value_col_px];
  let picker = false;
  for (const e of settings) {
    const values = e.values || [];
    if (values.length === 0) picker = true;
    values.forEach((v, i) => {
      cols[i] = Math.max(cols[i] || r.value_col_px, need(v.label));
    });
  }
  if (picker) cols[0] = Math.max(cols[0], need(r.pick_in_theme));
  let groupW = (cols.length - 1) * r.column_gap_px;
  for (const c of cols) groupW += c;
  return { cols: cols, group_w: groupW };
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

export default class ZndSettings extends View {
  init(initProps, cx) {
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.tokensOk = false;
    this.missingTokens = {};
    this.report = null;
    this.err = null;
    this.loaded = false;
    this.busy = false;
    this.seenOpen = 0;
    this.tab = "";
    this.strip = { phase: "empty", text: "", title: "", ok: true };
    this.stripSeq = 0;
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    this.focus = cx.focus_handle();
    for (let i = 0; i < 48; i++) this.fhPool.push(cx.focus_handle());
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      await this.refresh();
      cx2.notify();
    });
  }

  async loadStatic() {
    this.rules = await readJson(appHome() + "/mods/znd-settings/rules.json");
    const tf = await readJson(appHome() + "/tokens/znd.json");
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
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

  // One run of `znd settings show --json`. An error keeps the last good report,
  // and the value buttons go off while the error shows.
  async refresh() {
    // A copy that started before the token file was in the app home reads it
    // again on each open (no timer, call C9).
    if (!this.tokensOk) await this.loadStatic();
    if (!this.rules) return;
    if (this.busy) {
      this.again = true; // a request made while busy runs once more after this one
      return;
    }
    this.busy = true;
    this.again = false;
    try {
      await this.readVersions();
      await this.refreshOnce();
      while (this.again) {
        this.again = false;
        await this.refreshOnce();
      }
    } finally {
      this.busy = false;
    }
  }

  // readVersions: `znd --version` and the stamp.json of each installed mod, read on each open. Nothing is written.
  async readVersions() {
    const stamps = {};
    for (const name of this.rules.version_mods || []) stamps[name] = await readJson(appHome() + "/mods/" + name + "/stamp.json");
    const res = await zndRun(this.rules, ["--version"]);
    this.ver = { zndText: res && !res.rejected && res.code === 0 ? res.stdout : "", stamps: stamps };
  }

  async refreshOnce() {
    const r = await zndRun(this.rules, this.rules.show_argv);
    let err = null;
    if (r === null) {
      err = { text: "not run while herdr-app check loads the mod", detail: "" };
    } else if (r.rejected) {
      err = { text: rejectWords(this.rules, r), detail: firstLine(r.stderr) };
    } else if (r.stdout.length > this.rules.stdout_limit) {
      err = { text: this.rules.oversize_text, detail: "" };
    } else if (r.code === 5) {
      // Exit 5 names its cause on stderr (cmd\znd\settings.go settingsShowRefusal).
      const cannot = /cannot read/i.test(firstLine(r.stderr));
      err = { text: cannot ? this.rules.cannot_read_text : this.rules.bad_json_text, detail: firstLine(r.stderr) };
    } else if (r.code !== 0) {
      err = { text: firstLine(r.stderr) || fill(this.rules.exit_text.other, { code: r.code }), detail: "znd settings show exit " + r.code };
    } else {
      try {
        this.report = JSON.parse(r.stdout);
      } catch (e) {
        err = { text: "znd settings show gave no JSON", detail: "" };
      }
    }
    this.err = err;
    this.loaded = true;
  }

  showCentre(child) {
    setShared("znd.view", child);
    run("layout.select", { stack: "centre", child: child });
  }

  // A click on the file path opens znd.json in the build's own viewer mod (rule 13).
  openFile() {
    if (!this.report || !this.report.exists) return;
    this.openInViewer(this.rules.viewer_mod, this.report.file);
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

  // chosenValue: the value a row shows as chosen: the one just pressed while it waits for Save or is being saved, else
  // the saved one. So a press shows at once; Discard or a refused save shows the saved value again.
  chosenValue(setting) {
    const s = this.strip;
    const waits = s.phase === "dry" || s.phase === "dry-running" || s.phase === "running";
    return waits && s.key === setting.key ? s.value : setting.current;
  }

  // A press on a value runs the dry run. Its stdout is the confirm text. A press on the saved value takes a waiting
  // change back.
  pressValue(setting, v, cx) {
    if (v.value === setting.current && setting.valid !== false) { this.cancel(cx); return; }
    const seq = ++this.stripSeq;
    const title = fill(this.rules.strip_title, { title: setting.title, label: v.label });
    this.strip = { phase: "dry-running", text: "", title: title, key: setting.key, value: v.value, ok: true };
    this.focus.focus();
    cx.notify();
    cx.spawn(async (cx2) => {
      const r = await zndRun(this.rules, this.rules.dry_run_argv.map((x) => fill(x, { key: setting.key, value: v.value })));
      if (seq !== this.stripSeq) return;
      if (r === null) {
        this.strip = { phase: "result", text: "not run while herdr-app check loads the mod", title: title, ok: false };
      } else if (r.rejected) {
        this.strip = { phase: "result", text: rejectText(this.rules, r), title: title, ok: false };
      } else if (r.code !== 0) {
        this.strip = { phase: "result", text: this.exitText(r), title: title, ok: false };
      } else {
        this.strip = { phase: "dry", text: String(r.stdout).trim(), title: title, key: setting.key, value: v.value, ok: true };
      }
      cx2.notify();
    });
  }

  confirm(cx) {
    if (this.strip.phase !== "dry") return;
    const s = this.strip;
    const seq = ++this.stripSeq;
    this.strip = { phase: "running", text: "", title: s.title, key: s.key, value: s.value, ok: true };
    cx.notify();
    cx.spawn(async (cx2) => {
      const r = await zndRun(this.rules, this.rules.confirm_argv.map((x) => fill(x, { key: s.key, value: s.value })));
      if (seq !== this.stripSeq) return;
      let text;
      if (r === null) text = "not run while herdr-app check loads the mod";
      else if (r.rejected) text = rejectText(this.rules, r);
      else text = this.exitText(r);
      this.strip = { phase: "result", text: text, title: s.title, ok: r !== null && !r.rejected && r.code === 0 };
      // A saved key is named in a shared slot, so a mod that follows it reads its setting now and not on its slow tick.
      if (r !== null && !r.rejected && r.code === 0) setShared("znd.settings.saved", s.key + " " + Date.now());
      // The agents list under the units rail follows its key at once: the stack shows the child of the value.
      if (r !== null && !r.rejected && r.code === 0 && s.key === this.rules.agents_list.key) {
        const child = this.rules.agents_list.children[s.value];
        if (child) run("layout.select", { stack: this.rules.agents_list.stack, child: child });
      }
      await this.refresh();
      cx2.notify();
    });
  }

  cancel(cx) {
    this.stripSeq++;
    this.strip = { phase: "empty", text: "", title: "", ok: true };
    cx.notify();
  }

  exitText(r) {
    const tpl = this.rules.exit_text[String(r.code)] || this.rules.exit_text.other;
    return fill(tpl, { stderr: firstLine(r.stderr).replace(/^refused:\s*/i, ""), code: r.code }).replace(/:\s*$/, "");
  }

  // renderNoTokens: without the token file every tok() is the theme foreground,
  // so the page would draw text on a background of the same colour. It names the
  // missing file instead, in theme colours by their Herdr names.
  renderNoTokens() {
    const t = theme();
    if (!this.tokensRead) return h_flex().size_full().bg(t.surface);
    const path = appHome() + "/tokens/znd.json";
    const word = this.rules.colour_map_missing;
    return h_flex().size_full().items_center().px(8).bg(t.surface)
      .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(word + " " + path).child(word + " " + path));
  }

  // The dock button of next-move stamps OPEN_SLOT. A new stamp means the page was opened again.
  takeOpen(cx) {
    const stamp = shared(OPEN_SLOT);
    if (!stamp || stamp === this.seenOpen) return;
    this.seenOpen = stamp;
    cx.spawn(async (cx2) => {
      await this.refresh();
      cx2.notify();
    });
  }

  // The lines of a dry-run snippet that name the change (rules.strip_snippet_prefixes).
  snippetLines(text) {
    const prefixes = this.rules.strip_snippet_prefixes;
    return String(text || "").split("\n").map((l) => l.trim()).filter((l) => prefixes.some((p) => l.startsWith(p)));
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

  // button has the five looks of UI rule 19: default, hover, pressed (active), a 2 px
  // focus ring, and off. An off button still takes the keyboard focus. Enter or Space
  // on a focused button presses it.
  button(id, label, onClick, enabled, width, offTip, main) {
    const on = enabled !== false;
    const other = main !== true;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    const accent = this.tok("accent");
    const fill = tint(accent, "26", this.tok("surface_hover"));
    return div().id(id).h(b.h).min_w(b.min_w).px(b.pad_x).flex().items_center().justify_center().flex_none().rounded(b.radius).track_focus(this.fh(id))
      .when(!!width, (el) => el.w(width).flex_none())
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

  // One value button of a setting row, with the same five looks. The chosen value is
  // marked (accent) and does nothing; off shows while an error is on screen.
  valueButton(setting, v, current, enabled, width) {
    const isCurrent = setting.valid !== false && v.value === current;
    const on = enabled && !isCurrent;
    const id = "val-" + setting.key + "-" + v.value;
    return div().id(id).w(width).flex_none().h(this.rules.style.button.h).px(this.rules.style.button.pad_x).flex().items_center().truncate().rounded(this.rules.style.button.radius).track_focus(this.fh(id))
      .bg(isCurrent ? this.tok("accent") : on ? this.tok("button") : this.tok("surface_raised"))
      .when(true, (el) => textUi(el, this.rules.style, 12, isCurrent ? this.tok("accent_text") : on ? this.tok("button_text") : this.tok("text_dim")))
      .tooltip(v.label)
      .focus((s) => s.border_2().border_color(this.tok("text")))
      .when(on, (el) => el
        // the hover is an outline: the accent fill is the chosen value alone
        .hover((s) => s.border_2().border_color(this.tok("accent")))
        .active((s) => s.bg(this.tok("surface_selected")))
        .on_click((e, cx) => this.pressValue(setting, v, cx))
        .on_key_down((e, cx) => {
          if (e.keystroke === "enter" || e.keystroke === "space") {
            cx.stop_propagation();
            this.pressValue(setting, v, cx);
          }
        }))
      .child(v.label);
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    // Before the word file is read there is no word to draw; the surface waits empty, as the other mods do.
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface"));
    this.takeOpen(cx);
    if (!this.tokensOk) return this.renderNoTokens();
    const r = this.rules;
    const rep = this.report;
    const rows = [];
    const vs = settingsState(r, { loaded: this.loaded, err: !!this.err, settings: rep && Array.isArray(rep.settings) ? rep.settings : null, versionsRead: !!(this.ver && this.ver.zndText) });
    if (this.err) {
      const said = vs.text + ": " + this.err.text;
      rows.push(div().id("err-text").px(10).py(4).when(true, (el) => textUi(el, this.rules.style, 13, this.tok("warn"))).tooltip(said).child(said));
      rows.push(div().id("err-todo").px(10).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(vs.todo).child(vs.todo));
      if (this.err.detail) {
        rows.push(div().id("err-detail").px(10).when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(this.err.detail).child(this.err.detail));
      }
    }
    if (rep && Array.isArray(rep.settings)) {
      const enabled = !this.err;
      const cw = columnWidths(r, rep.settings);
      // One tab per settings group, in report order; the rows of the selected tab only.
      const groups = [];
      for (const e of rep.settings) if (groups.indexOf(e.group) < 0) groups.push(e.group);
      if (groups.indexOf(this.tab) < 0) this.tab = groups[0] || "";
      rows.push(this.renderTabs(groups));
      if (vs.state === "empty") rows.push(div().id("empty-text").px(10).py(4).when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text_muted"))).child(vs.text));
      for (const e of rep.settings) {
        if (e.group === this.tab) rows.push(this.renderRow(e, enabled, cw));
      }
    } else if (!this.err) {
      rows.push(div().px(10).py(4).when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text_muted"))).child(readingText(vs.text, this.tok("text_muted"), !this.rules.reduced_motion)));
    }
    const vp = versionParts(r, this.ver ? this.ver.zndText : "", this.ver ? this.ver.stamps : {}, String(shared("layout") || ""));
    rows.unshift(div().id("version-line").h(r.row_px).px(10).flex().items_center().overflow_x_scrollbar().when(true, (el) => textMono(el, this.rules.style, 11, this.tok(vp.mods.some((x) => x.mark) ? "warn" : "text_muted"))).tooltip(vp.text).child(div().flex_none().whitespace_nowrap().child(vp.text)));
    if (vs.state === "partial") rows.splice(1, 0, div().id("partial-text").px(10).when(true, (el) => textUi(el, this.rules.style, 11, this.tok("text_muted"))).tooltip(vs.text).child(vs.text));
    return v_flex().id("settings-root").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).bg(this.tok("surface")).track_focus(this.focus)
      .on_mouse_down("back", () => this.showCentre("terminals"))
      // Rule 14: the mouse back button acts anywhere in the window while this page shows
      // (on_window_mouse_up, DOCUMENTED in gpui-kit.d.ts; the zone handler above stays).
      .on_window_mouse_up("back", () => this.showCentre("terminals"))
      .on_key_down((e, cx2) => {
        if (e.keystroke === "escape") this.cancel(cx2);
        else if (e.keystroke === "enter") this.confirm(cx2);
      })
      .child(this.renderHead())
      .child(v_flex().flex_1().children(rows))
      .child(this.renderStrip());
  }

  // renderTabs: the tab row, one button per settings group; the selected tab is the main button. A tab with a
  // change waiting for Save shows it in its tooltip.
  renderTabs(groups) {
    const r = this.rules;
    const pendingTab = this.pendingTab();
    // Look 2026-12-13: the tab row is one button row high (24 px button plus the 8 px gap) and keeps 8 px from the
    // version line above, so the tabs no longer touch it.
    const row = h_flex().id("settings-tabs").h(r.chips_px).mt(8).px(8).gap(8).items_center().flex_none();
    groups.forEach((g) => {
      row.child(this.button("tab-" + g, g, (e, cx2) => { this.tab = g; cx2.notify(); }, true, undefined, g === pendingTab ? r.words.tab_pending : "", g === this.tab));
    });
    return row;
  }

  // pendingTab: the group of the setting with a change waiting for Save, or "".
  pendingTab() {
    const key = this.pendingKey();
    const e = key && this.report && Array.isArray(this.report.settings) ? this.report.settings.find((x) => x.key === key) : null;
    return e ? e.group : "";
  }

  renderHead() {
    const r = this.rules;
    const rep = this.report;
    let file = r.no_file_line;
    let age = "";
    let exact = "";
    if (rep && rep.exists) {
      file = rep.file;
      if (rep.modified) {
        age = fmtAge(r, (Date.now() - Date.parse(rep.modified)) / 1000);
        exact = rep.modified;
      }
    } else if (rep && rep.file) {
      file = r.no_file_line;
    }
    if (rep && rep.second_file) file += "  |  " + fill(r.second_file_line, { path: rep.second_file });
    return h_flex().h(r.row_px).px(8).gap(8).items_center()
      .child(this.button("back", "Back", () => this.showCentre("terminals")))
      .child(div().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).child(r.title))
      .child(div().id("file-path").flex_1().truncate().when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_muted"))).tooltip(file)
        .on_click(() => this.openFile())
        .child(file))
      .child(div().w(60).when(true, (el) => textMono(el, this.rules.style, 12, this.tok("text_dim"))).tooltip(exact).child(age));
  }

  // The key of the setting with a change waiting for Confirm, or "".
  pendingKey() {
    const s = this.strip;
    return s.phase === "dry" || s.phase === "dry-running" ? s.key || "" : "";
  }

  // One dense row: title, the value buttons, the help line over the rest of the width.
  renderRow(e, enabled, cw) {
    const r = this.rules;
    let help = e.help;
    let warn = false;
    if (e.valid === false) {
      help = '"' + e.raw + '": ' + fill(r.invalid_line, { default: e.default });
      warn = true;
    } else if (e.active === false) {
      help = this.rules.inactive_line + "  |  " + e.help;
    }
    // Columns (run B27 step 5, run B28): every row gives its group the width of the whole group, and every value
    // button the width of its column, so the first buttons line up, then the second, and so on, and no label is cut.
    const buttons = h_flex().w(cw.group_w).flex_none().gap(8);
    e.values.forEach((v, i) => buttons.child(this.valueButton(e, v, this.chosenValue(e), enabled, cw.cols[i])));
    // A key with no fixed values (the scene) is picked in the picker: one button opens it, and
    // Back there returns to this page.
    if (e.values.length === 0) {
      buttons.child(this.button("pick-" + e.key, r.pick_in_theme, () => {
        setShared("znd.view.before", "settings");
        this.showCentre("themes");
      }, true, cw.cols[0]));
    }
    // Rule 8: the row with a pending change leads, the Theme rows recede.
    const pending = e.key === this.pendingKey();
    const recede = !pending && e.group === r.recede_group;
    const row = h_flex().id("row-" + e.key).h(r.chips_px).px(8).gap(8).items_center();
    if (pending) row.bg(this.tok("surface_raised"));
    return row
      .child(div().w(220).truncate().when(true, (el) => textCond(el, this.rules.style, 13, recede ? this.tok("text_dim") : this.tok("text"))).tooltip(e.title).child(e.title))
      .child(buttons)
      .child(div().flex_1().truncate().when(true, (el) => textUi(el, this.rules.style, 12, warn ? this.tok("warn") : this.tok("text_dim"))).tooltip(help).child(help));
  }

  // The confirm strip: four rows, the same strip as in Waits on you.
  renderStrip() {
    const r = this.rules;
    const s = this.strip;
    const box = v_flex().h(r.row_px * r.strip_rows).px(10).py(4).gap(2).bg(this.tok("surface_raised"));
    if (s.phase === "empty") {
      return box.child(div().when(true, (el) => textUi(el, this.rules.style, 12, this.tok("text_dim"))).child(r.empty_strip));
    }
    box.child(div().truncate().when(true, (el) => textUi(el, this.rules.style, 13, this.tok("text"))).tooltip(s.title).child(s.title));
    const color = s.ok ? this.tok("text_muted") : this.tok("warn");
    if (s.phase === "dry-running" || s.phase === "running") {
      box.child(div().when(true, (el) => textMono(el, this.rules.style, 12, color)).child("Working"));
    } else {
      // A dry-run snippet shows its change lines; any other text is one line. The tooltip holds all of it.
      const lines = s.phase === "dry" ? this.snippetLines(s.text) : [];
      for (const l of lines.length > 0 ? lines : [s.text]) {
        box.child(div().truncate().when(true, (el) => textUi(el, this.rules.style, 12, color)).tooltip(s.text).child(l));
      }
    }
    const w = r.words;
    const changed = s.phase === "dry";
    const buttons = h_flex().gap(8)
      .child(this.button("strip-confirm", saveLabel(w.save_tab, saveTabName(this.pendingTab(), this.tab)), (e, cx2) => this.confirm(cx2), changed, undefined, w.save_off, true))
      .child(this.button("strip-cancel", w.discard, (e, cx2) => this.cancel(cx2), changed, undefined, w.save_off));
    return box.child(buttons);
  }
}
