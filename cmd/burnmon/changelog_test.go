package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The live cost moved to the list price. That raises the amount of a session with
// much cache and lowers it for one with little, so the CHANGELOG says both.
func TestChangelogSaysTheLiveCostCanAlsoBeLower(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	flat := strings.Join(strings.Fields(string(b)), " ")
	i := strings.Index(flat, "The live cost is the API list price")
	if i < 0 {
		t.Fatal("the CHANGELOG entry about the live cost is gone")
	}
	entry := flat[i:min(i+300, len(flat))]
	if !strings.Contains(entry, "higher") || !strings.Contains(entry, "lower") {
		t.Errorf("the entry names one direction only: %s", entry)
	}
}
