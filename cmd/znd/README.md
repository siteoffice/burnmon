# znd

One program for Windows and Mac. It answers a Foreman spec gate, runs a git recipe,
updates mod folders and writes audit lines. It makes no network call and starts no shell. One exception:
`znd browser` talks to 127.0.0.1 only, and `znd browser mcp` can fetch the fixed npm package
chrome-devtools-mcp 1.16.0 once.

Every acting command takes exactly one of `--dry-run` (print, change nothing) or `--yes`
(act). A button press equals `--yes`. Every act writes a start line and a result line to
`controls-audit.ndjson` next to the BurnMon store file. No start line, nothing runs.

**Confirm what you saw.** A dry run gives the hash of its plan in the line `# plan <hash>`. `answer`
and `git` print it as the last line on stdout, the other commands on stderr. `answer`, `git land` and
`git tag` need `--seen <hash>` next to `--yes`: without it exit 2, "update the mods". The other acting
commands take it when it is given. A plan that changed gives exit 3, runs nothing and is logged.
(`browser preview` has its own `--seen`, the hash in its plan JSON.)

**Who may approve.** `answer` refuses an agent or a script (exit 5, logged). `git land` and `git tag` from an agent,
or from a script (caller not known and no console on standard input), need the owner's ship verdict for
exactly that commit. No record of verdicts exists yet, so they are refused. A press in a window, in
Herdr or in a terminal is the verdict. The terminal of VS Code is not: an agent works there too, so it
reads as "not known", and `answer`, `git land` and `git tag` are refused there.

**Long work reports back.** `git land`, `run start` and `run quick` with `--yes` start a worker
(`znd act worker`) and print `# act <n>` within two seconds. The worker does the command, writes both
audit lines and keeps the state in `act\<n>.json` next to the log. `znd act status <n> --json` reads it:
`waiting for checks`, `merging` (a land), `running` (a run), then `done` or `failed` with the reason.
When the engine says checks run, `waiting for checks` stays until the end. A worker that is gone reads
as `failed`. On Windows the engine of a land ends with its worker; look at the pull request all the same.
One land at a time per repo. A state file is never run: the worker takes its job from the
`znd` that starts it, and refuses anything else. In a window that ends its child programs, and off
Windows, there is no worker and the command runs in the call itself.

## Commands

    znd answer <gate-wait-id> approve|send-back (--dry-run | --yes --seen <hash>)
    znd git save|share|land|tag|sync --cwd <repo> [recipe flags] (--dry-run | --yes [--seen <hash>])
    znd act status <number> --json
    znd audit --control <name> --target <text> --exit <code>
    znd waits [--json] [-foreman <dir>] [-config <file>] [-snapshot <file>]
    znd live [--json] [-config <file>]
    znd settings show --json
    znd settings set <key> <value> (--dry-run | --yes)
    znd meter write
    znd browser status --json
    znd browser start|stop (--dry-run | --yes)
    znd browser preview --folder <worktree> [--config <name> | --url <address>] (--dry-run | --yes --seen <hash>)
    znd browser preview-stop --folder <worktree> (--dry-run | --yes)
    znd browser mcp
    znd meter install [--claude-settings <file>] (--dry-run | --yes)
    znd meter uninstall [--claude-settings <file>] (--dry-run | --yes)
    znd --version

- `waits`: read command, text or `--json` (`-json` too): `wait_items`, `wait_counts`, `next_move`, `outcome_items` (Foreman).
- `live`: read command. One collect pass (updates the BurnMon store), then the live document plus
  `schema_version`, `written_at`, `tick_seconds`, `burn` and `burn_units`.
- Neither takes `--dry-run` or `--yes` (exit 2) or writes an audit line. `burnmon-cli` has both as aliases.
- `answer`: spec gates only. The accept gate stays with the owner.
- `git`: the five recipes of snip.py v0.7.0. Flags: `--message`, `--body`, `--co-author`, `--files <f>...`,
  `--tag`, `--subject`, `--expect`, `--runs-in`, `--needs`. The dry run adds `# runs N of M:` lines with the
  exact argv that `--yes` runs (for `land`, the resolved python path, not `py -3`).
- `git save`: the commit takes the files of `--files` only; what else is staged stays staged. A name that
  starts with a colon is refused, and so are a folder and a name with `*` or `?`. git takes no such commit while a merge is being finished.
- `audit`: control name `[a-z_]{1,32}`, target cut to 200 characters. It runs nothing: no dry run.
- `settings`: `show` reads only (exit 5 on a `znd.json` that is not JSON). `set` changes one key
  of the `znd.json` znd reads, keeps the rest, and keeps the old file as `znd.json.prev`.
- `meter write`: the status line command of Claude Code. It reads the status line JSON on standard input,
  writes `<BurnMon data folder>\meter\<session_id>.json` (11 fields, through a temp file and a rename, no prompt
  text and no transcript path), prints `ctx 42% | 5h 49% | week 24%` and always exits 0. A command in the key
  `meter_chain` of `znd.json` runs after the write (bound 5 s, no shell) and its output is printed instead; on a
  failure, a timeout or empty output the own line is printed. `znd live --json` and the snapshot file carry the
  block `meter`.
- `browser`: one headless Chrome (never Edge) on 127.0.0.1, own profile in `%LOCALAPPDATA%\ZND\browser`, held with
  its supervisor in one Windows job. `status --json` reads only (schema 1: state off, starting, live or failed, port,
  memory, sessions, windows). `start` and `stop` act (exit 5 when Chrome is missing or the profile holds an account;
  one audit line, control `browser.start` or `browser.stop`). The browser stops by itself after 30 minutes with no
  attached page, or 2 minutes with no herdr-app process. `mcp` runs chrome-devtools-mcp 1.16.0 with node, with the
  privacy flags, against the profile folder; it fetches the package once with npm-cli.js (no cmd.exe). The hidden
  `serve` is the supervisor that `start` launches; it writes its own audit line before Chrome starts.
- `browser preview`: starts the dev server of `.claude\launch.json` and opens its page. `--dry-run` prints a plan:
  `argv`, `cwd`, `address`, `env_names`, `scripts` (the package.json lines that run), `warnings` and `last_start` (who
  confirmed the preview that runs there now). `--yes` needs the `hash` of that plan. A change of `launch.json` or of a
  script gives exit 3. The supervisor writes a start line with the confirmer in `via` before the server starts. The
  server gets a base list of the environment plus `env` of `launch.json`. `program` outside the worktree is refused.
  In `status`, `server.warning` is set when the server listens beyond 127.0.0.1.
- `meter install` / `meter uninstall`: acting commands for the hand of the owner, never run by a panel. They edit
  `statusLine` in `settings.json` of `CLAUDE_CONFIG_DIR`, else of `~\.claude` (or the file of `--claude-settings`): install moves a command that was
  there to `meter_chain`, uninstall puts it back. The old file is kept as `settings.json.prev`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | done, or the dry run printed |
| 1 | a step failed (git line, update step, audit write) |
| 2 | usage error, bad `znd.json`, or a recipe that refuses its input |
| 3 | the plan changed since its dry run; `answer`: the gate changed or was already decided |
| 4 | `answer`: the verdict is not valid. `settings set`: the value is not allowed |
| 5 | refused: a precondition is not met, with the reason on stderr |

## What it needs

In `burnmon.json`: `foreman_root` for `answer`, `groundwork_engine` (full path of
`git_flow.py`) for `git land`. `answer` also needs python on PATH (`python3` first on
a Mac) and BurnMon or BurnMon Dev open, unless `znd.json` says otherwise.

`znd.json`, next to the `znd` exe or in the BurnMon data folder, for example
`{ "gate_without_snapshot": "refuse" }`. The settings are listed by `znd settings show`.

- `refuse` (default): with no current snapshot, `answer` refuses.
- `foreman_read`: with no current snapshot, `answer` decides from a fresh Foreman read.
  A current snapshot is never overruled. Audit lines carry `"via":"foreman_read"`. Other value: exit 2.
