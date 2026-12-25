package controlsenv

import (
	"os"
	"path/filepath"
	"testing"

	"burnmon/internal/controls"
)

func TestLoadsAByteOrderMark(t *testing.T) {
	dir := t.TempDir()
	body := "\xef\xbb\xbf" + `{"gate_without_snapshot":"` + controls.GateForemanRead + `"}`
	if err := os.WriteFile(filepath.Join(dir, "znd.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	z, err := LoadZndConfig("", dir)
	if err != nil || z.GateWithoutSnapshot != controls.GateForemanRead {
		t.Errorf("gate = %q, err %v, want %q", z.GateWithoutSnapshot, err, controls.GateForemanRead)
	}
}
