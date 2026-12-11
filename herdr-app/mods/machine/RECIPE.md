# Recipe: machine

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-06-herdr-panel-machine-and-lanes.md, with part A of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-08-herdr-panels-in-the-cockpit.md (compact view, full view, no Views list, no switch on a row) and step 6 of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-09-git-reading-on-demand.md (the mod reads only while its view shows). The choices marked "chosen by lane A, for the gate" are listed at the end of this file.

### 1. What you see

The compact view is the first press on the rail entry Machine, in the panel column of the cockpit. It has
three children of whole grid rows (rows of 22 px, a gap of 8 px): a label row, one card, one foot line.
- **Label row**: the word MACHINE and the source in plain words: "from znd machine, read 8 s ago, slow checks 4 min ago" (rule 20).
- **Card** (fixed size): the verdict as a mark and a word with the worst check in one sentence, the four worst checks (id, name, verdict), the lanes line with the lane count, and the three heaviest lanes (kind, label, cores).
- **Foot line**: "Press again: all checks, lanes and fixes".

The full view is the child `machine` of the centre stack, opened by the second press on the rail entry. It has
four parts. Each keeps its size when its content changes (rule 6). The page never scrolls (rule 1).
- **Verdict box** (top, the one focus, rule 8): the verdict word large, the worst check in one sentence, the button Show fix, and the source in plain words.
- **Checks** (left): one dense row per check (rule 7). Columns: the verdict as mark and word, the name, the value. The two lines of a check (watch and critical) show on hover and in the detail. Rows sort critical, watch, ok, not measured. On Windows the checks W1 to W10 show; on a Mac D1 to D6.
- **Lanes** (middle): one dense row per lane. Columns: the verdict, the kind, the label, the owner, the age, the cores, the memory. Rows sort by cores, largest first. The list scrolls inside itself, vertical only.
- **Detail** (right, fixed width): for the selected check or lane, every field, the source and the lines; for a lane the line "stop: your hand step, see the snippet" and the button Show stop.

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8: the verdict box is the one focus.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 13: a single click opens; in a list whose rows feed action buttons, a single click selects.
- 14: Back at the top left of the centre zone; the mouse back button acts window-wide.
- 15: the four verdict words and the three lane kinds come from the one word file.
- 17: ages as "45 s", "12 min", "5 h", "19 d", exact time on hover.
- 19: five button looks.
- 20: the panel names its source and what is missing.

Colours come from `tokens\znd.json` only: "ok" takes the done colour, "watch" the idle colour, "critical" the
needs you colour (a critical machine does need you), "not measured" the idle colour with a ring mark. A calm
word has a round mark, "critical" a square mark and "not measured" a ring, so colour is never alone (A6).

Empty state of the lanes: "No lanes run now." Error state: the znd words of the Next move spec, for example
"znd not found; install it from the catalog", plus the first error line. While the first read runs the panel
says "reading" and names its source.

### 2. How it behaves

- **Single click** on a row selects it, because the row feeds a button (rule 13). Tab moves over the rows,
  Enter selects, and the buttons take the keyboard.
- **Show fix** opens the fix snippet of the selected check in the viewer of Herdr through `pane.split`.
  **Show stop** opens a stop snippet for the selected lane, with its PID and start time, so the wrong process
  is never hit. Both are off, with a hover, when there is no snippet. A snippet is text for a hand step: the
  panel never runs it, and a snippet that changes something says how to undo it.
- **Back** (a fixed button at the top left of the centre zone, and the mouse back button) returns to the
  view before.
- **Redraw**: `znd machine --json` runs when a view opens, then 60 s after its last run ended, while a view
  shows. `znd machine --json --full` runs at open and 10 minutes after its last run. A 5 s timer only decides
  whether a run is due. One run serves both views. A hidden window skips the tick, and so does a tick while no
  view of this mod shows. The quick form costs up to 0.8 CPU seconds a run (row M1), so the spacing is 60 s.
- **No button acts.** The mod calls two read commands with fixed argument lists. They take no `--dry-run` and
  no `--yes`, change nothing and leave no audit line. No confirm text exists.
- **Private lanes**: a lane whose label matches a term of a wall rule shows as "private lane" with its load,
  never its label. `znd` prints the wall name and never a term or a command line.
- **Fixed lines** (recipe format part 2). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd machine --json, znd machine --json --full
acts: no
```

### 3. Built from

Depends on: `znd` on the PATH of Herdr and the viewer mod. `znd machine` reads the system counters of
BurnMon's sampler, the process list, `znd.json` and the wall rules; the full form also reads the System event
log, the power state and the per-app GPU choice of the current user. It writes nothing.

| File or call | Owner | Limit |
|---|---|---|
| stdout of `znd machine --json` and `--json --full` | `znd` | at most 200 lanes; stdout cap unknown |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |
| `herdr-app\mods\machine\rules.json` | this mod | 1 MiB |

Host calls:
- read a text file
- run a program and read its stdout and exit code (`exec`)
- open the viewer with a text (`pane.split`)
- a data timer
- the window state (`window()?.visible`)

| Herdr fact | Status on 2026-12-09 | Settled by |
|---|---|---|
| A mod runs a program and reads its exit code and stderr | MEASURED (A2a, A13) | Test mod run |
| A view in the centre stack with a rail entry works | MEASURED (RP look, 2026-12-02) | Run RP |
| `pane.split` opens the viewer | MEASURED (A14) | Test mod run |
| `pane.split` props carry a snippet text for the viewer | NOT MEASURED (inferred: the props carry a file name today) | Wilco's look |

Row results of the first turn of run B8 (2026-12-09), each from a test on this laptop:
- M1 FAILED on CPU: five quick runs took 1.4 to 1.9 s wall and 0.34 to 0.83 CPU s, the first one cold. The redraw is 60 s apart.
- M2 PASSED: commit charge and hard faults read without admin rights.
- M3 PASSED through native calls: `wmic` is not on this laptop, so power and the GPU names are read natively.
- M4 PASSED: the System log counts event 7031 without admin rights.
- M5 PASSED: the per-app GPU choice of the current user is readable.
- M6 PASSED: a night lane, a test run and a headless browser tell apart from fixture command lines.

### 4. Watch out

- `znd` is missing or older than this mod: the panel says "znd not found; install it from the catalog".
- A counter cannot be read: its check reads "not measured", never "ok". The event log needs read rights: W5 then says why.
- The scanner names come from `machine_scanners` in `znd.json`; with none set W4 reads "not measured" and says so.
- A lane ends between two runs: its row goes at the next run, and the stop snippet checks the PID and the start time.
- Two Herdr windows run `znd` at once: each pays its own run.
- The mod writes no file, so Herdr never reloads it by itself.

### 5. Done when

- `herdr-app check <mod folder>` passes. Measured by herdr-app check.
- The catalog check passes with `acts: no` next to both `znd machine` commands. Test.
- On Windows, checks W1 to W10 each show a verdict or "not measured", and D1 to D6 do not show. Test.
- A fixture over a threshold gives "watch" or "critical", and the verdict box names the worst. Test.
- With every counter unread, the verdict reads "not measured", never "ok". Test.
- A running `go test` shows as a test run with its owner. Test.
- A wall lane label shows "private lane", never the label. Test.
- Show fix and Show stop are off, with a hover, when there is no snippet. Test.
- With `znd` off the PATH, the view shows the znd words of the error state, not a blank. Waits on Wilco's eyes.
- A failed slow run is named in the source line, and the PATH sentence shows only when znd was not found. Test.
- Every child of the compact view has a top and a height of whole grid rows. Test.
- Show fix opens the snippet in the viewer with its label. Waits on Wilco's eyes.
- At widths of 60, 80 and 100 percent there is no horizontal bar, and cut text shows on hover. Waits on Wilco's eyes.
- On the Mac (run M2): D1 to D6 each show a verdict or "not measured", and W1 to W10 do not show. Waits on Wilco's eyes.

### Chosen by lane A, for the gate

- M1 counts the cold first run, so the quick redraw is 60 s apart, not 15 s.
- W9 and W10 read native calls, not `wmic` or `powercfg`; the `wmic` gap in BurnMon Dev is named in the sprint report.
- A process whose command line cannot be read is no lane, except a `headless_shell` found by its name.
- W5 counts per service from the event, and the verdict uses the largest count of one service; only the newest 5000 events are read for their service, and the detail says so.
- Machine joins the rail as Skills did: an entry with `child`, `mod` and `centre`, a compact `panel-machine` and a full `machine` view in the centre stack after `skills`.
- The checks of the other OS are not in the report at all, so the panel needs no hiding rule.
- The slow checks show as "not measured" with a pointer to the full form until the first full run is back; the panel takes W5, W9 and W10 from the full report.
- W4 has no scanner name in code: the list is `machine_scanners` in `znd.json`, empty until you set it.
- The snippets reach the viewer as text through the viewer prop `text`, because the mod writes no file; the viewer shows `title` as its note.
- The threshold column of the spec is a hover on the value and a line of the detail, because the checks column is narrow.
- The snippets exist for W5, W9 and W10, and a stop snippet for every lane.
- The list row of a check holds its value against its limit as text ("12.7/7"), not a bar, because the list column is 232 px at 1152 px and the state word cell takes 104 px; the bar sits in the detail. The row of a lane holds its cores; the age sits in the hover and the start time in the detail (run B40, finding F1 of B40.3).
- The foot has Show fix, Copy fix and Show stop; the spec of run B40 names Copy fix only. Show fix and Show stop stay because Show stop is the only way to read the stop snippet of a lane. For the gate.
