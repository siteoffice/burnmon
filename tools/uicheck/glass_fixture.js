// Made-up data for the group glass: n sessions, a meter, a system sample, the
// helpers of the first session and one background session that Stop can preview.
(function(n){
  var now = Date.now(), iso = function(sec){ return new Date(now - sec * 1000).toISOString(); };
  var names = ['Sample task about a parser with a title that is far too long for one line of any list', 'Second sample task',
    'Write a sample note', 'Check a made-up table', 'Tidy a demo folder'];
  var agents = ['claude-code', 'claude-code', 'cowork', 'codex', 'copilot-cli'];
  var states = ['working', 'blocked', 'working', 'your_turn', 'ended'];
  var rows = [], sessions = [], items = [], lanes = {}, titles = {}, i, m;
  for(i = 0; i < n; i++){
    var id = 'fixture-' + (i < 10 ? '0' : '') + i, k = i % 5, vendor = i === 2 ? 'anthropic' : 'v';
    rows.push({ vendor: vendor, session_id: id, agent: agents[k], project: 'demo-' + (i % 4), model: 'model-a', kind: 'interactive',
      state: 'running', agent_state: states[k], open: states[k] !== 'ended', last_turn: iso(60 * i), turns: 3, tokens: 5000, cost_usd: 0.12 });
    sessions.push({ vendor: vendor, session_id: id, agent: agents[k], project: 'demo-' + (i % 4), stage: 'running', stage_tool: 'go test', context: 60000, context_window: 200000 });
    titles[id] = names[k];
    lanes[id] = [];
    for(m = 0; m < 30; m++) lanes[id].push((m + i * 3) % 11 < 7 ? 2000 + (m * 7 + i * 13) % 23 * 900 : 0);
    if(states[k] === 'blocked') items.push({ kind: 'question', id: 'session:' + vendor + ':' + id, title: 'Made-up question', detail: 'Which of the two sample values counts?',
      since: iso(360), age_seconds: 360, source: 'fixture', group: 'blocked', holds: 1 });
  }
  var sample = { Ts: iso(60), CPUPct: 34, Cores: [10, 20, 30, 40], MemUsedMB: 8000, MemTotalMB: 32000, GPUPct: -1, NetDownBps: 1000, NetUpBps: 500, Disks: [], pressure_score: 20 };
  var tick = { now: now, refresh_ms: 3600000, hist_gap_ms: 25000, headline_today: 1234567, lanes: lanes, titles: titles, sysmon: sample, sysmon_history: [sample],
    process_groups_now: [{ Ts: iso(0), Harness: 'claude', CPUPct: 12, MemMB: 900 }],
    burn: { generated_at: iso(0), window_start: iso(1800), bucket_seconds: 60, sessions: sessions, chart: [] } };
  return window.bdevSections().then(function(p){
    var help = [];
    for(i = 0; i < 8; i++) help.push({ id: 'subagent:' + i, subagent: true, running: i % 2 === 0, children: [] });
    p.reading = { status: 'ok', age_seconds: 0, snapshot: { written_at: iso(0), tick_seconds: 3600, sources: [{ name: 'store', ok: true, read_at: iso(0) }],
      sessions_list: rows, open_sessions: rows.filter(function(r){ return r.open; }), wait_items: items, wait_counts: { blocked: items.length, your_turn: 0 },
      agent_counts: { open: n, working: Math.floor((n * 2 + 4) / 5), blocked: items.length, subagents: 0 },
      meter: { files: 1, five_hour: { pct: 62, written_at: iso(120) }, sessions: [] },
      outcome_items: [{ kind: 'finished', id: 'done-0', title: 'Made-up finished job', since: iso(10800), age_seconds: 10800, source: 'fixture', group: 'done' }],
      agent_sessions: [{ kind: 'background', id: 'made-up-id', session_id: 'fixture-02' }] } };
    p.agent_map = { groups: [{ id: 'none', kind: 'none', label: 'No sprint', cards: [{ id: 'session:v:fixture-00', label: 'demo', children: help }], sessions: 1, subagents: 8 }],
      idle: [], counts: {}, notes: [] };
    p.controls.on.stop = true; p.controls.ready.stop = true;
    window.__bdevEnterFakeMode();
    window.__bdevSections.apply(p);
    window.__bdevPaintFake(tick);
    return n;
  });
})
