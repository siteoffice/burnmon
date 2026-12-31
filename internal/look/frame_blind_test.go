package look

import (
	"strings"
	"testing"
)

// The settings panel stands inside the frame, and its chosen tab looks chosen.
func TestSettingsPanelInTheFrameWithAChosenTab(t *testing.T) {
	for _, w := range []string{"960", "1536"} {
		got := framePage(t, w, `k.style.setProperty('--pw','80vw');
var f=ZFrame(k,{name:'App',`+frameMenu+`});
f.setTabs([{id:'a',label:'Look',el:document.createElement('div')},{id:'b',label:'You',el:document.createElement('div')}]);f.settings(true);
var p=k.querySelector('.zf-panel').getBoundingClientRect(),t=k.querySelector('.zf-top').getBoundingClientRect();
var tabs=k.querySelectorAll('.zf-tabs button'),a=getComputedStyle(tabs[0]),b=getComputedStyle(tabs[1]);
return [p.right<=t.right+1&&p.left>=t.left-1,a.backgroundColor!==b.backgroundColor&&a.borderTopColor!==b.borderTopColor,Math.round(p.right),Math.round(t.right)].join(',');`)
		if !strings.HasPrefix(got, "true,true,") {
			t.Errorf("%s wide: panel inside, tab marked, panel right, bar right: %s", w, got)
		}
	}
}
