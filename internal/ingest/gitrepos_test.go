package ingest

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGitReposSourceFollowsControlCentreRoot(t *testing.T) {
	data := t.TempDir()
	root := t.TempDir()
	gd := filepath.Join(root, "r", ".git")
	if err := os.MkdirAll(gd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gd, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	noTools := func(string) (string, error) { return "", errors.New("not on PATH") }
	src := gitReposSource("", data, noTools)
	if got := src(); got != nil {
		t.Fatalf("no root set: %+v, want nil", got)
	}
	cfg, _ := json.Marshal(map[string]string{"root": root})
	if err := os.WriteFile(filepath.Join(data, "controlcentre.json"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	got := 0
	for i := 0; i < 100 && got == 0; i++ {
		got = len(src())
		time.Sleep(20 * time.Millisecond)
	}
	if got != 1 {
		t.Fatalf("repos = %d, want 1 once the background scan finished", got)
	}
}
