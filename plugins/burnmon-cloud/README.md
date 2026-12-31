# BurnMon cloud

Counts the tokens of Cowork sessions that run in Anthropic's cloud, for
[BurnMon](https://github.com/siteoffice/burnmon), the local token and cost monitor.

Version 2.3.1 is a mod. It runs in Cowork (Cloud) when the plugin is published to your Claude organization (measured
2026-12-16). Added as a personal plugin only, its hooks do not run there, so it does nothing yet on Pro and Max.

## What it does

- Only inside a Cowork (Cloud) session (`CLAUDE_CODE_ENTRYPOINT` is `remote_cowork`). Anywhere
  else, for example in Claude Code on your laptop, every hook only passes the event on.
- Per model request, main or subagent, it keeps one row: time, session id, request and message
  ids, model, input, output, cache write (with its one hour part) and cache read tokens. No prompts, no answers, no tool
  input, no paths. The ids are read from the session's own transcript so BurnMon counts a request
  once, also when it reads the same session another way.
- It keeps the rows in `/mnt/user-data/outputs/burnmon-cloud-<session>.jsonl` and sends them out at the end of each turn,
  one of two ways:
  - **Desktop copy (default).** About 10 seconds after the turn the Claude app copies the file to
    `~/.burnmon/cloud/mod-<session>.jsonl` on your computer (`remote-devices`, `device_commit_files`). Not yet tested
    from a mod in a real cloud session.
  - **Your own Dropbox.** Used when the Dropbox connector is on and the folder `/burnmon/cloud` exists in your Dropbox. Each
    turn becomes one small file there, and a turn longer than two minutes sends one about every two minutes. For people whose Claude app is signed in to another account.
- No server of ours, no telemetry. A failing step never stops your session; the rows then stay in the
  session's outputs folder, and the last failure stands as one line (time and step) in
  `burnmon-cloud-<session>-fault.txt` next to them.

## Set up

1. Install BurnMon. Create the folder `~/.burnmon/cloud` if it is not there.
2. Publish this plugin to your Claude organization.
3. Desktop copy: connect the folder `~/.burnmon` to the cloud sessions you want counted. In a Cowork Project, add it once
   to the Project's folders. The Claude app must be open and signed in to the same account.
4. Dropbox instead: add the Dropbox connector, make the folder `burnmon\cloud` in your Dropbox, and link the `.burnmon`
   folder next to `burnmon.exe` to `Dropbox\burnmon`. BurnMon needs no setting. Link `.burnmon`, not `cloud`: BurnMon does not
   follow a link placed at `cloud` itself.

   ```powershell
   # runs in: PowerShell, in the folder of burnmon.exe, when it has no .burnmon folder yet
   New-Item -ItemType Junction -Path .\.burnmon -Target "$HOME\Dropbox\burnmon"
   ```

## What it does not count

Only sessions of an account whose organization has this plugin are counted. A cloud session under another Claude
account, also one started in the same Claude app, sends nothing.

## Licence

MIT, see `LICENSE`.
