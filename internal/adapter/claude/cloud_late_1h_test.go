package claude_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/testexec"
)

// A request whose transcript row is written after its turn has ended goes to
// Dropbox without the one hour part. The mod sends the same row again, under the
// same key, once the transcript holds it: from a timer, or at the next turn.
func TestCloudModSendsALateOneHourPart(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	mod, err := os.ReadFile(filepath.Join("..", "..", "..", "plugins", "burnmon-cloud", "hooks", "register.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, how := range []string{"timer", "turn"} {
		script := string(mod) + `
const line = JSON.stringify({type: 'assistant', uuid: 'u1', requestId: 'req_1', message: {id: 'msg_1',
  usage: {cache_creation_input_tokens: 10, cache_creation: {ephemeral_1h_input_tokens: 7}}}})
let transcript = '', clock = 1000, uuid = 'u1'
const sent = [], timers = []
const $ = {
  env: {get: async () => 'remote_cowork'},
  session: {id: async () => 's', info: async () => ({transcriptPath: '/t.jsonl'}), messages: async () => [{role: 'assistant', uuid}]},
  fs: {stat: async () => ({size: transcript.length}), read: async (p) => { if (p !== '/t.jsonl') throw new Error('no file'); return transcript },
    write: async () => {}},
  clock: {now: async () => clock++, after: (ms, fn) => { const x = {fn, cancel: () => { x.fn = undefined }}; timers.push(x); return x }},
  tool: {list: async () => [{name: 'mcp__Dropbox__create_file'}]},
  mcp: {call: async (server, tool, args) => { sent.push(args.content.trim().split('\n').map((l) => JSON.parse(l))); return {isError: false, content: []} }},
}
const hooks = {}
register((name, fn) => { hooks[name] = fn })
const usage = {input_tokens: 2, output_tokens: 3, cache_creation_input_tokens: 10, cache_read_input_tokens: 4}
const turn = async (id) => {
  const step = hooks['turn.step']($, {turnId: id, index: 0, model: 'm'}, async function* () { return {usage} })
  while (!(await step.next()).done) {}
  await hooks['turn.complete']($, {}, async () => ({}))
}
const fire = async () => { for (const x of timers.splice(0)) if (x.fn) await x.fn() }
await turn('t1')
transcript = line
if ('` + how + `' === 'timer') await fire()
else { uuid = 'u2'; await turn('t2') }
await fire()
console.log(JSON.stringify(sent))
`
		cmd := testexec.Command(node, "--input-type=module")
		cmd.Stdin = strings.NewReader(script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("node: %v\n%s", err, out)
		}
		var sent [][]map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &sent); err != nil {
			t.Fatalf("bad output %q: %v", out, err)
		}
		var first, late map[string]any
		for _, file := range sent {
			for _, row := range file {
				switch {
				case first == nil:
					first = row
				case row["step_key"] == first["step_key"]:
					late = row
				}
			}
		}
		if late == nil || late["cache_creation_1h_input_tokens"] != float64(7) || late["request_id"] != "" {
			t.Errorf("%s: sent %v, want the first row again, same key, with the one hour part 7", how, sent)
		}
	}
}
