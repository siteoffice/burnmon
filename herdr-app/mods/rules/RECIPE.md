# Recipe: rules

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-06-herdr-panel-rules.md, with part A of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-08-herdr-panels-in-the-cockpit.md (compact view, full view, no Views list), and the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-10-herdr-rules-switches.md (run B31: rule A5 is lifted for the user's own hook rules, Wilco, 2026-12-10, call 3). The choices marked "chosen by lane A, for the gate" are listed at the end of this file.

### 1. What you see

The compact view is the first press on the rail entry Rules, in the panel column of the cockpit. It has
three children of whole grid rows (rows of 22 px, a gap of 8 px): a label row, one card, one foot line.
- **Label row**: the word RULES and the source in plain words: "from znd rules, read 12 s ago" (rule 20).
- **Card** (fixed size): the count line (rules, guarded, by hand, hook missing), then at most five rules of
  two rows each. Row one is the sentence and the state as a mark and a word. Row two is the hook file that
  guards it, or "by hand", and the catches in 30 days ("no log" while no log is read).
- **Foot line**: "Press again: every rule, its source and catches".

The full view is the child `rules` of the centre stack, opened by the second press on the rail entry. It has
three parts. Each keeps its size when its content changes (rule 6). The page never scrolls (rule 1).
- **Count line** (one row): rules, guarded, by hand, hook missing, and, while a rule is off, how many are off, then the source with the age of the last read. The compact view shows the same count line.
- **Rule rows**: one dense row per rule (rule 7). Columns: the state as mark and word, the sentence, the kind,
  who guards it ("by hand" or the hook file name), catches in 30 days, the age of the last catch. Rows sort
  "hook missing" first, then "by hand", then "guarded". The one thing to see is a "hook missing" row (rule 8).
  A rule that is switched off reads "off" with a round mark and sorts last. The list scrolls inside itself, vertical only, when rules outnumber rows.
- **Detail** (right, fixed width): for the selected rule, the full sentence, the state, the source file and
  line, each enforcer with found or not found, the wall line, a note and where the catches were looked for.
- **Foot strip** (full width, the bottom of the view): Disable, Enable and Open source for the selected rule.
  Disable and Enable show only for a row that `znd rules --json` marks `switchable`: every guard of the rule
  is a hook in your own user settings file. A row guarded by a plugin or a project file, and the two
  Groundwork rules, show "Not switched here: switch by hand in <file>" with the file path and no button. A
  rule with no guard shows no button.

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8: the one thing to see is a "hook missing" row.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 13: a single click opens; in a list whose rows feed action buttons, a single click selects.
- 14: Back at the top left of the centre zone; the mouse back button acts window-wide.
- 15: the three state words come from the one word file.
- 17: ages as "45 s", "12 min", "5 h", "19 d", exact time on hover.
- 19: five button looks.
- 20: the panel names its source and what is missing.

Sizes come from the standard. Colours come from `tokens\znd.json` only: "guarded" takes the working
colour, "by hand" the idle colour, "hook missing" the needs you colour. A calm word has a round mark and a
word that asks for a look has a square mark, so colour is never alone (A6).

Empty state: "No rules. Add a rules.json next to znd.json, or update znd."
Error state: the znd words of the Next move spec, for example "znd not found; install it from the catalog",
plus the first error line. While the first read runs the panel says "reading" and names its source.

### 2. How it behaves

- **Single click** on a row selects it, because the row feeds the button Open source (rule 13). Tab moves
  over the rows, Enter selects, and the button takes the keyboard.
- **Disable and Enable** work like the buttons of the Skills panel. A press runs the dry run
  (`znd rules disable <id> --dry-run`) and shows the change as a snippet in the foot strip, with Confirm and
  Cancel. Confirm runs the same call with `--yes`; `znd` then writes the audit line, keeps the settings file
  as `settings.json.prev` and writes the change. Cancel, Escape and picking another row change nothing. A rule
  that is on can only be disabled, one that is off can only be enabled; the other button is off with its reason.
- **Open source** opens the source file of the selected rule in the viewer of Herdr through `pane.split`.
  It is off, with the hover "no source file for this rule", when the rule names none. It opens a file only
  and writes nothing.
- **Back** (a fixed button at the top left of the centre zone, and the mouse back button) returns to the
  view before.
- **Redraw**: `znd rules --json` runs when a view opens. It runs again 60 s after the last run ended, while
  a view shows. A 5 s timer only decides whether a run is due. One run serves both views. A hidden window
  skips the tick.
- **Two acting buttons only.** Everything else is a read: `znd rules --json` takes no `--dry-run` and no
  `--yes`. The mod never writes a file itself.
- **Wall rules**: a wall rule shows its name and the count of terms, never a term. `znd` does not print terms.
- **Fixed lines** (recipe format part 2). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd rules --json, znd rules disable, znd rules enable
acts: yes
```

### 3. Built from

Depends on: `znd` on the PATH of Herdr. `znd rules` reads your Claude Code user settings, the hooks file of
each enabled plugin and each project settings file a rule names. `znd rules disable|enable` changes the user
settings file only.

Claude Code has no key that turns one hook off (checked in the changelog on disk and in the user settings
file, run B31). So Disable takes the hook entries of the rule out of the settings file and keeps them in
`rules-disabled.json` in the BurnMon data folder, beside `znd.json`. Enable puts each entry back at its old
event and position, and refuses with words when a hook entry with the same match text already sits in the
settings file.

| File or call | Owner | Limit |
|---|---|---|
| stdout of `znd rules --json` | `znd` | at most 100 rules; stdout cap unknown |
| stdout and exit code of `znd rules disable|enable <id>` with `--dry-run` or `--yes` | `znd` | one rule per call, 20 s |
| `rules-disabled.json` (data folder) | `znd`, never the mod | the hook entries of the rules that are off |
| `herdr-app\catalog.json` | the ZND program, on install | 1 MiB |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |
| `herdr-app\mods\rules\rules.json` | this mod | 1 MiB |

Files `znd rules` reads, never the mod: `rules.json` (next to `znd.exe`, then in `%LOCALAPPDATA%\burnmon`),
`%USERPROFILE%\.claude\settings.json`, `%USERPROFILE%\.claude\plugins\installed_plugins.json`, the
`hooks\hooks.json` of each enabled plugin and each project settings file a rule names.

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

Row results of the first turn of run B6 (2026-12-09), each from files read:
- R1 FAILED. No groundwork-mods log holds a receipt of that turn. Catches read "no log" for every rule and the
  detail names where it looked and the date of the last line.
- R2 PARTLY. A block has the word `denied`. An ask has no word and no log. Not used in version 1.
- R3 PASSED. The `hooks.json` of an enabled plugin is found from its id through `installed_plugins.json`, then
  through the folder `cache\<marketplace>\<name>\<newest version>`.

### 4. Watch out

- `znd` is missing or older than this mod: the panel says "znd not found; install it from the catalog".
- A `rules.json` that is not valid JSON: the count line says "rules.json is not valid JSON" with its path, and the default rules still show.
- A plugin folder that moved after an update: its enforcer reads "not found", so the rule shows "hook missing" until `znd` runs again.
- Found means the hook file names the match, not that the hook ran. The detail says so.
- Version 1 reads Claude Code only. Two harnesses guarding one rule are not read, and the detail says so.
- The mod writes no file, so Herdr never reloads it by itself. `znd` writes the settings file, `settings.json.prev`, `rules-disabled.json` and the audit line, and only on Confirm.
- A rule that is off has no hook in your settings file until you press Enable. Do not delete `rules-disabled.json` while a rule is off: the file holds the only copy of its hook entries, apart from `settings.json.prev`.
- `rules-disabled.json` keeps, per rule that is off, only the removed hook groups (each with its event and position) and the sha256 of the settings file after Disable. No other key of your settings file is ever written there, so an `env` block never reaches it. A file written by an earlier build may still hold a `before` field with a copy of the whole settings file: the next write of the record drops it, and until then treat the file as private. `settings.json.prev` holds the file as it was before the change, inside the `.claude` folder: treat it as private too.
- Enable puts the groups back by event and position, so the layout of the settings file may differ from before Disable. It refuses when a hook entry with the rule's match text already sits in the file, and writes nothing then.
- A rule that is off but is no longer switchable (its guard in `rules.json` changed to a plugin, or its match text changed) is refused on Enable, and the refusal names `rules-disabled.json`. A record whose rule id is gone shows as a note in `znd rules --json`.
- A rule whose hook is not in the settings file reads "hook missing" and has no Disable button ("No hook to switch off").
- A matcher group that holds more than one hook moves as one group. The dry run lists every command of it.
- Switch by hand: a rule guarded by a plugin or a project file, and Groundwork's `raw-git` and `delete-and-send`, are never switched from this panel.
- The two logs of groundwork-mods that were read stopped near 4 MiB (inferred cause: a Groundwork plugin defect). Until a log is read, catches show "no log".

### 5. Done when

- `herdr-app check <mod folder>` passes. Test.
- The catalog check passes with `acts: yes` next to `znd rules --json`, `znd rules disable` and `znd rules enable`. Test.
- Disable shows a snippet, Cancel changes nothing, Confirm runs it; the buttons show only for a switchable row. Test (node and Go tests on copies of the settings file).
- Select a rule of your own: Disable shows the dry run snippet and Cancel changes nothing. The two Groundwork rows show "switch by hand". Waits on Wilco's eyes. No turn switches a rule of yours for real.
- With the starter file in place on this laptop, the em dash rule reads "hook missing". Waits on Wilco's eyes.
- The land rule reads "guarded" and names `land_apply_ask.ps1`. Waits on Wilco's eyes.
- A wall rule shows its name and its count of terms, never a term. Test.
- With `znd` off the PATH, the view shows the znd words of the error state, not a blank. Waits on Wilco's eyes.
- Every child of the compact view has a top and a height of whole grid rows. Test.

### Chosen by lane A, for the gate

- No log reader for catch counts in version 1 (row R1 failed).
- An enforcer of a plugin is found through `installed_plugins.json` first and the cache folder second.
- A plugin that is not enabled in the user settings guards nothing, so its rules read "hook missing".
- The compact card holds the count line and at most five rules, the worst state first.
- Eligible means at least one guard, every guard has scope `user` and a match text, and the rule is not `raw-git` or `delete-and-send` (a `rules.json` override of those two with a user guard is still refused).
- A hook entry is one matcher group of one event; the dry run lists every command of each group it moves, so a group that holds other hooks shows them.
- Refusals of the switch (a plugin or project guard, no guard, a Groundwork rule, a rule already off or not off) exit 2 as the spec says; a settings file that is not valid JSON exits 5.
- A run of `znd rules --json` also starts when a view opens, even when the last run is younger than 60 s.
