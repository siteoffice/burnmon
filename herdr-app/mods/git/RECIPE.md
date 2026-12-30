# Recipe: git

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-11-24-herdr-panel-git.md, word for word, with the changes listed under "Changes in the build" at the end of this file (each chosen by lane A, for the gate).

### 1. What you see

The full view is the child `git` of the centre stack of the cockpit, opened by the second press on the
rail entry Git (the compact panel is the first press). It has four parts. Each keeps
its size when its content changes (rule 6).
- **Count line** (one row): repos scanned, repos open, repos published, read from `znd git list --json`. It
  adds "stale, <age>" when the reading is stale.
- **Repo rows**: one dense row per repo (rule 7). Columns: name, branch, the stage line, next, ahead
  and behind. The stage line is six short marks in a fixed order: Changes, Saved, Shared, Review,
  Merged, Released. Each mark takes its colour from the token of its state. The row also shows the
  state as a word, so colour is never the only signal (rule 15). Rows sort open repos first, as the
  Control Centre Git page does.
- **Detail** (right half, fixed size): for the selected repo, the six stages with their notes, the
  open branches, and the five buttons. A button is off, with its reason on hover, when its recipe
  does not fit the stage.
- **Confirm strip** (bottom, six rows): the snippet of the pending recipe, a Confirm button and a
  Cancel button. For save it also holds a message field and a checklist of the changed files. Empty,
  it says "Pick a button on a repo".

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8: the selected repo is the one focus.
- 10: the `next` line uses the row width.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 13: a single click opens; in a list whose rows feed action buttons, a single click selects.
- 14: Back in one place.
- 15: state words from the one word file.
- 16 and 17: ages as "45 s", "12 min", "5 h", "19 d", exact time on hover.

Sizes come from the standard. Colours come from `tokens\znd.json` only. Rule 2 (width) and rule 3
(theme switch) belong to the Herdr window.

Empty state: with no repos, the rows area says "No repos found under your roots".
Error state: when `znd git list` gives no answer, the panel says "No answer from znd git list" and shows
the read error. With the setting Git reading off it says "Git reading is off. Turn it on in Settings,
Git reading." and no button runs. The mod reads only while its compact or full view shows.
Stale state: when `read_at` is older than 60 s, the count line adds "stale, <age>". Buttons stay
live, because the ZND program checks the repo itself.

### 2. How it behaves

- **Single click** on a row selects it (the rows feed the five buttons, rule 13). The repo folder is
  shown in full on hover; the viewer of Herdr opens files only, so the folder is not opened from here.
  **Back** (a fixed button at the top left of the centre stack, and the mouse back button) returns to
  the view before.
- **Esc** clears the confirm strip. **Enter** in the strip equals Confirm, but only when the message
  field is not focused.
- **Redraw**: on a change of the folder `%USERPROFILE%\.burnmon\` through `watchFolder`, if test row
  A11 confirms it. Else on a data timer of 5 s. Nothing else redraws. During a confirm the strip never
  redraws, so a half-typed message survives a tick.
- **Buttons.** Every button works the same way. The mod runs `znd git <recipe> --cwd <repo path>` with
  the flags below and `--dry-run`. It puts stdout, the snippet, in the strip. Confirm runs the same
  argv with `--yes` in place of `--dry-run`. Cancel runs nothing. The ZND program writes the audit lines.
- **Confirm what you saw.** The dry run ends with `# plan <hash>`. The strip does not show that line. Confirm
  adds `--seen <hash>`. `znd` refuses a plan that changed (exit 3). `land` and `tag` need `--seen`.

| Button | Fits when | Flags the panel adds | Strip title |
|---|---|---|---|
| Save | Changes is not done | `--files <checked files>` `--message <text>` | "Save <n> files on <repo>?" |
| Share | Saved or Shared is not done | none | "Share <branch> from <repo> to origin?" |
| Land | Review or Merged is not done, and a pull request exists | none | Land confirm step below (D3) |
| Tag | Released is not done | `--tag <text>` `--message <text>` | "Tag <tag> on <repo> and push it?" |
| Sync | Behind is above 0 | none | "Fast-forward <branch> from its upstream?" |

- **Save form.** The checklist starts with no file ticked. The Save button stays off until one file is
  ticked. The message must also pass the checks of the ZND program: at most 72 characters, no
  closing period. The mod does the same two checks, so the user sees the reason before the dry run.
  The mod never passes `.`, `-A` or an absolute path. It passes only paths from `files`.
- **Tag form.** The tag field needs a value. A tag that fails the check of the ZND program shows its stderr.
- **Land confirm step (D3, Wilco 2026-11-30: Land stays in release 1).** Land cannot be undone from
  the panel, so it has the strongest confirm. It runs in this order:
  1. The first press runs `znd git land --cwd <repo path> --dry-run`. Nothing else runs.
  2. The strip shows the pull request: its number and title, the branch, and the repo. The mod reads
     them from the dry run output. The build read `snip.py`: the dry run prints no pull request text, so
     the strip names the repo and the branch in its title, and a line of its own shows the Review stage
     note and the open pull request count of the snapshot (`landNote` in `main.js`).
  3. The strip shows the exact command lines from the dry run. These are the `# runs N of M:` lines
     with the resolved python path. The mod does not rebuild them.
  4. The strip title reads "Merge the pull request of <branch> on <repo>? This cannot be undone here."
  5. The first Confirm press does not run anything. It turns the button into "Press again to merge"
     and starts no timer.
  6. The second press on that button runs the same argv with `--yes`. Esc, Cancel, a click elsewhere
     or a new repo selection resets the strip to step 1.
  7. Enter never confirms a Land. Only a click on the button does.
  8. Without `groundwork_engine` in `burnmon.json`, the dry run exits 5 and the strip shows the reason
     (MEASURED). No Confirm button shows.
- **Result line.** After Confirm the strip shows one line from the exit code:

| Exit | Text |
|---|---|
| 0 | "Done, check the stage line" |
| 1 | "A step failed" and the first stderr line |
| 2 | "znd refused the call (usage)" and the first stderr line |
| 3 | "The plan changed, nothing ran" and the first stderr line |
| 5 | "Refused: " and the first stderr line |
| other | "znd stopped with exit <code>" and the first stderr line |

  Code 4 belongs to `answer` and never comes from `git`. The README of the ZND program fixes
  the list (fact 7), so call C5 is settled. After a result the panel forces one redraw.
- **Audit**: `znd` writes a start line and a result line with control `git_<recipe>`. A press that
  ends at Cancel writes none. The mod writes nothing.
- **Mac.** The same argv. The ZND program picks the Mac block of the snippet by itself.
- **Fixed lines** (recipe format part 2, lane 6, E3). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd git save, znd git share, znd git land, znd git tag, znd git sync, znd review show --json, znd review diff --json
also reads: znd act status <number> --json, the state of a land. `znd git land --yes` answers at once with a number and a worker does the land, so closing the panel does not stop it. The foot strip and the Review card show "Land: waiting for checks", "Land: merging", "Land: done" or "Land failed: <reason>". Where no worker can live on, the land runs inside the call and the panel waits 10 minutes.
acts: yes
```

  The catalog check reads both. "acts: yes" passes with acting commands. The gallery text of this panel
  does not say it is read only, because it is not.

### 3. Built from

| File | Owner | Read limit |
|---|---|---|
| `%USERPROFILE%\.burnmon\git_read.json` | `znd git list` (its cache, read through znd) | 30 s old at most |
| `herdr-app\catalog.json` | the ZND program, on install | 1 MiB |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |

Host calls:
- read a text file;
- list a folder;
- watch a folder;
- run a program, and read its stdout, stderr and exit code;
- open a file in the viewer;
- show a text field and a checklist, and read their values;
- a data timer.

| Herdr fact | Status on 2026-11-30 | Settled by |
|---|---|---|
| A mod reads a file outside its folder | MEASURED | Test mod row A1 |
| A read is capped at 1 MiB | DOCUMENTED | `herdr.d.ts` |
| A mod redraws on a folder change, no timer | MEASURED, passed by Wilco by hand on 2026-12-01 | Row A11 (the 5 s timer stays as fallback) |
| A mod runs a program and reads its stdout | MEASURED | Test mod row A2a |
| A mod also reads the exit code and stderr of that program | MEASURED, passed by Wilco by hand on 2026-12-01 | Row A13 |
| The centre zone switches to a mod view, with a Back event from the mouse | settled by Wilco's answers and his look after run RP; opening a folder in the viewer is not built (the viewer reads files only) | Row A14 |
| A mod shows a text field and a checklist and reads what the user typed or ticked | STILL-ASSUMED (`Checkbox` is DOCUMENTED) | Row A19, first turn of this build (call C8) |
| A mod can pause its own redraw while a form has focus | STILL-ASSUMED | Row A19, first turn of this build |
| `herdr-app check` passes on a mod folder | MEASURED | Test mod row A12 |

### 4. Watch out

- `znd git list` gives no answer, or Git reading is off: the error state shows, and no button runs.
- `znd` is not installed: the strip shows "znd not found; install it from the catalog".
- A repo path that no longer exists: the row shows "folder missing", its buttons are off.
- A detached HEAD: the stage line stops at Changes with "detached"; Share and Land are off.
- Merge conflicts: Changes shows bad; Save is off, and the strip says to resolve them in a terminal.
- Land without `groundwork_engine` in `burnmon.json`: the ZND program refuses with exit 5 and the
  strip shows its reason (MEASURED). No Confirm button shows.
- No GitHub remote: Review shows off; Land is off.
- A repo changes between dry run and Confirm: the ZND program runs the same argv on the new state. The
  expect line of the snippet tells the user what to check. The mod shows that line after the result.
- Two presses on one repo: the second dry run replaces the first; only one Confirm runs.
- A file in `files` with a space or a non-ASCII name: the mod passes it as one argv item. The ZND
  program checks it. A refusal shows in the strip.
- A repo with more than 30 changed files: the checklist shows the first 30 and says "30 of <n> shown;
  save the rest in a second pass".
- The token file lacks a name: the mark uses the default text colour of the theme and the report logs it.

### 5. Done when

On Windows and on the Mac, with BurnMon Dev open and Herdr showing the `groundwork` layout, using a
disposable test repo with a local bare repo as its origin (never a real repo):
- The stage line of the test repo equals the one on the Control Centre Git page.
- Change a file: Changes shows active. Save with one ticked file and a valid message: the strip shows
  the snippet first, Confirm runs it, and one new commit exists. Changes turns done.
- Share: the branch appears on the bare origin, and Shared turns done.
- Sync after a commit on the origin: the branch moves forward, and behind returns to 0.
- Tag: the tag is on the origin (`git ls-remote` prints one line ending in the tag).
- Land on a test pull request: the work branch is merged and removed. This step needs the engine path
  and a GitHub test repo. It runs once by hand, and the report says so.
- Save then Cancel: no new audit line and no new commit.
- Each Confirm leaves exactly two audit lines with control `git_<recipe>`.
- A message of 73 characters keeps Save off, with the reason on hover.
- At 16:9 and full window, no zone moves when the rows change, and no page scrollbar shows.
- `herdr-app check` passes on the mod folder (A12 MEASURED).
- Land shows the pull request, the exact command lines, and a second press before it merges.

### Depends on

The Git panel needs `znd` on the PATH of Herdr: `znd git list --json` reads the repos under the root set in
the Control Centre, by the setting Git reading, and the five buttons run through it. BurnMon does not need
to run. Land needs `groundwork_engine` in `burnmon.json`. Without a `znd` answer the panel says
"No answer from znd git list".

### Changes in the build

Each is chosen by lane A, for the gate.

1. Rule 13 (Wilco, 2026-12-02): rows that feed buttons select on one click, so there is no double click.
2. The folder is not opened from a row: the viewer of Herdr (`znd-viewer`) reads files only.
3. The Save and Tag forms have a Show snippet button. It runs the dry run once the form is valid, and
   a change of the form drops the snippet, so Confirm always matches what the strip shows.
4. The snapshot item also carries `files_total`, `prs`, `github` and `detached`, so the strip can say
   "30 of <n> shown" and the buttons can read the pull request fact.
5. Land is off when pull requests are not read (the Control Centre switch `git_prs` is off): the
   panel cannot know a pull request exists then, and says so on hover.
6. The compact panel shows at most three open repos, the first with the five buttons. A button there
   opens the full view with that recipe pending; the Confirm lives in the full view only.

## The Review view (run B11)

The same mod draws a second view, `props: { "view": "review" }`, in the centre stack of `groundwork`. It shows
one pull request as layers by risk (policy, build, acting, code, tests, docs), the diff of the picked file and
an accept card, and Land sits at the foot of the card. The first press on Land in the Git panel or in the Git
view opens Review on the pull request of that repo's branch and runs nothing. In Review, Land reads the pull
request again, turns itself off when it changed, and then runs the same two-press confirm step as above.

- The view reads only while it shows, and only on three events: it opens on a new pull request, Refresh is
  pressed, or Land is pressed. There is no timer.
- It runs only `znd review show --json` and `znd review diff --json`, both read commands. `znd` runs `gh`; the
  mod makes no network call. The head line names its source in plain words: "from GitHub through gh".
- Report files come from the folders in the key `review_report_dirs` of `znd.json` (a list, empty by default).
  Open report and Open blind check start the viewer with `pane.split`. With no file the button is off.
- A secret-looking file shows its name and layer, never its text. A binary file reads "binary".
