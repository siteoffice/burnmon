//go:build windows || darwin

package main

import (
	"strings"
	"testing"
)

const countJS = `
var snap = {agent_counts:{open:5, working:1, your_turn:3, blocked:1, ended_30min:11, subagents:2, estimated:1}};
var exact = {agent_counts:{open:1, working:1, your_turn:0, blocked:0, ended_30min:0, subagents:1, estimated:0}};
`

func countScript(t *testing.T, tail string) string {
	t.Helper()
	i := strings.Index(pageHTML, "var AGENT_EST_TIP = ")
	if i < 0 {
		t.Fatal("page.html has no AGENT_EST_TIP")
	}
	tip := pageHTML[i : i+strings.Index(pageHTML[i:], "\n")]
	return nodeStubs + strings.TrimPrefix(tip, "var ") + "\n" + idleFn(t, "secCounts") + "\n" + idleFn(t, "agentWords") + "\n" + idleFn(t, "agentLine") + "\n" + countJS + tail
}

// The header, the map line and the Station print the same words from agent_counts.
func TestAgentWords(t *testing.T) {
	got := nodeRun(t, countScript(t, `
function show(s, plain){ secState.plain = plain; var w = agentWords(s); return [w.open, w.states, w.subs, agentLine(s)].join('|'); }
console.log(show(snap, false)); console.log(show(snap, true)); console.log(show(exact, false)); console.log(agentWords(snap).tip);`))
	want := strings.Join([]string{
		"5 open (1 estimated)|1 working, 3 your turn, 1 blocked|2 subagents|5 open (1 estimated): 1 working, 3 your turn, 1 blocked. 2 subagents",
		"5 open (1 estimated)|1 working, 3 your turn, 1 waiting for you|2 helpers|5 open (1 estimated): 1 working, 3 your turn, 1 waiting for you. 2 helpers",
		"1 open|1 working, 0 your turn, 0 blocked|1 subagent|1 open: 1 working, 0 your turn, 0 blocked. 1 subagent",
		"1 working, 3 your turn, 1 waiting for you. This tool does not report its process, so BurnMon counts it as open for 10 minutes after its last turn.",
	}, "\n")
	// tip is printed in Plain words above only when Plain is still on; show() left it off.
	want = strings.Replace(want, "1 waiting for you. This tool", "1 blocked. This tool", 1)
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// Acceptance 12: an older snapshot has no agent_counts. The page says so and counts nothing itself.
func TestOlderSnapshotSaysSo(t *testing.T) {
	got := nodeRun(t, countScript(t, `
var old = {sessions:[{state:'coding'},{state:'waiting'}], session_counts:{running:2, open:2}};
console.log([agentWords(old).open, agentLine(old), agentLine(null)].join('|'));`))
	if got != "- open|The agent count needs a newer BurnMon.|The agent count needs a newer BurnMon." {
		t.Fatalf("got %q", got)
	}
	for _, fn := range []string{"secCounts", "renderHeaderOpen", "secBodyAgents", "secBodyOutcomes"} {
		for _, bad := range []string{"session_counts", ".sessions ||", "sessions.length"} {
			if strings.Contains(pageFuncBody(t, fn), bad) {
				t.Errorf("%s still counts from %q", fn, bad)
			}
		}
	}
	if strings.Contains(pageFuncBody(t, "renderHeaderBurn"), "hdrSessions") {
		t.Error("the header still counts from its own one-second read")
	}
}

// Acceptance 9 in the Station: one figure per open session and per active subagent, also
// for a session the one-second read no longer holds. A closed session has no figure.
func TestStationDrawsWhatIsCounted(t *testing.T) {
	js := strings.ReplaceAll(stationJS, "\r\n", "\n")
	i := strings.Index(js, "function fromSnapshot(")
	body := js[i : i+strings.Index(js[i:], "\n  }\n")+5]
	got := nodeRun(t, body+`
var live = {generated_at:'2026-12-16T10:00:00Z', sessions:[{session_id:'gone', agent:'claude-code', stage:'waiting'},
  {session_id:'p', agent:'claude-code', stage:'delegating', subagents:[{session_id:'s1', agent:'claude-code', stage:'coding'}, {session_id:'s2', stage:'waiting'}]}]};
var file = {agent_counts:{open:2, subagents:1}, open_sessions:[{session_id:'quiet', agent_state:'your_turn', last_turn:''}, {session_id:'p', agent_state:'working'}],
  sessions:[{id:'p', open:true}, {id:'s1', parent_id:'p', active:true}, {id:'s2', parent_id:'p'}, {id:'gone', open:false}]};
function show(f){ return BM(live, null, f, 'w').sessions.map(function(s){ return s.id + ':' + s.stage + ':' + (s.parent || ''); }).join(','); }
var BM = fromSnapshot;
console.log(show(file) + '|' + show(null));`)
	if got != "quiet:waiting:,p:delegating:,s1:coding:p|gone:waiting:,p:delegating:,s1:coding:p,s2:waiting:p" {
		t.Fatalf("got %s", got)
	}
}

// The list shows every open session first, also one that was silent for longer than
// the list reaches, then the ended ones. State words are the four of the count.
func TestSessionRowsAreOpenThenEnded(t *testing.T) {
	js := nodeStubs + "\n" + idleFn(t, "sesRows") + `
var snap = {open_sessions:[{session_id:'quiet', open:true},{session_id:'work', open:true}],
  sessions_list:[{session_id:'work', open:true},{session_id:'gone', agent_state:'ended'}]};
console.log(sesRows(snap).map(function(r){ return r.session_id; }).join(',') + '|' + sesRows({sessions_list:[{session_id:'a', state:'running'}]}).length);`
	if got := nodeRun(t, js); got != "quiet,work,gone|1" {
		t.Fatalf("got %q", got)
	}
	html := nodeRun(t, listJS(t, `[{vendor:'a',session_id:'1',project:'p',kind:'interactive',state:'ended',agent_state:'your_turn',last_turn:'',turns:0,tokens:0,cost_usd:0},
 {vendor:'a',session_id:'2',project:'p',kind:'interactive',state:'idle',agent_state:'ended',last_turn:new Date(Date.now()-60000).toISOString(),turns:1,tokens:1,cost_usd:0},
 {vendor:'a',session_id:'3',project:'p',kind:'interactive',state:'idle',agent_state:'blocked',last_turn:new Date(Date.now()-60000).toISOString(),turns:1,tokens:1,cost_usd:0},
 {vendor:'a',session_id:'4',project:'p',kind:'interactive',state:'running',agent_state:'working',estimated:true,last_turn:new Date(Date.now()-60000).toISOString(),turns:1,tokens:1,cost_usd:0}]`))
	for _, want := range []string{">your turn<", ">ended 1 min<", ">blocked 1 min<", ">working 1 min<", "does not report its process"} {
		if !strings.Contains(html, want) {
			t.Errorf("list lacks %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, "NaN") || strings.Contains(html, ">running") {
		t.Errorf("list:\n%s", html)
	}
}

func TestMapGroupLine(t *testing.T) {
	got := nodeRun(t, nodeStubs+idleFn(t, "mapGroupCount")+`
console.log([mapGroupCount({sessions:5, subagents:0}), mapGroupCount({sessions:1, subagents:2}), mapGroupCount({sessions:2, subagents:1})].join('|'));`)
	if got != "5 sessions|1 session, 2 subagents|2 sessions, 1 subagent" {
		t.Fatalf("got %q", got)
	}
}
