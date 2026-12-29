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
})();
