# Recipe: hub-pass

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-06-herdr-panel-hub-pass.md, with step 6 of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-09-git-reading-on-demand.md (the mod reads only while its view shows). The view is the child `hub-pass` of the centre stack of `groundwork`, opened by the rail entry Pass. It has no compact panel. The choices marked "chosen by lane A, for the gate" are listed at the end of this file.

### 1. What you see

The view has five parts. Each keeps its size when its content changes (rule 6). The page never scrolls (rule 1).
- **State line** (top, after Back, with the button Refresh at its right): the state word with its shape and colour, the project, the facts in plain words and the source (rule 20). Example: "late ! | kettle-hub: 12 new, last pass 2 d ago, inbox file as of 3 h ago, from 03_logs\hub_inbox.md". The age of the inbox file and the last pass follow rule 17 (under two days in hours, else days), with the exact time of each on hover. Without a last pass it says "no pass recorded"; an inbox file with no time says "inbox file time unknown". With no project open, or only spaces with no folder, the line says which. Past 24 hours a second line adds "The inbox file is old. Run the sweep to refresh it."
- **Space chips** (one row): one chip per open space. The shown chip has the selected look. A chip of a space that is not a hub is muted, with the hover "no 03_logs\hub_inbox.md in this folder"; a space with no folder is muted with "no folder for this space". At start the first hub is shown.
- **List** (left): one dense row per project that has new or changed briefs, with its counts and the age of its oldest brief; under it the briefs in one list (date, word, project, headline), newest first, at most 200 rows, then the line "showing 200 of N". A cut headline shows in full on hover. The list fills the zone width, has no horizontal bar and keeps one size.
- **Deadlines** (left, under the briefs, its own section that keeps its size and scrolls inside itself): the open rows of `DEADLINES.md` of the shown hub, nearest date first, rows with no date last, at most 20 and then the line "showing 20 of N". Each row has a mark, the date, the word "open" or "partial", the project and the item; the hover of a row names its line in the file. A row dated today or earlier uses the needs-you colour and the square mark (rule A6); other rows use the round mark. A row with a wall term shows "private row" and no project. When the file or its table is missing the section says so in plain words ("DEADLINES.md not found", "DEADLINES.md has no table under a NOW heading"); with no open row it says "No open deadlines in DEADLINES.md". The compact card shows one line: the nearest open date with its project, or "no dated deadline".
- **Detail** (right, fixed width, always shown): for the selected brief its date, project, full headline, file name and the word "new" or "changed"; for a selected project its counts and oldest date; with nothing selected the counts, the last pass date (exact time on hover), the oldest waiting age (hours under two days, the date on hover) and "No brief selected".

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8: the briefs sort newest first.
- 11: no horizontal scrollbar.
- 12: cut text shows on hover.
- 13: a single click selects a row, because the rows feed the detail and its buttons.
- 14: Back at the top left of the centre zone; the mouse back button acts window-wide.
- 15: the words new, changed, waiting and late come from the one word file; done is the agent word.
- 17: ages in hours under two days, else days; exact time on hover.
- 19: five button looks.
- 20: the view names its source and what is missing.

Colours come from `tokens\znd.json` only: done takes the done colour, waiting the idle colour, late the `warn` token, nothing waits the muted token. A state is never colour alone: each shows its word and a shape (a check, a clock, an exclamation mark, a ring, a question mark).

Empty state, not a hub: "No hub in this project. A hub holds 03_logs\hub_inbox.md." No spaces: "No project is open. Open a terminal in the hub folder." Nothing waits: "Nothing waits for the hub". Error state, a refused or unreadable file: the problem line, then "Run hub_inbox.py in the hub to write it again." Error state, `znd`: "znd not found; install it from the catalog", "znd did not answer in 20 s" or "znd could not run", plus the first error line.

### 2. How it behaves

A single click on a brief row or a project row selects it. A single click on a chip shows that project. Enter does what a single click does. Tab moves over the chips, the rows and the buttons. Esc clears the selection. Back and the mouse back button return to the view that was shown before. Buttons, each with the five looks of rule 19:
- **Open brief**: `pane.split` with the `znd-viewer` mod, direction right, `props.file` set to the parent of the hub folder joined with the `rel` of the brief. Off with the hover "select a brief first", and off with "this brief is outside the project tree" when `rel` is empty.
- **Open inbox file**: the same call for `03_logs\hub_inbox.md` of the shown hub. Off with "no inbox file in this project" when the folder is not a hub.
- **Refresh**: runs `znd hub show` at once. Off while a run is going.

After each `znd hub show` run the mod runs `znd hub deadlines --json --root <shown hub folder>` once, and again when a chip is picked. A failed run keeps the last good list of that folder and says why on one line. No button changes a file, runs the sweep or marks a brief. Marking stays in the hub-update skill.

Redraw: `znd hub show --json` runs when the view opens, then 60 s after the last run ended while the view shows, and at once on Refresh. A timer of 5 s only decides whether a run is due. A hidden window and a hidden view skip the tick. A run that started earlier never overwrites the answer of a later one (start-time compare). The selection survives a redraw when its brief or project still exists.

- **Fixed lines** (recipe format part 2). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd hub show --json, znd hub deadlines --json
acts: no
```

The command only reads. It takes no `--dry-run` and no `--yes`, changes nothing and leaves no audit line, so the view has no confirm text and no audit line to name.

### 3. Built from

Depends on: `znd` on the PATH of Herdr, the viewer mod `znd-viewer` for the two Open buttons (choice L6), and a hub folder with `03_logs\hub_inbox.md` and `SESSION_LOG.md`.

Files the mod reads: `catalog.json` and `tokens\znd.json` in the Herdr app home (both from ZND, under 1 MiB), its own `rules.json`, and the one brief that is selected in the full view (run B43: `readTextFile`, read only, the first 40 lines or 8 KiB of it shown under the headline; the brief is the file named by `rel` of `znd hub show`, nothing else is opened). Files `znd hub show` reads: `03_logs\hub_inbox.md` of each root (at most 1 MiB), the last 8 KiB of `03_logs\hub_update_ledger.tsv`, the existence of `SESSION_LOG.md`, and the key `wall_terms` of `znd.json`. Files `znd hub deadlines` reads: the first 256 KiB of `DEADLINES.md` of the one root and the key `wall_terms` of `znd.json`. Files the mod writes: none.

Host calls: `exec` for `znd`, `pane.split` for the viewer, `pane.close`, `spaces()` for the project names and folders, `shared` for the view names only.

Herdr facts:
- `exec` with exit code and stderr: MEASURED (A2a, A13).
- A view in the centre stack: MEASURED (RP look of 2026-12-02).
- `pane.split` opens the viewer with `props.file`: MEASURED (A14).
- The snapshot and ledger shapes: MEASURED by a file read in turn B13.1 (rows H1 and H2).
- `spaces()` gives the `folder` of each space as a full path on Windows: DOCUMENTED (herdr.d.ts, a string; empty means home), STILL-ASSUMED on Windows, settled by Wilco's look (row H3 was not measured).
- A list of up to 200 dense rows with hover text in one fixed zone: DOCUMENTED (clip and tooltip calls in gpui-kit.d.ts), STILL-ASSUMED in a real window, settled by Wilco's look (row H4 was not measured).
- The brief `rel` joined to the parent of the hub folder opens in the viewer: MEASURED by a code read of `hub_inbox.py` (every path is the dev root, the parent of the hub folder, plus `rel`; `znd hub show` cuts `rel` against that parent, so a hub outside `C:\ZND` agrees with the mod), STILL-ASSUMED through `pane.split`, settled by Wilco's look (row H5).

### 4. Watch out

- The inbox file is missing: the folder is not a hub and the one-sentence state shows.
- The inbox file exists but the ledger does not: the counts show, the last pass reads "no pass recorded" and the state reads "no data" with the problem line.
- The count line and the bullets disagree: the counts of the count line win and the problem line says "counts and list differ".
- The inbox file is over 1 MiB or is a link: its problem line shows and no list is drawn. A ledger that is a link gives "ledger is a link" and no last pass; a space folder that is a link is not read ("root is a link").
- The inbox file has no readable "Generated" time: the state reads "no data" with the problem "inbox file has no generated time", never "as of 0 s ago".
- A bullet does not match the expected shape: it is skipped and counted in the problem line as "N lines not read".
- A headline holds a wall term: it shows "(hidden)". A deadline row that holds one shows "private row".
- `DEADLINES.md` holds closed rows with other words than DONE, SENT and CLOSED (the done mark, DECIDED, SUPERSEDED, ON HOLD): the command treats all of them as closed, or the oldest 20 rows would be closed ones. Rows with too few or too many cells read with empty cells and never stop the list.
- `DEADLINES.md` is cut at 256 KiB and a half row at the cut is dropped.
- The snapshot time is in the future: the age reads 0 and the problem line says "check the clock".
- The local clock passes midnight: the state changes on the next run, within 60 s.
- A brief appears on disk after the sweep: it does not show until the next sweep, and the "as of" time says so.
- `znd` is missing: the znd words show, not a blank.
- A space has no folder: it shows a muted chip and no run starts for it.
- The mod never writes into its own folder, so Herdr does not reload it, and it never puts a headline into a shared value, a log or another mod.

### 5. Done when

- `herdr-app check <mod folder>` passes. Measured by herdr-app check.
- The catalog check passes with `acts: no` and `znd hub show` as the only command in `runs:`. Test.
- With a fixture hub (a snapshot with three new briefs of two projects and one changed brief, a ledger whose last row is today), `znd hub show` returns the counts, the last pass and the snapshot age, and the list shows project-sorted rows. Test.
- With a ledger whose last row is three days old and one new brief, the state is late, with its word and shape. Test.
- A folder with no `03_logs\hub_inbox.md` shows the one-sentence state, and both open buttons are off with their hovers. Test.
- `znd hub show --json --root <missing folder>` exits 2 and writes nothing. Test.
- Open brief runs `pane.split` with the viewer, direction right and the file as `props.file`. Test.
- The selection survives a redraw only when its brief still exists. Test.
- A newer answer is never overwritten by an older one. Test.
- The view reads only while it shows, and the redraw is 60 s after the last run ended. Test.
- The view writes no file and puts no headline into a shared value. Test.
- `znd hub deadlines --json` lists the open rows of a fixture table in date order, leaves the closed rows out, keeps PARTIAL rows with their word, sorts the row with no date last and prints ASCII only. Test.
- A missing file and a file with no table give an empty list and one problem line, and the command writes nothing. Test.
- A row dated today or earlier gets the needs-you colour and the square mark, and the compact card has whole grid rows with its extra line. Test.
- Open Pass twice: the Deadlines list shows the open rows of `DEADLINES.md` in date order, and three rows compared with the file agree. Waits on Wilco's eyes.
- With `znd` off the PATH the view shows the znd words, not a blank. Waits on Wilco's eyes.
- A click on a brief fills the detail, Open brief shows the file in a pane at the right, and Open inbox file shows the snapshot. Waits on Wilco's eyes.
- A list of 200 dense rows shows with no scroll bar on the page and cut text on hover. Waits on Wilco's eyes.
- With a fixture hub in a temp folder, the `rel` of a brief joined to the parent of the hub folder gives the path of the brief, and a path outside that parent has an empty `rel`. Test.
- Two briefs of two projects with one file name are two rows and select apart. Test.
- A snapshot with no readable "Generated" time reads "no data" with its problem line and "inbox file time unknown". Test.
- A ledger or a space folder that is a link gives a problem line and is not read. Test.
- With only spaces that have no folder, the state line says so and does not read "reading". Test.
- The last pass and the oldest waiting age read in hours under two days, with the exact time or date on hover. Test.
- The folder of each space reaches the mod as a full path. Waits on Wilco's eyes.
- At widths of 60, 80 and 100 percent there is no horizontal bar. Waits on Wilco's eyes.

### Chosen by lane A, for the gate

- L1 A row that was not measured (the space folder as a full path, the 200 clipped rows, the viewer through `pane.split`) is not a failed row; each waits on Wilco's eyes (turn B13.1).
- L2 `znd hub show` adds the field `oldest` to each project row, because the row shows the age of its oldest brief and the spec lists no field for it.
- L3 The layout block `hub-pass` sits after `review` in the centre stack, until run B12 adds the plan block before it.
- L4 The rail entry `pass` gets `mod` and `centre` `hub-pass`, no compact child, and leaves the soon table (the pattern of Review).
- L5 A space with an empty folder gets a muted chip and no folder picker in version 1.
- L6 The catalog `needs` stays as the spec says (`groundwork-layout`, `znd`), though the Open buttons use `znd-viewer`. A question for the accept.
- L9 `znd hub show` adds `last_pass_at` (local RFC 3339) and `oldest_new` (a date) to each root, because rule 17 needs the exact time of the pass and the oldest age in hours, and the spec lists only a date and whole days (turn B13.4, finding F4). `last_pass` and `oldest_new_days` stay.
- L10 A hub folder that is a link gives the problem "root is a link", has_hub false and no read; the call does not exit 2, so the other chips still read (turn B13.4, finding F6).
- L7 The shown pass state "unknown" reads "no data" (the word the Skills panel already uses for no data), and "empty" reads "nothing waits".
- L11 `znd hub deadlines` treats a first cell with the done mark, DONE, SENT, CLOSED, DECIDED, SUPERSEDED or ON HOLD (any case) as closed. The spec lists DONE, SENT and CLOSED only; with those three the oldest 20 of 68 rows are closed or parked ones and the December deadlines fall out of the list (MEASURED in turn B33.1). The main gate item of run B33.
- L12 `znd hub deadlines` adds the field `total` (open rows before the cut to 20) for the footer "showing 20 of N", and `name` and `now` as `znd hub show` does. It takes one `--root` only.
- L13 A wall row of `znd hub deadlines` keeps its date, state word and line and shows the project empty and the item "private row", so the date order holds and no hub text leaves the command (turn B33.1, finding F7 of B33.3).
- L14 The tests of `znd hub deadlines` use made-up rows that copy the shapes of lines 21, 36 and 40 of the hub file, not a copy of the file, because the wall keeps hub text out of this repo. The real file is read once, read only, per run (finding F6 of B33.3).
- L15 L11 is narrowed: a closed word counts only as the first word of the first cell after marks, emoji, bold marks and spaces, so "nothing sent" later in an open row does not close it. The done mark counts anywhere in the cell (finding F1 of B33.3).
- L8 The document stays in the instance of the mod, not in a shared slot, so no other mod can read a headline.
- L16 The detail of a brief shows its headline and, under it, the first lines of the brief (run B43, repair A6r, Wilco's call after finding F2 of B40.3): the first 40 lines or 8 KiB, whichever is shorter, read once when the brief is selected through `readTextFile` of the file in `rel`, read only. While the read runs the detail says "reading brief"; a file that cannot be read says "Brief not read: <reason>". The look of the preview waits on Wilco's eyes.
