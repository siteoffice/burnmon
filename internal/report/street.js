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
// A tool that is switched off has no lane.
function lanes(){
  var other = data && data.days.some(function(d){ return d.tools && d.tools.Other; });
  var off = (data && data.off) || [];
  var on = LANES.filter(function(l){ return off.indexOf(l) < 0; });
  return other ? on.concat('Other') : on;
}
function tokensOf(d, lane){ return d.tools && d.tools[lane] ? d.tools[lane].tokens : 0; }
// Why a lane of day d has no number, or '' when its number is measured.
function notRead(d, lane){
  if(data.missing && data.missing[lane]) return data.missing[lane];
  return (d.not_read && d.not_read[lane]) || '';
}
// Rule 1: the store holds no turn of this day.
function empty(d){ return d.measured && d.rule === 1; }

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
  $('st_sofar').classList.toggle('hidden', !d.today);
  var counted = d.measured && !empty(d);
  $('st_total').textContent = counted ? tok(d.tokens) : d.measured ? 'No turns stored' : 'Not measured';
  $('st_total').title = counted ? d.tokens.toLocaleString('en-US') + ' tokens' : '';
  $('st_unit').textContent = counted ? 'tokens' : '';
  var price = '';
  if(counted && d.tokens){
    price = d.cost_usd == null ? 'Tokens only: no price for this day.'
      : bmPage.money(d.cost_usd) + ' at the API list price, not your bill.';
    if(d.unpriced_tokens) price += ' ' + tok(d.unpriced_tokens) + ' tokens have no price.';
  }
  $('st_price').textContent = price;
  $('st_price').title = bmPage.rateText();
  $('st_off').textContent = data.off_line || '';
  $('st_cloud').textContent = data.cloud_line || '';
  var max = 1;
  lanes().forEach(function(l){ max = Math.max(max, tokensOf(d, l)); });
  var reasons = [];
  // The biggest tool stands first: on a low screen the list scrolls, and what
  // made the day big stays in view.
  var byTokens = lanes().slice().sort(function(a, b){ return tokensOf(d, b) - tokensOf(d, a); });
  $('st_tools').innerHTML = !counted ? '' : byTokens.map(function(l){
    var n = tokensOf(d, l), why = n ? '' : notRead(d, l);
    if(why){
      if(reasons.indexOf(why) < 0) reasons.push(why);
      return '<div class="tr s"><span class="cut" title="'+esc(l)+'">'+esc(l)+'</span><span class="m r" title="'+esc(why)+'">not measured</span></div>';
    }
    return '<div class="tr s"><span class="cut" title="'+esc(l)+'">'+esc(l)+'</span><span class="mono r" title="'+n.toLocaleString('en-US')+' tokens">'+tok(n)+'</span>' +
      '<span class="bar"><i class="'+(d.today ? 'work' : 'done')+'" style="width:'+(n/max*100).toFixed(1)+'%"></i></span></div>';
  }).join('') + reasons.map(function(r){ return '<p class="xs m">Not measured: '+esc(r)+'</p>'; }).join('');
  $('st_why').textContent = d.why;
  $('st_why').title = d.why;
  $('st_top').innerHTML = (d.top || []).map(function(t){
    return '<button type="button" class="li wt xs" data-sid="'+esc(t.id)+'" title="'+esc(t.title + ', ' + t.project + ', ' + t.pct + ' percent of the day. Open it in Sessions.')+'">' +
      '<span class="cut">'+esc(t.title)+'</span><span class="mono r">'+t.pct+'%</span><span class="cut m">'+esc(t.project)+'</span></button>';
  }).join('');
  $('st_cause').textContent = d.cause || '';
  var old = (Date.now() - date(d.day)) > 30*864e5;
  $('st_old').textContent = d.measured && old ? 'An old day can be low when session files were removed.' : '';
}

// The hover text of one day in the strip.
function amount(d){
  if(!d.measured) return 'not measured';
  if(empty(d)) return 'no turns stored';
  return tok(d.tokens) + ' tokens';
}

function renderStrip(){
  var max = 1;
  data.days.forEach(function(d){ max = Math.max(max, d.tokens); });
  $('st_days').innerHTML = data.days.map(function(d, i){
    return '<i class="'+(i === sel ? 'on' : d.today ? 'today' : '')+(d.measured ? '' : ' nm')+'" style="height:'+(d.tokens/max*100).toFixed(1)+'%" title="' +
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
    var text = d.times + ' times normal, ' + d.project + ' ' + d.project_pct + '%';
    return '<button type="button" class="li" data-i="'+i+'" aria-current="'+(i === sel)+'" title="'+esc(d.why + ' ' + text)+'">' +
      '<b>'+esc(dayName(d))+', '+tok(d.tokens)+'</b><span class="s m cut">'+esc(text)+'</span></button>';
  });
  $('st_stand').innerHTML = items.join('') || '<p class="s m">No day of the last 30 days stands out.</p>';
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
// A moment that is over is not told as one that still comes.
function over(r){
  var e = r.end;
  if(e.state === 'passed') return {head:'May be empty now', sub:'At the pace of the last reading it ran out ' + when(e.empty_at) + '. Use Claude Code for a new reading.'};
  if(e.state === 'empty' && e.empty_at*1000 <= Date.now()) return {head:'Empty', sub:'It was full at the last reading. It resets ' + when(r.resets_at) + '.'};
  return null;
}
function card(prefix, r, reason, pace){
  var h = r ? over(r) || headline(r) : {head:'Not measured', sub:reason.replace(/^Not measured\. /, '')};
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
  var text = function(a, b, s, anchor){ return '<text x="'+a+'" y="'+b+'" fill="var(--mut)" font-size=".8rem" text-anchor="'+anchor+'">'+s+'</text>'; };
  var out = [0,50,100].map(function(p){ return line(40, y(p), W-12, y(p), 'stroke="var(--line)"') + text(34, y(p)+4, (100-p)+'%', 'end'); });
  out.push(line(x(t0), y(0), x(t1), y(100), 'stroke="var(--mut)" stroke-dasharray="2 5"'));
  out.push(line(x(t0), y(0), x(read), y(r.pct), 'stroke="var(--work)" stroke-width="3"'));
  if(r.end.state === 'empty' || r.end.state === 'passed') out.push(line(x(read), y(r.pct), x(r.end.empty_at), y(100), 'stroke="var(--need)" stroke-width="3" stroke-dasharray="8 6"'));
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
  $('lw_helps').innerHTML = (limits.helps || []).map(function(h){
    return '<p class="s"><b>'+esc(h.title)+'</b> <span class="m">'+esc(h.text)+'</span></p>';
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
  // The days in front of the chosen one are low and see-through, so the chosen
  // day is free to see. Its own bars are solid, the tall ones too.
  var bars = [], front = null, none = new T.Matrix4().makeScale(0, 0, 0);
  var LOW = .35, FAINT = .25;
  var faint = new T.MeshStandardMaterial({metalness:.3, roughness:.4, transparent:true, opacity:FAINT, depthWrite:false});
  function seeThrough(){
    var low = 0, high = 0, m = new T.Matrix4(), pos = new T.Vector3(), q = new T.Quaternion(), size = new T.Vector3();
    bars.forEach(function(b, k){
      var before = b.i > sel;
      mesh.setMatrixAt(k, before ? none : b.m);
      if(before){
        b.m.decompose(pos, q, size);
        size.y = Math.min(size.y, LOW);
        low++; high = Math.max(high, size.y);
        front.setMatrixAt(k, m.compose(pos, q, size));
      } else front.setMatrixAt(k, none);
    });
    mesh.instanceMatrix.needsUpdate = front.instanceMatrix.needsUpdate = true;
    // A ray skips an instance outside the box it measured before.
    mesh.boundingSphere = front.boundingSphere = null;
    // How many bars of the chosen day are not drawn solid.
    cv.setAttribute('data-see', bars.filter(function(b, k){ mesh.getMatrixAt(k, m); return b.i === sel && !m.elements[5]; }).length);
    cv.setAttribute('data-front', [low, high.toFixed(2), faint.opacity].join(','));
  }
  function build(){
    if(mesh){ o.S.remove(mesh, front); mesh.dispose(); front.dispose(); }
    bars = [];
    var names = lanes(), max = 1;
    data.days.forEach(function(d){ names.forEach(function(l){ max = Math.max(max, tokensOf(d, l)); }); });
    mesh = new T.InstancedMesh(box, mat, data.days.length * names.length);
    front = new T.InstancedMesh(box, faint, data.days.length * names.length);
    ids = [];
    var m = new T.Matrix4(), q = new T.Quaternion(), pos = new T.Vector3(), size = new T.Vector3();
    data.days.forEach(function(d, i){ names.forEach(function(l, j){
      var n = tokensOf(d, l);
      if(!n) return;
      m.compose(pos.set(xOf(j, names.length), 0, zOf(i)), q, size.set(1, Math.max(.08, n/max*7), 1));
      mesh.setMatrixAt(ids.length, m);
      var c = o.K(d.today ? '#F5B445' : '#3A74C8');
      mesh.setColorAt(ids.length, c);
      front.setColorAt(ids.length, c);
      bars.push({i:i, m:m.clone()});
      ids.push(i);
    }); });
    mesh.count = front.count = ids.length;
    o.S.add(mesh, front);
    o.dirty = 60;
  }
  function show(){
    if(!data || sel < 0) return;
    var names = lanes();
    camZ = zOf(sel);
    frameBox.scale.set(names.length * WIDE, 1, 1);
    frameBox.position.set(0, .02, camZ);
    seeThrough();
    var d = data.days[sel];
    $('st_lbs').innerHTML = '';
    labels = names.map(function(l, j){
      var n = tokensOf(d, l);
      // Every lane has its name: without tokens it says "0", or "not measured".
      var why = n ? '' : notRead(d, l) || (d.measured && !empty(d) ? '' : amount(d));
      var v = n ? tok(n) : why ? 'not measured' : '0';
      var el = document.createElement('div');
      el.className = 'lb xs';
      el.title = l + ': ' + (why ? 'not measured. ' + why : v + ' tokens');
      el.innerHTML = '<b>'+esc(l)+'</b><span class="mono m">'+v+'</span>';
      $('st_lbs').appendChild(el);
      return {el:el, x:xOf(j, names.length)};
    });
    o.dirty = 60;
  }
  var half = function(){ return (lanes().length - 1) / 2 * WIDE + .45; };
  // The distance along the view from the camera at z to the floor at pz.
  var depthAt = function(z, pz){ return (121 + 31 * (z - pz)) / Math.hypot(11, 31); };
  var pixels = function(){ return (cv.clientHeight || 1) / 2 / Math.tan(o.C.fov * Math.PI / 360); };
  o.frame = function(){
    var z = o.C.position.z + (camZ + 19 - o.C.position.z) * .12;
    var mid = $('st_mid').getBoundingClientRect(), shift = 0, depth = 0;
    if(data && mid.width){
      // The lanes stand apart as far as the free room allows, and the camera
      // zooms out when even the narrow lanes do not fit.
      var n = lanes().length, px = pixels();
      var room = (mid.width - 16) * depthAt(19, .4) / (2 * px);
      var wide = n > 1 ? Math.round(Math.max(1.3, Math.min(2, (room - .45) * 2 / (n - 1))) * 100) / 100 : 1.3;
      if(wide !== WIDE){ WIDE = wide; build(); show(); }
      depth = depthAt(z, camZ + .4);
      o.C.zoom = Math.min(1, (mid.width - 16) * depth / (2 * half() * px));
      o.C.updateProjectionMatrix();
      shift = ((mid.left + mid.right) / 2 - (cv.clientWidth || 1) / 2) * depth / (px * o.C.zoom);
    }
    o.C.position.set(-shift, 11, z);
    o.C.lookAt(-shift, 0, z - 31);
    // The street moves up or down so the row of the chosen day ends right above
    // the names, also on an upright screen.
    if(o.C.view) o.C.clearViewOffset();
    if(data && mid.width){
      o.C.updateMatrixWorld();
      var w = cv.clientWidth || 1, h = cv.clientHeight || 1;
      var up = o.proj(0, 0, o.C.position.z - 18.6)[1] - ($('st_names').getBoundingClientRect().top - 2);
      if(Math.abs(up) > 1) o.C.setViewOffset(w, h, 0, up, w, h);
    }
  };
  // One row of names, in the order of the lanes, at least 8 px apart, inside
  // the free middle. A name that does not fit in one row takes two or more: no
  // name is hidden or cut.
  function rowsOf(list, room){
    for(var k = 1; k < list.length; k++){
      var fits = true;
      for(var r = 0; r < k; r++){
        var sum = -8;
        for(var j = r; j < list.length; j += k) sum += list[j].w + 8;
        fits = fits && sum <= room;
      }
      if(fits) return k;
    }
    return list.length;
  }
  o.onframe = function(){
    if(!data || sel < 0 || !labels.length) return;
    var row = $('st_names'), area = row.getBoundingClientRect();
    $('st_lbs').setAttribute('data-span', [-half(), half()].map(function(x){ return Math.round(o.proj(x, 0, camZ + .4)[0]); }).join(','));
    $('st_lbs').setAttribute('data-base', Math.round(o.proj(0, 0, camZ + .4)[1]));
    var high = 0;
    labels.forEach(function(b){
      b.w = b.el.offsetWidth; b.px = o.proj(b.x, 0, camZ + 1.6)[0];
      high = Math.max(high, b.el.offsetHeight);
    });
    var rows = rowsOf(labels, area.width), need = rows * (high + 4) - 4;
    // A new height moves the street, so it is drawn once more.
    if(Math.abs(need - area.height) > 1){ row.style.height = need + 'px'; o.dirty = Math.max(o.dirty || 0, 2); area = row.getBoundingClientRect(); }
    for(var r = 0; r < rows; r++){
      var line = labels.filter(function(b, j){ return j % rows === r; });
      var edge = area.left;
      line.forEach(function(b){ b.at = Math.max(edge, b.px - b.w/2); edge = b.at + b.w + 8; });
      edge = area.right;
      for(var i = line.length - 1; i >= 0; i--){ line[i].at = Math.min(line[i].at, edge - line[i].w); edge = line[i].at - 8; }
      line.forEach(function(b){
        b.el.style.visibility = 'visible';
        b.el.style.transform = 'translate('+Math.round(b.at)+'px,'+Math.round(area.top + r * (high + 4))+'px)';
      });
    }
  };
  o.C.position.set(0, 11, 19);
  var ray = new T.Raycaster(), ptr = new T.Vector2();
  cv.addEventListener('click', function(e){
    if(!mesh) return;
    var r = cv.getBoundingClientRect();
    ptr.set((e.clientX - r.left)/r.width*2 - 1, 1 - (e.clientY - r.top)/r.height*2);
    ray.setFromCamera(ptr, o.C);
    var hit = ray.intersectObjects([mesh, front])[0];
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
  // A still street is drawn again when its free middle changes size.
  var watch = new ResizeObserver(function(){ o.dirty = 60; });
  watch.observe($('st_mid')); watch.observe($('st_names'));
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
    var fault = 'BurnMon could not read its store: ' + (payload ? payload.error : 'no answer');
    $('st_why').textContent = fault;
    if(!data){
      $('st_name').textContent = 'No data';
      $('st_total').textContent = 'Not measured';
      $('st_sofar').classList.add('hidden');
      $('st_stand').innerHTML = '<p class="s m">'+esc(fault)+'</p>';
    }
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
  }).catch(function(e){
    var fault = 'Not measured. BurnMon could not read the limits: ' + (e && e.message ? e.message : e);
    limits = {week_reason:fault, five_hour_reason:fault, tools:[{tool:'Other tools', text:fault}]};
    renderLimits();
  });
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

// After a collection, read the street and the limits again if they are on screen.
window.onUpdate = function(){ asked = 0; if(onPage() || !$('last').classList.contains('hidden')) ask(); };

function start(){
  if(!APP){
    $('st_why').textContent = NEEDS;
    $('rw_sub').textContent = NEEDS; $('lw_sub').textContent = NEEDS;
  }
  setInterval(function(){
    if(!document.hidden && (onPage() || !$('last').classList.contains('hidden'))) ask();
  }, 60000);
  // The week line is drawn to the size of its pane, so a new size draws it again.
  new ResizeObserver(function(){ if(limits && $('lw_graph').clientHeight) graph(limits.week); }).observe($('lw_graph').parentNode);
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
  $('st_top').addEventListener('click', function(e){
    var b = e.target.closest('[data-sid]');
    if(b) bmPage.openSession(data.days[sel].day, b.getAttribute('data-sid'));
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
