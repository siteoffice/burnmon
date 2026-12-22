![Glim, the lamp of BurnMon Dev, plays a 48 second demo loop](assets/glim/glim-demo.svg)

# BurnMon

BurnMon is a vendor-agnostic token and cost monitor for your own AI coding sessions. It reads the
transcripts your tools already write on this machine, so it needs no API key, no network and no account.
BurnMon itself makes no network call. With Read Cowork (Cloud) sessions on, it starts your own Claude Code CLI,
which goes online as you (`cmd\burnmon\README.md`, section Cowork (Cloud) sessions).

BurnMon is the successor of [claudecost](https://github.com/siteoffice/claudecost), renamed and extended
from v0.2 onward. Repo: [siteoffice/burnmon](https://github.com/siteoffice/burnmon). Current release:
`v0.7.0`.

## Goals and benefits

- One place for the tokens and cost of the coding tools you use, read from your own disk.
- You see which session waits on you.
- The trade-offs: costs are API list price equivalents, not your bill. The programs are not signed.

## Which app do I open?

| App | Open it for | Read |
|---|---|---|
| **BurnMon** (`burnmon.exe`) | history: tokens and cost per day, vendor, project and client, with its live Now page for a glance | `cmd\burnmon\README.md` |
| **BurnMon Dev** (`burnmon-dev.exe`) | the last 30 minutes and acting now: Waits on you and the agent map | `cmd\burnmon-dev\README.md` |
| **The lamp** (`burnmon-dev.exe lamp`) | a slim ticker at the top edge of the screen with Glim hanging under it, that shows when an agent waits on you, and nothing else; drag it to another monitor, grab Glim, close it with a right-click (Windows; on a Mac the lamp was seen running in the Mac check of 2026-11-22, macOS 27.2.1, Apple silicon; drag, grab and close were not tried there) | `cmd\burnmon-dev\README.md` |
| **Control Centre** (`controlcentre.exe`) | steering: the units, files, plan and boards under one root, gate decisions, Stop, comments, a Git overview | `cmd\controlcentre\README.md` |
| **CLI** (`burnmon-cli.exe`) | scripts, exports and merges | `cmd\burnmon-cli\README.md` |

Settings live in `burnmon.json`, next to the exe or else in `%LOCALAPPDATA%\burnmon\burnmon.json`; see `cmd\burnmon\README.md`, section 5.

The Claude desktop app can show your other Claude Code sessions that run in the app, up to the 20 most recent. It cannot see sessions you started in a terminal or in VS Code, and it cannot see other coding tools at all. BurnMon Dev reads every Claude Code, Codex and Copilot session on this machine, wherever it runs, and shows which ones are waiting on you.

## Screenshots

![BurnMon Now page: live burn chart, session cards and vendor strip](assets/screenshots/now-page.png)

<img src="assets/screenshots/dev-station.png" alt="BurnMon Dev station view with system panels" width="560">

Both screenshots were committed on 2026-10-07, so they are older than `v0.7.0` and do not show Waits on you, Outcomes,
the controls or the Herdr cockpit. New screenshots are not made yet.

## Install and build

The `v0.7.0` Mac builds are built, not tested.

Each tagged release attaches one zip per system that you can start at once, a second Windows zip with the Herdr cockpit,
and the bare `burnmon` and `burnmon-cli` files for macOS and Linux (browser mode). Each zip holds a `README-FIRST.txt`.

- macOS: `burnmon-<tag>-macos-arm64.zip` (Apple silicon) and `burnmon-<tag>-macos-amd64.zip` (Intel) hold
  `BurnMon.app`, `BurnMon Dev.app`, `Control Centre.app`, `burnmon-cli` and `burnmon.example.json`. Unzip, run
  `xattr -dr com.apple.quarantine` on the unzipped folder in Terminal, then double-click an app. The apps are
  unsigned in this release; without the `xattr` line macOS blocks them. Signing follows.
- Windows: `burnmon-<tag>-windows-amd64.zip` holds the four exes and `burnmon.example.json`. Unzip and
  double-click. The exes are unsigned; what Windows shows for them on a fresh download is not tested.
- Herdr cockpit, Windows: `herdr-cockpit-<tag>-windows-amd64.zip` holds the layout, the panels, `znd.exe` and `install.ps1`.
  Its `README-FIRST.txt` says how to install it. The Herdr app itself is not in the zip.
- Linux: no window app; the bare files run in browser mode.

To build it yourself: `.\build.ps1` from `C:\ZND\50_projects\burnmon` builds the four Windows exes and `znd.exe`.
`build.ps1` does not copy `znd.exe`: copy it by hand to `%LOCALAPPDATA%\Programs\znd`, the folder on your PATH.
`bash scripts/package.sh <tag>` on a Mac builds the macOS zip. Details are in each README, section 3.

## Herdr cockpit

New in `v0.7.0`: a layout, 14 mods, eight skins and 22 world scenes for the [Herdr](https://herdr.dev) app, a Browser
panel that shows the live page of your worktree, and `znd.exe`, the program the mods run (`cmd\znd\README.md`).
Install it from the Herdr cockpit zip of a release; the zip's `README-FIRST.txt` has the steps.

- You need the Herdr app for Windows (built and used with 0.1.21); it is a program of its own and not in the zip.
- Several panels need the numbers of BurnMon Dev. The Browser panel needs Google Chrome; previews also need Node.js.
- The panels Plan, Hub pass and Run read planning files that ZND itself uses. Without them they have nothing to show.
- Windows: tested. Mac: built, not tested.
- Academy: coming (January 2027).
- What is fixed and what is known and not fixed: `CHANGELOG.md`.

## The first ten minutes

1. Download the zip for your system from the [releases page](https://github.com/siteoffice/burnmon/releases) and unzip it.
2. Start BurnMon. It reads the transcripts already on your disk.
3. Look at the Now page, then at the cost per day and per project.
4. Start BurnMon Dev next to an agent session to see when it waits on you.

## Roadmap, known limits

- Next and not planned: `cmd\burnmon\README.md`, section 7. Priorities: `02_roadmap\roadmap.md`.
- OpenAI charges more for a prompt over 272,000 input tokens. BurnMon uses the short rate, so it counts such a request
  too low.
- Linux has browser mode only and is untested on real hardware.
- The Herdr cockpit and the preview browser have more limits: `CHANGELOG.md`, v0.7.0, Known limits.

## More

- Status now: `STATUS.md`. Priorities: `02_roadmap\roadmap.md`. Dates: `DEADLINES.md`.
- The wait contract other tools read (Groundwork's Fleet): `docs\snapshot_schema.md`.
- Bugs and ideas: https://github.com/siteoffice/burnmon/issues. I read every issue within two working days.
  Security problems: mail info@zerononsense.dev. Licence: see `LICENSE`.
