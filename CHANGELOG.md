# Changelog

Releases up to `v0.6.0` are described on the GitHub releases page.

## Next version, not released

- A spec gate is not approved or sent back by a script: a caller that is not known and has no console is refused. A
  press in a window, in Herdr or in a terminal still works.
- No message names a person; a refusal says "the owner".
- The file description of BurnMon is "BurnMon, AI usage dashboard", and the icon of BurnMon Dev has a mark, so the
  two can be told apart on the taskbar.
- Street: "Why this day" says how the day stands against a normal one, names its three biggest sessions and one cause.
  A click on a session opens Sessions on that day. "What stands out" lists the days highest against normal.
- Street: the names of the tools stand in one row from 1440 wide, and the days in front of the chosen day are low and
  see-through.
- Settings of BurnMon and BurnMon Dev have a switch per tool. A tool that is off is not read and is in no total, and a
  line under the totals names it. Its stored history stays.
- Street says when the `burnmon-cloud` plugin delivered last, and marks later days as not read.
- The `burnmon-cloud` plugin 2.3.1: one missing subagent transcript no longer stops the delivery, and a failed step
  leaves one line in the session's outputs folder.
- BurnMon Dev shows the week limit with its age when the 5 hour reading is over, and lists the unattended runs that
  ended in the last 24 hours.
- BurnMon Dev has a first tab Totals with today, week and month per tool. The tab Tools is gone, its table is this one.
  The tab Now is called Laptop and shows four strips, with memory and disk also when a Classic pane is off.
- In BurnMon Dev a tab that is off stays in the bar in grey, and the full map shows seven sessions without scrolling.
- BurnMon no longer stays on "Loading..." or "Rebuilding..." when a saved page opened before the window had its
  functions. The saved page waits for them, a page without them loads again once, and a page of another build is
  replaced after the first collection.
- Street: "What stands out" names only days of the last 30 days, against at least 4 earlier days. "Why this day" says
  when there are few earlier days to compare with.
- A text that a skill puts in the chat is no longer the title of a session.
- Street says "not measured" in both places, with the reason on hover.
- Will it last has two columns: the week limit with the forecast under it, and a small column beside them. The dates
  of the forecast read like "Mon 28 Dec".
- The forecast chart takes the grid colour of a changed theme, and the week line is drawn again on a new size.
- "A smaller model for simple work" is said only of a model that has a smaller one, never of Sonnet or Haiku.
- A release is made only after the Windows and macOS tests passed and all four zips are there. Before, a release page
  could appear without the Windows zip.
- `znd --version` prints the version of the release, for example `v1.2.3`, instead of always `0.1.0`. A build without
  a tag says `dev` and the commit.
- The tests also run on Windows for every pull request and on `main`. The page tests of BurnMon Dev run on a Mac too.
- BurnMon Dev shows at least one row in every pane that has data, the Total row in the vendor strip included, and
  counts every hidden row in "+N more".
- The page of BurnMon Dev never scrolls, from 1024 x 480 up. In a window too low for all panes, the lowest panes fold
  to one line with their name and number of rows. This happens at the default window size too. In a very low window
  Status stands beside Sessions, and the lines about a mistake in a settings file take one line that scrolls. "Waits
  on you" keeps room for the words of a question. With "Overall scrollbar" switched on, the page scrolls as before.
- In BurnMon a click on a number in the vendor strip opens History with that vendor, on exactly today, this week or
  this month, for every owner and client, so the total at the top is the number you clicked. Cancel in the settings dialog puts the old values back.
- History in BurnMon says when it cannot read the store, and shows no old numbers under the new filter. The next
  change of a filter tries again.
- The timed reload of BurnMon waits while the settings dialog or a turn drawer is open, so what you type stays. The
  open tab and the session filter are the same after a reload.
- BurnMon Dev holds F11 only while its window is in front. Other programs get the key again when it loses the focus,
  is minimised or closes.
- A second start of BurnMon or BurnMon Dev brings the window back, also when it was minimised.
- The To Do panel of BurnMon Dev names `burnmon-dev.json`, and the History tab of the gear has no Save and
  Discard any more, because it never kept its fields. Export refuses a date that is not YYYY-MM-DD.
- Copilot CLI shows every call of a session, not only one. Nothing is removed at the update. The old one-row session
  stays until BurnMon or BurnMon Dev has read its call, and is replaced in the same step. A session that Copilot
  no longer holds, in full or in part, keeps its old row. Close both apps before you update: an older version that
  is still open writes the old row again.
- Names stay hidden when a settings file is damaged. A `rules.json` that is empty or has no `rules` list now hides
  every name and says why. A `znd.json` that cannot be read hides the hub headlines and deadline texts.
  A private name in the project or file name of a hub brief is hidden too. In the files
  view of `znd`, each hidden row can be selected on its own.
- A folder of `extra_sources` that is offline, or that refuses to list its files, loses no rows, also with
  `keep_history: false`.
- The export and the summary of `burnmon-cli` name the tokens without a price and no longer show a cost of 0 for them.
  A Claude model name with a dot, such as `claude-sonnet-5.5`, now finds the price of the same model with a dash.
- The live cost is the API list price with cache included. It is higher than before for a session with much cache, and
  lower for one with little. This holds for the live view, `znd live`, the Herdr Burn pane, the agent map, BurnMon Dev
  and Glim.
- History shows the API list price too, also with a subscription in `burnmon.json`, so one session reads the same in the
  live view, the session list and History.
- Without a subscription in `burnmon.json` the Overview opens on the API list price and shows no subscription share.
  The command line summary does the same.
- Tokens of a model without a price are named next to the money, as "N tokens without a price". Before, they showed
  as 0.00. A session with priced and unpriced calls shows the money of the priced calls and says that some have no price.
- The `burnmon-cloud` plugin 2.3.0 sends the one hour part of a cache write, which costs more than the five minute
  part. Rows from an older plugin keep their price.
- The Claude price list has the older Claude models. The Copilot credit list has the models of its page of
  2026-12-27, and Claude Sonnet 5.5 cached input is now 0.10.
- `burnmon-cli` now reads `burnmon.json` in the data folder too, so it uses the same owner rules as the apps. The
  current folder stays the last place it looks.
- `burnmon-cli reown` refuses when it finds no owner rule. Before, it made every owner empty and said that it worked.
  It also refuses when one rule has no `match` and no `remote`, and gives the number of that rule.
- An export is refused when its rows have an owner or a client and no owner rule is found. This holds in the apps,
  for `burnmon-cli -json`, for `burnmon-dev export` and for a Burn Report with names.
- Rows that were read without owner rules get their owner and client at the next read with rules. A read never changes
  an owner that is already set.
- Files in the `extra_sources` folders are now counted. A file named `rollout-*.jsonl` is read as Codex, every other
  `.jsonl` as Claude. A folder that does not exist is named in the log.
- When `rules.json` cannot be read, the file, skill and lane lists hide every name and say which line to fix. This
  holds for a value of the wrong kind too.
- A mistake in a settings file no longer costs you the rest of that file. BurnMon, BurnMon Dev, the Control Centre and
  `znd` refuse to save, leave the file as it is, and name the file and the place of the mistake.
- BurnMon shows a window when it cannot read `burnmon.json`. Before, it stopped without a word. BurnMon Dev runs on with
  the defaults and says so at the top of the page. The Settings page of the Control Centre says it too.
- Two programs that save the same file at the same moment both keep their change.
- Saving a seat price in BurnMon no longer turns off a cloud switch that you turned on in BurnMon Dev.
- Each save keeps the version before it, next to the file, with `.prev` at the end of the name.
- A settings file that starts with a byte order mark, as some Windows editors write it, is read everywhere.
- BurnMon Dev started from a Windows Terminal can use its controls. Before, they stayed off with "ancestor chain
  unverified", because Windows does not let a normal user open the system processes above the terminal.

## v0.7.0, 2026-12-22: the Herdr cockpit, Windows

The first release with the Herdr cockpit: a layout, 14 mods, eight skins, 22 world scenes, `znd.exe`
that the panels run, and a live Browser panel. This part lists what is new, the safety repairs made before the tag, and what
is known and not fixed.

### New

- A Windows zip of its own for the Herdr cockpit, `herdr-cockpit-<tag>-windows-amd64.zip`, with an installer that
  deletes nothing and keeps a copy of each file it replaces.

- Anthropic prices for Opus 5.6 and Sonnet 5.6.
- BurnMon Dev and Herdr count the running agents in the same way, from live processes.
- Cloud usage can come in through a Dropbox folder.

### Fixed for safety

- Every start of a preview and of the browser writes a line in `controls-audit.ndjson` first. No line, no start. The
  line and the next dry run say which `znd` command confirmed the preview, or that none did.
- The dry run of `znd browser preview` shows the `package.json` script that runs. A change in any script of that file
  asks for a new confirm.
- The dry run warns about env names that can run other code, such as `NODE_OPTIONS` and `PATH`.
- A dev server gets a fixed base list of the environment and its own values. It no longer sees the environment of the
  session that started the browser. A variable that your server needs goes into `env` of `launch.json`.
- `program` in `launch.json` must stay inside the worktree.
- `znd browser status` and the Browser panel warn when a dev server listens beyond 127.0.0.1.
- User names and passwords in addresses are masked in every audit line.
- `znd browser preview --yes` prints a status that holds the new page. The status has the page title, and its memory
  counts the dev servers.
- `znd meter install` and `uninstall` use the settings file in `CLAUDE_CONFIG_DIR` when that is set.
- Chrome no longer looks up ten hosts of its own background services.
- OpenAI prices of 2026-12-21: GPT-5.6 Sol is 5.00 / 0.50 / 30.00 USD per million tokens, and six models are new.

### Known limits

Platforms:
- Mac: the Herdr part is built, not tested.
- Academy: coming in January 2027.

Prices:
- OpenAI charges more for a prompt over 272,000 input tokens. BurnMon uses the short rate, so it counts such a request
  too low.

Preview and browser:
- The dry run covers `package.json` scripts, not the files that a script runs. Arguments of `node` can name a file
  outside the worktree; the dry run shows them.
- A program that runs under your own account can write a request file or call `znd` itself. The audit line shows the
  start, it does not prevent it.
- The base list holds PATH, and that is the PATH of the session that started the browser first.
- With a blank page, Chrome still fetches a key from www.gstatic.com for its check of dangerous sites. This check stays on.
- `znd.json` keeps one earlier status line command for all logins. A second `znd meter install` replaces it; the dry
  run warns.

Browser panel:
- A terminal in a subfolder of a worktree does not find the `launch.json` of the worktree.
- A worktree picked in the full view stays picked when you change terminals. Start preview acts on the picked one.
- With the compact and the full view both open, the page is drawn twice.
- After a change of worktree the old picture stays until the first new frame. A click in that moment goes to the new
  page.
- While the status is read, the panel shows a text and no grid rows.
- After a lost connection the panel tries again at each draw, without a pause.

World and dock:
- Cat cafe and Day city: the roof lies under the empty top floor. Warm office: the side wall stands above a low
  building. Pixel office: the siren stands on the stair tower.
- Neon hub: the lights on the roads do not move. The glow of the needs-you lamp can reach under the top bar (Pixel
  office, Pixel station, Warm office) or past the edge (Day city, Metro).
- Small world on Hide: whether the block comes back and the burn line stays current is not tested in a live Herdr.
- At a narrow window the status in the burn line can be cut at the edge. Ages and counts in the heads of compact panels
  at 400 px are not measured.
- The next date in the banner can come late, because its arrival does not redraw the banner.
