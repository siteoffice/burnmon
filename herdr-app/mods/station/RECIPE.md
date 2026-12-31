# Recipe: station

Source: the spec C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-05-herdr-panel-station.md (approved by Wilco on 2026-12-05), with the first-turn rows R1 to R4 measured in turn N2.1 (C:\ZND\50_projects\burnmon\04_assets\2026-12-06_n2_task_list.md). The inspector, selection and the buttons arrive in turn N2.3 of the same night; this recipe describes the whole of version 1.

### 1. What you see

The Station view fills the centre stack of the `groundwork` layout. It is a floor of rooms. Each room keeps its size when the content changes (rule 6).

- **One room per Herdr space.** The top bar of the room holds the space name. A name that does not fit shows in full on hover (rule 12).
- **One desk per terminal**, inside the room of its space, in the order of the tab, then the most recent change. The desk shows a picture, the name under it (the tab name when someone named the tab, else the pane name, else the program name), the terminal title on a second line (cut with a hover) and the state in words. A terminal with no agent is a dim empty desk with no figure and its program name. A space with no terminal keeps its room with one empty desk, "no terminal".
- **Three states, each with a shape, a word and a colour** (rule 15, one word file):
  - working: the agent at the desk, the monitor glows, the word "working";
  - needs you: a red speech bubble with a question mark over the desk, the word "needs you" and how long it has waited;
  - done: a small check mark, the word "done";
  - idle: the agent sits dim and still, the word "idle".
- **The grid.** Two columns up to four rooms, three columns up to nine, four columns beyond. Every room is one cell of the same percent size and the grid starts at the top left of the centre zone. The floor is one even floor; the plant stands in a room corner with a column kept free for it. Nothing scrolls (rule 11).
- **The world line** (every scene; at the right end of the burn line and in the bar over the centre world): "2 here, 3 elsewhere". "Here" is Herdr's own agents. "Elsewhere" is the open sessions of BurnMon's agent count (`open_sessions[]` of the snapshot) whose process id belongs to no Herdr terminal; a session without a process id is left out. Without a fresh snapshot, or with a file of an older BurnMon, only "2 here" shows; for the older file the source text adds "the agent count needs a newer BurnMon".
- **The inspector** (dock, right column, a fixed block above the Views list): for the selected desk the room and desk number, the name, the state, the terminal title and the question. With nothing selected it shows the counts (agents, working, need you) and "Select a desk". For a selected agent the state row also shows "context 42%" (run B24): the highest context fill of the sessions of its unit, in the warn colour from 80 percent, with the hover "of the auto-compact window", one line per session and the note that a `claude -p` run writes no meter file. The figure comes from the `meter` block that the Burn mod keeps in its shared slot, so this mod runs no `znd` command for it and its `runs:` line does not change.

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

Empty state: none. The rooms always show, one per space, with an empty desk where a terminal has no agent or a space has no terminal.
Error state: without the token file the view names the missing file and reads it again.

### 2. How it behaves

- **Single click** on a desk selects it. **Back** returns to Terminals and keeps the selection. **Esc** clears the confirm strip. **Tab** moves the focus ring over the desks in room order, **Enter** selects.
- **Open terminal** runs the Herdr commands `space.select`, `tab.select` and `pane.focus` for the terminal of the desk. It is the primary button for every item that is not a spec gate.
- **Approve and Send back** show only for a spec gate item. They go through the same dry run and Confirm strip as the Waits view and call `znd answer`.
  - Confirm text: the strip prints the dry run of `znd answer` first, without its `# plan <hash>` line. Confirm passes that hash as `--seen`.
  - Audit line: `znd answer` writes its one audit line, as in the Waits view.
- **Redraw.** Herdr redraws the view when `agents()` or `spaces()` change. The question text comes from the BurnMon snapshot on a folder watch, else from `znd waits --json` no more often than every 15 s. A desk never moves between redraws.
- **Motion** is native and runs only while a desk is drawn. One setting, off today because Herdr exposes no reduced motion value, removes all of it. The states still differ by shape and word.
- **Fixed lines** (recipe format part 2):

```text
runs: znd waits --json, znd answer, znd settings set scene, znd settings set skin, znd settings show --json
acts: yes
```

### 2a. Scenes, No.Far and the Theme picker

The room is drawn from a scene: a folder `scenes\<name>\` in the app home with one `scene.json` and PNG pictures (the format is version 0, not frozen). Two scenes ship: `station` and `site`. The picked scene name is the shared value `znd.scene`.

- **Theme** (dock button, after Station) opens the picker in the centre stack: one card per scene folder listed in `scenes\index.json`, with its preview picture, title, one line of text (`blurb` in `scene.json`) and credit line. The build guide is `herdr-app\scenes\README.md`. The card in use is marked. One click on a card applies the scene at once and saves it with `znd settings set scene <name> --yes`; there is no confirm, one more click undoes it. If znd cannot save it, the scene still changes and the picker says so. **Back** (or Esc, or the mouse back button) returns to the view that showed before. The section Skins lists every Herdr theme (the three ZND skins first) as a card with a swatch of its own colours, its name, the word light or dark and a mark on the current one. One click runs `app.theme`, saves the name with `znd settings set skin <name> --yes` and writes `skin-current.json`; with `theme_follow_herdr` on opt out the click only saves the name and the section says "Herdr keeps its own theme (Settings)". At a start the floor view applies the saved skin once, only when znd.json holds a pick.
- **No.Far**, the cleaning robot, walks along the front of one room and enters the next room at the edge. It moves one step on each data tick: a newer BurnMon snapshot or a newer collector reading. With BurnMon Dev and the collector both off it stands still, and that is the signal. It says one of four fixed lines ("help!", "can I help you?", "please clean!!", "?") or a line of the theme every few ticks. It is never selected and never counted as an agent. It is drawn only where the strip under the desk rows is free.
- **Gags** are small pictures or lines in `scene.json`, each tied to a fixed key: a desk idle for 10 or 60 minutes, a desk that needs you for 5 or 20 minutes, every desk idle or working, a desk done just now, a high burn rate, no agents, Friday after 16:00, night. The word and the colour under every desk never depend on a gag.

### 2b. The place scene (kind place)

A scene whose `scene.json` says `"kind": "place"` is drawn as one place, not as rooms: a yard with a
fence and a gate, a cabin per space, a desk per terminal, a worker per agent, landmarks placed by rule.
It reads `place.json` (the kit of parts, made by `tools\station_atlas\place_kit.py`) and the `place` block
of `rules.json` (image budget, words, demo cast). The whole plan is drawn at one whole scale (1 to 6),
the largest at which it fits the zone. A desk selects, a name board shows that space in Terminals. A
cabin holds four desks; more become "plus n more". The picker card of a place scene has the button
"Preview with demo agents" (the demo cast, not your sessions; desks and boards are off; the gate board
says "Back to your agents"). The demo flag is a variable of the mod, so a Herdr restart or a reload
puts it off; a layout block may start it with `props.demo` (`false` puts it off). `props.scene` sets the
shared value `znd.scene` when that scene folder exists, listed in `scenes\index.json` or not; the saved
scene setting stays as it is. Life (run SE, E6):
from 20:00 to 06:00 the ground, the cabins and the floodlights use their night parts. While any agent
works the crane hook steps through its frames on the data tick; while every agent works the mixer drum
fades between two frames by a native loop. No.Far rolls along the main plank row, one stop (door or gate
foot) per data tick with a native glide, and sweeps that row when every agent idles; it is never an
agent and has no click. The pigeon moves to another fence post every 10 ticks. The demo has no data,
so each 3 s poll is its data tick. Picking a light skin also sets `appearance` in the person's
settings.json (the one key; skipped when Herdr already shows it or has opted out).

A scene whose `scene.json` says `"kind": "stage"` is one drawing cut into parts (`stage.json`). A stage
with `sets` (a folder of parts per look, `day` and `night`) draws the look that `stagePickLight` picks: the
shared value `znd.scene.light` when it holds `day` or `night` (the layout prop `light` writes it; `auto`
gives the choice back), else the settings key `scene_light` (`auto`, `day`, `night`; read with the same
`znd settings show --json` call as the skin, when the scene loads and then at most once a minute), else
the clock: `auto` takes night when the life key named by `light.by` is on. The paint of signs, name plates
and chips is the scene's own `style.<set>`, not a token. A stage with `sign.mode` `hang` hangs a sign from
the beam above each agent's place (the agent's title when it is useful, else the state word and the age),
cut at `sign.cut` characters with a mark; the unit name stands on the beam (`units.label.on`); more
agents than places show a chip "+N" (`units.chip`). A stage with no `sets` works as before.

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
- the Herdr commands `space.select`, `tab.select`, `pane.focus`, `layout.select`
- run `znd settings set scene <name> --yes` and `znd settings set skin <name> --yes` (the picker only), and read `znd settings show --json`
- the Herdr command `app.theme` (a click on a skin), and the list of Herdr themes
- the Herdr command `layout.set` (a click on a skin): it sets or clears the `background` of the root node (run B44, DOCUMENTED in AGENTS.md of the app home, not tried live)
- write one file, `skin-current.json` in the app home: the colours of the picked skin (row K3, MEASURED 2026-12-06)
- read `scenes\index.json` and `scenes\<name>\scene.json` and the PNG pictures of a scene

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

- No agent terminal runs: the rooms show with empty desks.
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
- The floor shows one room per space and one desk per terminal.
- A Foreman spec gate in one terminal shows the red bubble over that desk within 5 s.
- Click that desk: the inspector shows the title and detail, with Approve and Send back on.
- Open terminal: the focus lands in that terminal. Back: the same desk is still selected.
- With zero agents the rooms still show. With six agents in three spaces no zone moves and no horizontal bar shows.
- At 60, 80 and 100 percent width the labels read and nothing is cut without a hover.
- `herdr-app check` passes on the mod folder.
