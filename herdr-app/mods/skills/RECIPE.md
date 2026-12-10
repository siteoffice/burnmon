# Recipe: skills

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-06-herdr-panel-skills.md, with part A of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-08-herdr-panels-in-the-cockpit.md (compact view, full view, no Views list, no switch on a row) and step 6 of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-09-git-reading-on-demand.md (the mod reads only while its view shows). The choices marked "chosen by lane A, for the gate" are listed at the end of this file.

### 1. What you see

The compact view is the first press on the rail entry Skills, in the panel column of the cockpit. It has
three children of whole grid rows (rows of 22 px, a gap of 8 px): a label row, one card, one foot line.
- **Label row**: the word SKILLS and the source in plain words: "from znd skills, usage from BurnMon's store, read 12 s ago" (rule 20). When the store is missing the row says "no usage data: open BurnMon Dev once so it writes the store".
- **Card** (fixed size): the count line (skills, listing cost in tokens per session, in use, idle, unused), then at most five skills of two rows each. Row one is the name and the verdict as a mark and a word. Row two is the cost and the calls in the window.
- **Foot line**: "Press again: every skill, its cost and use".

The full view is the child `skills` of the centre stack, opened by the second press on the rail entry. It has
three parts. Each keeps its size when its content changes (rule 6). The page never scrolls (rule 1).
- **Count line** (one row): the same count, and the source with the age of the last read.
- **Skill rows**: one dense row per skill (rule 7). Columns: the verdict as mark and word, the name, the source (user, synced or plugin), tokens per session, calls in the window, sessions in the window. Rows sort "unused" by tokens, largest first, then "idle", then "in use", then "no data". The one thing to see is the heaviest unused skill (rule 8). The list scrolls inside itself, vertical only, when skills outnumber rows.
- **Detail** (right, fixed width): for the selected skill, the name, the verdict, the source, the full path, the start of the description, the cost in bytes and tokens, calls and sessions in the window, calls in all time, the line "verdict: a rule of this panel, you decide", and the button Open skill.

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8: the one thing to see is the heaviest unused skill.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 13: a single click opens; in a list whose rows feed action buttons, a single click selects.
- 14: Back at the top left of the centre zone; the mouse back button acts window-wide.
- 15: the four verdict words come from the one word file.
- 17: ages as "45 s", "12 min", "5 h", "19 d", exact time on hover.
- 19: five button looks.
- 20: the panel names its source and what is missing.

Colours come from `tokens\znd.json` only: "in use" takes the working colour, "idle" the idle colour,
"unused" the needs you colour (the look-here colour; the word "needs you" is not used, because it means a
person waits), "no data" the idle colour with a ring mark. A calm word has a round mark, a word that asks for
a look has a square mark and "no data" a ring, so colour is never alone (A6).

Empty state: "No skills found. Add one under .claude\skills, or check the plugin list."
Error state: the znd words of the Next move spec, for example "znd not found; install it from the catalog",
plus the first error line. While the first read runs the panel says "reading" and names its source.

### 2. How it behaves

- **Single click** on a row selects it, because the row feeds the button Open skill (rule 13). Tab moves
  over the rows, Enter selects, and the button takes the keyboard.
- **Open skill** opens the `SKILL.md` of the selected skill in the viewer of Herdr through `pane.split`.
  It is off, with the hover "private skill, no path shown", for a private row, and with "no file for this
  skill" when the file moved. It opens a file only and writes nothing.
- **Back** (a fixed button at the top left of the centre zone, and the mouse back button) returns to the
  view before.
- **Redraw**: `znd skills --json` runs when a view opens. It runs again 60 s after the last run ended, while
  a view shows. A 5 s timer only decides whether a run is due. One run serves both views. A hidden window
  skips the tick, and so does a tick while no view of this mod shows.
- **Buttons that act (run B27, Wilco, 2026-12-10).** Disable and Enable switch the selected skill through
  `znd skills disable|enable <name>`. The dry run (`--dry-run`) shows the change to the Claude Code settings
  file as a snippet and writes nothing. Confirm runs the same call with `--yes`: `znd` writes a start and a
  result audit line (control `skills_disable` or `skills_enable`) and keeps the file before the change as
  `settings.json.prev`. Cancel changes nothing. A user skill is switched through its `skillOverrides` key
  (Enable removes the key, chosen by lane A, for the gate). A plugin skill is switched through its
  `enabledPlugins` entry, and the snippet names the other skills that switch takes with it. Analyse reads
  nothing new: it fills the detail with the cost, the calls and sessions over the window, the rule that gave
  the verdict and the file path. Rules keeps no switch.
- **Private skills**: a skill that matches a term of a wall rule shows as "private skill" with its cost and
  use, never its name or path. `znd` does not print terms or names of such a skill.
- **Fixed lines** (recipe format part 2). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd skills --json, znd skills disable, znd skills enable
acts: yes
```

### 3. Built from

Depends on: `znd` on the PATH of Herdr. `znd skills` reads your Claude skill folders and plugin files, and
BurnMon's store for the use. BurnMon Dev writes that store; without it every verdict reads "no data".

| File or call | Owner | Limit |
|---|---|---|
| stdout of `znd skills --json` | `znd` | at most 500 skills; stdout cap unknown |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |
| `herdr-app\mods\skills\rules.json` | this mod | 1 MiB |
| the `SKILL.md` of the selected skill | the person | 1 MiB, read once to see that the file is still there |

Files `znd skills` reads, never the mod: the `SKILL.md` files (the first 4 KiB of each) under
`%USERPROFILE%\.claude\skills` and under the plugin folder of each enabled plugin, the Claude Code user
settings and `installed_plugins.json` that list enabled plugins, `znd.json` (the key `skills_window_days`,
default 30), `rules.json` for the wall terms, and the BurnMon store, read only and never created.

Host calls:
- read a text file
- run a program and read its stdout and exit code (`exec`)
- open a file in the viewer (`pane.split`)
- a data timer
- the window state (`window()?.visible`)

| Herdr fact | Status on 2026-12-09 | Settled by |
|---|---|---|
| A mod runs a program and reads its exit code and stderr | MEASURED (A2a, A13) | Test mod run |
| A view in the centre stack with a rail entry works | MEASURED (RP look, 2026-12-02) | Run RP |
| `pane.split` opens the viewer on a file | MEASURED (A14) | Test mod run |

Row results of the first turn of run B7 (2026-12-09), each from a test over a fixture:
- S1 PASSED. `tool_calls` keeps a time per call, so the window counts calls from the last 30 days.
- S2 PASSED. A plugin skill called as `<plugin>:<name>` and as `<name>` adds up on one row.
- S3 NOT MEASURED. The repo has no token counter. The column keeps "about N tokens" and its hover says
  that it is bytes divided by 4, not checked against a tokenizer.

### 4. Watch out

- `znd` is missing or older than this mod: the panel says "znd not found; install it from the catalog".
- The BurnMon store is missing or locked: every row reads "no data" and the count line says why, so no skill is called unused by mistake.
- A skill folder that moved after an update: the button reads "no file for this skill".
- Two skills with the same name in two sources: both rows show, with their source. The calls show on the row that comes first (user, then synced, then plugin).
- A description with a very long line: the cost is counted from the first 4 KiB, and the detail says "capped at 4 KiB".
- A skill used through a link in another skill is not a Skill tool call and is not counted, so a helper skill can read "unused" while it works. The detail says so.
- The mod writes no file, so Herdr never reloads it by itself.

### 5. Done when

- `herdr-app check <mod folder>` passes. Measured by herdr-app check.
- The catalog check passes with `acts: yes` next to the two switch commands. Test.
- Every skill under `.claude\skills` shows a row, and no skill of `.trash` does. Test.
- A skill called in the last 30 days reads "in use", one never called reads "unused". Test.
- With BurnMon's store removed from view, no row reads "unused", all read "no data". Test.
- A wall skill shows "private skill", never its name or path. Test.
- With `znd` off the PATH, the view shows the znd words of the error state, not a blank. Waits on Wilco's eyes.
- Every child of the compact view has a top and a height of whole grid rows. Test.
- The count line shows the listing cost, and the top row is the unused skill with the most tokens, in the look-here colour. Waits on Wilco's eyes.
- Open skill opens the file of a skill in the viewer. Waits on Wilco's eyes.
- At widths of 60, 80 and 100 percent there is no horizontal bar, and cut text shows on hover. Waits on Wilco's eyes.

### Chosen by lane A, for the gate

- The column says "about N tokens", and its hover says that it is bytes divided by 4 (row S3 not measured).
- A skill's keys are `skill:<name>` and, for a plugin skill, `skill:<plugin>:<name>`; both add up on one row.
- The window reads the time of each call in the store, not the month buckets.
- Skills joins the rail as Rules did: an entry with `child`, `mod` and `centre`, a compact `panel-skills` and a full `skills` view in the centre stack after `rules`.
- A skill file made inside the window with no call reads "idle", not "unused".
- The key `skills_window_days` is read from `znd.json` and has no row in the settings table yet.
- Open skill checks once per skill, when its row is shown or selected, that the file is still there.
