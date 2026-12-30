//go:build windows

// glass_items_test.go: the Cowork (Cloud) block, the chart colours, the
// short-cuts and the total of today in Glass.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"burnmon/internal/cloudpull"
)

// One line says how the cloud numbers arrive; the copy switch is under Advanced
// with its new name. Classic keeps its switch as it was.
func TestGlassCloudBlock(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 1, full: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1456, 985, `var shown=function(e){return String(!!e&&e.getClientRects().length>0);};
var box=q('#secCloudPull'),row=box.closest('.setcloud');
q('#glass #glSettings').click();q('#gtab_controls').click();
r.line=text('#secGlCloudLine');r.hidden=shown(box);
click('#secGlCloudAdv');r.open=shown(box);r.label=box.parentNode.textContent;
click('[data-look="classic"]');r.classic=box.parentNode.textContent;r.classicBox=shown(box);r.classicLine=shown(q('#secGlCloudLine'));`)
	has(t, r, "line", "Cowork (Cloud):")
	for k, want := range map[string]string{"hidden": "false", "open": "true", "classicBox": "true", "classicLine": "false"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
	has(t, r, "label", cloudpull.CopyLabel)
	has(t, r, "classic", cloudpull.SwitchLabel)
}

// The short-cuts of Glass, and the key in the hover text of each button.
func TestGlassKeys(t *testing.T) {
	t.Parallel()
	o := glassOpts{sessions: 3, full: true, station: true, look: "glass", theme: "dark", scene: "lanes"}
	r := glassRun(t, o, 1440, 890, `
  function scene(){return d.documentElement.getAttribute('data-scene')}
  function map(){return getComputedStyle(q('#mapOverlay')).display}
  r.tips=['[data-view="lanes"]','[data-view="crew"]','[data-view="station"]','#glMap','#glBack','.zf-full'].map(function(s){return q('#glass '+s).title}).join(' | ');
  key('c');r.c=scene();
  key('3');r.flat3=String(q('#glass .gl-scene').classList.contains('flat'));key('3');r.again=String(q('#glass .gl-scene').classList.contains('flat'));
  key('m');r.m=map();key('m');r.mm=map();r.afterMap=scene();
  key('s');r.s=scene();r.view=String(window.__bdevStationView());
  key('3');r.top=String(window.__bdevStationView());key('3');r.iso=String(window.__bdevStationView());
  var was=String(window.__bdevStationTheme());key('t');r.t=String(String(window.__bdevStationTheme())!==was);r.tScene=scene();
  var light=d.documentElement.getAttribute('data-theme');
  key('l');r.l=scene();r.theme=String(d.documentElement.getAttribute('data-theme')===light);
  key('t');r.fromLanes=scene();key('l');
  ['p','o','i'].forEach(key);r.freed=scene()+' '+qa('#stationOverlay canvas').length+' '+qa('#glass .gl-station canvas').length;
  key('s');key('Escape');r.esc=scene();
  click('#glass #glBack');r.back=scene();`)
	for k, want := range map[string]string{"c": "crew", "flat3": "true", "again": "false", "m": "flex", "mm": "none", "afterMap": "crew",
		"s": "station", "view": "iso", "top": "top", "iso": "iso", "t": "true", "tScene": "station", "l": "lanes", "theme": "true",
		"fromLanes": "station", "freed": "lanes 0 0", "esc": "station", "back": "lanes"} {
		if r[k] != want {
			t.Errorf("%s = %v, want %s", k, r[k], want)
		}
	}
	has(t, r, "tips", "Lanes (L)", "Crew (C)", "Station (S", "T for site", "Full map (M)", "Back (Esc)", "(F11)")
}

// In the tab Now one strip per measure, always in the same order, each with its
// name and its own colour.
func TestOneStripPerMeasure(t *testing.T) {
	t.Parallel()
	body := `click('#glass [data-tab-id="now"]');
r.names=Array.prototype.map.call(qa('#glass .gl-strip b'),function(e){return e.textContent}).join(',');
r.heads=Array.prototype.map.call(qa('#glass .gl-strip .gl-val'),function(e){return e.textContent}).join(' | ');
r.slots=Array.prototype.map.call(qa('#glass .gl-strip'),function(e){return e.querySelectorAll('.slot').length}).join(',');
r.tip=q('#glass .gl-strip .slot:last-of-type title').textContent;
var c=function(s){var e=q('#glass '+s);return e?getComputedStyle(e).backgroundColor:'missing'};
r.bars=[c('#coreGrid .corebar i'),c('#disksBody .sysbar i'),c('#boxMemory .sysbar i')].join(' ');
r.fills=Array.prototype.map.call(qa('#glass .gl-strip'),function(e){var b=e.querySelector('rect.gl-v');return b?getComputedStyle(b).fill:'none'}).join(' ');
r.old=String(q('#pageScroll .histwrap').getClientRects().length);`
	for theme, want := range map[string]map[string]string{
		"dark": {"bars": "rgb(24, 166, 188) rgb(168, 98, 58) rgb(115, 145, 43)",
			"fills": "rgb(124, 92, 224) rgb(24, 166, 188) rgb(115, 145, 43) rgb(194, 64, 138) rgb(168, 98, 58)"},
		"light": {"bars": "rgb(0, 137, 163) rgb(143, 78, 40) rgb(95, 122, 28)",
			"fills": "rgb(107, 70, 201) rgb(0, 137, 163) rgb(95, 122, 28) rgb(176, 48, 122) rgb(143, 78, 40)"},
	} {
		t.Run(theme, func(t *testing.T) {
			// A graphics reading and a disk load, so all five strips have a bar.
			r := glassRun(t, glassOpts{sessions: 3, full: true, look: "glass", theme: theme, scene: "lanes"}, 1440, 890, `
var s=JSON.parse(JSON.stringify(window.__fixtureSnap));s.sysmon.Cores=[10,60];s.sysmon.GPUPct=20;s.sysmon.Disks=[{Mount:'C:',UsedPercent:91,FreeGB:5,ReadBps:1,WriteBps:1}];
s.sysmon_history[0].GPUPct=20;s.sysmon_history[0].DiskReadBps=4000;window.__bdevPaintFake(s);`+body)
			if r["names"] != "Tokens,Processor,Memory,Graphics,Disk" {
				t.Errorf("names = %v", r["names"])
			}
			if r["slots"] != "30,30,30,30,30" || r["old"] != "0" {
				t.Errorf("slots %v, crossing lines shown %v", r["slots"], r["old"])
			}
			has(t, r, "heads", "peak")
			for k, v := range want {
				if r[k] != v {
					t.Errorf("%s = %v, want %s", k, r[k], v)
				}
			}
		})
	}
}

// The total of today stands in the middle of the top bar with its words, in the
// violet of tokens; where it does not fit it goes to the numbers. Never cut.
func TestTotalIsNeverCut(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{2576, 1300}, {1536, 900}, {1440, 890}, {960, 900}, {1024, 480}, {840, 600}} {
		for _, total := range []int{1234567, 123456789012} {
			t.Run(fmt.Sprintf("%dx%d_%d", size[0], size[1], total), func(t *testing.T) {
				w, h := windowFor(size[0], size[1])
				want := "1,234,567"
				if total > 1234567 {
					want = "123,456,789,012"
				}
				r := glassRun(t, glassOpts{sessions: 3, full: true, today: int64(total), look: "glass", theme: "dark", scene: "lanes"}, w, h, `
setTimeout(function(){window.dispatchEvent(new Event('resize'));
  var el=q('#glass .gl-total'),n=q('#glass .gl-totn'),bar=q('#glass .gl-top').getBoundingClientRect(),b=el.getBoundingClientRect();
  r.text=el.textContent;r.strip=String(!!el.closest('.gl-nums'));
  r.cut=String(n.scrollWidth>n.clientWidth+1||el.scrollWidth>el.clientWidth+1||b.width<1);
  r.off=String(Math.round(Math.abs((b.left+b.right)/2-(bar.left+bar.right)/2)));
  r.size=String(Math.round(10*parseFloat(getComputedStyle(n).fontSize)/parseFloat(getComputedStyle(d.documentElement).fontSize))/10);
  r.colour=getComputedStyle(n).color;
  var over=[];Array.prototype.forEach.call(qa('#glass .gl-top button, #glass .zf-name, #glass .gl-nums>div'),function(x){
    if(el.contains(x)||x.contains(el)||!x.getClientRects().length)return;var c=x.getBoundingClientRect();
    if(Math.min(b.right,c.right)-Math.max(b.left,c.left)>1&&Math.min(b.bottom,c.bottom)-Math.max(b.top,c.top)>1)over.push(x.id||x.className)});
  r.over=over.join(' ');r.out=String(b.right>window.innerWidth+1||b.left<-1);},1100);`)
				has(t, r, "text", want, "tokens today")
				for k, v := range map[string]string{"cut": "false", "over": "", "out": "false", "colour": "rgb(168, 146, 255)"} {
					if r[k] != v {
						t.Errorf("%s = %v, want %q", k, r[k], v)
					}
				}
				narrow := size[0] < 900 || size[1] < 600
				if narrow && r["strip"] != "true" {
					t.Error("a narrow or low window keeps the total in the top bar")
				}
				// With room for it the total is in the middle and big.
				if size[0] >= 1440 && total == 1234567 {
					off, _ := strconv.Atoi(strings.TrimSpace(fmt.Sprint(r["off"])))
					if r["strip"] != "false" || off > 2 || r["size"] != "2.1" {
						t.Errorf("strip %v, %v px off the middle, %v rem", r["strip"], r["off"], r["size"])
					}
				}
			})
		}
	}
}
