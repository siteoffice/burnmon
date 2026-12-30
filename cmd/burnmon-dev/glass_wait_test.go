//go:build windows || darwin

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/waitlist"
)

// The red number of Glass is the shared count: the gates, specs and questions
// of the waiting list and of the snapshot. Hand steps and briefs are small things.
func TestGlassRedNumberFromTheWaitList(t *testing.T) {
	t.Parallel()
	tree := t.TempDir()
	var rows []map[string]string
	for kind, n := range map[string]int{"ask": 5, "spec": 4, "brief": 11, "hand": 33} {
		for i := 0; i < n; i++ {
			rows = append(rows, map[string]string{"kind": kind, "group": "waiting", "project": "demo", "title": fmt.Sprintf("Made-up %d", i)})
		}
	}
	b, err := json.Marshal(map[string]any{"checked_at": time.Now().Format(time.RFC3339), "rows": rows})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tree, waitlist.FileName), b, 0o600); err != nil {
		t.Fatal(err)
	}
	// The made-up snapshot holds one question of its own.
	r := glassText(t, glassOpts{sessions: 2, look: "glass", theme: "dark", scene: "lanes", tree: tree})
	if r["#glNeed"] != "10" || !strings.Contains(r["#glNeedSub"], "44 small things") {
		t.Errorf("red number %q, %q, want 10 and 44 small things", r["#glNeed"], r["#glNeedSub"])
	}

	gone := t.TempDir()
	r = glassText(t, glassOpts{sessions: 1, look: "glass", theme: "dark", scene: "lanes", tree: gone})
	if r["#glNeed"] != "not measured" || !strings.Contains(r["#glNeedSub"], filepath.Join(gone, waitlist.FileName)) {
		t.Errorf("without a list: %q, %q, want not measured and the file", r["#glNeed"], r["#glNeedSub"])
	}
}

// Without a tree the number counts the snapshot only, and the line says that no
// waiting list is read.
func TestGlassSaysNoWaitList(t *testing.T) {
	t.Parallel()
	r := glassText(t, glassOpts{sessions: 1, look: "glass", theme: "dark", scene: "lanes"})
	if r["#glNeed"] != "0" || !strings.Contains(r["#glNeedSub"], "no list read") {
		t.Errorf("without a tree: %q, %q", r["#glNeed"], r["#glNeedSub"])
	}
}
