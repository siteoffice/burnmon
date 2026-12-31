  // ---- Glass: the new look ------------------------------------------------
  // This part sits at the end of the page's own function, so it reads the same
  // tick, the same snapshot reading and the same numbers as Classic. It adds
  // places and draws; it counts nothing itself.

  // Where each section of the gear shows in Glass. A part that is off leaves
  // every place in its list; an empty tab or view is not offered.
  var GL_PLACES = {
    waits: ['waits'],
    outcomes: ['waits'],
    burn: ['burn'],
    git: ['waits'],
    agents_map: ['crew'],
    sessions_list: ['list'],
    burn_30min: ['lanes', 'burn'],
    vendor_strip: ['totals'],
    activity: ['activity'],
    heatmap: ['activity'],
    turn_ticker: ['turns'],
    system: ['now'],
    process_groups: ['programs'],
    processes: ['programs'],
    todo: ['todo']
  };
  var GL_TABS = [['sessions', 'Sessions'], ['card', 'Card'], ['totals', 'Totals'], ['now', 'Laptop'], ['waits', 'Waits'], ['burn', 'Burn'],
    ['activity', 'Activity'], ['turns', 'Turns'], ['programs', 'Programs'], ['todo', 'To Do']];
  // The names the Classic layout gives the parts, for the reason of a grey tab.
  var GL_PART_NAME = { waits: 'Waits', outcomes: 'Outcomes', git: 'Git', burn: 'Burn', burn_30min: 'Chart', activity: 'Activity',
    heatmap: 'Heatmap', turn_ticker: 'Turn ticker', process_groups: 'Process groups', processes: 'Processes', todo: 'To Do' };
  var GL_WORD = { need: 'needs you', work: 'working', done: 'your turn', idle: 'ended' };
  var GL_TOOL = { 'claude-code': 'Claude Code', cowork: 'Cowork', 'cowork-cloud': 'Cowork (Cloud)', codex: 'Codex', 'copilot-cli': 'Copilot CLI', 'copilot-vscode': 'Copilot in VS Code', hermes: 'Hermes' };
  // The label of the cloud switch in each look: cloudpull.SwitchLabel and CopyLabel.
  var GL_SWITCH = 'Read Cowork (Cloud) sessions', GL_COPY = 'Copy cloud sessions with Claude Code (only when the plugin is missing)';
  // The key of each view stands in the hover text of its button.
  var GL_KEY = { lanes: 'Lanes (L). Flat or 3D: 3', crew: 'Crew (C). Flat or 3D: 3', station: 'Station (S, T for site). Flat or 3D: 3' };
  var GL = { angle: 'iso', flat: false, on: false,tick: null, rows: [], lanes: null, titles: {}, sel: null, view: 'lanes', size: '', scene: null, ready: false, asked: false, apps: null, home: null };

  function isGlass(){ return document.documentElement.classList.contains('look-glass'); }
  function glassInk(){ return isLightTheme() ? '#4f6788' : '#8fa6c4'; }
  // The colour of a measure (--c1 to --c5 of look.css), the same on every tab.
  function glMeasure(name){ return getComputedStyle(document.getElementById('glass')).getPropertyValue(name).trim() || glassInk(); }
  function glOn(){ return !!(GL && GL.on); }
  function gl$(s){ return document.querySelector('#glass ' + s); }
  function glText(el, t){ if(el && el.textContent !== t) el.textContent = t; }
  // A rebuild only when the markup changed, so a tick never drops a hover, a focus or a scroll.
  function glHTML(el, html){ if(el && el.__gl !== html){ el.__gl = html; el.innerHTML = html; return true; } return false; }
  function glPartOn(part){ return secState.parts[part] !== false; }
  function glPlaceOn(place){
    return Object.keys(GL_PLACES).some(function(p){ return GL_PLACES[p].indexOf(place) >= 0 && glPartOn(p); });
  }
  function glSnap(){ return secReading.status === 'ok' ? secReading.snapshot : null; }

  function glassTitlesFor(){
    if(!GL || !GL.on) return [];
    return GL.rows.filter(function(r){ return !GL.titles[r.id]; }).slice(0, 40).map(function(r){ return { v: r.vendor, s: r.id }; });
  }

  // The one list: needs you, your turn, working, ended. Order within a group is Go's.
  function glRows(){
    var snap = glSnap();
    if(!snap) return [];
    var live = {}, burn = GL.tick && GL.tick.burn;
    ((burn && burn.sessions) || []).forEach(function(s){ live[s.vendor + '|' + s.session_id] = s; });
    var fill = {};
    ((snap.meter && snap.meter.sessions) || []).forEach(function(f){ fill[f.session_id] = f.context_pct; });
    var now = Date.now();
    var rows = sesRows(snap).map(function(x){
      var key = x.vendor + '|' + x.session_id;
      var state = x.agent_state || { running: 'working', idle: 'your_turn' }[x.state] || x.state;
      var st = { blocked: 'need', working: 'work', your_turn: 'done' }[state] || 'idle';
      var wait = (snap.wait_items || []).filter(function(it){ return it.id === 'session:' + x.vendor + ':' + x.session_id; })[0] || null;
      var s = live[key] || null;
      var ctx = null;
      if(s && s.context_window > 0) ctx = Math.min(100, Math.round(100 * s.context / s.context_window));
      else if(fill[x.session_id] !== undefined) ctx = Math.round(fill[x.session_id]);
      var age = null;
      if(wait && st === 'need') age = (wait.age_seconds || 0) + (secReading.age_seconds || 0);
      else if(x.last_turn) age = (now - new Date(x.last_turn).getTime()) / 1000;
      return { last: x.last_turn ? Date.parse(x.last_turn) : 0, key: key, id: x.session_id, vendor: x.vendor, st: st, ended: state === 'ended', wait: wait, live: s, ctx: ctx, age: age,
        agent: x.agent, tool: GL_TOOL[x.agent] || x.agent || x.vendor, project: x.project ? secBase(x.project) : 'no project', model: x.model || '', kind: x.kind || '',
        turns: x.turns || 0, tokens: x.tokens || 0, cost: x.no_price ? (x.cost_usd ? fmtCost(x.cost_usd) + ' + no price' : 'no price') : fmtCost(x.cost_usd),
        cloud: x.cloud_age || '', est: !!x.estimated, subagents: x.subagents || 0 };
    });
    var rank = { need: 0, done: 1, work: 2, idle: 3 };
    return rows.map(function(r, i){ return [r, i]; }).sort(function(a, b){ return rank[a[0].st] - rank[b[0].st] || a[1] - b[1]; }).map(function(p){ return p[0]; });
  }
  // The same 8 characters as waits.ShortID: a version 7 id starts with a clock.
  function glShortId(id){
    var u = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/i.exec(id);
    if(!u) return id.slice(-8);
    return u[0].charAt(14) === '7' ? u[0].slice(-8) : u[0].slice(0, 8);
  }
  // Without a title: a cloud session by its time, else tool and short id
  // (internal/sessionname is the Go twin).
  function glTitle(r){
    if(GL.titles[r.id]) return GL.titles[r.id];
    if(r.agent !== 'cowork-cloud') return r.tool + ' ' + glShortId(r.id);
    var at = r.last ? new Date(r.last) : null, two = function(n){ return (n < 10 ? '0' : '') + n; };
    return 'Cloud session' + (at ? ' ' + two(at.getHours()) + ':' + two(at.getMinutes()) : '');
  }
  // No lanes at all means no tick has given them: that is "not measured", not 0.
  function glLane(r){ return (GL.lanes && GL.lanes[r.id]) || []; }
  function glSum(a){ return a.reduce(function(s, v){ return s + v; }, 0); }
  function glAge(sec){ return sec === null ? '' : secDur(sec); }
  function glSelected(){
    var r = GL.rows.filter(function(x){ return x.key === GL.sel; })[0];
    return r || GL.rows[0] || null;
  }
  function glSelect(key){ GL.sel = key; if(GL.size === 'narrow') glTab('card'); glDraw(); }

  // ---- top bar, numbers, foot --------------------------------------------
  function glNumber(id, value, sub, cls){
    var v = gl$('#' + id), s = gl$('#' + id + 'Sub');
    var missing = value === null;
    glText(v, missing ? 'not measured' : value);
    v.className = 'num mono' + (missing ? ' nm' : '') + (!missing && cls ? ' ' + cls : '');
    glText(s, sub);
    s.className = 's ' + (cls || 'm');
    s.title = sub; v.title = missing ? sub : '';
  }
  // The red number counts decisions (internal/waitlist, the count of the
  // Control Centre). Hand steps and briefs stand after it in grey. A list that
  // is missing or old is named, and a count without it never reads as 0.
  function glNeed(snap, why){
    var w = snap && secState.waiting;
    if(!w) return glNumber('glNeed', null, 'needs you: ' + (why || 'no wait count in this snapshot'));
    var oldest = Math.max.apply(null, [0].concat((snap.wait_items || []).filter(function(it){ return secTier(it) === 'blocked'; })
      .map(function(it){ return (it.age_seconds || 0) + (secReading.age_seconds || 0); })));
    var n = w.decisions, sub = 'needs you' + (w.note ? '. ' + w.note : n && oldest ? ', ' + secDur(oldest) : '');
    // Without a tree there is no list and no note about one: the number counts
    // the snapshot only, and the line says so.
    if(!w.note && (w.small === null || w.small === undefined)) sub += ', no list read';
    glNumber('glNeed', w.note && !n ? null : String(n), sub, n ? 'need' : '');
    if(w.small === null || w.small === undefined) return;
    var el = gl$('#glNeedSub'), more = document.createElement('span');
    more.className = 'm';
    more.textContent = ', ' + w.small + ' small things';
    el.appendChild(more);
    el.title = el.textContent;
  }
  function glNumbers(){
    var snap = glSnap(), burn = GL.tick && GL.tick.burn, why = snap ? '' : 'no current snapshot';
    if(burn){
      var rate = burnRate(burn), per = function(v){ return rate.minutes > 0 ? v / rate.minutes : 0; };
      glNumber('glTok', fmtTokens(per(rate.tokens)), 'tokens a minute, last ' + Math.max(1, Math.round(rate.minutes)) + ' min, ' + fmtCost(per(rate.cost)));
    } else glNumber('glTok', null, 'tokens a minute: no tick yet');
    glNeed(snap, why);
    var c = secCounts(snap);
    if(c) glNumber('glWork', String(c.working), 'working', c.working ? 'work' : '');
    else glNumber('glWork', null, 'working: ' + (why || 'needs a newer BurnMon'));
    // The 5 hours when known, else the week: the same reading as BurnMon and the Control Centre.
    var m = (snap && snap.meter) || {}, five = m.five_hour, lim = five || m.seven_day;
    if(lim){
      var at = new Date(lim.written_at).getTime();
      glNumber('glLimit', Math.round(lim.pct) + '%', 'of your ' + (five ? '5 hours' : 'week') + ' used' + (at ? ', ' + secDur((Date.now() - at) / 1000) + ' old' : '') +
        (!five && m.five_hour_passed ? ', the 5 hours have reset' : ''));
    } else glNumber('glLimit', null, '5 h and week: ' + (why || (m.five_hour_passed || m.seven_day_passed ?
      'the limits have reset since the last reading' : 'no meter file of the last 24 hours')));
  }
  function glLoad(){
    var t = function(id){ return document.getElementById(id).textContent; };
    return t('hdrCPU') === '-' ? 'CPU and RAM not measured: no system sample yet' : 'CPU ' + t('hdrCPU') + ', RAM ' + t('hdrRAM') + ', ' + t('pressureChip');
  }
  // Both warnings stand above the page and take their own room, so they cover nothing.
  function glNotice(){
    var box = gl$('.gl-notice'), root = gl$('');
    var lines = Array.prototype.map.call(document.getElementById('cfgNotes').children, function(e){ return e.textContent; });
    var warn = document.querySelector('#secNotice .secnotice');
    if(warn) lines.push(warn.textContent);
    box.hidden = !lines.length;
    glHTML(box, lines.map(function(l){ return '<div>' + esc(l) + '</div>'; }).join(''));
    var top = lines.length ? (box.offsetHeight + 8) + 'px' : '';
    if(root.style.top !== top) root.style.top = top;
  }
  // The total of today stands in the middle of the top bar. In a narrow or low
  // window, or a bar without room for it, it goes to the numbers: never cut.
  function glTotal(){
    var el = document.querySelector('.gl-total'), bar = gl$('.gl-top'), nums = document.querySelector('.gl-nums');
    el.style.marginLeft = '';
    var strip = GL.size === 'narrow' || GL.size === 'low';
    if(!strip){
      if(el.parentNode !== glFrame.mid) glFrame.mid.appendChild(el);
      var free = bar.querySelector('.zf-sp').getBoundingClientRect().width;
      strip = bar.scrollWidth > bar.clientWidth + 1 || free <= 0;
      if(!strip){
        var b = bar.getBoundingClientRect(), r = el.getBoundingClientRect();
        el.style.marginLeft = Math.max(0, Math.min((b.left + b.right) / 2 - r.width / 2 - r.left, free)) + 'px';
      }
    }
    if(strip && el.parentNode !== nums) nums.appendChild(el);
  }
  function glChrome(){
    var t = function(id){ var e = document.getElementById(id); return e && e.style.display !== 'none' ? e.textContent : ''; };
    glText(document.querySelector('.gl-totn'), t('hlToday'));
    glText(document.getElementById('secGlCloudLine'), secState.cloudLine || 'Cowork (Cloud): not measured yet');
    glTotal();
    // The open count and the load stand here too, so a section that is off takes neither away.
    var snap = glSnap(), open = snap ? agentWords(snap).open : 'open sessions not measured: no current snapshot';
    var age = GL.at ? ZLook.updated(GL.at, 'session files on this computer') : '';
    glHTML(gl$('.gl-foot'), [(snap && snap.off_line) || '', t('hdrClock'), age, t('hdrSnapAge'), open, glLoad(), t('hdrBackfillStatus')].filter(Boolean)
      .map(function(s){ return '<span title="' + esc(s) + '">' + esc(s) + '</span>'; }).join(''));
    glNotice();
    var choice = GL.look ? GL.look.theme : document.documentElement.getAttribute('data-uitheme') || 'dark';
    glText(gl$('#glTheme'), 'Theme: ' + choice);
    glFrame.back.disabled = !glBefore.length && !mapOpen && GL.view !== 'station';
  }

  // ---- card ---------------------------------------------------------------
  function glNow(r){
    if(r.wait) return r.wait.detail || r.wait.title || 'Waits for you.';
    var s = r.live;
    if(s && s.stage){
      var since = s.stage_since ? ', ' + secDur((Date.now() - new Date(s.stage_since).getTime()) / 1000) : '';
      return 'Stage: ' + s.stage + (s.stage_tool ? ', ' + s.stage_tool : '') + since + '.';
    }
    if(!GL.lanes) return 'What it does now: not measured, there is no tick yet.';
    if(s || (r.last && Date.now() - r.last < 30 * 60000)) return 'What it does now: not measured: no stage is recorded for this session.';
    return 'What it does now: not measured. It has no turn in the last 30 minutes.';
  }
  // Stop is the one control of today, with its preview. Only a background session of Claude Code has it.
  function glStop(r){
    var ag = r.ended ? null : ctlAgentFor('session:' + r.vendor + ':' + r.id);
    if(ag && ctlState.on.stop && ctlState.ready.stop) return { chips: ctlChips(ag.id), lines: ctlLines(ag.id) };
    var why = !ag ? 'Only a background session of Claude Code can be stopped.' :
      !ctlState.on.stop ? 'Stop is off. Tick it in Settings, tab Controls.' : (ctlState.why.stop || 'Stop is not ready.');
    return { chips: '<button type="button" class="btn no" disabled title="' + esc(why) + '">Stop</button><span class="s m">' + esc(why) + '</span>', lines: '' };
  }
  function glCard(){
    var el = gl$('.gl-card') || document.querySelector('.gl-card'), r = glSelected();
    if(!el) return;
    if(!r){
      glHTML(el, '<h2>No session</h2><p class="m">No open sessions, and none that ended in the last 30 minutes. Read from the live trails of Claude Code, Codex, Copilot and Hermes on this computer.</p>');
      return;
    }
    var title = glTitle(r), stop = glStop(r);
    var about = [r.project, r.model || 'model not measured', r.kind, r.turns + ' turns', fmtTokens(r.tokens) + ' tokens', r.cost,
      r.ctx === null ? 'context not measured' : 'context ' + r.ctx + '%', r.cloud, r.est ? 'estimated state' : ''].filter(Boolean).join(' · ');
    var changed = glHTML(el, '<div class="row nw"><span class="st ' + (r.st === 'idle' ? '' : r.st) + '">' + GL_WORD[r.st] + '</span><span class="s m">' + esc(r.tool) + '</span><span class="sp"></span><span class="s m">' + esc(glAge(r.age)) + '</span></div>' +
      '<h1 title="' + esc(title) + '">' + esc(title) + '</h1>' +
      (stop.lines ? stop.lines : '<p class="cut" title="' + esc(glNow(r)) + '">' + esc(glNow(r)) + '</p>') +
      '<div class="row">' + stop.chips + '</div>' +
      '<p class="s m"' + (r.est ? ' title="' + esc(AGENT_EST_TIP) + '"' : '') + '>' + esc(about) + '</p>');
    if(changed) ctlFill();
  }

  // ---- list ---------------------------------------------------------------
  function glList(){
    var el = document.querySelector('.gl-list');
    if(!el) return;
    if(!glSnap()){ glHTML(el, '<p class="m">' + esc(secNoSnap()) + '</p>'); return; }
    var w = agentWords(glSnap()), sel = glSelected();
    var head = '<div class="gl-head s m" title="' + esc(w.tip) + '"><span>' + esc(w.open) + '</span><span>' + esc(w.subs) + '</span><span class="sp"></span><span>tokens, last 30 min</span></div>';
    glHTML(el, head + (GL.rows.length ? GL.rows.map(function(r, i){
      var t = glTitle(r), tool = r.tool + (r.cloud ? ' · ' + r.cloud : ''), word = GL_WORD[r.st] + (r.est ? ' (estimated)' : '');
      var tip = [word, r.cloud, r.est ? AGENT_EST_TIP : ''].filter(Boolean).join('. ');
      var tok = GL.lanes ? fmtTokens(glSum(glLane(r))) : 'not measured';
      return '<button type="button" class="gl-row" data-row="' + esc(r.key) + '" aria-pressed="' + (sel && sel.key === r.key) + '">' +
        '<span class="st ' + (r.st === 'idle' ? '' : r.st) + '" title="' + esc(tip) + '">' + (GL.rows.length > 6 && i < 14 ? (i + 1) + ' ' : '') + word + '</span>' +
        '<span title="' + esc(t) + '">' + esc(t) + '</span><span class="s m" title="' + esc(tool) + '">' + esc(tool) + '</span>' +
        '<span class="row nw s">' + (r.ctx === null ? '<span class="m" title="context not measured">context not measured</span>' :
          '<span class="m">context</span><span class="bar" style="flex:1" title="' + r.ctx + '%"><i style="width:' + r.ctx + '%"></i></span>') + '</span>' +
        '<span class="mono s r" title="' + (GL.lanes ? 'tokens in the last 30 minutes' : 'tokens not measured: no tick yet') + '">' + esc(tok) + '</span></button>';
    }).join('') : '<p class="m">No session.</p>') + glEnded());
  }
  // Sprints and failed checks, and the unattended runs, newest first.
  var GL_ENDED = 8;
  function glEnded(){
    var snap = glSnap() || {};
    var items = (snap.outcome_items || []).map(function(it){
      return {kind: it.kind, title: it.title || it.id, age: (it.age_seconds || 0) + (secReading.age_seconds || 0)};
    }).concat((snap.ended_runs || []).map(function(r){
      return {kind: 'run', title: (r.project || 'no project') + ', ' + r.turns + ' turns', age: (Date.now() - Date.parse(r.ended)) / 1000};
    })).sort(function(a, b){ return a.age - b.age; });
    return '<div class="gl-ended"><h3 class="s">Ended in the last 24 hours: sprints and unattended runs</h3>' + (items.length ? items.slice(0, GL_ENDED).map(function(it){
      return '<div class="gl-end s"><span class="st done">' + esc(it.kind) + '</span><span title="' + esc(it.title) + '">' + esc(it.title) + '</span>' +
        '<span class="m r">' + esc(secDur(it.age)) + ' ago</span></div>';
    }).join('') + (items.length > GL_ENDED ? '<p class="s m">and ' + (items.length - GL_ENDED) + ' more</p>' : '') : '<p class="s m">Nothing ended in the last 24 hours.</p>') +
      '<p class="s m">Other ended chats show for 30 minutes only.</p></div>';
  }

  // ---- scene --------------------------------------------------------------
  function glViewOn(v){ return v === 'station' || glPlaceOn(v); }
  function glShownView(){
    return glViewOn(GL.view) ? GL.view : ['lanes', 'crew', 'station'].filter(glViewOn)[0];
  }
  // The flat picture of the lanes, from the same numbers. It stays without WebGL.
  function glFlatLanes(){
    var list = GL.rows.slice(0, 14), sel = glSelected(), max = 1;
    list.forEach(function(r){ glLane(r).forEach(function(v){ if(v > max) max = v; }); });
    if(!list.length) return '<div class="gl-empty m"><p>An empty floor: no session in the last 30 minutes.</p></div>';
    return list.map(function(r, i){
      var bars = glLane(r).map(function(v, k){
        var h = v ? Math.max(1, 24 * v / max) : 0;
        return h ? '<rect x="' + (k * 10) + '" y="' + (24 - h) + '" width="8" height="' + h + '"></rect>' : '';
      }).join('');
      var t = glTitle(r), who = glWho2(r);
      return '<button type="button" class="gl-lane" data-row="' + esc(r.key) + '" aria-pressed="' + (sel && sel.key === r.key) + '">' +
        '<span class="gl-name" title="' + esc(t + ' · ' + who) + '"><b class="cut">' + (list.length > 6 ? (i + 1) + ' ' : '') + esc(t) + '</b><small class="cut m">' + esc(who) + '</small></span>' +
        '<span class="st ' + (r.st === 'idle' ? '' : r.st) + '">' + GL_WORD[r.st] + '</span>' +
        '<svg viewBox="0 0 300 24" preserveAspectRatio="none" role="img" aria-label="tokens a minute, last 30 minutes' + (GL.lanes ? '' : ': not measured') + '">' + bars + '</svg></button>';
    }).join('');
  }
  // Who a lane is for, under its title.
  function glWho2(r){ return r.tool + ' · ' + r.project; }
  // Which tools keep no record of the helpers they start (docs\relation_graph.md).
  var GL_NO_HELPERS = { codex: 1, 'copilot-cli': 1, 'copilot-vscode': 1 };
  // The helpers of each session: the subagent cards under its card in the agent map.
  function glHelpers(){
    var out = {};
    function under(card, list){
      (card.children || []).forEach(function(c){
        if(c.subagent) list.push(c.waits_on_you ? 'need' : c.running ? 'work' : 'idle');
        under(c, list);
      });
    }
    (function walk(cards){
      (cards || []).forEach(function(c){
        if(!c.subagent){ var list = []; under(c, list); out[c.id] = list; }
        walk(c.children);
      });
    })([].concat.apply([], ((secAgentMap && secAgentMap.groups) || []).map(function(g){ return g.cards || []; })));
    return out;
  }
  // One box per project, in the order of the list.
  function glCrewModel(){
    var help = glHelpers(), boxes = [], by = {};
    GL.rows.forEach(function(r, i){
      if(!by[r.project]) boxes.push(by[r.project] = { name: r.project, robots: [] });
      by[r.project].robots.push({ row: r, i: i, h: help['session:' + r.vendor + ':' + r.id] || [] });
    });
    return boxes;
  }
  // One word for a helper of a session, the plain one when plain words are on.
  function glSubWord(n){ var w = secState.plain ? 'helper' : 'subagent'; return n === 1 ? w : w + 's'; }
  function glHelperText(h){
    if(!h.length) return '';
    var n = function(st){ return h.filter(function(x){ return x === st; }).length; };
    return h.length + ' ' + glSubWord(h.length) + ', ' + n('work') + ' working' + (n('need') ? ', ' + n('need') + ' needs you' : '');
  }
  function glCrewNote(){
    var seen = {};
    var notes = GL.rows.filter(function(r){ if(!GL_NO_HELPERS[r.agent] || seen[r.agent]) return false; return seen[r.agent] = true; })
      .map(function(r){ return r.tool + ' does not show its ' + glSubWord(2) + '.'; });
    if(GL.rows.length && !secAgentMap) notes.push((secState.plain ? 'Helpers' : 'Subagents') + ': not measured, there is no current agent map.');
    return notes.join(' ');
  }
  function glFlatCrew(){
    var boxes = glCrewModel();
    if(!boxes.length) return '<div class="gl-empty m"><p>No session, so no crew.</p></div>';
    return '<div class="gl-crew">' + boxes.map(function(b){
      return '<div class="gl-box"><h3 class="cut" title="' + esc(b.name) + '">' + esc(b.name) + '</h3>' + b.robots.map(function(x){
        var r = x.row, t = glTitle(r), help = glHelperText(x.h);
        return '<button type="button" data-row="' + esc(r.key) + '"><span class="st ' + (r.st === 'idle' ? '' : r.st) + '">' + GL_WORD[r.st] + '</span><span class="cut" title="' + esc(t) + '">' + esc(t) + '</span>' +
          (help ? '<span class="s m gl-help">' + esc(help) + '</span>' : '') + '</button>';
      }).join('') + '</div>';
    }).join('') + '</div>';
  }
  var glPaneWatch = null;
  function glDropScene(){
    if(!GL.scene) return;
    glPaneWatch.disconnect();
    var cv = GL.scene.canvas;
    GL.scene.dispose();
    GL.scene = null;
    if(cv.parentNode) cv.parentNode.removeChild(cv);
    var labels = gl$('.gl-labels');
    labels.__gl = null; labels.innerHTML = '';
    gl$('.gl-3d').style.bottom = '';
    gl$('.gl-scene').classList.remove('has3d');
  }
  // The names of the lanes stand in a strip of their own under the picture, so
  // they never lie over the bars. Each stands under its lane; with lanes close
  // together they take turns in up to four rows. A name is never hidden.
  function glPlaceLanes(o){
    var els = gl$('.gl-labels').children, stage = gl$('.gl-stage'), pic = gl$('.gl-3d'), n = els.length;
    var W = stage.clientWidth, H = stage.clientHeight, key = W + 'x' + H + '/' + n;
    var apart = function(){ return n > 1 ? Math.abs(o.foot(1)[0] - o.foot(0)[0]) : W; };
    // Rows only go up for one window and one set of lanes: the strip changes
    // the picture a little, and the names must not jump between two layouts.
    if(stage.__names !== key){ stage.__names = key; stage.__rows = 1; }
    // Two rows leave the picture its room; a third comes only when two would
    // give a name less than 90 px.
    var need = Math.min(4, Math.ceil(196 / (apart() || W)));
    if(need > 2 && 2 * apart() - 6 >= 90) need = 2;
    // A low window keeps one row while a name still has room to be read.
    if(window.innerHeight < 1000 && apart() >= 130) need = 1;
    stage.__rows = Math.max(stage.__rows, need);
    var rows = stage.__rows, high, band;
    var size = function(el){ el.classList.toggle('tight', rows > 1); el.style.visibility = 'visible'; return el.offsetHeight; };
    for(;;){
      high = Math.max.apply(null, [0].concat(Array.prototype.map.call(els, size)));
      band = rows * (high + 2) + 2;
      if(rows === 1 || band <= .45 * H) break;
      rows--; // a low window: the picture keeps its room
    }
    // The picture ends above the strip; it draws itself again at its new size.
    if(pic.style.bottom !== band + 'px') pic.style.bottom = band + 'px';
    var space = apart();
    Array.prototype.forEach.call(els, function(el, i){
      var x = o.foot(i)[0];
      // A name pushed in from the edge stays clear of the next one in its row.
      var most = rows * space - 6;
      el.style.maxWidth = Math.min(260, most, Math.min(x, W - x) + most / 2) + 'px';
      var w = el.offsetWidth;
      x = Math.max(w / 2, Math.min(W - w / 2, x));
      el.style.transform = 'translate(' + x + 'px,' + (H - band + 2 + (i % rows) * (high + 2)) + 'px) translate(-50%,0)';
    });
  }
  // Puts each name at its place in the drawn picture.
  // With no session a line says why, under the empty lanes or boxes.
  function glPlaceNote(o){
    var el = gl$('.gl-labels .note'), stage = gl$('.gl-stage');
    if(!el) return false;
    var y = o.kind === 'lanes' ? o.foot(0)[1] + 24 : o.boxAt(0)[1] + 8;
    el.style.visibility = 'visible';
    el.style.transform = 'translate(' + stage.clientWidth / 2 + 'px,' + Math.min(y, stage.clientHeight - el.offsetHeight - 2) + 'px) translate(-50%,0)';
    return true;
  }
  function glPlaceLabels(o){
    if(o.bare) return;
    var pic = gl$('.gl-3d');
    if(!GL.rows.length){
      if(pic.style.bottom) pic.style.bottom = '';
      glPlaceNote(o);
      return;
    }
    if(o.kind === 'lanes'){ glPlaceLanes(o); return; }
    var els = gl$('.gl-labels').children, box = Math.max(48, o.boxWidth() - 4), room = box / o.slots();
    // Two robots side by side are closer than a share of the front edge: their
    // names get the room between them.
    var spots = [];
    for(var k = 0; k < els.length; k++){
      var a = els[k].getAttribute('data-at');
      if(a.charAt(0) === 'r') spots.push(o.at(+a.slice(1)));
    }
    spots.forEach(function(p, i){ spots.slice(i + 1).forEach(function(q){
      if(Math.abs(p[1] - q[1]) < 20) room = Math.min(room, Math.abs(p[0] - q[0]) - 4);
    }); });
    room = Math.max(28, room);
    for(var i = 0; i < els.length; i++){
      var at = els[i].getAttribute('data-at'), n = +at.slice(1), isBox = at.charAt(0) === 'b', p = isBox ? o.boxAt(n) : o.at(n);
      els[i].style.maxWidth = (isBox ? Math.min(box, 272) : room) + 'px';
      if(isBox) els[i].style.width = els[i].querySelector('.nm') ? els[i].style.maxWidth : '';
      els[i].style.visibility = p[2] && !o.crowded ? 'visible' : 'hidden';
      // A box name hangs under its front edge, clear of the helpers; a robot name sits above the robot.
      els[i].style.transform = 'translate(' + p[0] + 'px,' + p[1] + 'px) translate(-50%,' + (isBox ? '0' : '-100%') + ')';
    }
  }
  // One scene lives at a time, on one canvas behind the whole window: the lanes
  // or the crew, or the bare floor under the Station and the flat pictures. It
  // is drawn through the place of the picture, so floor and scene are one room.
  function glScene3d(kind, bare){
    if(GL.scene && GL.scene.kind !== kind) glDropScene();
    var make = kind === 'crew' ? window.ZGlassCrew : window.ZGlassLanes;
    if(!GL.ready || typeof make !== 'function'){ glDropScene(); return null; }
    if(!GL.scene){
      var cv = document.createElement('canvas'), root = gl$(''), pic = gl$('.gl-3d');
      cv.className = 'gl-room';
      cv.setAttribute('aria-hidden', 'true');
      root.insertBefore(cv, root.firstChild);
      var o = make(cv);
      // Without WebGL the flat picture stays, and the base is not asked again.
      if(!o.ok){ GL.ready = false; cv.parentNode.removeChild(cv); return null; }
      o.canvas = cv; o.kind = kind; o.rows = [];
      // The lanes end above the lower part of their lens: there lie the empty
      // floor and, out of sight, nothing else.
      var part = kind === 'lanes' ? .8 : 1;
      o.view = function(){
        var p = pic.getBoundingClientRect(), c = cv.getBoundingClientRect();
        return {x: p.left - c.left, y: p.top - c.top, w: p.width || 1, h: (p.height || 1) / part};
      };
      glPaneWatch = new ResizeObserver(function(){ if(o.lens()) o.dirty = 60; });
      glPaneWatch.observe(pic);
      o.onframe = function(){
        gl$('.gl-scene').classList.toggle('has3d', !o.bare && !o.crowded);
        glPlaceLabels(o);
      };
      o.themed = gl$('').getAttribute('data-t');
      o.theme(o.themed);
      GL.scene = o;
      o.start();
      glCover();
    }
    var sc = GL.scene;
    sc.bare = !!bare;
    // A floor with nothing on it stands still.
    sc.move = !bare && glMoves() && !matchMedia('(prefers-reduced-motion: reduce)').matches;
    sc.dirty = 60;
    gl$('.gl-scene').classList.toggle('has3d', !bare && !sc.crowded);
    return sc;
  }
  gl$('.gl-3d').addEventListener('click', function(e){
    var sc = GL.scene;
    if(!sc || sc.bare) return;
    var box = gl$('.gl-3d').getBoundingClientRect(), r = sc.rows[sc.pick(e.clientX - box.left, e.clientY - box.top)];
    if(r) glSelect(r.key);
  });
  function glRobotLabel(r, at, inner){
    var sel = glSelected(), t = glTitle(r);
    return '<button type="button" class="lb ' + r.st + '" data-at="r' + at + '" data-row="' + esc(r.key) + '" title="' + esc(t) + '" aria-pressed="' + (!!sel && sel.key === r.key) + '">' + inner + '</button>';
  }
  var GL_NOBODY = '<span class="lb note">no session in the last 30 minutes</span>';
  function glLanes3d(){
    var o = glScene3d('lanes');
    if(!o) return;
    var list = o.rows = GL.rows.slice(0, 14);
    o.set(list.map(function(r){ var m = glLane(r); return { st: r.st, m: m.length ? m : new Array(30).fill(0) }; }));
    var sel = glSelected();
    glHTML(gl$('.gl-labels'), !list.length ? GL_NOBODY : list.map(function(r, i){
      var t = glTitle(r), who = glWho2(r);
      return '<button type="button" class="lb ' + r.st + '" data-row="' + esc(r.key) + '" title="' + esc(t + ' · ' + who + ' · ' + GL_WORD[r.st]) + '" aria-pressed="' + (!!sel && sel.key === r.key) + '">' +
        '<b class="cut">' + (list.length > 6 ? (i + 1) + ' ' : '') + esc(t) + '</b><span class="cut who">' + esc(who) + '</span><span class="state">' + GL_WORD[r.st] + '</span></button>';
    }).join(''));
  }
  // In 3D a box holds 4 robots and a robot 6 helpers; the rest is a number.
  function glCrew3d(){
    var o = glScene3d('crew');
    if(!o) return;
    var boxes = glCrewModel(), rows = [], labels = [];
    var named = GL.rows.length <= o.named, most = 0;
    var model = boxes.map(function(b, i){
      var more = [], hidden = 0, names = [];
      var robots = b.robots.slice(0, 4).map(function(x){
        // Few sessions: the state in words. More: the number of the list row.
        var tag = GL.rows.length <= 6 ? GL_WORD[x.row.st] : x.i + 1, t = glTitle(x.row);
        labels.push(glRobotLabel(x.row, rows.length, '<b>' + tag + '</b>'));
        // Its title stands under the box, with the same state or number.
        if(named) names.push('<span class="nm" role="button" tabindex="0" data-row="' + esc(x.row.key) + '" title="' + esc(t) + '"><span class="st ' + (x.row.st === 'idle' ? '' : x.row.st) + '">' + (GL.rows.length <= 6 ? '' : tag) + '</span><span class="tx">' + esc(t) + '</span></span>');
        rows.push(x.row);
        hidden += Math.max(0, x.h.length - 6);
        return { st: x.row.st, h: x.h.slice(0, 6) };
      });
      if(b.robots.length > 4) more.push('+' + (b.robots.length - 4) + ' more');
      if(hidden) more.push('+' + hidden + ' ' + glSubWord(hidden));
      most = Math.max(most, names.length);
      labels.push('<span class="lb box' + (names.length > 2 ? ' many' : '') + '" data-at="b' + i + '" title="' + esc(b.name) + '"><b class="cut">' + esc(b.name) + '</b><span class="m">' + esc(more.join(', ')) + '</span>' + names.join('') + '</span>');
      return { robots: robots };
    });
    o.rows = rows;
    // A name takes two lines; with three or four in a box, one.
    o.under = 40 + most * (most > 2 ? 20 : 47);
    o.over = 44;
    o.set(model);
    glHTML(gl$('.gl-labels'), labels.length ? labels.join('') : GL_NOBODY);
  }
  // The full map covers the window: nothing draws behind it.
  var glMapEl = document.getElementById('mapOverlay');
  function glCover(){ if(GL.scene) GL.scene.off = glMapEl.classList.contains('on'); }
  new MutationObserver(function(){
    glCover();
    var on = glMapEl.classList.contains('on');
    if(on) glMapPlace();
    // Back closes the map, so it is on as soon as the map is.
    if(glOn()) glFrame.back.disabled = !on && !glBefore.length && GL.view !== 'station';
  }).observe(glMapEl, { attributes: true, attributeFilter: ['class'] });
  // The full map takes the place under the top bar, as wide as the frame.
  function glMapPlace(){
    var s = glMapEl.style, bar = glOn() ? gl$('.gl-top').getBoundingClientRect() : null;
    s.top = bar ? Math.round(bar.bottom + 8) + 'px' : '';
    s.left = bar ? Math.round(bar.left) + 'px' : '';
    s.right = bar ? Math.round(document.documentElement.clientWidth - bar.right) + 'px' : '';
    s.bottom = bar ? '8px' : '';
  }
  window.addEventListener('resize', function(){ if(glMapEl.classList.contains('on')) glMapPlace(); });
  window.__bdevGlassRoom = function(){ return GL.scene; };
  window.__bdevGlassOutside = function(){ return GL.scene && GL.scene.outside ? GL.scene.outside() : null; };
  window.__bdevGlassFrames = function(){ return GL.scene ? GL.scene.R.info.render.frame : null; };
  window.__bdevGlassCamera = function(){ return GL.scene ? GL.scene.C.position.toArray() : null; };

  // ---- the full map ------------------------------------------------------
  // Glass draws the layout of Go in columns: an empty column folds away, the
  // rows take the whole height, and a link moves only where work goes on.
  // Classic keeps its own map (mapRender in page.html).
  // A session is called in the map and in the Burn legend as in the list. A
  // session the list does not hold keeps the name Go gave its box.
  function glMapNames(L){
    ((L && L.boxes) || []).forEach(function(b){
      if(b.kind !== 'session') return;
      var row = GL.rows.filter(function(r){ return 'session:' + r.vendor + ':' + r.id === b.id; })[0];
      if(row) b.title = glTitle(row);
    });
  }
  function glSessionName(sid){
    var row = GL.on ? GL.rows.filter(function(r){ return r.id === sid; })[0] : null;
    return row ? glTitle(row) : '';
  }
  var GL_MAP_ST = { blocked: 'need', working: 'work', your_turn: 'done', done: 'done' };
  function glMapState(b){ return !b ? '' : b.waits_on_you ? 'need' : GL_MAP_ST[b.wait] || ''; }
  function glBot(st){
    return '<svg class="gl-bot" viewBox="0 0 26 26" aria-hidden="true"><rect class="shell" x="6" y="14" width="14" height="10" rx="4"/><rect class="face" x="7" y="9" width="12" height="7" rx="3"/>' +
      '<circle class="eye" cx="11" cy="12.5" r="1.2"/><circle class="eye" cx="15" cy="12.5" r="1.2"/><path d="M4 10a9 8 0 0 1 18 0z" fill="var(--' + (st || 'idle') + ')"/></svg>';
  }
  function glMapNode(b, L, sel){
    var st = glMapState(b), frame = (L.frames || []).filter(function(f){ return f.id === b.group && f.kind !== 'none' && !f.folded; })[0];
    var row = b.kind === 'session' ? GL.rows.filter(function(r){ return 'session:' + r.vendor + ':' + r.id === b.id; })[0] : null;
    var line = [b.line, b.tool].filter(Boolean).join(' · '), ctx = row && row.ctx !== null ? row.ctx : null;
    var tip = [b.title, b.pill, line, ctx === null ? '' : 'context ' + ctx + '%', frame ? frame.label : ''].filter(Boolean).join('. ');
    return '<button type="button" class="g gl-node ' + st + (b.id === mapSel ? ' sel' : '') + (sel && !sel[b.id] ? ' dim' : '') + '" data-box="' + esc(b.id) + '" aria-pressed="' + (b.id === mapSel) + '" title="' + esc(tip) + '">' +
      '<span class="gl-hd">' + (b.kind === 'session' || b.kind === 'sub' ? glBot(st) : '') + '<b class="cut">' + esc(b.title) + '</b></span>' +
      (b.pill ? '<span class="st ' + st + '">' + esc(b.pill) + '</span>' : '') +
      (line ? '<span class="cut m">' + esc(line) + '</span>' : '') +
      (frame ? '<span class="cut m gl-frame">' + esc(frame.label) + '</span>' : '') +
      (ctx === null ? '' : '<span class="bar" title="context used ' + ctx + '%"><i style="width:' + ctx + '%"></i></span>') + '</button>';
  }
  // A link over a column with cards runs level through a free height between
  // them, and bends only in the gaps beside the columns. The end of the path is
  // left to the caller.
  function glMapAround(at, x1, y1, x2, y2){
    var lo = Math.min(x1, x2), hi = Math.max(x1, x2), taken = [], left = hi, right = lo;
    Object.keys(at).forEach(function(id){
      var e = at[id], x = 0, y = 0;
      for(var n = e; n && !n.classList.contains('gl-plane'); n = n.offsetParent){ x += n.offsetLeft; y += n.offsetTop; }
      if(x < lo - 1 || x + e.offsetWidth > hi + 1) return;
      left = Math.min(left, x); right = Math.max(right, x + e.offsetWidth);
      taken.push([y - 5, y + e.offsetHeight + 5]);
    });
    if(!taken.length) return '';
    taken.sort(function(a, b){ return a[0] - b[0]; });
    var want = (y1 + y2) / 2, best = null, free = -1e4;
    taken.concat([[1e4, 1e4]]).forEach(function(t){
      if(t[0] > free){
        var y = Math.max(free, Math.min(t[0], want));
        if(best === null || Math.abs(y - want) < Math.abs(best - want)) best = y;
      }
      free = Math.max(free, t[1]);
    });
    var near = x2 > x1 ? left : right, far = x2 > x1 ? right : left;
    var a = (x1 + near) / 2, b = (far + x2) / 2;
    return 'C' + a + ' ' + y1 + ' ' + a + ' ' + best + ' ' + near + ' ' + best + ' L' + far + ' ' + best +
      ' C' + b + ' ' + best + ' ' + b + ' ' + y2;
  }
  function glMapLinks(plane, L, boxes){
    var at = {}, first = {};
    Array.prototype.forEach.call(plane.querySelectorAll('.gl-node'), function(e){ at[e.getAttribute('data-box')] = e; });
    // A frame that waits has its line from the first box inside it.
    (L.boxes || []).slice().sort(function(a, b){ return a.column - b.column || a.row - b.row; })
      .forEach(function(b){ if(b.group && !first[b.group]) first[b.group] = b.id; });
    var pos = function(e){
      var x = 0, y = 0;
      for(var n = e; n && n !== plane; n = n.offsetParent){ x += n.offsetLeft; y += n.offsetTop; }
      return { x: x, y: y + e.offsetHeight / 2, w: e.offsetWidth };
    };
    var out = '';
    (L.lines || []).forEach(function(ln){
      var from = at[ln.from] ? ln.from : first[ln.from], a = at[from], b = at[ln.to];
      if(!a || !b) return;
      var p = pos(a), q = pos(b), x1 = p.x + p.w, x2 = q.x, bend;
      if(q.x < p.x){ x1 = p.x; x2 = q.x + q.w; }
      if(q.x === p.x){ x1 = p.x; bend = 'C' + (x1 - 32) + ' ' + p.y + ' ' + (x1 - 32) + ' ' + q.y; }
      else { var m = (x2 - x1) / 2; bend = 'C' + (x1 + m) + ' ' + p.y + ' ' + (x2 - m) + ' ' + q.y; }
      bend = glMapAround(at, x1, p.y, x2, q.y) || bend;
      var st = ln.you ? glMapState(boxes[from]) || 'done' : glMapState(boxes[ln.to]) || glMapState(boxes[from]);
      var d = 'M' + x1 + ' ' + p.y + ' ' + bend + ' ' + x2 + ' ' + q.y;
      var dim = mapSel && from !== mapSel && ln.to !== mapSel ? ' dim' : '';
      out += (st ? '<path class="gl-glow ' + st + dim + '" d="' + d + '"/>' : '') +
        '<path class="gl-line ' + st + dim + (ln.style === 'dotted' ? ' dotted' : '') + '" d="' + d + '"><title>' + esc(ln.word) + '</title></path>' +
        (st === 'work' ? '<path class="gl-run work' + dim + '" data-to="' + esc(ln.to) + '" d="' + d + '"/>' : '');
    });
    plane.querySelector('.gl-links').innerHTML = out;
  }
  function glMapMoves(){ return glMoves() && !matchMedia('(prefers-reduced-motion: reduce)').matches; }
  function glMapDraw(stage, L){
    var scroll = document.getElementById('mapScroll'), top = scroll.scrollTop, boxes = {}, related = null;
    (L.boxes || []).forEach(function(b){ boxes[b.id] = b; });
    if(mapSel && boxes[mapSel]){
      related = {};
      related[mapSel] = true;
      (L.lines || []).forEach(function(ln){ if(ln.from === mapSel || ln.to === mapSel) related[ln.from] = related[ln.to] = true; });
    }
    var cols = (L.columns || []).map(function(name, i){
      return { name: name, boxes: (L.boxes || []).filter(function(b){ return b.column === i; }).sort(function(a, b){ return a.row - b.row; }) };
    }).filter(function(c){ return c.boxes.length; });
    stage.style.width = stage.style.height = stage.style.zoom = '';
    stage.innerHTML = '<div class="kit gl-plane' + (glMapMoves() ? '' : ' still') + (cols.some(function(c){ return c.boxes.length > 5; }) ? ' dense' : '') + '" data-t="' + gl$('').getAttribute('data-t') + '" style="--n:' + cols.length + '">' +
      '<svg class="gl-links" aria-hidden="true"></svg>' +
      cols.map(function(c){ return '<h3 class="cut" title="' + esc(c.name) + '">' + esc(c.name) + '</h3>'; }).join('') +
      cols.map(function(c){ return '<div class="gl-col">' + c.boxes.map(function(b){ return glMapNode(b, L, related); }).join('') + '</div>'; }).join('') + '</div>';
    glMapLinks(stage.firstChild, L, boxes);
    scroll.scrollTop = top;
  }
  // The map tilts with the mouse by the same angles as the 3D scenes.
  (function(){
    var area = document.getElementById('mapScroll');
    var tilt = function(t){ var p = area.querySelector('.gl-plane'); if(p) p.style.transform = t; };
    area.addEventListener('pointermove', function(e){
      var b = area.getBoundingClientRect(), clamp = function(v){ return Math.max(-.5, Math.min(.5, v)); };
      var deg = function(v){ return Math.round(v * 10) / 10 + 'deg'; };
      var x = clamp((e.clientX - b.left) / b.width - .5), y = clamp((e.clientY - b.top) / b.height - .5);
      tilt(glOn() && glMapMoves() ? 'rotateY(' + deg(x * 5) + ') rotateX(' + deg(-y * 4) + ')' : '');
    });
    area.addEventListener('pointerleave', function(){ tilt(''); });
  })();
  // The Station of today, inside the scene. The full window one covers it.
  function glStation(view){
    gl$('.gl-station').hidden = view !== 'station';
    if(view !== 'station'){ if(stationMode && stationMode !== 'full') closeStation(); return; }
    if(!stationMode && !mapOpen && !document.hidden) openStation(GL.angle);
  }
  function glScene(){
    var view = glShownView(), still = gl$('.gl-still');
    Array.prototype.forEach.call(document.querySelectorAll('#glass [data-view]'), function(b){
      var v = b.getAttribute('data-view'), on = glViewOn(v);
      b.setAttribute('aria-pressed', v === view);
      b.disabled = !on;
      b.title = on ? GL_KEY[v] : 'Off in Settings';
    });
    gl$('#glMap').hidden = view !== 'crew';
    gl$('.gl-scene').classList.toggle('flat', GL.flat && view !== 'station');
    var note = view === 'lanes' && GL.rows.length > 14 ? (GL.rows.length - 14) + ' more in the list' : view === 'crew' ? glCrewNote() : '';
    glText(gl$('.gl-more'), note);
    gl$('.gl-more').title = note;
    glStation(view);
    glHTML(still, view === 'lanes' ? glFlatLanes() : view === 'crew' ? glFlatCrew() : '');
    if(view !== 'station' && !GL.flat){
      if(view === 'lanes') glLanes3d(); else glCrew3d();
    } else {
      // The floor stays behind the Station and the flat pictures.
      glScene3d(GL.scene ? GL.scene.kind : 'lanes', true);
      var labels = gl$('.gl-labels');
      labels.__gl = null; labels.innerHTML = '';
      gl$('.gl-3d').style.bottom = '';
    }
  }
  function glSetView(v, back){
    if(!glViewOn(v)) return;
    if(!back && v !== GL.view){ glBefore.push(GL.view); if(glBefore.length > 20) glBefore.shift(); }
    GL.view = v;
    document.documentElement.setAttribute('data-scene', v);
    if(window.bdevSetSceneView) window.bdevSetSceneView(v);
    glDraw();
  }

  // ---- bench and layout ---------------------------------------------------
  // With room the totals stand open as a pane of their own.
  function glPane(){ return GL.size === 'tall' || GL.size === 'mid1'; }
  // Totals and the laptop read no Classic part, so no Classic part hides them.
  function glTabOn(id){
    if(id === 'sessions') return (GL.size === 'low' || GL.size === 'narrow') && glPartOn('sessions_list');
    if(id === 'card') return GL.size === 'narrow';
    if(id === 'totals' || id === 'now') return true;
    return glPlaceOn(id);
  }
  // Whether the bar holds the tab. A panel tab stays in it when its parts are
  // off, in grey.
  function glTabIn(id){
    if(id === 'sessions' || id === 'card') return glTabOn(id);
    return !(id === 'totals' && glPane());
  }
  function glWhyOff(id){
    var names = Object.keys(GL_PLACES).filter(function(p){ return GL_PLACES[p].indexOf(id) >= 0; }).map(function(p){ return GL_PART_NAME[p] || p; });
    return 'Switched off in the Classic layout: ' + names.join(', ') + '. Choose Classic in Settings to switch it on.';
  }
  function glTab(id){
    gl$('').setAttribute('data-tab', id);
    glTabs();
    // The charts of a tab that was hidden were drawn without a size.
    window.dispatchEvent(new Event('resize'));
    if(typeof lastHeatmapPayload !== 'undefined'){ renderHeatmap(lastHeatmapPayload); renderHarnessHeatmap(lastProcessGroupsHistory); }
  }
  function glTabs(){
    var root = gl$('');
    // The order and the choice of the settings; the two size tabs stay in front,
    // and Totals is first until the list says otherwise.
    var saved = (document.documentElement.getAttribute('data-tabs') || '').split(',').filter(Boolean);
    var rank = function(id){
      if(id === 'sessions' || id === 'card') return -1;
      var i = saved.map(function(p){ return p.replace('-', ''); }).indexOf(id);
      return i >= 0 ? i : id === 'totals' ? -.5 : saved.length;
    };
    var shown = GL_TABS.filter(function(t){ return glTabIn(t[0]) && saved.indexOf('-' + t[0]) < 0; })
      .sort(function(a, b){ return rank(a[0]) - rank(b[0]); });
    var open = shown.filter(function(t){ return glTabOn(t[0]); });
    var cur = root.getAttribute('data-tab');
    if(!open.some(function(t){ return t[0] === cur; })){
      cur = open.length ? open[0][0] : 'now';
      root.setAttribute('data-tab', cur);
    }
    glHTML(gl$('.gl-tabs'), shown.map(function(t){
      return '<button type="button" role="tab" data-tab-id="' + t[0] + '" aria-selected="' + (t[0] === cur) + '" aria-pressed="' + (t[0] === cur) + '"' +
        (glTabOn(t[0]) ? '' : ' disabled title="' + esc(glWhyOff(t[0])) + '"') + '>' + t[1] + '</button>';
    }).join(''));
    var list = document.querySelector('.gl-list'), card = document.querySelector('.gl-card'), totals = document.querySelector('.gl-totals');
    var inBench = function(el){ return el.parentNode === gl$('.gl-benchbody'); };
    if(list) list.hidden = !glPartOn('sessions_list') || (inBench(list) && cur !== 'sessions');
    if(card) card.hidden = inBench(card) && cur !== 'card';
    totals.hidden = inBench(totals) ? cur !== 'totals' : saved.indexOf('-totals') >= 0;
  }
  function glSizeName(){
    // The frame decides, not the window: the width setting can make it narrower.
    var w = document.getElementById('glass').clientWidth || window.innerWidth, h = window.innerHeight;
    // An upright screen has the height for the upright layout, also when the
    // default width makes the frame narrower than 900.
    if(w < 900) return h >= 1528 && w >= 800 ? 'tall' : 'narrow';
    if(h < 600) return 'low';
    if(w >= 1200) return h >= 1200 ? 'mid1' : 'mid2';
    return h >= 1528 ? 'tall' : 'mid2';
  }
  function glPlaceParts(){
    var size = glSizeName();
    if(size === GL.size) return;
    GL.size = size;
    var root = gl$(''), body = gl$('.gl-benchbody'), list = document.querySelector('.gl-list'), card = document.querySelector('.gl-card');
    var nums = document.querySelector('.gl-nums'), totals = document.querySelector('.gl-totals');
    root.setAttribute('data-size', size);
    root.insertBefore(totals, gl$('.gl-bench'));
    if(!glPane()) body.appendChild(totals);
    root.insertBefore(card, gl$('.gl-bench'));
    root.insertBefore(list, gl$('.gl-bench'));
    root.insertBefore(nums, card);
    list.hidden = card.hidden = false;
    if(size === 'low'){ glFrame.mid.appendChild(nums); body.appendChild(list); root.setAttribute('data-tab', 'sessions'); }
    if(size === 'narrow'){ body.appendChild(card); body.appendChild(list); root.setAttribute('data-tab', 'sessions'); }
  }
  // ---- the laptop, on the minutes of the lanes -----------------------------
  // One strip per measure on the same 30 minutes, always in this order and each
  // in its own colour. A minute with no sample has no bar, never a 0.
  function glStrip(id, name, vals, tips, top, fmt){
    var peak = null, last = null;
    vals.forEach(function(v){ if(v === null) return; last = v; if(peak === null || v > peak) peak = v; });
    var max = top || peak || 1, slots = vals.map(function(v, i){
      var h = v ? Math.max(1, 30 * Math.min(1, v / max)) : 0;
      return '<g class="slot"><title>' + esc(tips[i]) + '</title><rect class="hit" x="' + i * 10 + '" y="0" width="10" height="30"></rect>' +
        (h ? '<rect class="gl-v" x="' + (i * 10 + 1) + '" y="' + (30 - h) + '" width="8" height="' + h + '"></rect>' : '') + '</g>';
    }).join('');
    var value = last === null ? 'not measured' : fmt(last) + ', peak ' + fmt(peak);
    return '<div class="gl-strip" data-m="' + id + '"><p class="row nw"><b>' + name + '</b><span class="sp"></span><span class="gl-val mono">' + esc(value) + '</span></p>' +
      '<svg viewBox="0 0 300 30" preserveAspectRatio="none" role="img" aria-label="' + esc(name + ', last 30 minutes: ' + value) + '">' + slots + '</svg></div>';
  }
  function glAxis(){
    var from = GL.tick && GL.tick.burn && Date.parse(GL.tick.burn.window_start) || Date.now() - 30 * 60000;
    var at = [], by = [], out = '', notes = [], i;
    for(i = 0; i < 30; i++){ at.push(new Date(from + i * 60000).toTimeString().slice(0, 5)); by.push([]); }
    sysRing.forEach(function(s){
      var k = Math.floor((Date.parse(s.Ts) - from) / 60000);
      if(k >= 0 && k <= 30) by[Math.min(29, k)].push(s);
    });
    // The average of each minute; a reading that is missing or below 0 is not measured.
    var measure = function(id, name, read, top, fmt){
      var vals = by.map(function(list){
        var got = list.map(read).filter(function(v){ return typeof v === 'number' && v >= 0; });
        return got.length ? glSum(got) / got.length : null;
      });
      out += glStrip(id, name, vals, vals.map(function(v, k){ return at[k] + ', ' + name.toLowerCase() + ' ' + (v === null ? 'not measured' : fmt(v)); }), top, fmt);
    };
    var pct = function(v){ return Math.round(v) + '%'; };
    measure('processor', 'Processor', function(s){ return s.CPUPct; }, 100, pct);
    measure('memory', 'Memory', function(s){ return s.MemTotalMB > 0 ? 100 * s.MemUsedMB / s.MemTotalMB : null; }, 100, pct);
    measure('graphics', 'Graphics', function(s){ return s.GPUPct; }, 100, pct);
    measure('disk', 'Disk', function(s){ return s.DiskReadBps >= 0 && s.DiskWriteBps >= 0 ? s.DiskReadBps + s.DiskWriteBps : null; }, 0, fmtBytes);
    if(!by.some(function(list){ return list.length; })) notes.push('Processor: not measured, no system sample yet.');
    return '<div class="gl-axis"><p><b>The same 30 minutes</b></p>' + out + (notes.length ? '<p class="s m">' + esc(notes.join(' ')) + '</p>' : '') + '</div>';
  }
  function glFigures(){
    var sm = GL.tick && GL.tick.sysmon || {}, gb = function(mb){ return (mb / 1024).toFixed(1); };
    var none = function(why){ return 'not measured: ' + why; }, figs = [];
    figs.push(['Memory', sm.MemTotalMB > 0 ? Math.round(100 * sm.MemUsedMB / sm.MemTotalMB) + '%, ' + gb(sm.MemUsedMB) + ' of ' + gb(sm.MemTotalMB) + ' GB' : none('no memory reading')]);
    figs.push(['Disks', (sm.Disks || []).length ? sm.Disks.map(function(x){ return x.Mount + ' ' + Math.round(x.UsedPercent) + '%'; }).join(', ') : none('no drive read')]);
    figs.push(['Network', sm.NetDownBps >= 0 ? 'down ' + fmtBytes(sm.NetDownBps) + ', up ' + fmtBytes(sm.NetUpBps) : none('no network reading')]);
    figs.push(['Graphics', sm.GPUPct >= 0 ? Math.round(sm.GPUPct) + '%' : none('the counter could not be read')]);
    figs.push(['Processor', (sm.Cores || []).length ? sm.Cores.length + ' threads, busiest ' + Math.round(Math.max.apply(null, sm.Cores)) + '%' : none('no thread reading')]);
    return '<dl class="gl-fig">' + figs.map(function(f){ return '<dt class="m">' + f[0] + '</dt><dd>' + esc(f[1]) + '</dd>'; }).join('') + '</dl>';
  }
  function glWho(){
    var list = ((GL.tick && GL.tick.process_groups_now) || []).slice().sort(function(a, b){ return b.CPUPct - a.CPUPct; }).slice(0, 5);
    return '<p><b>Who uses it</b></p>' + (list.length ? '<dl class="gl-fig">' + list.map(function(g){
      return '<dt class="m">' + esc(HARNESS_LABEL[g.Harness] || g.Harness) + '</dt><dd>' + Math.round(g.CPUPct) + '% processor, ' + Math.round(g.MemMB) + ' MB</dd>';
    }).join('') + '</dl>' : '<p class="m">not measured: no process reading yet</p>') + '<p class="s m">A browser has no group of its own.</p>';
  }
  function glLaptop(){
    var t = function(id){ return document.getElementById(id).textContent; };
    var procs = glPartOn('process_groups');
    var sm = t('hdrCPU') === '-' ? 'not measured: no system sample yet' : 'CPU ' + t('hdrCPU') + ', RAM ' + t('hdrRAM');
    glHTML(gl$('.gl-laptop'), '<p><b>Laptop</b> <span class="m">' + esc(sm) + '. ' + esc(t('pressureChip')) + '</span></p>' +
      glAxis() + glFigures() + (procs ? glWho() : ''));
  }

  function glDraw(){
    if(!glOn()) return;
    GL.rows = glRows();
    glPlaceParts();
    glChrome();
    glNumbers();
    glTabs();
    glCard();
    glList();
    glScene();
    glLaptop();
  }
  function glassRender(){ if(glOn()) glDraw(); }
  function glassTick(snap){
    if(!GL) return;
    GL.tick = snap;
    GL.at = Date.now(); // the foot line counts from here
    GL.lanes = snap.lanes || null;
    if(snap.titles) Object.keys(snap.titles).forEach(function(k){ GL.titles[k] = snap.titles[k]; });
    glassRender();
  }

  // ---- look, theme, apps, keys --------------------------------------------
  function glThemeNow(){
    var t = isLightTheme() ? 'light' : 'dark', root = document.getElementById('glass');
    if(root.getAttribute('data-t') !== t){
      root.setAttribute('data-t', t);
      if(GL.scene){ GL.scene.themed = t; GL.scene.theme(t); }
      if(GL.on){ refreshTokenColors(); renderBurnPanels(lastBurnSnap); }
    }
  }
  new MutationObserver(function(){ if(glOn()) glThemeNow(); }).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  // ---- look.json: one file for the look of every app -----------------------
  function glLookLight(){
    return GL.look.theme === 'light' || (GL.look.theme === 'system' && matchMedia('(prefers-color-scheme: light)').matches);
  }
  function glMoves(){ return !GL.look || GL.look.movement; }
  function glLookApply(){
    if(!GL.look || !glOn()) return;
    var root = document.getElementById('glass');
    root.style.setProperty('--ga', String(ZLook.alpha(GL.look.glass)));
    root.style.setProperty('--pw', GL.look.width + '%');
    // The settings panel is not inside the frame, and stands in it all the same.
    document.getElementById('secSettings').style.setProperty('--pw', GL.look.width + '%');
    if(isLightTheme() !== glLookLight()) applyTheme(glLookLight(), false);
    glThemeNow();
        glDraw();
    if(mapOpen) mapRender();
  }
  function glLookRead(){
    if(!glOn() || document.hidden || !window.bdevLook) return;
    var asked = GL.saves || 0;
    Promise.resolve(window.bdevLook()).then(function(s){
      // An answer from before a save is old.
      if(!s || asked !== (GL.saves || 0) || JSON.stringify(s) === JSON.stringify(GL.look)) return;
      GL.look = s;
      glLookApply();
      glGearSync();
    }, function(e){ console.log('bdevLook:', e); });
  }
  // A window without focus stands still: the links of the map too (base.js
  // stops the 3D scenes).
  addEventListener('blur', function(){ document.documentElement.classList.add('gl-away'); });
  addEventListener('focus', function(){ document.documentElement.classList.remove('gl-away'); });
  setInterval(glLookRead, 2000);
  // The foot line counts every second.
  setInterval(function(){ if(glOn() && !document.hidden) glChrome(); }, 1000);
  function glNextTheme(){
    if(GL.look){
      var names = ['system', 'light', 'dark'];
      GL.look = Object.assign({}, GL.look, { theme: names[(names.indexOf(GL.look.theme) + 1) % 3] });
      GL.saves = (GL.saves || 0) + 1;
      if(window.bdevSaveLook) Promise.resolve(window.bdevSaveLook(GL.look)).then(null, function(e){ console.log('bdevSaveLook:', e); });
      glLookApply();
      return;
    }
    if(skinOn){ skinKeyNote(); return; }
    var order = ['system', 'light', 'dark'], cur = document.documentElement.getAttribute('data-uitheme') || 'dark';
    var next = order[(order.indexOf(cur) + 1) % 3];
    document.documentElement.setAttribute('data-uitheme', next);
    if(window.bdevSetUITheme) window.bdevSetUITheme(next);
    applyTheme(next === 'light' || (next === 'system' && matchMedia('(prefers-color-scheme: light)').matches), false);
    glChrome();
  }
  matchMedia('(prefers-color-scheme: light)').addEventListener('change', function(e){
    if(glOn() && GL.look) glLookApply();
    else if(!skinOn && document.documentElement.getAttribute('data-uitheme') === 'system') applyTheme(e.matches, false);
  });
  // ---- the shared top bar and foot line of internal/look --------------------
  var glFrame = ZFrame(document.getElementById('glass'), {
    name: 'BurnMon Dev', top: gl$('.gl-top'), foot: gl$('.gl-foot'), ids: { back: 'glBack', theme: 'glTheme' },
    buttons: [gl$('.gl-total'), gl$('#glSettings')],
    // The window does full screen; without it the frame uses the browser's.
    fullscreen: function(){ return window.bdevToggleFullscreen ? window.bdevToggleFullscreen() : false; }
  });
  glFrame.back.title = 'Back (Esc)';
  // Back closes the Station over the window, then the full map, then goes to the
  // view before.
  var glBefore = [];
  glFrame.back.addEventListener('click', function(){
    if(stationMode === 'full'){ closeStation(); glDraw(); }
    else if(mapOpen) mapCloseView();
    else if(glBefore.length) glSetView(glBefore.pop(), true);
    else if(GL.view === 'station') glSetView('lanes', true); // it started there
  });

  // ---- the settings of Glass: the look and the tabs ------------------------
  // The gear gets the look fields and the tab Tabs from here, so the markup of
  // Classic stays as it is; glass.css hides both there.
  (function(){
    var make = function(html){ var t = document.createElement('template'); t.innerHTML = html.trim(); return t.content.firstChild; };
    var opts = function(list){ return list.map(function(o){ return '<option value="' + o[0] + '">' + o[1] + '</option>'; }).join(''); };
    var row = function(label, id, list){ return '<div class="setrow">' + label + ' <select id="' + id + '" class="setin">' + opts(list) + '</select></div>'; };
    var sizes = document.getElementById('secSizes');
    sizes.parentNode.insertBefore(make('<div id="secGlLook">' +
      row('Theme', 'secGlTheme', [['system','System'],['light','Light'],['dark','Dark']]) +
      '<div class="setrow">Glass, 100 is solid <input type="range" id="secGlGlass" class="setin" min="52" max="100" step="1" aria-label="Glass"></div>' +
      row('Width', 'secGlWidth', [['60','60 percent'],['80','80 percent'],['100','100 percent']]) +
      row('Movement', 'secGlMove', [['on','On'],['off','Off']]) +
      '<div class="sechint">Saved to look.json in the BurnMon data folder, for every app.</div></div>'), sizes);
    ZSliders(document.getElementById('secGlLook'));
    var tab = make('<button type="button" role="tab" id="gtab_tabs" data-gear-tab="tabs" aria-selected="false" aria-controls="gpanel_tabs">Tabs<i class="gdot"></i></button>');
    document.querySelector('#secSettings .geartabs').appendChild(tab);
    var panel = make('<div class="gearpanel" role="tabpanel" id="gpanel_tabs" data-gear-panel="tabs">' +
      '<div class="sechint">Which tabs show under the scene, and their order.</div><input type="hidden" id="secGlTabs"><ul id="secGlTabList"></ul>' +
      '<div class="gearsave"><span class="gstate sechint" data-gear-state="tabs">No changes</span><button type="button" class="setbtn" data-gear-discard="tabs" aria-disabled="true">Discard</button><button type="button" class="setbtn primary" data-gear-save="tabs" aria-disabled="true">Save tabs</button></div></div>');
    document.getElementById('secSettings').insertBefore(panel, gearCheckEl());
    // Cowork (Cloud): one line, and the copy switch behind Advanced. glass.css
    // hides both from Classic, which keeps its switch as it was.
    var cloud = document.querySelector('#secSettings .setcloud');
    var line = make('<div id="secGlCloudLine">Cowork (Cloud): not measured yet</div>');
    var adv = make('<button type="button" class="setbtn" id="secGlCloudAdv" data-gear-act aria-expanded="false">Advanced</button>');
    cloud.insertBefore(line, cloud.firstChild);
    cloud.insertBefore(adv, line.nextSibling);
    adv.addEventListener('click', function(){ adv.setAttribute('aria-expanded', String(cloud.classList.toggle('adv'))); });
    // The page bound the other tabs before these were here.
    tab.addEventListener('click', function(){ gearSelectTab('tabs'); });
    panel.querySelector('[data-gear-save]').addEventListener('click', function(){ gearSave('tabs'); });
    panel.querySelector('[data-gear-discard]').addEventListener('click', function(){ gearDiscard('tabs'); });
  })();
  var GL_PANELS = GL_TABS.filter(function(t){ return t[0] !== 'sessions' && t[0] !== 'card'; });
  // "waits,-now": the order of the tabs, with "-" before one that is off.
  function glTabList(){
    var at = function(id){ return document.getElementById(id); };
    var saved = (at('secGlTabs').value || '').split(',').filter(Boolean);
    var order = saved.map(function(p){ return p.replace('-', ''); });
    GL_PANELS.forEach(function(t){
      if(order.indexOf(t[0]) >= 0) return;
      var add = t[0] === 'totals' ? 'unshift' : 'push';
      order[add](t[0]); saved[add](t[0]);
    });
    var ul = at('secGlTabList');
    ul.textContent = '';
    saved.forEach(function(part, i){
      var id = part.replace('-', ''), name = (GL_PANELS.filter(function(t){ return t[0] === id; })[0] || [id, id])[1];
      var li = document.createElement('li');
      li.innerHTML = '<label><input type="checkbox" data-gear-act data-gl-tab="' + id + '"' + (part.charAt(0) === '-' ? '' : ' checked') + '> ' + esc(name) + '</label>' +
        '<button type="button" class="setbtn" data-gear-act data-gl-up="' + i + '"' + (i ? '' : ' disabled') + ' aria-label="Move ' + esc(name) + ' up">Up</button>' +
        '<button type="button" class="setbtn" data-gear-act data-gl-down="' + i + '"' + (i < saved.length - 1 ? '' : ' disabled') + ' aria-label="Move ' + esc(name) + ' down">Down</button>';
      ul.appendChild(li);
    });
    at('secGlTabs').value = saved.join(',');
  }
  function glTabChange(parts){
    document.getElementById('secGlTabs').value = parts.join(',');
    glTabList();
    gearFail.tabs = ''; gearFlash.tabs = false;
    gearRender('tabs');
  }
  function glTabParts(){ return document.getElementById('secGlTabs').value.split(','); }
  document.getElementById('secGlTabList').addEventListener('click', function(e){
    var up = e.target.getAttribute('data-gl-up'), down = e.target.getAttribute('data-gl-down');
    if(up === null && down === null) return;
    var parts = glTabParts(), i = +(up === null ? down : up), j = up === null ? i + 1 : i - 1, x = parts[i];
    parts[i] = parts[j]; parts[j] = x;
    glTabChange(parts);
  });
  document.getElementById('secGlTabList').addEventListener('change', function(e){
    var id = e.target.getAttribute('data-gl-tab');
    if(id === null) return;
    glTabChange(glTabParts().map(function(p){ return p.replace('-', '') === id ? (e.target.checked ? id : '-' + id) : p; }));
  });
  // Puts the saved look and tabs in the settings; a field with a change keeps it.
  function glGearSync(){
    if(!GL.on) return;
    var at = function(id){ return document.getElementById(id); };
    if(GL.look){
      gearSync(at('secGlTheme'), GL.look.theme);
      gearSync(at('secGlGlass'), String(GL.look.glass));
      gearSync(at('secGlWidth'), String(GL.look.width));
      gearSync(at('secGlMove'), GL.look.movement ? 'on' : 'off');
    }
    var tabs = at('secGlTabs'), changed = tabs.__gs !== undefined && tabs.value !== tabs.__gs;
    if(!changed){
      tabs.value = document.documentElement.getAttribute('data-tabs') || '';
      glTabList();
      tabs.__gs = tabs.value;
    }
    gearRender('layout'); gearRender('tabs');
  }
  // One height for all tabs of the settings of Glass, that of the longest one.
  // glass.css holds it inside the window.
  function glGearSize(){
    var g = document.getElementById('secSettings');
    g.style.height = '';
    if(!GL.on || !g.classList.contains('open')) return;
    var panels = Array.prototype.slice.call(g.querySelectorAll('[data-gear-panel]'));
    var now = panels.filter(function(p){ return p.classList.contains('on'); })[0], high = 0;
    var only = function(x){ panels.forEach(function(p){ p.classList.toggle('on', p === x); }); };
    panels.forEach(function(p){ only(p); high = Math.max(high, g.offsetHeight); });
    only(now);
    g.style.height = high + 'px';
  }
  // Runs after the page's own handler has changed the tab.
  document.querySelector('#secSettings .geartabs').addEventListener('click', function(){ glGearSize(); });
  window.addEventListener('resize', function(){ glGearSize(); });
  function glSaveLook(){
    var at = function(id){ return document.getElementById(id); };
    var changed = ['secGlTheme', 'secGlGlass', 'secGlWidth', 'secGlMove'].some(function(id){ return at(id).__gs !== undefined && gearVal(at(id)) !== at(id).__gs; });
    if(!changed || !window.bdevSaveLook) return Promise.resolve();
    var next = { theme: at('secGlTheme').value, glass: +at('secGlGlass').value, width: +at('secGlWidth').value, movement: at('secGlMove').value === 'on' };
    GL.saves = (GL.saves || 0) + 1;
    return Promise.resolve(window.bdevSaveLook(next)).then(function(){ GL.look = next; glLookApply(); });
  }
  function glSaveTabs(){
    var v = document.getElementById('secGlTabs').value;
    return gearCall('bdevSetTabs', v).then(function(){
      document.documentElement.setAttribute('data-tabs', v);
      glDraw();
    });
  }
  window.__bdevLookReady = function(){ GL.ready = true; glassRender(); };
  function glLook(look){
    var on = look === 'glass', page = document.getElementById('pageScroll');
    document.documentElement.classList.toggle('look-glass', on);
    Array.prototype.forEach.call(document.querySelectorAll('[data-look]'), function(b){ b.setAttribute('aria-pressed', b.getAttribute('data-look') === look); });
    // Glass calls the first settings tab Look; its percent sizes are of Classic.
    GEAR_TAB_NAME.layout = on ? 'Look' : 'Layout';
    document.getElementById('gtab_layout').firstChild.textContent = GEAR_TAB_NAME.layout;
    document.getElementById('secSizeSave').textContent = on ? 'Save Look' : 'Save layout';
    document.getElementById('secCloudPull').parentNode.lastChild.textContent = ' ' + (on ? GL_COPY : GL_SWITCH);
    if(!on && gearTab === 'tabs') gearSelectTab('layout');
    if(on === GL.on) return;
    closeStation();
    GL.on = on;
    if(on){
      GL.home = document.createComment('pageScroll');
      page.parentNode.insertBefore(GL.home, page);
      gl$('.gl-benchbody').appendChild(page);
      // The totals are the Classic vendor strip itself, so both show one number.
      var strip = document.getElementById('vendorStripPanel');
      GL.stripHome = document.createComment('vendorStrip');
      strip.parentNode.insertBefore(GL.stripHome, strip);
      gl$('.gl-totals').appendChild(strip);
      GL.view = document.documentElement.getAttribute('data-scene') || 'lanes';
      GL.size = '';
      glThemeNow();
      // three.js, the shared base, the scenes and the fonts load after the first paint.
      if(!GL.asked && window.bdevLookAssets){ GL.asked = true; window.bdevLookAssets(); }
      glLookApply();
      glLookRead();
    } else {
      // Classic gets its own theme back.
      if(GL.look){
        var own = document.documentElement.getAttribute('data-uitheme') || 'dark';
        applyTheme(own === 'light' || (own === 'system' && matchMedia('(prefers-color-scheme: light)').matches), false);
        skinPoll();
      }
      glDropScene();
      GL.stripHome.parentNode.replaceChild(document.getElementById('vendorStripPanel'), GL.stripHome);
      GL.home.parentNode.insertBefore(page, GL.home);
      GL.home.parentNode.removeChild(GL.home);
      GL.home = null;
    }
    refreshTokenColors();
    applyPanelFit();
    renderBurnPanels(lastBurnSnap);
    window.dispatchEvent(new Event('resize'));
    glassRender();
  }
  Array.prototype.forEach.call(document.querySelectorAll('[data-look]'), function(b){
    b.addEventListener('click', function(){
      var look = b.getAttribute('data-look');
      if(window.bdevSetLook) window.bdevSetLook(look);
      glLook(look);
    });
  });
  document.getElementById('glassScope').addEventListener('click', function(e){
    var at = function(s){ return e.target.closest ? e.target.closest(s) : null; };
    var el;
    if(at('.ctl')){ e.stopPropagation(); ctlClick(e); glCard(); return; }
    if(at('#pageScroll')) return;
    if((el = at('[data-row]'))) glSelect(el.getAttribute('data-row'));
    else if((el = at('[data-view]'))) glSetView(el.getAttribute('data-view'));
    else if((el = at('[data-tab-id]'))) glTab(el.getAttribute('data-tab-id'));
    else if(at('#glMap')) mapOpenView(secAgentMap ? 'live' : '24');
    // The old handlers close the gear on a click outside it, so this one stops here.
    else if(at('#glSettings')){ e.stopPropagation(); document.getElementById('secGear').click(); }
    else if(at('#glTheme')) glNextTheme();
  });
  function glGo(view){ closeStation(); mapCloseView(); glSetView(view); }
  // Glass keys run before the page's own: L Lanes, C Crew, S Station, T station
  // or site, 3 flat or 3D, M the full map. P, O and I do nothing here; they are
  // taken too, or they would open the Station of Classic over the page.
  window.addEventListener('keydown', function(e){
    if(!glOn() || e.ctrlKey || e.altKey || e.metaKey) return;
    var t = e.target, tag = t && t.tagName;
    if(tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || (t && t.isContentEditable)) return;
    var k = (e.key || '').toLowerCase();
    // Esc closes a Station over the window, else leaves full screen. It does not
    // leave the Station in the scene: Back does. A turn card or the gear on top
    // closes first, in the page's own handlers.
    if(k === 'escape' && stationMode && !mapOpen && document.getElementById('turnPopupOverlay').classList.contains('hidden') &&
        !document.getElementById('secSettings').classList.contains('open')){
      e.preventDefault(); e.stopPropagation();
      if(stationMode === 'full'){ closeStation(); glDraw(); }
      else if(window.bdevExitFullscreen) window.bdevExitFullscreen();
      return;
    }
    if(['l', 'c', 's', 't', '3', 'm', 'p', 'o', 'i'].indexOf(k) < 0) return;
    e.preventDefault(); e.stopPropagation();
    if(e.repeat) return;
    if(k === 'l') glGo('lanes');
    else if(k === 'c') glGo('crew');
    else if(k === 's') glGo('station');
    else if(k === 't'){
      if(glShownView() !== 'station') glGo('station'); else toggleStationTheme();
    } else if(k === '3'){
      if(glShownView() === 'station'){ GL.angle = GL.angle === 'panel' ? 'iso' : 'panel'; closeStation(); }
      else GL.flat = !GL.flat;
      glDraw();
    } else if(k === 'm'){
      if(mapOpen) mapCloseView();
      else { closeStation(); mapOpenView(secAgentMap ? 'live' : '24'); }
    }
  }, true);
  window.addEventListener('resize', function(){
    if(!glOn()) return;
    if(glSizeName() !== GL.size) glDraw(); else { glNotice(); glTotal(); }
    if(mapOpen) mapRender();
  });
  glLook(isGlass() ? 'glass' : 'classic');
