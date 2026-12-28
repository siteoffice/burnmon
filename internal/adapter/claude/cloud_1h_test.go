package claude

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"burnmon/internal/pricing"
	"burnmon/internal/testexec"
)

// A cloud row with one hour writes costs the same as the transcript of that
// session.
func TestCloudRowOneHourPrice(t *testing.T) {
	dir := t.TempDir()
	// The .burnmon\cloud folder is what makes a file a drop file.
	if err := os.MkdirAll(filepath.Join(dir, ".burnmon", "cloud"), 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name, line string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(line+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	drop := write(filepath.Join(".burnmon", "cloud", "drop.jsonl"), `{"source":"burnmon-cloud-mod","ts":"2026-12-10T10:00:00Z","session_id":"s","request_id":"req_1","model":"claude-opus-5-6","agent":"main","input_tokens":2,"output_tokens":120,"cache_creation_input_tokens":1000000,"cache_creation_1h_input_tokens":600000,"cache_read_input_tokens":100}`)
	trail := write("s.jsonl", `{"type":"assistant","sessionId":"s","timestamp":"2026-12-10T10:00:00Z","requestId":"req_1","message":{"id":"msg_1","role":"assistant","model":"claude-opus-5-6","content":[{"type":"text","text":"x"}],"usage":{"input_tokens":2,"output_tokens":120,"cache_creation_input_tokens":1000000,"cache_creation":{"ephemeral_1h_input_tokens":600000,"ephemeral_5m_input_tokens":400000},"cache_read_input_tokens":100}}}`)

	cfg := pricing.Defaults()
	var cost []float64
	for _, p := range []string{drop, trail} {
		events, _, _, err := (Adapter{}).Parse(p, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(events) != 1 {
			t.Fatalf("%s: %d events", filepath.Base(p), len(events))
		}
		usd, _, _, unpriced := cfg.EventCost(events[0])
		if unpriced {
			t.Fatal("unpriced")
		}
		cost = append(cost, usd)
	}
	if cost[0] != cost[1] {
		t.Errorf("cloud row costs %v, transcript %v", cost[0], cost[1])
	}
}

// The burnmon-cloud mod puts the one hour part on the row, from the session's
// transcript. node runs the mod against a stand-in for the engine.
func TestCloudModSendsOneHourPart(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	mod, err := os.ReadFile(filepath.Join("..", "..", "..", "plugins", "burnmon-cloud", "hooks", "register.js"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(mod) + `
const line = JSON.stringify({type: 'assistant', uuid: 'u1', requestId: 'req_1', message: {id: 'msg_1',
  usage: {cache_creation_input_tokens: 10, cache_creation: {ephemeral_1h_input_tokens: 7}}}})
let written = ''
const $ = {
  env: {get: async () => 'remote_cowork'},
  session: {id: async () => 's', info: async () => ({transcriptPath: '/t.jsonl'}), messages: async () => [{role: 'assistant', uuid: 'u1'}]},
  fs: {stat: async () => ({size: line.length}), read: async (p) => { if (p !== '/t.jsonl') throw new Error('no file'); return line },
    write: async (p, text) => { written = text }},
  clock: {now: async () => Date.UTC(2026, 11, 10)},
}
const hooks = {}
register((name, fn) => { hooks[name] = fn })
const usage = {input_tokens: 2, output_tokens: 3, cache_creation_input_tokens: 10, cache_read_input_tokens: 4}
const step = hooks['turn.step']($, {turnId: 't', index: 0, model: 'm'}, async function* () { return {usage} })
while (!(await step.next()).done) {}
console.log(written.trim())
`
	cmd := testexec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var row map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &row); err != nil {
		t.Fatalf("bad row %q: %v", out, err)
	}
	if row["cache_creation_1h_input_tokens"] != float64(7) || row["request_id"] != "req_1" {
		t.Errorf("row %v, want the one hour part 7 on req_1", row)
	}
}
