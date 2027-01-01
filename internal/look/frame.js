/* What every app shares beside the colours: the glass formula of look.json and
   the words for the age of live numbers. */
(function(){
"use strict";
window.ZLook = {
  // Up to 62 the glass is the alpha. Above it the alpha runs to 1.06, so at 100
  // the whole gradient of a pane is solid. The Go side has the same: look.Alpha.
  alpha: function(glass){ return glass <= 62 ? glass/100 : 0.62 + (glass-62)*0.44/38; },
  // The words of internal/timefmt.
  age: function(sec){
    sec = Math.max(0, Math.floor(sec));
    if(sec < 60) return sec + ' s';
    if(sec < 3600) return Math.floor(sec/60) + ' min';
    if(sec < 86400) return Math.floor(sec/3600) + ' h';
    return Math.floor(sec/86400) + ' d';
  },
  updated: function(at, source){ return 'updated ' + this.age((Date.now()-at)/1000) + ' ago, source: ' + source; }
};

// Each slider of root shows its number at its right. A call again brings the
// numbers up to date after a value was set from the outside.
window.ZSliders = function(root){
  if(!root) return;
  Array.prototype.forEach.call(root.querySelectorAll('input[type=range]'), function(r){
    if(!r.zfNum){
      var row = document.createElement('span'), num = document.createElement('output');
      row.className = 'zf-slide'; num.className = 'zf-num';
      r.parentNode.insertBefore(row, r);
      row.appendChild(r); row.appendChild(num);
      r.zfNum = num;
      r.addEventListener('input', function(){ num.textContent = r.value; });
    }
    r.zfNum.textContent = r.value;
  });
};

/* The one frame of every app: top bar (Back, name, free room, own buttons,
   Theme, Full screen), side menu (pages, icon switch, Settings), foot line and
   the settings panel. root has class kit.

   o: name; menu [{id,label,icon,cls}] or null; buttons [elements]; ids
   {back,name,theme,full,menu,settings,panel,state}; cls {top,menu}; top and
   foot, elements of the app that the frame fills (an app with its own grid);
   fullscreen() and exitFullscreen(): a false answer of fullscreen uses the
   browser's own; onopen().

   A tab: {id, label, el, tabId, foot: {saveId, discardId}, draft(), save(),
   discard(), show()}. Tabs with the same foot share its two buttons. */
window.ZFrame = function(root, o){
  o = o || {};
  var ids = o.ids || {}, cls = o.cls || {}, adopt = !!o.top;
  function el(tag, klass, id, text){
    var e = document.createElement(tag);
    if(klass) e.className = klass;
    if(id) e.id = id;
    if(text !== undefined) e.textContent = text;
    if(tag === 'button') e.type = 'button';
    return e;
  }
  function add(to){ for(var i = 1; i < arguments.length; i++) if(arguments[i]) to.appendChild(arguments[i]); return to; }

  var frame = adopt ? null : el('div', 'zf' + (o.menu ? '' : ' zf-nomenu'));
  var top = o.top || el('header', 'zf-top g ' + (cls.top || ''));
  var foot = o.foot || el('footer', 'zf-foot');
  if(adopt){ top.classList.add('zf-top'); foot.classList.add('zf-adopted'); }

  var back = el('button', 'ib zf-back', ids.back, '\u2039');
  back.title = 'Back'; back.setAttribute('aria-label', 'Back');
  var name = el('div', 'zf-name', ids.name, o.name || '');
  var mid = el('span', 'zf-mid'), sp = el('span', 'zf-sp'), own = el('span', 'zf-own');
  (o.buttons || []).forEach(function(b){ own.appendChild(b); });
  var theme = el('button', 'btn zf-theme', ids.theme, 'Theme');
  theme.title = 'Theme';
  var full = el('button', 'btn zf-full', ids.full, 'Full screen');
  full.title = 'Full screen (F11)';
  var end = el('span', 'zf-end');
  add(top, back, name, mid, sp, own, theme, full, end);

  function browserFull(){
    var d = document;
    if(d.fullscreenElement){ if(d.exitFullscreen) d.exitFullscreen(); }
    else if(d.documentElement.requestFullscreen) Promise.resolve(d.documentElement.requestFullscreen()).catch(function(e){ console.log('full screen:', e); });
  }
  full.addEventListener('click', function(){
    var answer = o.fullscreen ? o.fullscreen() : false;
    if(answer && answer.then) answer.then(function(done){ if(!done) browserFull(); }, function(e){ console.log('full screen:', e); });
    else if(!answer) browserFull();
  });

  var menu = null, main = null, settings = null, narrow = function(){};
  if(o.menu){
    menu = el('nav', 'zf-menu g ' + (cls.menu || ''), ids.menu);
    menu.setAttribute('aria-label', 'Pages');
    var item = function(klass, id, icon, label){
      var b = el('button', klass, id);
      b.title = label;
      var i = el('span', 'zf-icon', null, icon), l = el('span', 'zf-label', null, label);
      i.setAttribute('aria-hidden', 'true');
      add(b, i, l);
      return b;
    };
    o.menu.forEach(function(m){
      var b = item('zf-item ' + (m.cls || ''), null, m.icon, m.label);
      b.setAttribute('data-t', m.id);
      menu.appendChild(b);
    });
    var small = false;
    try{ small = localStorage.getItem('zf_icons') === '1'; }catch(e){}
    var icons = item('zf-icons', null, '\u21d4', 'Icons only');
    settings = item('zf-item zf-settings', ids.settings, '\u2699', 'Settings');
    settings.style.display = 'none'; // until the app gives the tabs
    add(menu, el('span', 'zf-sp'), icons, settings);
    // A frame of 1000 px or less has a menu of icons only.
    narrow = function(){
      var wide = frame.clientWidth || window.innerWidth;
      menu.classList.toggle('zf-sm', small || window.innerWidth <= 1000 || wide <= 1000);
      icons.setAttribute('aria-pressed', String(small));
    };
    icons.addEventListener('click', function(){
      small = !small;
      try{ localStorage.setItem('zf_icons', small ? '1' : '0'); }catch(e){}
      narrow();
    });
    window.addEventListener('resize', narrow);
    window.addEventListener('zf-size', narrow); // the app changed the width
  }
  if(!adopt){
    main = el('main', 'zf-main');
    add(frame, top, menu, main, foot);
    root.appendChild(frame);
    narrow();
  }

  // ---- the settings panel ------------------------------------------------
  var panel = null, tabBar, body, pfoot, close, state, tabs = [], feet = [], current = null, armed = false;
  var stored = false; // the last press saved, and nothing changed since
  function makePanel(){
    panel = el('div', 'zf-panel zf-size g', ids.panel);
    panel.setAttribute('role', 'dialog');
    panel.setAttribute('aria-label', 'Settings');
    panel.style.display = 'none';
    tabBar = el('div', 'zf-tabs');
    tabBar.setAttribute('role', 'tablist');
    body = el('div', 'zf-body');
    pfoot = el('div', 'zf-pfoot');
    state = el('span', 'zf-state', ids.state);
    state.setAttribute('role', 'status');
    pfoot.appendChild(state);
    close = el('button', 'btn zf-close', null, 'Close');
    close.addEventListener('click', function(){ toggle(false); });
    add(panel, tabBar, body, pfoot);
    window.addEventListener('resize', size);
    panel.addEventListener('input', function(){ armed = false; stored = false; refresh(); });
    panel.addEventListener('change', function(){ armed = false; stored = false; refresh(); });
    root.appendChild(panel);
  }
  function say(text, bad){
    if(!state) return;
    state.textContent = text;
    state.classList.toggle('zf-bad', !!bad);
  }
  function dirty(t){ return !!(t.draft && t.draft()); }
  // Save and Discard are off until a change of a tab that shares them.
  function refresh(){
    if(!current) return;
    ZSliders(body);
    feet.forEach(function(f){
      var here = current.foot === f.of;
      f.save.style.display = f.discard.style.display = here ? '' : 'none';
      if(!here) return;
      var off = !tabs.some(function(t){ return t.foot === f.of && dirty(t); });
      f.save.textContent = 'Save ' + current.label;
      f.save.setAttribute('aria-disabled', String(off));
      // Rule 19: the line beside Save says where the settings stand. A note or a
      // fault that the app or the panel wrote there stays.
      var auto = ['', 'No changes', 'Unsaved changes', 'Saved'].indexOf(state.textContent) >= 0;
      if(auto) state.textContent = !off ? 'Unsaved changes' : stored ? 'Saved' : 'No changes';
      f.discard.setAttribute('aria-disabled', String(off));
    });
  }
  function only(t){
    tabs.forEach(function(x){ x.el.style.display = x === t ? 'block' : 'none'; });
  }
  // One height for all tabs: that of the longest one. The CSS holds it inside
  // the frame.
  function size(){
    if(!open()) return;
    panel.style.height = '';
    var high = 0;
    tabs.forEach(function(x){ only(x); high = Math.max(high, panel.offsetHeight); });
    only(current);
    panel.style.height = high + 'px';
  }
  function show(t){
    current = t;
    only(t);
    tabs.forEach(function(x){
      x.button.setAttribute('aria-pressed', String(x === t));
      x.button.setAttribute('aria-selected', String(x === t));
    });
    if(t.show) t.show();
    refresh();
    size();
  }
  function press(button, f){
    button.addEventListener('click', function(){
      if(button.getAttribute('aria-disabled') === 'true') return;
      say('');
      var done = f();
      if(done && done.then) button.setAttribute('aria-disabled', 'true'); // one press while it saves
      if(done && done.then) done.then(function(){ stored = button.classList.contains('go'); refresh(); }, function(e){ say('Not saved: ' + (e && e.message ? e.message : e), true); refresh(); });
      else { stored = button.classList.contains('go'); refresh(); }
    });
  }
  function setTabs(list){
    if(!panel) makePanel();
    tabs = list.slice();
    tabs.forEach(function(t){
      t.button = el('button', 'btn', t.tabId, t.label);
      t.button.setAttribute('role', 'tab');
      t.button.setAttribute('data-tab-id', t.id);
      tabBar.appendChild(t.button);
      t.button.addEventListener('click', function(){ show(t); });
      body.appendChild(t.el);
      if(t.foot && !feet.some(function(f){ return f.of === t.foot; })){
        var f = { of: t.foot, save: el('button', 'btn go', t.foot.saveId), discard: el('button', 'btn', t.foot.discardId, 'Discard') };
        var mine = function(what){
          var all = tabs.filter(function(x){ return x.foot === f.of && x[what]; });
          return what === 'save' ? all.filter(dirty).slice(0, 1) : all.filter(dirty);
        };
        press(f.save, function(){ var t2 = mine('save')[0]; return t2 && t2.save(); });
        press(f.discard, function(){ mine('discard').forEach(function(x){ x.discard(); }); });
        pfoot.insertBefore(f.save, state);
        pfoot.insertBefore(f.discard, state);
        feet.push(f);
      }
    });
    tabBar.appendChild(close); // after the tabs, at the right
    if(settings) settings.style.display = '';
    show(tabs[0]);
  }
  function open(){ return !!panel && panel.style.display !== 'none'; }
  function toggle(want){
    if(!panel) return;
    if(want === undefined) want = !open();
    if(want){
      if(open()) return;
      armed = false; say('');
      panel.style.display = 'flex';
      if(o.onopen) o.onopen();
      show(current || tabs[0]);
      return;
    }
    // A change that is not saved: ask once, the next close drops it.
    var held = tabs.filter(dirty);
    if(held.length && !armed){ armed = true; say('Unsaved changes. Close again to drop them.'); return; }
    held.forEach(function(t){ if(t.discard) t.discard(); });
    armed = false; say('');
    panel.style.display = 'none';
  }
  if(settings) settings.addEventListener('click', function(){ toggle(); });
  document.addEventListener('keydown', function(e){
    if(e.key !== 'Escape' || e.defaultPrevented) return;
    if(open()){ e.preventDefault(); e.stopPropagation(); toggle(false); return; }
    if(o.exitFullscreen) o.exitFullscreen();
  });

  return { el: frame, main: main, top: top, foot: foot, menu: menu, mid: mid, own: own, end: end, back: back, theme: theme, full: full,
    panel: function(){ return panel; }, setTabs: setTabs, settings: toggle, refresh: refresh, say: say };
};
})();
