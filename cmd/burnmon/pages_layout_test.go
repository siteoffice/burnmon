package main

// The old pages in the shell of run S: each fills its height with sections of
// their own, Sessions finds a tool and a project, and Settings has four tabs.

import (
	"strings"
	"testing"
)

// TestOldPagesScrollInTheirSections is run S rule 5 for the old pages: neither
// the page nor the page frame scrolls, and every section stays in the window.
func TestOldPagesScrollInTheirSections(t *testing.T) {
	const script = `var bad=[];var k=document.getElementById('kit');var wrap=document.querySelector('.wrap');
	['now','history','sessions','tools','about'].forEach(function(id){bmPage.go(id);
	[60,80,100].forEach(function(w){k.style.setProperty('--pw',w+'vw');
	var d=document.documentElement;
	if(d.scrollHeight>innerHeight||d.scrollWidth>innerWidth)bad.push(id+' '+w+' page scrolls');
	if(wrap.scrollHeight>wrap.clientHeight+1||wrap.scrollWidth>wrap.clientWidth+1)bad.push(id+' '+w+' frame scrolls '+(wrap.scrollHeight-wrap.clientHeight)+'/'+(wrap.scrollWidth-wrap.clientWidth));
	var panes=id==='about'?[document.getElementById('about')]:document.querySelectorAll('#'+id+' .pane');
	if(!panes.length)bad.push(id+' has no section');
	Array.prototype.forEach.call(panes,function(p){var r=p.getBoundingClientRect();
	if(r.height<60||r.width<100||r.bottom>innerHeight+1||r.right>innerWidth+1)bad.push(id+' '+w+' section '+p.className+' '+Math.round(r.width)+'x'+Math.round(r.height));});});});
	return bad.join('; ')||'ok';`
	for _, days := range []int{0, 1, 90} {
		page := madeUpPage(t, days, "dark")
		for _, size := range [][2]int{{1600, 900}, {1440, 890}, {1280, 720}, {2560, 1440}} {
			if got := probe(t, page, size[0], size[1], script); got != "ok" {
				t.Errorf("%d days at %v: %s", days, size, got)
			}
		}
	}
}

func TestSearchFindsToolAndProject(t *testing.T) {
	got := probe(t, madeUpPage(t, 1, "dark"), 1600, 900, `var s=function(id,agent,project,title){return {session_id:id,agent:agent,project:project,title:title,surface:'cli',start:'2026-12-20T10:00:00Z',end:'2026-12-20T11:00:00Z',calls:1,tokens:5,cost:0,models:{}};};
	window.__bmSetSessions([s('a','codex','lighthouse','first'),s('b','hermes','harbour','second')],{});
	bmPage.go('sessions');var q=document.getElementById('f_q');
	return ['lighthouse','Hermes','second','nothing'].map(function(v){q.value=v;q.dispatchEvent(new Event('input',{bubbles:true}));
	return Array.prototype.map.call(document.querySelectorAll('#t_sessions tbody tr:not(.finding-row) td:nth-child(2)'),function(c){return c.textContent;}).join('+');}).join('|');`)
	want := "lighthouse first|harbour second|harbour second|"
	if !strings.HasPrefix(got, want) {
		t.Errorf("got %q, want prefix %q", got, want)
	}
}

func TestSettingsHasFourTabs(t *testing.T) {
	got := probe(t, madeUpPage(t, 1, "dark"), 1280, 720, `var el=function(i){return document.getElementById(i);};
	el('cc_settings_btn').click();
	var seen=function(i){var e=el(i);return !!(e&&e.getClientRects().length);};
	return ['sub','src','hist','look'].map(function(t){el('cc_tab_'+t).click();
	if(t==='src') el('cc_cloud_adv').open=true; // the copy switch is under Advanced
	var box=el('cc_settings_overlay').firstElementChild.getBoundingClientRect();
	return t+':'+['cc_s_yourSeat','cc_s_cloudPull','cc_login_add','look_theme','cc_s_save','look_save'].filter(seen).join(',')+(box.bottom>innerHeight?' outside':'');}).join('|');`)
	want := "sub:cc_s_yourSeat,cc_s_save|src:cc_s_cloudPull,cc_login_add,cc_s_save|hist:cc_s_save|look:look_theme,look_save"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The menu takes room from the Sessions table. At every width the title keeps
// 200 px or more, and no header is cut.
func TestSessionsTitleKeepsRoom(t *testing.T) {
	const script = `var bad=[];var k=document.getElementById('kit');bmPage.go('sessions');
	window.__bmSetSessions(__shotSessions,{});
	document.querySelectorAll('#t_sessions .col-owner,#t_sessions .col-client').forEach(function(c){c.classList.remove('hidden');});
	[60,80,100].forEach(function(w){k.style.setProperty('--pw',w+'vw');
	var th=document.querySelector('#t_sessions th:nth-child(2)').getBoundingClientRect().width;
	if(th<200)bad.push(innerWidth+' at '+w+': title '+Math.round(th));
	document.querySelectorAll('#t_sessions th').forEach(function(h){if(h.clientWidth&&h.scrollWidth>h.clientWidth+1)bad.push(innerWidth+' at '+w+': cut '+h.textContent);});});
	return bad.join('; ')||'ok';`
	page := liveMadeUpPage(t, 1, "dark")
	for _, size := range [][2]int{{960, 611}, {1280, 720}, {1600, 900}, {2560, 1440}} {
		if got := probe(t, page, size[0], size[1], script); got != "ok" {
			t.Errorf("%v: %s", size, got)
		}
	}
}
