package fsutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadSettingsRule(t *testing.T) {
	utf16 := "\xff\xfe{\x00}\x00"
	for _, c := range []struct{ name, body, data, errHas string }{
		{"object", `{"a":1}`, `{"a":1}`, ""},
		{"byte order mark", "\xef\xbb\xbf" + `{"a":1}`, `{"a":1}`, ""},
		{"empty", "", `{}`, ""},
		{"white space", " \r\n", `{}`, ""},
		{"only a byte order mark", "\xef\xbb\xbf", `{}`, ""},
		{"missing comma", "{\n  \"a\": 1\n  \"b\": 2\n}", "", "is not valid JSON (line 3, column 3)"},
		{"cut off", `{"a": `, "", "is not valid JSON (line 1, column 6)"},
		{"text after the object", `{} x`, "", "is not valid JSON"},
		{"list", `[1]`, "", "is not a JSON object"},
		{"null", `null`, "", "is not a JSON object"},
		{"utf-16", utf16, "", "is not valid JSON"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "a.json")
			if err := os.WriteFile(p, []byte(c.body), 0o644); err != nil {
				t.Fatal(err)
			}
			data, seen, err := ReadSettings(p, 0)
			if c.errHas != "" {
				if err == nil || !strings.Contains(err.Error(), c.errHas) || !strings.Contains(err.Error(), p) {
					t.Fatalf("err = %v, want the path and %q", err, c.errHas)
				}
				return
			}
			if err != nil || string(data) != c.data || !seen.Exists || string(seen.Raw) != c.body {
				t.Fatalf("data %q seen %+v err %v", data, seen, err)
			}
		})
	}
}

func TestReadSettingsMissing(t *testing.T) {
	data, seen, err := ReadSettings(filepath.Join(t.TempDir(), "a.json"), EmptyWait)
	if err != nil || data != nil || seen.Exists {
		t.Fatalf("data %q seen %+v err %v", data, seen, err)
	}
}

func TestReadSettingsWaitsForAnEmptyFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	calls := 0
	sleep = func(time.Duration) {
		if calls++; calls == 3 {
			if err := os.WriteFile(p, []byte(`{"a":1}`), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() { sleep = time.Sleep })
	data, seen, err := ReadSettings(p, EmptyWait)
	if err != nil || string(data) != `{"a":1}` || string(seen.Raw) != `{"a":1}` {
		t.Fatalf("data %q seen %+v err %v", data, seen, err)
	}
}

func TestReadSettingsUnreadableIsNotMissing(t *testing.T) {
	p := t.TempDir() // a folder cannot be read as a file
	_, _, err := ReadSettings(p, 0)
	var se *SettingsError
	var pathError *fs.PathError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "cannot be read") || !errors.As(err, &pathError) {
		t.Fatalf("err = %v (%T), want a SettingsError that wraps a PathError", err, err)
	}
}
