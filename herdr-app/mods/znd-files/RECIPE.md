# Recipe: znd-files

Source: the section "Recipe" of the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-06-herdr-panel-files-and-outputs.md, with part A of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-08-herdr-panels-in-the-cockpit.md (compact view, full view, no Views list) and step 6 of C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-09-git-reading-on-demand.md (the mod reads only while its view shows). The mod folder is `znd-files`, because Herdr ships a mod of its own named `files` (choice L1). The rail entry, the panel block and the centre view keep the id `files`. The choices marked "chosen by lane A, for the gate" are listed at the end of this file.

### 1. What you see

The compact view is the first press on the rail entry Files, in the panel column of the cockpit. It has three
children of whole grid rows (rows of 22 px, a gap of 8 px): a label row, one card, one foot line.
- **Label row**: the word FILES and the source in plain words: "from BurnMon's store, read 8 s ago" (rule 20).
- **Card** (fixed size): the counts ("1 written | 2 edited | 1 gone") and the five newest outputs (kind, name, age).
- **Foot line**: "Press again: outputs, files and an overview".

The full view is the child `files` of the centre stack, opened by the second press on the rail entry. It has
four parts. Each keeps its size when its content changes (rule 6). The page never scrolls (rule 1).
- **Count line** (top, after Back, with the button Refresh at its right): outputs in the last 24 hours and the source in plain words (rule 20). Without a store it says "no outputs list: run BurnMon Dev once so it has read your sessions". Without `znd` it says "znd not found; install it from the catalog".
- **Outputs** (left, above): one dense row per file an agent wrote or edited, newest first (rule 8). Columns: kind as word and mark, file, folder, agent, age. The list scrolls inside itself, vertical only.
- **Path row and Files** (left, below): the folder shown as clickable parts, then its entries, folders first. A click on a part goes to that folder. With several projects open the first part is "Projects".
- **Overview** (right, fixed width): for the selected row the name, the full path, the size, the age (exact time on hover), the agent and the number of calls for an output, and the first 12 lines of the file as text, and the button Open. With nothing selected it shows the counts ("1 written | 2 edited | 1 gone") and "No file selected".

Rules relied on:
- 1: 16:9, no page scroll.
- 6 and 7: sections keep their size, rows are dense.
- 8: the newest output sorts first.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 13: a single click opens a folder; a file row feeds the Open button, so a single click selects it.
- 14: Back at the top left of the centre zone; the mouse back button acts window-wide.
- 15: the words written, edited and gone come from the one word file.
- 17: ages as "45 s", "12 min", "5 h", "19 d", exact time on hover.
- 19: five button looks.
- 20: the panel names its source and what is missing.

Colours come from `tokens\znd.json` only: "written" takes the done colour, "edited" the idle colour, a file
that is gone the muted colour with the word "gone" and a ring mark. A calm word has a round mark, so colour is
never alone.

Empty state, Outputs: "No agent wrote a file in the last 24 hours." Empty state, Files: "No project is open.
Open a terminal in a project folder." with the button "Pick a folder". Error state: the znd words of the Next
move spec, plus the first error line. A file that is gone shows "This file is gone" with its path. A binary or
large file shows "No preview: <reason>".

### 2. How it behaves

- **Single click** on an Outputs row or a file row selects it, because the row feeds the button Open (rule 13).
  A single click on a folder row opens the folder. Tab moves over the rows, the path parts and the buttons;
  Enter does what a single click does.
- **Open** shows the selected file in a pane at the right: `pane.split` with the `znd-viewer` mod, direction
  right and `props.file` set to the path. It is off, with its own hover, for a file that is gone, a secret
  name, a private file, a link, a folder, a file over 1 MiB, a binary file and a file that znd refused to
  peek at or did not answer for ("znd would not read this file: <reason>").
- **Refresh** (button after the count line) runs `znd files outputs --json` at once and reads the shown folder
  again. It is off while a read runs.
- **Back** (a fixed button at the top left of the centre zone, and the mouse back button) returns to the view
  before. The path row is how a person goes up.
- **Redraw**: `znd files outputs --json` runs when a view opens, then 15 s after the last run ended, while a
  view shows. `znd files list --json` runs on each folder change. `znd files peek --json` runs when the
  selection changes, one at a time; a newer selection drops the older answer. A 5 s timer only decides whether
  a run is due. A hidden window skips the tick, and so does a tick while no view of this mod shows.
- **No button acts.** The mod calls three read commands. They take no `--dry-run` and no `--yes`, change
  nothing and leave no audit line. No confirm text exists.
- **Secret names**: a file named like `.env`, `*.pem`, `*.key`, `*.pfx`, `id_rsa*`, `id_ed25519*`,
  `credentials*`, `secrets*` or `*.kdbx` is listed by name and age. It has no preview and Open is off with the
  hover "looks like a secret file, not shown here". The match is on the name, never on the content.
- **Private files**: a path that holds a term of a wall rule shows as "private file" with its age, with no
  name, no path and no preview. `znd` never prints the term.
- **Fixed lines** (recipe format part 2). `RECIPE.md` holds these two lines, each on its own line:

```text
runs: znd files outputs --json, znd files list --json, znd files peek --json
acts: no
```

### 3. Built from

Depends on: `znd` on the PATH of Herdr, the viewer mod, and BurnMon's store for the Outputs list (BurnMon Dev
keeps it). `znd files` reads the store read only, the folders named by `--root` and `--dir`, and the first
64 KiB of one file. It writes nothing and follows no link or junction.

| File or call | Owner | Limit |
|---|---|---|
| stdout of `znd files outputs --json` | `znd` | 200 rows |
| stdout of `znd files list --json` | `znd` | 500 rows |
| stdout of `znd files peek --json` | `znd` | 40 lines |
| `herdr-app\tokens\znd.json` | the ZND program, on install | 1 MiB |
| `herdr-app\mods\znd-files\rules.json` | this mod | 1 MiB |

Host calls:
- read a text file
- run a program and read its stdout and exit code
- open the viewer with a file (`pane.split`)
- show Terminals before the viewer and go Back (`layout.select`)
- focus a terminal after Back (`pane.focus`, with `focused()` and `panes()` to find it)
- the folders of the spaces (`spaces()`) and the folder picker (`pickFolder`)
- a data timer
- the window state (`window()?.visible`)

| Herdr fact | Status on 2026-12-09 | Settled by |
|---|---|---|
| A mod runs a program and reads its exit code and stderr | MEASURED (A2a, A13) | Test mod run |
| A view in the centre stack with a rail entry works | MEASURED (RP look, 2026-12-02) | Run RP |
| `pane.split` opens the viewer with `props.file` | MEASURED (A14) | Test mod run |
| A mod has no directory listing and no file stat | DOCUMENTED (row F1: full read of `herdr.d.ts`) | Run B10 |
| `spaces()` gives the `folder` of each space | DOCUMENTED (`herdr.d.ts`); NOT MEASURED (row F2) | Wilco's look |
| Two lists that scroll apart in one view | NOT MEASURED (row F4); the Git mod draws two the same way | Wilco's look |

Row results of the first turn of run B10 (2026-12-09), each from a test on this laptop:
- F1 PASSED: the whole of `herdr.d.ts` has no listing and no stat, so `znd files` is needed.
- F3 PASSED: the store is read while a writer fills it (88 reads, 0 errors, longest 1.05 s).
- F5 PASSED, with a trap: Go sees a junction as an irregular file, not a symlink, so `znd files` refuses both.

### 4. Watch out

- `znd` is missing or older than this mod: the panel says "znd not found; install it from the catalog".
- The store is missing or empty: Outputs says so in the count line, Files still works. A tool call with no path
  is missing from Outputs: the list is best effort. A file written by a shell redirect is not a Write call and
  never shows. A Cowork cloud session is left out.
- Two agents write one path: one row, the last call wins, `calls` counts both.
- A file on a drive that is gone reads "gone". A folder of 500 or more entries shows 500 and "showing 500 of N".
- A junction or a link inside a root: the row shows with a link mark, and `list` and `peek` refuse to go
  through it with exit 2.
- A space with no folder starts at the home folder. With no space folder at all the button "Pick a folder"
  keeps one picked folder in memory until Herdr closes.
- The mod writes no file, so Herdr never reloads it by itself.

### 5. Done when

- `herdr-app check <mod folder>` passes. Measured by herdr-app check.
- The catalog check passes with `acts: no` next to the three `znd files` commands. Test.
- After an agent writes `a.md` through the Write tool, the Outputs list shows it within 15 s of the next read, with the word "written" and the agent name. Test.
- Open on `a.md` shows it in a pane at the right, and the mouse back button in that pane closes it. Waits on Wilco's eyes.
- Open runs `pane.split` with the viewer, direction right and the path as `props.file`. Test.
- A file named `.env` shows in Files with no preview and a disabled Open with its hover. Test.
- A file whose path holds a wall term shows as "private file", with no name, no path and no preview. Test.
- `znd files list --root <folder> --dir <outside>` exits 2 and writes nothing. Test.
- With `znd` off the PATH the view shows the znd words, not a blank. Waits on Wilco's eyes.
- A newer peek answer is never overwritten by an older one. Test.
- A busy flag in the shared slot that is older than twice the timeout no longer blocks a read. Test.
- Refresh runs the outputs read at once and is off while a read runs. Test.
- The age of the selected row hovers its exact time, and with nothing selected the overview shows the counts. Test.
- Open is off with its own hover when znd refused the peek or did not answer. Test.
- The commands print no path in an error line beyond the one the caller gave. Test.
- Every child of the compact view has a top and a height of whole grid rows. Test.
- The Outputs list and the Files list scroll apart in one view. Waits on Wilco's eyes.
- The space folders reach the mod, or the Files list offers "Pick a folder". Waits on Wilco's eyes.
- At widths of 60, 80 and 100 percent there is no horizontal bar, and cut text shows on hover. Waits on Wilco's eyes.

### Chosen by lane A, for the gate

- L1 The mod folder is `znd-files`; the rail id, the panel block and the centre view keep the id `files`. The catalog id is `znd-files`, because the Views list and `znd update-mods` take the id as the folder name.
- L2 The Files list uses the `folder` of each space on this computer; an empty folder counts as the home folder. With no space folder the list shows the button "Pick a folder", and the picked folder is kept in `shared`, not in a file.
- L3 Two lists with their own scroll area, as the spec says; the tab strip of the spec is the fallback if Wilco's look fails.
- L4 `list` and `peek` refuse every link or reparse point below the root, found by `os.Lstat`; no native resolve call, so the code is the same on the Mac.
- L5 `outputs` leaves out rows of the agent `cowork-cloud` and the `Artifact` tool.
- L6 `outputs` filters with `at >= ?` on the index and orders by `julianday(at)`.
- L7 A store that cannot be opened reads "no outputs list: BurnMon's store cannot be opened; check the store file in the BurnMon data folder", with no part of the path (blind check F5).
- L8 A busy flag older than twice `timeout_ms` (40 s) counts as no read (blind check F1). Other mods keep the same pattern until their own checks.
- With several projects open the Files list starts with a list of them, and the path row begins with "Projects".
- The overview shows the first 12 lines of the file; the viewer shows the rest.
