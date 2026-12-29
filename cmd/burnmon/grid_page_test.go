package main

// Every page on the grid of 12 columns, and the Sessions table as wide as its
// data. Headless Chrome with made-up data.

import "testing"

// TestGridTwelve: the pane edges of each page stand on column lines, with full
// and with almost empty data.
func TestGridTwelve(t *testing.T) {
	const script = `var bad=[];bmPage.go('now');window.__bmSetSessions(__shotSessions,{});
var pages={street:'#street',last:'#last',now:'#now',history:'#history',sessions:'#sessions',tools:'#tools'};
Object.keys(pages).forEach(function(id){bmPage.go(id);var g=document.querySelector(pages[id]),s=getComputedStyle(g),b=g.getBoundingClientRect();
var gap=parseFloat(s.columnGap),col=(b.width-11*gap)/12,n=s.gridTemplateColumns.split(' ').length;
if(n!==12)bad.push(id+' has '+n+' tracks');
function on(x,add){var k=Math.round((x-b.left-add)/(col+gap));return Math.abs(b.left+k*(col+gap)+add-x)<1.5;}
var seen=0;g.querySelectorAll('.pane,.g,#st_mid').forEach(function(p){if(!p.getClientRects().length)return;var r=p.getBoundingClientRect();seen++;
if(!on(r.left,0)||!on(r.right,col))bad.push(id+' '+(p.id||p.className)+' '+Math.round(r.left-b.left)+'+'+Math.round(r.width)+' col '+col.toFixed(1));});
if(!seen)bad.push(id+' has no pane');});
return bad.join('; ')||'ok';`
	for _, days := range []int{0, 90} {
		page := liveMadeUpPage(t, days, "dark")
		for _, size := range [][2]int{{960, 800}, {1440, 890}, {1536, 864}, {2576, 1400}} {
			if got := probe(t, page, size[0], size[1], script); got != "ok" {
				t.Errorf("%d days at %v: %s", days, size, got)
			}
		}
	}
}

// TestColumnsFitTheirData: a column of Sessions is as wide as its data, the
// title takes what is left, and only the title may be cut.
func TestColumnsFitTheirData(t *testing.T) {
	const script = `var bad=[];bmPage.go('sessions');
window.__shotSessions.forEach(function(s,i){if(i===0)s.project='';});
window.__bmSetSessions(__shotSessions,{});
var t=document.getElementById('t_sessions'),heads=t.querySelectorAll('thead th');
var rows=t.querySelectorAll('tbody tr:not(.finding-row)');
function need(c){var g=document.createRange();g.selectNodeContents(c);return g.getBoundingClientRect().width;}
Array.prototype.forEach.call(heads,function(h,i){if(i===1||!h.getClientRects().length)return;var w=0;
[h].concat(Array.prototype.map.call(rows,function(r){return r.children[i];})).concat([t.querySelector('tfoot tr').children[i]]).forEach(function(c){
w=Math.max(w,need(c));if(c.scrollWidth>c.clientWidth+1)bad.push('cut '+h.textContent+': '+c.textContent);});
var have=h.getBoundingClientRect().width;if(have>w+28)bad.push(h.textContent+' is '+Math.round(have)+' for '+Math.round(w));});
if(heads[1].getBoundingClientRect().width<200)bad.push('title '+Math.round(heads[1].getBoundingClientRect().width));
var box=t.parentNode;if(box.scrollWidth>box.clientWidth+1)bad.push('the table scrolls sideways by '+(box.scrollWidth-box.clientWidth));
var row=Array.prototype.filter.call(rows,function(r){return r.children[1].textContent.indexOf('made-up session 0 ')>=0;})[0];
if(!row||row.children[1].textContent.indexOf('no project')<0)bad.push('no project is not said');
return bad.join('; ')||'ok';`
	page := liveMadeUpPage(t, 90, "dark")
	for _, size := range [][2]int{{960, 800}, {1440, 890}, {1536, 864}, {2576, 1400}} {
		if got := probe(t, page, size[0], size[1], script); got != "ok" {
			t.Errorf("%v: %s", size, got)
		}
	}
}
