/* BurnMon on the shared frame. Runs right after the markup and before the
   page's script, which finds the menu and the top bar buttons by class and id. */
(function(){
"use strict";
var $ = function(id){ return document.getElementById(id); };
var page = function(id, label, icon){ return {id:id, label:label, icon:icon, cls:'tab'}; };
var f = window.bmFrame = ZFrame($('kit'), {
  name: 'BurnMon',
  ids: {back:'tab_back', name:'bmName', theme:'btn_theme', menu:'rail', settings:'cc_settings_btn',
    panel:'cc_settings_overlay', state:'cc_settings_error'},
  cls: {top:'top', menu:'rail'},
  menu: [page('street','Street','\u25a6'), page('last','Will it last','\u25ef'), page('sessions','Sessions','\u25a4'),
    page('history','History','\u2630'), page('now','Now','\u25cf'), page('tools','Tools','\u2692'), page('about','About','\u2139')],
  // The window does full screen; in a plain browser the frame uses the browser's.
  fullscreen: function(){ return window.bmToggleFullscreen ? window.bmToggleFullscreen() : false; },
  exitFullscreen: function(){ if(window.bmExitFullscreen) window.bmExitFullscreen(); },
  onopen: function(){ if(window.bmSettings) window.bmSettings.open(); }
});
f.main.id = 'bm_main';
f.foot.id = 'foot';
f.main.appendChild($('pages'));
var src = $('bm_footsrc');
while(src.firstChild) f.foot.appendChild(src.firstChild);
f.top.insertBefore($('subtitle'), f.mid);
})();
