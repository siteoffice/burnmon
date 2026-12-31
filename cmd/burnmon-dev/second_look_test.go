//go:build windows

package main

import (
	"fmt"
	"strings"
	"testing"
)

// Glass has no More button and no menu; Classic keeps Plain and Export.
func TestNoMoreButton(t *testing.T) {
	page := withGlass(pageHTML)
	for _, id := range []string{"glMore", "glMenu", "glPlain", "glExport"} {
		if strings.Contains(page, id) {
			t.Errorf("%s is still in the page", id)
		}
	}
	for _, id := range []string{`id="plainToggle"`, `id="exportBtn"`} {
		if !strings.Contains(page, id) {
			t.Errorf("Classic lost %s", id)
		}
	}
	if strings.Contains(page, "No owner rules") {
		t.Error("the page still writes a sentence about owner rules")
	}
}

// One height for all tabs of the settings of Glass, Save directly under the
// content, Close at the top right, and the slider shows its number.
func TestDevSettingsHeight(t *testing.T) {
	for _, size := range [][2]int{{1536, 864}, {960, 864}, {1080, 1920}} {
		w, h := windowFor(size[0], size[1])
		o := glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"}
		r := glassRun(t, o, w, h, `q('#glass #glSettings').click();
var g=q('#secSettings'),x=function(e){return e.getBoundingClientRect();},high=[],under=[];
// The made-up data holds 0 where these controls cannot: take what they show as saved.
['secLampRows','secLampSize','secLampSweat'].forEach(function(id){var e=q('#'+id);e.__gs=e.value;});
var rem=parseFloat(d.defaultView.getComputedStyle(d.documentElement).fontSize);
['layout','controls','lamp','history','tabs'].forEach(function(t){
  q('#gtab_'+t).click();high.push(g.offsetHeight);
  var p=q('#gpanel_'+t),save=p.querySelector('.gearsave');
  if(save){var before=save.previousElementSibling;
    while(before&&!before.getClientRects().length)before=before.previousElementSibling;
    var gap=before?x(save).top-x(before).bottom:0;if(gap>16)under.push(t+' '+Math.round(gap));}
});
r.same=String(high.every(function(v){return v===high[0];}));r.high=high.join(' ');r.under=under.join(' ');
r.fit=String(high[0]<=Math.round(56*rem)&&x(g).bottom<=d.defaultView.innerHeight);
q('#gtab_layout').click();
var c=q('#gearClose');r.where=c.getClientRects().length+' '+Math.round(x(g).right-x(c).right)+' '+Math.round(x(c).top-x(g).top);r.close=String(c.getClientRects().length>0&&x(g).right-x(c).right<=18&&x(c).top-x(g).top<=20);
var s=q('#secGlGlass');s.value='90';s.dispatchEvent(new Event('input',{bubbles:true}));
var n=s.parentNode.querySelector('.zf-num');r.num=n?n.textContent:'none';
q('[data-gear-discard="layout"]').click();r.back=String(!!n&&n.textContent===s.value);
c.click();r.shut=String(!g.classList.contains('open'));`)
		for k, want := range map[string]string{"same": "true", "under": "", "fit": "true", "close": "true", "num": "90", "back": "true", "shut": "true"} {
			if r[k] != want {
				t.Errorf("%dx%d: %s = %v, want %q (%v)", size[0], size[1], k, r[k], want, fmt.Sprint(r["high"], " close: ", r["where"]))
			}
		}
	}
}

// The agents map has a Close button at the top right in Glass too.
func TestMapClose(t *testing.T) {
	for _, width := range []int{1536, 960} {
		w, h := windowFor(width, 864)
		o := glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "crew"}
		r := glassRun(t, o, w, h, `q('#glass #glMap').click();
var m=q('#mapOverlay'),c=q('#mapClose'),a=m.getBoundingClientRect(),b=c.getBoundingClientRect();
r.open=String(m.classList.contains('on'));
r.top=String(c.getClientRects().length>0&&a.right-b.right<=24&&b.top-a.top<=24);
c.click();r.shut=String(!m.classList.contains('on'));`)
		for k, want := range map[string]string{"open": "true", "top": "true", "shut": "true"} {
			if r[k] != want {
				t.Errorf("%d wide: %s = %v, want %s", width, k, r[k], want)
			}
		}
	}
}
