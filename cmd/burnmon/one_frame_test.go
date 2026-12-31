package main

// The old and the new pages of BurnMon stand in one frame, their text can be
// read, and the Theme button says what BurnMon Dev says.

import "testing"

func TestOldAndNewPagesShareTheEdges(t *testing.T) {
	const script = `var bad=[],edge={};
['street','last','now','history','sessions','tools'].forEach(function(id){bmPage.go(id);var l=1e9,r=0;
document.querySelectorAll('#'+id+' .pane,#'+id+' .g,#st_mid').forEach(function(p){if(!p.getClientRects().length||!p.closest('#'+id))return;var b=p.getBoundingClientRect();l=Math.min(l,b.left);r=Math.max(r,b.right);});
edge[id]=Math.round(l)+'-'+Math.round(r);});
var all=Object.keys(edge).map(function(k){return edge[k];});
return all.every(function(e){return e===all[0];})?'ok':JSON.stringify(edge);`
	if got := probe(t, liveMadeUpPage(t, 90, "dark"), 1536, 864, script); got != "ok" {
		t.Errorf("pane edges differ: %s", got)
	}
}

func TestModelNameReadsInBothThemes(t *testing.T) {
	const script = `bmPage.go('sessions');window.__shotSessions.forEach(function(s,i){s.models={};s.models[i%2?'Claude Opus made up':'Claude Fable made up']=1;});
window.__bmSetSessions(__shotSessions,{});
function lum(c){var v=c.match(/[\d.]+/g).slice(0,3).map(function(x){x=x/255;return x<=.03928?x/12.92:Math.pow((x+.055)/1.055,2.4);});return .2126*v[0]+.7152*v[1]+.0722*v[2];}
var bad=[];document.querySelectorAll('#t_sessions tbody .pill').forEach(function(p){var s=getComputedStyle(p),a=lum(s.color),b=lum(s.backgroundColor),r=(Math.max(a,b)+.05)/(Math.min(a,b)+.05);if(r<4.5&&bad.length<3)bad.push(p.textContent+' '+r.toFixed(1));});
return bad.join('; ')||'ok';`
	for _, theme := range []string{"dark", "light"} {
		if got := probe(t, liveMadeUpPage(t, 90, theme), 1536, 864, script); got != "ok" {
			t.Errorf("%s: %s", theme, got)
		}
	}
}

func TestThemeButtonSaysAsBurnMonDev(t *testing.T) {
	got := probe(t, madeUpPage(t, 1, "dark"), 1600, 900, `return document.getElementById('btn_theme').textContent;`)
	if got != "Theme: dark" {
		t.Errorf("got %q, want %q", got, "Theme: dark")
	}
}
