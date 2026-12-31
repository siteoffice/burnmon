//go:build windows

// glass_room_page_test.go holds the headless Chrome tests of the one room of
// Glass: one scene behind the whole window, empty lanes and boxes, the depth of
// the lanes, the names under the boxes and the upright screen.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// roomSizes are the two window widths of the look tests.
var roomSizes = [][2]int{{1536, 864}, {960, 890}}

// roomRun is glassRun with the scene, on screen frames from a slow timer.
func roomRun(t *testing.T, o glassOpts, w, h int, body string) map[string]any {
	t.Helper()
	o.assets, o.frames, o.frameMS, o.look = true, true, 100, "glass"
	if o.theme == "" {
		o.theme = "dark"
	}
	if o.scene == "" {
		o.scene = "lanes"
	}
	ww, wh := windowFor(w, h)
	return glassRun(t, o, ww, wh, "setTimeout(function(){var o=window.__bdevGlassRoom();"+
		"function named(n){var a=[];if(o)o.S.traverseVisible(function(q){if(q.name===n)a.push(q)});return a}"+
		body+"},900);")
}

func wantAll(t *testing.T, r map[string]any, want map[string]string) {
	t.Helper()
	for k, v := range want {
		if r[k] != v {
			t.Errorf("%s = %v, want %q", k, r[k], v)
		}
	}
}

// One canvas as large as the window draws the floor and the scene, in every
// view and with no session.
func TestOneCanvas(t *testing.T) {
	for _, size := range [][2]int{{1536, 864}, {960, 890}, {1080, 1920}} {
		for _, view := range []string{"lanes", "crew", "station"} {
			for _, n := range []int{0, 5} {
				t.Run(fmt.Sprintf("%dx%d_%s_%d", size[0], size[1], view, n), func(t *testing.T) {
					r := roomRun(t, glassOpts{sessions: n, full: true, station: true, scene: view}, size[0], size[1], `
var cv=qa('#glass>canvas'),b=cv[0]&&cv[0].getBoundingClientRect();
r.canvas=String(cv.length)+' '+qa('#glass .gl-3d canvas').length;
r.full=String(!!b&&Math.abs(b.width-innerWidth)<2&&Math.abs(b.height-innerHeight)<2&&Math.abs(b.left)<1&&Math.abs(b.top)<1);
r.grid=String(!!o&&o.S.children.some(function(q){return q.type==='GridHelper'}));
r.frames=String(window.__bdevGlassFrames()>0);
r.front=String(!!d.elementFromPoint(4,innerHeight-4)&&d.elementFromPoint(4,innerHeight-4).tagName!=='CANVAS');`)
					wantAll(t, r, map[string]string{"canvas": "1 0", "full": "true", "grid": "true", "frames": "true"})
				})
			}
		}
	}
}

// The room is that of a plain ZBase: floor, grid, sky and light, in both themes.
func TestSameRoom(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		for _, view := range []string{"lanes", "crew"} {
			r := roomRun(t, glassOpts{sessions: 3, full: true, scene: view, theme: theme}, 1536, 864, `
function room(s){var g=s.S.children.filter(function(q){return q.type==='GridHelper'})[0],l=[];
  s.S.children.forEach(function(q){if(q.isLight)l.push(q.type+' '+q.intensity)});
  var c=g.geometry.attributes.color;
  return [s.M.floor.color.getHexString(),c.getX(0).toFixed(3),c.getY(0).toFixed(3),c.getZ(0).toFixed(3),g.material.opacity,g.position.y,
    s.S.background.getHexString(),s.S.fog.color.getHexString(),l.join(','),s.R.toneMappingExposure,s.R.toneMapping].join('|')}
var p=window.ZBase(d.createElement('canvas'),30);p.theme(q('#glass').getAttribute('data-t'));
r.same=room(o)===room(p)?'same':room(o)+' against '+room(p);p.dispose();`)
			wantAll(t, r, map[string]string{"same": "same"})
		}
	}
}

// With no session five empty lanes stand there and say why; with two, three of
// the lanes stay empty.
func TestEmptyLanes(t *testing.T) {
	const probe = `
var l=named('lane');r.lanes=String(l.length);r.empty=String(l.filter(function(g){return g.userData.empty}).length);
r.robots=String(named('robot').length);var n=q('#glass .gl-labels .note');r.note=n?n.textContent:'';
var p=q('#glass .gl-3d').getBoundingClientRect(),b=n&&n.getBoundingClientRect();
r.under=String(!b||b.top>=o.foot(0)[1]+p.top&&b.bottom<=q('#glass .gl-stage').getBoundingClientRect().bottom+1);
r.whole=String(!n||n.scrollWidth<=n.clientWidth+1);`
	for _, size := range roomSizes {
		for n, want := range map[int][4]string{0: {"5", "5", "0", "no session in the last 30 minutes"}, 1: {"5", "4", "1", ""}, 2: {"5", "3", "2", ""}, 8: {"8", "0", "8", ""}} {
			t.Run(fmt.Sprintf("%d_%d", size[0], n), func(t *testing.T) {
				r := roomRun(t, glassOpts{sessions: n, full: true}, size[0], size[1], probe)
				wantAll(t, r, map[string]string{"lanes": want[0], "empty": want[1], "robots": want[2], "note": want[3], "under": "true", "whole": "true"})
			})
		}
	}
}

// With no session Crew shows three boxes with two desks each and no robot.
func TestEmptyCrew(t *testing.T) {
	for _, size := range roomSizes {
		r := roomRun(t, glassOpts{full: true, scene: "crew"}, size[0], size[1], `
r.boxes=String(named('box').length);r.desks=String(named('desk').length);r.robots=String(named('robot').length);
var n=q('#glass .gl-labels .note');r.note=n?n.textContent:'';r.out=String(window.__bdevGlassOutside());
var p=q('#glass .gl-3d').getBoundingClientRect(),b=n&&n.getBoundingClientRect(),st=q('#glass .gl-stage').getBoundingClientRect();
r.under=String(!!b&&b.top>=o.boxAt(0)[1]+p.top-1&&b.bottom<=st.bottom+1);`)
		wantAll(t, r, map[string]string{"boxes": "3", "desks": "6", "robots": "0", "note": "no session in the last 30 minutes", "out": "0", "under": "true"})
	}
}

// The whole of each lane is in the picture, its far end too.
func TestLanesInPicture(t *testing.T) {
	for _, size := range roomSizes {
		for _, n := range []int{1, 5, 14} {
			t.Run(fmt.Sprintf("%d_%d", size[0], n), func(t *testing.T) {
				r := roomRun(t, glassOpts{sessions: n, full: true}, size[0], size[1], `
var p=q('#glass .gl-3d').getBoundingClientRect(),bad=[],tops={},count=named('lane').length;
for(var i=0;i<count;i++){var e=o.farEnd(i),f=o.foot(i);
  if(e[0]<0||e[0]>p.width||e[1]<0||e[1]>p.height)bad.push(i+' far end at '+Math.round(e[0])+','+Math.round(e[1])+' in '+Math.round(p.width)+'x'+Math.round(p.height));
  if(f[0]<0||f[0]>p.width||f[1]<0||f[1]>p.height)bad.push(i+' near end at '+Math.round(f[0])+','+Math.round(f[1]))}
r.bad=bad.join('; ');r.high=String(p.height>=(innerWidth>=1536?400:200));r.px=String(Math.round(p.height));
Array.prototype.forEach.call(qa('#glass .gl-labels .lb'),function(e){tops[Math.round(e.getBoundingClientRect().top)]=1});
r.rows=String(innerWidth<1536||count>8||Object.keys(tops).length===1);`)
				wantAll(t, r, map[string]string{"bad": "", "high": "true", "rows": "true"})
				t.Log("picture height", r["px"])
			})
		}
	}
}

// Working and needing lanes have a halo, idle and empty lanes none; the curve of
// the total stands beside them, and the lane that needs you has two rings.
func TestLaneGlow(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		r := roomRun(t, glassOpts{sessions: 4, full: true, theme: theme}, 1536, 864, `
var bad=[];named('lane').forEach(function(g){var n=0,rings=0;g.traverse(function(q){if(q.isSprite)n++;if(q.name==='ring')rings++});
  var st=g.userData.st;
  if(st==='work'&&n<5)bad.push('work has '+n+' halos');if(st==='need'&&(n<1||rings!==2))bad.push('need has '+n+' halos and '+rings+' rings');
  if((!st||st==='idle'||st==='done')&&n)bad.push((st||'empty')+' has a halo')});
r.states=named('lane').map(function(g){return g.userData.st||'empty'}).sort().join(' ');
r.bad=bad.join('; ');r.curve=String(named('curve').length);r.lines=String(named('minute').length);`)
		has(t, r, "states", "need", "work", "empty")
		wantAll(t, r, map[string]string{"bad": "", "curve": "1", "lines": "3"})
	}
}

// Each robot's title stands under its box, at least four words of it, over no
// other name.
func TestCrewNames(t *testing.T) {
	for _, size := range roomSizes {
		for _, n := range []int{1, 4, 8} {
			t.Run(fmt.Sprintf("%d_%d", size[0], n), func(t *testing.T) {
				r := roomRun(t, glassOpts{sessions: n, full: true, scene: "crew"}, size[0], size[1], `
var p=q('#glass .gl-3d').getBoundingClientRect(),st=q('#glass .gl-stage').getBoundingClientRect(),bad=[];
var names=qa('#glass .gl-labels .box .nm');r.n=String(names.length);
Array.prototype.forEach.call(names,function(e,i){var t=e.querySelector('.tx').firstChild,words=t.textContent.split(' ').slice(0,4).join(' ');
  var g=d.createRange();g.setStart(t,0);g.setEnd(t,words.length);var b=e.getBoundingClientRect();
  Array.prototype.forEach.call(g.getClientRects(),function(c){if(c.bottom>b.bottom+1||c.right>b.right+1)bad.push(i+' cuts its first four words')})});
var l=Array.prototype.filter.call(qa('#glass .gl-labels .lb'),function(e){return getComputedStyle(e).visibility==='visible'}).map(function(e){return e.getBoundingClientRect()});
l.forEach(function(a,i){if(a.left<st.left-1||a.right>st.right+1||a.bottom>st.bottom+1||a.top<st.top-1)bad.push(i+' outside');
  l.slice(i+1).forEach(function(c){if(a.left<c.right-1&&c.left<a.right-1&&a.top<c.bottom-1&&c.top<a.bottom-1)bad.push(i+' covers a name '+[a.left,a.top,a.right,a.bottom,c.left,c.top,c.right,c.bottom].map(Math.round))})});
Array.prototype.forEach.call(qa('#glass .gl-labels [data-at^="b"]'),function(e){var i=+e.getAttribute('data-at').slice(1);
  if(e.getBoundingClientRect().top<o.boxAt(i)[1]+p.top-2)bad.push(i+' not under its box')});
r.flat=String(!!o.crowded);r.bad=bad.join('; ');`)
				wantAll(t, r, map[string]string{"n": fmt.Sprint(n), "bad": "", "flat": "false"})
			})
		}
	}
}

// Upright with little to show, the scene takes the free room: the lowest pane
// is not left half empty.
func TestUprightFull(t *testing.T) {
	for _, n := range []int{0, 1} {
		r := roomRun(t, glassOpts{sessions: n, full: true}, 1080, 1920, `
var pane=q('#glass .gl-bench').getBoundingClientRect(),low=pane.top;
Array.prototype.forEach.call(qa('#glass .gl-benchbody *'),function(e){if(e.children.length&&!e.matches('table,svg'))return;
  var b=e.getBoundingClientRect();if(b.height&&getComputedStyle(e).visibility!=='hidden')low=Math.max(low,Math.min(b.bottom,pane.bottom))});
var free=(pane.bottom-low)/pane.height;r.free=String(free<=.15);r.share=Math.round(100*free)+' percent free';
r.scene=String(q('#glass .gl-scene').getBoundingClientRect().height>=innerHeight*.38);`)
		wantAll(t, r, map[string]string{"free": "true", "scene": "true"})
		t.Log(r["share"])
	}
}

// With BURNMON_SHOTS set to a folder: Lanes, Crew and Station with 0, 2, 8 and
// 14 sessions, wide and upright, in both themes.
func TestGlassRoomShots(t *testing.T) {
	out := os.Getenv("BURNMON_SHOTS")
	if out == "" {
		t.Skip("set BURNMON_SHOTS to a folder to write screenshots")
	}
	for _, theme := range []string{"dark", "light"} {
		for _, size := range [][2]int{{1536, 864}, {1080, 1920}} {
			for _, view := range []string{"lanes", "crew", "station"} {
				for _, n := range []int{0, 2, 8, 14} {
					name := fmt.Sprintf("m4_%s_%d_%s_%dx%d", view, n, theme, size[0], size[1])
					if !strings.Contains(name, os.Getenv("BURNMON_SHOTS_ONLY")) {
						continue
					}
					// The room stands still; the Station draws on timed frames.
					station := view == "station"
					page := glassTestPage(t, glassOpts{sessions: n, full: true, assets: true, still: !station, frames: station, frameMS: 100,
						station: true, look: "glass", theme: theme, scene: view})
					page = strings.Replace(page, "</body>", "<script>setTimeout(function(){window.__bdevEnterFakeMode();window.__bdevPaintFake(window.__fixtureSnap)},1500);setInterval(function(){var o=window.__bdevGlassRoom();if(o)o.dirty=1},700)</script></body>", 1)
					headlessChrome(t, page, fmt.Sprintf("--window-size=%d,%d", size[0], size[1]), "--use-angle=swiftshader", "--enable-unsafe-swiftshader",
						"--run-all-compositor-stages-before-draw", "--virtual-time-budget=9000", "--screenshot="+filepath.Join(out, name+".png"))
				}
			}
		}
	}
}
