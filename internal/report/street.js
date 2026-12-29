/* The pages Street and Will it last. All numbers come from bmStreet and
   bmLimits; a number without a source is "not measured" with the reason. */
(function(){
"use strict";
var $ = function(id){ return document.getElementById(id); };
var APP = typeof window.bmStreet === 'function';
var LANES = ['Claude Code','Cowork','Cowork (Cloud)','Codex','Copilot CLI','Copilot (VS Code)','Hermes'];
var NEEDS = 'This page needs the app. A saved report has no live data.';
var data = null, limits = null, sel = -1, scene = null, asked = 0, chosen = null;
try{ chosen = localStorage.getItem('bm_day'); }catch(e){}

function esc(s){ return String(s == null ? '' : s).replace(/[&<>"]/g, function(c){
  return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]; }); }
function tok(n){ return bmPage.tok(n); }
function onPage(){ return !$('street').classList.contains('hidden'); }
function date(key){ var p = key.split('-'); return new Date(+p[0], +p[1]-1, +p[2]); }
function dayName(d){
  var n = date(d.day).toLocaleDateString('en-GB', {weekday:'short', day:'numeric', month:'short'});
  return d.today ? 'Today, ' + n : n;
}
function when(unix){
  return new Date(unix*1000).toLocaleString('en-GB', {weekday:'short', day:'numeric', month:'short', hour:'2-digit', minute:'2-digit'});
}
function span(sec){
  var h = Math.round(Math.abs(sec)/3600), d = Math.floor(h/24);
  var parts = [];
  if(d) parts.push(d + (d === 1 ? ' day' : ' days'));
  if(h%24 || !d) parts.push((h%24) + (h%24 === 1 ? ' hour' : ' hours'));
  return parts.join(' and ');
}
function lanes(){
  var other = data && data.days.some(function(d){ return d.tools && d.tools.Other; });
  return other ? LANES.concat('Other') : LANES;
}
function tokensOf(d, lane){ return d.tools && d.tools[lane] ? d.tools[lane].tokens : 0; }

// ---------- the chosen day ----------
function select(i, keep){
  if(!data) return;
  sel = Math.max(0, Math.min(data.days.length - 1, i));
  var d = data.days[sel];
  chosen = d.today ? null : d.day;
  if(!keep) try{ if(chosen) localStorage.setItem('bm_day', chosen); else localStorage.removeItem('bm_day'); }catch(e){}
  renderDay(); renderStrip(); renderFlat(); renderStand();
  if(scene) scene.show();
}

function renderDay(){
  var d = data.days[sel];
  $('st_name').textContent = dayName(d);
  $('st_sofar').textContent = d.today ? 'so far' : '';
  $('st_total').textContent = d.measured ? tok(d.tokens) : 'Not measured';
  $('st_total').title = d.measured ? d.tokens.toLocaleString('en-US') + ' tokens' : '';
  $('st_unit').textContent = d.measured ? 'tokens' : '';
  var price = '';
  if(d.measured && d.tokens){
    price = d.cost_usd == null ? 'Tokens only: no price for this day.'
      : bmPage.money(d.cost_usd) + ' at the API list price, not your bill.';
    if(d.unpriced_tokens) price += ' ' + tok(d.unpriced_tokens) + ' tokens have no price.';
  }
  $('st_price').textContent = price;
  $('st_price').title = bmPage.rateText();
  var max = 1;
  lanes().forEach(function(l){ max = Math.max(max, tokensOf(d, l)); });
  $('st_tools').innerHTML = !d.measured ? '' : lanes().map(function(l){
    var n = tokensOf(d, l);
    return '<div class="tr s"><span class="cut" title="'+esc(l)+'">'+esc(l)+'</span><span class="mono r" title="'+n.toLocaleString('en-US')+' tokens">'+tok(n)+'</span>' +
      '<span class="bar"><i class="'+(d.today ? 'work' : 'done')+'" style="width:'+(n/max*100).toFixed(1)+'%"></i></span></div>';
  }).join('');
  $('st_why').textContent = d.why;
  $('st_why').title = d.why;
  var old = (Date.now() - date(d.day)) > 30*864e5;
  $('st_old').textContent = d.measured && old ? 'An old day can be low when session files were removed.' : '';
}

// The hover text of one day in the strip.
function amount(d){
  if(!d.measured) return 'not measured';
  return tok(d.tokens) + ' tokens';
}

function renderStrip(){
  var max = 1;
  data.days.forEach(function(d){ max = Math.max(max, d.tokens); });
  $('st_days').innerHTML = data.days.map(function(d, i){
    return '<i class="'+(i === sel ? 'on' : d.today ? 'today' : '')+'" style="height:'+(d.tokens/max*100).toFixed(1)+'%" title="' +
      esc(dayName(d) + ', ' + amount(d)) + '"></i>';
  }).join('');
  var s = $('st_days'), d = data.days[sel];
  s.setAttribute('aria-valuenow', sel); s.setAttribute('aria-valuemax', data.days.length - 1);
  s.setAttribute('aria-valuetext', dayName(d));
  $('st_first').textContent = date(data.days[0].day).toLocaleDateString('en-GB', {day:'numeric', month:'short'});
}

function renderStand(){
  var items = (data.stand_out || []).map(function(key){
    var i = data.days.findIndex(function(d){ return d.day === key; }), d = data.days[i];
    return '<button type="button" class="li" data-i="'+i+'" aria-current="'+(i === sel)+'" title="'+esc(d.why)+'">' +
      '<b>'+esc(dayName(d))+', '+tok(d.tokens)+'</b><span class="s m cut">'+esc(d.why)+'</span></button>';
  });
  $('st_stand').innerHTML = items.join('') || '<p class="s m">No day stands out.</p>';
}

// Without WebGL: a flat grid, one row per day, one column per tool.
function renderFlat(){
  var flat = $('st_flat');
  if(flat.classList.contains('hidden')) return;
  var names = lanes(), max = 1;
  data.days.forEach(function(d){ names.forEach(function(l){ max = Math.max(max, tokensOf(d, l)); }); });
  flat.style.setProperty('--n', names.length);
  var rows = data.days.map(function(d, i){
    return '<button type="button" class="fr'+(d.today ? ' today' : '')+'" data-i="'+i+'" aria-current="'+(i === sel)+'" aria-label="'+esc(dayName(d))+'">' +
      '<span>'+esc(date(d.day).toLocaleDateString('en-GB', {day:'numeric', month:'short'}))+'</span>' +
      names.map(function(l){ var n = tokensOf(d, l);
        return '<span title="'+esc(l+': '+tok(n))+'"><i style="width:'+(n ? Math.max(3, n/max*100) : 0)+'%"></i></span>'; }).join('') + '</button>';
  }).reverse();
  flat.innerHTML = '<div class="fr"><span></span>'+names.map(function(l){ return '<span class="cut" title="'+esc(l)+'">'+esc(l)+'</span>'; }).join('')+'</div>' + rows.join('');
}

// ---------- will it last ----------
function headline(r){
  var e = r.end;
  if(e.state === 'empty') return {head:when(e.empty_at), sub:'Then your limit is empty, ' + span(r.resets_at - e.empty_at) + ' before it resets.'};
  if(e.state === 'lasts') return {head:'It lasts', sub:Math.round(e.left_pct) + '% is left at the reset, ' + when(r.resets_at) + '.'};
  if(e.state === 'early') return {head:'Too early to say', sub:'The window has just started.'};
  if(e.state === 'unused') return {head:'Nothing used yet', sub:'It resets ' + when(r.resets_at) + '.'};
  return {head:'Not measured', sub:'The last reading is too old to use.'};
}
function card(prefix, r, reason, pace){
  var h = r ? headline(r) : {head:'Not measured', sub:reason.replace(/^Not measured\. /, '')};
  $(prefix+'_head').textContent = h.head;
  $(prefix+'_sub').textContent = h.sub;
  $(prefix+'_bar').classList.toggle('hidden', !r);
  $(prefix+'_used').textContent = r ? 'Used ' + Math.round(r.pct) + '%, read ' + when(Date.parse(r.written_at)/1000) + '. ' + pace : '';
  if(r) $(prefix+'_bar').firstElementChild.style.width = Math.min(100, r.pct) + '%';
}

// The past is a straight line: BurnMon keeps only the newest reading.
function graph(r){
  var svg = $('lw_graph');
  if(!r || !r.end.start){ svg.innerHTML = ''; return; }
  var W = svg.clientWidth || 600, H = svg.clientHeight || 240;
  var t0 = r.end.start, t1 = r.resets_at, read = Date.parse(r.written_at)/1000;
  var x = function(t){ return 40 + (W-52) * (t - t0) / (t1 - t0); };
  var y = function(p){ return 8 + (H-32) * p / 100; };
  var line = function(a, b, c, d, extra){ return '<line x1="'+a+'" y1="'+b+'" x2="'+c+'" y2="'+d+'" '+extra+'/>'; };
  var text = function(a, b, s, anchor){ return '<text x="'+a+'" y="'+b+'" fill="var(--mut)" font-size="12" text-anchor="'+anchor+'">'+s+'</text>'; };
  var out = [0,50,100].map(function(p){ return line(40, y(p), W-12, y(p), 'stroke="var(--line)"') + text(34, y(p)+4, (100-p)+'%', 'end'); });
  out.push(line(x(t0), y(0), x(t1), y(100), 'stroke="var(--mut)" stroke-dasharray="2 5"'));
  out.push(line(x(t0), y(0), x(read), y(r.pct), 'stroke="var(--work)" stroke-width="3"'));
  if(r.end.state === 'empty') out.push(line(x(read), y(r.pct), x(r.end.empty_at), y(100), 'stroke="var(--need)" stroke-width="3" stroke-dasharray="8 6"'));
  if(r.end.state === 'lasts') out.push(line(x(read), y(r.pct), x(t1), y(100 - r.end.left_pct), 'stroke="var(--acc)" stroke-width="3" stroke-dasharray="8 6"'));
  out.push(text(x(t0), H-6, when(t0).split(',')[0], 'start') + text(x(t1), H-6, 'reset', 'end'));
  svg.innerHTML = out.join('');
}

function renderLimits(){
  if(!limits) return;
  var w = limits.week, f = limits.five_hour;
  card('rw', w, limits.week_reason || '', 'At your average pace of this week.');
  card('lw', w, limits.week_reason || '', 'At your average pace of this week, for the login that was used last.');
  card('lf', f, limits.five_hour_reason || '', 'At your average pace of this window.');
  $('lw_tools').innerHTML = limits.tools.map(function(t){
    return '<p class="s"><b>'+esc(t.tool)+'</b> <span class="m">'+esc(t.text)+'</span></p>';
  }).join('');
  graph(w);
}

// ---------- the 3D street ----------
function make3D(){
  var cv = $('st_cv'), o = window.ZBase ? ZBase(cv, 38) : {ok:false};
  if(!o.ok){ $('st_flat').classList.remove('hidden'); if(data) renderFlat(); return null; }
  var T = o.T, GAP = 1.15, WIDE = 1.3, mesh = null, ids = [], camZ = 0;
  var frameBox = new T.LineSegments(new T.EdgesGeometry(new T.BoxGeometry(1, .1, 1.05)), new T.LineBasicMaterial({color:'#3EDCB0'}));
  o.S.add(frameBox);
  var box = new T.BoxGeometry(.9, 1, .8); box.translate(0, .5, 0);
  var mat = new T.MeshStandardMaterial({metalness:.3, roughness:.4});
  var zOf = function(i){ return -(data.days.length - 1 - i) * GAP; };
  var xOf = function(j, n){ return (j - (n-1)/2) * WIDE; };
  var labels = [];
  function build(){
    if(mesh){ o.S.remove(mesh); }
    var names = lanes(), max = 1;
    data.days.forEach(function(d){ names.forEach(function(l){ max = Math.max(max, tokensOf(d, l)); }); });
    mesh = new T.InstancedMesh(box, mat, data.days.length * names.length);
    ids = [];
    var m = new T.Matrix4(), q = new T.Quaternion(), pos = new T.Vector3(), size = new T.Vector3();
    data.days.forEach(function(d, i){ names.forEach(function(l, j){
      var n = tokensOf(d, l);
      if(!n) return;
      m.compose(pos.set(xOf(j, names.length), 0, zOf(i)), q, size.set(1, Math.max(.08, n/max*7), 1));
      mesh.setMatrixAt(ids.length, m);
      mesh.setColorAt(ids.length, o.K(d.today ? '#F5B445' : '#3A74C8'));
      ids.push(i);
    }); });
    mesh.count = ids.length;
    o.S.add(mesh);
    o.dirty = 60;
  }
  function show(){
    if(!data || sel < 0) return;
    var names = lanes();
    camZ = zOf(sel);
    frameBox.scale.set(names.length * WIDE, 1, 1);
    frameBox.position.set(0, .02, camZ);
    var d = data.days[sel];
    $('st_lbs').innerHTML = '';
    labels = names.map(function(l, j){
      var n = tokensOf(d, l);
      if(!n) return null;
      var el = document.createElement('div');
      el.className = 'lb xs';
      el.innerHTML = '<b>'+esc(l)+'</b><span class="mono m">'+tok(n)+'</span>';
      $('st_lbs').appendChild(el);
      return {el:el, x:xOf(j, names.length), n:n};
    }).filter(Boolean);
    o.dirty = 60;
  }
  o.frame = function(){
    var z = o.C.position.z + (camZ + 19 - o.C.position.z) * .12;
    // The open middle lies right of the window centre: move the camera left by that much.
    var mid = $('st_mid').getBoundingClientRect();
    var shift = ((mid.left + mid.right) / 2 - innerWidth / 2) / (innerWidth || 1) * 15 * o.C.aspect;
    o.C.position.set(-shift, 11, z);
    o.C.lookAt(-shift, 0, z - 31);
  };
  o.onframe = function(){
    var top = 1;
    if(!data || sel < 0) return;
    lanes().forEach(function(l){ data.days.forEach(function(d){ top = Math.max(top, tokensOf(d, l)); }); });
    labels.forEach(function(b){
      var p = o.proj(b.x, Math.max(.08, b.n/top*7) + .6, camZ);
      b.el.style.visibility = p[2] ? 'visible' : 'hidden';
      b.el.style.transform = 'translate(-50%,-100%) translate('+p[0]+'px,'+p[1]+'px)';
    });
  };
  o.C.position.set(0, 11, 19);
  var ray = new T.Raycaster(), ptr = new T.Vector2();
  cv.addEventListener('click', function(e){
    if(!mesh) return;
    var r = cv.getBoundingClientRect();
    ptr.set((e.clientX - r.left)/r.width*2 - 1, 1 - (e.clientY - r.top)/r.height*2);
    ray.setFromCamera(ptr, o.C);
    var hit = ray.intersectObject(mesh)[0];
    if(hit) select(ids[hit.instanceId]);
  });
  var run = {
    build:function(){ build(); show(); },
    show:show,
    look:function(){
      o.theme(bmLook3D.theme);
      o.move = bmLook3D.movement && !matchMedia('(prefers-reduced-motion: reduce)').matches;
      o.off = !onPage();
      $('st_lbs').classList.toggle('hidden', o.off);
    }
  };
  run.look();
  if(data) run.build();
  o.start();
  cv.classList.add('on');
  return run;
}

// ---------- reading ----------
var pending = {};
window.__bmStreetResolve = function(id, payload){
  if(!pending[id]) return;
  delete pending[id];
  if(!payload || payload.error){
    $('st_why').textContent = 'BurnMon could not read its store: ' + (payload ? payload.error : 'no answer');
    return;
  }
  data = payload;
  var i = data.days.findIndex(function(d){ return d.day === chosen; });
  if(scene) scene.build();
  select(i < 0 ? data.days.length - 1 : i, true);
};
function ask(){
  if(!APP) return;
  asked = Date.now();
  var id = 'st' + asked;
  pending = {}; pending[id] = true;
  window.bmStreet(id);
  if(typeof window.bmLimits === 'function') Promise.resolve(window.bmLimits()).then(function(l){
    limits = l; renderLimits();
  }).catch(function(e){ console.error('bmLimits', e); });
}

window.onShowPage = function(id){
  var fresh = id === 'street' || id === 'last';
  $('pages').classList.toggle('new', fresh);
  $('street').classList.toggle('hidden', id !== 'street');
  $('last').classList.toggle('hidden', id !== 'last');
  $('kit').querySelector('.sky').classList.toggle('hidden', id !== 'street');
  if(scene) scene.look();
  if(fresh && Date.now() - asked > 5000) ask();
  if(id === 'last'){ renderLimits(); if(window.drawForecastNow) drawForecastNow(); }
};

function start(){
  if(!APP){
    $('st_why').textContent = NEEDS;
    $('rw_sub').textContent = NEEDS; $('lw_sub').textContent = NEEDS;
  }
  setInterval(function(){
    if(!document.hidden && (onPage() || !$('last').classList.contains('hidden'))) ask();
  }, 60000);
  window.addEventListener('bm3d', function(){ scene = make3D(); });
  bmLook3D.listeners.push(function(){ if(scene) scene.look(); });
  var strip = $('st_days'), dragging = false;
  function at(e){
    var r = strip.getBoundingClientRect();
    if(data) select(Math.floor((e.clientX - r.left)/r.width*data.days.length));
  }
  strip.addEventListener('pointerdown', function(e){ dragging = true; strip.setPointerCapture(e.pointerId); at(e); });
  strip.addEventListener('pointermove', function(e){ if(dragging) at(e); });
  strip.addEventListener('pointerup', function(){ dragging = false; });
  strip.addEventListener('keydown', function(e){
    var step = {ArrowLeft:-1, ArrowDown:-1, ArrowRight:1, ArrowUp:1, PageDown:-7, PageUp:7, Home:-1e3, End:1e3}[e.key];
    if(step){ e.preventDefault(); select(sel + step); }
  });
  [$('st_stand'), $('st_flat')].forEach(function(el){
    el.addEventListener('click', function(e){
      var b = e.target.closest('[data-i]');
      if(b) select(+b.getAttribute('data-i'));
    });
  });
  $('st_open').addEventListener('click', function(){ bmPage.go('last'); });
  window.onShowPage(bmPage.current());
}
if(document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
else start();
})();
