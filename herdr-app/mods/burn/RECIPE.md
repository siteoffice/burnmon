# Recipe: burn

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-11-24-herdr-panel-burn.md, word for word, with one change: the 10 s collector line of "Watch out" now holds the 40 s bound that Wilco chose for row A17 on 2026-12-01 (chosen by lane A, for the gate).

### 1. What you see

Two places. Each keeps its size when its content changes (rule 6).

**The burn line** (the bottom zone of the layout, 36 px). It shows, in this order: the label BURN; the figure
the two plan bars "5h" and "week" from the `meter` block of the document (the percent and "resets HH:MM",
"as of HH:MM" once a figure is older than 30 minutes; run B24, figures of `znd meter write`), or the words
"5 h and week: not measured" (or "week: not measured" for one missing part) with a hover that says how to switch the
meter on when there is no meter file;
the cost of the last 5 minutes with its label
"API price equivalent"; "<N> open" from BurnMon's agent count (`agent_counts`, the one count; "(1 estimated)" after it when a tool does not
report its process) and "<M> needs you" from Herdr's agents (the second part in red while M is above 0); the source (file or collector) and the age of the data; a gap; the skin name, a button that opens
the theme picker; and the button "World", which shows the Station floor over the whole body and, pressed again, goes back to the view before it.
The tokens per minute and the 30 minute strip moved to the compact Burn panel of the cockpit.
The cockpit demo (a split pane of the next-move mod with the prop `cockpit_demo`) draws the two bars of
`Main.png` (5h 49 percent, week 24 percent), the cost "EUR 8.21/h", "3 open, 1 needs you", the skin
"night" and the word "demo"; the two buttons are off with the hover "demo".

**The view Burn** (fills the centre stack, opened from the Views list). Three parts, each of fixed size:
- **Header line** (one row): the totals of all units (tokens, cost with label) and the source word.
- **Unit rows** (layout v2, run B41): one dense row per `burn_units[]` item (rule 7), the top spender first (cost
  high first, a tie by tokens). Cells: state mark and word, unit, cost, and under them "3 open, 11 ended, 2 subagents" with the tokens
  per minute after it; a narrow list column cuts the end of that text. The numbers are `open_count`, `ended_count` and
  `subagent_count` of the unit, written by BurnMon; the mod counts no session. Terminals and last activity are on the hover. The top unit is selected on open.
- **Detail** (right section, run B41): first the 5 h bar and the week bar over the full detail width, each with its
  value against its limit ("5h 49% of limit, resets 14:00"; no meter file: "5 h and week: not measured" with the hover
  that says how to switch the meter on). Under them the sessions of the selected unit, one row each: state word,
  a sparkline of its tokens over the last 5 h, tokens, cost; vendor, agent and model on the hover. The sparkline
  reads `burn_spark`, from the snapshot file or from `znd live --json` (read only, `sessions` is an id to 30 buckets of 600 s, oldest first,
  the four token classes summed, a session only when it has a turn in the last 5 h; schema_version stays 1). The
  snapshot file carries it as an optional field since run B43, so a fresh file draws the sparkline; a file written
  before that has no field and the sparkline says "not measured". `burn_spark` is keyed by the session id alone, not by vendor and id; two
  vendors with the same session id would share one series (ids are UUIDs, so this is not expected).
  The section ends with "{n} more below" when rows are hidden. With no unit it says "No sessions in the last
  5 h" when the 5 h series holds no session either, else "No sessions in the last 30 minutes".
  The session rows come from
  `burn_units[].sessions[]`, written beside the unit row, so they add up to it: tokens and cost of the
  last 30 minutes, the hover holds the lifetime total with "since start". A live session with no turn
  in 30 minutes shows with 0 tokens. An older BurnMon writes no such list: the detail then shows the flat
  `sessions[]` with lifetime figures.
  Order of the rows: the open sessions first, each with its subagents right under it (moved in, with the word
  "subagent"), then the ended ones, dimmed, with the word "ended". Inside open and ended (run B32): sessions that ask for a look (needs you), then live ones at work, then live
  idle ones, then the rest (ended, dormant); inside a group tokens high first. `burn_units[].sessions[].live`
  (additive) marks the live ones. With more rows than eight the last line reads "N more below", and
  "N more below (k open)" when k hidden rows are open. An older BurnMon writes no `live` mark and no
  `burn_units[].sessions[]`. The strip then reads the flat `sessions[]`: a row of the collector shape counts as
  live, a row of the file shape does not. Of the not live rows only a waiting one goes first; a working one
  sorts with the ended ones, by tokens.
- **Foot**: no button (run B43). The old off button "Open BurnMon Dev" did nothing, because no mod starts a program
  besides the collector; a closed BurnMon Dev is said by the burn line and the Burn empty sentence. The strip shows the
  one muted line "Click a unit to see its sessions".

The column "terminals" counts Herdr panes whose folder name equals the unit. A unit with no pane
shows 0. A unit with two or more panes shows the count and the mark "shared" (see Watch out).

Rules relied on:
- 1: 16:9, no page scroll.
- 6, 7: sections keep their size, dense rows.
- 8: the header totals are the one focus; the rest recedes.
- 10: titles use the full row.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 13: a single click opens.
- 14: Back in one place, as in the layout.
- 19: every button has the five looks (default, hover, pressed, focus ring, off).
- 20: the header names its source in plain words, and the empty state names what the panel needs.
- 15: state words come from the one word file.
- 16: burn numbers come from BurnMon, never from the mod.
- 17: ages as "45 s", "12 min", "5 h", "19 d", exact time on hover.

Sizes come from the standard. Colours come from `tokens\znd.json` only.
Rules 2 and 3 belong to the Herdr window, not to a mod.

Empty state: with a fresh snapshot and no sessions, the rows area says "No sessions in the last
5 minutes" and the burn line shows zero tokens per minute.
Error state: with no snapshot and no collector result, the burn line says "No burn data" and the view
shows the snapshot path, the collector command and the first line of the error.
Stale state: a snapshot older than three ticks is never shown as current. The mod starts the
collector. While it waits, the header line says "stale, <age>".

### 2. How it behaves

- **Single click** on a unit row selects it and fills the detail with its sessions.
  A second click on the same row empties it.
- **Back** returns to Terminals, as in the layout. **Esc** clears the selection.
  The mouse back button works anywhere in the window while this view shows: the view listens with
  `on_window_mouse_up("back")` (DOCUMENTED in `gpui-kit.d.ts` and the Herdr guide, not measured) next to the zone
  handler. If Wilco's look shows it does not reach a terminal, that is a Herdr limit and rule 14 holds for the zone only.
- **Header source word** (rule 20): "from BurnMon Dev's snapshot" while the file is fresh, "BurnMon Dev closed,
  collector every minute" when the collector gave the data. The header total and its label "(API price equivalent)"
  come from `burn_units_total` of BurnMon; with zero units the label still shows.
- **An error** shows plain words and the first line of the error. A timeout reads "znd did not answer in 40 s".
- **Data source, in this order.** First `%USERPROFILE%\.burnmon\snapshot.json` when its `written_at`
  is younger than three ticks. Else the collector: the mod runs `znd live --json` and reads stdout.
  The collector never runs while a fresh snapshot exists. It runs one at a time, and the
  next run starts 60 s after the last run ended (Q10, run RP).
- **Redraw.** The mod reads the file every 5 s while its view or the burn line shows. Herdr
  documents `window()?.visible` (DOCUMENTED). If row A16 confirms it, the read drops to once a
  minute while the window is hidden. The burn line is always visible while the window shows, so in
  practice the cadence stays at 5 s. A 5 s data timer is allowed: timers are for data only
  (DOCUMENTED), and row A5 is CONFIRMED.
- **Match rule.** For each Herdr terminal, take the last folder name of its `cwd` and compare it with
  `burn_units[].project`, ignoring case on Windows. One unit can match many terminals.
  A terminal matches one unit. A terminal with no unit shows no burn.
- **No button acts.** The mod calls no acting `znd` command, writes no file and records no audit line.
  Its one `znd` call is the read command `znd live --json`: one fixed program with one fixed argument list.
  The recipe says "acts: no", and the catalog check fails it if "runs:" ever names an acting command.
- **Collector disclosure.** The collector runs without a confirm, because it only reads. The gallery
  entry says "runs `znd live` only; the catalog check proves it" (call C4).
- **Fixed lines** (recipe format part 2, lane 6, E3). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd live --json
acts: no
```

### 3. Built from

Depends on: the Burn panel needs BurnMon Dev running (it writes `%USERPROFILE%\.burnmon\snapshot.json`),
or `znd` on the PATH of Herdr (the collector `znd live --json`, which reads the BurnMon store). With neither,
the panel says "No burn data" and names both.

| File or call | Owner | Limit |
|---|---|---|
| `%USERPROFILE%\.burnmon\snapshot.json` | BurnMon, BurnMon Dev | 1 MiB per read (DOCUMENTED); 91563 bytes measured |
| stdout of `znd live --json` | `znd` | stdout cap unknown; the A2a output (alias) parsed |
| `herdr-app\catalog.json` | the ZND program, on install | 1 MiB |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |
| Herdr `terminals()` list with folders | Herdr | list only |

Host calls:
- read a text file
- run a program and read its stdout (`exec`)
- the terminal list (`terminals()`)
- a data timer
- the window state (`window()?.visible`)

| Herdr fact | Status on 2026-11-30 | Settled by |
|---|---|---|
| A mod reads a file outside its folder | MEASURED (A1) | Test mod run, `C:\ZND\10_holding\04_assets\2026-11-24_herdr_test_mod_run_results.md` |
| A read is capped at 1 MiB | DOCUMENTED | `herdr.d.ts` |
| A mod runs a program and reads its stdout | MEASURED (A2a) | Test mod run |
| The alias `burnmon-cli live -json` prints a document the mod can parse (`znd live --json` calls the same code) | MEASURED (A2a); lacks the file's top-level fields | Test mod run, scope step 3 |
| The command line program writes a snapshot file | KILLED (A2b, MEASURED on the alias) | Test mod run, pass 2 |
| The terminal list gives the folder of every terminal, in a form the mod can cut to a last name | MEASURED (A3: `cwd`, also `pid`) | Test mod run |
| A mod redraws on a data timer of 5 s without a visible cost | MEASURED (A5, Wilco's marks) | Test mod run |
| A mod knows whether its view is hidden | DOCUMENTED (`window()?.visible`), not run | Row A16, first turn of the build |
| A program started by a mod shows no window on Windows and ends within 10 s | No window MEASURED; 27 s MEASURED for the collector, so snapshot first with a 40 s collector fallback (Wilco, 2026-12-01) | Row A17, answered |
| A mod can fill the bottom zone of a layout | PASSED, MEASURED by Wilco on 2026-12-01 (layout of our own, `layout.switch`) | Row A18, answered |

### 4. Watch out

- Cost basis: the cost of a unit is the API price equivalent of the events of its sessions (`cost`). The Sessions list of BurnMon Dev shows `cost_usd` from the business cost. The two can differ for the same sessions; that is the basis, not a fault. A model with no rate in the price book reads "no price", never 0.00.
- Window of a unit (run B28): `burn_units[].tokens`, `.cost` and `.session_count` count the last 30 minutes only,
  from the same chart buckets as the 30 minute rate (SOURCE: `internal\snapshot\burn_units.go`, BurnUnitsFromChart);
  a session that ran four hours counts its last 30 minutes, and the rows add up to the header. The unit rows
  and the header say "last 30 min". The hover keeps the label BurnMon wrote.
- The snapshot is missing and `znd` is not installed: the error state shows. No other numbers appear.
- The snapshot is over 1 MiB: the read fails and the error state names the limit. The collector then takes over.
- The collector shows a console window on Windows: row A17 fails, and the build stops (D2). The spec
  gate then decides between a snapshot-only panel and a collector wrapper that hides the window.
- Unattended `claude -p` runs may be missing from the units (known gap, fact 10 above). A unit can
  then show less than the real burn. The panel cannot tell.
- The collector takes longer than its 40 s bound: the mod keeps the last good result marked "stale" and tries again 60 s after that run ended.
- Two terminals in one folder, or two folders with the same last name: they share one unit row, and the
  row shows "shared". Burn per agent is not known there. Plan call 4.3 accepted this.
- A session whose folder is unknown has an empty `project`. BurnMon groups it under one unit named
  "unknown". The panel shows it as a row with 0 terminals.
- BurnMon Dev and the collector run at the same moment. The collector's Collect pass writes the
  BurnMon store, which BurnMon Dev also uses. Whether two writers clash is not tested here (call C3).
- The token file lacks a name: the row uses the default text colour of the theme and the report logs it.

### 5. Done when

On Windows and on the Mac, with Herdr showing the `groundwork` layout and the `burn` mod installed:
- With BurnMon Dev open: the burn line equals `burn` in the snapshot, and each unit row equals the
  sum of `sessions[].tokens` of that project in the same snapshot.
- With BurnMon and BurnMon Dev closed and `znd` installed: within 40 s the panel shows data
  with the source word "collector", and no window appears.
- With a pane in a folder that matches one unit: that unit row shows 1 terminal.
- With two panes in folders of the same last name: the row shows 2 terminals and "shared".
- Closing everything and removing `znd`: the error state shows, with no old numbers as current.
- For one day, a person compares the Burn view with the Now page of BurnMon Dev.
  Each unit is read once an hour. Tokens and cost agree at the same `written_at`. Every difference is written down.
- At 16:9 and full window, no zone moves when rows change, and no page scrollbar shows.
- `herdr-app check` passes on the mod folder (A12 is MEASURED: the command works).

**A file of an older BurnMon** has no `agent_counts`. The line and the unit rows then say "the agent count needs a newer
BurnMon"; tokens and cost show as before, and the detail keeps its old order.

**The burn line in five states (run B38).** Empty: "No sessions" (no open session). Loading: "reading BurnMon". Partial: the
words above for the part that is not measured. Error: "BurnMon Dev closed" and what to do. Full: all slots. When the
slots do not fit the window, the source text is cut first, then EUR per hour; the sessions and needs-you slot is
never cut, and the cut text moves to its hover. Widths are estimated from the text length. The line has no zoom
buttons.
