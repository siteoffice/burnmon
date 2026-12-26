package rules

import (
	"path/filepath"
	"testing"
)

const bom = "\xef\xbb\xbf"

func TestLoadsAByteOrderMarkDisabledRecord(t *testing.T) {
	h := newHome(t)
	h.write(filepath.Join(h.data, DisabledFile), bom+`{"schema":1,"rules":{"r1":{"after_sha256":"x"}}}`)
	doc, err := ReadDisabled(h.data)
	if err != nil || doc.Rules["r1"].AfterSHA256 != "x" {
		t.Errorf("record = %+v, err %v", doc.Rules, err)
	}
}

func TestLoadsAByteOrderMarkRulesAndSettings(t *testing.T) {
	h := newHome(t)
	h.userSettings(bom + `{"enabledPlugins":{"p@m":true}}`)
	c := newCache(h.claude)
	c.load()
	if !c.enabled["p@m"] {
		t.Errorf("enabled plugins = %v, want p@m", c.enabled)
	}
	p := filepath.Join(h.data, RulesFile)
	h.write(p, bom+`{"rules":[{"id":"r1","sentence":"s"}]}`)
	got, err := readUser(p)
	if err != nil || len(got) != 1 || got[0].ID != "r1" {
		t.Errorf("rules = %+v, err %v", got, err)
	}
}
