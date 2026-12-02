# Recipe: znd-viewer

A small read-only viewer. The next-move mod opens it beside the terminal.
Written by lane A, run B2 (A14, Wilco 2026-12-01: this build ships its own viewer mod).

### 1. What you see

One pane with two parts, each of fixed size.
- **Header** (one row). A Close button at the left, the file path at the right.
- **Text.** The file, plain text, up to 4000 lines. A line longer than the pane wraps and its row
  grows to fit, so no line is cut and none draws over another. A note at the bottom says when the file is cut.

Rules relied on:
- 6: sections keep their size.
- 7: dense rows.
- 11: no horizontal scrollbar.
- 12: cut text shows in full on hover.
- 14: Back in one fixed place. Here Close is that button, and the mouse back button does the same.
  In the pane only: a window-wide mouse back button would close the viewer when the person meant to
  leave the page beside it, so this mod has no `on_window_mouse_up`.
- 19: Close has the five looks (default, hover, pressed, focus ring, off), also in the no-token state.
- 20: the header names the file the pane shows.

Empty state: with no file given the pane says "No file given".
Error state: a file that is absent, over 1 MiB or not text shows one sentence with its path.
Sizes come from the standard. Colours come from `tokens\znd.json` only.

### 2. How it behaves

- **Close** and the mouse back button close the pane.
- The pane never redraws by itself. It reads the file once, when it opens.
- No button acts, so there is no confirm text and no audit line.

```text
runs: none
acts: no
```

### 3. Built from

Depends on: nothing but Herdr and the file named in `props.file`. The ZND token file
`tokens\znd.json` gives the colours; without it the pane says so and keeps a Close button.

| File or program | Owner | Read limit |
|---|---|---|
| The file named in `props.file` | the person | 1 MiB (DOCUMENTED, `herdr.d.ts`) |
| `tokens\znd.json` | the ZND program, on install | 1 MiB |

Host calls:
- read a text file;
- run a Herdr command (`pane.close`).

| Herdr fact | Status on 2026-12-01 | Settled by |
|---|---|---|
| A mod pane opens beside the shell with props | DOCUMENTED (guide, `pane.split` with `props`), not measured | Wilco's look after run B2 |
| A mod pane closes with `pane.close` | DOCUMENTED, not measured | Wilco's look after run B2 |
| The mouse back button reaches the mod | DOCUMENTED (`gpui-kit.d.ts`, `MouseButton`) | Wilco's look after run B2 |

### 4. Watch out

- The file is absent: the pane says "File not found" and the path.
- The file is over 1 MiB: the read fails and the pane says it cannot read the file.
- The file has more than 4000 lines: the first 4000 show, and a note says so.
- The token file is missing: text uses the theme's default colour.
- The mod writes no file. A file saved in its own folder reloads it (MEASURED).

### 5. Done when

On Windows and on the Mac:
- The Open button of a row of Waits on you that has a spec path opens that file in a pane at the right.
- A line longer than the pane wraps; no line is cut and none draws over another.
- Close and the mouse back button close the pane.
- A path that does not exist shows "File not found".
- `herdr-app check` passes on the mod folder.
