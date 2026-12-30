# Recipe: next-move

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-11-24-herdr-panel-next-move.md, word for word.

### 1. What you see

The layout is the cockpit of the design `Main.png` (run DA, 2026-12-07). Each zone keeps its size when its content changes (rule 6).
- **Banner** (top, 64 px). The label "NEXT MOVE", the sentence "<project> asks: <title>" in 20 px, the kind and the age,
  and the button at the right end. A 2 px line under it is red while something waits. It is the one focus of the screen (rule 8).
- **Units rail** (left, 190 px; 48 px folded, see Fold). One entry per Herdr space: its name and one state line ("working, 1 needs you", "idle",
  "no agents") in the colour of its strongest state. The active space is a card. A click selects the space; "+" adds one.
  Two units with one name each get a second mark after it, in the muted colour: the last folder of the unit when that
  tells them apart, else its number in the list ("#2").
  A unit whose sessions wrote a meter file also shows "context 42%" after its name (run B24): the highest fill of its
  sessions, in the warn colour from 80 percent, with the hover "of the auto-compact window", one line per session and the
  note that a `claude -p` run writes no meter file. The figure comes from the `meter` block that the Burn mod keeps in its
  shared slot, so this mod runs no `znd` command for it and its `runs:` line below does not change.
- **Agents list** (under the units rail, 224 px, fixed). The label "AGENTS IN <space>" (cut with a hover), then one row per terminal of the selected
  unit: the agent name (the words of the Burn panel, "Claude Code"), its state word in that state's colour, and its age.
  A terminal with no agent reads "<name>, no agent"; a unit with none reads "no agents". At most five rows, then "+N more".
  A click shows that terminal with the keyboard in it. The settings key `agents_list` (page Settings, group Cockpit) chooses
  this list (`own`, the default) or Herdr's own agents block (`herdr`). A change selects the child of the stack
  `unit-agents` at once; the value is read at the start of Herdr, through `znd settings show --json`.
- **Head line** (28 px, over the terminals). "<program>, <space name>" of the focused terminal, and on the right the state
  word of its agent in that state's colour ("no agent" for a terminal with none).
- **Centre stack.** Terminals by default, then the settings page, the Burn view and the theme picker.
- **Panel rail** (72 px; 48 px icons only). Each entry has an icon (own SVG files in `icons\`) and its name. The eleven work entries, Waits to Pass, scroll inside the rail with the thin bar; World, Theme and Settings, and the toggle "icons only", sit in a fixed group at the bottom that never scrolls away. The toggle runs `layout.resize` on `rail` (72 or 48) and `side` (472 or 448), so the dock keeps 400 px; the choice is the shared value `znd.rail.icons`. A rail entry may carry `centre`, the id of its full view in the stack `centre`: a second press on the entry opens it (Burn is the first user). The rail scrolls vertically when the window is low.
  The chosen entry is a card in the accent colour. The Settings button opens the settings page in the centre stack;
  Back returns to Terminals. World shows the Station floor, Theme the theme picker.
- **Waits panel** (400 px column). "WAITS ON YOU" with the count, one card per wait (kind and project, the question,
  "waits <age>" and the detail, the buttons as built), at most four cards, then "+N more". The confirm strip stays at the bottom.
  The panels that are not built show "Not built yet. It comes with run B<n>."
- **Burn line** (bottom, 36 px). See the recipe of the burn mod: BURN, the 5h and week figure, the cost, "<N> open,
  <M> needs you", the skin name and "World view".

The cockpit demo. A split pane of this mod with the prop `cockpit_demo` set to true draws the cast of `Main.png` in the
banner, the units rail, the agents list, the Waits panel and the burn line, each with the word "demo": a banner "burnmon asks:
land pull request 69", five units, three agent rows, three waits, the 5h and week bars. The cards and buttons of the demo are off with the hover "demo".
The terminals and the head line stay real. The demo writes no file and runs no command. It is a shared value with a start
time, so it ends after 30 minutes and after a restart. The prop set to false ends it.

The view Waits on you fills the centre stack. It has three parts, each of fixed size:
- **Count line** (one row): blocked, your turn and done, read from `wait_counts` (rule 16).
  It ends with the source: "from BurnMon" or "from Foreman, BurnMon closed".
- **Rows**: one dense row per item of `wait_items[]` (rule 7).
  Columns: group mark, kind, title, project, age, action. Rows keep the ranked order.
  Parked tasks of a sprint item show in its detail, not as rows of their own.
- **Confirm strip** (bottom, four rows): the dry run text, a Confirm button and a Cancel button.
  Empty, it says "Pick Approve or Send back on a spec gate row".

Rules relied on:
- 1: 16:9, no page scroll.
- 6: sections keep their size.
- 7: dense rows.
- 8: one focus per screen.
- 10: titles use the full row.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 13: a single click opens; in Waits, whose rows feed action buttons, a click selects and the Open button opens.
- 14: Back in one fixed place.
- 19: every button has the five looks (default, hover, pressed, focus ring, off).
- 20: the count line names its source, and an error shows plain words plus the first error line.
- 15: state words from the one word file.
- 16 and 17: ages as "45 s", "12 min", "5 h", "19 d", exact time on hover.

Sizes come from the standard. Colours come from `tokens\znd.json` only.
Rule 2 (width) and rule 3 (theme switch) belong to the Herdr window, not to a mod.

Empty state: the banner says "Nothing waits on you". The rows area says the same.
Error state: no fresh snapshot, and `znd waits --json` fails.
The banner then says "No list: start BurnMon, or set foreman_root in burnmon.json".
The rows area shows the file path, the exit code and the first stderr line.
Stale state: the snapshot is stale and `waits` read no Foreman folder. The count line adds "stale, <age>".

### 2. How it behaves

- **Single click** on a Waits row selects it (rule 13 exception: the rows feed Approve and Send back).
- **Open**, a button on each row, opens its `spec_path` or `result_path` in Herdr's file viewer beside the terminal.
  A row with neither path has Open off, and its hover says "no file for this item".
- **Single click** in the Views list shows the view in the centre stack.
- **Back** returns to Terminals. It is a fixed button at the top left of the centre stack, and the mouse back button.
  While Waits shows, the mouse back button works anywhere in the window: the view listens with
  `on_window_mouse_up("back")` (DOCUMENTED in `gpui-kit.d.ts` and the Herdr guide, not measured) next to the zone
  handler. If Wilco's look shows it does not reach a terminal, that is a Herdr limit and rule 14 holds for the zone only.
- **Reading.** Until the first read has named its source, the count line says "reading".
- **An error** shows plain words and the first line of the error. A timeout reads "znd did not answer in 20 s".
- **Esc** clears the confirm strip. **Enter** in the strip equals Confirm.
- **Redraw**: on a change in the folder `%USERPROFILE%\.burnmon\`, through a folder watch, if row A11 passes.
  Else on a data timer of 3 s. Herdr's rule: timers are for data only (DOCUMENTED).
  Nothing else redraws. With `waits` as the source, the timer runs too: a Foreman change writes no snapshot.
  Then `znd waits` runs at most once per `waits_min_interval_ms` (15 s), counted from the end of the last run,
  so the list can be up to 15 s old (RS.2 measured 0.5 to 0.9 CPU s a run).
  A Confirm is the exception: it reads the list at once, outside that spacing, so the answered item leaves the list now.
- **Banner buttons**: on a spec gate, "Approve" (the main action) and "Send back". A press shows Waits on you, selects that row and puts the dry run of that verdict in the strip. The banner never records a verdict.
  On any other item, "Open", which opens the file like the Open button of a row, and is off when the item has no file.

Answer buttons show only on rows whose `id` has the form `gate:<flow id>:spec` (fact 3). Each such row gets two buttons:
- **Approve.** The mod runs `znd answer <id> approve --dry-run`. Stdout goes in the confirm strip.
  The strip title reads "Record approve on <title>? This is a spec gate verdict."
- **Send back.** The same with `send-back`. The title reads "Record send back on <title>?".
- **Confirm** runs the same command with `--yes` instead of `--dry-run`, and with `--seen <hash>`. The hash is the last line of the dry run, `# plan <hash>`, which the strip does not show. The strip then shows one result line from the exit code:
  - 0: "Recorded".
  - 1: "znd failed: " and the first stderr line.
  - 2: "znd refused the call (usage or znd.json)".
  - 3: "The gate changed; nothing recorded".
  - 4: "Verdict not valid; nothing recorded".
  - 5: "Refused: " and the first stderr line.
  - Any other code: "znd failed with exit <code>".
- A dry run that does not exit 0 shows the same result line, and Confirm stays off.
- **Audit**: `znd` writes a start line and a result line to `%LOCALAPPDATA%\burnmon\controls-audit.ndjson`. The mod writes nothing.
- The setting lives in `znd.json`. The mod never reads it (call C6). See "Where the list comes from".
- **Fixed lines** (recipe format part 2, lane 6, E3). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd waits --json, znd answer, znd settings show --json
acts: yes
```

### 3. Built from

Depends on: BurnMon (its snapshot `%USERPROFILE%\.burnmon\snapshot.json`, from BurnMon Dev) or Foreman through
`znd waits --json`, and `znd` on the PATH of Herdr. The count line says which one fed the list. The Views list
needs `herdr-app\catalog.json`. The banner, Waits and Views are the panels of this mod.

| File or program | Owner | Read limit |
|---|---|---|
| `%USERPROFILE%\.burnmon\snapshot.json` | BurnMon, BurnMon Dev | 1 MiB per read (DOCUMENTED) |
| `znd waits --json`, stdout | `znd` | 8 MiB output (DOCUMENTED) |
| `herdr-app\catalog.json` | the ZND program, on install | 1 MiB |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |
| `mod.json` of each catalog view under the app home mods folder | Herdr and `znd update-mods` | 1 MiB |

Host calls:
- read a text file;
- watch a folder;
- run a program and read its stdout, stderr and exit code;
- run a Herdr command (`layout.select`, and `pane.split` to open the build's own viewer mod with a file, row A14);
- a data timer.

| Herdr fact | Status on 2026-11-30 | Settled by |
|---|---|---|
| A mod reads a file outside its folder | MEASURED | Test mod row A1 |
| A read is capped at 1 MiB | DOCUMENTED | `herdr.d.ts`, `readTextFile` |
| A read of an absent file returns null | DOCUMENTED | `herdr.d.ts`, `readTextFile` |
| A mod redraws on a folder change, no timer | DOCUMENTED, not measured | Row A11, first turn |
| A mod runs a program and reads its stdout | MEASURED | Test mod row A2a |
| A mod also reads the exit code and stderr of that program | DOCUMENTED, not measured | Row A13, first turn |
| The centre switches between Terminals and a view | DOCUMENTED, not measured | Row A14, first turn |
| The mouse back button reaches the mod | DOCUMENTED | `gpui-kit.d.ts`, `MouseButton` |
| A mod opens a file in the build's own viewer mod | DOCUMENTED (`pane.split` with `props`, guide line 1188), not measured | Built and tested in B2 (Wilco, 2026-12-01) |
| A mod can add a state dot to Herdr's spaces list | STILL-ASSUMED | Row A15, first turn |
| A mod never writes into its own folder | MEASURED | Test mod fault F15 |
| `herdr-app check` runs `init()` for real, run calls included | DOCUMENTED | `herdr.d.ts`, `checking()` |

### 4. Watch out

- No fresh snapshot and no `foreman_root`: `waits` returns the stale list. The count line says "stale".
- The snapshot is over 1 MiB: the read fails. The mod falls back to `waits --json`.
- `znd` is not on PATH: the run call rejects. The banner says "znd not found; install it from the catalog".
- `znd` is not installed: the strip shows "znd not found; install it from the catalog".
- `refuse` and no fresh snapshot: `znd` returns 5. The strip shows its reason.
- The gate closes between dry run and Confirm: `znd` returns 3 and the strip says so.
- Two Approve presses on one row: the second dry run replaces the first. Only one Confirm runs.
- A wait item of an unknown kind: it shows as a row with no button.
- The token file lacks a name: the row uses the theme's default text colour, and the report logs it.
- `herdr-app check` runs `init()` for real. While `checking()` is true, the mod runs no program.
- The mod writes no file. A file saved in its own folder reloads it (MEASURED).

### 5. Done when

On Windows and on the Mac, with Herdr showing the `groundwork` layout:
- With BurnMon Dev open, the banner shows the item that `next_move` names in the snapshot.
- With BurnMon Dev open, the count line equals `wait_counts` in the snapshot.
- With BurnMon and BurnMon Dev closed and `foreman_root` set, the rows equal `znd waits --json`.
  The count line says "from Foreman, BurnMon closed".
- With only `next-move` installed, the Views list shows one entry. After removing its folder, none.
- On a disposable test flow at its spec gate: Approve, then Confirm.
  The strip says "Recorded". `controls-audit.ndjson` has a start and a result line for that gate.
- On the same row, Approve then Cancel: no new audit line.
- An accept gate row shows no answer button.
- At 16:9 and full window, no zone moves when the rows change, and no page scrollbar shows.
- `herdr-app check` passes on the mod folder.

### Fold and zoom (run B37)

- **Fold.** The logical width is the window width divided by the zoom. Under 1400 the units view runs `layout.resize` on `units-col` to 48 px, and draws initials plus the state mark per unit (the name and state word are the hover); from 1400 it is 190 px again. One resize per crossing, never per frame. The agents list is not drawn while folded.
- **Zoom.** Ctrl plus wheel over the units, the rail and the panel runs `app.zoom_in` or `app.zoom_out` and sends nothing at 150 or 80 percent. The host binds Ctrl with plus, minus and 0 (`app.zoom_reset`); this mod does not bind them again. Over a terminal the host decides.
- **Commands.** `herdr_commands` in rules.json lists every host command this mod runs: `layout.select`, `layout.resize`, `app.zoom_in`, `app.zoom_out`, `app.zoom_reset`, `pane.focus`, `pane.split`, `space.select`, `space.new`, `tab.select`.

## Chrome states (run B38)

The banner, the units column and the agents list each draw one of five states, with the sentences of the word file
(`chrome_words` in rules.json). Banner: empty "Nothing waits on you"; loading the last move with "reading Foreman";
partial the move with its buttons off and the reason on hover; error "Foreman not reached" and what to do. Units
and agents: empty "No units yet. Add one with +" and "No agents in this unit"; loading "reading"; partial "not
measured" (units) and "unknown" (an agent state outside the four); error "Herdr snapshot not read" and what to do.
Units run in the order needs you, working, done, idle, the oldest first inside a state; the folded strip keeps it.
Agents list the one that has needed you longest first. Every state word is drawn with a mark.
