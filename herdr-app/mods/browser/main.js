// browser: the Herdr mod of the Browser panel. One file, two views chosen by props.view: panel (the compact panel in the
// panel column of the cockpit) and browser (the full view in the centre stack).
//
// It shows the live page of the worktree of the focused terminal. The page comes from the Chrome that `znd browser`
// keeps: the mod reads `znd browser status --json`, opens the screencast of the page over a WebSocket to 127.0.0.1,
// writes each frame to a file with a new name and draws that file. Clicks, wheel, moves and keys go back to the page
// over the same socket. The acting buttons (Start preview, Stop, Stop all, Start browser) run the dry run of the
// matching `znd browser` command first and show it in a confirm strip; Confirm runs the command with --yes. The mod
// connects to 127.0.0.1 and to nothing else.
//
// The pure rules sit at the top as plain functions (the status read, the frame names, the limit and the slow laptop
// rule, the frame files kept, the position scaling, the keys, the argument lists, the confirm lines); the Go tests
// run them in node. The class below only draws and calls them. Words, limits and argument lists live in rules.json.
import { View, div, image } from "gpui-kit";
import { v_flex, h_flex, Input, InputState, ScrollHandle } from "gpui-base";
import { appHome, exec, readTextFile, checking, theme, run, props, shared, setShared, spaces, focused, window, settings, fonts } from "herdr";
import { writeFile, unlink, mkdir, readdir } from "fs/promises";
import { WebSocket } from "websocket";
import { Buffer } from "buffer";

const SLOT = "znd.browser.state";
const PROGRAM = "znd";

function pad2(n) {
  return (n < 10 ? "0" : "") + n;
}

// fmtAge: "45 s", "12 min", "5 h", "19 d" from the units of rules.json (UI rule 17).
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
  const t = String(text || "").split("\n").map((s) => s.trim()).filter((s) => s);
  return t.length ? t[0] : "";
}

async function readText(path) {
  try {
    return await readTextFile(path);
  } catch (e) {
    return null;
  }
}

function parseJson(text) {
  try {
    return JSON.parse(text);
  } catch (e) {
    return null;
  }
}

// parseStatus: the document of `znd browser status --json`, or null when it is not one.
function parseStatus(text) {
  const d = parseJson(text);
  if (!d || typeof d !== "object" || typeof d.state !== "string" || !Array.isArray(d.windows)) return null;
  return d;
}

// stateWord: one of off, starting, live, paused, failed. Paused is a state of the panel: the browser lives, the
// Herdr window is hidden, so the stream is closed.
// With a win argument (null for a worktree with no page) the word is the one of that worktree: a failed or starting dev
// server is failed or starting, a live browser with no page here is off, or starting while a started preview waits.
function stateWord(doc, hidden, win, pending) {
  if (!doc) return "off";
  const base = ["off", "starting", "live", "failed"].indexOf(doc.state) >= 0 ? doc.state : "failed";
  if (win === undefined) return base === "live" && hidden ? "paused" : base;
  if (base === "off" && pending) return "starting";
  if (base !== "live") return base;
  if (!win) return pending ? "starting" : "off";
  const sv = win.server && win.server.state;
  if (sv === "failed" || sv === "starting") return sv;
  return hidden ? "paused" : "live";
}

function folderKey(p) {
  return String(p || "").replace(/\\/g, "/").replace(/\/+$/, "").toLowerCase();
}

function lastPart(p) {
  const parts = String(p || "").replace(/\\/g, "/").split("/").filter((s) => s);
  return parts.length ? parts[parts.length - 1] : "";
}

// pickWindow: the window of the worktree that holds the folder of the focused terminal, or null.
function pickWindow(doc, cwd) {
  if (!doc || !Array.isArray(doc.windows) || !cwd) return null;
  const c = folderKey(cwd);
  let best = null;
  for (const w of doc.windows) {
    const f = folderKey(w.folder);
    if (f && (c === f || c.indexOf(f + "/") === 0) && (!best || f.length > folderKey(best.folder).length)) best = w;
  }
  return best;
}

// localWs: the only socket address the mod opens: ws://127.0.0.1:<port>/devtools/page/<id>.
function localWs(url) {
  return /^ws:\/\/127\.0\.0\.1:\d{1,5}\/devtools\/page\/[A-Za-z0-9_-]+$/.test(String(url || ""));
}

// frameName: a new name for every frame: <start>_<n>.jpg. The start is new for each stream, n counts up.
function frameName(start, n) {
  return start + "_" + n + ".jpg";
}

function framePath(rules, start, n) {
  return rules.frames.dir + "/" + frameName(start, n);
}

// limitFor: frames per second. setting is 5, 15 or max; slow lowers the limit to the slow limit.
function limitFor(rules, setting, slow) {
  const key = String(setting || rules.fps_default);
  const base = rules.fps[key] || rules.fps[rules.fps_default];
  return slow ? Math.min(base, rules.slow.limit) : base;
}

// shouldDraw: the limit by dropping. A frame is always acknowledged at once; it is drawn only when the gap since the
// last drawn frame has passed.
function shouldDraw(limit, lastMs, nowMs) {
  return !lastMs || nowMs - lastMs >= Math.floor(1000 / limit);
}

// frameLate: how many ms after the time Chrome put in the frame it reached the mod. Chrome counts seconds.
function frameLate(nowMs, stampSec) {
  const t = Number(stampSec);
  return t > 0 ? Math.max(0, nowMs - t * 1000) : 0;
}

// slowStep (contract 4a): late means a frame or a 1 s timer reached the mod more than late_ms after its time. Late
// for late_hold_ms without a break: slow. Slow ends after calm_hold_ms under calm_ms. A still page sends no frames, so
// only the timer feeds it, and a timer on time is calm. Each source (frame, timer) keeps its own run of lateness, so a
// timer on time does not end the lateness of the frames (R2 of the blind check of run B52). The calm run is shared:
// any sample over calm_ms restarts it. st: {slow, calmSince, lateBy: {source: since}}.
function slowStep(rules, st, nowMs, lateMs, source) {
  const s = Object.assign({ slow: false, calmSince: 0, lateBy: {} }, st || {});
  s.lateBy = Object.assign({}, s.lateBy);
  const key = source || "frame";
  const k = rules.slow;
  if (lateMs > k.late_ms) {
    s.calmSince = 0;
    if (!s.lateBy[key]) s.lateBy[key] = nowMs;
    if (nowMs - s.lateBy[key] >= k.late_hold_ms) s.slow = true;
    return s;
  }
  s.lateBy[key] = 0;
  if (s.slow) {
    if (lateMs < k.calm_ms) {
      if (!s.calmSince) s.calmSince = nowMs;
      if (nowMs - s.calmSince >= k.calm_hold_ms) {
        s.slow = false;
        s.calmSince = 0;
      }
    } else {
      s.calmSince = 0;
    }
  }
  return s;
}

// sweepList: the frame files in a folder listing that no active stream owns. A frame file is <start>_<n>.jpg; starts is
// the list of the starts of the streams that run. With none running every frame file goes (S2 of the blind check).
function sweepList(names, starts) {
  const keep = (starts || []).map((x) => String(x));
  return (names || []).filter((n) => {
    const m = String(n).match(/^(\d+)_\d+\.jpg$/);
    return !!m && keep.indexOf(m[1]) < 0;
  });
}

// underFrame: the frame drawn under the current one, so the panel never shows an empty area while a new file loads.
function underFrame(list, cur) {
  const i = (list || []).lastIndexOf(cur);
  return i > 0 ? list[i - 1] : "";
}

// trimFrames: the files written so far, oldest first. The last keep stay; the rest are to be deleted.
function trimFrames(list, keep) {
  const n = Math.max(0, list.length - keep);
  return { keep: list.slice(n), drop: list.slice(0, n) };
}

// streamWanted: the stream runs only while this view shows, the window is not hidden, the browser is live and the
// worktree has a page with a local socket address. A hidden panel draws nothing.
function streamWanted(shown, hidden, doc, win) {
  return !!(shown && !hidden && doc && doc.state === "live" && win && localWs(win.ws));
}

// scalePoint: a position inside the page area (box, the size of the area) to a position in the page (page, its size
// in CSS px). The picture is drawn whole and centred, so there is a margin on one axis. Outside the picture: null.
function scalePoint(local, box, page) {
  if (!local || !box || !page || !(box.w > 0) || !(box.h > 0) || !(page.w > 0) || !(page.h > 0)) return null;
  const s = Math.min(box.w / page.w, box.h / page.h);
  const offX = (box.w - page.w * s) / 2;
  const offY = (box.h - page.h * s) / 2;
  const x = (local.x - offX) / s;
  const y = (local.y - offY) / s;
  if (x < 0 || y < 0 || x > page.w || y > page.h) return null;
  return { x: Math.round(x * 10) / 10, y: Math.round(y * 10) / 10 };
}

// pictureSize: the size the picture is drawn at, in its own proportions, inside the box.
function pictureSize(box, page) {
  if (!box || !page || !(box.w > 0) || !(box.h > 0) || !(page.w > 0) || !(page.h > 0)) return { w: 0, h: 0 };
  const s = Math.min(box.w / page.w, box.h / page.h);
  return { w: Math.floor(page.w * s), h: Math.floor(page.h * s) };
}

// pageSizeFor: the page is drawn at the width of the part, at least min_width, and has the proportions of the part. A
// part with no size yet gets start_height (R10 of the blind check of run B52).
function pageSizeFor(rules, box) {
  const bw = Math.floor(Number(box && box.w) || 0);
  const bh = Math.floor(Number(box && box.h) || 0);
  const w = Math.max(rules.frames.min_width, bw);
  const h = bw > 0 && bh > 0 ? Math.floor((w * bh) / bw) : rules.frames.start_height;
  return { w: w, h: Math.max(1, Math.min(h, rules.frames.max_height)) };
}

// screencastParams: the screencast asks for the width of the page; the picture is scaled down to the part.
function screencastParams(rules, boxW) {
  const w = pageSizeFor(rules, { w: boxW, h: 0 }).w;
  return { format: "jpeg", quality: rules.frames.quality, maxWidth: w, maxHeight: rules.frames.max_height, everyNthFrame: 1 };
}

// escapeStep: Esc twice in escape_ms gives the keyboard back to Herdr. The second Esc is not sent to the page.
function escapeStep(rules, st, nowMs) {
  const last = st && st.lastMs ? st.lastMs : 0;
  if (last && nowMs - last <= rules.escape_ms) return { st: { lastMs: 0 }, release: true };
  return { st: { lastMs: nowMs }, release: false };
}

const KEY_CODES = { enter: [13, "Enter", "Enter"], backspace: [8, "Backspace", "Backspace"], tab: [9, "Tab", "Tab"], escape: [27, "Escape", "Escape"],
  left: [37, "ArrowLeft", "ArrowLeft"], up: [38, "ArrowUp", "ArrowUp"], right: [39, "ArrowRight", "ArrowRight"], down: [40, "ArrowDown", "ArrowDown"],
  delete: [46, "Delete", "Delete"], home: [36, "Home", "Home"], end: [35, "End", "End"], pageup: [33, "PageUp", "PageUp"], pagedown: [34, "PageDown", "PageDown"],
  space: [32, " ", "Space"] };

function modMask(m) {
  const x = m || {};
  return (x.alt ? 1 : 0) | (x.control ? 2 : 0) | (x.platform ? 4 : 0) | (x.shift ? 8 : 0);
}

// keyParams: the Input.dispatchKeyEvent messages for one key press: a key down and a key up. A printable key carries
// its text, so the page types it.
function keyParams(e) {
  const mods = modMask(e && e.modifiers);
  const name = String((e && e.key) || "").toLowerCase();
  const known = KEY_CODES[name];
  const text = e && e.key_char ? String(e.key_char) : "";
  const printable = !!text && !(mods & 6);
  const key = known ? known[1] : (text || String((e && e.key) || ""));
  const code = known ? known[2] : "";
  const vk = known ? known[0] : (text.length === 1 ? text.toUpperCase().charCodeAt(0) : 0);
  const down = { type: printable || name === "enter" ? "keyDown" : "rawKeyDown", modifiers: mods, key: key, code: code, windowsVirtualKeyCode: vk };
  if (printable) down.text = text;
  else if (name === "enter") down.text = "\r";
  return [down, { type: "keyUp", modifiers: mods, key: key, code: code, windowsVirtualKeyCode: vk }];
}

function buttonName(b) {
  return b === "right" ? "right" : b === "middle" ? "middle" : b === "back" ? "back" : b === "forward" ? "forward" : "left";
}

function mouseParams(type, pt, button, clicks, mods) {
  const p = { type: type, x: pt.x, y: pt.y, modifiers: modMask(mods) };
  if (type !== "mouseMoved" && type !== "mouseWheel") {
    p.button = buttonName(button);
    p.clickCount = clicks || 1;
  }
  return p;
}

// wheelParams: the page scrolls by the pixel delta of the wheel; the sign follows the page (down is positive).
function wheelParams(pt, e) {
  const d = (e && e.delta) || { x: 0, y: 0 };
  const lines = e && e.delta_lines;
  const dx = lines ? Number(lines.x) * 100 : Number(d.x) || 0;
  const dy = lines ? Number(lines.y) * 100 : Number(d.y) || 0;
  return { type: "mouseWheel", x: pt.x, y: pt.y, deltaX: -dx, deltaY: -dy, modifiers: modMask(e && e.modifiers) };
}

// actArgv: the argument list of an acting command. mode is "dry" (--dry-run) or "yes" (--yes, with the seen hash for
// a preview). kind: preview, address, preview_stop, start, stop.
function actArgv(rules, kind, a) {
  const o = a || {};
  const tail = o.mode === "dry" ? ["--dry-run"] : ["--yes"];
  if (kind === "start") return rules.argv_start.concat(tail);
  if (kind === "stop") return rules.argv_stop.concat(tail);
  if (kind === "preview_stop") return rules.argv_preview_stop.concat(["--folder", o.folder], tail);
  const base = rules.argv_preview.concat(["--folder", o.folder]);
  if (kind === "address") base.push("--url", o.url);
  else if (o.config) base.push("--config", o.config);
  const seen = o.mode === "yes" && o.hash ? ["--seen", o.hash] : [];
  return base.concat(tail, seen);
}

// addressOk: the address field takes http and https with a host, nothing else.
function addressOk(text) {
  return /^https?:\/\/[^\s\/?#]+/i.test(String(text || "").trim());
}

// parsePlan: the JSON of `preview --dry-run`.
function parsePlan(text) {
  const d = parseJson(text);
  if (!d || typeof d !== "object" || !Array.isArray(d.configs)) return null;
  return d;
}

// needsChoice: several configurations and none chosen: the dry run lists the names and prints no hash.
function needsChoice(plan) {
  return !!plan && plan.configs.length > 1 && !plan.hash;
}

// noLaunch: the dry run refused because the worktree has no .claude\launch.json.
function noLaunch(stderr) {
  return /no \.claude[\\/]launch\.json/i.test(String(stderr || ""));
}

// quoteArg: one part of a command line; a part with a space or a quote is put in quotes, as a person would type it.
function quoteArg(a) {
  const t = String(a);
  return t === "" || /[\s"]/.test(t) ? '"' + t.replace(/"/g, '\\"') + '"' : t;
}

// stripPx: the height of the confirm strip for its lines at a width: each line wraps at char_px per character, then the
// gaps, the buttons and the top gap (R3 and R4 of the blind check of run B52).
function stripPx(rules, lines, widthPx) {
  const k = rules.strip;
  const cpl = Math.max(10, Math.floor((Number(widthPx) || k.min_width_px) / k.char_px));
  let rows = 0;
  for (const l of lines) rows += Math.max(1, Math.ceil(String(l).length / cpl));
  return rows * k.line_px + (lines.length + 1) * k.gap_px + (k.button_px || 24) + k.pad_px;
}

// pendingOver: a started preview is watched for at most pending_ms.
function pendingOver(rules, atMs, nowMs) {
  return nowMs - atMs > rules.pending_ms;
}

// confirmLines: what the confirm strip shows: the exact command, the folder and the address. Env values never show.
function confirmLines(rules, kind, plan, text, name) {
  const w = rules.words;
  if (kind === "start") return [String(text || "")];
  if (kind === "stop") return [w.confirm_stop_all];
  if (kind === "preview_stop") return [fill(w.confirm_stop_one, { name: name })];
  const out = [fill(w.confirm_run, { argv: (plan.argv && plan.argv.length ? plan.argv.map(quoteArg).join(" ") : "(opens a page only)") })];
  for (const s of plan.scripts || []) out.push(fill(w.confirm_script, { line: s }));
  out.push(fill(w.confirm_cwd, { cwd: plan.cwd || plan.folder }));
  out.push(fill(w.confirm_address, { address: plan.address }));
  if (plan.env_names && plan.env_names.length) out.push(fill(w.confirm_env, { names: plan.env_names.join(", ") }));
  for (const x of plan.warnings || []) out.push(fill(w.confirm_warning, { text: x }));
  if (plan.last_start) out.push(plan.last_start);
  if (plan.note) out.push(plan.note);
  return out;
}

// exposedLine: the warning of the status when the dev server of this worktree listens beyond 127.0.0.1.
function exposedLine(win) {
  return (win && win.server && win.server.warning) || "";
}

function exitWord(rules, res) {
  const t = rules.exit_text;
  return fill(t[String(res.code)] || t.other, { code: res.code });
}

// failText: why a run did not give a document, in words (rule 20).
function failText(rules, res) {
  const w = rules.words;
  if (res.rejected) {
    const s = String(res.stderr || "");
    if (/timeout|timed out/i.test(s)) return w.timeout;
    if (/not found|no such|cannot find|ENOENT/i.test(s)) return w.no_znd;
    return firstLine(s) || w.no_znd;
  }
  if (res.code !== 0) return chromeWords(rules, res) || firstLine(res.stderr) || exitWord(rules, res);
  if (!String(res.stdout || "").trim()) return w.no_output;
  return "";
}

function chromeWords(rules, res) {
  return /chrome/i.test(String(res.stderr || "")) && /not found|no chrome|install/i.test(String(res.stderr || "")) ? rules.words.no_chrome : "";
}

// emptyText: the empty-state sentence for the worktree (UI rule 20, the spec's wording).
function emptyText(rules, win, name, noLaunchFlag, closed) {
  const w = rules.words;
  if (closed) return w.page_closed;
  if (noLaunchFlag) return w.no_launch;
  if (!name) return w.empty_no_worktree;
  return fill(win === "nopage" ? w.no_page : w.empty, { name: name });
}

// statusDue: the status is read when the panel opens, after each act, every status_ms while a view shows, and at each
// tick while a started preview is still starting (pending).
function statusDue(rules, atMs, nowMs, shown, force, pending) {
  if (!shown) return false;
  return !!force || !!pending || !atMs || nowMs - atMs >= rules.status_ms;
}

// driverLine: who drives, memory and age for the foot strip (UI rule 17).
function driverLine(rules, doc, nowMs) {
  const w = rules.words;
  if (!doc || doc.state === "off") return "";
  const parts = [doc.sessions > 0 ? w.driver_session : w.driver_you];
  if (doc.memory_mb > 0) parts.push(fill(w.memory, { mb: doc.memory_mb }));
  const t = Date.parse(doc.started_utc || "");
  if (!isNaN(t)) parts.push(fill(w.age, { age: fmtAge(rules, (nowMs - t) / 1000) }));
  return parts.join(" | ");
}

// headState: the head row text of a worktree: name, address, state word with the slow words when slow.
function stateText(rules, word, slow) {
  const w = rules.words;
  const base = w["state_" + word] || word;
  return slow && word === "live" ? base + " | " + w.slow : base;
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


// znd is the only place a program starts: the program znd with an argument list built from rules.json. While
// herdr-app check loads the mod nothing starts.
async function znd(rules, argv, timeout) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  try {
    return await exec(PROGRAM, argv, { timeout: timeout || rules.timeout_ms });
  } catch (e) {
    return { code: -1, stdout: "", stderr: String(e), rejected: true };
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


export default class ZndBrowser extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "panel";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    this.focus = cx.focus_handle();
    // Focus handles are made here and never in render (the host refuses cx.focus_handle() during render, S1 of the blind
    // check of run B52). The buttons and the list rows take one each from the pool; a row past the pool has no keyboard stop.
    this.fhs = {};
    this.fhPool = [];
    for (let i = 0; i < 48; i++) this.fhPool.push(cx.focus_handle());
    this.listScroll = ScrollHandle.new();
    this.box = { w: 0, h: 0 };
    this.page = { w: 0, h: 0 };
    this.frame = "";
    this.frames = [];
    this.gen = 0;
    this.streamKey = "";
    this.sock = null;
    this.msgId = 0;
    this.n = 0;
    this.start = 0;
    this.lastDrawMs = 0;
    this.slowSt = { slow: false, calmSince: 0, lateBy: {} };
    this.esc = { lastMs: 0 };
    this.lastMoveMs = 0;
    this.streamErr = "";
    this.confirm = null;
    this.busy = false;
    this.message = "";
    // Per worktree, never one flag for all (R5, R6 of the blind check of run B52): the folders with no launch.json, the
    // folders that have had a page, and the started preview that the panel still waits for.
    this.noLaunchFor = {};
    this.seenPages = {};
    this.pending = null;
    this.outq = [];
    this.pumping = null;
    this.metrics = null;
    this.statusAt = 0;
    this.wasShown = false;
    this.addr = null;
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      cx2.notify();
      if (checking()) return;
      this.startTimer(cx2);
    });
  }

  async loadStatic() {
    const r = await readText(appHome() + "/mods/browser/rules.json");
    this.rules = r ? parseJson(r) : null;
    const t = await readText(appHome() + "/tokens/znd.json");
    const tf = t ? parseJson(t) : null;
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
    if (!this.addr) this.addr = InputState.new({ placeholder: this.rules ? this.rules.words.address_hint : "" });
  }

  cur() {
    return shared(SLOT) || { doc: null, err: "", atMs: 0, running: false };
  }

  hidden() {
    const w = window();
    return !!(w && w.visible === false);
  }

  shownNow() {
    const view = String(shared("znd.view") || "terminals");
    const panel = String(shared("znd.panel") || "");
    return this.kind === "panel" ? panel === "browser" : view === "browser";
  }

  // folderNow: in the full view a worktree picked in the list wins; else the folder of the focused terminal.
  folderNow() {
    const pick = this.kind === "panel" ? "" : String(shared("znd.browser.pick") || "");
    return pick || this.cwdNow();
  }

  // cwdNow: the folder of the focused terminal, or of the first terminal of the shown tab.
  cwdNow() {
    const f = focused();
    if (f && f.cwd) return f.cwd;
    const sp = (spaces() || []).find((s) => s.active);
    return sp && sp.folder ? sp.folder : "";
  }

  // readStatus: one `znd browser status --json` at a time, kept in the shared slot for both views.
  async readStatus(force) {
    if (!this.rules) return;
    const st = this.cur();
    if (st.running) return;
    if (!statusDue(this.rules, st.atMs, Date.now(), true, force, this.pendingActive(st.doc, st.atMs))) return;
    setShared(SLOT, Object.assign({}, st, { running: true }));
    const res = await znd(this.rules, this.rules.argv_status);
    const fail = failText(this.rules, res);
    const doc = fail ? null : parseStatus(res.stdout);
    const err = fail || (doc ? "" : this.rules.words.bad_output);
    setShared(SLOT, { doc: doc || (fail ? null : st.doc), err: err, atMs: Date.now(), running: false });
    this.statusAt = Date.now();
    // A browser that is not live has no stream, so no picture file may stay (S2 of the blind check): this covers a stop by
    // znd itself, an idle stop, a crash and a restart of Herdr, when no view pressed a button.
    if (doc && doc.state !== "live") {
      this.clearFrames();
      await this.sweepFrames([]);
    }
  }

  // sweepFrames: every frame file in the frame folder that no active stream owns goes.
  async sweepFrames(starts) {
    let names = [];
    try { names = await readdir(appHome() + "/" + this.rules.frames.dir); } catch (e) { names = []; }
    for (const n of sweepList(names, starts)) unlink(appHome() + "/" + this.rules.frames.dir + "/" + n).catch(() => {});
  }

  // pendingActive: a started preview that is not yet live, failed or past pending_ms. Ends itself.
  // atMs is when doc was read: a status older than the act says nothing about it.
  pendingActive(doc, atMs) {
    const p = this.pending;
    if (!p) return false;
    if (pendingOver(this.rules, p.at, Date.now())) {
      this.pending = null;
      return false;
    }
    if (doc && atMs >= p.at) {
      const win = pickWindow(doc, p.folder);
      const sv = win && win.server ? win.server.state : "";
      if (doc.state === "failed" || (win && sv !== "starting")) {
        this.pending = null;
        return false;
      }
    }
    return true;
  }

  // matchKey: the key of a per-worktree map that holds the folder, or "". A terminal in a subfolder counts for its worktree.
  matchKey(map, folder) {
    const c = folderKey(folder);
    for (const k of Object.keys(map)) if (c === k || c.indexOf(k + "/") === 0) return k;
    return "";
  }

  noLaunchHere(folder) {
    return !!this.matchKey(this.noLaunchFor, folder);
  }

  // closedHere: the browser lives, this worktree had a page, and it has none now.
  closedHere(folder) {
    const doc = this.cur().doc;
    if (!doc || doc.state !== "live" || pickWindow(doc, folder)) return false;
    return !!this.matchKey(this.seenPages, folder);
  }

  forget(folder) {
    const k = this.matchKey(this.seenPages, folder);
    if (k) delete this.seenPages[k];
  }

  zoomNow() {
    let z = 1;
    try { z = Number((settings() || {}).zoom); } catch (e) { z = 1; }
    return z > 0 ? z : 1;
  }

  // wordFor: the state word of the worktree of win (null: no page here).
  wordFor(doc, hidden, win) {
    return stateWord(doc, hidden, win || null, !!this.pendingActive(doc, this.cur().atMs));
  }

  wordNow() {
    const doc = this.cur().doc;
    return this.wordFor(doc, this.hidden(), pickWindow(doc, this.folderNow()));
  }

  // stripPx: the height of the confirm strip for these lines at the width of this view.
  stripPx(lines) {
    const extra = this.kind === "panel" ? 0 : this.rules.full.list_px + this.rules.grid.gap;
    return stripPx(this.rules, lines, this.box.w > 0 ? this.box.w + extra : 0);
  }

  // startTimer: a 1 s timer that decides whether a status read is due and feeds the slow laptop rule with its own
  // lateness. A hidden window skips the tick, and so does a tick while no view of this mod shows.
  startTimer(cx) {
    this.lastTick = Date.now();
    cx.timer.every(this.rules.tick_ms, (cx2) => {
      const now = Date.now();
      const late = Math.max(0, now - this.lastTick - this.rules.tick_ms);
      this.lastTick = now;
      if (this.hidden() || !this.shownNow()) return;
      this.slowSt = slowStep(this.rules, this.slowSt, now, late, "timer");
      cx2.spawn(async (cx3) => {
        if (!this.tokensOk) await this.loadStatic();
        await this.readStatus(false);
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
    if (!this.fhs[id]) this.fhs[id] = this.fhPool.pop() || null;
    return this.fhs[id];
  }

  ui(el, size, colour) {
    return textUi(el, this.rules.style, Math.max(size, this.rules.style.min_text - 2), this.tok(colour));
  }

  mono(el, size, colour) {
    return textMono(el, this.rules.style, Math.max(size, this.rules.style.min_text - 2), this.tok(colour));
  }

  cond(el, size, colour) {
    return textCond(el, this.rules.style, Math.max(size, this.rules.style.min_text - 2), this.tok(colour));
  }

  label(text, colour) {
    const s = this.rules.style;
    return textMono(div().flex_none(), s, s.label.size, this.tok(colour || s.label.colour)).child(String(text).toUpperCase());
  }

  // button: the five looks of UI rule 19. An off button shows its reason on hover and still takes the focus.
  button(id, label, onClick, enabled, other, offTip) {
    const on = enabled !== false;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    const accent = this.tok("accent");
    const fill2 = tint(accent, "26", this.tok("surface_hover"));
    return div().id(id).h(b.h).min_w(b.min_w).px(b.pad_x).flex().items_center().justify_center().flex_none().rounded(b.radius)
      .when(!!this.fh(id), (el) => el.track_focus(this.fh(id)))
      .border_1().border_color(other ? this.tok(o.line_colour) : accent)
      .when(!other, (el) => el.bg(fill2))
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

  // ---- the stream -------------------------------------------------------------------------------------------------

  // syncStream: opens the stream when it is wanted and not open for this page, closes it when it is not wanted.
  // Called from every render, so a hidden panel closes the socket and draws nothing.
  syncStream(cx, win, wanted) {
    // The stream waits for the size of the part, so it opens with the right page size (R10).
    const key = wanted && this.box.w > 0 ? win.ws : "";
    if (key === this.streamKey) return;
    this.closeStream();
    if (!key) return;
    this.streamKey = key;
    const gen = ++this.gen;
    cx.spawn(async (cx2) => {
      await this.runStream(win, gen, cx2);
    });
  }

  closeStream() {
    this.gen++;
    const s = this.sock;
    this.sock = null;
    this.streamKey = "";
    this.outq = [];
    this.metrics = null;
    const starts = parseJson(String(shared("znd.browser.starts") || "{}")) || {};
    if (starts[this.kind]) {
      delete starts[this.kind];
      setShared("znd.browser.starts", JSON.stringify(starts));
    }
    if (s) s.close().catch(() => {});
  }

  // send: messages to the page go out one after the other, in order. The host allows a few open writes on a socket and
  // drops the rest without a word (R9 of the blind check of run B52). Of several waiting mouse moves only the last stays.
  send(method, params) {
    const s = this.sock;
    if (!s) return;
    if (method === "Input.dispatchMouseEvent" && params && params.type === "mouseMoved") {
      this.outq = this.outq.filter((m) => !(m.method === method && m.params.type === "mouseMoved"));
    }
    this.outq.push({ method: method, params: params || {} });
    this.pump(s);
  }

  async pump(s) {
    if (this.pumping === s) return;
    this.pumping = s;
    while (this.outq.length && this.sock === s) {
      const m = this.outq.shift();
      this.msgId++;
      try {
        await s.write(JSON.stringify({ id: this.msgId, method: m.method, params: m.params }));
      } catch (e) {
        if (!this.sendFailed) console.log("browser: a message to the page was not sent: " + String(e));
        this.sendFailed = String(e);
      }
    }
    if (this.pumping === s) this.pumping = null;
    if (this.outq.length && this.sock && this.sock !== s) this.pump(this.sock);
  }

  // sendMetrics: the page is drawn at the width of the part (R10). Sent at the start and when the part changes by 8 px.
  sendMetrics(force) {
    const p = pageSizeFor(this.rules, this.box);
    const m = this.metrics;
    if (!force && m && Math.abs(m.w - p.w) < 8 && Math.abs(m.h - p.h) < 8) return;
    this.metrics = p;
    this.send("Emulation.setDeviceMetricsOverride", { width: p.w, height: p.h, deviceScaleFactor: 1, mobile: false });
  }

  // runStream: connect, start the screencast and read messages until the generation changes. A frame is acknowledged
  // at once, without waiting for the file write or any answer (the receipt without waiting).
  async runStream(win, gen, cx) {
    if (!localWs(win.ws) || checking()) return;
    this.streamErr = "";
    let sock = null;
    try {
      sock = await WebSocket.connect(win.ws);
      if (gen !== this.gen) {
        sock.close().catch(() => {});
        return;
      }
      this.sock = sock;
      this.start = Math.max(Date.now(), (Number(shared("znd.browser.start")) || 0) + 1);
      setShared("znd.browser.start", this.start);
      // The starts of the running streams: files of any other start are old and go (S2).
      const starts = parseJson(String(shared("znd.browser.starts") || "{}")) || {};
      starts[this.kind] = this.start;
      setShared("znd.browser.starts", JSON.stringify(starts));
      this.sweepFrames(Object.keys(starts).map((k) => starts[k]));
      this.n = 0;
      this.lastDrawMs = 0;
      try { await mkdir(appHome() + "/" + this.rules.frames.dir, { recursive: true }); } catch (e) { /* exists */ }
      this.send("Page.enable", {});
      this.sendMetrics(true);
      this.send("Page.startScreencast", screencastParams(this.rules, this.box.w));
      while (gen === this.gen) {
        const m = await sock.read();
        if (gen !== this.gen) break;
        const text = typeof m === "string" ? m : Buffer.from(m).toString("utf8");
        const msg = parseJson(text);
        if (msg && msg.method === "Page.screencastFrame") await this.onFrame(msg.params, cx);
      }
    } catch (e) {
      if (gen === this.gen) {
        this.streamErr = String(e);
        this.streamKey = "";
        this.sock = null;
        cx.notify();
      }
    }
    if (sock && gen !== this.gen) sock.close().catch(() => {});
  }

  async onFrame(p, cx) {
    const now = Date.now();
    // the receipt first, and without waiting
    this.send("Page.screencastFrameAck", { sessionId: p.sessionId });
    const md = p.metadata || {};
    this.slowSt = slowStep(this.rules, this.slowSt, now, frameLate(now, md.timestamp), "frame");
    const limit = limitFor(this.rules, (settings() || {})[this.rules.setting], this.slowSt.slow);
    if (!shouldDraw(limit, this.lastDrawMs, now)) return;
    this.lastDrawMs = now;
    const path = framePath(this.rules, this.start, ++this.n);
    try {
      await writeFile(appHome() + "/" + path, Buffer.from(p.data, "base64"));
    } catch (e) {
      this.streamErr = String(e);
      return;
    }
    if (md.deviceWidth > 0 && md.deviceHeight > 0) this.page = { w: md.deviceWidth, h: md.deviceHeight };
    this.frame = path;
    this.frames.push(path);
    const t = trimFrames(this.frames, this.rules.frames.keep);
    this.frames = t.keep;
    cx.notify();
    for (const old of t.drop) unlink(appHome() + "/" + old).catch(() => {});
  }

  // clearFrames: every frame file of this view goes (at stop, and when the browser is off).
  clearFrames() {
    const all = this.frames;
    this.frames = [];
    this.frame = "";
    for (const f of all) unlink(appHome() + "/" + f).catch(() => {});
  }

  // ---- input ------------------------------------------------------------------------------------------------------

  // pagePoint: event positions are window px; the box is in logical px, so the position is divided by the zoom (R8).
  pagePoint(e) {
    const lp = e && e.local_position;
    const z = this.zoomNow();
    return scalePoint(lp ? { x: lp.x / z, y: lp.y / z } : null, this.box, this.page);
  }

  mouseDown(e, cx) {
    this.focus.focus();
    const pt = this.pagePoint(e);
    if (!pt || !this.sock) return;
    this.send("Input.dispatchMouseEvent", mouseParams("mousePressed", pt, e.button, e.click_count, e.modifiers));
  }

  mouseUp(e) {
    const pt = this.pagePoint(e);
    if (!pt || !this.sock) return;
    this.send("Input.dispatchMouseEvent", mouseParams("mouseReleased", pt, e.button, e.click_count, e.modifiers));
  }

  mouseMove(e) {
    const now = Date.now();
    if (now - this.lastMoveMs < 30) return;
    const pt = this.pagePoint(e);
    if (!pt || !this.sock) return;
    this.lastMoveMs = now;
    this.send("Input.dispatchMouseEvent", mouseParams("mouseMoved", pt, "left", 0, e.modifiers));
  }

  wheel(e, cx) {
    const pt = this.pagePoint(e);
    if (!pt || !this.sock) return;
    cx.stop_propagation();
    this.send("Input.dispatchMouseEvent", wheelParams(pt, e));
  }

  keyDown(e, cx) {
    if (!this.sock) return;
    cx.stop_propagation();
    if (e.keystroke === "escape") {
      const s = escapeStep(this.rules, this.esc, Date.now());
      this.esc = s.st;
      if (s.release) {
        this.focusTerminal();
        return;
      }
    }
    for (const p of keyParams(e)) this.send("Input.dispatchKeyEvent", p);
  }

  focusTerminal() {
    const f = focused();
    const address = f && f.terminal ? f.terminal : null;
    if (address) run("pane.focus", { terminal: address });
  }

  reload() {
    this.send("Page.reload", {});
  }

  // ---- acts -------------------------------------------------------------------------------------------------------

  // ask: run the dry run of an acting command and show it in the confirm strip. Nothing acts yet.
  async ask(kind, a, cx) {
    if (this.busy) return;
    this.busy = true;
    this.message = "";
    cx.notify();
    const r = this.rules;
    const dry = await znd(r, actArgv(r, kind, Object.assign({ mode: "dry" }, a)));
    this.busy = false;
    if (dry.code !== 0 || dry.rejected) {
      if (kind === "preview" && noLaunch(dry.stderr)) this.noLaunchFor[folderKey(a.folder)] = true;
      this.message = noLaunch(dry.stderr) ? r.words.no_launch : failText(r, dry);
      this.confirm = null;
      cx.notify();
      return;
    }
    if (kind === "preview" || kind === "address") {
      const plan = parsePlan(dry.stdout);
      if (!plan) {
        this.message = r.words.bad_output;
        cx.notify();
        return;
      }
      this.confirm = { kind: kind, a: a, plan: plan, choose: needsChoice(plan), lines: needsChoice(plan) ? [] : confirmLines(r, kind, plan, "", ""), name: lastPart(a.folder) };
    } else {
      const text = firstLine(dry.stdout);
      this.confirm = { kind: kind, a: a, plan: null, choose: false, lines: confirmLines(r, kind, null, text, lastPart(a.folder || "")), name: lastPart(a.folder || "") };
    }
    cx.notify();
  }

  // pick: one of several configurations; the dry run runs again with that name.
  pick(name, cx) {
    const c = this.confirm;
    if (!c) return;
    this.confirm = null;
    this.ask(c.kind, Object.assign({}, c.a, { config: name }), cx);
  }

  // doConfirm: runs the command with --yes, then reads the status again. The seen hash is the one the strip showed.
  async doConfirm(cx) {
    const c = this.confirm;
    if (!c || this.busy) return;
    this.busy = true;
    cx.notify();
    const r = this.rules;
    const res = await znd(r, actArgv(r, c.kind, Object.assign({ mode: "yes", hash: c.plan ? c.plan.hash : "" }, c.a)));
    this.busy = false;
    this.confirm = null;
    this.message = res.code === 0 && !res.rejected ? "" : failText(r, res);
    const ok = res.code === 0 && !res.rejected;
    if ((c.kind === "preview" || c.kind === "address") && ok) {
      const k = this.matchKey(this.noLaunchFor, c.a.folder);
      if (k) delete this.noLaunchFor[k];
      this.pending = { folder: c.a.folder, at: Date.now() };
    }
    if (c.kind === "stop") {
      this.clearFrames();
      this.seenPages = {};
      this.pending = null;
    }
    if (c.kind === "preview_stop") {
      this.clearFrames();
      this.forget(c.a.folder);
      this.pending = null;
    }
    await this.readStatus(true);
    cx.notify();
  }

  cancel(cx) {
    this.confirm = null;
    cx.notify();
  }

  back() {
    const v = String(shared("znd.view.before") || "terminals");
    const child = v !== "browser" && ["terminals", "settings", "burn", "git", "rules", "skills", "machine", "run", "world", "files"].indexOf(v) >= 0 ? v : "terminals";
    setShared("znd.view", child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
    if (child === "terminals") this.focusTerminal();
  }

  // ---- drawing ----------------------------------------------------------------------------------------------------

  render(cx) {
    this.rcx = cx;
    const shown = this.shownNow();
    const opened = shown && !this.wasShown;
    this.wasShown = shown;
    if (opened) cx.spawn(async (cx2) => { await this.readStatus(true); cx2.notify(); });
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    const st = this.cur();
    const doc = st.doc;
    const win = pickWindow(doc, this.folderNow());
    const hidden = this.hidden();
    this.syncStream(cx, win, streamWanted(shown, hidden, doc, win));
    // The worktrees that have had a page, so "closed itself" is said only for one of them (R6).
    if (doc && doc.state !== "live") this.seenPages = {};
    else if (doc) for (const w of doc.windows) this.seenPages[folderKey(w.folder)] = true;
    if (win) {
      const k = this.matchKey(this.noLaunchFor, win.folder);
      if (k) delete this.noLaunchFor[k];
    }
    return this.kind === "panel" ? this.renderCompact(cx, st, doc, win, hidden) : this.renderFull(cx, st, doc, win, hidden);
  }

  renderNoTokens() {
    const t = theme();
    if (!this.tokensRead) return h_flex().size_full().bg(t.surface);
    const path = appHome() + "/tokens/znd.json";
    return h_flex().size_full().items_center().px(8).bg(t.surface)
      .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(path).child("The ZND token file is missing: " + path));
  }

  // headRow: the name of the worktree, the address (both may be cut, with the whole text on hover) and the state word,
  // which is never cut.
  headRow(parts, word, win, name, h) {
    const r = this.rules;
    const stext = stateText(r, word, this.slowSt.slow);
    const addr = win ? win.url : "";
    const row = h_flex().h(h).flex_none().w_full().min_w(0).items_center().gap(r.grid.gap);
    parts.forEach((p) => row.child(p));
    row.child(this.cond(div().min_w(0).truncate().tooltip(name || ""), 13, "text").child(name || r.words.panel_label));
    row.child(this.mono(div().flex_1().min_w(0).truncate().tooltip(addr), 11, "text_muted").child(addr));
    row.child(this.mono(div().flex_none().tooltip(stext), 11, r.state_tokens[word]).child(String.fromCodePoint(r.marks[r.state_marks[word]]) + " " + stext));
    return row;
  }

  // pageArea: the live picture in its own proportions, or the empty and error sentences. One focus (rule 8).
  pageArea(st, doc, win, name, word) {
    const r = this.rules;
    const w = r.words;
    const area = v_flex().id("browser-page").flex_1().min_h(0).w_full().items_center().justify_center().overflow_hidden().bg(this.tok("surface_raised"))
      .track_focus(this.focus)
      .on_size_change((size, cx) => {
        // The host reports window px; the mod works in logical px, so the size is divided by the zoom (R8).
        const z = this.zoomNow();
        const w = size.width / z;
        const h = size.height / z;
        if (Math.abs(w - this.box.w) >= 1 || Math.abs(h - this.box.h) >= 1) {
          this.box = { w: w, h: h };
          if (this.sock) this.sendMetrics(false);
          cx.notify();
        }
      });
    const say = (text, colour) => area.child(this.ui(div().px(r.grid.gap).tooltip(text), 13, colour).child(text));
    if (st.err && !doc) {
      say(st.err, "warn");
      return area;
    }
    if (!doc) {
      say(w.reading, "text_muted");
      return area;
    }
    if (doc.state === "failed") {
      say(doc.reason || w.no_chrome, "warn");
      return area;
    }
    if (doc.state === "starting") {
      say(w.reading, "text_muted");
      return area;
    }
    if (doc.state === "off" || !win) {
      if (this.pending && !win) {
        say(fill(w.preview_starting, { name: name }), "text_muted");
        return area;
      }
      const folder = this.folderNow();
      say(emptyText(r, doc.state === "live" ? "nopage" : "", name, this.noLaunchHere(folder), this.closedHere(folder)), "text_muted");
      return area;
    }
    if (win.server && win.server.state === "failed" && win.server.error) {
      say(win.server.error, "warn");
      return area;
    }
    if (win.server && win.server.state === "starting") {
      say(fill(w.server_starting, { name: name }), "text_muted");
      return area;
    }
    if (!localWs(win.ws)) {
      say(w.page_closed, "text_muted");
      return area;
    }
    if (this.streamErr) {
      say(fill(w.stream_failed, { err: firstLine(this.streamErr) }), "warn");
      return area;
    }
    if (!this.frame) {
      say(w.no_picture, "text_muted");
      return area;
    }
    const size = pictureSize(this.box, this.page);
    area.on_mouse_down("left", (e, cx) => this.mouseDown(e, cx))
      .on_mouse_down("right", (e, cx) => this.mouseDown(e, cx))
      .on_mouse_down("middle", (e, cx) => this.mouseDown(e, cx))
      .on_mouse_up("left", (e) => this.mouseUp(e))
      .on_mouse_up("right", (e) => this.mouseUp(e))
      .on_mouse_up("middle", (e) => this.mouseUp(e))
      .on_mouse_move((e) => this.mouseMove(e))
      .on_scroll_wheel((e, cx) => this.wheel(e, cx))
      .on_key_down((e, cx) => this.keyDown(e, cx));
    // Herdr loads a picture file before it draws it and shows nothing meanwhile, so a new frame alone blinks (Wilco's
    // look, 2026-12-18). The frame before it lies underneath until the new one has loaded; it is one of the kept files.
    const fixed = size.w > 0 && size.h > 0;
    const pic = (f) => (fixed ? image(f).w(size.w).h(size.h) : image(f).size_full()).absolute().top(0).left(0);
    const stack = fixed ? div().relative().w(size.w).h(size.h) : div().relative().size_full();
    const prev = underFrame(this.frames, this.frame);
    if (prev) stack.child(pic(prev));
    stack.child(pic(this.frame));
    area.child(stack);
    return area;
  }

  // strip: the confirm strip, at the foot, in place of the buttons while a command waits for Confirm. It shows the
  // exact command, the folder and the address, or the choice of configurations.
  strip(px) {
    const r = this.rules;
    const w = r.words;
    const c = this.confirm;
    const box = v_flex().id("browser-strip").w_full().flex_none().h(px).overflow_hidden().gap(r.strip.gap_px);
    if (c.choose) {
      box.child(this.ui(div().h(r.grid.row).flex().items_center(), 12, "text_muted").child(w.choose));
      const line = h_flex().gap(r.grid.gap).items_center().flex_wrap();
      c.plan.configs.forEach((n, i) => line.child(this.button("browser-pick-" + i, n, (e, cx) => this.pick(n, cx), !this.busy, true)));
      box.child(line);
    } else {
      // The lines wrap, so the command of launch.json shows whole (R3).
      c.lines.forEach((t) => box.child(this.mono(div().w_full().min_w(0).whitespace_normal().tooltip(t), 11, "text").child(t)));
    }
    const acts = h_flex().gap(r.grid.gap).items_center().flex_none()
      .child(this.button("browser-confirm", w.confirm, (e, cx) => this.doConfirm(cx), !c.choose && !this.busy, false, this.busy ? w.reading : ""))
      .child(this.button("browser-cancel", w.cancel, (e, cx) => this.cancel(cx), true, true));
    box.child(acts);
    return box;
  }

  // footButtons: Start preview, Reload, Stop for the worktree; in the full view also Stop all.
  footButtons(doc, win, folder, full) {
    const w = this.rules.words;
    const live = !!doc && doc.state === "live";
    const row = h_flex().gap(this.rules.grid.gap).items_center().flex_none().flex_wrap();
    row.child(this.button("browser-start", win || !folder ? w.start_preview : w.start_preview, (e, cx) => this.ask("preview", { folder: folder }, cx), !!folder && !this.busy, false, this.busy ? w.reading : w.empty_no_worktree));
    row.child(this.button("browser-reload", w.reload, () => this.reload(), !!win && !!this.sock, true));
    row.child(this.button("browser-stop", w.stop, (e, cx) => this.ask("preview_stop", { folder: folder }, cx), !!win && !this.busy, true));
    if (full) row.child(this.button("browser-stop-all", w.stop_all, (e, cx) => this.ask("stop", {}, cx), live && !this.busy, true));
    if (!doc || doc.state === "off") row.child(this.button("browser-start-browser", w.start_browser, (e, cx) => this.ask("start", {}, cx), !this.busy, true));
    return row;
  }

  // addressRow: with no launch.json the page area has an address field in its place.
  addressRow(folder) {
    const r = this.rules;
    const w = r.words;
    const open = (e, cx) => {
      const v = this.addr ? String(this.addr.value() || "").trim() : "";
      if (!v) return;
      if (!addressOk(v)) {
        this.message = w.bad_address;
        cx.notify();
        return;
      }
      this.message = "";
      this.ask("address", { folder: folder, url: v }, cx);
    };
    return h_flex().h(r.grid.row + r.grid.gap).flex_none().w_full().gap(r.grid.gap).items_center()
      .child(this.label(w.address_label))
      .child(div().flex_1().min_w(0).h(r.grid.row + 2).overflow_hidden().child(this.addr ? Input.new(this.addr) : div()))
      .child(this.button("browser-open-address", w.open_address, open, !!folder && !this.busy, true));
  }

  foot(doc, win, folder, full, rows) {
    const r = this.rules;
    const w = r.words;
    const foot = v_flex().id("browser-foot").w_full().flex_none().h(rows * r.grid.row).pt(r.grid.gap).gap(r.grid.gap).overflow_hidden();
    if (this.confirm) return this.strip(this.confirm.choose ? rows * r.grid.row : this.stripPx(this.confirm.lines)).pt(r.grid.gap);
    foot.child(this.footButtons(doc, win, folder, full));
    const warn = this.message || exposedLine(win);
    const line = warn || driverLine(r, doc, Date.now()) || (this.kind === "panel" ? w.foot_compact : "");
    foot.child(this.mono(div().h(r.grid.row).w_full().min_w(0).truncate().tooltip(line), 11, warn ? "warn" : "text_muted").child(line));
    return foot;
  }

  renderCompact(cx, st, doc, win, hidden) {
    const r = this.rules;
    const folder = this.folderNow();
    const name = lastPart(win ? win.folder : folder);
    const word = this.wordFor(doc, hidden, win);
    const body = v_flex().id("browser-panel").size_full().p(12).gap(r.grid.gap).on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run))
      .child(this.headRow([this.label(r.words.panel_label, "accent")], word, win, name, r.grid.row + r.grid.gap));
    if (this.noLaunchHere(folder) && !this.confirm) body.child(this.addressRow(folder));
    body.child(this.pageArea(st, doc, win, name, word));
    body.child(this.foot(doc, win, folder, false, this.confirm ? r.compact.strip_rows : r.compact.foot_rows));
    return body;
  }

  // renderFull: the full view: head row with Back, the worktrees with a page on the left, the page, the foot strip.
  renderFull(cx, st, doc, win, hidden) {
    const r = this.rules;
    const w = r.words;
    const folder = this.folderNow();
    const name = lastPart(win ? win.folder : folder);
    const word = this.wordFor(doc, hidden, win);
    const wins = doc && Array.isArray(doc.windows) ? doc.windows : [];
    const list = v_flex().id("browser-list").flex_1().min_h(0).w_full().overflow_y_scrollbar().track_scroll(this.listScroll);
    list.child(h_flex().h(r.grid.row).px(8).items_center().child(this.label(w.worktrees, "accent")));
    wins.forEach((x, i) => {
      const sel = win && x.folder === win.folder;
      list.child(h_flex().id("browser-win-" + i).h(r.grid.row).px(8).gap(8).items_center()
        .when(!!this.fh("win-" + i), (el) => el.track_focus(this.fh("win-" + i)))
        .bg(sel ? this.tok("surface_selected") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .on_click(() => { setShared("znd.browser.pick", x.folder); this.rcx.notify(); })
        .on_key_down((e, cx2) => { if (e.keystroke === "enter") { setShared("znd.browser.pick", x.folder); cx2.notify(); } })
        .child(this.cond(div().flex_1().min_w(0).truncate().tooltip(x.folder), 12, "text").child(lastPart(x.folder)))
        .child(this.mono(div().flex_none(), 11, "text_muted").child(x.server && x.server.state && x.server.state !== "none" ? x.server.state : "")));
    });
    if (wins.length === 0) list.child(this.ui(div().px(8).h(r.grid.row), 11, "text_muted").child(fill(w.count_pages, { n: 0 })));
    const listCol = v_flex().id("browser-listcol").w(r.full.list_px).flex_none().h_full().min_h(0).child(list);
    const middle = v_flex().flex_1().min_w(0).h_full().gap(r.grid.gap);
    if (this.noLaunchHere(folder) && !this.confirm) middle.child(this.addressRow(folder));
    middle.child(this.pageArea(st, doc, win, name, word));
    return v_flex().id("browser-root").size_full().bg(this.tok("surface")).p(r.grid.gap).gap(r.grid.gap)
      .on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run))
      .child(this.headRow([this.button("browser-back", w.back, () => this.back(), true, true)], word, win, name, r.grid.row + r.grid.gap))
      .child(h_flex().id("browser-body").flex_1().min_h(0).gap(r.grid.gap).child(listCol).child(middle))
      .child(this.foot(doc, win, folder, true, this.confirm ? r.compact.strip_rows : r.full.foot_rows))
      .on_mouse_down("back", () => this.back())
      .on_window_mouse_up("back", () => this.back());
  }
}
