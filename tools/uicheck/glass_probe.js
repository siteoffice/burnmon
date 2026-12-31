(function(){
  var d = document, faults = [], W = window.innerWidth, H = window.innerHeight;
  function shown(e){ return !!e && e.getClientRects().length > 0 && getComputedStyle(e).visibility !== 'hidden'; }
  function q(s){ return d.querySelector(s); }
  var root = d.documentElement;
  if(root.scrollWidth > W + 1 || root.scrollHeight > H + 1) faults.push('the page scrolls: ' + root.scrollWidth + 'x' + root.scrollHeight + ' in ' + W + 'x' + H);
  var names = ['.gl-top', '.gl-scene', '.gl-nums', '.gl-totals', '.gl-card', '.gl-list', '.gl-bench', '.gl-foot'];
  var boxes = names.map(function(n){ return [n, q('#glass > ' + n)]; }).filter(function(b){ return shown(b[1]); })
    .map(function(b){ return [b[0], b[1].getBoundingClientRect()]; });
  boxes.forEach(function(a, i){
    var r = a[1];
    if(r.left < -1 || r.top < -1 || r.right > W + 1 || r.bottom > H + 1) faults.push(a[0] + ' is outside the window');
    if(r.width < 40 || r.height < 16) faults.push(a[0] + ' is ' + Math.round(r.width) + 'x' + Math.round(r.height));
    boxes.slice(i + 1).forEach(function(b){
      var s = b[1];
      if(Math.min(r.right, s.right) - Math.max(r.left, s.left) > 1 && Math.min(r.bottom, s.bottom) - Math.max(r.top, s.top) > 1) faults.push(a[0] + ' covers ' + b[0]);
    });
  });
  // Every function of today has a control or a place that can be seen and used.
  var need = ['.gl-total', '.gl-foot', '#glTok', '#glNeed', '#glWork', '#glLimit', '#glSettings', '#glTheme', '#glBack', '.zf-full',
    '[data-view="lanes"]', '[data-view="crew"]', '[data-view="station"]'];
  // Every tab is in the bar, grey when its parts are off. With room the totals
  // are a pane of their own.
  var on = window.__bdevSections.state().parts || {};
  var tabs = { now: [], waits: ['waits', 'outcomes', 'git'], burn: ['burn', 'burn_30min'], activity: ['activity', 'heatmap'],
    turns: ['turn_ticker'], programs: ['process_groups', 'processes'], todo: ['todo'] };
  Object.keys(tabs).forEach(function(t){
    if(!tabs[t].length || tabs[t].some(function(p){ return on[p] !== false; })) need.push('[data-tab-id="' + t + '"]');
  });
  need.forEach(function(s){
    if(!shown(q('#glass ' + s))) faults.push('not reachable: ' + s);
  });
  if(!shown(q('#glass>.gl-totals')) && !shown(q('#glass [data-tab-id="totals"]'))) faults.push('not reachable: the totals');
  if(!shown(q('#glass .gl-list')) && !shown(q('#glass [data-tab-id="sessions"]'))) faults.push('not reachable: the session list');
  if(!shown(q('#glass .gl-card')) && !shown(q('#glass [data-tab-id="card"]'))) faults.push('not reachable: the card');
  ['#plainToggle', '#exportBtn', '#secGear'].forEach(function(s){ if(!q(s)) faults.push('missing: ' + s); });
  // A number or the total that does not fit its place is cut off.
  Array.prototype.forEach.call(d.querySelectorAll('#glass .gl-nums>div, #glass .gl-total'), function(e){
    var n = e.querySelector('.num') || e;
    if(shown(e) && n.scrollWidth > e.clientWidth + 1) faults.push('cut off: ' + (n.id || 'total'));
  });
  // A control that sticks out of its bar is cut off.
  Array.prototype.forEach.call(d.querySelectorAll('#glass .gl-top button, #glass .gl-views button'), function(b){
    if(!shown(b)) return;
    var r = b.getBoundingClientRect(), p = b.closest('.gl-top, .gl-scene').getBoundingClientRect();
    if(r.right > p.right + 1 || r.bottom > p.bottom + 1 || r.left < p.left - 1) faults.push('cut off: ' + (b.id || b.textContent));
  });
  return faults;
})
