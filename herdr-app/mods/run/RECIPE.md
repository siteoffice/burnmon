# Recipe: run

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-06-herdr-panel-run.md, changed by the build addendum C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-10-herdr-b9-run-build.md (two levels, the shared full-view layout, Confirm as the spec approval, the runner state), with step 6 of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-09-git-reading-on-demand.md (the mod reads only while its view shows). The view is the child `run` of the centre stack of `groundwork` and the compact panel `panel-run`, opened by the rail entry Run. The choices marked "chosen by lane A, for the gate" are listed at the end of this file.

### 1. What you see

Two levels. The compact panel `panel-run` and the full view `run`. Each part keeps its size when its content changes (rule 6). The page never scrolls (rule 1).

Compact panel:
- **Label row**: "RUN" and the count line: the source in plain words (rule 20) and how long ago it was read, then "2 ready, 1 working, 0 needs you".
- **Card** of whole grid rows (rule 21): the top three rows, "needs you" first, then ready, then working; each row has the state word, the title and the age. While Foreman's runner is paused a fourth row says "Foreman's runner is paused: the sprint starts after you resume it".
- **Foot line**: "Press Run again for the list and the quick job". No text field here.

Full view, the shared layout of every full view (head row, body, foot strip):
- **Head row**: Back, the count line, Refresh.
- **Lists** (left, each scrolls inside itself): "READY TO START" above "FLOWS", dense rows. A row shows the state word with its colour, the title, the project and the age. The one thing to see is a "needs you" flow, sorted first (rule 8).
- **Detail** (right, fixed width): for the selected row the title, project, spec path, for a flow its stage and gate, the state word and the age. A "needs you" flow says it waits on your decision and, after a chain stopped at Confirm, names the stop. While the runner is paused the detail says "Foreman's runner is paused: the sprint starts after you resume it".
- **Foot strip**, six grid rows: the quick job bar (the project chips, the text field with the characters left, and the buttons Quick job, Start flow and Open spec) and, after a first press, the confirm strip (the question, Foreman's own steps and the spec path, Confirm and Cancel). With no press the strip shows the result of the last Confirm, or the hint.

State words come from the one word file (rule 15): a ready spec is "ready", a flow at an open gate "needs you", a running flow "working", an ended flow "done". Ended flows are not listed.

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8: the "needs you" flow is the one thing to see.
- 11: no horizontal scrollbar.
- 12: cut text shows on hover.
- 13: a single click selects a row or a project chip, because they feed the buttons.
- 14: Back at the top left of the centre zone; the mouse back button acts window-wide.
- 15: the words ready, working, needs you and done come from the one word file.
- 17: ages in hours under two days, else days; the exact time on hover.
- 19: five button looks; Save-like buttons are off until their input is valid.
- 20: the view names its source and what is missing.
- 21: whole grid rows.

Empty state: "No spec is ready and no flow runs. Write a spec, or start a quick job below." Error state: the znd words of the Next move spec, for example "znd not found; install it from the catalog", plus the first error line. With no `foreman_root`: "Foreman is not set up: set foreman_root in burnmon.json", and both acting buttons are off with that hover.

### 2. How it behaves

A single click on a row selects it. A single click on a project chip chooses the project. Enter does what a single click does. Tab moves over the rows, the chips, the field and the buttons. Esc clears the confirm strip and the selection. Back and the mouse back button return to the view that was shown before. Buttons, each with the five looks of rule 19:
- **Start flow**, on a selected ready spec. First press: `znd run start --spec <path> --dry-run`; the confirm strip shows Foreman's steps. Confirm: the same call with `--yes`. Audit line: control `run.start`, target the spec path, exit code.
- **Open spec**, on any selected row that has a spec file: `pane.split` with the `znd-viewer` mod, direction right, `props.file` set to the spec path. Off with the hover "no spec file for this row" when the row has none.
- **Quick job**, off until the field holds a valid line and a project is chosen. First press: `znd run quick --project <name> --text "<line>" --dry-run`; the confirm strip shows Foreman's steps and the spec path, and the hover holds the whole spec text. Confirm: the same call with `--yes`. Audit line: control `run.quick`, target the spec path, the text length and the exit code, never the text. After a confirmed act the field clears and the list reads again at once.
- **Confirm** is the person's approval of the spec: Foreman approves the spec gate with surface `herdr-run`, then authorises one launch. The strip says so. Foreman's runner starts the sprint on its next tick, and only after `sprint.paused` is removed; the mod never touches that file.
- **Refresh** reads at once. Off while a call is going.
- A refused call (exit 1) shows Foreman's first line. A stopped chain (exit 4) shows the stop; the flow it made stays in the list as "needs you".
- The confirm strip text is Foreman's own dry-run output, never a text this mod writes itself.

The project chips (choice L3 of the build): the space of the focused terminal first, then the projects of the listed rows, at most six.

Redraw: `znd run list --json` runs when the view opens, at once after Refresh or a Confirm, and again 30 s after the last read ended while a view shows. A timer of 5 s only decides whether a read is due. A hidden window and a hidden view skip the tick. A read that started earlier never overwrites the answer of a later one.

- **Fixed lines** (recipe format part 2). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd run list --json, znd run start, znd run quick
also reads: znd act status <number> --json. A confirmed Start flow or Quick job answers at once with a number and a worker does it, so closing the panel does not stop it. The notice says how it ended while the panel stays loaded; after that the list shows the flow.
acts: yes
```

The catalog check reads both. `znd run start` and `znd run quick` act, so the second line is "yes".

### 3. Built from

Depends on: `znd` on the PATH of Herdr, the viewer mod `znd-viewer` for Open spec, and Foreman's quick job module `flows\_lib\quick_job.py` under `foreman_root` in `burnmon.json` (the Foreman pull request).

Files the mod reads: `catalog.json` and `tokens\znd.json` in the Herdr app home (both from ZND, under 1 MiB), and its own `rules.json`. Files `znd run list` reads: `burnmon.json` for `foreman_root`, then Foreman's own spec folders and `flow.json` files, through `quick_job.py`. Files the mod writes: none. Files `znd run start` and `znd run quick` write, through Foreman: one spec file (quick only), one flow folder, and one audit line.

Host calls: `exec` for `znd`, `pane.split` for the viewer, `pane.close`, `spaces()` and `focused()` for the project of the focused terminal, `shared` for the view names only.

Herdr facts:
- `exec` with exit code and stderr: MEASURED (A2a, A13).
- A view in the centre stack and a compact panel: MEASURED (RP look of 2026-12-02).
- `pane.split` opens the viewer with `props.file`: MEASURED (A14).
- A one-line text field: `InputState.new({ placeholder })`, `value()`, `set_value()`, `on("change")` and `Input.new(state)`: DOCUMENTED (`gpui-kit.d.ts`, lines 21457 to 21504); the shipped Git mod draws two such fields: MEASURED by a code read. No probe shot: the wall terms are empty (chosen by lane A, for the gate).
- The field keeps its text over a redraw because the state is made once, in `init`: STILL-ASSUMED, settled by Wilco's look.
- The field inside a foot row of 22 px: STILL-ASSUMED, settled by Wilco's look.
- `focused()` gives the space of the focused terminal: STILL-ASSUMED, settled by Wilco's look; the mod falls back to the active space.

### 4. Watch out

- `foreman_root` is not set: the view shows "Foreman is not set up: set foreman_root in burnmon.json" and both acting buttons are off.
- Foreman has no `quick_job.py` yet (its pull request is not landed): `znd run` exits 5 with "Foreman has no quick_job.py yet: land the Foreman pull request first", and the view shows those words.
- Python is not found: exit 5 with "python not found; Foreman needs Python 3.8 or later".
- Foreman's runner is paused (`sprint.paused` exists): the flow is recorded and authorised, but no sprint starts until the file is removed by hand; the detail and the notice say so.
- A project has no committed allowlist, or Foreman's runner would refuse it: the call is refused with Foreman's words and nothing is written. The BurnMon allowlist is refused today, so a quick job for BurnMon is refused.
- A project already has an active sprint: refused, one sprint per repo.
- A spec that fails the lint after it was listed: Start flow is refused with the first lint line.
- Two presses of Confirm: Foreman refuses the second, because the flow exists.
- The chain stops after the flow is made (exit 4): the flow stays and reads "needs you"; the detail names the stop.
- `znd` is missing: the znd words show, not a blank.
- The quick job text is never written by the mod, never logged and never put in a shared value.
- The mod never writes into its own folder, so Herdr does not reload it.

### 5. Done when

- `herdr-app check <mod folder>` passes. Measured by herdr-app check.
- The catalog check passes with `acts: yes` next to `znd run start` and `znd run quick`. Test.
- The rail entry run has a child, a mod and a centre, and no `soon` entry. Test.
- The compact panel reads only while the panel column holds Run, the full view only while the centre stack holds it. Test.
- The compact card is whole grid rows. Test.
- The full view draws the head row, the body and a foot strip of six grid rows that holds the quick job bar. Test.
- A "needs you" flow sorts first, and the state words come from the word file. Test.
- Quick job is off until the text is valid (1 to 200 printable ASCII characters, no backtick) and a project is chosen. Test.
- Start flow is off with no ready spec selected. Test.
- The first press runs the call with `--dry-run`, the strip shows Foreman's output, and Confirm runs the same call with `--yes`. Test.
- `rules.json` lists only the three `znd run` commands and the two reads. Test.
- The mod runs only `znd`, writes no file, makes no network call and keeps the text and the titles out of every shared value. Test.
- The field clears and the list reads again after a confirmed quick job. Waits on Wilco's eyes.
- The field takes typing and keeps its text over a redraw. Waits on Wilco's eyes.
- With the runner paused the detail says so, and a stopped chain shows the row as "needs you". Waits on Wilco's eyes.
- Press Run twice: the compact view, then the full view; a third press goes back. Waits on Wilco's eyes.
- At widths of 60, 80 and 100 percent there is no horizontal bar, and cut text shows on hover. Waits on Wilco's eyes.

### Chosen by lane A, for the gate

- L1 The text field fact is settled by a code read, with no probe mod and no shot (turn B9.6).
- L2 With no `quick_job.py` under `foreman_root`, `znd run` exits 5 with words, so the view shows words and not a blank until the Foreman pull request is landed.
- L3 The project chips are the space of the focused terminal first, then the projects of the listed rows; no new Foreman call.
- L4 The rows of the foot strip are 22 px tall like the grid, so the quick job buttons are 22 px high here; the field is clipped to one grid row.
- L5 A flow is "needs you" when its status or its gate status is `awaiting-owner` or `blocked`; every other listed flow is "working". Foreman lists no ended flow.
- L6 The layout block `run` sits after `hub-pass` and the catalog entry after `hub-pass`, so the Views list reads in the same order.
- L7 The catalog entry has no `recommends` for Foreman, because the catalog check refuses an id that is not in the catalog and Foreman has no catalog entry. The dependency is named in part 3 of this file.
