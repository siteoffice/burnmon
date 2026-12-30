//go:build windows || darwin

package main

import (
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"burnmon/internal/uistyle"
)

// In the browser, the gear lists the folders when it opens, Add saves the typed
// one and Remove takes it away again. Neither counts as a change to save.
func TestPageClaudeLoginsAddAndRemove(t *testing.T) {
	t.Parallel()
	stub := `<script>window.__calls = []; window.__list = [];
window.bdevClaudeLogin = function(op, dir){
  window.__calls.push(op + ':' + dir);
  if(op === 'add') window.__list = [{path: dir, found: false, note: 'not found now; its history stays'}];
  if(op === 'remove') window.__list = [];
  return Promise.resolve(window.__list);
};</script>`
	script := `<pre id="out"></pre><script>
setTimeout(function(){
  var r = {}, byId = function(id){ return document.getElementById(id); };
  byId('secGear').click();
  byId('secLoginDir').value = 'D:\\two';
  byId('secLoginDir').dispatchEvent(new Event('input', {bubbles: true}));
  byId('secLoginAdd').click();
  setTimeout(function(){
    r.added = byId('secLogins').textContent; r.typed = byId('secLoginDir').value;
    r.state = document.querySelector('[data-gear-state="controls"]').textContent;
    byId('secLogins').querySelector('button').click();
    setTimeout(function(){ r.removed = byId('secLogins').textContent; r.calls = window.__calls; byId('out').textContent = JSON.stringify(r); }, 200);
  }, 200);
}, 500);
</script>`
	page := strings.Replace(uistyle.Inject(idlePage()), "</head>", stub+"</head>", 1)
	at := strings.LastIndex(page, "</body>")
	page = page[:at] + script + page[at:]
	dom := headlessChrome(t, page, "--virtual-time-budget=10000", "--dump-dom")
	m := regexp.MustCompile(`<pre id="out">([^<]+)</pre>`).FindSubmatch(dom)
	if m == nil {
		t.Fatal("the page script did not finish")
	}
	var got struct {
		Calls                         []string
		Added, Removed, Typed, State string
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &got); err != nil {
		t.Fatal(err)
	}
	if want := []string{"list:", `add:D:\two`, `remove:D:\two`}; !slices.Equal(got.Calls, want) {
		t.Errorf("calls = %q, want %q", got.Calls, want)
	}
	if !strings.Contains(got.Added, `D:\two (not found now; its history stays)`) || got.Removed != "" || got.Typed != "" || got.State != "No changes" {
		t.Errorf("added %q, removed %q, box %q, state %q", got.Added, got.Removed, got.Typed, got.State)
	}
}
