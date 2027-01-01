# BurnMon snapshot file, schema version 1 (frozen)

`burnmon.exe` or `burnmon-dev.exe`, whichever holds the writer lock, rewrites one JSON file every tick (5 seconds):

    %USERPROFILE%\.burnmon\snapshot.json

It writes a temp file in the same folder, then renames it over the old one, so a reader
sees the old file or the new one, never half of one. The file is read-only data for other
tools (the Fleet mod). No port, no model call, no tokens. Code: `internal\snapshot\snapshot.go`.
Example: `testdata\snapshot_example.json`.

## Is BurnMon running

The file is stale when `written_at` is older than three ticks (`3 * tick_seconds`). A stale
or missing file means BurnMon is not running. Say that plainly, do not show old numbers as
current.

## Who writes the file

One process writes at a time. The writer holds an OS file lock on
`%USERPROFILE%\.burnmon\snapshot.lock`, next to `snapshot.json`. The OS drops the lock the
moment the owner dies, so a dead owner never blocks. The lock file text is a diagnosis
note, never the proof of liveness: JSON with `pid`, `exe` (`burnmon.exe` or
`burnmon-dev.exe`) and `since` (RFC3339 UTC). A process that does not hold the lock tries
to take it at every tick, so when the owner exits the other one takes over at the next
tick. Code: `internal\snapshotwriter\lock.go`.

## Compatibility rule

Version 1 is frozen. Later rows (R6 added `nodes[]` and `edges[]`, R9 added `wait_items[]` and
`outcome_items[]`, R10 added `agent_sessions[]`, B8 added `agent_view`) add new top-level fields only. They never rename, remove or retype a version 1 field. Readers ignore fields they do
not know. A change that breaks a reader bumps `schema_version`.

## Fields

Every list is always an array, never null. Times are RFC3339 UTC. Every item carries its
`source` (`store` for BurnMon's own store, `sysmon` for the process sampler, for graph
items the graph's own sources, for wait and outcome items `foreman`, `agent_view` or the source
of the graph edge they come from) and its `age_seconds`. `agent_sessions[]` items carry neither.

| Field | Meaning |
|---|---|
| `schema_version` | 1 |
| `written_at` | when this tick was written |
| `tick_seconds` | the write interval |
| `sources[]` | `name`, `ok`, `read_at`, `error` (only when not ok). One entry per input: `store`, `sysmon`, and the graph's sources, and `agent_view` when it is on (see "More sources"). A failing source is reported here and the file is still written |
| `sessions[]` | running sessions and subagents, flat. See below |
| `agent_counts` | the one agent count: how many sessions are open, and their states. See "The agent count" |
| `open_sessions[]` | one row per open session, also one silent for longer than `sessions[]` reaches. See "The agent count" |
| `session_counts` | replaced by `agent_counts`, kept for older readers: `running` (a turn inside the running window) and `open` (a list row that is not `ended`). It asks no process |
| `burn` | token rate over the last 5 minutes, all sessions |
| `processes[]` | per harness: `harness`, `cpu_pct`, `mem_mb`, `io_bps`, `source`, `age_seconds` |
| `waits_on_you[]` | open sessions whose turn ended and who wait for a person: `vendor`, `session_id`, `project`, `since`, `waiting_seconds`, `source`, `age_seconds` |
| `wait_items[]` | items that wait on the person (added in R9, still version 1). See "Waits and outcomes" |
| `outcome_items[]` | items finished or failed in the last 24 hours (added in R9, still version 1). See "Waits and outcomes" |
| `wait_counts` | the count of `wait_items[]` per `group`: `blocked`, `your_turn`, `done`. See "The wait contract" |
| `next_move` | the `id` of the next move, or null when nothing waits (added in run B2, still version 1). See "The wait contract" |
| `burn_units[]` | `sessions[]` rolled up per project folder (added in run B4, still version 1). See "burn_units[]" |
| `burn_units_total` | the sum of `burn_units[]`: `tokens`, `cost`, `no_price` (added in run RP, still version 1). See "burn_units[]" |
| `burn_spark` | the 5 hour token series per session, for the Burn sparklines; left out when the writer read no events for it (added in run B43, still version 1). See "Burn sparkline data" |
| `meter` | plan limits and context fill from `znd meter write`; left out without a file (added in run B24, still version 1). See "Session meter" |
| `git_repos[]` | removed in run B26. The repo list is `znd git list --json`. See "Git repos" |
| `agent_sessions[]` | the last agent view poll (added in R10, still version 1). See "Agent sessions" |
| `agent_view` | the writer's agent view state (added in B8, still version 1). See "Agent view state" |

### The agent count: agent_counts and open_sessions[] (still version 1)

One function decides how many agents there are: `internal\agentcount\agentcount.go`. No page and no
Herdr mod counts sessions itself. A reader that finds no `agent_counts` has a file of an older BurnMon:
it says that the count needs a newer BurnMon and does not count.

- **Open session**: a top-level session whose process is alive. For Claude Code a file in
  `%USERPROFILE%\.claude\sessions` names the session, and its process id and process start time match a
  running process. A tool with no such file (Codex, Copilot, Hermes, Cowork) counts as open for the
  running window (10 minutes) after its last turn, and is `estimated`. The same rule holds for Claude
  Code in a tick where the files or the process walk could not be read.
- **State** of an open session, one of three: `blocked` (it asks a question or a permission),
  `your_turn` (its turn ended) or `working` (everything else). It is the graph's `wait` value.
- **Ended**: not open, with a turn in the last 30 minutes. An unattended run (`claude -p`) whose turn
  ended is ended.
- **Active subagent**: it works for an open session, its last turn is inside the running window and its
  stage is not `waiting` or `dormant`. It is never part of a session count.

`agent_counts` has `open`, `working`, `your_turn`, `blocked`, `ended_30min`, `subagents` and `estimated`
(how many of `open` are estimated). `working` + `your_turn` + `blocked` is always `open`.

`open_sessions[]` has one row per open session, so its length is `agent_counts.open`: blocked first, then
your turn, then working. A row has the fields of `sessions_list[]`. `sessions[]` and `sessions_list[]` keep
their meaning (a turn inside the running window, a turn in the last 30 minutes), which is why an open session
that was silent for longer is in this list and not in those. `last_turn` is empty for a session with no turn yet.

Every row of `sessions_list[]` and `open_sessions[]` also has `agent_state` (`working`, `your_turn`,
`blocked` or `ended`), `open`, `estimated` and `pid` (each left out when false or unknown). `state` keeps its
old values and meaning. A row with `parent_id` is a subagent whose session is in no list; it is never counted.

`project` is the folder of the first stored event of a session, for its whole life, also when the session
changes folder. A subagent has the project of its session. This holds for every live list, not for History.

### sessions[]

`vendor`, `agent`, `id`, `parent_id` (subagents only), `project`, `model`, `state`,
`state_since`, `tokens` (whole session), `cost`, `last_activity`, `source`, `age_seconds`
(seconds since `last_activity`). `project` is the last folder name of the working folder, never
the full folder (run RP, privacy). `znd live --json` cuts `sessions[].project` and `chart_projects`
the same way.

Added, still version 1: `open` (the agent count calls this session open; always false for a subagent),
`active` (a subagent that works for an open session; left out when false), `estimated` and `pid` (left out
when false or unknown).

`state` is one of the Station stages: `arriving`, `reading`, `fetching`, `planning`,
`coding`, `running`, `thinking`, `delegating`, `waiting`, `dormant`, `compacting`. It is
inferred from tool calls and silence, never observed (see `internal\stage\stage.go`).
`waiting` means the turn ended and the person is up.

### burn_units[]

Added in run B4, still version 1. One item per project folder, built by one function
(`internal\snapshot\burn_units.go`), so no screen adds sessions up itself. The unit is the
last folder name of the session's `project`, and a session with no project goes to the unit
`unknown`. Fields: `project`, `session_count` (the length of `sessions[]`), `tokens` and `cost`
(the last 30 minutes from the chart buckets, not lifetime totals; cost has the same shape and label as
below), `last_activity` (the newest), `state`, `source`, `age_seconds` (seconds since
`last_activity`). `state` is the one with the highest attention among the unit's sessions:
`waiting` first, then the stages in the order listed above, `dormant` last. Items sort by `tokens`
descending, then by `project`. Subagents count as sessions in `session_count`, so no screen shows it any more.
`znd live --json` prints the same field.

Added, still version 1: `open_count`, `ended_count`, `subagent_count` and `estimated_count` (left out at 0), the agent count per unit. The
open counts of all units add up to `agent_counts.open`.

`burn_units[]` may carry `no_price` (bool, omitted when false). It is true when a session of the
unit has a model with no rate in the price book. The cost of such a unit, session or run leaves those calls
out. A reader shows the money with the note that part has no price, or the note alone, and never 0.00.

`burn_units[].sessions[]` (added in run B29, still version 1) is the list behind the row, built in the
same pass, never null. One item per session: every live session of the unit (a subagent is its own item),
also one with no turn in the last 30 minutes (0 tokens), every session with a chart turn in the window, and every open session.
`session_count` is the length of the list. Item fields: `id`, `vendor`, `agent`, `model`, `state`
(`dormant` for a session that is only a list row or only in the chart), `tokens` and `cost` (the last 30 minutes, from the same
chart buckets as the row, so the items add up to the row), `tokens_since_start` and `cost_since_start` (the
lifetime figures of the live session or list row, absent for a session only the chart knows) and `no_price`
(omitted when false) and `live` (true for a session of the live list, also a silent one; omitted when false;
added in run B32, still version 1), `open`, `active`, `estimated` and `parent_id` (the agent count, as in
`sessions[]`). `state` follows the agent count here: `dormant` for a closed session and
its subagents, `waiting` for an open one that is blocked or your turn, never those two for a working one. `vendor`, `agent` and `model` are empty for a session only the chart knows. Items sort by `tokens` descending, then by `id`. `znd live --json` prints it too.

`burn_units_total` (added in run RP, still version 1) is the sum of every item of `burn_units[]`,
written by the same function (`BurnUnitsTotal`): `tokens`, `cost` (same shape as below, the label is
there also with no units) and `no_price` (true when any unit has it, omitted when false). A reader
shows this field and adds nothing up itself. `znd live --json` prints it too.

### cost

`{ "usd", "eur", "label" }`. The label is always `API price equivalent`: what the tokens would
cost at API list price, not what anyone was billed. `eur` is `usd` times the configured rate
(`fx_usd_eur`, default 0.92). Show tokens first, then plan limits, then this figure.

### burn

`tokens_last_5min`, `tokens_per_minute`, `cost` (last 5 minutes, same shape as above),
`source`, `age_seconds` (seconds since the store was read).

## Relation graph: nodes[] and edges[] (added in R6, still version 1)

Two arrays added under the compatibility rule above: new top-level fields only, so
`schema_version` stays 1. Both are always arrays. Code: `internal\graph\graph.go`.

The graph shows the running work on this device: which harness runs which session, which
subagents a session spawned, which processes it started, which MCP servers it uses and which
ports they listen on, which repo, worktree and branch it works in, which Foreman sprint or flow
it works for, and who waits on you. It is the live graph only. History is in BurnMon's store
(`burnmon-cli graph -since 24h`), so it outlives deleted session files.

### nodes[]

`id`, `kind`, `label`, `vendor` (sessions only), `attrs` (an object of strings, kind
specific), `source`, `age_seconds`.

| kind | id | notes |
|---|---|---|
| `device` | `device:local` | label `This PC`; no host name |
| `harness` | `harness:<name>` | `claude`, `claude-desktop`, `codex`, `copilot-cli`, `copilot-vscode`, `hermes`, `cowork-cloud` |
| `session` | `session:<vendor>:<id>` | `<id>` is `sessions[].id`; attrs `agent`, `state`, and `tool` while the session runs one (the tool's name only, never its arguments; an MCP tool's name carries its server's name, so a reader that shows it should not show it as is) |
| `subagent` | `session:<vendor>:<id>` | attrs `agent_type`, `model` when the harness records them, and `active` (`true` or `false`, see "The agent count"). A `session` node has `open` in the same way |
| `process` | `process:<pid>:<start time>` | label is the image name; attrs `pid`, `harness`. The start time keeps a reused pid apart. Command lines are never written |
| `mcp` | `mcp:<name>` | the server name from the MCP config |
| `port` | `port:tcp:<n>` | a listening TCP port |
| `repo`, `worktree`, `branch` | `repo:<path>`, `worktree:<path>`, `branch:<repo path>#<name>` | paths lower case |
| `sprint`, `flow`, `gate` | `sprint:<id>`, `flow:<id>`, `gate:<flow id>:<gate>` | only when a Foreman folder is configured (`foreman_root` in `burnmon.json`). A sprint node has attrs `phase` and `status` and appears only when a session is linked to it or it waits on you. A flow node has attr `status` and appears only when a session is linked to it or its gate is open. A gate node appears only while the gate is open |
| `person` | `person:you` | the person the work waits on |

Labels and attrs carry no prompt text.

### edges[]

`from`, `to`, `kind`, `basis`, `source`, `age_seconds`, `first_seen`, `last_seen`. One edge per
(`from`, `to`, `kind`). Both ends are always in `nodes[]`.

`basis` says how BurnMon knows the edge: `vendor` when the source's own data states it,
`inferred` when BurnMon joined two facts that do not name each other. An edge BurnMon cannot
see is left out, never guessed.

| kind | from, to | basis |
|---|---|---|
| `runs_on` | harness, device | vendor |
| `runs_in` | session, harness; session, its own process; process, harness | vendor |
| `spawned` | session, subagent | vendor |
| `started` | process, child process | vendor |
| `uses` | session, mcp | inferred (a child process whose command line matches a configured server) |
| `runs_as` | mcp, process | inferred |
| `listens_on` | process, port | vendor |
| `works_for` | session, sprint | inferred (session folder equals the sprint worktree) |
| `works_for` | session, flow | vendor (the flow names the session) |
| `waits_on` | session, person | vendor from the harness's own idle status, else inferred from the stage |
| `waits_on` | sprint or gate, person | vendor |
| `touches` | session, worktree or repo or branch | inferred |
| `touches` | sprint, worktree | vendor |
| `part_of` | worktree, repo; gate, flow | vendor |

`first_seen` and `last_seen` are RFC3339 UTC. For edges only a live tick can see (everything
except `runs_on`, `spawned` and a session's `runs_in` to its harness), `first_seen` is the first
time BurnMon recorded it.

### What the graph cannot show

| | Claude Code | Codex | Copilot CLI | Copilot in VS Code | Hermes |
|---|---|---|---|---|---|
| `spawned` | yes | no parent id in its files | no | no | yes |
| session to its own process | yes | no | no | no | no |
| MCP servers | yes | no | no | no | no |
| messages between agents | no | no | no | no | no |

A session without its own process still hangs under its harness. Messages between agents are
not in the graph yet: no harness's local data names the receiver in a form BurnMon stores.

### More sources

`sources[]` lists one entry per input, not only `store` and `sysmon`. R6 adds `claude_pids`,
`mcp_config`, `net_tables`, `git`, and `foreman` when a Foreman folder is configured. A source
that fails is listed as not ok with its error, and its edges are left out of that tick. Readers
treat a source name as an opaque label.

`agent_view` is listed only when `agent_view` is true in `burnmon.json`. It runs
`claude agents --json`, which Claude Code documents, at most every 30 seconds, with a 10 second
limit per run, in a background poll that a tick never waits for. `claude` is the file named by
`claude_path` in `burnmon.json` when that is set, else the first `claude` on PATH. It never
reads `~\.claude\jobs\`. Its states:

- ok, with `read_at` set to the end of the latest finished poll.
- not ok, "no poll has finished yet", until the first poll ends.
- not ok, with the error, when the poll fails or its output does not parse.
- not ok, with the reason, when `claude` is not on PATH, is a `.ps1`, `.bat` or other shim
  ("claude is a .bat shim; agent_view needs claude.exe"), has no `.exe` extension, or is not
  an executable file, or when `claude_path` is not absolute, is not a `.exe` or is not a
  regular file. A `.cmd` shim (npm's `claude.cmd`) is read as text for the `claude.exe` it
  names, which is then run; it is refused with one of three reasons: "the claude.cmd shim
  cannot be read", "the claude.cmd shim names no claude.exe" (an older shim that runs
  `node.exe` with a `.js` file) or "the claude.cmd shim names a claude.exe that does not
  exist". BurnMon never runs a shim.

The `foreman` source's `read_at` is the time of the last real read of the Foreman files, which
can be older than `written_at` because those files are read at most every tick and a half.

## Waits and outcomes: wait_items[] and outcome_items[] (added in R9, still version 1)

Two arrays added under the compatibility rule above: new top-level fields only, so
`schema_version` stays 1. Both are always arrays, newest first (by `since`). `waits_on_you[]`
stays for older readers. A session that is closed is in none of `wait_items[]`, `waits_on_you[]`, `wait_counts`
and `next_move`: nobody can answer it any more. Foreman items do not change. The outcome window is 24 hours: an outcome older than that is not
listed.

### Item fields

`kind`, `id`, `title`, `project` (when known), `detail` (when there is one, cut to 120
characters with `...` added when it was cut), `since` (RFC3339 UTC), `age_seconds` (seconds from `since` to `written_at`), `spec_path` (when known),
`result_path` (when known), `source`, `parked[]` (sprint items only: `n`, `title`, `reason`
when given, one entry per parked task).

`id` is `gate:<flow id>:<gate>` for a gate, `sprint:<id>` for a sprint wait and for a
`finished` outcome, `check:<sprint id>:test` or `check:<sprint id>:verify` for a failed check,
and for a session the graph node id (`session:<vendor>:<id>`), or `agentview:<short id>` or
`agentview:pid:<pid>` when the agent view entry names no session. `title` is the Foreman slug,
the graph node label, or for an agent view entry the last folder name of its working folder.
`since` is the gate's `opened_at` (else the flow's `updated_at`); for a sprint wait the newest
`task_parked` entry of its action log (else its `updated_at`); for a failed check the check's
time (else the sprint's `updated_at`); for a finished sprint its `updated_at`; for a graph
session the tick time minus the edge's `age_seconds`; for an agent view entry the first poll that
saw it waiting. Items are sorted by `age_seconds`, then by `id`. `spec_path` and `result_path`
are the Foreman sprint's `spec_path` and its `report_path` (else a `report.md` in the sprint
folder); a gate takes the result of the newest sprint with the same spec.

### kind

| kind | list | meaning |
|---|---|---|
| `gate` | wait | an open Foreman gate |
| `sprint` | wait | a sprint waiting on you, with its parked tasks in `parked[]` |
| `failed_check` | wait or outcome | wait if the sprint stopped, outcome if it failed within the last 24 hours |
| `question` | wait | agent view `waitingFor` "input needed" |
| `prompt` | wait | agent view `waitingFor` "permission prompt" |
| `session` | wait | a graph `waits_on` person edge, a blocked agent view entry, or any other agent view `waitingFor` (`sandbox request`, `worker request`, `dialog open`, with that text in `detail`) |
| `finished` | outcome | a sprint that ended within the last 24 hours (by its `updated_at`): status `passing` or `done`, or phase `done`, or stopped as `capped`, `failed` or `escalated` |

A sprint with a `waiting-on-you` status shows `1 task parked` or `<n> tasks parked` in `detail`.
A gate shows its gate id in `detail`. A failed check shows `test exit <code>` or `verify fail`,
then `: ` and the check's summary when it has one. An agent view entry that waits has its
`waitingFor` text in `detail`, or `blocked` when its state is `blocked`, and an agent view item
replaces a graph item with the same `id`.

A stopped sprint (`capped`, `failed`, `escalated`) is a `finished` item with the status first in
`detail`, for example `capped, test -, verify fail` (`-` means no check recorded). A sprint
that already has a `failed_check` outcome is not listed a second time as `finished`: it keeps
its `failed_check` items only, one per failing check, so two when both test and verify failed
within the window. A sprint has at most one `finished` row. A sprint whose failing check is older than 24
hours has no `failed_check` outcome and shows as `finished`.

### Group, counts and the rest of the item (still version 1)

Every item also carries `group`, `holds` and, when there is something to say, `cost_tokens`,
`cost_partial`, `sprint_id`, `parked_lines`, `report_path`, `close_ok` and `close_reason`. The last
five are set only on `close_out` items.

`group` is `blocked`, `your_turn` or `done`, in ranking order. The kind decides it: `your_turn` is the
kind `your_turn`; the kinds `close_out`, `can_close` and `branch_gone` are `done`; every other kind
is `blocked`. Only `blocked` is the amber number in BurnMon Dev. `holds` counts the sessions, sprints
and flows the item holds, itself included. `cost_tokens` is the tokens burned by what waits on the item
since `since`; `cost_partial` is true when that figure misses tokens older than the live window.

`wait_counts` is a top-level object with one number per group: `blocked`, `your_turn` and `done`. It
counts `wait_items[]` by `group`, and every place that shows a number reads this one count.

`next_move` is a top-level string or null. It is the `id` of the first item of the highest group
(`blocked`, then `your_turn`, then `done`) in the ranked order of `wait_items[]`, and null when the list
is empty. One function, `waits.NextMove` in `internal\waits`, makes it. `znd waits --json` prints the same
field and the same `wait_counts`, so every screen shows one next move. `schema_version` stays 1.

Four more kinds exist besides the table above: `your_turn` and the `done` kinds `close_out`,
`can_close` and `branch_gone`. Their rules are in `internal\waits\waits.go`.

## The wait contract: what other tools may rely on

Groundwork's Fleet reads `wait_counts` and, per item, `id` and `group`. So these are public:

- The names `wait_counts`, `blocked`, `your_turn`, `done`, and the item fields `id` and `group`.
- The three `group` values and their meaning above.

A rename, removal or change of meaning of any of them needs a `schema_version` bump, the same as for
every other version 1 field. A new kind, a new item field or a new top-level field does not: readers
ignore what they do not know. The Fleet never reads `title`, `detail` or paths.

## Agent sessions: agent_sessions[] (added in R10, still version 1)

One array added under the compatibility rule above: a new top-level field only, so
`schema_version` stays 1. It is always an array, in the order `claude agents --json` gave. It
is filled only when `agent_view` is on, from the entries of the last finished poll, and is
empty when `agent_view` is off, when the last poll failed, and before the first poll has
finished.

Fields: `kind` (`background` or `interactive`), `id` (the agent view short id, background
sessions only), `state`, `status`, `waiting_for`, `session_id`, `pid`, `started_at` (Unix
milliseconds) and `project` (the last folder name of the working folder). `cwd` and `name` are
never written.

BurnMon Dev uses the array only to decide which control buttons show. It re-reads agent view
before any control runs, so a stale or edited snapshot cannot aim a control.

## Agent view state: agent_view (added in B8, still version 1)

One object added under the compatibility rule above: a new top-level field only, so
`schema_version` stays 1. It says how the process that wrote the file set up its agent view
at start, so a reader can tell why `agent_sessions[]` is empty:

- `{"state": "off"}`: `agent_view` is false in that process's `burnmon.json`.
- `{"state": "refused", "reason": "..."}`: `agent_view` is true but `claude` did not resolve;
  `reason` is the same text as the `agent_view` source's `error`.
- `{"state": "on"}`: the poller runs. Whether a poll worked is in the `agent_view` source.

It is absent when the writer has no graph sources (no home folder), and in files written
before B8. BurnMon Dev turns `off` and `refused` into one line in Waits on you.

## Burn strip data: burn_chart (added in N3, still version 1)

One object added under the compatibility rule above: a new top-level field only, so
`schema_version` stays 1. `burn_chart` is the token total per slot of the live chart:
`bucket_seconds` (the slot length, 60), `window_start` (the start of the first slot) and
`tokens` (one number per slot, oldest first, 30 slots, never null). A slot with no tokens is 0.
The Herdr burn line draws its 30 minute strip from it. `znd live --json` carries the same object.
It is absent in files written before N3, and a reader must then say that history needs a newer
BurnMon, not that it is collecting.

## Burn sparkline data: burn_spark (run B43, still version 1)

One optional object added under the compatibility rule above: a new top-level field only, so `schema_version`
stays 1. `burn_spark` is the token total per session over the last 5 hours: `bucket_seconds` (600),
`window_start` (the start of the first bucket) and `sessions`, an object from the session id to 30 numbers,
oldest bucket first, the four token classes summed. A session is listed only when it has a turn in the window, so
a reader treats a missing id as "no data", never as zero. The key is the session id alone, not vendor plus id.
`omitempty`: the writer leaves the object out when it could not read the events, and files written before B43
never have it. A reader that does not know the field ignores it; a reader that needs it and finds it missing says
"not measured". `znd live --json` carries the same object (always present there). The Herdr Burn full view draws
its sparklines from it.

## Session meter: meter (run B24, still version 1)

The snapshot file and `znd live --json` carry the key `meter`, built from the files of `znd meter write`
(one per session, in the `meter` folder of the BurnMon data folder; chosen by lane A, for the gate: the file
carries it too, so the Burn mod reads one document, not two). It is absent when no file is younger than 24 hours. Fields: `files`, `five_hour` and `seven_day` (each `pct`, `resets_at` in
epoch seconds, `written_at`; the newest file wins per window, and a window whose reset has passed is
left out) and `sessions[]` (`session_id`, `project` as the last folder name, `context_pct`, `written_at`).
`five_hour_passed` and `seven_day_passed` are `true` when that window has no value because its reset is over; left
out else.

## Ended runs and tools that are off: ended_runs[] and off_line (still version 1)

`ended_runs[]` lists the `claude -p` runs whose last turn is past the running window and at most 24 hours old, newest
first, at most 50, read once a minute: `vendor`, `session_id`, `ended`, `project` (last folder name), `model`, `turns`,
`tokens`, `cost_usd`, `no_price`. Left out when there is none. `off_line` names the tools that are switched off in
`burnmon.json` (`tools_off`), for example `Not counted: Codex, Hermes`; left out when all are on. A tool that is off is
in none of the file's numbers.

## Git repos: removed from the snapshot (run B26, still version 1)

`git_repos[]` was added in run B5 and is gone since run B26: BurnMon and BurnMon Dev scan no repo and
start no git and no gh. A reader that finds `git_repos` in an older file ignores it. The repo list is
`znd git list --json`: one reader, one cache file `git_read.json` in the `.burnmon` folder of the user profile (30 s), and one
setting `git_read` in `znd.json` (`off`, `local` or `github`). The cache holds `read_at`, `setting`,
`root`, `line`, `pr_line` and `repos`; each repo has the fields the old item had, plus `open_branches`
and `worktrees`.

## What is not in version 1

- Plan limit figures: not in version 1.
- `recent_unattended[]` and `recent_unattended_hours` (run E) are removed. A reader gets the one
  list `sessions_list[]` and the counts `session_counts` (run U). The setting
  `recent_unattended_hours` in `burnmon.json` is gone with them.
- Unattended runs older than 24 hours are not in the snapshot. BurnMon reads them from the store (its history list
  "Unattended runs").
- A `processes[]` row for a harness with no running process: absent, not zero.
- Machine-wide CPU and memory: `processes[]` covers harnesses only.
