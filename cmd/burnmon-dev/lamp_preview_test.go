//go:build windows || (darwin && cgo)

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// D-G13: a change on the Lamp tab shows on the lamp at once as a preview and is
// written on Save. The preview lives in its own file, never in burnmon-dev.json.
func TestPreviewLampKeys(t *testing.T) {
	dir := t.TempDir()
	r := newLampRig(t)

	for _, bad := range []map[string]any{
		{"lamp_size": 95.0},
		{"lamp_motion": "wild"},
		{"lamp_enabled": true}, // starting or stopping the lamp waits for Save
		{"toast_enabled": true},
		{"lamp_monitor": ""},
	} {
		if err := previewLampKeys(dir, bad); err == nil {
			t.Errorf("preview %v was accepted", bad)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, lampPreviewFile)); err == nil {
		t.Fatal("a refused preview wrote a file")
	}

	if err := previewLampKeys(dir, map[string]any{"lamp_size": 170.0, "lamp_motion": "calm"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "burnmon-dev.json")); err == nil {
		t.Fatal("a preview wrote burnmon-dev.json")
	}
	s := readLampSettings(dir)
	if s.SizePct != 170 || s.Motion != "calm" {
		t.Errorf("the lamp does not read the preview: size %d motion %q", s.SizePct, s.Motion)
	}
	if len(r.procs) != 0 {
		t.Error("a preview started a lamp")
	}
	if g := lampGear(dir); g.Size != 170 {
		t.Errorf("the gear payload reads %d, want the saved value, not the preview", g.Size)
	}
}

// An empty map puts the lamp back to the saved values (Discard, or a close).
func TestPreviewLampClear(t *testing.T) {
	dir := t.TempDir()
	r := newLampRig(t)
	if err := setLampKey(dir, "lamp_size", 120.0, r.child); err != nil {
		t.Fatal(err)
	}
	if err := previewLampKeys(dir, map[string]any{"lamp_size": 180.0}); err != nil {
		t.Fatal(err)
	}
	if got := readLampSettings(dir).SizePct; got != 180 {
		t.Fatalf("preview not read: %d", got)
	}
	if err := previewLampKeys(dir, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if got := readLampSettings(dir).SizePct; got != 120 {
		t.Errorf("after a clear the lamp reads %d, want the saved 120", got)
	}
}

// Save writes the keys for real and drops the preview.
func TestSaveLampKeysClearsPreview(t *testing.T) {
	dir := t.TempDir()
	r := newLampRig(t)
	if err := previewLampKeys(dir, map[string]any{"lamp_size": 150.0}); err != nil {
		t.Fatal(err)
	}
	if err := setLampKey(dir, "lamp_size", 150.0, r.child); err != nil {
		t.Fatal(err)
	}
	if err := previewLampKeys(dir, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if got := readLampSettings(dir).SizePct; got != 150 {
		t.Errorf("saved size %d, want 150", got)
	}
}
