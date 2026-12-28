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
    vendor_strip: ['tools'],
    activity: ['activity'],
    heatmap: ['activity'],
    turn_ticker: ['turns'],
    system: ['now'],
    process_groups: ['programs'],
    processes: ['programs'],
    todo: ['todo']
  };
  var GL_TABS = [['sessions', 'Sessions'], ['card', 'Card'], ['now', 'Now'], ['waits', 'Waits'], ['burn', 'Burn'], ['tools', 'Tools'],
    ['activity', 'Activity'], ['turns', 'Turns'], ['programs', 'Programs'], ['todo', 'To Do']];
  var GL_WORD = { need: 'needs you', work: 'working', done: 'your turn', idle: 'ended' };
  var GL_TOOL = { 'claude-code': 'Claude Code', cowork: 'Cowork', codex: 'Codex', 'copilot-cli': 'Copilot CLI', 'copilot-vscode': 'Copilot in VS Code', hermes: 'Hermes' };
  var GL = { on: false, tick: null, rows: [], lanes: {}, titles: {}, sel: null, view: 'lanes', size: '', scene: null, ready: false, asked: false, apps: null, home: null };

  function isGlass(){ return document.documentElement.classList.contains('look-glass'); }
  function glassInk(){ return isLightTheme() ? '#4f6788' : '#8fa6c4'; }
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
      return { key: key, id: x.session_id, vendor: x.vendor, st: st, ended: state === 'ended', wait: wait, live: s, ctx: ctx, age: age,
        tool: GL_TOOL[x.agent] || x.agent || x.vendor, project: secBase(x.project), model: x.model || '', kind: x.kind || '',
        turns: x.turns || 0, tokens: x.tokens || 0, cost: x.no_price ? 'no price' : fmtCost(x.cost_usd), subagents: x.subagents || 0 };
    });
    var rank = { need: 0, done: 1, work: 2, idle: 3 };
    return rows.map(function(r, i){ return [r, i]; }).sort(function(a, b){ return rank[a[0].st] - rank[b[0].st] || a[1] - b[1]; }).map(function(p){ return p[0]; });
  }
  function glTitle(r){ return GL.titles[r.id] || (r.project + ' ' + r.id.slice(0, 8)); }
  function glLane(r){ return GL.lanes[r.id] || []; }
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
  function glNumbers(){
    var snap = glSnap(), burn = GL.tick && GL.tick.burn, why = snap ? '' : 'no current snapshot';
    if(burn){
      var rate = burnRate(burn), per = function(v){ return rate.minutes > 0 ? v / rate.minutes : 0; };
      glNumber('glTok', fmtTokens(per(rate.tokens)), 'tokens a minute, ' + fmtCost(per(rate.cost)));
    } else glNumber('glTok', null, 'tokens a minute: no tick yet');
    var wc = snap && snap.wait_counts;
    if(wc){
      var oldest = Math.max.apply(null, [0].concat((snap.wait_items || []).filter(function(it){ return secTier(it) === 'blocked'; })
        .map(function(it){ return (it.age_seconds || 0) + (secReading.age_seconds || 0); })));
      glNumber('glNeed', String(wc.blocked || 0), 'needs you' + (wc.blocked && oldest ? ', ' + secDur(oldest) : ''), wc.blocked ? 'need' : '');
    } else glNumber('glNeed', null, 'needs you: ' + (why || 'no wait count in this snapshot'));
    var c = secCounts(snap);
    if(c) glNumber('glWork', String(c.working), 'working', c.working ? 'work' : '');
    else glNumber('glWork', null, 'working: ' + (why || 'needs a newer BurnMon'));
    var five = snap && snap.meter && snap.meter.five_hour;
    if(five){
      var at = new Date(five.written_at).getTime();
      glNumber('glLimit', Math.round(five.pct) + '%', 'of your 5 hours used' + (at ? ', ' + secDur((Date.now() - at) / 1000) + ' old' : ''));
    } else glNumber('glLimit', null, '5 h and week: ' + (why || 'no meter file of the last 24 hours'));
  }
  function glChrome(){
    var t = function(id){ var e = document.getElementById(id); return e && e.style.display !== 'none' ? e.textContent : ''; };
    glText(gl$('.gl-total'), t('hlToday'));
    glHTML(gl$('.gl-foot'), [t('hdrClock'), t('hdrSnapAge'), t('hdrBackfillStatus')].filter(Boolean).map(function(s){ return '<span>' + esc(s) + '</span>'; }).join(''));
    var n = document.getElementById('secNotice'), box = gl$('.gl-notice');
    var warn = n && n.querySelector('.secnotice');
    box.hidden = !warn;
    glText(box, warn ? warn.textContent : '');
    glText(gl$('#glPlain'), document.getElementById('plainToggle').textContent);
    glText(gl$('#glExportStatus'), t('exportStatus'));
    var choice = document.documentElement.getAttribute('data-uitheme') || 'dark';
    glText(gl$('#glTheme'), 'Theme: ' + choice);
  }

  // ---- card ---------------------------------------------------------------
  function glNow(r){
    if(r.wait) return r.wait.detail || r.wait.title || 'Waits for you.';
    var s = r.live;
    if(s && s.stage){
      var since = s.stage_since ? ', ' + secDur((Date.now() - new Date(s.stage_since).getTime()) / 1000) : '';
      return 'Stage: ' + s.stage + (s.stage_tool ? ', ' + s.stage_tool : '') + since + '.';
    }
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
    var changed = glHTML(el, '<div class="row nw"><span class="st ' + (r.st === 'idle' ? '' : r.st) + '">' + GL_WORD[r.st] + '</span><span class="s m">' + esc(r.tool) + '</span><span class="sp"></span><span class="s m">' + esc(glAge(r.age)) + '</span></div>' +
      '<h1 title="' + esc(title) + '">' + esc(title) + '</h1>' +
      (stop.lines ? stop.lines : '<p class="cut" title="' + esc(glNow(r)) + '">' + esc(glNow(r)) + '</p>') +
      '<div class="row">' + stop.chips + '</div>' +
      '<p class="s m">' + esc([r.project, r.model || 'model not measured', r.kind, r.turns + ' turns', fmtTokens(r.tokens) + ' tokens', r.cost,
        r.ctx === null ? 'context not measured' : 'context ' + r.ctx + '%'].filter(Boolean).join(' · ')) + '</p>');
    if(changed) ctlFill();
  }

  // ---- list ---------------------------------------------------------------
  function glList(){
    var el = document.querySelector('.gl-list');
    if(!el) return;
    if(!glSnap()){ glHTML(el, '<p class="m">' + esc(secNoSnap()) + '</p>'); return; }
    var w = agentWords(glSnap()), sel = glSelected();
    var head = '<div class="gl-head s m" title="' + esc(w.tip) + '"><span>' + esc(w.open) + '</span><span>' + esc(w.subs) + '</span></div>';
    glHTML(el, head + (GL.rows.length ? GL.rows.map(function(r, i){
      var t = glTitle(r);
      return '<button type="button" class="gl-row" data-row="' + esc(r.key) + '" aria-pressed="' + (sel && sel.key === r.key) + '">' +
        '<span class="st ' + (r.st === 'idle' ? '' : r.st) + '">' + (GL.rows.length > 6 && i < 14 ? (i + 1) + ' ' : '') + GL_WORD[r.st] + '</span>' +
        '<span title="' + esc(t) + '">' + esc(t) + '</span><span class="s m" title="' + esc(r.tool) + '">' + esc(r.tool) + '</span>' +
        '<span class="row nw s">' + (r.ctx === null ? '<span class="m" title="context not measured">context not measured</span>' :
          '<span class="m">context</span><span class="bar" style="flex:1" title="' + r.ctx + '%"><i style="width:' + r.ctx + '%"></i></span>') + '</span>' +
        '<span class="mono s r" title="tokens in the last 30 minutes">' + esc(fmtTokens(glSum(glLane(r)))) + '</span></button>';
    }).join('') : '<p class="m">No session.</p>'));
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
      var t = glTitle(r);
      return '<button type="button" class="gl-lane" data-row="' + esc(r.key) + '" aria-pressed="' + (sel && sel.key === r.key) + '">' +
        '<span class="cut" title="' + esc(t) + '">' + (list.length > 6 ? (i + 1) + ' ' : '') + esc(t) + '</span>' +
        '<span class="st ' + (r.st === 'idle' ? '' : r.st) + '">' + GL_WORD[r.st] + '</span>' +
        '<svg viewBox="0 0 300 24" preserveAspectRatio="none" role="img" aria-label="tokens a minute, last 30 minutes">' + bars + '</svg></button>';
    }).join('');
  }
  function glFlatCrew(){
    var boxes = {}, order = [];
    GL.rows.forEach(function(r){ if(!boxes[r.project]){ boxes[r.project] = []; order.push(r.project); } boxes[r.project].push(r); });
    if(!order.length) return '<div class="gl-empty m"><p>No session, so no crew.</p></div>';
    return '<div class="gl-crew">' + order.map(function(p){
      return '<div class="gl-box"><h3 class="cut" title="' + esc(p) + '">' + esc(p) + '</h3>' + boxes[p].map(function(r){
        var t = glTitle(r);
        return '<button type="button" data-row="' + esc(r.key) + '"><span class="st ' + (r.st === 'idle' ? '' : r.st) + '">' + GL_WORD[r.st] + '</span><span class="cut" title="' + esc(t) + '">' + esc(t) + '</span></button>';
      }).join('') + '</div>';
    }).join('') + '</div>';
  }
  function glDropScene(){
    if(!GL.scene) return;
    var cv = GL.scene.canvas;
    GL.scene.dispose();
    GL.scene = null;
    if(cv.parentNode) cv.parentNode.removeChild(cv);
    var labels = gl$('.gl-labels');
    labels.__gl = null; labels.innerHTML = '';
    gl$('.gl-scene').classList.remove('has3d');
  }
  function glScene3d(){
    if(!GL.ready || !GL.rows.length || typeof window.ZGlassLanes !== 'function') { glDropScene(); return; }
    if(!GL.scene){
      var cv = document.createElement('canvas');
      cv.setAttribute('aria-hidden', 'true');
      gl$('.gl-3d').appendChild(cv);
      var o = window.ZGlassLanes(cv);
      // Without WebGL the flat picture stays, and the base is not asked again.
      if(!o.ok){ GL.ready = false; cv.parentNode.removeChild(cv); return; }
      o.canvas = cv;
      cv.addEventListener('click', function(e){
        var box = cv.getBoundingClientRect(), i = o.pick(e.clientX - box.left, e.clientY - box.top);
        if(i >= 0 && GL.rows[i]) glSelect(GL.rows[i].key);
      });
      o.onframe = function(){
        var els = gl$('.gl-labels').children;
        // A name is as wide as its lane, so two names never cover each other.
        var room = els.length > 1 ? Math.max(28, Math.abs(o.at(1)[0] - o.at(0)[0]) - 4) : 260;
        for(var i = 0; i < els.length; i++){
          var p = o.at(i);
          els[i].style.maxWidth = room + 'px';
          els[i].style.visibility = p[2] ? 'visible' : 'hidden';
          els[i].style.transform = 'translate(' + p[0] + 'px,' + p[1] + 'px) translate(-50%,-100%)';
        }
      };
      o.themed = gl$('').getAttribute('data-t');
      o.theme(o.themed);
      o.start();
      GL.scene = o;
      gl$('.gl-scene').classList.add('has3d');
    }
    var list = GL.rows.slice(0, 14);
    GL.scene.set(list.map(function(r){ var m = glLane(r); return { st: r.st, m: m.length ? m : new Array(30).fill(0) }; }));
    var sel = glSelected();
    glHTML(gl$('.gl-labels'), list.map(function(r, i){
      var t = glTitle(r), few = list.length <= 6;
      return '<button type="button" class="lb ' + r.st + '" data-row="' + esc(r.key) + '" title="' + esc(t) + '" aria-pressed="' + (!!sel && sel.key === r.key) + '">' +
        (few ? '<b class="cut">' + esc(t) + '</b><span>' + GL_WORD[r.st] + '</span>' : '<b>' + (i + 1) + '</b>') + '</button>';
    }).join(''));
  }
  function glScene(){
    var view = glShownView(), still = gl$('.gl-still');
    Array.prototype.forEach.call(document.querySelectorAll('#glass [data-view]'), function(b){
      var v = b.getAttribute('data-view'), on = glViewOn(v);
      b.setAttribute('aria-pressed', v === view);
      b.disabled = !on;
      b.title = on ? '' : 'Off in Settings';
    });
    gl$('#glMap').hidden = view !== 'crew';
    var more = view === 'lanes' && GL.rows.length > 14 ? (GL.rows.length - 14) + ' more in the list' : '';
    glText(gl$('.gl-more'), more);
    if(view === 'lanes'){
      glHTML(still, glFlatLanes());
      glScene3d();
      return;
    }
    glDropScene();
    glHTML(still, view === 'crew' ? glFlatCrew() :
      '<div class="gl-empty"><p class="m">The Station opens over the whole window. Esc closes it.</p><button type="button" class="btn" data-station="1">Open the Station</button></div>');
  }
  function glSetView(v){
    if(!glViewOn(v)) return;
    GL.view = v;
    document.documentElement.setAttribute('data-scene', v);
    if(window.bdevSetSceneView) window.bdevSetSceneView(v);
    glDraw();
  }

  // ---- bench and layout ---------------------------------------------------
  function glTabOn(id){
    if(id === 'sessions') return (GL.size === 'low') && glPartOn('sessions_list');
    if(id === 'card') return GL.size === 'narrow';
    if(id === 'sessions_narrow') return false;
    return glPlaceOn(id);
  }
  function glTab(id){
    gl$('').setAttribute('data-tab', id);
    glTabs();
    // The charts of a tab that was hidden were drawn without a size.
    window.dispatchEvent(new Event('resize'));
    if(typeof lastHeatmapPayload !== 'undefined'){ renderHeatmap(lastHeatmapPayload); renderHarnessHeatmap(lastProcessGroupsHistory); }
  }
  function glTabs(){
    var root = gl$(''), shown = GL_TABS.filter(function(t){
      return glTabOn(t[0]) || (t[0] === 'sessions' && GL.size === 'narrow' && glPartOn('sessions_list'));
    });
    var cur = root.getAttribute('data-tab');
    if(!shown.some(function(t){ return t[0] === cur; })){
      cur = shown.length ? shown[0][0] : 'now';
      root.setAttribute('data-tab', cur);
    }
    glHTML(gl$('.gl-tabs'), shown.map(function(t){
      return '<button type="button" role="tab" data-tab-id="' + t[0] + '" aria-selected="' + (t[0] === cur) + '" aria-pressed="' + (t[0] === cur) + '">' + t[1] + '</button>';
    }).join(''));
    var list = document.querySelector('.gl-list'), card = document.querySelector('.gl-card');
    var inBench = function(el){ return el.parentNode === gl$('.gl-benchbody'); };
    if(list) list.hidden = !glPartOn('sessions_list') || (inBench(list) && cur !== 'sessions');
    if(card) card.hidden = inBench(card) && cur !== 'card';
  }
  function glSizeName(){
    var w = window.innerWidth, h = window.innerHeight;
    if(w < 900) return 'narrow';
    if(h < 600) return 'low';
    if(w >= 1200) return h >= 1200 ? 'mid1' : 'mid2';
    return h >= 1528 ? 'tall' : 'mid2';
  }
  function glPlaceParts(){
    var size = glSizeName();
    if(size === GL.size) return;
    GL.size = size;
    var root = gl$(''), body = gl$('.gl-benchbody'), list = document.querySelector('.gl-list'), card = document.querySelector('.gl-card');
    var nums = document.querySelector('.gl-nums'), top = gl$('.gl-top');
    root.setAttribute('data-size', size);
    root.insertBefore(card, gl$('.gl-bench'));
    root.insertBefore(list, gl$('.gl-bench'));
    root.insertBefore(nums, card);
    list.hidden = card.hidden = false;
    if(size === 'low'){ top.insertBefore(nums, top.firstChild); body.appendChild(list); root.setAttribute('data-tab', 'sessions'); }
    if(size === 'narrow'){ body.appendChild(card); body.appendChild(list); root.setAttribute('data-tab', 'sessions'); }
  }
  function glLaptop(){
    var t = function(id){ return document.getElementById(id).textContent; };
    var sm = t('hdrCPU') === '-' ? 'not measured: no system sample yet' : 'CPU ' + t('hdrCPU') + ', RAM ' + t('hdrRAM');
    glHTML(gl$('.gl-laptop'), glPartOn('system') ? '<p><b>Laptop</b> <span class="m">' + esc(sm) + '. ' + esc(t('pressureChip')) + '</span></p>' : '');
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
    if(snap.lanes) GL.lanes = snap.lanes;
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
  function glNextTheme(){
    if(skinOn){ skinKeyNote(); return; }
    var order = ['system', 'light', 'dark'], cur = document.documentElement.getAttribute('data-uitheme') || 'dark';
    var next = order[(order.indexOf(cur) + 1) % 3];
    document.documentElement.setAttribute('data-uitheme', next);
    if(window.bdevSetUITheme) window.bdevSetUITheme(next);
    applyTheme(next === 'light' || (next === 'system' && matchMedia('(prefers-color-scheme: light)').matches), false);
    glChrome();
  }
  matchMedia('(prefers-color-scheme: light)').addEventListener('change', function(e){
    if(!skinOn && document.documentElement.getAttribute('data-uitheme') === 'system') applyTheme(e.matches, false);
  });
  function glApps(){
    if(!window.bdevApps) return;
    Promise.resolve(window.bdevApps()).then(function(apps){
      Array.prototype.forEach.call(document.querySelectorAll('#glass [data-app]'), function(b){
        var s = (apps || {})[b.getAttribute('data-app')];
        b.disabled = !(s && s.ok);
        b.title = s && s.ok ? '' : ((s && s.reason) || 'not measured');
      });
    }, function(e){ console.log('bdevApps:', e); });
  }
  window.__bdevLookReady = function(){ GL.ready = true; glassRender(); };
  function glLook(look){
    var on = look === 'glass', page = document.getElementById('pageScroll');
    document.documentElement.classList.toggle('look-glass', on);
    Array.prototype.forEach.call(document.querySelectorAll('[data-look]'), function(b){ b.setAttribute('aria-pressed', b.getAttribute('data-look') === look); });
    if(on === GL.on) return;
    closeStation();
    GL.on = on;
    if(on){
      GL.home = document.createComment('pageScroll');
      page.parentNode.insertBefore(GL.home, page);
      gl$('.gl-benchbody').appendChild(page);
      GL.view = document.documentElement.getAttribute('data-scene') || 'lanes';
      GL.size = '';
      glThemeNow();
      // three.js, the shared base, the scenes and the fonts load after the first paint.
      if(!GL.asked && window.bdevLookAssets){ GL.asked = true; window.bdevLookAssets(); }
      glApps();
    } else {
      glDropScene();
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
    else if(at('[data-station]')) openStation('full');
    else if((el = at('[data-app]'))){
      if(window.bdevOpenApp) Promise.resolve(window.bdevOpenApp(el.getAttribute('data-app'))).then(glApps, function(err){ el.title = String(err && err.message ? err.message : err); el.disabled = true; });
    }
    else if(at('#glMap')) mapOpenView(secAgentMap ? 'live' : '24');
    // The old handlers close the gear on a click outside it, so this one stops here.
    else if(at('#glSettings')){ e.stopPropagation(); document.getElementById('secGear').click(); }
    else if(at('#glTheme')) glNextTheme();
    else if(at('#glPlain')) document.getElementById('plainToggle').click();
    else if(at('#glExport')) document.getElementById('exportBtn').click();
    var menu = gl$('#glMenu');
    if(at('#glMore')) menu.hidden = !menu.hidden;
    else if(!at('#glMenu')) menu.hidden = true;
    gl$('#glMore').setAttribute('aria-expanded', !menu.hidden);
  });
  // Glass keys run before the page's own: L Lanes, M Crew (again: the full map), P Station.
  window.addEventListener('keydown', function(e){
    if(!glOn() || e.ctrlKey || e.altKey || e.metaKey) return;
    var t = e.target, tag = t && t.tagName;
    if(tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || (t && t.isContentEditable)) return;
    var k = (e.key || '').toLowerCase(), menu = gl$('#glMenu');
    if(k === 'escape' && !menu.hidden){ menu.hidden = true; e.stopPropagation(); return; }
    if(k !== 'l' && k !== 'm' && k !== 'p' && k !== 'o' && k !== 'i') return;
    e.preventDefault(); e.stopPropagation();
    if(e.repeat) return;
    if(k === 'l'){ closeStation(); mapCloseView(); glSetView('lanes'); }
    else if(k === 'm'){
      if(mapOpen) mapCloseView();
      else if(glShownView() === 'crew' && !stationMode) mapOpenView(secAgentMap ? 'live' : '24');
      else { closeStation(); glSetView('crew'); }
    }
    else if(stationMode) closeStation();
    else { glSetView('station'); openStation('full'); }
  }, true);
  window.addEventListener('resize', function(){ if(glOn() && glSizeName() !== GL.size) glDraw(); });
  glLook(isGlass() ? 'glass' : 'classic');
