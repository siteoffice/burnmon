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
import { v_flex, h_flex, Input, InputState, Checkbox, ScrollHandle } from "gpui-base";
import { appHome, home, exec, readTextFile, checking, theme, run, props, shared, setShared, terminals, spaces, panes, focused, window, settings, fonts } from "herdr";

// The shared slots: the data both views read, the pick the compact view hands to the full view.
const SLOT = "znd.git.state";
const PICK = "znd.git.pick";
// The lands that znd does in a worker, by repo folder. A shared value, so it outlives a closed panel.
const ACT = "znd.git.act";
// The pull request the Review view shows: "<repo folder>|<number or current>", set by the first Land press.
const REVIEW_PR = "znd.review.pr";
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
// program is always znd (PROGRAM); nothing here starts a shell. seen is the hash of the dry run that the
// strip shows, "" when it gave none; znd refuses the run when the plan changed since.
function buildArgv(rules, recipe, repo, form, mode, seen) {
  const argv = ["git", recipe, "--cwd", repo.path];
  if (recipe === "save") {
    argv.push("--files");
    for (const p of savePaths(rules, repo.files, form.checked)) argv.push(p);
    argv.push("--message", String(form.message || ""));
  } else if (recipe === "tag") {
    argv.push("--tag", String(form.tag || "").trim(), "--message", String(form.message || ""));
  }
  argv.push(mode);
  if (seen) argv.push("--seen", seen);
  return argv;
}

// exitText: the one result line of an exit code of `znd git` (codes 0, 1, 2, 3 and 5; 4 belongs to `answer`).
function exitText(rules, code, stderr) {
  const t = rules.exit_text;
  const line = firstLine(stderr);
  if (code === 0) return t["0"];
  if (code === 1) return t["1"] + (line ? ": " + line : "");
  if (code === 2) return t["2"] + (line ? ": " + line : "");
  if (code === 3) return t["3"] + (line ? ": " + line : "");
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
    snippet: "", expect: "", err: "", result: "", seen: "",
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
    next.seen = "";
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
    const seen = lines.filter((l) => l.indexOf("# plan ") === 0).map((l) => l.slice(7))[0] || "";
    const snippet = lines.filter((l) => l.trim() !== "" && l.indexOf("# expect: ") !== 0 && l.indexOf("# plan ") !== 0).join("\n");
    return stripCopy(s, { phase: "ready", snippet: snippet, expect: expect, err: "", seen: seen });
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

// A land answers at once with the number of its act, and znd act status reads how far it is.
function actNumber(stdout) {
  const m = String(stdout || "").replace(/\r/g, "").match(/^# act (\d+)$/m);
  return m ? Number(m[1]) : 0;
}

// actAnswer: the entry after a status read. A read that did not work keeps what was known.
function actAnswer(entry, res) {
  if (!res || res.rejected || res.code !== 0) return entry;
  let doc = null;
  try { doc = JSON.parse(res.stdout); } catch (e) { return entry; }
  if (!doc || !doc.state) return entry;
  return { n: entry.n, state: String(doc.state), reason: String(doc.reason || "") };
}

function actEnded(entry) {
  return !!entry && (entry.state === "done" || entry.state === "failed");
}

function actLine(rules, entry) {
  const w = rules.words;
  if (entry.state === "failed") return fill(w.act_failed, { reason: entry.reason });
  return fill(w.act_state, { state: entry.state });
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
  if (kind === "review") return String(view || "") === "review";
  if (kind === "review-panel") return String(panel || "") === "review";
  return kind === "panel" ? String(panel || "") === "git" : String(view || "") === "git";
}

// ---- The Review view (run B11): the pure rules. The class below only draws and calls them. ----

// reviewKey: the shared value znd.review.pr, "<repo folder>|<pull request number>". An empty number means
// the pull request of the branch checked out in the repo ("current"), because the repo list has only a count.
function reviewKey(repoPath, pr) {
  return String(repoPath) + "|" + (pr ? String(pr) : "current");
}

function parseReviewKey(raw) {
  const s = String(raw || "");
  const i = s.lastIndexOf("|");
  if (i <= 0) return null;
  return { repo: s.slice(0, i), pr: s.slice(i + 1) || "current" };
}

// groupFiles: the files in the six layers, riskiest first; a layer with no file is not listed. Inside a layer
// the files are sorted by path. folded is a map layer -> true for a group the person folded.
function groupFiles(rules, files, folded) {
  const out = [];
  for (const layer of rules.layers) {
    const rows = (files || []).filter((f) => f.layer === layer).sort((a, b) => (a.path < b.path ? -1 : a.path > b.path ? 1 : 0));
    if (rows.length === 0) continue;
    out.push({ layer: layer, word: rules.layer_words[layer] || layer, count: rows.length, folded: !!(folded && folded[layer]), rows: rows });
  }
  return out;
}

// headlineOf: the one fact that stands out on the accept card, the first that holds: policy files, acting
// code, failing checks, no pass receipt, running checks, no checks, else the calm line. A fact, never a verdict.
function headlineOf(rules, doc) {
  const h = rules.headlines;
  const c = (doc && doc.layer_counts) || {};
  if (c.policy > 0) return c.policy === 1 ? h.policy_one : fill(h.policy_many, { n: c.policy });
  if (c.acting > 0) return c.acting === 1 ? h.acting_one : fill(h.acting_many, { n: c.acting });
  const checks = doc && doc.pr ? doc.pr.checks : "";
  if (checks === "fail") return h.checks_fail;
  // A diff that was too large or too slow was never read for acting code, so it never reads as calm.
  if (doc && doc.diff_note) return doc.diff_note;
  const rec = doc && doc.receipt;
  if (!(rec && rec.found)) return (rec && rec.reason) || h.no_receipt;
  if (checks === "pending") return h.checks_pending;
  if (checks === "") return h.no_checks;
  return h.calm;
}

// landHandOff: the first Land press in the Git panel or the Git view. It sets the pull request to review and
// the view to Review, keeps the view before it, and runs no znd command (the plan holds no argument list).
function landHandOff(repo, nowView) {
  const now = String(nowView || "terminals");
  return { key: reviewKey(repo.path, ""), view: "review", before: now !== "review" ? now : null };
}

// landGate: the check before the first Land press in Review. fresh is the answer of a new `znd review show`,
// or null when that read failed. A pull request that is not open, or whose head moved, turns Land off.
function landGate(rules, onScreenSha, fresh) {
  const w = rules.words;
  if (!fresh || !fresh.pr) return { ok: false, text: "" };
  if (fresh.pr.state !== "OPEN") return { ok: false, text: w.review_closed };
  if (fresh.pr.head_sha !== onScreenSha) return { ok: false, text: w.review_changed };
  return { ok: true, text: "" };
}

// firstSelection: the id kept when it is still listed, else the first id, else "" (run B39: a view with rows
// never shows "No ... selected"). Each view mod holds its copy.
function firstSelection(ids, current) {
  const list = ids || [];
  if (current && list.indexOf(current) >= 0) return current;
  return list.length ? list[0] : "";
}

// reviewPickFor (run B47): the selected row of the Review list. Without a click it is always the first (oldest)
// row, so a newer pull request that arrived first from one repo does not stay selected. A clicked row stays
// while it is listed.
function reviewPickFor(ids, current, clicked) {
  return firstSelection(ids, clicked ? current : "");
}

// reviewListRows (run B47): the open pull requests of all repos as one flat list, oldest first by creation time
// (ties by repo name, then number). lists maps a repo path to { doc, err }, doc being znd review list --json.
// Each row id is a review key (repo path and number), so the row feeds the same read as Open review.
function reviewListRows(rules, lists, repos, nowMs) {
  const rows = [];
  for (const repo of repos || []) {
    const got = lists && lists[repo.path];
    if (!got || !got.doc || !Array.isArray(got.doc.prs)) continue;
    for (const p of got.doc.prs) {
      const created = Date.parse(p.created_at);
      rows.push({
        id: reviewKey(repo.path, p.number), repo: repo.name, path: repo.path, number: p.number, title: String(p.title || ""),
        createdMs: Number.isFinite(created) ? created : 0, files: p.files > 0 ? p.files : 0,
        age: Number.isFinite(created) ? fmtAge(rules, Math.max(0, (nowMs - created) / 1000)) : "",
      });
    }
  }
  rows.sort((a, b) => a.createdMs - b.createdMs || (a.repo < b.repo ? -1 : a.repo > b.repo ? 1 : 0) || a.number - b.number);
  return rows;
}

// reviewListState (run B47): what the list says when there is nothing to list yet, as rows on the grid: the
// source first, then one row per repo with its state (reading, an error, or no open pull request). Never one
// sentence alone (DESIGN.md, never list).
function reviewListState(rules, repos, lists, loading, slot) {
  const rw = rules.review_words;
  if (!repos || repos.length === 0) {
    // An empty list is "No open changes" only when the Git list was read and had none: a failed or unfinished
    // read shows its error or "reading" (inventory five states).
    if (slot && slot.err) return [{ label: rw.list_source_label, text: slot.err, token: "warn" }];
    if (slot && !slot.atMs) return [{ label: rw.list_source_label, text: rw.list_source_text + ", " + rw.list_reading, token: "text_muted" }];
    return [{ label: rw.list_source_label, text: rules.words.review_empty, token: "text_muted" }];
  }
  const rows = [{ label: rw.list_source_label, text: rw.list_source_text, token: "text_muted" }];
  for (const repo of repos) {
    const got = lists && lists[repo.path];
    if (got && got.err) rows.push({ label: repo.name, text: got.err, token: "warn" });
    else if (got && got.doc) rows.push({ label: repo.name, text: got.doc.prs.length ? fill(rw.list_count, { n: got.doc.prs.length }) : rw.list_none, token: "text_muted" });
    else rows.push({ label: repo.name, text: loading ? rw.list_reading : rw.list_unread, token: "text_muted" });
  }
  return rows;
}

// landState: whether the Land button works, and the hover when it does not. A read error (gh signed out, a
// timeout) turns it off with the error line, a merged or closed pull request with its own line.
function landState(rules, doc, err) {
  if (err) return { on: false, tip: err };
  if (!doc) return { on: false, tip: "" };
  if (doc.pr.state !== "OPEN") return { on: false, tip: rules.words.review_closed };
  return { on: true, tip: "" };
}

// headMoved: a head that differs from the one the screen showed means the diff on screen is of the old head.
// It returns the diff state with a newer sequence number and no diff, and the picked file to read again, or
// no pick when that file left the pull request. A first read (no old head) is no move.
function headMoved(st, selected, oldSha, doc) {
  const sha = doc && doc.pr ? doc.pr.head_sha : "";
  if (!oldSha || !sha || oldSha === sha) return { moved: false, st: st, selected: selected, reread: "" };
  const still = (doc.files || []).some((f) => f.path === selected);
  return { moved: true, st: Object.assign({}, st, { latest: st.latest + 1, diff: null }), selected: still ? selected : "", reread: still ? selected : "" };
}

// rowPress: Enter on a focused row of the layers list does what a single click does.
function rowPress(key) {
  return key === "enter";
}

// receiptRows: the checks of the pass receipt as rows, the failed ones first, at most six, then one line with
// the count of the rest, so a failed check never hides behind a pass receipt.
function receiptRows(rules, checks) {
  const all = (checks || []).slice().sort((a, b) => (a.exit !== 0 ? 0 : 1) - (b.exit !== 0 ? 0 : 1));
  const rows = all.slice(0, 6).map((ck) => ({ text: fill(rules.review_words.receipt_check, { command: ck.command, exit: ck.exit }), ok: ck.exit === 0 }));
  if (all.length > 6) rows.push({ text: fill(rules.review_words.more_checks, { n: all.length - 6 }), ok: true });
  return rows;
}

// landStripRepo: the repo object the Land strip works on, built from the pull request on screen.
function landStripRepo(doc, repoPath) {
  return { id: repoPath, name: lastFolder(repoPath), path: repoPath, branch: (doc && doc.pr && doc.pr.branch) || "" };
}

// diffStart and diffAnswer: a newer diff answer is never overwritten by an older one. Each read takes the
// next sequence number; an answer counts only when its number is still the latest.
function diffStart(st) {
  const seq = st.latest + 1;
  return { seq: seq, state: Object.assign({}, st, { latest: seq, diff: null }) };
}

function diffAnswer(st, seq, diff) {
  return seq === st.latest ? Object.assign({}, st, { diff: diff }) : st;
}

// diffRows: the lines of one file's diff with their kind (hunk, add, del, ctx) and whether the line is an
// acting line (its number in the new file is in acting). Line numbers follow the hunk headers.
function diffRows(text, acting) {
  const set = {};
  for (const n of acting || []) set[n] = true;
  const rows = [];
  let no = 0;
  let inHunk = false;
  for (const line of String(text || "").split("\n")) {
    const m = String(line).match(/^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@/);
    if (m) {
      no = Number(m[1]);
      inHunk = true;
      rows.push({ text: line, kind: "hunk", acting: false });
    } else if (line.indexOf("diff --git ") === 0) {
      inHunk = false;
      rows.push({ text: line, kind: "hunk", acting: false });
    } else if (!inHunk) {
      rows.push({ text: line, kind: "hunk", acting: false });
    } else if (line.charAt(0) === "+") {
      rows.push({ text: line, kind: "add", acting: !!set[no] });
      no++;
    } else if (line.charAt(0) === "-") {
      rows.push({ text: line, kind: "del", acting: false });
    } else {
      rows.push({ text: line, kind: "ctx", acting: false });
      if (line.charAt(0) !== "\\") no++;
    }
  }
  return rows;
}

// isListedRead: a znd command the Review view may run is one of the two reads in rules.json (review_reads),
// each a read command; nothing else starts from this view.
function isListedRead(rules, argv) {
  return rules.review_reads.indexOf(argv.slice(0, 3).join(" ")) >= 0;
}

// reportOpen: whether Open report or Open blind check can run, the file it opens, and the hover when it cannot.
function reportOpen(rules, report, slug) {
  if (report && report.path) return { on: true, tip: "", file: report.path };
  return { on: false, tip: fill(rules.words.no_report, { slug: slug }), file: "" };
}

// viewerSteps: the viewer opens beside a terminal, so a centre view that covers the terminals shows them first.
function viewerSteps(view) {
  const v = String(view || "terminals");
  return v === "terminals" ? { terminals: false, before: "" } : { terminals: true, before: v };
}

// backChild: the centre view that Back from the view `own` shows: the view kept before it, if it is one the
// layout holds and not the view itself, else Terminals.
function backChild(own, before) {
  const v = String(before || "");
  const known = ["terminals", "settings", "burn", "git", "rules", "skills", "machine", "files", "review", "run"];
  return v !== own && known.indexOf(v) >= 0 ? v : "terminals";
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

// reviewCompactRows: the row count of each child of the Review compact panel: the label row, one card (the
// count line, one row per listed repo, the button Open review) and the foot line.
function reviewCompactRows(shownCount) {
  return [1, 3 + shownCount, 1];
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
async function znd(rules, argv, timeoutMs) {
  if (checking()) return { code: -1, stdout: "", stderr: "not run while herdr-app check loads the mod", rejected: true };
  try {
    return await exec(PROGRAM, argv, { timeout: timeoutMs || rules.timeout_ms });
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

export default class Git extends View {
  init(initProps, cx) {
    const given = props() || initProps || {};
    this.kind = given.view || "git";
    this.rules = null;
    this.tokens = {};
    this.base = baseOf(null);
    this.winW = 1536;
    this.listScroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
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
    // The Review view's state (run B11): the answer of znd review show, the picked file and its diff.
    this.rv = null;
    this.loadedKey = "";
    this.selectedFile = "";
    this.folded = {};
    this.reviewPick = "";
    this.reviewClicked = false;
    // The open pull requests of the repos in the list (run B47): one znd review list read per repo.
    this.rl = { lists: {}, loading: false, key: "", atMs: 0 };
    this.landMsg = "";
    this.diffSt = { latest: 0, diff: null };
    this.diffBusy = false;
    this.diffPending = "";
    cx.spawn(async (cx2) => {
      await this.loadStatic();
      // The Review view reads only when it shows, and only on its three events, so it reads nothing here.
      if (this.kind !== "review") await this.refresh();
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
    this.base = baseOf(tf);
    applyBase(this.rules, this.base);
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
      // Review reads the pull request through takeReviewPr; with none chosen it reads the repo list once, to offer the open ones.
      if (this.kind !== "review") await this.refresh();
      else if (!shared(REVIEW_PR)) await this.refresh();
      cx2.notify();
    });
  }

  // pollActs asks znd how far each land is that has not ended. It returns whether one just ended.
  async pollActs() {
    let ended = false;
    for (const path of Object.keys(shared(ACT) || {})) {
      const entry = shared(ACT)[path];
      if (actEnded(entry)) continue;
      const res = await znd(this.rules, ["act", "status", String(entry.n), "--json"]);
      const next = actAnswer(entry, res);
      setShared(ACT, Object.assign({}, shared(ACT), { [path]: next }));
      ended = ended || actEnded(next);
    }
    return ended;
  }

  // actRow: the one line of the land of this repo, null without one.
  actRow(repo) {
    const entry = repo && (shared(ACT) || {})[repo.path];
    if (!entry) return null;
    const line = actLine(this.rules, entry);
    return this.ui(div().h(this.rules.row_px).flex().items_center().truncate().tooltip(line), 13, entry.state === "failed" ? "warn" : "text").child(line);
  }

  // A 5 s data timer, and only while a view of this mod shows. Nothing else reads. Review reads only the state
  // of a land on it: a pull request changes slower than a person reads it, and Land checks the head before it runs.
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
        const ended = await this.pollActs();
        if (this.kind !== "review") await this.refresh(ended);
        else if (ended && this.rv) await this.loadShow(this.rv.key, this.rv.auto);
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
    // A pull request can have more rows than the pool holds, so a row gets a handle of its own when the pool is empty.
    if (!this.fhs[id]) this.fhs[id] = this.fhPool.pop() || (this.rcx ? this.rcx.focus_handle() : this.focus);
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
    // In Review the strip's repo is the folder of the pull request on screen, not a row of the repo list.
    if (this.kind === "review") return this.rv && this.rv.doc && this.rv.repo === id ? landStripRepo(this.rv.doc, id) : null;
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
    // Land goes through Review: the first press in the Git panel or the Git view opens it and runs nothing.
    if (recipe === "land" && this.kind !== "review") {
      this.landToReview(repo);
      cx.notify();
      return;
    }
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
    const argv = buildArgv(this.rules, s.recipe, repo, this.formOf(), this.rules.mode_yes, s.seen);
    cx.spawn(async (cx2) => {
      // A land waits longer: where no worker can live on, it runs inside this call.
      const res = await znd(this.rules, argv, s.recipe === "land" ? this.rules.land_timeout_ms : this.rules.timeout_ms);
      const r = res.rejected ? { code: -1, stderr: rejectedText(this.rules, res.stderr) } : res;
      const act = s.recipe === "land" && r.code === 0 ? actNumber(r.stdout) : 0;
      if (act) {
        // The act line takes the place of the strip until the land has ended.
        setShared(ACT, Object.assign({}, shared(ACT), { [repo.path]: { n: act, state: this.rules.words.act_first, reason: "" } }));
        if (this.strip && this.strip.repoId === s.repoId) this.strip = null;
        cx2.notify();
        await this.pollActs();
      } else if (this.strip && this.strip.repoId === s.repoId) this.strip = stripDone(this.rules, this.strip, r);
      // After a result the panel forces one redraw from a fresh read; Review reads the pull request again.
      if (this.kind === "review" && this.rv) await this.loadShow(this.rv.key, this.rv.auto);
      else await this.refresh(true);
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
    const child = this.kind === "review" ? backChild("review", v) : v !== "git" && ["terminals", "settings", "burn", "run"].indexOf(v) >= 0 ? v : "terminals";
    setShared("znd.view", child);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
    if (child === "terminals") this.focusTerminal();
  }

  // landToReview: the first Land press in the Git panel or the Git view. It shows Review on the pull request of
  // the repo's branch and keeps the view before it for Back. It runs no znd command: the dry run and the
  // merge belong to the Land strip inside Review.
  landToReview(repo) {
    const p = landHandOff(repo, shared("znd.view"));
    setShared(REVIEW_PR, p.key);
    setShared("znd.review.seq", Date.now());
    if (p.before !== null) setShared("znd.view.before", p.before);
    setShared("znd.view", p.view);
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: p.view });
  }

  // takeReviewPr: Review reads the pull request when it shows with a new pull request (event 1 of 3).
  takeReviewPr(cx) {
    if (this.kind !== "review" || !this.shows()) return;
    const key = String(shared(REVIEW_PR) || "");
    const stamp = key + "#" + String(shared("znd.review.seq") || "");
    if (!key || stamp === this.loadedKey) return;
    this.loadedKey = stamp;
    this.selectedFile = "";
    this.strip = null;
    this.landMsg = "";
    this.diffSt = { latest: this.diffSt.latest + 1, diff: null };
    cx.spawn(async (cx2) => {
      await this.loadShow(key);
      cx2.notify();
    });
  }

  // readShow runs `znd review show` for one pull request ("current" or a number) and returns the document or
  // the reason, in plain words plus the first error line.
  async readShow(repo, pr) {
    const argv = ["review", "show", "--json", "--cwd", repo, "--pr", String(pr)];
    const res = isListedRead(this.rules, argv) ? await znd(this.rules, argv) : { code: -1, stdout: "", stderr: "not a listed read", rejected: true };
    if (res.rejected) return { doc: null, err: rejectedText(this.rules, res.stderr) };
    if (res.code !== 0) return { doc: null, err: exitText(this.rules, res.code, res.stderr) };
    const doc = parseJson(res.stdout);
    if (!doc || !doc.pr) return { doc: null, err: "znd review show did not print JSON" };
    return { doc: doc, err: "" };
  }

  // readReviewList runs `znd review list` for one repo and returns { doc } or { err } in plain words.
  async readReviewList(repo) {
    const argv = ["review", "list", "--json", "--cwd", repo.path];
    const res = isListedRead(this.rules, argv) ? await znd(this.rules, argv) : { code: -1, stdout: "", stderr: "not a listed read", rejected: true };
    if (res.rejected) return { err: rejectedText(this.rules, res.stderr) };
    if (res.code !== 0) return { err: exitText(this.rules, res.code, res.stderr) };
    const doc = parseJson(res.stdout);
    if (!doc || !Array.isArray(doc.prs)) return { err: "znd review list did not print JSON" };
    return { doc: doc };
  }

  // loadReviewList reads the open pull requests of every repo with one, one repo after the other, and shows each
  // answer as it comes (the rows of the list fill in). The key is the repos it read, so a new set reads again.
  async loadReviewList(cx) {
    const repos = this.openChanges();
    const key = repos.map((x) => x.id).join("|");
    if (this.rl.loading) return;
    this.rl = { lists: this.rl.key === key ? this.rl.lists : {}, loading: true, key: key, atMs: this.rl.atMs };
    cx.notify();
    for (const repo of repos) {
      const got = await this.readReviewList(repo);
      this.rl = Object.assign({}, this.rl, { lists: Object.assign({}, this.rl.lists, { [repo.path]: got }) });
      cx.notify();
    }
    this.rl = Object.assign({}, this.rl, { loading: false, atMs: Date.now() });
  }

  // loadShow reads one pull request. auto is true for the background read of the selected row of the list: it
  // fills the detail beside the list and never turns the view into the file layers (only Open review does).
  async loadShow(key, auto) {
    const k = parseReviewKey(key);
    if (!k || !this.rules) return;
    const same = this.rv && this.rv.key === key;
    this.rv = { key: key, repo: k.repo, doc: same ? this.rv.doc : null, err: "", loading: true, readAtMs: same ? this.rv.readAtMs : 0, auto: !!auto };
    if (this.rcx) this.rcx.notify();
    const got = await this.readShow(k.repo, k.pr);
    if (!this.rv || this.rv.key !== key) return;
    const before = this.rv.doc;
    this.rv = Object.assign({}, this.rv, { doc: got.doc || this.rv.doc, err: got.err, loading: false, readAtMs: got.doc ? Date.now() : this.rv.readAtMs });
    if (got.doc) this.resetDiffOnMove(before, got.doc);
  }

  // resetDiffOnMove: a head that moved leaves the diff on screen stale, because the diff state is keyed by path
  // only. Clear it and read the picked file again (or drop the pick when the file left the pull request).
  resetDiffOnMove(before, after) {
    const m = headMoved(this.diffSt, this.selectedFile, before && before.pr ? before.pr.head_sha : "", after);
    if (!m.moved) return;
    this.diffSt = m.st;
    this.selectedFile = m.selected;
    if (m.reread && this.rcx) this.loadDiff(m.reread, this.rcx);
  }

  // Refresh (event 2 of 3): read the same pull request again.
  refreshReview(cx) {
    // Without a pull request open on screen, Refresh reads the list of open pull requests again.
    if (!this.rv || this.rv.auto || !this.rv.doc) {
      cx.spawn(async (cx2) => {
        await this.loadReviewList(cx2);
        cx2.notify();
      });
    }
    if (!this.rv) return;
    const key = this.rv.key;
    const auto = this.rv.auto;
    cx.spawn(async (cx2) => {
      await this.loadShow(key, auto);
      cx2.notify();
    });
  }

  toggleGroup(layer, cx) {
    this.folded = Object.assign({}, this.folded, { [layer]: !this.folded[layer] });
    cx.notify();
  }

  selectFile(path, cx) {
    this.selectedFile = path;
    this.loadDiff(path, cx);
    cx.notify();
  }

  // loadDiff: one `znd review diff` at a time. A pick made while one runs waits and runs after it; an answer
  // counts only while its sequence number is the latest (diffAnswer), so an older one never overwrites a newer.
  loadDiff(path, cx) {
    const doc = this.rv ? this.rv.doc : null;
    if (!doc) return;
    if (this.diffBusy) {
      this.diffPending = path;
      return;
    }
    this.diffBusy = true;
    const st = diffStart(this.diffSt);
    this.diffSt = st.state;
    const repo = this.rv.repo;
    cx.spawn(async (cx2) => {
      const argv = ["review", "diff", "--json", "--cwd", repo, "--pr", String(doc.pr.number), "--file", path];
      const res = isListedRead(this.rules, argv) ? await znd(this.rules, argv) : { code: -1, stdout: "", stderr: "not a listed read", rejected: true };
      let d;
      if (res.rejected) d = { path: path, text: "", reason: rejectedText(this.rules, res.stderr) };
      else if (res.code !== 0) d = { path: path, text: "", reason: exitText(this.rules, res.code, res.stderr) };
      else d = parseJson(res.stdout) || { path: path, text: "", reason: "znd review diff did not print JSON" };
      this.diffSt = diffAnswer(this.diffSt, st.seq, d);
      this.diffBusy = false;
      const next = this.diffPending;
      this.diffPending = "";
      if (next) this.loadDiff(next, cx2);
      cx2.notify();
    });
  }

  // landPress (event 3 of 3): read the pull request again before the first press. A head that moved, or a
  // pull request that is no longer open, turns Land off with its line; the screen shows the new facts and the
  // next press compares against them. Otherwise the D3 strip starts, unchanged.
  landPress(cx) {
    const rv = this.rv;
    if (!rv || !rv.doc) return;
    const onScreen = rv.doc.pr.head_sha;
    cx.spawn(async (cx2) => {
      const got = await this.readShow(rv.repo, rv.doc.pr.number);
      if (got.doc && this.rv) {
        this.rv = Object.assign({}, this.rv, { doc: got.doc, err: "", readAtMs: Date.now() });
        this.resetDiffOnMove(rv.doc, got.doc);
      } else if (!got.doc && this.rv) {
        this.rv = Object.assign({}, this.rv, { err: got.err });
      }
      const gate = landGate(this.rules, onScreen, got.doc);
      if (!gate.ok) {
        this.landMsg = gate.text || got.err;
        this.strip = null;
        cx2.notify();
        return;
      }
      this.landMsg = "";
      this.pick(landStripRepo(got.doc, rv.repo), "land", cx2);
    });
  }

  // openReport: the viewer opens a report file beside a terminal (pane.split with znd-viewer).
  openReport(file) {
    if (!file) return;
    const p = viewerSteps(shared("znd.view"));
    if (p.terminals) {
      setShared("znd.view.before", p.before);
      setShared("znd.view", "terminals");
      run("layout.select", { stack: "body", child: "cockpit" });
      run("layout.select", { stack: "centre", child: "terminals" });
    }
    if (this.rules.herdr_commands.indexOf("pane.split") >= 0) run("pane.split", { direction: "right", mod: "znd-viewer", props: { file: file } });
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    if (!this.tokensOk) return this.renderNoTokens();
    if (!this.rules) return v_flex().size_full().bg(this.tok("surface")).p(8).child(div().text_size(13).text_color(this.tok("text_dim")).child("Loading"));
    this.takePick(cx);
    this.takeReviewPr(cx);
    this.wake(cx);
    if (this.kind === "review") return this.renderReview(cx);
    if (this.kind === "review-panel") return this.renderReviewCompact(cx);
    return this.kind === "panel" ? this.renderCompact(cx) : this.renderFull(cx);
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

  // button: the five looks of UI rule 19 (default, hover, pressed, focus ring, off). An off button shows
  // its reason on hover and still takes the keyboard focus.
  button(id, label, onClick, enabled, other, offTip, height) {
    const on = enabled !== false;
    const b = this.rules.style.button;
    const o = this.rules.style.button_other;
    const accent = this.tok("accent");
    const fill = tint(accent, "26", this.tok("surface_hover"));
    return div().id(id).h(height || b.h).min_w(b.min_w).px(b.pad_x).flex().items_center().justify_center().flex_none().rounded(b.radius).track_focus(this.fh(id))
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
    if (st.kind === "missing" || st.kind === "bad") return { head: w.no_snapshot, tail: this.rules.view_words.error_todo + (this.cur().err ? "  |  " + this.cur().err : "") };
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
      .child(headState(age, age + (this.cur().atMs ? " | " + fmtExact(this.cur().atMs) : ""), (el) => this.mono(el, 11, "text_muted"), (x) => x));
    const body = v_flex().id("git-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).child(head);
    if (empty) {
      return body.child(this.ui(div().tooltip(empty.tail), 12, "text_muted").child(empty.head))
        .child(this.ui(div().truncate().tooltip(empty.tail), 11, "text_muted").child(empty.tail));
    }
    if (open.length === 0) body.child(this.ui(div(), 12, "text_muted").child(w.no_open_repo));
    open.slice(0, r.compact.max_cards).forEach((repo, i) => {
      const card = v_flex().id("git-card-" + repo.id).h(plan[i + 1].height).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
        .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden()
        .child(h_flex().h(r.grid.row).items_center().gap(8)
          .child(this.cond(div().flex_1().min_w(0).truncate().tooltip(repo.path), 13, "text").child(repo.name))
          .child(this.mono(div().flex_none().tooltip(repo.next), 11, "text_muted").child(this.stopWord(repo))))
        .child(h_flex().h(r.grid.row).items_center().child(this.stageBar(repo)))
        .child(h_flex().h(r.grid.row).items_center().child(this.ui(div().flex_1().truncate().tooltip(repo.next), 11, "text_muted").child(repo.next)));
      if (i === 0) {
        const fits = fitsTable(r, repo);
        const row = h_flex().h(r.grid.row).items_center().gap(6);
        for (const recipe of r.recipes) {
          const f = fits[recipe];
          row.child(this.button("git-c-" + recipe, r.recipe_labels[recipe], (e, cx2) => {
            if (recipe === "land") {
              this.landToReview(repo);
              cx2.notify();
            } else this.openFull(repo, recipe);
          }, f.on, true, f.reason, r.grid.row));
        }
        card.child(row);
      }
      body.child(card);
    });
    const hid = hiddenPublished(repos);
    const foot = w.foot_compact + (hid ? " | " + fill(w.published_hidden, { p: hid }) : "");
    return body.child(fitRow(plan[plan.length - 1].height, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_land), 11, "text_muted").child(foot)));
  }

  // renderReviewCompact: the compact panel of Review, drawn as the cockpit picture shows it. Three children of
  // whole grid rows (gridPlan): the label row, one card with the count line and at most max_cards repos with
  // open pull requests (one row each) and the button Open review, the foot line. It reads the repo list the
  // Git views read, `znd git list --json`, so it names a pull request only by its repo and its count.
  renderReviewCompact(cx) {
    const r = this.rules;
    const w = r.words;
    const s = r.style;
    const st = snapState(r, this.cur().snap, Date.now());
    const repos = this.repos();
    const empty = this.emptyText(st, repos);
    const open = repos.filter((x) => x.prs > 0 && x.github && !x.missing);
    const shown = open.slice(0, r.compact.max_cards);
    const plan = gridPlan(r, reviewCompactRows(shown.length));
    const age = st.kind === "ok" && st.ageSec !== null ? (st.stale ? w.stale + ", " : w.file + ", ") + fmtAge(r, st.ageSec) : "";
    const head = h_flex().h(plan[0].height).items_center().gap(8)
      .child(this.label(w.review_panel_label, "accent")).child(div().flex_1())
      .child(headState(age, age + (this.cur().atMs ? " | " + fmtExact(this.cur().atMs) : ""), (el) => this.mono(el, 11, "text_muted"), (x) => x));
    const card = v_flex().id("review-panel-card").h(plan[1].height).w_full().flex_none().px(s.card.pad_x).rounded(s.card.radius)
      .bg(this.tok(s.card.bg)).border_1().border_color(this.tok(s.card.line_colour)).overflow_hidden();
    if (empty) {
      card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(empty.head), 13, "warn").child(empty.head)));
      card.child(this.ui(div().h(r.grid.row * 2).tooltip(empty.tail), 11, "text_muted").child(empty.tail));
    } else {
      const line = open.length === 0 ? w.review_none : fill(w.review_count, { n: open.reduce((a, x) => a + x.prs, 0), m: open.length });
      card.child(fitRow(r.grid.row, this.ui(div().flex_1().min_w(0).truncate().tooltip(line), 13, open.length === 0 ? "text_muted" : "text").child(line)));
      shown.forEach((repo) => {
        card.child(h_flex().id("review-panel-" + repo.id).h(r.grid.row).items_center().gap(8)
          .hover((x) => x.bg(this.tok("surface_hover")))
          .on_click((e, cx2) => { this.landToReview(repo); cx2.notify(); })
          .child(this.cond(div().flex_1().truncate().tooltip(repo.path), 12, "text").child(repo.name))
          .child(this.ui(div().flex_none().tooltip(fill(w.land_prs, { n: repo.prs })), 12, "text_muted").child(fill(w.land_prs, { n: repo.prs }))));
      });
      card.child(h_flex().h(r.grid.row).items_center().gap(6)
        .child(this.button("review-panel-open", w.review_open, (e, cx2) => { this.openReviewView(); cx2.notify(); }, true, false, "", r.grid.row)));
    }
    return v_flex().id("review-panel").size_full().on_scroll_wheel(zoomWheelHandler(settings, this.base.zoom, run)).p(12).gap(r.grid.gap).overflow_y_scrollbar().child(head).child(card)
      .child(fitRow(plan[2].height, this.ui(div().flex_1().min_w(0).truncate().tooltip(w.foot_review), 11, "text_muted").child(w.foot_review)));
  }

  // openReviewView: the centre stack shows Review, keeping the view before it in znd.view.before so Back returns.
  openReviewView() {
    const now = String(shared("znd.view") || "terminals");
    if (now !== "review") setShared("znd.view.before", now);
    setShared("znd.view", "review");
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: "review" });
  }

  // renderFull: the full view, the shared layout of run B27: the head row (Back, the count line, the source and
  // age), the body (the repo rows left, the detail of the selected repo right, each scrolling inside itself) and
  // the foot strip across the full width (the confirm strip: title, snippet or form, Confirm and Cancel).
  renderFull(cx) {
    const r = this.rules;
    const w = r.words;
    const st = snapState(r, this.cur().snap, Date.now());
    const repos = this.repos();
    const empty = this.emptyText(st, repos);
    const age = st.kind === "ok" && st.ageSec !== null ? fmtAge(r, st.ageSec) : "";
    const count = st.kind === "ok" ? countLine(r, repos, st) : "";
    const head = [
      this.button("git-back", w.back, () => this.back(), true, true),
      this.ui(div().flex_none(), 13, "text").child(w.title),
      this.mono(div().flex_1().truncate().tooltip(count), 13, "text").child(count),
      this.ui(div().flex_none().tooltip((st.stale ? r.view_words.partial + " | " : "") + w.file + (this.cur().atMs ? " | " + fmtExact(this.cur().atMs) : "")), 12, st.stale ? "warn" : "text_dim").child(age ? w.file + ", " + age : ""),
      this.button("git-refresh", w.git_refresh, (e, cx2) => { cx2.spawn(async (cx3) => { await this.refresh(true); cx3.notify(); }); }, !this.busy, true, this.busy ? r.view_words.loading.replace("{source}", "znd git list") : ""),
    ];
    let rows;
    if (empty) {
      rows = [this.ui(div().p(10).tooltip(empty.tail), 13, "warn").child(empty.head), this.ui(div().px(10).tooltip(empty.tail), 12, "text_muted").child(empty.tail)];
    } else {
      rows = [this.renderColumns()].concat(repos.map((repo) => this.renderRow(repo)));
    }
    // The first repo is selected on open, and again after a refresh that drops the selection.
    this.selected = firstSelection(repos.map((x) => x.id), this.selected);
    const sel = this.repoById(this.selected);
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    return fullLayout(ui, r.grid, {
      id: "git", head: head, list: rows, detail: this.renderDetail(sel, st), foot: this.renderStrip(sel, cx), footRows: r.foot_rows,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty), 11, "text_muted").child(w.foot_empty),
      listPx: listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW)), onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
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
      });
  }

  // renderReview: the Review view. Four parts of fixed size: the head line, the layers list on the left, the
  // diff in the middle and the accept card on the right, with the Land strip at its foot. The page never scrolls;
  // the layers list and the diff scroll inside themselves, vertical only. Every part names its source in plain words.
  renderReview(cx) {
    const r = this.rules;
    const w = r.words;
    const rw = r.review_words;
    const rv = this.rv;
    // A background read of the list (rv.auto) fills the detail beside the list; the file layers show only after Open review.
    const doc = rv && !rv.auto ? rv.doc : null;
    const ui = { v_flex: v_flex, h_flex: h_flex, div: div, tok: (n) => this.tok(n), style: this.rules.style };
    // The shared layout of run B27: the head row, the layers list left, the detail right (the accept card and
    // the diff of the picked file), and the Land strip across the full width at the foot.
    const frame = (head, list, detail, foot) => fullLayout(ui, r.grid, {
      id: "review", head: head, list: list, detail: detail, foot: foot, footRows: r.foot_rows,
      footEmpty: this.ui(div().h(r.grid.row).flex().items_center().truncate().tooltip(w.foot_empty_review), 11, "text_muted").child(w.foot_empty_review),
      listPx: listColumnPx(this.base.layout, logicalWidth(window, settings, this.winW)), onWheel: zoomWheelHandler(settings, this.base.zoom, run), listScroll: this.listScroll, detailScroll: this.detailScroll,
      onWidth: (w, cx) => { if (Math.abs(w - this.winW) >= 1) { this.winW = w; cx.notify(); } },
    }).track_focus(this.focus)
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
      });
    let headText = "";
    let source = "";
    if (doc) {
      const p = doc.pr;
      headText = fill(rw.head, { n: p.number, title: p.title }) + "  " + fill(rw.branch, { branch: p.branch, base: p.base }) + "  " +
        fill(rw.totals, { n: doc.totals.files, a: doc.totals.adds, d: doc.totals.dels }) + (p.state !== "OPEN" ? "  " + String(p.state).toLowerCase() : "");
      const ageS = rv.readAtMs ? Math.max(0, (Date.now() - rv.readAtMs) / 1000) : 0;
      source = ageS < 2 ? rw.source_now : fill(rw.source, { age: fmtAge(r, ageS) });
      if (doc.diff_note) headText += "  " + doc.diff_note;
    } else if (rv && rv.loading) {
      headText = rw.reading;
    }
    // A read error shows in the head line, also when an older read is still on screen.
    if (rv && rv.err) headText = rv.err;
    const busy = !!rv && rv.loading;
    const head = [
      this.button("review-back", w.back, () => this.back(), true, true),
      this.ui(div().flex_none(), 13, "text").child(w.review_title),
      this.ui(div().flex_1().truncate().tooltip(headText), 13, rv && rv.err ? "warn" : "text").child(readingText(headText, this.tok("text_muted"), !this.rules.reduced_motion)),
      this.ui(div().flex_none().tooltip(rv && rv.readAtMs ? fmtExact(rv.readAtMs) : ""), 12, "text_dim").child(source),
      this.button("review-refresh", w.review_refresh, () => this.refreshReview(cx), !busy && !this.rl.loading, true, busy ? rw.reading : ""),
    ];
    if (!doc) return frame(head, this.renderReviewEmpty(cx), this.renderReviewEmptyDetail(), this.renderReviewEmptyFoot(cx));
    // A first file is selected and its diff read, so the detail never says "No file selected" while files exist.
    const picked = firstSelection((doc.files || []).map((f) => f.path), this.selectedFile);
    if (picked && picked !== this.selectedFile) {
      this.selectedFile = picked;
      this.loadDiff(picked, cx);
    }
    const sel = this.selectedFile;
    const selFile = (doc.files || []).find((f) => f.path === sel);
    const groups = groupFiles(r, doc.files, this.folded);
    const listRows = [];
    for (const g of groups) {
      listRows.push(h_flex().id("review-g-" + g.layer).h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"))
        .track_focus(this.fh("review-g-" + g.layer))
        .focus((s) => s.border_2().border_color(this.tok("text")))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .on_click((e, cx2) => this.toggleGroup(g.layer, cx2))
        .on_key_down((e, cx2) => {
          if (rowPress(e.keystroke)) {
            cx2.stop_propagation();
            this.toggleGroup(g.layer, cx2);
          }
        })
        .child(this.ui(div().flex_1().truncate().tooltip(g.word), 12, r.layer_tokens[g.layer] || "text")
          .child((g.folded ? "+ " : "- ") + (g.count === 1 ? fill(rw.group_one, { layer: g.word }) : fill(rw.group, { layer: g.word, n: g.count })))));
      if (g.folded) continue;
      for (const f of g.rows) listRows.push(this.renderReviewFile(f, g.word, f.path === sel));
    }
    return frame(head, listRows, this.renderReviewCard(doc, cx).concat(this.renderReviewDiff(doc, sel, selFile)), this.renderReviewLand(doc, cx));
  }

  // The empty state: no pull request chosen, with the open pull requests of the repos in the Git list.
  renderReviewEmpty(cx) {
    const r = this.rules;
    const w = r.words;
    const rw = r.review_words;
    const rv = this.rv;
    const box = [];
    // The list of open pull requests stays on screen while the detail is read and after a failed read (run B44).
    if (rv && rv.err) box.push(fitRow(r.row_px, this.ui(div().flex_1().min_w(0).px(8).truncate().tooltip(rv.err), 12, "warn").child(rv.err)));
    const open = this.openChanges();
    // The open pull requests of the repos in the list, oldest first (run B47). The list is read once per set of
    // repos and again on Refresh.
    const key = open.map((x) => x.id).join("|");
    if (open.length && this.rl.key !== key && !this.rl.loading) {
      cx.spawn(async (cx2) => {
        await this.loadReviewList(cx2);
        cx2.notify();
      });
    }
    const rows = reviewListRows(r, this.rl.lists, open, Date.now());
    // The first row is selected. Its detail is read in the background, once per selection (the same read as Open review).
    this.reviewPick = reviewPickFor(rows.map((x) => x.id), this.reviewPick, this.reviewClicked);
    const pickKey = this.reviewPick;
    if (pickKey && this.autoKey !== pickKey && !(rv && rv.loading && !rv.auto)) {
      this.autoKey = pickKey;
      cx.spawn(async (cx2) => {
        await this.loadShow(pickKey, true);
        cx2.notify();
      });
    }
    for (const row of rows) {
      box.push(h_flex().id("review-pick-" + row.id).h(r.row_px).w_full().min_w(0).overflow_hidden().px(8).gap(8).items_center()
        .bg(this.reviewPick === row.id ? this.tok("surface_selected") : this.tok("surface"))
        .hover((s) => s.bg(this.tok("surface_hover")))
        .on_click((e, cx2) => {
          this.reviewPick = row.id;
          this.reviewClicked = true;
          cx2.notify();
        })
        .child(this.mono(div().w(40).flex_none(), 12, "text_muted").child("#" + row.number))
        .child(this.ui(div().flex_1().min_w(0).truncate().tooltip(row.repo + " | " + row.title + " | " + row.path), 12, "text").child(row.repo + "  " + row.title))
        .child(this.mono(div().flex_none().max_w(72).truncate().tooltip(row.age + (row.files ? " | " + fill(rw.list_files, { n: row.files }) : "")), 12, "text_muted").child(row.age + (row.files ? " " + fill(rw.list_files_short, { n: row.files }) : ""))));
    }
    // Nothing to list yet, or a repo that did not answer: rows on the grid with the source, never one sentence.
    const state = reviewListState(r, open, this.rl.lists, this.rl.loading, this.cur());
    (rows.length === 0 ? state : state.filter((x) => x.token === "warn")).forEach((x) => {
      box.push(h_flex().h(r.row_px).px(8).gap(8).items_center()
        .child(this.ui(div().w(110).flex_none().truncate().tooltip(x.label), 11, "text_muted").child(x.label))
        .child(this.ui(div().flex_1().min_w(0).truncate().tooltip(x.text), 12, x.token).child(readingText(x.text, this.tok("text_muted"), !this.rules.reduced_motion))));
    });
    return box;
  }

  // openChanges: the repos that have an open pull request, as the Git list reads them (today's read; the
  // pull request numbers and file counts need `znd review show`, which Review runs only for one request).
  openChanges() {
    return this.repos().filter((x) => x.prs > 0 && x.github && !x.missing);
  }

  // renderReviewEmptyDetail: the detail of the selected open change: its repo, path and number of requests.
  renderReviewEmptyDetail() {
    const r = this.rules;
    const w = r.words;
    const rw = r.review_words;
    const row = this.pickedRow();
    if (!row) return [];
    const rv = this.rv;
    const peek = rv && rv.auto && rv.doc && rv.key === row.id ? rv.doc : null;
    const line = (a, b, c) => h_flex().min_h(r.row_px).gap(8).items_start()
      .child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(a))
      .child(this.ui(div().flex_1().min_w(0).tooltip(b), 12, c || "text").child(b));
    const rows = [line(w.review_repo_label, row.repo), line(w.path_label, row.path, "text_muted"),
      line(w.review_pr_label, fill(rw.head, { n: row.number, title: row.title }))];
    // The detail read in the background for the selected pull request: its file count and size.
    if (peek) rows.push(line(w.review_files_label, fill(rw.totals, { n: peek.totals.files, a: peek.totals.adds, d: peek.totals.dels }), "text_muted"));
    else if (rv && rv.key === row.id && rv.err) rows.push(line(rw.list_source_label, rv.err, "warn"));
    else rows.push(line(rw.list_source_label, rw.list_source_text + ", " + rw.list_reading, "text_muted"));
    return rows;
  }

  // pickedRow: the row of the open pull request list that is selected, or null.
  pickedRow() {
    return reviewListRows(this.rules, this.rl.lists, this.openChanges(), Date.now()).find((x) => x.id === this.reviewPick) || null;
  }

  // renderReviewEmptyFoot: the foot of the Review view while no pull request is open on screen: Open review (the
  // selected open change) and Land (off until a change is open on screen, with the reason on hover).
  renderReviewEmptyFoot(cx) {
    const r = this.rules;
    const w = r.words;
    const row = this.pickedRow();
    return [h_flex().id("review-foot-buttons").h(r.row_px).gap(6).items_center()
      .child(this.button("review-open", w.open_review, (e, cx2) => {
        setShared(REVIEW_PR, row.id);
        setShared("znd.review.seq", Date.now());
        cx2.notify();
      }, !!row, false, w.open_review_off))
      .child(this.button("review-land-off", r.recipe_labels.land, () => {}, false, true, w.review_land_hint))];
  }

  // renderReviewFile: one dense row of the layers list. The layer word and the marks are words, so colour is
  // never the only signal. A single click opens its diff (rule 13).
  renderReviewFile(f, word, picked) {
    const r = this.rules;
    const rw = r.review_words;
    const acting = (f.acting_lines || []).length > 0;
    const mark = f.secret ? rw.secret_mark : f.binary ? rw.binary_mark : acting ? rw.acting_mark : "";
    const path = f.old_path ? f.old_path + " -> " + f.path : f.path;
    return h_flex().id("review-f-" + f.path).h(r.row_px).px(8).gap(8).items_center()
      .bg(picked ? this.tok("surface_selected") : this.tok("surface"))
      .track_focus(this.fh("review-f-" + f.path))
      .focus((s) => s.border_2().border_color(this.tok("text")))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .on_click((e, cx2) => this.selectFile(f.path, cx2))
      .on_key_down((e, cx2) => {
        if (rowPress(e.keystroke)) {
          cx2.stop_propagation();
          this.selectFile(f.path, cx2);
        }
      })
      .child(this.mono(div().w(56).flex_none(), 11, r.layer_tokens[f.layer] || "text").child(word))
      .child(this.ui(div().flex_1().min_w(0).truncate().tooltip(path), 12, "text").child(path))
      .child(this.mono(div().w(64).flex_none(), 11, "text_muted").child("+" + f.adds + " -" + f.dels))
      .child(this.mono(div().w(64).flex_none().tooltip(mark), 11, acting ? "state_needs_you" : "text_muted").child(mark));
  }

  // renderReviewDiff: the diff of the picked file, in the full width of its part; a long line wraps and its row grows.
  renderReviewDiff(doc, sel, selFile) {
    const r = this.rules;
    const rw = r.review_words;
    const dd = this.diffSt.diff && this.diffSt.diff.path === sel ? this.diffSt.diff : null;
    const kids = [];
    let foot = "";
    if (!sel) {
      kids.push(this.ui(div().p(10), 12, "text_dim").child(rw.pick_file));
    } else if (!dd) {
      kids.push(this.ui(div().p(10), 12, "text_muted").child(readingText(rw.diff_reading, this.tok("text_muted"), !this.rules.reduced_motion)));
    } else if (dd.reason) {
      kids.push(this.ui(div().p(10).tooltip(dd.reason), 12, "warn").child(dd.reason));
    } else {
      const colour = { add: "state_done", del: "warn", hunk: "accent", ctx: "text" };
      diffRows(dd.text, selFile ? selFile.acting_lines : []).forEach((row, i) => {
        kids.push(h_flex().id("review-l" + i).w_full().min_h(r.review.diff_line_min)
          .child(this.ui(div().w(14).flex_none().tooltip(row.acting ? rw.acting_mark : ""), 11, "state_needs_you").child(row.acting ? r.marks.square : ""))
          .child(this.ui(div().flex_1().min_w(0).whitespace_normal(), 12, colour[row.kind] || "text").child(row.text)));
      });
      if (dd.truncated) foot = fill(rw.diff_more, { shown: dd.lines_shown, total: dd.lines_total });
    }
    const title = sel || "";
    return [h_flex().id("review-diff").h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"))
      .child(this.ui(div().flex_1().min_w(0).truncate().tooltip(title), 12, "text").child(title))
      .child(this.ui(div().flex_none().tooltip(foot), 11, "text_muted").child(foot))].concat(kids);
  }

  // renderReviewCard: the accept card, the first children of the detail. One headline stands out; under it one row
  // each for the checks, the review state, the pass receipt and the two reports. The Land strip is the foot strip.
  renderReviewCard(doc, cx) {
    const r = this.rules;
    const rw = r.review_words;
    const sinceRead = this.rv && this.rv.readAtMs ? Math.max(0, (Date.now() - this.rv.readAtMs) / 1000) : 0;
    const head1 = headlineOf(r, doc);
    const c = doc.layer_counts || {};
    const loud = c.policy > 0 || c.acting > 0 || doc.pr.checks === "fail" || !!doc.diff_note;
    const kv = (label, value, tip, colour) => h_flex().h(r.row_px).gap(8).items_center()
      .child(this.ui(div().w(86).flex_none(), 11, "text_muted").child(label))
      .child(this.ui(div().flex_1().min_w(0).truncate().tooltip(tip || value), 12, colour || "text").child(value));
    const rec = doc.receipt || {};
    const recText = rec.found ? fill(rw.receipt_found, { step: rec.step, age: fmtAge(r, (rec.age_s || 0) + sinceRead) }) : (rec.reason || "");
    const rows = [
      kv(rw.checks_label, rw.checks[doc.pr.checks] || doc.pr.checks, "", doc.pr.checks === "fail" ? "state_needs_you" : "text"),
      kv(rw.state_label, r.review.decisions[doc.pr.review] || doc.pr.review, ""),
      kv(rw.receipt_label, recText, recText + (rec.ts ? " | " + rec.ts : ""), rec.found ? "text" : "text_muted"),
    ];
    for (const ck of receiptRows(r, rec.checks)) {
      rows.push(this.ui(div().h(r.row_px).flex().items_center().truncate().tooltip(ck.text), 11, ck.ok ? "text_muted" : "state_needs_you").child(ck.text));
    }
    if (doc.diff_note) rows.push(this.ui(div().h(r.row_px).flex().items_center().truncate().tooltip(doc.diff_note), 11, "warn").child(doc.diff_note));
    const reports = doc.reports || {};
    const reportRow = (label, rep, id, btn) => {
      const open = reportOpen(r, rep, reports.slug || "");
      const text = rep ? fill(rw.report_found, { name: rep.name, age: fmtAge(r, (rep.age_s || 0) + sinceRead) }) : "";
      return h_flex().h(r.row_px).gap(8).items_center()
        .child(this.ui(div().w(86).flex_none(), 11, "text_muted").child(label))
        .child(this.ui(div().flex_1().min_w(0).truncate().tooltip(rep ? rep.path : ""), 11, "text_muted").child(text))
        .child(this.button(id, btn, () => this.openReport(open.file), open.on, true, open.tip));
    };
    rows.push(reportRow(rw.report_label, reports.sprint_report, "review-open-report", rw.open_report));
    rows.push(reportRow(rw.blind_label, reports.blind_check, "review-open-blind", rw.open_blind));
    return [this.ui(div().h(r.row_px * 2).flex().items_center().tooltip(head1), 15, loud ? "state_needs_you" : "text").child(head1)].concat(rows);
  }

  // renderReviewLand: the foot of the card. Empty it shows the Land button and its hint; with a strip it is the
  // D3 strip of the Git view, step for step.
  renderReviewLand(doc, cx) {
    const r = this.rules;
    const w = r.words;
    const repo = landStripRepo(doc, this.rv.repo);
    if (this.strip && this.strip.repoId === repo.id) return this.renderStrip(repo, cx);
    const land = landState(r, doc, this.rv.err);
    const box = v_flex().id("review-land").w_full().flex_none().on_mouse_down("left", (e, cx3) => cx3.stop_propagation());
    box.child(h_flex().h(r.row_px).gap(8).items_center()
      .child(this.button("review-land-btn", r.recipe_labels.land, () => this.landPress(cx), land.on, false, land.on ? "" : land.tip))
      .child(this.ui(div().flex_1().truncate().tooltip(w.review_land_hint), 11, "text_muted").child(w.review_land_hint)));
    const actRow = this.actRow(repo);
    if (actRow) box.child(actRow);
    if (this.landMsg) box.child(this.ui(div().h(r.row_px * 2).tooltip(this.landMsg), 12, "warn").child(this.landMsg));
    return [box];
  }

  renderColumns() {
    const r = this.rules;
    const cell = (text, width) => {
      const d = this.ui(div(), 12, "text_dim").child(text);
      return width ? d.w(width) : d.flex_1();
    };
    const c = r.columns;
    return h_flex().h(r.row_px).px(8).gap(8).items_center().bg(this.tok("surface_raised"))
      .child(cell(c[0])).child(cell(c[2], 72)).child(cell(c[4], 48));
  }

  // renderRow: one dense row. The six stage marks use the token of their state; the stop stage is also a
  // word, so colour is never the only signal. A single click selects the row; the buttons act on it.
  renderRow(repo) {
    const r = this.rules;
    const w = r.words;
    const ab = repo.ahead + "/" + repo.behind;
    return h_flex().id("git-row-" + repo.id).h(r.row_px).px(8).gap(8).items_center()
      .bg(this.selected === repo.id ? this.tok("surface_selected") : this.tok("surface"))
      .hover((s) => s.bg(this.tok("surface_hover")))
      .on_click((e, cx2) => this.selectRepo(repo.id, cx2))
      // The name gives way first; the stage marks and the ahead and behind count keep a fixed width. The rest is
      // in the detail, and the stop word is on the hover of the marks.
      .child(this.cond(div().flex_1().min_w(0).truncate(), 13, "text").tooltip(repo.path).child(repo.name))
      .child(h_flex().w(72).flex_none().gap(3).items_center().tooltip(this.stopWord(repo)).children((repo.lane || []).map((s) =>
        this.mono(div().flex_none().tooltip(s.stage + ": " + (r.state_words[s.state] || s.state) + (s.note ? ", " + s.note : "")), 11, r.state_tokens[s.state] || "stage_off").child(this.stateMark(s.state)))))
      .child(this.mono(div().w(48).flex_none().tooltip(fill(w.ahead_behind, { a: repo.ahead, b: repo.behind })), 12, "text_muted").child(ab));
  }

  // renderDetail: the children of the detail section: the selected repo, its six stages with notes, the five
  // buttons, the open branches and the worktrees.
  renderDetail(repo, st) {
    const r = this.rules;
    const w = r.words;
    const box = [];
    if (!repo) return [this.ui(div(), 12, "text_dim").child(w.no_repo_selected)];
    const line = (a, b, c) => h_flex().h(r.row_px).gap(8).items_center()
      .child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(a))
      .child(this.ui(div().flex_1().truncate().tooltip(b), 12, c || "text").child(b));
    box.push(line(w.path_label, repo.path, "text_muted").tooltip(w.folder_hover));
    // The branch and the next step left the list row (it is 232 px wide at the narrowest): they are named here.
    box.push(line(r.columns[1], repo.detached ? w.detached : repo.branch, "text_muted"));
    box.push(line(r.columns[3], this.stopWord(repo) + ": " + repo.next));
    for (const s of (repo.lane || [])) {
      box.push(h_flex().h(r.row_px).gap(8).items_center()
        .child(this.mono(div().w(r.stage_col_px).flex_none().truncate().tooltip(s.stage + ": " + (r.state_words[s.state] || s.state)), 12, r.state_tokens[s.state] || "stage_off").child(this.stateMark(s.state) + " " + s.stage))
        .child(this.mono(div().w(60).flex_none(), 12, "text").child(r.state_words[s.state] || s.state))
        .child(this.ui(div().flex_1().truncate().tooltip(s.note), 12, "text_muted").child(s.note)));
    }
    // The open branches and the worktrees (run B26, step 7), each line with its note on hover.
    const extra = detailExtra(r, repo);
    box.push(this.ui(div().h(r.row_px).flex().items_center(), 11, "text_muted").child(w.open_branches_label));
    const pair = (x) => h_flex().h(r.row_px).gap(8).items_center()
      .child(this.ui(div().flex_1().truncate().tooltip(x.text), 12, "text").child(x.text))
      .child(this.ui(div().flex_1().truncate().tooltip(x.note), 12, "text_muted").child(x.note));
    for (const b of extra.branches) box.push(pair(b));
    box.push(this.ui(div().h(r.row_px).flex().items_center(), 11, "text_muted").child(w.worktrees_label));
    for (const x of extra.worktrees) box.push(pair(x));
    return box;
  }

  // renderStrip: the children of the foot strip, eight rows of the list at most. Empty it says "Pick a button on a repo". It holds the
  // title, the snippet, for Save and Tag the form, and Confirm and Cancel. It never redraws what was typed
  // away: the text fields are retained state.
  // footButtons: the five recipe buttons of the foot strip (run B39), Save, Share, Land, Tag and Sync, all at the
  // one width of the token file (button_min_w), in the order of rules.json.
  footButtons(repo) {
    const r = this.rules;
    const fits = fitsTable(r, repo);
    const buttons = h_flex().id("git-foot-buttons").h(r.row_px).gap(6).items_center();
    for (const recipe of r.recipes) {
      const f = fits[recipe];
      buttons.child(this.button("git-b-" + recipe, r.recipe_labels[recipe], (e, cx2) => this.pick(repo, recipe, cx2), f.on, !(this.strip && this.strip.recipe === recipe && this.strip.repoId === repo.id), f.reason));
    }
    return buttons;
  }

  renderStrip(repo, cx) {
    const r = this.rules;
    const w = r.words;
    const s = this.strip;
    const box = v_flex().id("git-strip").w_full().flex_none().on_mouse_down("left", (e, cx3) => cx3.stop_propagation());
    if (repo && this.kind !== "review") box.child(this.footButtons(repo));
    if (!s || !repo || repo.id !== s.repoId) return [box.child(this.actRow(repo) || this.ui(div().h(r.row_px).flex().items_center(), 12, "text_dim").child(w.pick))];
    const files = s.recipe === "save" ? savePaths(r, repo.files, s.checked) : [];
    let title = fill(r.titles[s.recipe], { n: files.length, repo: repo.name, branch: repo.branch || w.detached, tag: s.tag || "" });
    box.child(this.ui(div().h(r.row_px).flex().items_center().truncate().tooltip(title), 13, "text").child(title));
    if (s.phase === "form") {
      box.child(this.renderForm(repo, s, cx));
    } else if (s.phase === "dry" || s.phase === "running") {
      box.child(this.ui(div().h(r.row_px).flex().items_center(), 12, "text_muted").child(w.running));
    } else if (s.phase === "refused") {
      box.child(this.ui(div().h(r.row_px * 2).tooltip(s.err), 12, "warn").child(s.err));
    } else if (s.phase === "ready") {
      const lines = s.snippet.split("\n").slice(0, s.recipe === "land" ? 2 : 3);
      if (s.recipe === "land") {
        const note = landNote(r, repo);
        box.child(this.ui(div().h(r.row_px).flex().items_center().truncate().tooltip(note), 12, "text_muted").child(note));
      }
      box.child(v_flex().h(r.row_px * (s.recipe === "land" ? 2 : 3)).overflow_hidden().tooltip(s.snippet).children(lines.map((l) => this.mono(div().truncate(), 11, "text").child(l))));
    } else if (s.phase === "done") {
      box.child(this.ui(div().h(r.row_px).flex().items_center().tooltip(s.result), 13, "text").child(s.result));
      if (s.expect) box.child(this.ui(div().h(r.row_px).flex().items_center().truncate().tooltip(s.expect), 11, "text_muted").child(w.expect_label + ": " + s.expect));
    }
    const buttons = h_flex().h(r.row_px).gap(6).items_center();
    if (s.phase === "form") {
      const reason = this.formReason(repo);
      buttons.child(this.button("git-snippet", "Show snippet", (e, cx2) => this.showSnippet(cx2), !reason, true, reason));
    } else if (s.phase === "ready") {
      buttons.child(this.button("git-confirm", s.recipe === "land" && s.armed ? w.confirm_land : w.confirm, (e, cx2) => this.confirm(cx2, false), true, false));
    }
    if (s.phase !== "done") buttons.child(this.button("git-cancel", w.cancel, (e, cx2) => this.cancel(cx2), true, true));
    else buttons.child(this.button("git-close", w.cancel, (e, cx2) => this.cancel(cx2), true, true));
    return [box.child(buttons)];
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
      out.child(h_flex().h(r.row_px).gap(8).items_center().child(this.ui(div().w(70).flex_none(), 11, "text_muted").child(w.message_label)).child(div().flex_1().child(Input.new(this.msgState))));
    }
    if (s.recipe === "save") {
      const list = (repo.files || []).map((f) => h_flex().h(r.row_px).gap(8).items_center()
        .child(Checkbox.new("git-f-" + f).checked(s.checked[f] === true).on_change((checked, cx2) => {
          this.strip = stripEdit(this.strip, { checked: Object.assign({}, this.strip.checked, { [f]: checked }) });
          cx2.notify();
        }).child(this.mono(div().flex_none(), 12, "text").child(tickMark(r, s.checked[f] === true))))
        .child(this.ui(div().flex_1().truncate().tooltip(f), 12, "text").child(f)));
      const more = repo.files_total > (repo.files || []).length ? [this.ui(div().h(r.row_px).flex().items_center(), 11, "text_muted").child(fill(w.files_shown, { shown: (repo.files || []).length, total: repo.files_total }))] : [];
      out.child(v_flex().flex_1().overflow_y_scrollbar().children(list.concat(more)));
    }
    return out;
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
