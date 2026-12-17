---
type: plan
title: Test two, getting Cowork (Cloud) usage numbers out of the session
created: 2026-12-16
tags: [burnmon, cowork-cloud, mods]
status: burnmon-cloud 2.1.0 passed its live run 2026-12-16, vendor strip fixed 2026-12-17; desktop copy test (A) later
---

# Test two: getting Cowork (Cloud) usage numbers out of the session

## 0. TL;DR

Test one passed: a mod published to the organization reads usage per request in Cowork (Cloud). Test two asks whether
those numbers can reach BurnMon on the laptop without a server of ours. Two routes keep BurnMon local. Test the desktop
copy first, because `burnmon-cloud` 2.0.0 already does it and needs no new code. If it fails, or does not suit Wilco's
two logins, build the Dropbox route. A network post to our own receiver stays out.

## 1. The routes

| | A. Desktop copy | B. Dropbox connector | C. Post to a receiver |
|---|---|---|---|
| How | The mod asks the Claude desktop app to copy the file to `~\.burnmon\cloud` | The mod asks the Dropbox connector to create a file; Dropbox syncs it to the laptop | The mod sends rows to a web address |
| New code | None | Small change in the mod; BurnMon reads one more folder | Mod, hosted receiver, login, storage |
| Needs from the user | Desktop app open, signed in to the same account, `~\.burnmon` connected to the session | Dropbox on the laptop, connector added to the Claude account | The address on the network allowlist |
| Works with Wilco's two logins | Not while the desktop app is on the other account | Expected yes, untested | Expected yes, untested |
| "No network call by BurnMon" | Holds | Holds for BurnMon; numbers pass through the user's own Dropbox | Broken |
| Verdict | Test first | Test second | Out: decided 2026-11-17, the receiver belongs to SiteOffice Team |

Evidence: `claude.com/docs/cowork/surfaces` (read 2026-12-16): a cloud session reaches local files only while the
desktop app is open, and only in connected folders. Dropbox: search summaries of its help pages (2026-12-16) describe a
`create_file` tool for new text files up to 5 MB; the tool itself has not been called.

## 2. Step A: the desktop copy, no code

1. Claude packages `plugins\burnmon-cloud` 2.0.0 unchanged as a zip. It validates and passes 5 of 5 tests on Claude
   Code 2.1.348 (2026-12-16).
2. Wilco uploads it, publishes it to the ZND organization, and removes the probe there.
3. Wilco signs the desktop app in to the ZND account for the test and connects `C:\Users\WilcoDeTree\.burnmon`.
4. Wilco starts a new Cowork (Cloud) session, sends two short messages, waits 30 seconds, and sends one that starts a
   subagent.
5. Claude reads `C:\Users\WilcoDeTree\.burnmon\cloud\mod-*.jsonl` on the laptop and compares it with the session.

Pass: every request of the session is in the file, the subagent's too, with no permission question, and BurnMon shows
the session once. Kill: the copy is refused, or asks for permission each turn.

## 3. Step B: the Dropbox route, only after A is graded

1. Probe first: the mod calls the connector's create tool once, from a Cowork (Cloud) session. Kill: the call is
   refused, asks each time, or the connector is not visible to a mod.
2. The tool creates new files, so each main turn writes one new file with only that turn's rows:
   `mod-<session>-<number>.jsonl`. BurnMon already counts a request id once.
3. BurnMon gets one setting: an extra folder to read. The default stays `~\.burnmon\cloud`.
4. Tests first, then `go vet`, `go test`, `.\build.ps1` and `.\scripts\uicheck.ps1`.

Pass: the rows of a ZND cloud session show in BurnMon while the desktop app is signed in to the other account.

## 4. Effort (estimates, not measurements)

| Step | Claude | Wilco |
|---|---|---|
| A | about 5 minutes | about 15 minutes, mostly switching the login |
| B1, the Dropbox probe | about 10 minutes | about 10 minutes |
| B2 to B4, the build | about 1 hour, mostly waiting on builds and checks | one look, then the landing |

## 5. Risks

| Risk | What we do |
|---|---|
| Anthropic closes or changes mods for organization plugins | BurnMon already says when the newest delivery was |
| The pass of test one was chance (one run) | Step A repeats it with another plugin |
| Organization only: Pro and Max users get nothing | Say so in the README; retest a personal upload when Anthropic's docs name Cowork |
| A published plugin runs for every ZND member | Rows hold numbers, ids and model names only; publish during tests, remove after |
| Two logins on one laptop | Use only the ZND account, ZND Dropbox and ZND organization; nothing from the employer's account |
| Id lookup reads the transcript in the cloud, which may be missing | Such rows carry a fallback key; they count, but could count twice if the cloud pull also reads the session |

## 6. Decisions (Wilco, 2026-12-16)

- The Dropbox check (step B1) goes first. It is for his own two-account setup.
- Companies use the plugin in their own organization. Step A must pass before that is promised to a customer.
- A middleman server is built only when a customer asks. Nothing is done for the day job.

## 7. Result of the Dropbox check (2026-12-16)

PASS. One file reached the laptop with the right numbers. Two lessons for the build:

- The plugin must create the folder first: `create_file` refuses a path whose folder does not exist.
- The plugin must not rely on memory: the rows were gone about 3 minutes later in the same session. Send each turn's rows at
  the end of that turn, and keep unsent rows in the session's stored state. Version 2.0.0 of `burnmon-cloud` has the
  same weakness, so fix it there before step A.

## 8. What was built (2026-12-16), and what differs from section 3

- No setting and no code change in BurnMon or BurnMon Dev (Wilco, 2026-12-16). The `.burnmon` folder next to the exe is a
  Windows link to `Dropbox\burnmon`; BurnMon already reads `.burnmon\cloud` there. Tested with BurnMon's own reader: a link at
  `.burnmon` works, a link at `cloud` itself does not.
- A scheduled copy job was weighed and dropped: one more part that can fail, and a delay, for the same result.
- The Dropbox folder is the switch. The plugin does not create it, so a company user with a Dropbox connector gets the
  desktop copy unless they make the folder. This replaces the first lesson in section 7.
- Rows survive a restart: they are read back from the session's outputs folder. Whether that folder itself survives every
  restart in the cloud is not measured; with Dropbox each turn is already out, so little depends on it.

## 9. Live run (2026-12-16, 23:05)

PASS. Five requests of one session, one of them a subagent's, reached BurnMon Dev through Dropbox with equal totals (603,653
tokens). The request ids were found in the cloud too, which section 4a of the November plan still assumed. Found: the
vendor strip said "not measured" for today when the cloud pull is on and partly failing, although the plugin delivered.
Fixed 2026-12-17: rows the plugin delivered count, whatever the pull says.
