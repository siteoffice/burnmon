package pricing

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"burnmon/internal/fsutil"
)

const bom = "\xef\xbb\xbf"

func configFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "burnmon.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadsAByteOrderMark(t *testing.T) {
	p := configFile(t, bom+`{"prices":{"opus":{"input":123}},"owners":[{"prefix":"x","client":"c1"}],"cloud_pull":true}`)
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Prices["opus"] == Defaults().Prices["opus"] || len(cfg.Owners) != 1 || cfg.Owners[0].Client != "c1" || !cfg.CloudPull {
		t.Errorf("opus %+v, owners %+v, cloud_pull %v", cfg.Prices["opus"], cfg.Owners, cfg.CloudPull)
	}
	if !ReadCloudPull(p) {
		t.Error("ReadCloudPull = false, want true")
	}
}

func TestLoadErrorsNameThePlace(t *testing.T) {
	for _, c := range []struct{ name, body, errHas string }{
		{"missing comma", "{\n  \"claude_path\": \"a\"\n  \"cloud_pull\": true\n}", "line 3"},
		{"wrong wsl_scan", `{"claude_path":"a","wsl_scan":"maybe"}`, "wsl_scan"},
		{"wrong type", `{"claude_path":"a","cloud_pull":"yes"}`, "cloud_pull"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := configFile(t, c.body)
			cfg, err := Load(p)
			var se *fsutil.SettingsError
			if !errors.As(err, &se) {
				t.Fatalf("err = %v (%T), want a SettingsError", err, err)
			}
			if !strings.Contains(err.Error(), p) || !strings.Contains(err.Error(), c.errHas) {
				t.Errorf("err = %q, want the path and %q", err, c.errHas)
			}
			if !reflect.DeepEqual(cfg, Defaults()) {
				t.Errorf("a refused file gave more than the defaults: %+v", cfg)
			}
		})
	}
}

func TestLoadErrorsMissingAndEmpty(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "burnmon.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing file: err = %v, want not exist", err)
	}
	cfg, err := Load(configFile(t, ""))
	if err != nil || !reflect.DeepEqual(cfg, Defaults()) {
		t.Errorf("empty file: err = %v, want the defaults", err)
	}
}
