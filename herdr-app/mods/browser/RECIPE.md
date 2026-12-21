# Recipe: browser (the Browser panel)

Rebuild this mod from this recipe when a new Herdr version breaks it. Format: C:\ZND\50_projects\burnmon\herdr-app\RECIPE_FORMAT.md.
Spec: C:\ZND\10_holding\05_docs\superpowers\specs\2026-12-15-herdr-panel-live-browser.md.

## 1. What you see

Three parts that keep their size (rule 6), on the grid of rule 21. Part one of the mod is what you see: the head row,
the page and the foot strip. The page is the one focus (rule 8). No part scrolls the page (rule 1).

- Head row: Back in its fixed place (full view only, rule 14), the worktree name, the address, and one state word:
  off, starting, live, paused or failed. The name and the address are cut with an ellipsis and show the whole text on
  hover (rule 12). The state word is never cut. When the laptop is busy the state word is followed by "slow, laptop busy".
- The page: the live picture, as large as the part allows, in its own proportions. A page is drawn at the width of the
  part, at least 900 wide, and scaled down when the part is narrower.
- Foot strip: Start preview, Reload and Stop, then who drives ("a session is attached" or "only you"), memory and age
  (rule 17). In the full view also Stop all, and the list of worktrees with a page on the left, where one click picks the
  worktree (rule 13) and the dense rows keep their size (rule 7).
- Confirm strip: while a command waits for Confirm, the foot strip shows the exact command, the folder and the address
  of the dry run, then Confirm and Cancel. With several configurations in launch.json it shows a short choice first.

Empty state: "No browser runs. Start preview opens the build of <worktree>." Without `.claude\launch.json`: "This
worktree has no .claude\launch.json, so there is no preview to start", with an address field in its place.
Error state (rule 20): "Chrome not found", "znd not found; install it from the catalog", or the first error line of the
dev server. While the first read runs the panel says "reading the browser state" and shows grid rows, no spinner.

## 2. How it behaves

A click, a double click, a right click, the wheel, a move and keys go to the page when the picture has the focus. Esc
twice gives the keyboard back to Herdr. Positions are scaled from the picture to the page. A double click opens as in
the page (rule 13). Redraw: one per new frame file, at most the limit of the Settings row `browser_fps` (5, 15 or max,
default 15). On a busy laptop the limit drops to 5 and the panel says "slow, laptop busy"; it goes back by itself after
10 s of calm. The stream closes when the panel or Herdr is hidden. The last 4 frame files stay and older ones are
deleted, each frame has a new file name, and all files go at Stop. Status is read when the panel opens, after each act,
and every 10 s while it shows.

Every acting button runs the dry run first and shows it in the confirm strip. Confirm runs the command with --yes.

| Button | Program subcommand | Confirm text | Audit line |
|---|---|---|---|
| Start preview | znd browser preview --folder <worktree> | the argument list of launch.json, the package.json script, the folder, the address, the env names, each warning, who started the preview that runs now | control browser.preview, target the worktree, exit code |
| Open address | znd browser preview --folder <worktree> --url <address> | the address and "opens a page only and starts no server" | control browser.preview |
| Stop | znd browser preview-stop --folder <worktree> | "ends the dev server and the page of <worktree>" | control browser.preview-stop |
| Stop all (full view) | znd browser stop | "ends the browser, every dev server and every page" | control browser.stop |
| Start browser | znd browser start | the dry run line of znd browser start | control browser.start |

Reload sends Page.reload to the page and acts on the page only: no command, no audit line.

runs: znd browser status --json, znd browser start, znd browser stop, znd browser preview, znd browser preview-stop
acts: yes

## 3. Built from

Files:
- The output of `znd browser status --json` (owner: znd, read each 10 s while a view shows).
- `herdr-app\tokens\znd.json` (owner: ZND, tokens, layout and fonts) and `herdr-app\mods\browser\rules.json` (owner: this mod).
- The frame files the mod writes itself: `data\browser\<start>_<n>.jpg` in the Herdr home, at most 4 at a time.

Host calls: `exec`, `readTextFile`, `fetch` is not used, the `websocket` module to 127.0.0.1 only, `writeFile`, `unlink` and
`mkdir` of `fs/promises`, `image`, `spaces`, `focused`, `window`, `settings`, `run`.

Herdr facts:
- A stream of frames, a file per frame, a new name per frame and a WebSocket to Chrome: MEASURED (B50.1, C:\ZND\10_holding\02_roadmap\lane_a\live_browser_contract.md section 8).
- Mouse, wheel and key events with a position inside the element: DOCUMENTED in gpui-kit.d.ts (row L3 waits for Wilco's real click).
- Click and typing into the page from outside: MEASURED (spec, research answer 1).
- The late-frame limit of 500 ms for 3 s and the return after 10 s under 250 ms: MEASURED lateness of 118 to 672 ms in B50.1, the limit values are chosen by lane A, for the gate.
- The Settings row `browser_fps`: built (B52.2, commit f54ff6d); the Settings page shows it.

## 4. Watch out

- The picture is about 150 ms behind, so fast dragging feels slow.
- A page that moves all the time costs processor time while the panel shows.
- Video, sound, file pickers, print and browser dialogs do not show in the picture.
- A page that closes itself: the panel says so and offers Start preview.
- With a blank page Chrome makes one outside call that is left on: www.gstatic.com/ohttp_gateway/hpke_public_keys, the key for
  the check of dangerous sites. Two calls to www.google.com are switched off by feature name (the AI mode of the address
  bar, and the early connection to the search engine), and ten background hosts are blocked by name. Measure it again after
  a new Chrome version: TestRealChromeBlankPageStaysQuiet with ZND_BROWSER_STRICT=1.
- A dev server that listens beyond 127.0.0.1 shows a warning in the foot strip. It is not stopped.
- A session without the MCP entry cannot drive the page; after a restart of the browser a running session must reconnect its server.
- Chrome cannot refuse another program of the same user on the port: the port is on 127.0.0.1 only, picked fresh at each start.
- No znd on the PATH of Herdr: the panel says "znd not found; install it from the catalog".
- A frame file cannot be written: the panel says "the picture stopped" with the first line of the error.
- Two worktrees in one folder tree: the longest matching worktree folder wins.
- A file written into the folder of the mod makes Herdr reload it; the mod writes only under `data\browser`.

## 5. Done when

- `herdr-app check C:\ZND\50_projects\burnmon\herdr-app\mods\browser` passes (Windows and Mac).
- `herdr-app check C:\ZND\50_projects\burnmon\herdr-app\mods\next-move` passes with the Browser rail entry.
- The preview of one real worktree shows live. A click by Wilco and a click by a session both change the page.
- Two worktrees show two pages. After Stop all no Chrome of this profile, no dev server and no frame file is left.
