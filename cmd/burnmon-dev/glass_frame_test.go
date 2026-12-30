//go:build windows

// glass_frame_test.go: Glass on the shared frame, its settings and full screen.
package main

import (
	"strings"
	"testing"
)

// The top bar of the frame, in its order, and no switch between the apps.
func TestGlassUsesTheFrame(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1456, 985, `var x=function(s){return q('#glass '+s).getBoundingClientRect().left;};
r.order=String(x('.zf-back')<x('.zf-name')&&x('.zf-name')<x('#glSettings')&&x('#glSettings')<x('#glTheme')&&x('#glTheme')<x('.zf-full')&&x('.zf-full')<x('#glMore'));
r.apps=String(d.querySelectorAll('.gl-apps,[data-app]').length);
r.name=q('#glass .zf-name').textContent;
var top=q('#glass .zf-top').getBoundingClientRect(),root=parseFloat(getComputedStyle(d.documentElement).fontSize);
r.bar=[Math.round(top.left),Math.round(top.top),Math.round(top.height-3.9*root)].join(',');
var app=0;window.bdevToggleFullscreen=function(){app++;return Promise.resolve(true);};
q('#glass .zf-full').click();r.full=String(app);`)
	for k, want := range map[string]string{"order": "true", "apps": "0", "name": "BurnMon Dev", "bar": "16,16,0", "full": "1"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
}

// The settings of Glass: the size of the shared panel on every tab, the look
// and the tabs in them, no percent sizes, Save off until a change, and a second
// click closes.
func TestGlassSettings(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1456, 985, `var g=q('#secSettings'),btn=q('#glass #glSettings');
var shown=function(s){return String(q(s).getClientRects().length>0);};
btn.click();
// The made-up data holds 0 for rows, size and burn floor, which their controls
// cannot show: take what they show as saved.
['secLampRows','secLampSize','secLampSweat'].forEach(function(id){var e=q('#'+id);e.__gs=e.value;});
var size=function(){return g.offsetWidth+'x'+g.offsetHeight;},one=size();
r.first=q('#gtab_layout').textContent+'|'+q('#secSizeSave').textContent;
r.look=shown('#secGlTheme')+shown('#secSizeGrid');
r.off=q('#secSizeSave').getAttribute('aria-disabled');
q('#gtab_tabs').click();r.same=String(one===size());
var box=q('#secGlTabList [data-gl-tab="burn"]');box.click();
r.changed=q('[data-gear-save="tabs"]').getAttribute('aria-disabled');
q('[data-gear-discard="tabs"]').click();
r.back=String(q('#secGlTabList [data-gl-tab="burn"]').checked);
q('#secGlTabList [data-gl-down="0"]').click();r.order=q('#secGlTabs').value.split(',').slice(0,2).join(',');
q('[data-gear-discard="tabs"]').click();
btn.click();r.closed=String(!g.classList.contains('open'));`)
	for k, want := range map[string]string{"first": "Look|Save Look", "look": "truefalse", "off": "true", "same": "true",
		"changed": "false", "back": "true", "order": "waits,now", "closed": "true"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
}

// The saved list hides and orders the panel tabs; a bad list is not saved.
func TestTabsShowAndOrder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := saveTabs(dir, "waits,now,-burn"); err != nil {
		t.Fatal(err)
	}
	if got := loadTabs(dir); got != "waits,now,-burn" {
		t.Errorf("loaded %q", got)
	}
	for _, bad := range []string{"", "nope", "now,now", `now"><script>`} {
		if saveTabs(dir, bad) == nil {
			t.Errorf("saved %q", bad)
		}
	}
	o := glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1456, 985, `d.documentElement.setAttribute('data-tabs','tools,now,-burn');
q('#glass [data-view="lanes"]').click();window.__bdevPaintFake(window.__fixtureSnap);
var ids=Array.prototype.map.call(d.querySelectorAll('#glass .gl-tabs [data-tab-id]'),function(b){return b.getAttribute('data-tab-id');});
r.first=ids.slice(0,2).join(',');r.burn=String(ids.indexOf('burn'));`)
	if r["first"] != "tools,now" || r["burn"] != "-1" {
		t.Errorf("tabs: first %v, burn at %v", r["first"], r["burn"])
	}
	if !strings.Contains(glassJS, "data-tabs") {
		t.Error("glass.js does not read the saved tabs")
	}
}

// The settings of Glass look like the shared panel: its letters, round corners,
// no Close button of their own, Save at the left.
func TestGlassSettingsLookShared(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 2, full: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1456, 985, `q('#glass #glSettings').click();
var w=d.defaultView,css=function(s){return w.getComputedStyle(q(s));};
r.font=css('#gtab_layout').fontFamily.split(',')[0].replace(/["']/g,'')+'|'+css('#secSizeSave').fontFamily.split(',')[0].replace(/["']/g,'');
r.round=String(parseFloat(css('#secSettings').borderTopLeftRadius)>=12)+String(parseFloat(css('#secSizeSave').borderTopLeftRadius)>=8);
r.close=String(q('#gearClose').getClientRects().length);
q('#gtab_tabs').click();
var x=function(s){return q(s).getBoundingClientRect();},p=x('#secSettings'),save=x('[data-gear-save="tabs"]');
r.left=String(save.left-p.left<24)+String(save.right<=x('[data-gear-discard="tabs"]').left)+String(p.bottom-save.bottom<24);`)
	for k, want := range map[string]string{"font": "IBM Plex Sans|IBM Plex Sans", "round": "truetrue", "close": "0", "left": "truetruetrue"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
}

// The background fills the whole window at every width setting: beside the
// frame stands the colour that is in it, so no edge shows.
func TestGlassBackgroundFillsTheWindow(t *testing.T) {
	t.Parallel()
	for _, theme := range []string{"dark", "light"} {
		o := glassOpts{sessions: 2, full: true, look: "glass", theme: theme, scene: "lanes"}
		w, h := windowFor(1440, 890)
		r := glassRun(t, o, w, h, `d.documentElement.style.setProperty('--pw','80%');
var css=function(e){var s=d.defaultView.getComputedStyle(e);return s.backgroundColor+' '+s.backgroundImage};
var g=q('#glass').getBoundingClientRect();
r.in=css(q('#glass'));r.out=css(d.body);r.narrow=String(g.left>100);`)
		if r["in"] != r["out"] || r["narrow"] != "true" {
			t.Errorf("%s: in the frame %v, beside it %v, frame narrower than the window: %v", theme, r["in"], r["out"], r["narrow"])
		}
	}
}
