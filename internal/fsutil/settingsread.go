package fsutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"time"
)

// Seen is the exact state of a file at one read; Raw includes a byte order mark.
type Seen struct {
	Raw    []byte
	Exists bool
}

// SettingsError names the file and the mistake. Line and Col are 0 when there is
// no position.
type SettingsError struct {
	Path, Reason string
	Line, Col    int
	Err          error
}

func (e *SettingsError) Error() string {
	s := e.Path + " " + e.Reason
	if e.Line > 0 {
		s += fmt.Sprintf(" (line %d, column %d)", e.Line, e.Col)
	}
	if e.Err != nil {
		cause := e.Err
		// A PathError repeats the path, which is already at the front.
		var pe *fs.PathError
		if errors.As(cause, &pe) {
			cause = pe.Err
		}
		s += ": " + cause.Error()
	}
	return s
}

func (e *SettingsError) Unwrap() error { return e.Err }

// TrimBOM takes a UTF-8 byte order mark off the front, which some Windows
// editors write and encoding/json refuses.
func TrimBOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
}

// EmptyWait is how long a reader that is about to write waits for an empty file
// to fill: another program may be between emptying it and writing it.
const EmptyWait = time.Second

const emptyPoll = 50 * time.Millisecond

// ReadSettings reads a settings file, which must hold one JSON object. A missing
// file gives nil, Seen{}, nil. A byte order mark is taken off data but stays in
// seen.Raw. A file that is empty, or only white space, is read again for up to
// emptyWait and is "{}" when it stays so. Every other case is a *SettingsError,
// so a file that cannot be read is never mistaken for a missing one.
func ReadSettings(path string, emptyWait time.Duration) (data []byte, seen Seen, err error) {
	for tries := int(emptyWait / emptyPoll); ; tries-- {
		raw, rerr := ReadFileRetry(path)
		if errors.Is(rerr, fs.ErrNotExist) {
			return nil, Seen{}, nil
		}
		if rerr != nil {
			return nil, Seen{}, &SettingsError{Path: path, Reason: "cannot be read", Err: rerr}
		}
		seen = Seen{Raw: raw, Exists: true}
		data = TrimBOM(raw)
		if len(bytes.TrimSpace(data)) > 0 {
			break
		}
		if tries <= 0 {
			return []byte("{}"), seen, nil
		}
		sleep(emptyPoll)
	}
	var object json.RawMessage
	if jerr := json.Unmarshal(data, &object); jerr != nil {
		e := &SettingsError{Path: path, Reason: "is not valid JSON", Err: jerr}
		var syntax *json.SyntaxError
		if errors.As(jerr, &syntax) {
			e.Line, e.Col = position(data, syntax.Offset)
		}
		return nil, seen, e
	}
	if object[0] != '{' {
		return nil, seen, &SettingsError{Path: path, Reason: "is not a JSON object"}
	}
	return data, seen, nil
}

// position is the line and the column, both from 1 and the column in bytes, of
// the byte a JSON syntax error stopped at: the one before offset.
func position(data []byte, offset int64) (line, col int) {
	at := min(max(int(offset)-1, 0), len(data))
	before := data[:at]
	return bytes.Count(before, []byte("\n")) + 1, at - bytes.LastIndexByte(before, '\n')
}
