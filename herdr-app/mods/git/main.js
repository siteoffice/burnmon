// git: the Herdr mod of the Git panel. One file, two views chosen by props.view: panel (the compact
// panel in the panel column of the cockpit) and git (the full view in the centre stack).
//
// It reads `znd git list --json` (one reader with a cache of 30 s, set by the setting git_read) and only
// while one of its views shows. The stage line of every repo comes from internal\centre, the rule the
// Control Centre Git page uses; this file works out no stage. The five
// buttons (Save, Share, Land, Tag, Sync) run `znd git <recipe> --cwd <repo>` with the flags below and
// --dry-run, show the snippet, and after a Confirm run the same argument list with --yes. The mod runs
// only `znd`, never a shell, and writes no file. Land needs a second press on its Confirm button.
//
// The pure rules sit at the top as plain functions (fitsTable, saveChecks, buildArgv, exitText, the
// strip steps, applyTick, gridPlan); the Go tests run them in node. The class below only draws and calls
// them. Words, limits and argument templates live in rules.json.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, Input, InputState, Checkbox } from "gpui-base";
import { appHome, home, exec, readTextFile, checking, theme, run, props, shared, setShared, terminals, spaces, panes, focused, window } from "herdr";

// The shared slots: the data both views read, the pick the compact view hands to the full view.
const SLOT = "znd.git.state";
const PICK = "znd.git.pick";
const PROGRAM = "znd";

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

function fill(text, values) {
  let out = String(text);
  for (const k of Object.keys(values)) out = out.split("{" + k + "}").join(String(values[k]));
  return out;
}

function firstLine(text) {
  return String(text || "").split("\n").map((l) => l.trim()).filter((l) => l.length > 0)[0] || "";
}

// stageOf: one stage of a repo's lane, from the snapshot.
function stageOf(repo, name) {
  return ((repo && repo.lane) || []).find((s) => s.stage === name) || { stage: name, state: "off", note: "" };
}

// fitsTable: which of the five buttons fit a repo, and the reason a button is off (C3). The state of
// each stage is BurnMon's; the table only reads it.
function fitsTable(rules, repo) {
  const why = rules.off_reasons;
  const on = { on: true, reason: "" };
  const off = (reason) => ({ on: false, reason: reason });
  const detached = !!repo.detached;
  const out = {};
  if (repo.missing) {
    for (const k of ["save", "share", "land", "tag", "sync"]) out[k] = off(rules.words.repo_missing);
    return out;
  }
  if (repo.conflicts > 0) out.save = off(why.conflicts);
  else if (stageOf(repo, "Changes").state === "done") out.save = off(why.nothing_to_save);
  else out.save = on;
  if (detached) out.share = off(why.detached);
  else if (stageOf(repo, "Saved").state === "done" && stageOf(repo, "Shared").state === "done") out.share = off(why.nothing_to_share);
  else out.share = on;
  if (detached) out.land = off(why.detached);
  else if (!repo.github) out.land = off(why.no_github);
  else if (repo.prs < 0) out.land = off(why.prs_not_read);
  else if (stageOf(repo, "Review").state === "done" && stageOf(repo, "Merged").state === "done") out.land = off(why.nothing_to_share);
  else if (repo.prs === 0) out.land = off(why.no_pr);
  else out.land = on;
  out.tag = stageOf(repo, "Released").state === "done" ? off(why.released) : on;
  out.sync = repo.behind > 0 ? on : off(why.not_behind);
  return out;
}

// isUnsafePath: a path the ZND program refuses and the mod never passes: ".", "*", "-A", "--all", an
// absolute path, or one that starts with a dash.
function isUnsafePath(rules, p) {
  const s = String(p);
  if (rules.never_paths.indexOf(s) >= 0) return true;
  return s === "" || s[0] === "/" || s[0] === "\\" || s[0] === "-" || /^[A-Za-z]:/.test(s);
}

// savePaths: the paths to pass to Save, only from the repo's own files list, in that order.
function savePaths(rules, files, checked) {
  return (files || []).filter((f) => checked && checked[f] === true && !isUnsafePath(rules, f));
}

// saveChecks: the reason Save cannot go yet, "" when it can. The same two message checks the ZND program
// makes (72 characters, no closing period), so the reason shows before the dry run.
function saveChecks(rules, paths, message) {
  const why = rules.off_reasons;
  const m = String(message || "");
  if (paths.length === 0) return why.no_files;
  if (m.trim() === "") return why.no_message;
  if (m.length > rules.message_max) return fill(why.message_long, { max: rules.message_max });
  if (m.charAt(m.length - 1) === ".") return why.message_period;
  return "";
}

// tagChecks: a tag needs a value, and the message passes the same two checks as Save.
function tagChecks(rules, tag, message) {
  const why = rules.off_reasons;
  const m = String(message || "");
  if (String(tag || "").trim() === "") return why.no_tag;
  if (m.length > rules.message_max) return fill(why.message_long, { max: rules.message_max });
  if (m.charAt(m.length - 1) === ".") return why.message_period;
  return "";
}

// buildArgv: the argument list after the program name. mode is rules.mode_dry or rules.mode_yes. The
// program is always znd (PROGRAM); nothing here starts a shell.
function buildArgv(rules, recipe, repo, form, mode) {
  const argv = ["git", recipe, "--cwd", repo.path];
  if (recipe === "save") {
    argv.push("--files");
    for (const p of savePaths(rules, repo.files, form.checked)) argv.push(p);
    argv.push("--message", String(form.message || ""));
  } else if (recipe === "tag") {
    argv.push("--tag", String(form.tag || "").trim(), "--message", String(form.message || ""));
  }
  argv.push(mode);
  return argv;
}

// exitText: the one result line of an exit code of `znd git` (codes 0, 1, 2 and 5; 3 and 4 belong to `answer`).
function exitText(rules, code, stderr) {
  const t = rules.exit_text;
  const line = firstLine(stderr);
  if (code === 0) return t["0"];
  if (code === 1) return t["1"] + (line ? ": " + line : "");
  if (code === 2) return t["2"] + (line ? ": " + line : "");
  if (code === 5) return t["5"] + line;
  return fill(t.other, { code: code }) + (line ? ": " + line : "");
}

// strip steps: the confirm strip is a plain object, or null when empty ("Pick a button on a repo").
// phase: "form" (Save and Tag wait for their form), "dry" (the dry run runs), "ready" (snippet shown,
// Confirm on), "refused" (the dry run refused, no Confirm), "running", "done".
function stripPick(rules, repo, recipe, keep) {
  const form = recipe === "save" || recipe === "tag";
  const prev = keep && keep.repoId === repo.id && keep.recipe === recipe ? keep : null;
  return {
    repoId: repo.id, recipe: recipe, phase: form ? "form" : "dry", armed: false,
    snippet: "", expect: "", err: "", result: "",
    message: prev ? prev.message : "", tag: prev ? prev.tag : "", checked: prev ? prev.checked : {},
  };
}

function stripCopy(s, patch) {
  return Object.assign({}, s, patch);
}

// stripEdit: a change of the form drops a snippet already shown, so Confirm always matches what the
// strip displays. Phases other than ready and refused stay.
function stripEdit(s, patch) {
  if (!s) return s;
  const next = stripCopy(s, patch);
  if (s.phase === "ready" || s.phase === "refused") {
    next.phase = "form";
    next.snippet = "";
    next.expect = "";
    next.err = "";
    next.armed = false;
  }
  return next;
}

// stripOnDry: the dry run came back. Exit 0 puts the snippet in the strip; any other code refuses and
// shows the reason (exit 5 is "Refused: ..."), and no Confirm shows.
function stripOnDry(rules, s, res) {
  if (!s || s.phase !== "dry") return s;
  if (res.code === 0) {
    const lines = String(res.stdout || "").split("\n").map((l) => l.replace(/\s+$/, ""));
    const expect = lines.filter((l) => l.indexOf("# expect: ") === 0).map((l) => l.slice(10))[0] || "";
    const snippet = lines.filter((l) => l.trim() !== "" && l.indexOf("# expect: ") !== 0).join("\n");
    return stripCopy(s, { phase: "ready", snippet: snippet, expect: expect, err: "" });
  }
  return stripCopy(s, { phase: "refused", err: exitText(rules, res.code, res.stderr) });
}

// stripConfirm: a press on Confirm. Returns the next strip and whether the --yes run starts now. Land
// needs two presses: the first arms the button, the second runs. Nothing runs from any other phase.
function stripConfirm(s) {
  if (!s || s.phase !== "ready") return { strip: s, run: false };
  if (s.recipe === "land" && !s.armed) return { strip: stripCopy(s, { armed: true }), run: false };
  return { strip: stripCopy(s, { phase: "running" }), run: true };
}

// stripKey: Esc clears the strip. Enter equals Confirm, but never for Land and never while the message
// field has the keyboard.
function stripKey(s, key, textFocused) {
  if (!s) return { strip: s, run: false };
  if (key === "escape") return { strip: null, run: false };
  if (key === "enter" && !textFocused && s.recipe !== "land") return stripConfirm(s);
  return { strip: s, run: false };
}

// keyOutcome: what a key press does to the strip. "confirm" starts the --yes run, "clear" empties the
// strip, "none" does nothing. The key handler of the full view acts on this word and on nothing else.
function keyOutcome(s, key, textFocused) {
  const out = stripKey(s, key, textFocused);
  if (out.run) return "confirm";
  if (s && out.strip === null) return "clear";
  return "none";
}

// stripClickAway: a click elsewhere resets a half-confirmed Land to the dry run step; any other strip stays.
function stripClickAway(s) {
  return s && s.recipe === "land" && s.armed ? null : s;
}

// landNote: the line a ready Land strip shows next to the snippet: the Review stage note and the open
// pull request count, so the press names what it merges.
function landNote(rules, repo) {
  const w = rules.words;
  const note = stageOf(repo, "Review").note || w.land_review_none;
  const prs = repo.prs < 0 ? w.land_prs_unread : fill(w.land_prs, { n: repo.prs });
  return fill(w.land_review, { note: note }) + ", " + prs;
}

// stripCancel clears the strip and runs nothing.
function stripCancel() {
  return { strip: null, run: false };
}

// stripSelect: a new repo selection resets a strip that belongs to another repo.
function stripSelect(s, repoId) {
  return s && s.repoId !== repoId ? null : s;
}

// stripDone: the --yes run ended; one result line from the exit code.
function stripDone(rules, s, res) {
  if (!s) return s;
  return stripCopy(s, { phase: "done", result: exitText(rules, res.code, res.stderr) });
}

// snapState: what the data says. missing: znd gave no answer. off: the setting git_read is off. bad: an
// answer without repos. line: nothing was read and the answer says why (no folder to scan). ok: repos,
// and stale once read_at is older than stale_after_s.
function snapState(rules, snap, nowMs) {
  if (!snap) return { kind: "missing" };
  if (snap.setting === "off") return { kind: "off" };
  if (!Array.isArray(snap.repos)) return { kind: "bad" };
  const read = Date.parse(snap.read_at);
  if (!isFinite(read) && snap.line) return { kind: "line", line: snap.line };
  const age = isFinite(read) ? Math.max(0, (nowMs - read) / 1000) : null;
  return { kind: "ok", ageSec: age, stale: age === null || age > rules.stale_after_s };
}

// tickMark: the indicator of a Save row. The Checkbox has no styling, so the mod draws it (rules.tick_marks).
// detailExtra: the lines of the right half under the six stages: the open branches (name, kind, where each
// stops) and the worktrees (name, branch, changed count or "clean", the sessions in its folder). An empty list
// gets one plain line, so the half never reads as broken (rule 20).
function detailExtra(rules, repo) {
  const w = rules.words;
  const branches = (repo.open_branches || []).map((b) => ({ text: b.name + " (" + (b.kind || "branch") + ")", note: b.note || "" }));
  if (branches.length === 0) branches.push({ text: w.no_open_branches, note: "" });
  const worktrees = (repo.worktrees || []).map((x) => {
    const where = x.detached || !x.branch ? w.detached : x.branch;
    const state = x.missing ? w.worktree_missing : x.dirty > 0 ? fill(w.worktree_dirty, { n: x.dirty }) : w.worktree_clean;
    const note = [state].concat(x.main ? [w.worktree_main] : [], x.sessions || []).join(", ");
    return { text: x.name + " on " + where, note: note };
  });
  if (worktrees.length === 0) worktrees.push({ text: w.no_worktrees, note: "" });
  return { branches: branches, worktrees: worktrees };
}

function tickMark(rules, on) {
  return on ? rules.tick_marks.on : rules.tick_marks.off;
}

// hiddenPublished: how many published repos the compact list leaves out (it lists the open ones only).
function hiddenPublished(repos) {
  return repos.filter((r) => r.published).length;
}

// isShown: whether a view of this mod shows. The compact view (kind panel) shows while the panel column
// holds Git; the full view (kind git) shows while the centre stack holds Git. A hidden view reads nothing.
function isShown(kind, panel, view) {
  return kind === "panel" ? String(panel || "") === "git" : String(view || "") === "git";
}

// applyTick: a data tick replaces the repos and the freshness. The strip, with its typed message and
// ticked files, is the same object after the tick: nothing a user typed is lost.
function applyTick(model, snap, nowMs) {
  return Object.assign({}, model, { snap: snap, atMs: nowMs, repos: (snap && snap.repos) || [] });
}

// countLine: "<n> repos, <m> open, <p> published", and "stale, <age>" when the snapshot is stale.
function countLine(rules, repos, st) {
  const w = rules.words;
  const open = repos.filter((r) => !r.published).length;
  const parts = [fill(w.repos, { n: repos.length }), fill(w.open_repos, { m: open }), fill(w.published, { p: repos.length - open })];
  if (st && st.kind === "ok" && st.stale) parts.push(w.stale + ", " + (st.ageSec === null ? w.age_unknown : fmtAge(rules, st.ageSec)));
  return parts.join(", ");
}

// gridH: the height of n whole grid rows (n rows and n-1 gaps).
function gridH(rules, n) {
  return n * rules.grid.row + Math.max(0, n - 1) * rules.grid.gap;
}

// gridPlan: the compact panel as children of whole grid rows. Each child is {rows, top, height}; the
// top and the height are whole rows plus gaps, so a card spans whole rows (A9).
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

// compactRows: the row count of each child of the compact panel: the label row, one card per open repo
// (the first with its button row), the foot line.
function compactRows(rules, openCount) {
  const n = Math.min(openCount, rules.compact.max_cards);
  const rows = [1];
  for (let i = 0; i < n; i++) rows.push(i === 0 ? rules.compact.card_rows_first : rules.compact.card_rows);
  rows.push(1);
  return rows;
}

// lastFolder is the last folder name of a path, for the repo name fallback.
function lastFolder(p) {
  const s = String(p || "").split("\\").join("/").replace(/\/+$/, "");
  return s.slice(s.lastIndexOf("/") + 1);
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

// znd is the only place a program starts: the program znd with one fixed argument list. While herdr-app
// check loads the mod nothing starts. The program runs by its bare name, so Herdr must have started
// with znd on its PATH; otherwise the run is "program not found" and the strip says so.
async function znd(rules, argv) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  try {
    return await exec(PROGRAM, argv, { timeout: rules.timeout_ms });
  } catch (e) {
    return { code: -1, stdout: "", stderr: String(e), rejected: true };
  }
}

// rejectedText: a refused start in plain words plus the first error line (a timeout is not "not found").
function rejectedText(rules, stderr) {
  const w = rules.words;
  const s = String(stderr || "");
  const words = /time(d)? ?out/i.test(s) ? w.timeout : /not found|no such file|cannot find|not installed/i.test(s) ? w.no_znd : w.znd_failed;
  const line = firstLine(s);
  return words + (line ? ": " + line : "");
}

export default class Git extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "git";
    this.rules = null;
    this.tokens = {};
    this.tokensOk = false;
    this.missingTokens = {};
    this.busy = false;
    this.selected = "";
    this.strip = null;
    this.lastPick = 0;
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    this.focus = cx.focus_handle();
    for (let i = 0; i < 24; i++) this.fhPool.push(cx.focus_handle());
    // The text fields are retained state, made once in makeFields (after the rules are read) and never in render.
    this.msgState = null;
    this.tagState = null;
    this.msgFocused = false;
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      await this.refresh();
      cx2.notify();
      if (checking()) return;
      this.startWatching(cx2);
    });
  }

  async loadStatic() {
    const r = await readText(appHome() + "/mods/git/rules.json");
    this.rules = r.text ? parseJson(r.text) : null;
    const t = await readText(appHome() + "/tokens/znd.json");
    const tf = t.text ? parseJson(t.text) : null;
    this.tokens = (tf && tf.tokens) || {};
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
    this.makeFields();
  }

  // makeFields: the Save and Tag text fields, with the placeholders of rules.json. Made once, so a redraw
  // keeps what was typed.
  makeFields() {
    if (!this.rules || this.msgState) return;
    const w = this.rules.words;
    try {
      this.msgState = InputState.new({ placeholder: w.message_placeholder });
      this.tagState = InputState.new({ placeholder: w.tag_placeholder });
      this.msgState.on("change", () => this.onForm());
      this.tagState.on("change", () => this.onForm());
      this.msgState.on("focus", () => { this.msgFocused = true; });
      this.msgState.on("blur", () => { this.msgFocused = false; });
      this.tagState.on("focus", () => { this.msgFocused = true; });
      this.tagState.on("blur", () => { this.msgFocused = false; });
    } catch (e) {
      console.log("git: text fields not available: " + e);
    }
  }

  cur() {
    return shared(SLOT) || { snap: null, atMs: 0, err: "", repos: [] };
  }

  // shows: whether a view of this mod shows now (see isShown).
  shows() {
    return isShown(this.kind, shared("znd.panel"), shared("znd.view"));
  }

  // refresh runs `znd git list --json` and keeps the answer in the shared slot for both views. znd serves
  // its own cache for 30 s, so a call inside that time is cheap; force adds --refresh. A failed run keeps
  // the last answer and names the reason.
  async refresh(force) {
    if (!this.rules || this.busy) return;
    this.busy = true;
    try {
      const res = await znd(this.rules, ["git", "list", "--json"].concat(force ? ["--refresh"] : []));
      let snap = null;
      let err = "";
      if (res.rejected) err = rejectedText(this.rules, res.stderr);
      else if (res.code !== 0) err = exitText(this.rules, res.code, res.stderr);
      else {
        snap = parseJson(res.stdout);
        if (!snap) err = "znd git list did not print JSON";
      }
      setShared(SLOT, Object.assign(applyTick(this.cur(), snap || this.cur().snap, Date.now()), { err: err }));
    } finally {
      this.busy = false;
    }
  }

  // wake: the first draw after a view starts to show reads at once, so the list is not 5 s late.
  wake(cx) {
    if (!this.shows()) {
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

  // A 5 s data timer, and only while a view of this mod shows. Nothing else reads.
  startWatching(cx) {
    cx.timer.every(this.rules.poll_ms, (cx2) => {
      const w = window();
      if (w && w.visible === false) return;
      if (!this.shows()) {
        this.wasShown = false;
        return;
      }
      cx2.spawn(async (cx3) => {
        if (!this.tokensOk) await this.loadStatic();
        await this.refresh();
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

  repos() {
    return this.cur().repos || [];
  }

  repoById(id) {
    return this.repos().find((r) => r.id === id) || null;
  }

  // The form: what the user typed, kept in the strip object. A change drops a snippet already shown.
  onForm() {
    if (!this.strip || !this.msgState) return;
    this.strip = stripEdit(this.strip, { message: this.msgState.value(), tag: this.tagState ? this.tagState.value() : "" });
    if (this.rcx) this.rcx.notify();
  }

  formOf() {
    const s = this.strip;
    return { message: s ? s.message : "", tag: s ? s.tag : "", checked: s ? s.checked : {} };
  }

  // pickRecipe: a press on one of the five buttons for a repo. Save and Tag wait for their form; the
  // others run their dry run at once. A new press replaces the strip.
  pick(repo, recipe, cx) {
    this.selected = repo.id;
    this.strip = stripPick(this.rules, repo, recipe, this.strip);
    if (this.msgState && (!this.strip.message)) this.msgState.set_value("");
    if (this.tagState && (!this.strip.tag)) this.tagState.set_value("");
    if (this.strip.phase === "dry") this.dryRun(repo, cx);
    cx.notify();
  }

  // dryRun: the same argument list as the Confirm, with --dry-run. The result goes into the strip.
  dryRun(repo, cx) {
    const s = this.strip;
    const argv = buildArgv(this.rules, s.recipe, repo, this.formOf(), this.rules.mode_dry);
    cx.spawn(async (cx2) => {
      const res = await znd(this.rules, argv);
      if (!this.strip || this.strip.repoId !== s.repoId || this.strip.recipe !== s.recipe) return;
      this.strip = res.rejected
        ? stripCopy(this.strip, { phase: "refused", err: rejectedText(this.rules, res.stderr) })
        : stripOnDry(this.rules, this.strip, res);
      cx2.notify();
    });
  }

  // showSnippet: the Show snippet button of the Save and Tag forms runs the dry run once the form is valid.
  showSnippet(cx) {
    const repo = this.strip ? this.repoById(this.strip.repoId) : null;
    if (!repo || !this.strip || this.strip.phase !== "form" || this.formReason(repo)) return;
    this.strip = stripCopy(this.strip, { phase: "dry" });
    this.dryRun(repo, cx);
    cx.notify();
  }

  formReason(repo) {
    const s = this.strip;
    if (!s) return "";
    if (s.recipe === "save") return saveChecks(this.rules, savePaths(this.rules, repo.files, s.checked), s.message);
    if (s.recipe === "tag") return tagChecks(this.rules, s.tag, s.message);
    return "";
  }

  // confirm: a press on Confirm (or Enter, not for Land). The --yes run starts once; the result is one line.
  confirm(cx, viaKey) {
    const out = viaKey ? stripKey(this.strip, "enter", this.msgFocused) : stripConfirm(this.strip);
    this.strip = out.strip;
    cx.notify();
    if (!out.run) return;
    const s = this.strip;
    const repo = this.repoById(s.repoId);
    if (!repo) return;
    const argv = buildArgv(this.rules, s.recipe, repo, this.formOf(), this.rules.mode_yes);
    cx.spawn(async (cx2) => {
      const res = await znd(this.rules, argv);
      const r = res.rejected ? { code: -1, stderr: rejectedText(this.rules, res.stderr) } : res;
      if (this.strip && this.strip.repoId === s.repoId) this.strip = stripDone(this.rules, this.strip, r);
      // After a result the panel forces one redraw from a fresh read.
      await this.refresh(true);
      cx2.notify();
    });
  }

  cancel(cx) {
    this.strip = stripCancel().strip;
    cx.notify();
  }

  selectRepo(id, cx) {
    this.selected = id;
    this.strip = stripSelect(this.strip, id);
    this.focus.focus();
    cx.notify();
  }

  // The compact view hands a pick to the full view through the shared slot; the full view takes it once.
  takePick(cx) {
    const raw = shared(PICK);
    if (!raw || this.kind !== "git") return;
    const p = typeof raw === "string" ? parseJson(raw) : raw;
    if (!p || !(p.seq > this.lastPick)) return;
    this.lastPick = p.seq;
    const repo = this.repoById(p.repoId);
    if (repo && this.rules.recipes.indexOf(p.recipe) >= 0) this.pick(repo, p.recipe, cx);
  }

  // The compact panel opens the full view with the pressed recipe pending; the view before it is kept
  // for the next press on the rail entry (the toggle rule of the rail).
  openFull(repo, recipe) {
    setShared(PICK, { repoId: repo.id, recipe: recipe, seq: Date.now() });
    const now = String(shared("znd.view") || "terminals");
    if (now !== "git") setShared("znd.view.before", now);
    setShared("znd.view", "git");
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: "git" });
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

  // back: the view before the full Git view, else Terminals.
  back() {
    const v = String(shared("znd.view.before") || "terminals");
    const child = v !== "git" && ["terminals", "settings", "burn"].indexOf(v) >= 0 ? v : "terminals";
    setShared("znd.view", child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
    if (child === "terminals") this.focusTerminal();
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    this.takePick(cx);
    this.wake(cx);
    return this.kind === "panel" ? this.renderCompact(cx) : this.renderFull(cx);
  }

  renderNoTokens() {
    const t = theme();
    if (!this.tokensRead) return h_flex().size_full().bg(t.surface);
    const path = appHome() + "/tokens/znd.json";
    return h_flex().size_full().items_center().px(8).bg(t.surface)
      .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(path).child("The ZND token file is missing: " + path));
  }

  mono(el, size, colour) {
    return el.text_size(size).font_family(this.rules.style.font_mono).text_color(this.tok(colour));
  }

  label(text, colour) {
    const s = this.rules.style;
    return div().flex_none().text_size(s.label.size).font_family(s.font_mono).text_color(this.tok(colour || s.label.colour)).child(String(text).toUpperCase());
  }

  // button: the five looks of UI rule 19 (default, hover, pressed, focus ring, off). An off button shows
  // its reason on hover and still takes the keyboard focus.
  button(id, label, onClick, enabled, other, offTip, height) {
    const on = enabled !== false;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    return div().id(id).h(height || b.h).px(b.pad_x).flex().items_center().flex_none().rounded(b.radius).track_focus(this.fh(id))
      .when(!other, (el) => el.bg(this.tok("button")))
      .when(!!other, (el) => el.border_1().border_color(this.tok(o.line_colour)))
      .when(!on, (el) => el.opacity(this.rules.button_off_opacity))
      .text_color(this.tok(other ? o.text : "button_text")).text_size(b.size)
      .focus((s) => s.border_2().border_color(this.tok("text")))
      .when(!on && !!offTip, (el) => el.tooltip(offTip))
      .when(on, (el) => el
        .hover((s) => s.bg(this.tok(other ? "surface_hover" : "accent")))
        .active((s) => s.bg(this.tok("surface_selected")))
        .on_click((e, cx) => onClick(e, cx))
        .on_key_down((e, cx) => {
          if (e.keystroke === "enter" || e.keystroke === "space") {
            cx.stop_propagation();
            onClick(e, cx);
          }
        }))
      .child(label);
  }

  // stageBar: the six stages as six short segments, each in the token of its state.
  stageBar(repo) {
    const r = this.rules;
    const bar = h_flex().w_full().h(r.style.bar.seg_h).gap(r.style.bar.gap);
    for (const s of (repo.lane || [])) {
      const note = s.note ? ", " + s.note : "";
      bar.child(div().flex_1().h(r.style.bar.seg_h).rounded(2).bg(this.tok(r.state_tokens[s.state] || "stage_off"))
        .tooltip(fill(r.words.stage_hover, { stage: s.stage, state: r.state_words[s.state] || s.state, note: note })));
    }
    return bar;
  }

  // stateMark: a round mark for calm words, a square mark for words that ask you to look, with the word.
  stateMark(state) {
    const r = this.rules;
    return r.marks[r.state_marks[state] || "round"];
  }

  stopWord(repo) {
    const r = this.rules;
    if (repo.missing) return r.words.repo_missing;
    if (repo.published) return r.state_words.done;
    const st = stageOf(repo, repo.stops_at);
    return (repo.stops_at || "") + (st.state && st.state !== "done" ? " (" + (r.state_words[st.state] || st.state) + ")" : "");
  }

  // Why the panel has nothing to list: Git reading is off, no answer from znd, no folder, no repos. Plain words (rule 20).
  emptyText(st, repos) {
    const w = this.rules.words;
    if (st.kind === "off") return { head: w.git_off, tail: w.git_off_why };
    if (st.kind === "line") return { head: st.line, tail: w.no_repos_why };
    if (st.kind === "missing" || st.kind === "bad") return { head: w.no_snapshot, tail: w.needs + (this.cur().err ? "  |  " + this.cur().err : "") };
    if (repos.length === 0) return { head: w.no_repos, tail: w.no_repos_why };
    return null;
  }

  // renderCompact: the compact panel of the cockpit. Children of whole grid rows (gridPlan): the label
  // row, one card per open repo (at most compact.max_cards; the first with its five buttons), the foot.
  renderCompact(cx) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const st = snapState(r, this.cur().snap, Date.now());
    const repos = this.repos();
    const empty = this.emptyText(st, repos);
    const open = repos.filter((x) => !x.published);
    const plan = gridPlan(r, compactRows(r, open.length));
    const age = st.kind === "ok" && st.ageSec !== null ? (st.stale ? w.stale + ", " : w.file + ", ") + fmtAge(r, st.ageSec) : "";
    const head = h_flex().h(plan[0].height).items_center().gap(8)
      .child(this.label(w.panel_label, "accent")).child(div().flex_1())
      .child(this.mono(div().flex_none().truncate().tooltip(age + (this.cur().atMs ? " | " + fmtExact(this.cur().atMs) : "")), 11, "text_muted").child(age));
    const body = v_flex().id("git-panel").size_full().p(12).gap(r.grid.gap).child(head);
    if (empty) {
      return body.child(this.mono(div().tooltip(empty.tail), 12, "text_muted").child(empty.head))
        .child(this.mono(div().truncate().tooltip(empty.tail), 11, "text_muted").child(empty.tail));
    }
    if (open.length === 0) body.child(this.mono(div(), 12, "text_muted").child(w.no_open_repo));
    open.slice(0, r.compact.max_cards).forEach((repo, i) => {
      const card = v_flex().id("git-card-" + repo.id).h(plan[i + 1].height).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
        .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden()
        .child(h_flex().h(r.grid.row).items_center().gap(8)
          .child(this.mono(div().flex_1().truncate().tooltip(repo.path), 13, "text").child(repo.name))
          .child(this.mono(div().flex_none().truncate().tooltip(repo.next), 11, "text_muted").child(this.stopWord(repo))))
        .child(h_flex().h(r.grid.row).items_center().child(this.stageBar(repo)))
        .child(h_flex().h(r.grid.row).items_center().child(this.mono(div().flex_1().truncate().tooltip(repo.next), 11, "text_muted").child(repo.next)));
      if (i === 0) {
        const fits = fitsTable(r, repo);
        const row = h_flex().h(r.grid.row).items_center().gap(6);
        for (const recipe of r.recipes) {
          const f = fits[recipe];
          row.child(this.button("git-c-" + recipe, r.recipe_labels[recipe], () => this.openFull(repo, recipe), f.on, true, f.reason, r.grid.row));
        }
        card.child(row);
      }
      body.child(card);
    });
    const hid = hiddenPublished(repos);
    const foot = w.foot_compact + (hid ? " | " + fill(w.published_hidden, { p: hid }) : "");
    return body.child(this.mono(div().h(plan[plan.length - 1].height).flex().items_center().truncate().tooltip(w.foot_land), 11, "text_muted").child(foot));
  }

  // renderFull: the full view. Four parts of fixed size: head (back, count line, freshness), repo rows,
  // detail (right: the selected repo) and the confirm strip of six rows at the bottom.
  renderFull(cx) {
    const r = this.rules;
    const w = r.words;
    const st = snapState(r, this.cur().snap, Date.now());
    const repos = this.repos();
    const empty = this.emptyText(st, repos);
    const age = st.kind === "ok" && st.ageSec !== null ? fmtAge(r, st.ageSec) : "";
    const count = st.kind === "ok" ? countLine(r, repos, st) : "";
    const head = h_flex().h(r.row_px).px(8).gap(8).items_center()
      .child(this.button("git-back", w.back, () => this.back(), true))
      .child(this.mono(div().flex_1().truncate().tooltip(count), 13, "text").child(count))
      .child(this.mono(div().flex_none().tooltip(w.file + (this.cur().atMs ? " | " + fmtExact(this.cur().atMs) : "")), 12, "text_dim").child(age ? w.file + ", " + age : ""));
    let rows;
    if (empty) {
      rows = [this.mono(div().p(10).tooltip(empty.tail), 13, "warn").child(empty.head), this.mono(div().px(10).tooltip(empty.tail), 12, "text_muted").child(empty.tail)];
    } else {
      rows = repos.map((repo) => this.renderRow(repo));
    }
    const sel = this.repoById(this.selected);
    return v_flex().id("git-root").size_full().bg(this.tok("surface")).track_focus(this.focus)
      .on_mouse_down("back", () => this.back())
      .on_window_mouse_up("back", () => this.back())
      .on_mouse_down("left", (e, cx2) => {
        const next = stripClickAway(this.strip);
        if (next !== this.strip) {
          this.strip = next;
          cx2.notify();
        }
      })
      .on_key_down((e, cx2) => {
        const what = keyOutcome(this.strip, e.keystroke, this.msgFocused);
        if (what === "confirm") {
          this.confirm(cx2, true);
        } else if (what === "clear") {
          this.strip = null;
          cx2.notify();
        }
      })
      .child(head)
      .child(h_flex().id("git-split").flex_1().min_h(0)
        .child(v_flex().flex_1().min_w(0).child(this.renderColumns()).child(v_flex().flex_1().overflow_y_scrollbar().children(rows)))
        .child(this.renderDetail(sel, st)))
      .child(this.renderStrip(sel, cx));
  }

  renderColumns() {
    const r = this.rules;
    const cell = (text, width) => {
      const d = this.mono(div(), 12, "text_dim").child(text);
      return width ? d.w(width) : d.flex_1();
    };
    const c = r.columns;
    return h_flex().h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"))
      .child(cell(c[0], 150)).child(cell(c[1], 110)).child(cell(c[2], 150)).child(cell(c[3])).child(cell(c[4], 90));
  }

  // renderRow: one dense row. The six stage marks use the token of their state; the stop stage is also a
  // word, so colour is never the only signal. A single click selects the row; the buttons act on it.
  renderRow(repo) {
    const r = this.rules;
    const w = r.words;
    const ab = repo.ahead + "/" + repo.behind;
    const branch = repo.detached ? w.detached : repo.branch;
    return h_flex().id("git-row-" + repo.id).h(r.row_px).px(8).gap(8).items_center()
      .bg(this.selected === repo.id ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .on_click((e, cx2) => this.selectRepo(repo.id, cx2))
      .child(this.mono(div().w(150).truncate().tooltip(repo.path), 13, "text").child(repo.name))
      .child(this.mono(div().w(110).truncate().tooltip(branch), 12, "text_muted").child(branch))
      .child(h_flex().w(150).gap(3).items_center().tooltip(this.stopWord(repo)).children((repo.lane || []).map((s) =>
        this.mono(div().flex_none().tooltip(s.stage + ": " + (r.state_words[s.state] || s.state) + (s.note ? ", " + s.note : "")), 11, r.state_tokens[s.state] || "stage_off").child(this.stateMark(s.state)))))
      .child(this.mono(div().flex_1().truncate().tooltip(repo.next), 12, "text").child(this.stopWord(repo) + ": " + repo.next))
      .child(this.mono(div().w(90).tooltip(fill(w.ahead_behind, { a: repo.ahead, b: repo.behind })), 12, "text_muted").child(ab));
  }

  // renderDetail: fixed size, eight rows: the selected repo, its six stages with notes, and the five buttons.
  renderDetail(repo, st) {
    const r = this.rules;
    const w = r.words;
    const box = v_flex().id("git-detail").flex_1().min_w(0).px(8).bg(this.tok("surface_raised")).overflow_y_scrollbar();
    if (!repo) return box.child(this.mono(div(), 12, "text_dim").child(w.pick));
    const line = (a, b, c) => h_flex().h(r.row_px).gap(8).items_center()
      .child(this.mono(div().w(70).flex_none(), 11, "text_muted").child(a))
      .child(this.mono(div().flex_1().truncate().tooltip(b), 12, c || "text").child(b));
    box.child(line(w.path_label, repo.path, "text_muted").tooltip(w.folder_hover));
    for (const s of (repo.lane || [])) {
      box.child(h_flex().h(r.row_px).gap(8).items_center()
        .child(this.mono(div().w(r.stage_col_px).flex_none().truncate().tooltip(s.stage + ": " + (r.state_words[s.state] || s.state)), 12, r.state_tokens[s.state] || "stage_off").child(this.stateMark(s.state) + " " + s.stage))
        .child(this.mono(div().w(60).flex_none(), 12, "text").child(r.state_words[s.state] || s.state))
        .child(this.mono(div().flex_1().truncate().tooltip(s.note), 12, "text_muted").child(s.note)));
    }
    const fits = fitsTable(r, repo);
    const buttons = h_flex().h(r.row_px).gap(6).items_center();
    for (const recipe of r.recipes) {
      const f = fits[recipe];
      buttons.child(this.button("git-b-" + recipe, r.recipe_labels[recipe], (e, cx2) => this.pick(repo, recipe, cx2), f.on, !(this.strip && this.strip.recipe === recipe && this.strip.repoId === repo.id), f.reason));
    }
    box.child(buttons);
    // The open branches and the worktrees (run B26, step 7), each line with its note on hover.
    const extra = detailExtra(r, repo);
    box.child(this.mono(div().h(r.row_px).flex().items_center(), 11, "text_muted").child(w.open_branches_label));
    const pair = (x) => h_flex().h(r.row_px).gap(8).items_center()
      .child(this.mono(div().flex_1().truncate().tooltip(x.text), 12, "text").child(x.text))
      .child(this.mono(div().flex_1().truncate().tooltip(x.note), 12, "text_muted").child(x.note));
    for (const b of extra.branches) box.child(pair(b));
    box.child(this.mono(div().h(r.row_px).flex().items_center(), 11, "text_muted").child(w.worktrees_label));
    for (const x of extra.worktrees) box.child(pair(x));
    return box;
  }

  // renderStrip: the confirm strip, six rows, fixed. Empty it says "Pick a button on a repo". It holds the
  // title, the snippet, for Save and Tag the form, and Confirm and Cancel. It never redraws what was typed
  // away: the text fields are retained state.
  renderStrip(repo, cx) {
    const r = this.rules;
    const w = r.words;
    const s = this.strip;
    const box = v_flex().id("git-strip").h(r.row_px * 6).px(8).py(2).bg(this.tok("surface_raised")).overflow_hidden()
      .on_mouse_down("left", (e, cx3) => cx3.stop_propagation());
    if (!s || !repo || repo.id !== s.repoId) return box.child(this.mono(div().h(r.row_px).flex().items_center(), 12, "text_dim").child(w.pick));
    const files = s.recipe === "save" ? savePaths(r, repo.files, s.checked) : [];
    let title = fill(r.titles[s.recipe], { n: files.length, repo: repo.name, branch: repo.branch || w.detached, tag: s.tag || "" });
    box.child(this.mono(div().h(r.row_px).flex().items_center().truncate().tooltip(title), 13, "text").child(title));
    if (s.phase === "form") {
      box.child(this.renderForm(repo, s, cx));
    } else if (s.phase === "dry" || s.phase === "running") {
      box.child(this.mono(div().h(r.row_px).flex().items_center(), 12, "text_muted").child(w.running));
    } else if (s.phase === "refused") {
      box.child(this.mono(div().h(r.row_px * 2).tooltip(s.err), 12, "warn").child(s.err));
    } else if (s.phase === "ready") {
      const lines = s.snippet.split("\n").slice(0, s.recipe === "land" ? 2 : 3);
      if (s.recipe === "land") {
        const note = landNote(r, repo);
        box.child(this.mono(div().h(r.row_px).flex().items_center().truncate().tooltip(note), 12, "text_muted").child(note));
      }
      box.child(v_flex().h(r.row_px * (s.recipe === "land" ? 2 : 3)).overflow_hidden().tooltip(s.snippet).children(lines.map((l) => this.mono(div().truncate(), 11, "text").child(l))));
    } else if (s.phase === "done") {
      box.child(this.mono(div().h(r.row_px).flex().items_center().tooltip(s.result), 13, "text").child(s.result));
      if (s.expect) box.child(this.mono(div().h(r.row_px).flex().items_center().truncate().tooltip(s.expect), 11, "text_muted").child(w.expect_label + ": " + s.expect));
    }
    const buttons = h_flex().h(r.row_px).gap(6).items_center();
    if (s.phase === "form") {
      const reason = this.formReason(repo);
      buttons.child(this.button("git-snippet", "Show snippet", (e, cx2) => this.showSnippet(cx2), !reason, false, reason));
    } else if (s.phase === "ready") {
      buttons.child(this.button("git-confirm", s.recipe === "land" && s.armed ? w.confirm_land : w.confirm, (e, cx2) => this.confirm(cx2, false), true, false));
    }
    if (s.phase !== "done") buttons.child(this.button("git-cancel", w.cancel, (e, cx2) => this.cancel(cx2), true, true));
    else buttons.child(this.button("git-close", w.cancel, (e, cx2) => this.cancel(cx2), true, true));
    return box.child(buttons);
  }

  // renderForm: the Save form (a message field and a checklist of the changed files) or the Tag form
  // (a tag field and a message field), inside the fixed strip. The checklist scrolls inside its own box.
  renderForm(repo, s, cx) {
    const r = this.rules;
    const w = r.words;
    const out = v_flex().h(r.row_px * 3).overflow_hidden();
    if (s.recipe === "tag" && this.tagState) {
      out.child(h_flex().h(r.row_px).gap(8).items_center().child(this.mono(div().w(70).flex_none(), 11, "text_muted").child("TAG")).child(div().flex_1().child(Input.new(this.tagState))));
    }
    if (this.msgState) {
      out.child(h_flex().h(r.row_px).gap(8).items_center().child(this.mono(div().w(70).flex_none(), 11, "text_muted").child(w.message_label)).child(div().flex_1().child(Input.new(this.msgState))));
    }
    if (s.recipe === "save") {
      const list = (repo.files || []).map((f) => h_flex().h(r.row_px).gap(8).items_center()
        .child(Checkbox.new("git-f-" + f).checked(s.checked[f] === true).on_change((checked, cx2) => {
          this.strip = stripEdit(this.strip, { checked: Object.assign({}, this.strip.checked, { [f]: checked }) });
          cx2.notify();
        }).child(this.mono(div().flex_none(), 12, "text").child(tickMark(r, s.checked[f] === true))))
        .child(this.mono(div().flex_1().truncate().tooltip(f), 12, "text").child(f)));
      const more = repo.files_total > (repo.files || []).length ? [this.mono(div().h(r.row_px).flex().items_center(), 11, "text_muted").child(fill(w.files_shown, { shown: (repo.files || []).length, total: repo.files_total }))] : [];
      out.child(v_flex().flex_1().overflow_y_scrollbar().children(list.concat(more)));
    }
    return out;
  }
}
