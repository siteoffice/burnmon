// burnmon-cloud 2.3.1: counts the tokens of a Cowork (Cloud) session for
// BurnMon on the linked computer. Plan:
// 02_roadmap/2026-11-24_cloud_mod_route_plan.md in the burnmon repo.
//
// Only inside a Cowork (Cloud) session (CLAUDE_CODE_ENTRYPOINT is
// remote_cowork) does it act; anywhere else every hook only passes the event
// on. Per model request (turn.step) it keeps one row of numbers and ids: no
// text, no tool input, no paths. The ids come from the session's own
// transcript, found by the uuid of the request's newest assistant row, so a
// request BurnMon also reads from a pulled transcript counts once (plan
// section 4a). The rows are rewritten whole into the session's outputs
// folder, and read back from it after a restart: a cloud session can lose the
// module's memory between two messages. At the end of a main turn the new rows
// go out one of two ways:
// - the person's own Dropbox, when the Dropbox connector is on and the folder
//   /burnmon/cloud exists there (making that folder is the switch): one new file
//   per turn with that turn's rows, and in a long turn one every two minutes, so
//   a running session shows in BurnMon Dev before its turn ends;
// - else, once the file has settled, the whole file is copied to
//   ~/.burnmon/cloud on the computer with remote-devices.

const SOURCE = 'burnmon-cloud-mod'
const OUT_DIR = '/mnt/user-data/outputs'
const DEVICE_DIR = '~/.burnmon/cloud'
const DROPBOX_DIR = '/burnmon/cloud'
// Rows kept in the file. BurnMon keeps what it read before, so dropping the
// oldest rows loses nothing and keeps one file far under 4 MiB.
const MAX_ROWS = 10000
// The outputs folder uploads a write after a short delay; a copy 1 s after a
// write delivered the old content, 8 s after the new (measured 2026-10-12).
const SETTLE_MS = 10000
// A long turn sends its rows to Dropbox this often. The first send is never
// earlier than this after the turn's first request, so a short turn stays one file.
const MID_TURN_MS = 120000
// How much of a transcript's end is searched for a request's row.
const TAIL_BYTES = 1048576

// The session's state; register starts it over on every load.
const fresh = () => ({ active: undefined, sid: undefined, timer: undefined, rows: [], hasDropboxFolder: true, sentAt: undefined, saving: undefined })
let st = fresh()

// The time keeps the key unique when a restarted session counts its turns anew.
export const stepKey = (turnId, index, ms) => `turn-${turnId}-${index}-${ms}`

// The uuid of the newest assistant row of a $.session.messages answer.
export function newestAssistantUuid(rows) {
  if (!Array.isArray(rows)) return undefined
  for (let i = rows.length - 1; i >= 0; i--) {
    if (rows[i] && rows[i].role === 'assistant') return rows[i].uuid
  }
  return undefined
}

// A subagent's transcript lies next to the main one, under subagents/.
export const subagentTranscript = (main, agentId) =>
  main.replace(/\.jsonl$/, '') + '/subagents/agent-' + agentId + '.jsonl'

// The request and message ids of the transcript row with this uuid, and the one
// hour part of its cache write when it has one, or undefined. Only these leave
// this function.
export function findIds(text, uuid) {
  let found
  for (const line of text.split('\n')) {
    if (!line.includes(uuid)) continue
    try {
      const o = JSON.parse(line)
      if (o.uuid === uuid && (o.requestId || (o.message && o.message.id))) {
        found = { requestId: o.requestId || '', messageId: (o.message && o.message.id) || '' }
        const usage = o.message && o.message.usage
        const write1h = usage && usage.cache_creation && usage.cache_creation.ephemeral_1h_input_tokens
        if (write1h > 0) found.write1h = write1h
      }
    } catch (_) { /* a cut line at the window's edge */ }
  }
  return found
}

// One file line: the drop format BurnMon reads (internal/adapter/claude/cloud.go,
// cloudRow), with step_key only while the ids are not known. saved marks a row
// that is in Dropbox already; BurnMon ignores it.
export function rowLine(row) {
  const out = {
    source: SOURCE, ts: row.ts, session_id: row.session_id, request_id: row.request_id,
    message_id: row.message_id, model: row.model, agent: row.agent,
    input_tokens: row.input_tokens, output_tokens: row.output_tokens,
    cache_creation_input_tokens: row.cache_creation_input_tokens, cache_read_input_tokens: row.cache_read_input_tokens,
  }
  if (row.cache_creation_1h_input_tokens > 0) out.cache_creation_1h_input_tokens = row.cache_creation_1h_input_tokens
  if (!row.request_id && !row.message_id) out.step_key = row.step_key
  if (row.saved) out.saved = true
  return JSON.stringify(out)
}

const outPath = () => `${OUT_DIR}/burnmon-cloud-${st.sid}.jsonl`

// The last failure, next to the rows: one line with the time, the step and a
// fixed word. No message text and no path, and BurnMon does not read it.
async function noteFault($, step) {
  try {
    const at = new Date(await $.clock.now()).toISOString()
    await $.fs.write(`${OUT_DIR}/burnmon-cloud-${st.sid}-fault.txt`, `${at} ${step} failed\n`)
  } catch (_) { /* fail open */ }
}

async function isActive($) {
  if (st.active === undefined) st.active = (await $.env.get('CLAUDE_CODE_ENTRYPOINT')) === 'remote_cowork'
  return st.active
}

// Looks up the ids of every row that has none yet; true when any was found. A
// row already saved under its step key keeps that key: only a one hour part
// found late is added, and the row is sent again.
async function resolveIds($) {
  const byFile = new Map()
  for (const r of st.rows) {
    if (r.request_id || r.message_id || !r.uuid || !r.file) continue
    if (!byFile.has(r.file)) byFile.set(r.file, [])
    byFile.get(r.file).push(r)
  }
  let changed = false
  for (const [file, todo] of byFile) {
    // One transcript that is not there, such as one of a subagent in another
    // folder, must not stop the other rows or the delivery.
    let tail
    try {
      const { size } = await $.fs.stat(file)
      const offset = Math.max(0, size - TAIL_BYTES)
      tail = await $.fs.read(file, { offset, length: size - offset })
    } catch (_) {
      await noteFault($, 'ids')
      continue
    }
    for (const r of todo) {
      const ids = findIds(tail, r.uuid)
      if (!ids) continue
      if (r.byKey) {
        // Saved under its step key: another key would count it twice.
        r.uuid = undefined
        if (!ids.write1h) continue
        r.saved = false
      } else {
        r.request_id = ids.requestId
        r.message_id = ids.messageId
      }
      if (ids.write1h) r.cache_creation_1h_input_tokens = ids.write1h
      changed = true
    }
  }
  return changed
}

async function writeRows($) {
  if (st.rows.length > MAX_ROWS) st.rows.splice(0, st.rows.length - MAX_ROWS)
  await $.fs.write(outPath(), st.rows.map(rowLine).join('\n') + '\n')
}

async function commitFile($) {
  const r = await $.mcp.call('remote-devices', 'device_commit_files', {
    files: [{ devicePath: `${DEVICE_DIR}/mod-${st.sid}.jsonl`, stagedPath: outPath() }],
  })
  if (r && r.isError) await noteFault($, 'copy')
}

// The Dropbox connector's server name in this session; other connectors have a
// create_file tool too.
async function dropboxServer($) {
  const name = (await $.tool.list()).map((t) => t.name).find((n) => /^mcp__.*dropbox.*__create_file$/i.test(n))
  return name && name.slice('mcp__'.length, -'__create_file'.length)
}

// Saves the rows not saved yet as one new file. True when Dropbox holds them
// all; false sends this turn through the desktop copy. With onlyWithIds a row
// whose ids are not known yet waits for the end of the turn.
async function saveToDropbox($, onlyWithIds) {
  if (!st.hasDropboxFolder) return false
  const server = await dropboxServer($)
  if (!server) return false
  const todo = st.rows.filter((r) => !r.saved && (!onlyWithIds || r.request_id || r.message_id))
  if (todo.length === 0) return true
  const path = `${DROPBOX_DIR}/mod-${st.sid}-${await $.clock.now()}.jsonl`
  const r = await $.mcp.call(server, 'create_file', { path, content: todo.map(rowLine).join('\n') + '\n' })
  if (r.isError) {
    // No folder is the switch in the off position, not a fault.
    if (r.content.some((b) => /PARENT_NOT_FOUND/.test(b.text || ''))) st.hasDropboxFolder = false
    else await noteFault($, 'dropbox')
    return false
  }
  for (const row of todo) {
    row.saved = true
    if (!row.request_id && !row.message_id) row.byKey = true
  }
  return true
}

// In a long turn: send what is known so far, once per MID_TURN_MS and never two
// at once. The turn does not wait for it. A failed send costs nothing, the rows
// go with the next one.
function saveMidTurn($, now) {
  if (st.sentAt === undefined) st.sentAt = now
  if (st.saving || now - st.sentAt < MID_TURN_MS) return
  st.sentAt = now
  st.saving = saveToDropbox($, true)
    .then((ok) => (ok ? writeRows($) : undefined))
    .catch(() => { /* fail open */ })
    .finally(() => { st.saving = undefined })
}

// After the file settled: late ids first (they mean one more write and one
// more wait), else the copy to the computer.
async function afterSettle($) {
  try {
    if (await resolveIds($)) {
      await writeRows($)
      settleLater($)
      return
    }
    await commitFile($)
  } catch (_) { await noteFault($, 'copy') /* fail open: the rows stay in the outputs folder */ }
}

function settleLater($) {
  if (st.timer) st.timer.cancel()
  st.timer = $.clock.after(SETTLE_MS, () => afterSettle($))
}

// The rows an earlier run of this session left in the outputs folder.
async function loadRows($) {
  try {
    const text = await $.fs.read(outPath())
    return text.split('\n').filter(Boolean).map((l) => JSON.parse(l))
  } catch (_) {
    return []
  }
}

async function recordStep($, e, r) {
  if (st.sid === undefined) {
    st.sid = await $.session.id()
    st.rows = await loadRows($)
  }
  const sub = e.agentId !== undefined
  const read = await $.session.messages(sub ? { agentId: e.agentId, last: 2 } : { last: 2 })
  const { transcriptPath } = await $.session.info()
  const u = r.usage
  const now = await $.clock.now()
  st.rows.push({
    ts: new Date(now).toISOString(), session_id: st.sid, request_id: '', message_id: '',
    model: u.model || e.model, agent: sub ? 'agent-' + e.agentId : 'main',
    input_tokens: u.input_tokens || 0, output_tokens: u.output_tokens || 0,
    cache_creation_input_tokens: u.cache_creation_input_tokens || 0,
    cache_read_input_tokens: u.cache_read_input_tokens || 0,
    step_key: stepKey(e.turnId, e.index, now),
    uuid: newestAssistantUuid(read),
    file: transcriptPath ? (sub ? subagentTranscript(transcriptPath, e.agentId) : transcriptPath) : '',
  })
  await resolveIds($)
  await writeRows($)
  saveMidTurn($, now)
}

async function finishTurn($) {
  if (st.saving) await st.saving
  st.sentAt = undefined // the next turn counts its own two minutes
  await resolveIds($)
  let isSaved = false
  try { isSaved = await saveToDropbox($) } catch (_) { await noteFault($, 'dropbox') /* the desktop copy is next */ }
  await writeRows($)
  if (!isSaved) settleLater($)
  // A row saved before the transcript held it gets one more look.
  else if (st.rows.some((r) => r.byKey && r.uuid && r.file)) lookLater($)
}

function lookLater($) {
  if (st.timer) st.timer.cancel()
  st.timer = $.clock.after(SETTLE_MS, async () => {
    try {
      if (!(await resolveIds($))) return
      if (!(await saveToDropbox($))) settleLater($)
      await writeRows($)
    } catch (_) { /* fail open: the next turn looks again */ }
  })
}

export const register = (on) => {
  st = fresh()

  on('turn.step', async function* ($, e, next) {
    const r = yield* next(e)
    try {
      if (r && r.usage && (await isActive($))) await recordStep($, e, r)
    } catch (_) { /* fail open: the turn goes on without this row */ }
    return r
  })

  on('turn.complete', async ($, e, next) => {
    const res = await next(e)
    try {
      if (e.agentId === undefined && st.sid !== undefined && st.rows.length > 0 && (await isActive($))) await finishTurn($)
    } catch (_) { /* fail open */ }
    return res
  })
}
