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
  window.bmThemeLabel = NAMES[name];
  var kit = $('kit');
  kit.setAttribute('data-t', eff);
  kit.style.setProperty('--ga', String(look.glass / 100));
  kit.style.setProperty('--pw', look.width + 'vw');
  B.movement = look.movement; B.theme = eff;
  if(window.bmPage && bmPage.theme() !== eff) bmPage.setTheme(eff);
  $('btn_theme').textContent = NAMES[name];
  B.listeners.forEach(function(f){ f(); });
}

function save(){
  saved = Object.assign({}, look);
  if(typeof window.bmSaveLook !== 'function') return Promise.resolve();
  return Promise.resolve(window.bmSaveLook(saved)).catch(function(e){ console.error('bmSaveLook', e); });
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

function lookTab(){
  var overlay = $('cc_settings_overlay');
  if(!overlay) return;
  var box = overlay.firstElementChild;
  var rest = Array.prototype.slice.call(box.children);
  var tabs = document.createElement('div');
  tabs.id = 'cc_looktabs';
  tabs.innerHTML = '<button type="button" id="cc_tab_set" aria-pressed="true">Settings</button>' +
    '<button type="button" id="cc_tab_look" aria-pressed="false">Look</button>';
  var panel = document.createElement('div');
  panel.id = 'cc_look';
  panel.style.display = 'none';
  panel.innerHTML =
    '<label>Theme<select id="look_theme">' + THEMES.map(function(t){ return '<option value="'+t+'">'+NAMES[t]+'</option>'; }).join('') + '</select></label>' +
    '<label>Glass, 100 is solid<input id="look_glass" type="range" min="20" max="100" step="1"></label>' +
    '<label>Width<select id="look_width"><option value="60">60 percent</option><option value="80">80 percent</option><option value="100">100 percent</option></select></label>' +
    '<label>Movement<select id="look_movement"><option value="on">On</option><option value="off">Off</option></select></label>' +
    '<button type="button" id="look_save">Save</button> <button type="button" id="look_discard">Discard</button>' +
    '<div class="small" style="margin-top:8px">Saved to look.json in the BurnMon data folder.</div>';
  box.insertBefore(tabs, box.firstChild);
  box.appendChild(panel);
  var shown = rest.map(function(el){ return el.style.display; });
  function pick(isLook){
    rest.forEach(function(el, i){ if(el.tagName !== 'STYLE' && el.id !== 'cc_settings_error') el.style.display = isLook ? 'none' : shown[i]; });
    panel.style.display = isLook ? 'block' : 'none';
    $('cc_tab_set').setAttribute('aria-pressed', String(!isLook));
    $('cc_tab_look').setAttribute('aria-pressed', String(isLook));
    if(isLook) fill(); else discard();
  }
  function fill(){
    $('look_theme').value = themeName(); $('look_glass').value = look.glass;
    $('look_width').value = look.width; $('look_movement').value = look.movement ? 'on' : 'off';
  }
  function discard(){ look = Object.assign({}, saved); apply(); }
  panel.addEventListener('input', function(){
    look = {theme:$('look_theme').value, glass:+$('look_glass').value, width:+$('look_width').value,
      movement:$('look_movement').value === 'on'};
    apply();
  });
  $('cc_tab_set').addEventListener('click', function(){ pick(false); });
  $('cc_tab_look').addEventListener('click', function(){ pick(true); });
  $('look_save').addEventListener('click', save);
  $('look_discard').addEventListener('click', function(){ discard(); fill(); });
  // A closed dialog holds nothing that was not saved.
  new MutationObserver(function(){ if(overlay.style.display === 'none' && panel.style.display !== 'none') pick(false); })
    .observe(overlay, {attributes:true, attributeFilter:['style']});
}

function place(){
  var foot = $('foot'), stamp = $('stamp');
  if(stamp){
    stamp.title = 'When BurnMon read your files, and the period it read';
    foot.appendChild(stamp);
  }
  var cog = $('cc_settings_btn');
  if(cog){
    cog.innerHTML = '<span aria-hidden="true">&#9881;</span><span>Settings</span>';
    cog.className = ''; cog.removeAttribute('style'); cog.title = 'Settings';
    $('rail').appendChild(cog);
  }
  var sub = $('subtitle');
  if(sub) $('bmName').title = sub.textContent;
}

function start(){
  place(); lookTab(); apply();
  if(typeof window.bmLook === 'function'){
    Promise.resolve(window.bmLook()).then(function(s){
      if(!s) return;
      saved = Object.assign(saved, s); look = Object.assign({}, saved); apply();
    }).catch(function(e){ console.error('bmLook', e); });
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
