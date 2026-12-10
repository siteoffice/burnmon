# Recipe: znd-settings

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-11-24-herdr-settings-page.md, word for word.

### 1. What you see

The page fills the centre stack. It has four parts, each of fixed size (rule 6):
- **Head line** (one row): the title "ZND settings", the file in use and its change age.
  A long path is cut and shows in full on hover (rule 12).
  The age follows rule 17, the exact time on hover.
- **Gates group**: one dense row (rule 7). Columns: title, the value buttons, the help line.
  The current value is marked. The help line uses the rest of the row (rule 10).
- **Theme group**: three dense rows, one per app, in the same columns.
- **Columns** (run B28): each value column is as wide as the widest label any row puts in it, plus the button padding and the focus ring on both sides, rounded up to 8 px; the hint starts one 8 px gap after the last column; the version line scrolls sideways in its own row.
- **Confirm strip** (bottom, four rows), the same strip as in Waits on you. It holds the snippet of
  the pending change, a Confirm button and a Cancel button. Empty, it says
  "Pick a value to change a setting".

The one focus (rule 8): the row with a pending change. With none pending, the Gates row leads,
because it decides how a verdict is recorded. The Theme rows recede.

A row with `active: false` shows its value and the line "Takes effect with skin packs". Its
buttons still work, so a user can opt out before installing a skin. A row with `valid: false`
shows the raw value and the line "Not a valid value; znd uses <default>".

Rules relied on (UI standards):
- 1: 16:9, no page scroll.
- 4: one settings menu.
- 6, 7, 8, 10: fixed sections, dense rows, one focus, text over the full width.
- 11: no horizontal scrollbar.
- 12: hover text for cut-off text.
- 13: a single click opens (the file path).
- 14: Back in one place.
- 19: every button has the five looks (default, hover, pressed, focus ring, off).
- 20: the title names znd, and an error shows plain words plus the first error line.
- 15: the value words come from the one word file.
- 16 and 17: one rule per fact, one time format.

Sizes come from the standard. Colours come from `herdr-app\tokens\znd.json` only.
Rules 2 (width) and 3 (theme switch) belong to the Herdr window.
The Theme rows are opt-outs, not a theme switch.

Empty state: with no `znd.json`, the head line says "No settings file yet; defaults in use".
The rows show the defaults. The first change creates `%LOCALAPPDATA%\burnmon\znd.json`.
Error state: when `znd` is missing or exits nonzero on show, the rows area shows the reason and the
first stderr line. All value buttons are off. A file that is not valid JSON says "znd.json is
not valid JSON; fix it by hand. Nothing is written."
Two files: when a second `znd.json` exists, the head line adds "Second file ignored: <path>".

### 2. How it behaves

- **Single click** on a value button runs `znd settings set <key> <value> --dry-run`. Its stdout
  fills the confirm strip. The strip title reads "Change <title> to <label>?". A click on the
  current value does nothing.
- **Confirm** runs the same command with `--yes`. The strip then shows one line from the exit code:
  0 "Saved"; 2 "znd refused the call (usage)"; 4 "Value not allowed; nothing saved";
  5 "Refused: " and the first stderr line. Any other code: "znd failed with exit <code>".
- The key `agents_list` (group Cockpit, `own` or `herdr`) has one more effect: after a Confirm that saved it, the
  page selects the child of the layout stack `unit-agents` at once (our own list, or Herdr's own agents block).
- **Cancel** and **Esc** clear the strip. **Enter** in the strip equals Confirm.
- **Single click** on the file path opens `znd.json` in Herdr's file viewer, read only.
  A click on a row does nothing, because a row has no next page.
- **Back** (the fixed button at the top left of the centre stack, and the mouse back button)
  returns to Terminals. While the page shows, the mouse back button works anywhere in the window: the page
  listens with `on_window_mouse_up("back")` (DOCUMENTED in `gpui-kit.d.ts` and the Herdr guide, not measured)
  next to the zone handler. If Wilco's look shows it does not reach a terminal, that is a Herdr limit and
  rule 14 holds for the zone only.
- **An error** shows plain words and the first line of the error. A timeout reads "znd did not answer in 20 s".
  Exit 5 of `show` reads "cannot read znd.json" or "znd.json is not valid JSON; fix it by hand. Nothing is
  written.", by the cause `znd` names on stderr.
- **Redraw**: the page runs `znd settings show --json` when it opens and after each Confirm.
  No timer and no folder watch (call C9). A hand edit shows the next time the page opens.

The snippet that `--dry-run` prints has four lines: `# runs in: znd`, `# file: <full path>`,
`# change: <key>: <old> -> <new>`, and `# expect: znd settings show prints <new>`.

What `--yes` does with the file:
- It writes the file that `znd` reads, by the rule of fact 1 (call C8). The file next to the
  exe wins over the one in the data folder.
- It keeps every other key, its value and its place. Only the value of the one key changes. A key
  that is not in the file yet goes at the end. Comment keys such as `_comment` stay as they are.
- It writes a temp file in the same folder, then renames it over the old one. The old file stays
  as `znd.json.prev`. One previous copy is kept; nothing else is deleted.
- It refuses, with exit 5, when the file is not valid JSON. It never overwrites a broken file.
- **Audit**: a start line and a result line in `controls-audit.ndjson`, with control `settings_set`
  and target `<key>=<value>`. When the start line cannot be written, nothing is written to the file.
- A changed gate setting counts from the next `znd answer`. `znd` reads the file on every call.
  This is why `answer` needs no restart (CODE READ, `LoadZndConfig`).
- **Fixed lines** (recipe format part 2, lane 6, E3). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd settings show --json, znd settings set
acts: yes
```

  `show` only reads. `set` acts, and `settings set` is on the acting list of the catalog check.
  So the recipe says "acts: yes", and the check passes it. The gallery text of this panel does not
  say it is read only, because it is not.

### 3. Built from

Depends on: `znd` on the PATH of Herdr. It reads and writes `znd.json` for the page, and the page reads
nothing itself. With `znd` missing the page says "znd not found; install it from the catalog".

| File | Owner | Read limit |
|---|---|---|
| `znd.json`, through `znd settings show --json` only | the user, and `znd settings set` | read by `znd`, not by the mod |
| `herdr-app\catalog.json`, through `znd` for `active` | the ZND program, on install | read by `znd`, not by the mod |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |
| stdout of `znd settings show --json` | `znd` | 64 KiB; more counts as an error |

Host calls (all DOCUMENTED in `herdr.d.ts`):
- Run a program and read its stdout, stderr and exit code.
- Open a file in the viewer.
- Read a text file (the token file).

The page uses no write host call, no timer and no folder watch.

| Herdr fact | Status on 2026-11-30 | Settled by |
|---|---|---|
| A mod writes only under the app home, never in its own folder | MEASURED (A4, fact 5) | Test mod run results |
| A mod runs a program with arguments and reads its stdout | MEASURED (A2a) | Test mod run results |
| A mod also reads the exit code and stderr of that program | DOCUMENTED, not measured | Row A13, step 0 of the build |
| A dock button shows a view in the centre stack, and the mouse back button returns | DOCUMENTED, not measured | Row A14, step 0 of the build |
| A mod opens a file in Herdr's file viewer | DOCUMENTED, not measured | Row A14, step 0 of the build |
| A mod reads a file outside its folder, up to 1 MiB | MEASURED (A1) and DOCUMENTED | Test mod run results |
| `herdr-app check` passes on a mod folder | MEASURED (A12) | Test mod run results |

This spec proposes no new test mod row. Rows A13 and A14 run in step 0 of this build (D2).
A failed row stops the build.

### 4. Watch out

- `znd` is not installed: the rows area says "znd not found; install it from the catalog".
- `znd` is older than this build and has no `settings` command: it exits 2 with a usage error.
  The rows area shows that line and all buttons stay off.
- `znd.json` is not valid JSON: the page shows the error, and no button writes.
- Two `znd.json` files exist: `znd` writes the one it reads, and the head line names the other.
- `znd.exe` sits in another folder than the BurnMon exes: its exe-side `znd.json` may differ from
  the data folder one. The head line shows which file `znd` uses, so the user can see it.
- The file holds an unknown value for a key: the row says so. `show` uses the default.
  `znd answer` exits 2 and names the value (fact 3), until the value is fixed.
- The file is read only or locked: `set` exits 5 with the reason, and the old file stays.
- Someone edits the file by hand while the page is open: the page shows old values until it reopens.
  `set` reads the file again before it writes, so the hand edit of other keys survives.
- Two Confirm presses in a row: the second finds the value already set and exits 0.

### 5. Done when

On Windows and on the Mac, with Herdr showing the `groundwork` layout:
- The gear in the dock opens the page. Back and the mouse back button return to Terminals.
- The four rows show the same values as `znd settings show --json` in a terminal.
- Pick "Read Foreman", then Confirm. The strip says "Saved". `znd.json` holds
  `"gate_without_snapshot": "foreman_read"`, every other key is unchanged, and
  `znd.json.prev` holds the old file.
- `controls-audit.ndjson` has a start and a result line with control `settings_set`.
- Pick "Refuse", then Cancel: the file and the audit file do not change.
- With BurnMon and BurnMon Dev closed and `refuse` set, the Next move panel's Approve refuses.
  With `foreman_read` set, it records the answer on a disposable test flow.
- Break the JSON by hand and reopen the page: the error shows and no button writes.
- At 16:9 and full window, no part moves when a value changes, and no page scrollbar shows.
- `herdr-app check` passes on the mod folder (row A12 is MEASURED).
- Rows A13 and A14 passed in step 0 of the build.
