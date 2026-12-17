// Render driver of the modrender test. Usage: node driver.js <appHome> <mod> <casesJson> <fixturesFile>
// It loads one mod's main.js with a stub of the host kit, builds the view of each case in one state, and
// prints one JSON line per case: {view, state, error}. The stub throws, as the host does, when a size or
// number argument is not a finite number and when one element is added to a parent twice.
"use strict";
const fs = require("fs");
const path = require("path");
const realLog = console.log;
const [appHome, mod, casesJson, fixturesFile] = process.argv.slice(2);
// a long case list would pass the Windows command line limit, so "@file" names a file that holds the list
const cases = JSON.parse(casesJson.startsWith("@") ? require("fs").readFileSync(casesJson.slice(1), "utf8") : casesJson);
const fixtures = fs.existsSync(fixturesFile) ? JSON.parse(fs.readFileSync(fixturesFile, "utf8")) : {};

// Style methods whose arguments are lengths or numbers. A string must carry its unit.
const LENGTH = new Set(["h", "w", "min_w", "min_h", "max_w", "max_h", "size", "p", "px", "py", "pt", "pb", "pl", "pr",
  "m", "mx", "my", "mt", "mb", "ml", "mr", "gap", "gap_x", "gap_y", "text_size", "rounded", "rounded_t", "rounded_b",
  "rounded_l", "rounded_r", "rounded_tl", "rounded_tr", "rounded_bl", "rounded_br", "opacity", "flex_basis", "top",
  "left", "right", "bottom", "line_height", "border_width", "flex_grow", "flex_shrink"]);
const UNIT = /^-?\d+(\.\d+)?(px|rem|%)$/;
const OPEN = Symbol("parent");

function checkLength(name, args) {
  if (args.length === 0) return;
  const v = args[0];
  if (typeof v === "number" && Number.isFinite(v)) return;
  if (typeof v === "string" && (UNIT.test(v) || (v === "auto" && name !== "rounded"))) return;
  throw new Error("expected a number, got " + (v === undefined || v === null ? "nil" : typeof v + " " + String(v)) + " in " + name + "()");
}

let made = 0;
let sizeHandlers = [];
let ids = [];
let marks = 0;
let timers = [];
let minText = Infinity;
function el(tag) {
  made++;
  const self = { tag, [OPEN]: null };
  const handler = {
    get(t, prop) {
      if (prop in t) return t[prop];
      if (typeof prop === "symbol" || prop === "then" || prop === "toJSON") return undefined;
      if (prop === "on_size_change") return (fn) => { sizeHandlers.push(fn); return proxy; };
      if (prop === "loop") return (name, o) => { if (name === "opacity" && o && o.period === 900 && o.from === 0.25) marks++; return proxy; };
      if (prop === "id") return (v) => { ids.push(String(v)); return proxy; };
      if (prop === "when") return (cond, fn) => (cond ? fn(proxy) || proxy : proxy);
      if (prop === "hover" || prop === "active" || prop === "focus" || prop === "focus_visible") return (fn) => { if (typeof fn === "function") fn(el("style")); return proxy; };
      if (prop === "child") return (c) => { if (self[OPEN]) throw new Error("element `" + tag + "` was already added to a parent"); adopt(proxy, c); return proxy; };
      if (prop === "children") return (cs) => { if (self[OPEN]) throw new Error("element `" + tag + "` was already added to a parent"); for (const c of (Array.isArray(cs) ? cs : [cs])) adopt(proxy, c); return proxy; };
      return (...args) => {
        if (LENGTH.has(prop)) checkLength(prop, args);
        if (prop === "text_size" && typeof args[0] === "number") minText = Math.min(minText, args[0]);
        return proxy;
      };
    },
  };
  const proxy = new Proxy(self, handler);
  return proxy;
}

function adopt(parent, c) {
  if (process.env.MODRENDER_TEXT && typeof c === "string") process.stderr.write("  text: " + c + "\n");
  if (c === null || c === undefined || typeof c !== "object") return;
  if (c[OPEN]) throw new Error("element `" + c.tag + "` was already added to a parent");
  c[OPEN] = parent;
}

const builder = (tag) => (...a) => el(tag);
const div = builder("div"), v_flex = builder("v_flex"), h_flex = builder("h_flex"), svg = builder("svg"), image = builder("image");
const handle = () => ({ offset: () => ({ x: 0, y: 0 }), viewport_size: () => ({ width: 400, height: 300 }), content_size: () => ({ width: 400, height: 300 }), set_offset() {}, scroll_to_item() {} });
const ScrollHandle = { new: handle };
const Input = { new: () => el("input") };
const InputState = { new: () => new Proxy({ value: () => "", on: () => ({}), set_value() {}, focus() {} }, { get: (t, k) => (k in t ? t[k] : () => ({})) }) };
const Checkbox = { new: () => el("checkbox") };
class View { }

const colors = new Proxy({}, { get: (t, k) => (typeof k === "string" ? "#336699" : undefined) });

function makeHost(state, view, c0) {
  const calls = [];
  const store = {};
  const fx = (fixtures[mod] || {})[c0.fx || state] || [];
  const never = new Promise(() => {});
  const world = !c0.bare && (state === "full" || state === "partial" || state === "loading");
  function answer(argv) {
    const joined = argv.join(" ");
    for (const f of fx) if (joined.includes(f.match)) return f.hang ? never :  { exit_code: f.exit_code || 0, stdout: f.stdout, stderr: f.stderr || "", code: f.exit_code || 0 };
    if (state === "error") return { exit_code: 1, code: 1, stdout: "", stderr: "fixture: the command failed" };
    return { exit_code: 0, code: 0, stdout: state === "empty" ? "{}" : "{}", stderr: "" };
  }
  const sleepMs = (ms) => new Promise((r) => setTimeout(r, ms));
  const sockets = [];
  const written = [];
  const unlinked = [];
  const WebSocket = { connect: async (url) => {
    const sock = { url, sent: [], closed: false, queue: [], waiter: null,
      push(m) { if (this.waiter) { const w = this.waiter; this.waiter = null; w(m); } else this.queue.push(m); },
      read() { if (this.queue.length) return Promise.resolve(this.queue.shift()); return new Promise((r) => { this.waiter = r; }); },
      // A write takes a moment, as on the real socket; a second write that starts before the first ends is counted (R9 of the blind check of run B52).
      inflight: 0, maxInflight: 0,
      async write(d) { this.inflight++; this.maxInflight = Math.max(this.maxInflight, this.inflight); await sleepMs(1); this.sent.push(JSON.parse(d)); this.inflight--; }, async close() { this.closed = true; } };
    sockets.push(sock);
    return sock;
  } };
  const host = {
    sleepMs, sockets, written, unlinked, WebSocket, Buffer,
    writeFile: async (p) => { written.push(p); }, unlink: async (p) => { unlinked.push(p); }, mkdir: async () => {},
    dirFiles: c0.dir_files || [], readdir: async () => host.dirFiles.slice(), execLog: [], execHook: null, sizeHandlers: () => sizeHandlers, timers: () => timers,
    hiddenNow: !!c0.hidden,
    appHome: () => appHome, home: () => appHome + "/home", checking: () => !c0.live,
    theme: () => colors, themes: () => [], settings: () => Object.assign({ theme: "night", rail: "text" }, c0.settings || {}), fonts: () => [],
    props: () => ({ view }), shared: (k) => store[k], setShared: (k, v) => { store[k] = v; },
    run: (name, args) => { calls.push({ name, args }); return null; },
    exec: (cmd, args) => {
      host.execLog.push([cmd, ...(args || [])].join(" "));
      const hooked = host.execHook ? host.execHook([cmd, ...(args || [])]) : undefined;
      if (hooked !== undefined) return Promise.resolve(hooked);
      return state === "loading" ? never : Promise.resolve(answer([cmd, ...(args || [])]));
    },
    readTextFile: async (p) => {
      // The burn snapshot file the writer keeps: fresh in the full and partial states, absent otherwise.
      if (p.endsWith("/.burnmon/snapshot.json")) {
        const snap = (fixtures.burn || {}).snapshot;
        return snap && (state === "full" || state === "partial") ? JSON.stringify(snap).replace("{now}", new Date().toISOString()) : null;
      }
      if (state === "loading" && (!p.startsWith(appHome) || !/(rules\.json|znd\.json|mod\.json|catalog\.json)$/.test(p))) return never;
      try { return fs.readFileSync(p, "utf8"); } catch (e) { return null; }
    },
    writeTextFile: async () => null, watchFolder: () => Object.assign(never, { stop() {} }), pickFolder: async () => null,
    agents: () => (world ? fixtures.world.agents.slice(0, c0.n === undefined ? 99 : c0.n) : []), spaces: () => (world ? fixtures.world.spaces : []), terminals: () => (world ? fixtures.world.terminals : []), panes: () => [],
    focused: () => (world ? { space: "s1", tab: "t1", pane: "p1", terminal: "s1/t1/p1", shown: null, agent: "s1/t1/p1", cwd: "C:/fixture/project-a" } : null), window: () => ({ width: 1152, height: 648, visible: !host.hiddenNow }),
  };
  host.calls = calls;
  return host;
}

let inRender = 0;

function cxStub(pending) {
  const cx = {
    notify() {}, stop_propagation() {}, write_to_clipboard() {}, focus_handle: () => {
      // The real host refuses a focus handle made during render (S1 of the blind check of run B52): a mod makes its handles in init.
      if (inRender > 0) throw new Error("cx.focus_handle() cannot run during render");
      return { focus() {}, is_focused: () => false };
    },
    spawn(fn) { pending.push(Promise.resolve().then(() => fn(cx))); },
    timer: { every(ms, fn) { timers.push(fn); } },
  };
  return cx;
}

function loadClass(host) {
  let src = fs.readFileSync(path.join(appHome, "mods", mod, "main.js"), "utf8");
  src = src.replace(/^import .*$/gm, "").replace(/export default class (\w+) extends View/, "const Mod = class $1 extends View");
  const names = ["View", "div", "image", "svg", "v_flex", "h_flex", "ScrollHandle", "Input", "InputState", "Checkbox", ...Object.keys(host)];
  const fn = new Function(...names, src + "\nMod.__eval = (s) => eval(s);\nreturn Mod;");
  return fn(View, div, image, svg, v_flex, h_flex, ScrollHandle, Input, InputState, Checkbox, ...Object.keys(host).map((k) => host[k]));
}

(async () => {
  for (const c of cases) {
    let error = ""; made = 0; marks = 0; minText = Infinity; timers = []; let inst0 = null; let host0 = null; let cx0 = null;
    // A mod catches a draw failure and says it in the view (rule 20); the refusal still counts here.
    const logged = [];
    console.log = (...a) => { logged.push(a.join(" ")); };
    try {
      const host = makeHost(c.state, c.view, c); host0 = host;
      if (c.scene) host.setShared("znd.scene", c.scene);
      for (const k of Object.keys(c.shared || {})) host.setShared(k, String(c.shared[k]).replace("{now}", String(Date.now())));
      const Mod = loadClass(host);
      const pending = [];
      const cx = cxStub(pending); cx0 = cx;
      const inst = new Mod(); inst0 = inst;
      const drawn = inst.render.bind(inst);
      inst.render = (rcx) => { inRender++; try { return drawn(rcx); } finally { inRender--; } };
      inst.init({ view: c.view }, cx);
      await Promise.race([Promise.allSettled(pending), new Promise((r) => setTimeout(r, 150))]);
      sizeHandlers = [];
      let out = inst.render(cx);
      if (!out) throw new Error("render returned nothing");
      // A live case lets the poll timer fire once after the first draw, as the host does, so the reads run and the
      // rows draw from the fixture data.
      if (c.live) {
        for (const f of timers.slice()) f(cx);
        await Promise.race([Promise.allSettled(pending.slice()), new Promise((r) => setTimeout(r, 150))]);
        await new Promise((r) => setTimeout(r, 20));
        out = inst.render(cx);
      }
      // The host reports the size of a sized element after its first draw, then the view draws again.
      for (const size of (c.sizes || [{ width: 1000, height: 600 }, { width: 380, height: 260 }, { width: 380, height: 260 }])) {
        const hs = sizeHandlers.slice();
        for (const h of hs) h(size, cx);
        sizeHandlers = [];
        out = inst.render(cx);
      }
    } catch (e) {
      error = String((e && e.message) || e);
    }
    let result = null;
    if (host0) host0.renderIds = () => { ids = []; inst0.render(cx0); return ids.slice(); };
    if (!error && c.act) {
      try { host0.calls.length = 0; result = await new Function("inst", "host", "cx", "return (async () => {" + c.act + "})();")(inst0, host0, cx0); } catch (e) { error = "act: " + String((e && e.message) || e); }
    }
    const refusal = logged.find((l) => /expected a number|already added to a parent/.test(l));
    if (!error && refusal) error = refusal;
    realLog(JSON.stringify({ marks, result, calls: host0 ? host0.calls : [], view: c.view, scene: c.scene || "", state: c.state, error, elements: made, min_text: minText === Infinity ? 0 : minText, kind: inst0 && inst0.scene ? inst0.scene.kind : "" }));
  }
  process.exit(0);
})();
