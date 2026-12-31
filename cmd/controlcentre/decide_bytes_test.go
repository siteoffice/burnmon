//go:build windows || darwin

// decide_bytes_test.go pins what a decision shows and runs, byte for byte:
// the preview JSON, the argv and the run answer for approve, send back, stop
// and a refusal.

package main

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"testing"
	"time"

	"burnmon/internal/controls"
)

func TestDecisionBytes(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the fixed strings hold Windows paths")
	}
	var got []string
	for _, c := range []DecisionRequest{
		{Control: controls.Approve, Project: "example", Slug: "flow-review"},
		{Control: controls.SendBack, Project: "example", Slug: "flow-review"},
		{Control: controls.Stop, Agent: "ab12"},
		{Control: controls.Approve, Project: "example", Slug: "no-such-flow"},
	} {
		r := newDecisionRig(t)
		view, _ := json.Marshal([]map[string]any{{"kind": "background", "id": "ab12", "cwd": `C:\example\other`,
			"state": "blocked", "status": "waiting", "pid": 4242, "startedAt": 1761213600000}})
		r.svc.Env.AgentView = func(context.Context) ([]byte, error) { return view, nil }
		// The temp folders differ per run, so they read as fixed names.
		mask := func(v any) string {
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			root, _ := json.Marshal(r.root)
			audit, _ := json.Marshal(r.audit)
			s := strings.ReplaceAll(string(b), strings.Trim(string(audit), `"`), "AUDIT")
			return strings.ReplaceAll(s, strings.Trim(string(root), `"`), "ROOT")
		}
		pr, err := previewDecision(r.be, c)
		if err != nil {
			got = append(got, "refused: "+err.Error())
			continue
		}
		token := pr.Token
		pr.Token = "TOKEN"
		got = append(got, "preview: "+mask(pr))
		r.clock.add(time.Second)
		rv, err := runDecision(r.be, token)
		if err != nil {
			t.Fatal(err)
		}
		for _, argv := range append(r.runner.runs, r.runner.starts...) {
			got = append(got, "argv: "+mask(argv))
		}
		got = append(got, "run: "+mask(rv))
	}
	if s := strings.Join(got, "\n"); s != decisionBytes {
		t.Errorf("a decision changed:\n%s", s)
	}
}

const decisionBytes = `preview: {"token":"TOKEN","command":"C:\\example\\python.exe -I -c \"import sys; sys.path.insert(0, sys.argv[1]); import flow_transition as ft, flow_state as fs; f = ft.load_flow(sys.argv[2]); g = f.get('gate'); g = g if isinstance(g, dict) else {}; sys.exit(3) if (g.get('id') != sys.argv[4] or g.get('token') != sys.argv[5] or g.get('status') != 'awaiting-owner') else None; sys.exit(4) if sys.argv[3] not in fs.valid_verdicts(sys.argv[4]) else None; ft.cmd_gate(sys.argv[2], sys.argv[3], note='', surface='burnmon'); sys.exit(0)\" ROOT\\flows\\_lib ROOT\\flows\\example\\flow-review approve G2 t1","label":"flow-review gate G2 (example__flow__2)","expires_in_ms":5000}
argv: ["C:\\example\\python.exe","-I","-c","import sys; sys.path.insert(0, sys.argv[1]); import flow_transition as ft, flow_state as fs; f = ft.load_flow(sys.argv[2]); g = f.get('gate'); g = g if isinstance(g, dict) else {}; sys.exit(3) if (g.get('id') != sys.argv[4] or g.get('token') != sys.argv[5] or g.get('status') != 'awaiting-owner') else None; sys.exit(4) if sys.argv[3] not in fs.valid_verdicts(sys.argv[4]) else None; ft.cmd_gate(sys.argv[2], sys.argv[3], note='', surface='burnmon'); sys.exit(0)","ROOT\\flows\\_lib","ROOT\\flows\\example\\flow-review","approve","G2","t1"]
run: {"exit_code":0,"line":"gate decided","audit_path":"AUDIT"}
preview: {"token":"TOKEN","command":"C:\\example\\python.exe -I -c \"import sys; sys.path.insert(0, sys.argv[1]); import flow_transition as ft, flow_state as fs; f = ft.load_flow(sys.argv[2]); g = f.get('gate'); g = g if isinstance(g, dict) else {}; sys.exit(3) if (g.get('id') != sys.argv[4] or g.get('token') != sys.argv[5] or g.get('status') != 'awaiting-owner') else None; sys.exit(4) if sys.argv[3] not in fs.valid_verdicts(sys.argv[4]) else None; ft.cmd_gate(sys.argv[2], sys.argv[3], note='', surface='burnmon'); sys.exit(0)\" ROOT\\flows\\_lib ROOT\\flows\\example\\flow-review reject G2 t1","label":"flow-review gate G2 (example__flow__2)","expires_in_ms":5000}
argv: ["C:\\example\\python.exe","-I","-c","import sys; sys.path.insert(0, sys.argv[1]); import flow_transition as ft, flow_state as fs; f = ft.load_flow(sys.argv[2]); g = f.get('gate'); g = g if isinstance(g, dict) else {}; sys.exit(3) if (g.get('id') != sys.argv[4] or g.get('token') != sys.argv[5] or g.get('status') != 'awaiting-owner') else None; sys.exit(4) if sys.argv[3] not in fs.valid_verdicts(sys.argv[4]) else None; ft.cmd_gate(sys.argv[2], sys.argv[3], note='', surface='burnmon'); sys.exit(0)","ROOT\\flows\\_lib","ROOT\\flows\\example\\flow-review","reject","G2","t1"]
run: {"exit_code":0,"line":"gate decided","audit_path":"AUDIT"}
preview: {"token":"TOKEN","command":"C:\\example\\claude.exe stop ab12","label":"other (ab12)","expires_in_ms":5000}
argv: ["C:\\example\\claude.exe","stop","ab12"]
run: {"exit_code":0,"line":"gate decided","audit_path":"AUDIT"}
refused: this gate is not in the BurnMon snapshot: start BurnMon Dev`
