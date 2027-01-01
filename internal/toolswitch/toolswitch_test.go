package toolswitch

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"burnmon/internal/pricing"
)

type fakeStore struct{ off []string }

func (f *fakeStore) SetHidden(a []string) bool {
	changed := !reflect.DeepEqual(f.off, a) && len(f.off)+len(a) > 0
	f.off = a
	return changed
}

func TestAllOnAtStart(t *testing.T) {
	rows := Rows(nil)
	if len(rows) != 7 {
		t.Fatalf("%d switches, want 7", len(rows))
	}
	for _, r := range rows {
		if !r.On || r.Label == "" {
			t.Fatalf("row %+v: all tools are on at the start", r)
		}
	}
}

func TestOffLine(t *testing.T) {
	if got := OffLine(nil); got != "" {
		t.Fatalf("nothing off: %q", got)
	}
	if got := OffLine([]string{"hermes", "codex", "nosuchtool"}); got != "Not counted: Codex, Hermes" {
		t.Fatalf("got %q", got)
	}
}

// TestSharedSwitch: a switch saved by one app is read by the other, an unknown
// name stays, and no other key of the file changes.
func TestSharedSwitch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "burnmon.json")
	if err := os.WriteFile(path, []byte(`{"cloud_pull":true,"fx_usd_eur":0.9,"tools_off":["later-tool"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	one, other := &fakeStore{}, &fakeStore{}
	if _, err := Switch(path, one, "codex", false); err != nil {
		t.Fatal(err)
	}
	if !Apply(path, other) {
		t.Fatal("the other app did not see a change")
	}
	want := []string{"later-tool", "codex"}
	if !reflect.DeepEqual(one.off, want) || !reflect.DeepEqual(other.off, want) {
		t.Fatalf("one %v, other %v, want %v", one.off, other.off, want)
	}
	raw, _ := os.ReadFile(path)
	for _, key := range []string{`"cloud_pull"`, `"fx_usd_eur"`} {
		if !strings.Contains(string(raw), key) {
			t.Fatalf("%s is gone: %s", key, raw)
		}
	}
	if !pricing.ReadCloudPull(path) {
		t.Fatal("cloud_pull lost its value")
	}
	if _, err := Switch(path, one, "codex", true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(one.off, []string{"later-tool"}) {
		t.Fatalf("after on: %v", one.off)
	}
	if _, err := Switch(path, one, "nosuchtool", false); err == nil {
		t.Fatal("an unknown tool was switched")
	}
}

// A file that cannot be parsed keeps the switches as they are.
func TestBrokenFileKeepsSwitches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "burnmon.json")
	if err := os.WriteFile(path, []byte(`{"tools_off":`), 0o600); err != nil {
		t.Fatal(err)
	}
	st := &fakeStore{off: []string{"codex"}}
	if Apply(path, st) || len(st.off) != 1 {
		t.Fatalf("switches changed: %v", st.off)
	}
}
