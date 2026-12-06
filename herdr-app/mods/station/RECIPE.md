# Recipe: station

Source: the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-05-herdr-panel-station.md (approved by Wilco on 2026-12-05), with the first-turn rows R1 to R4 measured in turn N2.1 (C:\ZND\50_projects\burnmon\04_assets\2026-12-06_n2_task_list.md). The inspector, selection and the buttons arrive in turn N2.3 of the same night; this recipe describes the whole of version 1.

### 1. What you see

The Station view fills the centre stack of the `groundwork` layout. It is a floor of rooms. Each room keeps its size when the content changes (rule 6).

- **One room per Herdr space.** The top bar of the room holds the space name. A name that does not fit shows in full on hover (rule 12).
- **One desk per agent**, inside the room of its space, in the order of the tab, then the most recent change. The desk shows a picture, the agent's name under it (the tab name, else the program name) and the state in words.
- **Three states, each with a shape, a word and a colour** (rule 15, one word file):
  - working: the agent at the desk, the monitor glows, the word "working";
  - needs you: an amber speech bubble with a question mark over the desk, the word "needs you" and how long it has waited;
  - done: a small check mark, the word "done";
  - idle: the agent sits dim and still, the word "idle".
- **The grid.** Two columns up to four rooms, three columns up to nine, four columns beyond. The rooms shrink together so every room has the same size. Nothing scrolls (rule 11).
- **The inspector** (dock, right column, a fixed block above the Views list): for the selected desk the room and desk number, the name, the state, the terminal title and the question. With nothing selected it shows the counts (agents, working, need you) and "Select a desk".

Rules relied on:
- 1: 16:9, no page scroll.
- 6: sections keep their size.
- 7: dense rows.
- 8: one focus, the desk that needs you.
- 11: no horizontal scrollbar.
- 12: hover shows cut text.
- 13: a single click on a desk selects it (the rows feed the buttons).
- 14: Back sits in one place, and the mouse back button works in the zone.
- 15: the state words come from one word file.
- 16 and 17: the age reads "45 s", "12 min", "5 h", "19 d".
- 19: every button has the five looks.
- 20: the count line names its source.

Colours come from the ZND token file only. Sizes come from the standard. Rules 2 and 3 belong to the Herdr window.

Empty state: with no agent terminal the view says "No agents. Start a terminal in Herdr to see a desk."
Error state: without the token file the view names the missing file and reads it again.

### 2. How it behaves

- **Single click** on a desk selects it. **Back** returns to Terminals and keeps the selection. **Esc** clears the confirm strip. **Tab** moves the focus ring over the desks in room order, **Enter** selects.
- **Open terminal** runs the Herdr commands `space.select`, `tab.select` and `pane.focus` for the terminal of the desk. It is the primary button for every item that is not a spec gate.
- **Approve and Send back** show only for a spec gate item. They go through the same dry run and Confirm strip as the Waits view and call `znd answer`.
  - Confirm text: the strip prints the dry run of `znd answer` first.
  - Audit line: `znd answer` writes its one audit line, as in the Waits view.
- **Redraw.** Herdr redraws the view when `agents()` or `spaces()` change. The question text comes from the BurnMon snapshot on a folder watch, else from `znd waits --json` no more often than every 15 s. A desk never moves between redraws.
- **Motion** is native and runs only while a desk is drawn. One setting, off today because Herdr exposes no reduced motion value, removes all of it. The states still differ by shape and word.
- **Fixed lines** (recipe format part 2):

```text
runs: znd waits --json, znd answer
acts: yes
```

### 3. Built from

Depends on: Herdr 0.1.19 or newer (the `since` field of an agent), the `groundwork` layout, `znd` on the PATH. For the question text, BurnMon Dev running or `foreman_root` in `burnmon.json`.

| File or call | Owner | Limit |
|---|---|---|
| `herdr-app\mods\station\sprites\*.png` (eight pictures) | this mod | small files |
| `%USERPROFILE%\.burnmon\snapshot.json` | BurnMon, BurnMon Dev | 1 MiB per read (DOCUMENTED) |
| `herdr-app\tokens\znd.json`, `herdr-app\catalog.json` | the ZND program, on install | 1 MiB |
| stdout of `znd waits --json` | `znd` | stdout cap unknown |

Host calls:
- the agent list and the space list
- read a text file
- run a program and read its stdout
- the Herdr commands `space.select`, `tab.select`, `pane.focus`

| Herdr fact | Status on 2026-12-06 | Settled by |
|---|---|---|
| A PNG from the mod folder draws at its size (R1) | MEASURED | Turn N2.1 |
| An absolute child lands at the given left and top (R2) | MEASURED | Turn N2.1 |
| A loop on a property animates with no data timer (R3) | MEASURED | Turn N2.1 |
| `pane.focus` with a terminal focuses it (R4) | MEASURED on a shell terminal; the agent terminal case is inferred | Wilco's look, step 4 |
| `pane.focus` alone also switches the space and the tab | MEASURED | Turn N2.1 |
| A mod whose place is not none opens one stray bottom panel | MEASURED | Turn N2.1 |
| An agent's `since` is the time of its last state change | DOCUMENTED | `herdr.d.ts` |
| Herdr exposes a reduced motion value | DOCUMENTED absent | `herdr.d.ts`, guide |

### 4. Watch out

- No agent terminal runs: the view shows the one-line empty state, no rooms.
- The token file is missing: the view names it and draws no colours.
- A picture file is missing: that picture does not draw; the word and colour still tell the state.
- `since` is empty (older Herdr cores): the age is left out, nothing else changes.
- Two agents in one tab: two desks in one room, ordered by the most recent change.
- Many spaces: the rooms shrink. A desk that no longer fits its room is cut off, and the room name shows in full on hover.
- `znd` is not installed: the question text falls back to "This agent needs you in its terminal." and Approve shows "znd not found; install it from the catalog" in the strip.
- The question belongs to a desk in the state "needs you". Other desks show only Open terminal.
- Open terminal also shows the Terminals view, so the terminal that got the focus is the one on screen.
- A copy of the mod that started before the token file existed reads it again at the next redraw.

### 5. Done when

On Windows and on the Mac, with Herdr showing the `groundwork` layout and the `station` mod installed:
- The floor shows one room per space and one desk per agent.
- A Foreman spec gate in one terminal shows the amber bubble over that desk within 5 s.
- Click that desk: the inspector shows the title and detail, with Approve and Send back on.
- Open terminal: the focus lands in that terminal. Back: the same desk is still selected.
- With zero agents the one-line empty state shows. With six agents in three spaces no zone moves and no horizontal bar shows.
- At 60, 80 and 100 percent width the labels read and nothing is cut without a hover.
- `herdr-app check` passes on the mod folder.
