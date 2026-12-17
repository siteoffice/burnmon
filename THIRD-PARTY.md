# Third-party tools

Rules of this file:

- Nothing in this table is copied into the repo. Each tool is installed from its own source.
- A tool gets a row only when a ZND part really uses it. The run checks each row against the repo.
- The "Used by" column names catalog ids or repo folders. So a removed part shows which rows can go.

Direct Go modules only. The sixteen indirect modules are listed with their hashes in `go.sum`.
Each licence was read at its source, in the local Go module cache, in the Go install folder
or in the Herdr app install folder on this laptop. No web page was read.

| Tool | What it does for us | Used by | Installed from | Licence | Read on |
|---|---|---|---|---|---|
| fsnotify | Watches files for change (builds that do not run on Windows) | cmd/burnmon, cmd/burnmon-dev | Go module, fetched by the Go build | BSD-3-Clause | 2026-12-01, LICENSE file of v1.10.1 |
| Go binding for WebView2 | Draws the window on Windows | cmd/burnmon, cmd/burnmon-dev, cmd/controlcentre | Go module | MIT | 2026-12-01, LICENSE file |
| gopsutil | Reads process and machine data | cmd/burnmon-dev, cmd/burnmon-cli | Go module | BSD-3-Clause | 2026-12-01, LICENSE file of v4.26.7 |
| Go binding for webview | Draws the window on the Mac | cmd/burnmon, cmd/burnmon-dev, cmd/controlcentre | Go module | MIT | 2026-12-01, LICENSE file |
| Go x/sys | System calls on Windows and the Mac | all programs under cmd | Go module | BSD-3-Clause | 2026-12-01, LICENSE file of v0.47.0 |
| SQLite in pure Go | Reads and stores session data | all programs under cmd | Go module | BSD-3-Clause, with a public domain SQLite notice and an MIT notice for one extension | 2026-12-01, LICENSE, LICENSE-SQLITE and LICENSE-SQLITE_VEC files |
| Go toolchain | Builds the programs | build only | go.dev download | BSD-3-Clause | 2026-12-01, LICENSE file of the Go install folder |
| Herdr app | Hosts the layout and the mods | herdr-app folder | Its own release page | Apache-2.0 | 2026-12-01, LICENSE file in its install folder on this laptop |
| Chrome DevTools MCP 1.16.0 | Lets a Claude Code session drive the Browser panel page; `znd browser mcp` starts it from the npm package, fetched once into %LOCALAPPDATA%\ZND\browser\mcp | cmd/znd, herdr-app/mods/browser | npm package chrome-devtools-mcp, fixed version, fetched by znd at first use | Apache-2.0 | 2026-12-16, LICENSE and package.json of the 1.16.0 npm package |
| Kenney Space Kit 2.0 (sprites) | Desk, agent and floor pictures of the Station view, cut out of the atlas of BurnMon Dev by tools/station_atlas/cut_station_sprites.py | herdr-app/mods/station | kenney.nl asset download | CC0 | 2026-12-06, KENNEY_SPACE_KIT_LICENSE.txt in tools/station_atlas |
| Kenney Factory Kit 3.0 (sprites) | Screen and crate pictures of the scene site, cut out of the atlas of BurnMon Dev by tools/station_atlas/draw_scene_site.py | herdr-app/scenes/site | kenney.nl asset download | CC0 | 2026-12-06, KENNEY_FACTORY_KIT_LICENSE.txt in tools/station_atlas |
| Kenney Car Kit 3.1 (sprites) | Cone picture of the scene site, cut out of the atlas of BurnMon Dev by tools/station_atlas/draw_scene_site.py | herdr-app/scenes/site | kenney.nl asset download | CC0 | 2026-12-06, KENNEY_CAR_KIT_LICENSE.txt in tools/station_atlas |

## Skills from elsewhere

Public skills that a ZND part uses. None today. The table stays, so the first one has a place.

| Tool | What it does for us | Used by | Installed from | Licence | Read on |
|---|---|---|---|---|---|
