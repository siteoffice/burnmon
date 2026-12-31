package look

import "testing"

// The settings panel has one height for all tabs: the longest tab, inside the
// frame and at most 56 rem. Save stands directly under the content of each tab.
func TestSettingsHeight(t *testing.T) {
	for _, size := range [][2]string{{"1536", "864"}, {"960", "864"}, {"1080", "1920"}} {
		high := size[1]
		got := framePage(t, size[0], `k.style.height='`+high+`px';
var f=ZFrame(k,{name:'App',`+frameMenu+`,ids:{settings:'set',panel:'pan'}});
var mk=function(h){var e=document.createElement('div');e.style.height=h+'px';return e;};
var foot={saveId:'sv',discardId:'dc'},a=mk(40),b=mk(400);
f.setTabs([{id:'a',label:'Look',el:a,tabId:'ta',foot:foot},{id:'b',label:'Long',el:b,tabId:'tb',foot:foot}]);
$('set').click();var p=$('pan'),r=[],one=p.offsetHeight;
var under=function(e){return $('sv').getBoundingClientRect().top-e.getBoundingClientRect().bottom;};
var body=p.querySelector('.zf-body');r.push(under(a)>=0&&under(a)<=16);
$('tb').click();r.push(p.offsetHeight===one,body.scrollHeight<=body.clientHeight,under(b)>=0&&under(b)<=16);
b.style.height='3000px';$('ta').click();var rem=parseFloat(getComputedStyle(document.documentElement).fontSize);
var kit=k.getBoundingClientRect(),box=p.getBoundingClientRect();
r.push(p.offsetHeight<=Math.round(56*rem),box.bottom<=kit.bottom,$('sv').getBoundingClientRect().bottom<=box.bottom);
return r.join(',');`)
		if got != "true,true,true,true,true,true,true" {
			t.Errorf("%s high: under a short tab, same height, no scroll, under the long tab, 56 rem, in the frame, Save in view: %s", high, got)
		}
	}
}

// Close at the top right shuts the panel; an unsaved change is asked about once.
func TestSettingsClose(t *testing.T) {
	for _, w := range []string{"1536", "960"} {
		got := framePage(t, w, `var f=ZFrame(k,{name:'App',`+frameMenu+`,ids:{settings:'set',panel:'pan'}});
var dirty=false,el=document.createElement('div');
f.setTabs([{id:'a',label:'Look',el:el,foot:{saveId:'sv',discardId:'dc'},draft:function(){return dirty;},save:function(){},discard:function(){dirty=false;}}]);
$('set').click();var p=$('pan'),c=p.querySelector('.zf-close'),r=[c.textContent];
var a=p.getBoundingClientRect(),b=c.getBoundingClientRect();r.push(a.right-b.right<=18,b.top-a.top<=18);
c.click();r.push(p.style.display);
$('set').click();dirty=true;c.click();r.push(p.style.display,p.querySelector('.zf-state').textContent!=='');
c.click();r.push(p.style.display,dirty);
return r.join('|');`)
		want := "Close|true|true|none|flex|true|none|false"
		if got != want {
			t.Errorf("%s wide: got %q, want %q", w, got, want)
		}
	}
}

// A slider shows its number at its right, also while it is dragged.
func TestSliderNumber(t *testing.T) {
	for _, w := range []string{"1536", "960"} {
		got := framePage(t, w, `var f=ZFrame(k,{name:'App',`+frameMenu+`,ids:{settings:'set',panel:'pan'}});
var el=document.createElement('div');el.innerHTML='<label>Glass<input id="g" type="range" min="52" max="100" value="62"></label>';
f.setTabs([{id:'a',label:'Look',el:el}]);$('set').click();
var g=$('g'),n=function(){return el.querySelector('.zf-num');},r=[n().textContent];
g.value='90';g.dispatchEvent(new Event('input',{bubbles:true}));r.push(n().textContent);
r.push(n().getBoundingClientRect().left>=g.getBoundingClientRect().right);
g.value='70';f.refresh();r.push(n().textContent,el.querySelectorAll('.zf-num').length);
return r.join('|');`)
		if got != "62|90|true|70|1" {
			t.Errorf("%s wide: got %q", w, got)
		}
	}
}
