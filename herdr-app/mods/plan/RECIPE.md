# Recipe: plan

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-06-herdr-panel-plan.md, with step 6 of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-09-git-reading-on-demand.md (the mod reads only while its view shows). The view is the child `plan` of the centre stack of `groundwork`, opened by the rail entry Plan. It has no compact panel. The choices marked "chosen by lane A, for the gate" are listed at the end of this file.

### 1. What you see

The view has four parts. Each keeps its size when its content changes (rule 6). The page never scrolls (rule 1).
- **Count line** (top, after Back, with the button Refresh at its right): the project, the horizon, the source in plain words (rule 20) and the next fixed date with its distance. Example: "kettle, 2 weeks, from siteoffice.plan.json, read 20 s ago. Next fixed: Fri 11 Dec, in 5 d". The distance follows rule 17 (under two days in hours, else days); a fixed date on today reads "today". Without a fixed date: "No fixed date ahead"; with no date in the horizon: "Nothing planned". The exact date and the exact read time show on hover. A second line names a bad `plan_weeks` value.
- **Space chips** (one row): one chip per open space. The shown chip has the selected look. A space with no plan file is muted with the hover "no siteoffice.plan.json in this folder"; a space with no folder is muted with "this space has no folder". When no space has a folder the row offers "Pick a folder". At start the first space with a plan file is shown.
- **Grid** (the one thing to see, rule 8): one row per week, seven day cells per row, Monday first (rule 9). A week row starts with its label ("W50") and the first line of its week note. A cell has its date label ("9 Dec") and the dates of that day as chips, by time, then title; a chip shows the time, then `short`, else `title`. A cell shows as many chips as its height allows and then "+N more", whose hover lists all of them in order. Today has an outline in the accent colour. A weekend day and a past day are dim. A fixed chip has the pin mark and the warning colour. All cells are of one size.
- **Detail** (right, fixed width, always shown): for a selected chip its title, date and time, note, plan ids, source and the word "fixed" or "planned"; for a selected day with no chip "Nothing planned on Wed 9 Dec"; for a selected week label the whole week note; with nothing selected the next fixed date, the counts in view and "No date selected".

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8 and 9: the grid is the one focus; two or four weeks, each as its seven days.
- 11: no horizontal scrollbar.
- 12: cut text shows on hover.
- 13: a single click selects a chip, a day or a week, because they feed the detail and its button.
- 14: Back at the top left of the centre zone; the mouse back button acts window-wide.
- 15: the words fixed and planned come from the one word file.
- 17: the distance in hours under two days, else days; exact time on hover.
- 19: five button looks.
- 20: the view names its source and what is missing.

Colours come from `tokens\znd.json` only: a fixed date takes `warn`, a planned date `text`, today the `accent` outline, a weekend day and a past day `text_dim`. A fixed date is never colour alone: it also has the pin mark and, in the detail, the word "fixed".

Empty state, no plan file: "No plan file in this project. Put siteoffice.plan.json in the project folder. The Control Centre reads the same file." No spaces: "No project is open. Open a terminal in a project folder." Error state, a refused plan file: the problem line, then "Fix the file; the Control Centre refuses it too." Error state, `znd`: "znd not found; install it from the catalog", "znd did not answer in 20 s" or "znd could not run", plus the first error line.

### 2. How it behaves

A single click on a chip, a day cell or a week label selects it. A single click on a space chip shows that project. Enter does what a single click does. Tab moves over the space chips, the week labels, the day cells with their chips, and the buttons. Esc clears the selection. Back and the mouse back button return to the view that was shown before. Buttons, each with the five looks of rule 19:
- **Open plan file**: `pane.split` with the `znd-viewer` mod, direction right, `props.file` set to the space folder joined with `siteoffice.plan.json`. Off with the hover "no plan file in this project" when the project has none or the plan file is refused.
- **Refresh**: runs `znd plan show` at once. Off while a run is going.

No button changes a file. There is no button to add or move a date in version 1.

Redraw: `znd plan show --json --company` runs when the view opens, then 60 s after the last run ended while the view shows, and at once on Refresh. A timer of 5 s only decides whether a run is due. A hidden window and a hidden view skip the tick. A run that started earlier never overwrites the answer of a later one (start-time compare). The selection survives a redraw when its date, day or week still exists.

- **Fixed lines** (recipe format part 2). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd plan show --json
acts: no
```

The command only reads. It takes no `--dry-run` and no `--yes`, changes nothing and leaves no audit line, so the view has no confirm text and no audit line to name.

### 3. Built from

Depends on: `znd` on the PATH of Herdr, the viewer mod `znd-viewer` for Open plan file, and a project folder with `siteoffice.plan.json`.

Files the mod reads: `catalog.json` and `tokens\znd.json` in the Herdr app home (both from ZND, under 1 MiB), and its own `rules.json`. Files `znd plan show` reads: `siteoffice.plan.json` in each root (at most 1 MiB) and `znd.json` for `plan_weeks`. Files the mod writes: none.

Host calls: `exec` for `znd`, `pane.split` for the viewer, `pane.close`, `spaces()` for the project names and folders, `pickFolder()` when no space has a folder, `shared` for the view names only.

Herdr facts:
- `exec` with exit code and stderr: MEASURED (A2a, A13).
- A view in the centre stack: MEASURED (RP look of 2026-12-02).
- `pane.split` opens the viewer with `props.file`: MEASURED (A14).
- The grid and the next fixed date: MEASURED by Go tests, one piece of code (internal\centre) builds both the Control Centre page and `znd plan show`.
- `spaces()` gives the `folder` of each space as a full path on Windows: DOCUMENTED (herdr.d.ts, a string; empty means home), STILL-ASSUMED on Windows, settled by Wilco's look (row P2 was not measured).
- A zone reports its size in logical pixels through `on_size_change`: DOCUMENTED (herdr.d.ts and gpui-kit.d.ts), MEASURED by a code read (the Station mod uses it).
- A grid of 7 by 4 equal cells with chips, a "+N more" line and hover text in one fixed zone: DOCUMENTED (clip and tooltip calls in gpui-kit.d.ts), STILL-ASSUMED in a real window, settled by Wilco's look (the drawing part of row P3 was not measured).

### 4. Watch out

- The plan file is absent: the empty state says where to put it.
- The file does not parse or breaks a rule of the plan format: the problem line shows and the grid stays empty.
- The file is over 1 MiB: the problem line says so. The file is a link: it is refused with its own line.
- Two spaces share one folder name: the chips show the space names, and `znd` returns the roots in the order given, so each chip keeps its own plan.
- A date on a Sunday and a Monday of two weeks each land in their own cell, because the grid starts on Monday. A date outside the horizon is not drawn and not counted.
- A date with no time sorts before a timed one on the same day.
- The local clock passes midnight: the marker moves on the next run, within 60 s.
- `plan_weeks` holds anything but 2 or 4: the grid shows 2 weeks and a second line names the bad value.
- The zone height is not known yet: a cell shows 6 chips at two weeks and 2 at four weeks until it is.
- `znd` is missing: the znd words show, not a blank.
- A space has no folder: it shows a muted chip and no run starts for it.
- The mod never writes into its own folder, so Herdr does not reload it, and it never puts a title into a shared value, a log or another mod.

### 5. Done when

- `herdr-app check <mod folder>` passes. Measured by herdr-app check.
- The catalog check passes with `acts: no` and `znd plan show` as the only command in `runs:`. Test.
- With a test plan file that holds one fixed date, two planned dates and a week note, `znd plan show` returns the same grid and next fixed date as the Control Centre code. Test.
- The view draws one row per week and seven cells per row, Monday first, with the week label and the first note line; today has the outline, weekend and past cells the dim token. Test.
- A fixed chip has the pin mark and the `warn` token, a planned chip the `text` token, and the detail names the word. Test.
- A cell with more dates than fit shows "+N more" and its hover lists all of them in order. Test.
- A click on a chip, a day cell or a week label selects it and fills the detail; Esc clears it. Test.
- Open plan file runs `pane.split` with the viewer, direction right and the plan file as `props.file`, and is off with its hover when there is no plan file or it is refused. Test.
- `znd plan show --json --root <folder> --weeks 3` exits 2 and writes nothing. Test.
- A project with no plan file shows the empty state. Test.
- With `plan_weeks` set to 4 in `znd.json`, the next run shows four week rows. Test.
- The selection survives a redraw only when its date still exists. Test.
- A newer answer is never overwritten by an older one. Test.
- The view reads only while it shows, and the redraw is 60 s after the last run ended. Test.
- The view writes no file and puts no title into a shared value. Test.
- A plan file that is a link or over 1 MiB gives a problem line and is not read. Test.
- With `znd` off the PATH the view shows the znd words, not a blank. Waits on Wilco's eyes.
- The grid draws in the real zone with the right chips per cell, no scroll bar, and "+N more" with its hover. Waits on Wilco's eyes.
- A click on the fixed chip fills the detail, and Open plan file shows the file in a pane at the right. Waits on Wilco's eyes.
- The folder of each space reaches the mod as a full path. Waits on Wilco's eyes.
- At widths of 60, 80 and 100 percent there is no horizontal bar, and cut text shows on hover. Waits on Wilco's eyes.

### Chosen by lane A, for the gate

- L1 A row that was not measured (the space folder as a full path, the drawing of the grid in a real zone) is not a failed row; each waits on Wilco's eyes (turn B12.1).
- L2 The import of `internal\centre` by `cmd\znd` is proved by the one B11.2 already made, with no scratch file (rule A-L2: a scratch file would need a delete).
- L3 The key `plan_weeks` sits in a new settings group "Plan". A value that is not 2 or 4 is refused by `znd settings set` with exit 4, as every other key refuses a bad value (the first-turn note said exit 2).
- L4 A space with no absolute folder is muted and left out of the roots given to `znd`; when no space has a folder the chip row offers "Pick a folder", and the picked folder stays in this instance only.
- L5 The layout block `plan` sits between `review` and `hub-pass` in the centre stack. The catalog entry sits before `hub-pass`, so the Views list reads in the same order.
- L6 The pin mark is the diamond U+25C6, written by its code point in `rules.json`, because a source file here is ASCII only and a pin emoji may not draw in the mod font.
- L7 The Control Centre does not read `plan_weeks` yet (Wilco, 2026-12-08: a small run of its own after B12).
- L8 The Back list of the viewer mod is not changed: it does not know the views review and hub-pass either, so a viewer opened from Plan returns to Terminals.
