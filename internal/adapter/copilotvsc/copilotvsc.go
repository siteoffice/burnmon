// Package copilotvsc reads the JSONL file GitHub Copilot Chat in VS Code
// writes when its own OpenTelemetry export is turned on, and turns it into
// schema.Events.
//
// Confirmed on a live file (SESSION_LOG.md, 2026-09-23 A3 correction, and
// this A4 session): four settings in %APPDATA%\Code\User\settings.json
// (github.copilot.chat.otel.enabled, .exporterType "file", .outfile, and
// .dbSpanExporter.enabled) make the extension append one JSON object per
// line, mixing OTel log records (a span/event, carrying "attributes") with
// OTel metric records (carrying "scopeMetrics", no "attributes" at all) and
// occasional blank "{}" lines; this package reads only the log records and
// ignores the rest. Every log record whose attributes["event.name"] is
// "gen_ai.client.inference.operation.details" is one LLM call: model
// (gen_ai.response.model, falling back to gen_ai.request.model) and tokens
// (gen_ai.usage.input_tokens / .output_tokens) come from its own
// attributes. Each record counts as one call, never merged with another:
// Copilot Chat writes the same gen_ai.response.id on every model call of one
// agent turn (microsoft/vscode issue 351434; defaultIntentRequestHandler.ts
// hands one messageId per user turn to every loop iteration, chatMLFetcher.ts
// writes it as the response id). A real turn recorded four lines sharing one
// id, with 60281/434, 91502/369, 95281/256 and 103664/1197 input/output
// tokens in file order: four calls, 350728 input tokens, where keeping only
// the last line per id counted 103664. The record carries no span or record
// id of its own, so the dedup key (Event.RequestID) is the response id plus
// the record's own hrTime, "<response.id>@<seconds>.<nanoseconds>": unique
// per call in practice (calls of one turn are seconds apart, hrTime has
// millisecond resolution), and identical on every re-read of the same bytes,
// which is what lets the store's upsert absorb a Tail restart or a PollOnce
// repeat without counting a record twice. A line ordinal would not do: Tail
// resumes at a byte offset and would number the same record differently. A
// record without an hrTime falls back to the bare response id, so it merges
// with other such records of that id, last write wins.
//
// session.id only appears as its own
// attribute on "copilot_chat.session.start" lines (a real per-conversation
// id, distinct from the constant resource-level session.id every line
// shares for the life of the VS Code window); every inference line between
// one session.start and the next is attributed to that session.
//
// No workspace/folder/cwd attribute of any kind was found on any line of
// the real file this was built from (476KB growing to 14.7MB over one
// working session, testdata\copilotvsc\copilotvsc_fixture.jsonl is a
// stripped, representative excerpt): "project from a workspace attribute
// where present" (spec 2.3 A4) has nothing to read in practice today, so
// every copilotvsc Event carries Project == "" (unassigned, same as any
// other adapter with no project info). workspaceAttrCandidates is kept as a
// forward-compatible, best-effort lookup in case a future extension version
// adds one; VERIFY per the spec's own section 6.
//
// No prompt or message text was found in any attribute value either (every
// value on every line is under 200 bytes): the "fixture ... stripped of
// prompt text" instruction turned out to already hold for this file's own
// shape, nothing needed removing.
package copilotvsc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"burnmon/internal/schema"
)

// maxLineBytes bounds bufio.Scanner's per-line buffer, generously above
// anything seen on a real file (the largest line in the fixture is under
// 1KB; no attribute value observed anywhere carries prompt text, which is
// what would make a line grow large).
const maxLineBytes = 4 << 20

// logRecord is the shape of one OTel log-record line this package cares
// about. A metrics line ("scopeMetrics", no "attributes") or a blank "{}"
// line unmarshals into a zero-value logRecord (Attributes nil) and is
// skipped by parse.
type logRecord struct {
	HrTime     []float64      `json:"hrTime"`
	Attributes map[string]any `json:"attributes"`
}

// workspaceAttrCandidates are attribute names that might carry the VS Code
// workspace/folder path, per GitHub's own OTel documentation. None appeared
// on any span in the real file this adapter was built from (see the package
// doc); kept as a best-effort lookup, VERIFY per spec section 6.
var workspaceAttrCandidates = []string{
	"workspace.folder",
	"workspace.uri",
	"workspace.name",
	"vscode.workspace.folder",
	"cwd",
}

// PollOnce reads path (the VS Code otel.outfile the README's two settings
// produce) from the start and returns one Event per distinct
// inference record (see the package comment for the key). Both apps now
// poll through Tail below instead; PollOnce stays for a one-shot read. No offset: like
// Hermes and Copilot CLI, this is a plain 5-second poll of the whole file,
// not an incremental tail (5-second poll, per the spec's own "like Hermes"
// phrasing); UpsertEvents' own dedup (largest output per RequestID) makes a
// repeat read of unchanged lines a no-op. path == "" (A4 not configured, no
// otel.outfile set in burnmon.json) and a path that does not exist yet (the
// setting is on but VS Code has not been reloaded, or no chat has been sent
// since) both return (nil, nil), not an error, the same "not installed" idiom
// hermes.DefaultDBPath and copilotcli.DefaultDBPath use.
func PollOnce(path string) ([]schema.Event, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	return parse(f)
}

func parse(r io.Reader) ([]schema.Event, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	c := newCollector("")
	for scanner.Scan() {
		c.line(scanner.Bytes())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return c.events(), nil
}

// collector turns log-record lines into Events, one per inference record
// (keyed by recordKey; a repeated key is last write wins). sessionID is the
// session the next inference line belongs to: the last
// copilot_chat.session.start seen, carried across Tail polls.
type collector struct {
	sessionID string
	order     []string
	byRequest map[string]schema.Event
}

func newCollector(sessionID string) *collector {
	return &collector{sessionID: sessionID, byRequest: map[string]schema.Event{}}
}

func (c *collector) line(line []byte) {
	if len(bytes.TrimSpace(line)) == 0 {
		return
	}
	var rec logRecord
	if err := json.Unmarshal(line, &rec); err != nil || rec.Attributes == nil {
		// A metrics record, a blank "{}" line, or a malformed/partial
		// line (the file still being written): skip, not fatal.
		return
	}

	eventName, _ := rec.Attributes["event.name"].(string)
	switch eventName {
	case "copilot_chat.session.start":
		if sid, ok := rec.Attributes["session.id"].(string); ok && sid != "" {
			c.sessionID = sid
		}
	case "gen_ai.client.inference.operation.details":
		e, ok := inferenceEvent(rec, c.sessionID)
		if !ok {
			return
		}
		if _, seen := c.byRequest[e.RequestID]; !seen {
			c.order = append(c.order, e.RequestID)
		}
		c.byRequest[e.RequestID] = e // same key twice in one read: last write wins
	}
}

func (c *collector) events() []schema.Event {
	events := make([]schema.Event, 0, len(c.order))
	for _, id := range c.order {
		events = append(events, c.byRequest[id])
	}
	return events
}

// Tail is PollOnce with a byte offset kept between calls (WS2 follow-up,
// 2026-09-29, item 5): PollOnce re-read the whole OTel file every 5
// seconds, and the file only grows (46 MB on Wilco's laptop that day, about
// half a second of JSON decoding per poll). Tail reads only the complete
// lines appended since its last call, carrying the current session id
// across calls. It starts over from byte 0 when the path changes, the file
// shrinks, or the path now names a different file (VS Code replaced it).
// The offset lives in memory, so the first Poll after an app start reads
// the whole file once; the store's upsert (largest output per request)
// makes that re-read a no-op for what is already stored (keys repeat exactly). Not safe for
// concurrent use; each app's single poll goroutine owns one.
type Tail struct {
	path      string
	file      os.FileInfo // identity of the file offset belongs to
	offset    int64
	sessionID string
}

// Poll returns the Events in the lines appended to path since the last
// call. path == "" and a missing file both return (nil, nil), as PollOnce.
func (t *Tail) Poll(path string) ([]schema.Event, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if path != t.path || t.file == nil || !os.SameFile(t.file, fi) || fi.Size() < t.offset {
		t.path, t.offset, t.sessionID = path, 0, ""
	}
	t.file = fi
	if fi.Size() == t.offset {
		return nil, nil
	}
	if _, err := f.Seek(t.offset, io.SeekStart); err != nil {
		return nil, err
	}

	c := newCollector(t.sessionID)
	r := bufio.NewReaderSize(f, 64*1024)
	consumed := t.offset
	for {
		line, err := r.ReadBytes('\n')
		if err == io.EOF {
			break // a trailing partial line stays for the next call
		}
		if err != nil {
			return nil, err
		}
		consumed += int64(len(line))
		c.line(line)
	}
	t.offset = consumed
	t.sessionID = c.sessionID
	return c.events(), nil
}

func inferenceEvent(rec logRecord, sessionID string) (schema.Event, bool) {
	requestID, _ := rec.Attributes["gen_ai.response.id"].(string)
	if requestID == "" {
		return schema.Event{}, false
	}
	model, _ := rec.Attributes["gen_ai.response.model"].(string)
	if model == "" {
		model, _ = rec.Attributes["gen_ai.request.model"].(string)
	}

	at, hasTime := hrTimeToTime(rec.HrTime)
	if !hasTime {
		at = time.Now().UTC()
	}

	e := schema.Event{
		Vendor:    "github",
		Agent:     "copilot-vscode",
		Surface:   "vscode",
		SessionID: sessionID,
		RequestID: recordKey(requestID, rec.HrTime),
		Model:     model,
		Project:   workspaceProject(rec.Attributes),
		Input:     asInt(rec.Attributes["gen_ai.usage.input_tokens"]),
		Output:    asInt(rec.Attributes["gen_ai.usage.output_tokens"]),
		At:        at,
	}
	return e, true
}

// recordKey names one inference record: the response id (shared by every
// call of an agent turn) plus the record's hrTime, which tells the calls
// apart and is the same on every read of the file. See the package comment.
func recordKey(responseID string, hr []float64) string {
	if len(hr) != 2 {
		return responseID
	}
	return fmt.Sprintf("%s@%d.%09d", responseID, int64(hr[0]), int64(hr[1]))
}

func workspaceProject(attrs map[string]any) string {
	for _, key := range workspaceAttrCandidates {
		if v, ok := attrs[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func asInt(v any) int64 {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return 0
}

// hrTimeToTime converts an OTel JS SDK hrTime pair ([seconds, nanoseconds]
// since the Unix epoch, confirmed real on this laptop's own file: hrTime[0]
// values land squarely in 2026) into a UTC time.Time.
func hrTimeToTime(hr []float64) (time.Time, bool) {
	if len(hr) != 2 {
		return time.Time{}, false
	}
	return time.Unix(int64(hr[0]), int64(hr[1])).UTC(), true
}

