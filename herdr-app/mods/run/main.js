// run: the Herdr mod of the Run view, the child run of the centre stack of the cockpit and the compact panel
// panel-run.
//
// It lists the specs that are ready to start and the flows that run, as Foreman records them, through one read
// command, `znd run list --json`. Two buttons act on a selected row (Start flow, Open spec) and one on a line of
// text (Quick job). Start flow and Quick job do not act at the first press: they run `znd run start` or `znd run
// quick` with --dry-run, the foot strip shows what Foreman would do (its own output), and Confirm runs the same
// call with --yes. Confirm is the person's approval of the spec. The mod starts no agent: Foreman records the
// start and its own runner launches the sprint. The mod runs only `znd`, writes no file and makes no network call.
//
// The text of a quick job and the titles of the rows stay in this instance: the mod never puts them into a
// shared value, a log line or another mod. The view reads only while it shows (the on-demand rule).
//
// The pure rules sit at the top as plain functions (the counts, the rows, the buttons' states, the argument
// lists, the notices); the Go tests run them in node. The class below only draws and calls them. Words, limits
// and the argument lists live in rules.json.
import { View, div } from "gpui-kit";
import { v_flex, h_flex, Input, InputState, ScrollHandle } from "gpui-base";
import { appHome, exec, readTextFile, checking, theme, run, props, shared, setShared, spaces, panes, focused, window, settings, fonts } from "herdr";

const PROGRAM = "znd";
const VIEW = "run";
// One focus handle per row, chip and button, so Tab reaches each of them (an element past the pool would share
// the root handle).
const FOCUS_HANDLES = 2 * 50 + 6 + 12;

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

// parseDoc: the document of znd run list, or the reason it cannot be read.
function parseDoc(rules, text) {
  if (!String(text || "").trim()) return { doc: null, err: rules.words.no_output };
  let doc = null;
  try {
    doc = JSON.parse(text);
  } catch (e) {
    return { doc: null, err: rules.words.bad_output };
  }
  if (!doc || !Array.isArray(doc.ready) || !Array.isArray(doc.flows)) return { doc: null, err: rules.words.bad_output };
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

// refusalReason: Foreman's own refusal line (the first line of its stderr) without its leading "refused:", which the
// words in front already say (run B43). "" when Foreman printed nothing.
function refusalReason(stderr) {
  return firstLine(stderr).replace(/^refused:\s*/i, "").trim();
}

// errorText: the one line for a non-zero exit of znd run. Exit 5 is znd's own refusal (no foreman_root, no
// Python, no quick_job.py); its first line already holds the words, and the missing foreman_root has the words
// of the error state of the spec.
function errorText(rules, res) {
  const t = rules.exit_text;
  const line = firstLine(res.stderr);
  if (res.code === 5 && /foreman_root/i.test(line)) return rules.words.no_foreman;
  if (res.code === 5) return line || t["5"];
  if (res.code === 1) return t["1"] + (refusalReason(res.stderr) ? ": " + refusalReason(res.stderr) : "");
  if (res.code === 4) return t[String(res.code)] + (line ? ": " + line : "");
  return fill(t.other, { code: res.code }) + (line ? ": " + line : "");
}

// failText: the words for a run that did not work, or "" for a run that did.
function failText(rules, res) {
  if (res.rejected) return rejectedText(rules, res.stderr);
  if (res.code !== 0) return errorText(rules, res);
  return "";
}

// isSetup: Foreman or znd cannot run at all (exit 5), so both acting buttons are off with these words.
function isSetup(res) {
  return !!res && !res.rejected && res.code === 5;
}

// isBusy: a call is in flight. A flag older than twice its timeout is stale and counts as no call, so a forced
// read is not blocked for good.
function isBusy(rules, st, nowMs) {
  if (!st || !st.running) return false;
  return nowMs - (st.startMs || 0) <= 2 * rules.act_timeout_ms;
}

// runDue: a read starts when the view opens, then once the last read ended 30 s ago, and never two at once.
function runDue(rules, st, nowMs) {
  if (!st) return true;
  if (isBusy(rules, st, nowMs)) return false;
  if (!st.endMs) return true;
  return nowMs - st.endMs >= rules.rerun_ms;
}

// nextSlot: the slot after a read. A good read replaces the document and its age. A failed read keeps the last
// good document and its age, so old data never looks fresh, and sets the error; endMs still moves so the spacing
// holds. A read that ends with exit 5 also sets setup, which switches the acting buttons off.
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
  return { doc: doc, err: err, atMs: atMs, endMs: endMs, running: false, setup: isSetup(res) };
}

// acceptAnswer: an answer replaces the held one only when its call started after the held one started. An older
// answer never overwrites a newer one.
function acceptAnswer(heldStart, startMs) {
  return startMs > heldStart;
}

// rowState: the state word of a row. A ready spec is "ready". A flow that waits on its owner (an open gate, or a
// chain that stopped there) is "needs you"; any other live flow is "working".
function rowState(rules, kind, row) {
  if (kind === "ready") return rules.state_words["not built"];
  if (kind === "built") return rules.state_words.built;
  const waits = rules.needs_you_status;
  const needs = waits.indexOf(String(row.status || "")) >= 0 || waits.indexOf(String(row.gate_status || "")) >= 0;
  return needs ? rules.state_words["needs you"] : rules.state_words.working;
}

// rowsOf: the two lists of the view. Ready rows keep Foreman's order (newest first). Flow rows list the "needs
// you" ones first (rule 8, the one thing to see), then by age, smallest first. The age grows by the time since the
// read. A row holds only what the view draws.
function rowsOf(rules, doc, readMs, nowMs) {
  const since = readMs ? Math.max(0, (nowMs - readMs) / 1000) : 0;
  const tok = (word) => rules.state_tokens[word];
  // Run B39: Foreman's `specs` rows carry the state. The list "ready" holds the specs not built (the name stays,
  // the word on screen is "not built"); `built` holds the built ones with their evidence. A hub without `specs`
  // (before run B35 landed) gives only its `ready` rows, and they still read "not built".
  const hasSpecs = !!doc && Array.isArray(doc.specs);
  const specs = hasSpecs ? doc.specs : ((doc && doc.ready) || []);
  const make = (kind, r) => {
    const word = rowState(rules, kind, r);
    return { key: kind + "|" + r.path, kind: kind, word: word, token: tok(word), title: r.title || lastPart(r.path), project: r.project || "",
      age: (Number(r.age) || 0) + since, spec: r.path || "", slug: "", stage: "", gate: "", gateStatus: "", evidence: r.evidence ? String(r.evidence) : "" };
  };
  const isBuilt = (r) => hasSpecs && String(r.state || "") === "built";
  const ready = specs.filter((r) => !isBuilt(r)).slice(0, rules.max_rows).map((r) => make("ready", r));
  const built = specs.filter(isBuilt).slice(0, rules.max_rows).map((r) => make("built", r));
  const flows = ((doc && doc.flows) || []).slice(0, rules.max_rows).map((r) => {
    const word = rowState(rules, "flow", r);
    return { key: "flow|" + r.project + "|" + r.slug, kind: "flow", word: word, token: tok(word), title: r.title || r.slug || "", project: r.project || "",
      age: (Number(r.age) || 0) + since, spec: r.spec_path || "", slug: r.slug || "", stage: r.stage || "", gate: r.gate || "", gateStatus: r.gate_status || "" };
  });
  const needs = rules.state_words["needs you"];
  flows.sort((a, b) => (a.word === needs ? 0 : 1) - (b.word === needs ? 0 : 1) || a.age - b.age);
  return { ready: ready, built: built, flows: flows };
}

// firstSelection: the id kept when it is still listed, else the first id, else "" (run B39: a view with rows
// never shows "No ... selected"). Each view mod holds its copy.
function firstSelection(ids, current) {
  const list = ids || [];
  if (current && list.indexOf(current) >= 0) return current;
  return list.length ? list[0] : "";
}

// countsOf: the three numbers of the count line.
function countsOf(rules, lists) {
  const needs = lists.flows.filter((f) => f.word === rules.state_words["needs you"]).length;
  return { ready: lists.ready.length, working: lists.flows.length - needs, needs: needs };
}

// countLine: the one row at the top: the source in plain words (rule 20), how long ago it was read, then the
// three counts. The hover holds the exact time of the read (rule 17).
function countLine(rules, doc, lists, readMs, nowMs) {
  const w = rules.words;
  const age = fmtAge(rules, readMs ? Math.max(0, (nowMs - readMs) / 1000) : 0);
  const head = [String((doc && doc.source) || "Foreman"), fill(w.line_read, { age: age })].join(w.line_sep);
  return { text: head + ". " + fill(w.line_counts, countsOf(rules, lists)), hover: readMs ? fill(w.hover_read, { time: fmtExact(readMs) }) : "" };
}

// runnerLine: the sentence about Foreman's runner while it is paused; empty while it runs or its state is unknown
// to the panel's compact view (the detail names an unknown state).
function runnerLine(rules, doc) {
  const r = doc && doc.runner;
  if (r === "paused") return rules.words.runner_paused;
  return "";
}

// compactRows: the top rows of the compact panel: needs you first, then ready, then working.
function compactRows(rules, lists) {
  const needs = rules.state_words["needs you"];
  const all = lists.flows.filter((f) => f.word === needs).concat(lists.ready, lists.flows.filter((f) => f.word !== needs));
  return all.slice(0, rules.compact.max_rows);
}

// emptyText: the sentence of an empty view, or "" while a list shows or the first read is going.
function emptyText(rules, doc, lists) {
  if (!doc) return "";
  return lists.ready.length === 0 && lists.flows.length === 0 ? rules.words.empty : "";
}

// visibleSpecs: the spec rows the list shows: the specs not built, or with the Built filter the built ones.
function visibleSpecs(lists, showBuilt) {
  return showBuilt ? lists.built : lists.ready;
}

// detailRows: the fields of the selected row, each [label, text, colour token, hover]. A "needs you" flow names
// its wait and, when the chain of a Confirm stopped, the stop line. With the runner paused the detail says so.
function detailRows(rules, row, doc, stop, nowMs) {
  const w = rules.words;
  const rows = [];
  if (!row) return [["", w.no_row, "text_dim", w.detail_hover]];
  const dash = (v) => (v ? String(v) : w.no_value);
  rows.push([w.label_title, row.title || w.no_value, "text"]);
  rows.push([w.label_project, dash(row.project), "text"]);
  rows.push([w.label_spec, dash(row.spec), "text_muted"]);
  if (row.kind === "flow") {
    rows.push([w.label_stage, dash(row.stage), "text"]);
    rows.push([w.label_gate, row.gate ? row.gate + (row.gateStatus ? " (" + row.gateStatus + ")" : "") : w.no_value, "text_muted"]);
  }
  rows.push([w.label_state, row.word, row.token]);
  rows.push([w.label_age, fmtAge(rules, row.age), "text_muted", fmtExact(nowMs - row.age * 1000)]);
  if (row.kind === "built") rows.push([w.label_evidence, row.evidence || w.no_value, "text_muted"]);
  if (row.word === rules.state_words["needs you"]) {
    rows.push(["", stop && stop.line ? fill(w.stop_detail, { line: stop.line }) : w.needs_detail, "warn"]);
  }
  const r = doc && doc.runner;
  if (r === "paused") rows.push(["", w.runner_paused, "warn"]);
  else if (r === "unknown") rows.push(["", w.runner_unknown, "text_muted"]);
  else if (r === "on" && row.kind === "flow" && row.word === rules.state_words.working) rows.push(["", w.runner_on_tip, "text_muted"]);
  return rows;
}

// textState: whether the line is one Foreman accepts (the same rules as znd and quick_job.py: 1 to 200
// printable ASCII characters, no backtick), the characters left and the reason when it is not.
function textState(rules, text) {
  const w = rules.words;
  const s = String(text == null ? "" : text);
  const max = rules.text.max;
  const left = max - s.length;
  if (s.length === 0) return { ok: false, left: left, reason: w.text_empty };
  if (s.length > max) return { ok: false, left: left, reason: fill(w.text_long, { max: max }) };
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c < 32 || c > 126) return { ok: false, left: left, reason: w.text_char };
  }
  if (s.indexOf(rules.text.forbidden) >= 0) return { ok: false, left: left, reason: w.text_tick };
  return { ok: true, left: left, reason: "" };
}

// projectsOf: the project chips of the quick job bar (choice L3 of the build): the space of the focused terminal
// first, then the projects of the listed rows, once each, at most max_chips. A name Foreman would refuse is left out.
function projectsOf(rules, spaceName, doc) {
  const re = new RegExp(rules.project_pattern);
  const out = [];
  const add = (n) => {
    const s = String(n || "");
    if (s && re.test(s) && s.replace(/\./g, "") !== "" && out.indexOf(s) < 0) out.push(s);
  };
  // Run B39: when Foreman names its projects, only the ones it allows are chips (a refused project never shows,
  // not even as the space name).
  if (doc && Array.isArray(doc.projects)) {
    doc.projects.filter((p) => p && p.allowed === true).forEach((p) => add(p.name));
    return out.slice(0, rules.max_chips);
  }
  add(spaceName);
  ((doc && doc.ready) || []).forEach((r) => add(r.project));
  ((doc && doc.flows) || []).forEach((r) => add(r.project));
  return out.slice(0, rules.max_chips);
}

// noProjectText: the one sentence that replaces an empty chip row (run B43). Foreman names its projects and allows
// none of them: it says so. Foreman names none, or the list is not read yet: the old sentence about the terminal.
function noProjectText(rules, doc) {
  const w = rules.words;
  return doc && Array.isArray(doc.projects) ? w.no_allowed_project : w.no_project;
}

// defaultProject: the chip chosen at first: Foreman's last_project when it is one of the chips, else the first chip.
function defaultProject(rules, names, doc) {
  const last = doc && doc.last_project ? String(doc.last_project) : "";
  if (last && names.indexOf(last) >= 0) return last;
  return names[0] || "";
}

// quickState: whether Quick job is on, and the hover when it is off (rule 19). It is on only with a project, a
// valid line, Foreman set up and no call in flight.
function quickState(rules, ctx) {
  const w = rules.words;
  if (ctx.setup) return { on: false, reason: w.no_foreman_off };
  if (!ctx.project) return { on: false, reason: w.no_project };
  if (ctx.busy) return { on: false, reason: w.off_busy };
  const t = textState(rules, ctx.text);
  if (!t.ok) return { on: false, reason: t.reason };
  return { on: true, reason: "" };
}

// startState: Start flow is on for a selected ready spec only.
function startState(rules, ctx) {
  const w = rules.words;
  if (ctx.setup) return { on: false, reason: w.no_foreman_off };
  if (!ctx.row || ctx.row.kind !== "ready") return { on: false, reason: w.off_start };
  if (ctx.busy) return { on: false, reason: w.off_busy };
  return { on: true, reason: "" };
}

// openState: Open spec is on for any selected row that has a spec file.
function openState(rules, row) {
  if (!row || !row.spec) return { on: false, reason: rules.words.off_spec };
  return { on: true, reason: "" };
}

// argvOf: the argument list of one call. kind is "start" or "quick", mode is "--dry-run" or "--yes". The text goes
// into one argument; the program (znd) adds nothing to a shell, because there is none.
function argvOf(kind, mode, p) {
  if (kind === "start") return ["run", "start", "--spec", p.spec, mode];
  return ["run", "quick", "--project", p.project, "--text", p.text, mode];
}

// confirmText: what the confirm strip shows after the first press: the question that says Confirm approves the
// spec, then Foreman's own steps from the dry run (never a text of this mod), and the spec path. The hover holds the
// whole spec text of a quick job.
function confirmText(rules, kind, project, out) {
  const w = rules.words;
  const doc = out && typeof out === "object" ? out : {};
  const steps = Array.isArray(doc.steps) ? doc.steps.map(String) : [];
  return {
    question: kind === "start" ? w.confirm_start : fill(w.confirm_quick, { project: project }),
    steps: steps.length ? fill(w.confirm_steps, { steps: steps.join("; ") }) : w.confirm_none,
    spec: doc.spec ? fill(w.confirm_spec, { spec: String(doc.spec) }) : "",
    hover: doc.spec_text ? String(doc.spec_text) : steps.join("\n"),
  };
}

// actNotice: the one line after a Confirm. Exit 0 is done (and the list reads again at once, the field clears);
// exit 1 is a refusal with Foreman's first line; exit 4 is a stopped chain, the flow stays as "needs you" and the
// detail names the stop; any other exit uses the words of errorText.
function actNotice(rules, kind, res, runner) {
  const w = rules.words;
  if (res.rejected) return { ok: false, text: rejectedText(rules, res.stderr), token: "warn", refresh: false, stop: "" };
  if (res.code === 0) {
    const tail = runner === "paused" ? " " + w.pause_tail : "";
    return { ok: true, text: (kind === "start" ? w.done_start : w.done_quick) + tail, token: "text", refresh: true, stop: "" };
  }
  const line = firstLine(res.stderr);
  return { ok: false, text: errorText(rules, res), token: "warn", refresh: res.code === 4, stop: res.code === 4 ? line : "" };
}

// A confirmed start or quick job answers at once with the number of its act.
function actNumber(stdout) {
  const m = String(stdout || "").replace(/\r/g, "").match(/^# act (\d+)$/m);
  return m ? Number(m[1]) : 0;
}

// actEnd: from a status read, the answer actNotice takes once the act has ended; null while it has not, or when
// the read did not work.
function actEnd(res) {
  if (!res || res.rejected || res.code !== 0) return null;
  let doc = null;
  try { doc = JSON.parse(res.stdout); } catch (e) { return null; }
  if (!doc || (doc.state !== "done" && doc.state !== "failed")) return null;
  if (doc.state === "done") return { code: 0, stdout: "", stderr: "" };
  return { code: doc.exit_code > 0 ? doc.exit_code : -1, stdout: "", stderr: String(doc.reason || "") };
}

// viewerSteps: what runs before pane.split opens the viewer. The viewer opens beside a terminal, so while a
// centre view covers the terminals the mod shows Terminals first and keeps this view in znd.view.before, so Back
// returns to it. Each mod holds its copy of this function: a mod cannot call another.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
}

// viewOpened: whether this view shows now, and whether it just opened (it did not show at the last render).
// The compact panel (kind panel) shows while the panel column holds Run (znd.panel), the full view (kind run)
// while the centre stack holds Run (znd.view); a hidden view reads nothing.
function viewOpened(view, wasShown, kind, panel) {
  const shown = kind === "panel" ? String(panel || "") === VIEW : view === VIEW;
  return { shown: shown, open: shown && !wasShown };
}

// gridH: the height of n whole grid rows with the gaps between them (rule 21).
function gridH(rules, n) {
  return n * rules.grid.row + Math.max(0, n - 1) * rules.grid.gap;
}

// keepSelection: the selection survives a redraw when its row still exists, else it is cleared.
function keepSelection(sel, lists) {
  if (!sel || !lists) return null;
  return lists.ready.concat(lists.built, lists.flows).some((r) => r.key === sel.key) ? sel : null;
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

// znd is the only place a program starts: the program znd with an argument list built from rules.json or from
// argvOf. While herdr-app check loads the mod nothing starts. The program runs by its bare name, so Herdr must have
// started with znd on its PATH; otherwise the run is "program not found" and the view says so.
async function znd(rules, argv, timeoutMs) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  try {
    return await exec(PROGRAM, argv, { timeout: timeoutMs });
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

export default class Run extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "run";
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
    this.sel = null;
    this.showBuilt = false;
    this.project = "";
    this.confirm = null;
    this.notice = null;
    this.stop = null;
    this.acting = false;
    this.wasShown = false;
    this.field = null;
    this.fieldText = "";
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
    const r = await readText(appHome() + "/mods/run/rules.json");
    this.rules = r.text ? parseJson(r.text) : null;
    const t = await readText(appHome() + "/tokens/znd.json");
    const tf = t.text ? parseJson(t.text) : null;
    this.tokens = (tf && tf.tokens) || {};
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
    this.makeField();
  }

  // makeField: the one-line text field of the quick job, made once so a redraw keeps what was typed.
  makeField() {
    if (!this.rules || this.field) return;
    try {
      this.field = InputState.new({ placeholder: this.rules.words.text_placeholder });
      this.field.on("change", () => {
        this.fieldText = String(this.field.value() || "");
        if (this.confirm && this.confirm.kind === "quick") this.confirm = null;
        if (this.rcx) this.rcx.notify();
      });
    } catch (e) {
      this.field = null;
    }
  }

  // maybeRun: one read at a time, kept in this instance. force runs it when the view opens, on Refresh and once
  // after a Confirm, even when the last read is younger than its spacing.
  async maybeRun(force) {
    if (!this.rules) return;
    const now = Date.now();
    if (isBusy(this.rules, this.st, now)) return;
    if (!force && !runDue(this.rules, this.st, now)) return;
    const prev = this.st;
    this.st = Object.assign({}, prev || { doc: null, err: "", atMs: 0, endMs: 0 }, { running: true, startMs: now });
    const res = await znd(this.rules, this.rules.argv.slice(), this.rules.timeout_ms);
    if (!acceptAnswer(this.heldStart, now)) return;
    this.heldStart = now;
    this.st = nextSlot(this.rules, prev, res, Date.now());
  }

  // Redraw: on opening, then 30 s after the last read ended, while the view shows. A 5 s timer only decides
  // whether a read is due (timers are for data only). A hidden window skips the tick, and so does a tick while
  // the view does not show (the on-demand rule: a panel reads only while it shows).
  startTimer(cx) {
    cx.timer.every(this.rules.tick_ms, (cx2) => {
      const w = window();
      if (w && w.visible === false) return;
      if (!this.wasShown) return;
      cx2.spawn(async (cx3) => {
        if (!this.tokensOk) await this.loadStatic();
        await this.pollAct();
        await this.maybeRun(false);
        cx3.notify();
      });
    });
  }

  // pollAct asks znd how far the confirmed act is. Once it has ended the notice says how, and the list reads again.
  async pollAct() {
    const act = this.act;
    if (!act || !this.rules) return;
    const res = actEnd(await znd(this.rules, ["act", "status", String(act.n), "--json"], this.rules.timeout_ms));
    if (!res) {
      this.notice = { text: this.rules.words.act_running, token: "text" };
      return;
    }
    this.act = null;
    this.actEnded(act.kind, res);
    if (res.code === 0 || res.code === 4) await this.maybeRun(true);
  }

  // actEnded: the notice of an ended start or quick job.
  actEnded(kind, res) {
    const n = actNotice(this.rules, kind, res, this.st && this.st.doc ? this.st.doc.runner : "");
    this.notice = { text: n.text, token: n.token };
    this.stop = n.stop ? { line: n.stop, atMs: Date.now() } : this.stop;
    return n;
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

  lists() {
    const readMs = this.st ? this.st.atMs : 0;
    return rowsOf(this.rules, this.st ? this.st.doc : null, readMs, Date.now());
  }

  selectedRow(lists) {
    if (!this.sel) return null;
    return lists.ready.concat(lists.built, lists.flows).find((r) => r.key === this.sel.key) || null;
  }

  // spaceName: the name of the space of the focused terminal, else of the active space.
  spaceName() {
    const list = spaces() || [];
    const f = focused();
    const sp = (f && f.space ? list.find((s) => s.id === f.space) : null) || list.find((s) => s.active) || null;
    if (!sp) return "";
    return lastPart(sp.folder) || String(sp.name || "");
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
    run("pane.split", { direction: "right", mod: "znd-viewer", props: { file: file } });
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
    const child = v !== VIEW && ["terminals", "settings", "burn", "git", "rules", "skills", "machine", "files", "review", "plan", "hub-pass", "waits", "world"].indexOf(v) >= 0 ? v : "terminals";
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

  // press: the first press of Start flow or Quick job. It runs the call with --dry-run and holds Foreman's answer
  // in the confirm strip; nothing is written until Confirm.
  press(kind, p, cx) {
    if (this.acting) return;
    this.acting = true;
    this.notice = null;
    cx.spawn(async (cx2) => {
      const res = await znd(this.rules, argvOf(kind, "--dry-run", p), this.rules.act_timeout_ms);
      this.acting = false;
      if (res.rejected || res.code !== 0) {
        const n = actNotice(this.rules, kind, res, this.st && this.st.doc ? this.st.doc.runner : "");
        this.confirm = null;
        this.notice = { text: n.text, token: n.token };
      } else {
        this.confirm = { kind: kind, p: p, out: parseJson(res.stdout) };
      }
      cx2.notify();
    });
    cx.notify();
  }

  // confirmAct: the same call with --yes. After a good answer the field clears and the list reads again at once.
  confirmAct(cx) {
    const c = this.confirm;
    if (!c || this.acting) return;
    this.acting = true;
    cx.spawn(async (cx2) => {
      const res = await znd(this.rules, argvOf(c.kind, "--yes", c.p), this.rules.act_timeout_ms);
      this.acting = false;
      this.confirm = null;
      const act = !res.rejected && res.code === 0 ? actNumber(res.stdout) : 0;
      let n = { ok: true, refresh: false };
      if (act) {
        this.act = { n: act, kind: c.kind };
        this.notice = { text: this.rules.words.act_running, token: "text" };
      } else n = this.actEnded(c.kind, res);
      if (n.ok && c.kind === "quick") {
        this.fieldText = "";
        if (this.field) this.field.set_value("");
      }
      cx2.notify();
      if (n.refresh) {
        await this.maybeRun(true);
        cx2.notify();
      }
    });
    cx.notify();
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    // A read starts when the view opens, not only when the mod loads (a read in flight makes this a no-op).
    const vo = viewOpened(String(shared("znd.view") || "terminals"), this.wasShown, this.kind, String(shared("znd.panel") || ""));
    this.wasShown = vo.shown;
    if (vo.open) cx.spawn(async (cx2) => { await this.pollAct(); await this.maybeRun(true); cx2.notify(); });
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    const lists = this.lists();
    this.sel = keepSelection(this.sel, lists);
    // A first selection is always made while rows are listed, so the detail never says "No row selected".
    if (this.kind !== "panel") {
      const ids = visibleSpecs(lists, this.showBuilt).concat(lists.flows).map((x) => x.key);
      const key = firstSelection(ids, this.sel ? this.sel.key : "");
      this.sel = key ? { key: key } : null;
    }
    return this.kind === "panel" ? this.renderCompact(cx, lists) : this.renderFull(cx, lists);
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

  label(text, colour) {
    const s = this.rules.style;
    return textMono(div().flex_none(), s, s.label.size, this.tok(colour || s.label.colour)).child(String(text).toUpperCase());
  }

  // projectChip: one project of the quick job bar. The chosen project has the selected look. A single click chooses
  // it (the chip feeds the Quick job button, rule 13).
  projectChip(name, selected, cx) {
    const c = this.rules.style.chip;
    const pick = () => {
      this.project = name;
      this.confirm = null;
      cx.notify();
    };
    return div().id("run-chip-" + name).h(c.h).px(c.pad_x).flex().items_center().flex_none().rounded(c.radius)
      .track_focus(this.fh("chip-" + name))
      .bg(selected ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .active((s) => s.bg(this.tok("surface_selected")))
      .focus((s) => s.border_1().border_color(this.tok("text")))
      .when(true, (el) => textUi(el, this.rules.style, c.size, this.tok(selected ? "text" : "text_dim")))
      .on_click(() => pick())
      .on_key_down((e) => {
        if (e.keystroke === "enter") pick();
      })
      .child(name);
  }

  // projectChipLike: the Built filter, drawn as a chip with the selected look while it is on. One click toggles it.
  projectChipLike(id, label, on, tip, cx) {
    const c = this.rules.style.chip;
    const toggle = (cx2) => {
      this.showBuilt = !this.showBuilt;
      this.sel = null;
      cx2.notify();
    };
    return div().id(id).h(c.h).px(c.pad_x).flex().items_center().flex_none().rounded(c.radius).track_focus(this.fh(id))
      .bg(on ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .active((s) => s.bg(this.tok("surface_selected")))
      .focus((s) => s.border_1().border_color(this.tok("text")))
      .when(true, (el) => textUi(el, this.rules.style, c.size, this.tok(on ? "text" : "text_dim"))).tooltip(tip)
      .on_click((e, cx2) => toggle(cx2))
      .on_key_down((e, cx2) => {
        if (e.keystroke === "enter" || e.keystroke === "space") toggle(cx2);
      })
      .child(label);
  }

  // renderCompact: the compact panel of the cockpit. The label row with the count line, one card of whole grid
  // rows with the top rows (needs you first) and the runner line while Foreman's runner is paused, then the foot
  // line. No field here: the quick job is in the full view.
  renderCompact(cx, lists) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const now = Date.now();
    const doc = this.st ? this.st.doc : null;
    const err = this.st ? this.st.err : "";
    const line = doc ? countLine(r, doc, lists, this.st.atMs, now) : { text: err || fill(r.view_words.loading, { source: "Foreman" }), hover: "" };
    const runner = runnerLine(r, doc);
    const note = emptyText(r, doc, lists);
    const head = h_flex().h(r.grid.row).items_center().gap(8)
      .child(this.label(w.panel_label, "accent")).child(div().flex_1())
      .child(headState(line.text, line.text + (line.hover ? " | " + line.hover : ""), (el) => this.ui(el, 11, err ? "warn" : "text_muted"), (x) => readingText(x, this.tok("text_muted"), !this.rules.reduced_motion)));
    const card = v_flex().id("run-card").h(gridH(r, r.compact.card_rows)).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden();
    if (note) {
      card.child(this.ui(div().h(r.grid.row * 2).tooltip(note), 12, "text_muted").child(note));
    } else if (!doc && err) {
      card.child(this.ui(div().h(r.grid.row * 2).tooltip(err), 12, "warn").child(err));
    } else {
      compactRows(r, lists).forEach((row) => {
        card.child(h_flex().h(r.grid.row).gap(8).items_center()
          .child(this.mono(div().w(72).flex_none(), 11, row.token).child(row.word))
          .child(this.cond(div().flex_1().min_w(0).truncate().tooltip(row.title), 12, "text").child(row.title))
          .child(this.mono(div().flex_none(), 11, "text_muted").child(fmtAge(r, row.age))));
      });
      if (runner) card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(runner), 11, "warn").child(runner)));
    }
    return v_flex().id("run-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).overflow_y_scrollbar().child(head).child(card)
      .child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_compact), 11, "text_muted").child(w.foot_compact)));
  }

  // listRow: one dense row of the list: the state word with its colour, the title, the project and the age. A
  // single click selects it, because the row feeds the buttons (rule 13).
  listRow(row, cx) {
    const r = this.rules;
    const sel = !!this.sel && this.sel.key === row.key;
    const pick = (cx2) => {
      this.sel = { key: row.key };
      cx2.notify();
    };
    return h_flex().id("run-row-" + row.key).h(r.row_px).flex_none().px(8).gap(8).items_center().track_focus(this.fh("row-" + row.key))
      .bg(sel ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .tooltip(row.title)
      .on_click((e, cx2) => pick(cx2))
      .on_key_down((e, cx2) => {
        if (e.keystroke === "enter") pick(cx2);
      })
      .child(this.mono(div().w(72).flex_none(), 11, row.token).child(row.word))
      .child(this.cond(div().flex_1().min_w(0).truncate(), 12, "text").child(row.title))
      .child(this.mono(div().w(52).flex_none().tooltip(fmtExact(Date.now() - row.age * 1000)), 11, "text_muted").child(fmtAge(r, row.age)));
  }

  // renderFull: the full view, the shared layout of run B27: the head row (Back, the count line, Refresh), the body
  // (the two lists left, the detail right, each scrolling inside itself) and the foot strip of six grid rows
  // across the full width (the quick job bar, then the confirm strip). The page never scrolls.
  renderFull(cx, lists) {
    const r = this.rules;
    const w = r.words;
    const now = Date.now();
    const doc = this.st ? this.st.doc : null;
    const err = this.st ? this.st.err : "";
    const setup = !!(this.st && this.st.setup);
    const busy = isBusy(r, this.st, now);
    const line = doc ? countLine(r, doc, lists, this.st.atMs, now) : { text: err || fill(r.view_words.loading, { source: "Foreman" }), hover: "" };
    const row = this.selectedRow(lists);
    const head = [
      this.button("run-back", w.back, () => this.back(), true, true),
      this.ui(div().flex_none(), 13, "text").child(w.title),
      this.ui(div().flex_1().truncate().tooltip(line.text + (line.hover ? " | " + line.hover : "")), 12, err && !doc ? "warn" : "text").child(readingText(line.text, this.tok("text_muted"), !this.rules.reduced_motion)),
      this.button("run-refresh", w.refresh, (e, cx2) => this.refresh(cx2), !busy, true, busy ? w.reading : ""),
    ];
    const list = [];
    if (err && doc) list.push(this.ui(div().h(r.row_px).px(8).flex().items_center().truncate().tooltip(err), 12, "warn").child(err));
    const note = emptyText(r, doc, lists);
    if (setup && err) list.push(this.ui(div().p(10).tooltip(err), 13, "warn").child(err));
    // With every spec built and no flow, the list still draws its head and the Built chip, so the built rows can be shown.
    else if (note && !lists.built.length) list.push(this.ui(div().p(10).tooltip(note), 13, "text_muted").child(note));
    else if (!doc && err) list.push(this.ui(div().p(10).tooltip(err), 13, "warn").child(r.view_words.error), this.ui(div().px(10).tooltip(err), 12, "warn").child(err));
    else if (doc) {
      const specs = visibleSpecs(lists, this.showBuilt);
      // The head of the spec list and the Built filter: the filter switches the list between the specs not built and the built ones.
      list.push(h_flex().id("run-spec-head").h(r.row_px).px(8).gap(8).flex_none().items_center()
        .child(this.label((this.showBuilt ? w.head_built : w.head_ready) + " (" + specs.length + ")", "text_muted"))
        .child(div().flex_1())
        .child(this.projectChipLike("run-built-chip", w.built_chip, this.showBuilt, w.built_tip, cx)));
      if (!specs.length) list.push(this.ui(div().h(r.row_px).px(8).flex().items_center(), 12, "text_dim").child(this.showBuilt ? w.none_built : w.none_ready));
      specs.forEach((x) => list.push(this.listRow(x, cx)));
      list.push(div().h(r.row_px).px(8).flex().items_center().child(this.label(w.head_flows + " (" + lists.flows.length + ")", "text_muted")));
      if (!lists.flows.length) list.push(this.ui(div().h(r.row_px).px(8).flex().items_center(), 12, "text_dim").child(w.none_flows));
      lists.flows.forEach((x) => list.push(this.listRow(x, cx)));
    }
    const detail = detailRows(r, row, doc, this.stop, now).map((l) => h_flex().min_h(r.row_px).gap(8).items_start()
      .child(this.ui(div().w(64).flex_none(), 11, "text_muted").child(l[0]))
      .child(this.ui(div().flex_1().min_w(0).tooltip(l[3] || l[1]), 12, l[2]).child(l[1])));
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    return fullLayout(ui, r.grid, {
      id: "run", head: head, list: list, detail: detail, foot: this.footRows(cx, lists, row, setup, busy, doc), footRows: r.foot_rows,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty), 11, "text_muted").child(w.foot_empty),
      listPx: listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW)), onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
      .on_mouse_down("back", () => this.back())
      .on_window_mouse_up("back", () => this.back())
      .on_key_down((e, cx2) => {
        if (e.keystroke === "escape") {
          this.confirm = null;
          this.sel = null;
          cx2.notify();
        }
      });
  }

  // footRows: exactly six grid rows, so the strip keeps its size (rule 6). Rows 1 to 3 are the quick job bar:
  // the project chips, the text field with the characters left, and the three buttons. Rows 4 to 6 are the confirm
  // strip after a first press (the question, Foreman's steps and spec, Confirm and Cancel), else the notice or the
  // muted hint.
  footRows(cx, lists, row, setup, busy, doc) {
    const r = this.rules;
    const w = r.words;
    const g = r.grid.row;
    const acting = this.acting || busy;
    const names = projectsOf(r, this.spaceName(), doc);
    if (!this.project || names.indexOf(this.project) < 0) this.project = defaultProject(r, names, doc);
    const ts = textState(r, this.fieldText);
    const q = quickState(r, { setup: setup, busy: acting, project: this.project, text: this.fieldText });
    const sf = startState(r, { setup: setup, busy: acting, row: row });
    const op = openState(r, row);
    const rowOf = (id) => h_flex().id("run-foot-" + id).h(g).w_full().flex_none().gap(8).items_center().overflow_hidden();
    const chips = rowOf("project").child(this.label(w.label_project_bar, "text_muted").w(64));
    names.forEach((n) => chips.child(this.projectChip(n, n === this.project, cx)));
    if (!names.length) chips.child(this.ui(div().flex_1().truncate().tooltip(noProjectText(r, doc)), 11, "text_muted").child(noProjectText(r, doc)));
    const field = rowOf("field").child(this.label(w.label_text_bar, "text_muted").w(64));
    if (this.field) field.child(div().flex_1().min_w(0).h(g).overflow_hidden().child(Input.new(this.field)));
    field.child(this.mono(div().flex_none().w(84).tooltip(ts.reason), 11, ts.left < 0 ? "warn" : "text_muted")
      .child(ts.left < 0 ? fill(w.chars_over, { n: -ts.left }) : fill(w.chars_left, { n: ts.left })));
    const buttons = rowOf("buttons").child(div().w(64).flex_none())
      .child(this.button("run-quick", w.quick_job, (e, cx2) => this.press("quick", { project: this.project, text: this.fieldText }, cx2), q.on, false, q.reason))
      .child(this.button("run-start", w.start_flow, (e, cx2) => this.press("start", { spec: row ? row.spec : "" }, cx2), sf.on, true, sf.reason))
      .child(this.button("run-open", w.open_spec, () => this.openInViewer(row.spec), op.on, true, op.reason));
    const rows = [chips, field, buttons];
    const c = this.confirm;
    if (c) {
      const t = confirmText(r, c.kind, c.p.project || "", c.out);
      rows.push(this.ui(rowOf("question").tooltip(t.question), 12, "warn").child(t.question));
      rows.push(this.ui(rowOf("steps").tooltip(t.hover || t.steps), 11, "text").child(t.steps + (t.spec ? " | " + t.spec : "")));
      rows.push(rowOf("confirm")
        .child(this.button("run-confirm", w.confirm, (e, cx2) => this.confirmAct(cx2), !this.acting, false, w.off_busy))
        .child(this.button("run-cancel", w.cancel, (e, cx2) => { this.confirm = null; cx2.notify(); }, true, true)));
    } else {
      const n = this.notice;
      // The notice takes the three rows of the confirm strip, wrapped, so a refusal of Foreman is read in full.
      rows.push(this.ui(rowOf("notice").h(g * 3).items_start().whitespace_normal().tooltip(n ? n.text : w.foot_empty), 11, n ? n.token : "text_muted").child(n ? n.text : w.foot_empty));
    }
    return rows;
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
