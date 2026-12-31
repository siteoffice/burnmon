/* The shell: look settings (theme, glass, width, movement), the tab Look in
   Settings, and the places the app's own buttons move to. Runs after the
   page's script and, in the app, after the injected chrome. */
(function(){
"use strict";
var $ = function(id){ return document.getElementById(id); };
var APP = typeof window.bmStreet === 'function';
var THEMES = ['system','light','dark'];
var NAMES = {system:'System', light:'Light', dark:'Dark'};
var light = window.matchMedia('(prefers-color-scheme: light)');
var saved = {theme:'', glass:62, width:80, movement:true};
var look = Object.assign({}, saved);
var B = window.bmLook3D = {movement:true, theme:'dark', listeners:[]};

// Until look.json has a theme, the theme of the page storage counts.
function themeName(){ return look.theme || (window.bmPage ? bmPage.theme() : 'dark'); }

function apply(){
  var name = themeName();
  var eff = name === 'system' ? (light.matches ? 'light' : 'dark') : name;
  window.bmThemeLabel = 'Theme: ' + name;
  var kit = $('kit');
  kit.setAttribute('data-t', eff);
  kit.style.setProperty('--ga', String(ZLook.alpha(look.glass)));
  kit.style.setProperty('--glass', String(ZLook.alpha(look.glass)));
  kit.style.setProperty('--pw', look.width + 'vw');
  // The width can change the menu to icons only.
  window.dispatchEvent(new Event('zf-size'));
  B.movement = look.movement; B.theme = eff;
  if(window.bmPage && bmPage.theme() !== eff) bmPage.setTheme(eff);
  $('btn_theme').textContent = window.bmThemeLabel;
  B.listeners.forEach(function(f){ f(); });
}

// The state line of the settings panel says why a save failed.
function say(text){ if(window.bmFrame) bmFrame.say(text, !!text); }

var saving = 0;
function save(){
  var before = saved;
  saved = Object.assign({}, look);
  say('');
  if(typeof window.bmSaveLook !== 'function') return Promise.resolve();
  saving++;
  return Promise.resolve(window.bmSaveLook(saved)).catch(function(e){
    saved = before;
    say('Not saved: ' + (e && e.message ? e.message : e));
    $('btn_theme').textContent = window.bmThemeLabel + ', not saved';
  }).then(function(){ saving--; });
}

// look.json is one file for every app, so it is read again every 2 s. A draft
// that is not saved stays as it is.
function read(){
  if(typeof window.bmLook !== 'function') return;
  Promise.resolve(window.bmLook()).then(function(s){
    if(!s || saving || JSON.stringify(look) !== JSON.stringify(saved)) return;
    var next = Object.assign({}, saved, s);
    if(JSON.stringify(next) === JSON.stringify(saved)) return;
    saved = next; look = Object.assign({}, next); apply(); fill();
  }).catch(function(e){ console.error('bmLook', e); });
}
function fill(){
  if(!$('look_theme')) return;
  $('look_theme').value = themeName(); $('look_glass').value = look.glass;
  $('look_width').value = look.width; $('look_movement').value = look.movement ? 'on' : 'off';
  if(window.bmFrame) bmFrame.refresh();
}

$('btn_theme').addEventListener('click', function(){
  look.theme = THEMES[(THEMES.indexOf(themeName()) + 1) % THEMES.length];
  // The top bar saves the theme at once; other unsaved changes stay unsaved.
  var keep = look;
  look = Object.assign({}, saved, {theme:keep.theme});
  save(); look = keep;
  if($('look_theme')) $('look_theme').value = look.theme;
  apply();
});
light.addEventListener('change', apply);

// The tabs of the settings panel, Look first. The app's own tabs come from the
// page part that the app adds (bm_settings_src); the CLI report has none.
function settingsTabs(){
  var src = $('bm_settings_src');
  if(!src || !window.bmFrame) return;
  var app = window.bmSettings || {};
  var panel = document.createElement('div');
  panel.id = 'cc_look';
  panel.innerHTML =
    '<label>Theme<select id="look_theme">' + THEMES.map(function(t){ return '<option value="'+t+'">'+NAMES[t]+'</option>'; }).join('') + '</select></label>' +
    '<label>Glass, 100 is solid<input id="look_glass" type="range" min="52" max="100" step="1"></label>' +
    '<label>Width<select id="look_width"><option value="60">60 percent</option><option value="80">80 percent</option><option value="100">100 percent</option></select></label>' +
    '<label>Movement<select id="look_movement"><option value="on">On</option><option value="off">Off</option></select></label>' +
    '<div class="small" style="margin-top:8px">Saved to look.json in the BurnMon data folder. Street keeps a glass of 62 or more, so its text stays readable.</div>';
  function read(){
    look = {theme:$('look_theme').value, glass:+$('look_glass').value, width:+$('look_width').value,
      movement:$('look_movement').value === 'on'};
    apply();
  }
  panel.addEventListener('input', read);
  panel.addEventListener('change', read);
  var appFoot = {saveId:'cc_s_save', discardId:'cc_s_cancel'};
  var tabs = [{id:'look', label:'Look', tabId:'cc_tab_look', el:panel, show:fill,
    foot:{saveId:'look_save', discardId:'look_discard'},
    draft:function(){ return JSON.stringify(look) !== JSON.stringify(saved); },
    save:save,
    discard:function(){ look = Object.assign({}, saved); apply(); fill(); }}];
  [['sub','Subscription'], ['src','Sources'], ['hist','History']].forEach(function(t){
    var el = src.querySelector('[data-tab="' + t[0] + '"]');
    if(!el) return;
    // History acts at once, so it holds nothing to save.
    tabs.push({id:t[0], label:t[1], tabId:'cc_tab_' + t[0], el:el, foot:appFoot,
      draft:t[0] === 'hist' ? null : app.draft, save:app.save, discard:app.discard});
  });
  bmFrame.setTabs(tabs);
  fill();
}

function place(){
  var stamp = $('stamp');
  if(stamp) stamp.title = 'When BurnMon read your files, and the period it read';
  var sub = $('subtitle');
  if(sub) $('bmName').title = sub.textContent;
  // A lede of a section is one line; the whole text shows on hover.
  document.querySelectorAll('#pages section:not(#about) .lede').forEach(function(p){ p.title = p.textContent; });
}

function start(){
  place(); settingsTabs(); apply();
  read();
  setInterval(read, 2000);
  // "updated 2 s ago, source: ...": the age of the live numbers, counted every second.
  if(APP){
    var age = document.createElement('span');
    age.id = 'bm_updated';
    $('foot').appendChild(age);
    setInterval(function(){
      if(window.bmLiveAt) age.textContent = ZLook.updated(window.bmLiveAt, 'session files on this computer');
    }, 1000);
  }
  // three.js and the 3D base run after the first paint.
  // A timer, not a frame callback: a hidden window gets no frames.
  if(APP) setTimeout(function(){
    ['bm_three','bm_base'].forEach(function(id){
      var src = $(id);
      if(!src) return;
      var s = document.createElement('script');
      s.textContent = src.textContent;
      document.head.appendChild(s);
    });
    window.dispatchEvent(new Event('bm3d'));
  }, 50);
}
if(document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
else start();
})();
