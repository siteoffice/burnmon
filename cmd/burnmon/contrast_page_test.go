package main

// Run S rule 7: text on the glass has a contrast of 4.5 or more, dark and
// light, at the most see-through glass and at solid. Measured on the drawn
// page: each background up the tree is laid over the sky colour. The 3D
// street and gradients behind a pane are not counted.

import "testing"

const contrastScript = `var cv=document.createElement('canvas');cv.width=cv.height=1;var cx=cv.getContext('2d',{willReadFrequently:true});
function rgba(c){cx.clearRect(0,0,1,1);cx.fillStyle='#000';cx.fillStyle=c;cx.fillRect(0,0,1,1);var d=cx.getImageData(0,0,1,1).data;return [d[0],d[1],d[2],d[3]/255];}
function over(t,b){return [0,1,2].map(function(i){return t[i]*t[3]+b[i]*(1-t[3]);}).concat(1);}
function lum(c){var v=[0,1,2].map(function(i){var x=c[i]/255;return x<=.03928?x/12.92:Math.pow((x+.055)/1.055,2.4);});return .2126*v[0]+.7152*v[1]+.0722*v[2];}
var st=document.createElement('style');st.textContent='*{transition:none!important}';document.head.appendChild(st);void document.body.offsetHeight;
var kit=document.getElementById('kit');var sky=rgba(getComputedStyle(kit).getPropertyValue('--sky').trim());
var bad={};
function measure(where){var all=document.querySelectorAll('#kit *');for(var i=0;i<all.length;i++){var e=all[i];
if(/^(OPTION|SCRIPT|STYLE|CANVAS)$/.test(e.tagName)||e.closest('svg,#st_lbs,[disabled]'))continue;
if(!Array.prototype.some.call(e.childNodes,function(n){return n.nodeType===3&&n.nodeValue.trim();}))continue;
if(!e.getClientRects().length)continue;
var chain=[];for(var p=e;p&&p!==kit;p=p.parentElement){chain.push(p);if(p.id==='cc_settings_overlay')break;}
var bg=sky;for(var j=chain.length-1;j>=0;j--)bg=over(rgba(getComputedStyle(chain[j]).backgroundColor),bg);
var fg=over(rgba(getComputedStyle(e).color),bg);var a=lum(fg),b=lum(bg);var r=(Math.max(a,b)+.05)/(Math.min(a,b)+.05);
if(r<4.5){var k=where+' ['+fg.map(Math.round)+' on '+bg.map(Math.round)+' '+kit.getAttribute('data-t')+'] '+e.tagName+'.'+String(e.className).split(' ')[0]+'#'+e.id+' '+r.toFixed(1)+' '+e.textContent.trim().slice(0,18);bad[where+e.tagName+e.className]=k;}}}
['street','last','sessions','history','now','tools','about'].forEach(function(id){bmPage.go(id);window.__bmSetSessions(__shotSessions,{});
[0.2,1].forEach(function(g){kit.style.setProperty('--ga',g);measure(id+' '+g);});});
document.getElementById('cc_settings_btn').click();
['sub','src','hist','look'].forEach(function(t){document.getElementById('cc_tab_'+t).click();
[0.2,1].forEach(function(g){kit.style.setProperty('--ga',g);measure(t+' '+g);});});
return Object.keys(bad).map(function(k){return bad[k];}).slice(0,25).join(' ;; ')||'ok';`

func TestContrastOnGlass(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		if got := probe(t, liveMadeUpPage(t, 90, theme), 1600, 900, contrastScript); got != "ok" {
			t.Errorf("%s: %s", theme, got)
		}
	}
}
