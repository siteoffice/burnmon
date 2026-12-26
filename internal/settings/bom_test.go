package settings

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadsAByteOrderMark(t *testing.T) {
	body := "\xef\xbb\xbf" + `{"plan_weeks":"4"}`
	dir := t.TempDir()
	p := write(t, dir, FileName, body)
	obj, raw, err := ReadObject(p)
	if err != nil || string(obj["plan_weeks"]) != `"4"` || string(raw) != body {
		t.Fatalf("obj %s, raw %q, err %v", obj["plan_weeks"], raw, err)
	}
	r, err := Show("", dir, "")
	if err != nil || r.Entry("plan_weeks").Current != "4" {
		t.Fatalf("plan_weeks = %q, err %v, want 4", r.Entry("plan_weeks").Current, err)
	}
}

func TestLoadsAByteOrderMarkRuleForMissingAndEmpty(t *testing.T) {
	missing := filepath.Join(t.TempDir(), FileName)
	if _, _, err := ReadObject(missing); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), missing) {
		t.Errorf("missing file: err = %v, want not exist with the path", err)
	}
	empty := write(t, t.TempDir(), FileName, "")
	if obj, _, err := ReadObject(empty); err != nil || obj == nil || len(obj) != 0 {
		t.Errorf("empty file: obj %v, err %v, want an empty object", obj, err)
	}
}
