package fsutil

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s holds %q (%v), want %q", path, got, err, want)
	}
}

func absent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s is there (%v), want none", path, err)
	}
}

func noTemp(t *testing.T, dir string) {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil || len(left) != 0 {
		t.Fatalf("temp files left: %v (%v)", left, err)
	}
}

// keys reads the file as an object, each value in its compact form.
func keys(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("%s holds %q: %v", path, raw, err)
	}
	out := map[string]string{}
	for k, v := range m {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		out[k] = string(b)
	}
	return out
}

func setKey(key, value string) func(map[string]json.RawMessage, bool) error {
	return func(m map[string]json.RawMessage, _ bool) error {
		m[key] = json.RawMessage(value)
		return nil
	}
}

func give(body string) func([]byte, bool) ([]byte, error) {
	return func([]byte, bool) ([]byte, error) { return []byte(body), nil }
}

func onCheck(t *testing.T, f func(path string)) {
	t.Helper()
	beforeCheck = f
	t.Cleanup(func() { beforeCheck = nil })
}

func TestUpdateJSONKeepsUnknownKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"a":1,"future":{"x":[1,2]},"text":"<a&b>"}`)
	if err := UpdateJSON(p, Options{}, setKey("b", "2")); err != nil {
		t.Fatal(err)
	}
	got := keys(t, p)
	if got["a"] != "1" || got["b"] != "2" || got["future"] != `{"x":[1,2]}` {
		t.Fatalf("file holds %v", got)
	}
	raw, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(raw), `"<a&b>"`) || !strings.HasSuffix(string(raw), "}\n") {
		t.Fatalf("file holds %q (%v)", raw, err)
	}
}

func TestUpdateJSONNewFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	err := UpdateJSON(p, Options{}, func(m map[string]json.RawMessage, exists bool) error {
		if exists || m == nil {
			t.Fatalf("m %v exists %v, want an empty map of a missing file", m, exists)
		}
		m["a"] = json.RawMessage("1")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	holds(t, p, "{\n  \"a\": 1\n}\n")
	absent(t, p+".prev")
}

func TestUpdateFilePrev(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	old := "\xef\xbb\xbf" + `{"a":1}`
	put(t, p, old)
	err := UpdateFile(p, Options{}, func(b []byte, exists bool) ([]byte, error) {
		if !exists || string(b) != `{"a":1}` {
			t.Fatalf("change got %q, %v", b, exists)
		}
		b[2] = 'z' // a change may work in place; .prev still gets the old bytes
		return []byte(`{"a":2}`), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	holds(t, p, `{"a":2}`)
	holds(t, p+".prev", old)

	fresh := filepath.Join(t.TempDir(), "new.json")
	if err := UpdateFile(fresh, Options{}, give(`{}`)); err != nil {
		t.Fatal(err)
	}
	holds(t, fresh, `{}`)
	absent(t, fresh+".prev")
}

func TestUpdateFileSameBytesWritesNothing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"a":1}`)
	then := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(p, then, then); err != nil {
		t.Fatal(err)
	}
	if err := UpdateFile(p, Options{}, give(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil || !info.ModTime().Equal(then) {
		t.Fatalf("modification time %v (%v), want %v", info.ModTime(), err, then)
	}
	absent(t, p+".prev")
}

func TestUpdateFileEmptyFile(t *testing.T) {
	old := sleep
	t.Cleanup(func() { sleep = old })

	t.Run("still empty", func(t *testing.T) {
		sleep = func(time.Duration) {}
		p := filepath.Join(t.TempDir(), "a.json")
		put(t, p, "")
		if err := UpdateJSON(p, Options{}, setKey("a", "1")); err != nil {
			t.Fatal(err)
		}
		holds(t, p, "{\n  \"a\": 1\n}\n")
	})

	t.Run("filled during the wait", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "a.json")
		put(t, p, "")
		calls := 0
		sleep = func(time.Duration) {
			if calls++; calls == 3 {
				put(t, p, `{"theirs":1}`)
			}
		}
		if err := UpdateJSON(p, Options{}, setKey("ours", "2")); err != nil {
			t.Fatal(err)
		}
		if got := keys(t, p); got["theirs"] != "1" || got["ours"] != "2" {
			t.Fatalf("file holds %v", got)
		}
	})
}

func TestUpdateFileStrangerOnce(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"first":1}`)
	calls := 0
	onCheck(t, func(path string) {
		if calls++; calls == 1 {
			put(t, path, `{"theirs":1}`)
		}
	})
	if err := UpdateJSON(p, Options{}, setKey("ours", "2")); err != nil {
		t.Fatal(err)
	}
	if got := keys(t, p); len(got) != 2 || got["theirs"] != "1" || got["ours"] != "2" {
		t.Fatalf("file holds %v", got)
	}
	holds(t, p+".prev", `{"theirs":1}`)
}

func TestUpdateFileStrangerAlways(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"theirs":0}`)
	writes, changes := 0, 0
	onCheck(t, func(path string) {
		writes++
		put(t, path, fmt.Sprintf(`{"theirs":%d}`, writes))
	})
	err := UpdateFile(p, Options{}, func([]byte, bool) ([]byte, error) {
		changes++
		return []byte(`{"ours":1}`), nil
	})
	if err == nil || !strings.Contains(err.Error(), "keeps changing") || !strings.HasSuffix(err.Error(), ": nothing was changed") {
		t.Fatalf("err = %v", err)
	}
	if changes != 4 {
		t.Errorf("change ran %d times, want 4", changes)
	}
	holds(t, p, `{"theirs":4}`)
	absent(t, p+".prev")
	noTemp(t, filepath.Dir(p))
}

func TestUpdateFileExpect(t *testing.T) {
	for _, c := range []struct {
		name   string
		expect Seen
		on     string // "" for no file
		ok     bool
	}{
		{"same", Seen{Raw: []byte(`{"a":1}`), Exists: true}, `{"a":1}`, true},
		{"still missing", Seen{}, "", true},
		{"other bytes", Seen{Raw: []byte(`{"a":1}`), Exists: true}, `{"a":2}`, false},
		{"there now", Seen{}, `{"a":1}`, false},
		{"gone", Seen{Raw: []byte(`{"a":1}`), Exists: true}, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "a.json")
			if c.on != "" {
				put(t, p, c.on)
			}
			err := UpdateFile(p, Options{Expect: &c.expect}, give(`{"b":1}`))
			if c.ok {
				if err != nil {
					t.Fatal(err)
				}
				holds(t, p, `{"b":1}`)
				return
			}
			if !errors.Is(err, ErrChanged) || strings.Count(err.Error(), p) != 1 {
				t.Fatalf("err = %v, want ErrChanged naming the file once", err)
			}
			if c.on == "" {
				absent(t, p)
			} else {
				holds(t, p, c.on)
			}
			absent(t, p+".prev")
		})
	}
}

func TestUpdateFileReadOnly(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"a":1}`)
	if err := os.Chmod(p, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(p, 0o644) })
	err := UpdateFile(p, Options{}, give(`{"a":2}`))
	if err == nil || !strings.Contains(err.Error(), "is read-only") {
		t.Fatalf("err = %v", err)
	}
	holds(t, p, `{"a":1}`)
	absent(t, p+".prev")
}

func TestUpdateFileSymlink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "real.json"), filepath.Join(dir, "link.json")
	put(t, target, `{"a":1}`)
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	if err := UpdateFile(link, Options{}, give(`{"a":2}`)); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link is no longer a link: %v", err)
	}
	holds(t, target, `{"a":2}`)
	holds(t, link+".prev", `{"a":1}`)
}

func TestUpdateFileDanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "gone.json"), filepath.Join(dir, "link.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	if err := UpdateFile(link, Options{}, give(`{"a":2}`)); err == nil {
		t.Fatal("want a refusal for a link to a file that is not there")
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link is no longer a link: %v", err)
	}
	absent(t, target)
}

func TestUpdateFileChangeError(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"a":1}`)
	sentinel := errors.New("no such part")
	err := UpdateFile(p, Options{}, func([]byte, bool) ([]byte, error) { return nil, sentinel })
	if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), p) {
		t.Fatalf("err = %v", err)
	}
	holds(t, p, `{"a":1}`)
	absent(t, p+".prev")
}

func TestUpdateFileRefusesABadResult(t *testing.T) {
	for _, bad := range []string{`[1]`, `null`, `{"a":`, ``} {
		p := filepath.Join(t.TempDir(), "a.json")
		put(t, p, `{"a":1}`)
		if err := UpdateFile(p, Options{}, give(bad)); err == nil {
			t.Fatalf("%q was accepted", bad)
		}
		holds(t, p, `{"a":1}`)
		absent(t, p+".prev")
	}
}

func TestUpdateFileMakesTheFolder(t *testing.T) {
	p := filepath.Join(t.TempDir(), "one", "two", "a.json")
	if err := UpdateFile(p, Options{}, give(`{}`)); err != nil {
		t.Fatal(err)
	}
	holds(t, p, `{}`)
}

func TestUpdateFilePrevFails(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	put(t, p, `{"a":1}`)
	if err := os.Mkdir(p+".prev", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := UpdateFile(p, Options{}, give(`{"a":2}`)); err == nil {
		t.Fatal("want an error")
	}
	holds(t, p, `{"a":1}`)
	noTemp(t, filepath.Dir(p))
}
