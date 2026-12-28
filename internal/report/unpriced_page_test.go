package report

import (
	"os/exec"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// cut is the template from the first from up to the first to after it.
func cut(t *testing.T, from, to string) string {
	t.Helper()
	s := strings.Index(tpl, from)
	if s < 0 {
		t.Fatalf("template.html lacks %q", from)
	}
	e := strings.Index(tpl[s:], to)
	if e < 0 {
		t.Fatalf("template.html lacks %q after %q", to, from)
	}
	return tpl[s : s+e]
}

func moneyJS(t *testing.T) string {
	t.Helper()
	return `
var UI = {cur:'usd', basis:'list'};
function n(v){ return String(v||0); }
function esc(s){ return String(s==null?'':s); }
function t(k){ return k; }
` + cut(t, "function rate(){", "// tokPrecise:")
}

func nodeOut(t *testing.T, js string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	b, err := testexec.Command(node, "-e", js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	return strings.TrimSpace(string(b))
}

// The live card never reads 0.00 for a model without a price, and a session with
// priced and unpriced calls says so next to its money.
func TestLiveCardSaysNoPrice(t *testing.T) {
	card := moneyJS(t) + `
function relTimeFrom(){ return 'now'; }
function gaugeColor(){ return 'red'; }
` + cut(t, "function sessionCardDevBody(s){", "function sessionCardHTML(")
	none := nodeOut(t, card+`console.log(sessionCardDevBody({tokens:10, cost:0, no_price:true}));`)
	if !strings.Contains(none, "no price") || strings.Contains(none, "$0.00") {
		t.Errorf("unpriced card: %s", none)
	}
	part := nodeOut(t, card+`console.log(sessionCardDevBody({tokens:10, cost:1.5, no_price:true}));`)
	if !strings.Contains(part, "$1.50") || !strings.Contains(part, "no price") {
		t.Errorf("mixed card: %s", part)
	}
}

func TestUnattendedRowShowsPartMoney(t *testing.T) {
	js := moneyJS(t) + `
var tbody = {innerHTML:''};
var document = {querySelector:function(){ return tbody; }, getElementById:function(){ return null; }};
` + cut(t, "function histAge(", "// Past the cap the list stops") + `}
renderHistUnattended({unattended_runs:[{ended:'2026-12-01T10:00:00Z', project:'p', model:'m', turns:2, tokens:10, cost_usd:1.5, no_price:true}]});
console.log(tbody.innerHTML);`
	row := nodeOut(t, js)
	if !strings.Contains(row, "$1.50") || !strings.Contains(row, "no price") {
		t.Errorf("mixed run row: %s", row)
	}
}

// sessionsPage draws the Sessions table of the given sessions.
func sessionsPage(t *testing.T, sessions string) (rows, foot string) {
	t.Helper()
	js := moneyJS(t) + `
var D = {sessions: ` + sessions + `};
var SL = {}, AL = {};
var body = {innerHTML:'', rows:[], appendChild:function(r){ this.rows.push(r.innerHTML); }};
var footer = {innerHTML:''}, other = {textContent:''};
var document = {
  querySelector:function(sel){ return sel === '#t_sessions tbody' ? body : footer; },
  querySelectorAll:function(){ return []; },
  getElementById:function(){ return other; },
  createElement:function(){ return {innerHTML:'', className:'', setAttribute:function(){}}; }
};
function localStamp(s){ return s; }
` + cut(t, "  var key = UI.sort, dir = UI.dir;", "  document.getElementById('s_count')")
	// The cut is the body of renderSessions after its filter; ss is all of D.sessions.
	js = strings.Replace(js, "  var key = UI.sort", "var ss = D.sessions.slice();\n  var key = UI.sort", 1)
	out := nodeOut(t, js+`console.log(JSON.stringify([body.rows.join(''), footer.innerHTML]));`)
	parts := strings.SplitN(out, `","`, 2)
	if len(parts) != 2 {
		t.Fatalf("node output %q", out)
	}
	return parts[0], parts[1]
}

func TestSessionsTableNamesUnpricedTokens(t *testing.T) {
	rows, foot := sessionsPage(t, `[{title:'a', start:'2026-12-01T10:00:00Z', calls:2, tokens:9000, cost:1.5, unpriced_tokens:7000}]`)
	for name, got := range map[string]string{"row": rows, "footer": foot} {
		if !strings.Contains(got, "$1.50") || !strings.Contains(got, "7K tokens without a price") {
			t.Errorf("mixed %s: %s", name, got)
		}
	}
	_, foot = sessionsPage(t, `[{title:'a', start:'2026-12-01T10:00:00Z', calls:2, tokens:9000, cost:0, unpriced_tokens:9000}]`)
	if !strings.Contains(foot, "9K tokens without a price") || strings.Contains(foot, "$0.0") {
		t.Errorf("unpriced footer: %s", foot)
	}
}
