package fatalbox

import (
	"errors"
	"strings"
	"testing"
)

// T-X1 (rule 20, inventory row X1): a store that does not open must reach the
// person in plain words with the path and what to do, not only the log.
func TestStoreOpenMessageNamesPathAndAction(t *testing.T) {
	msg := StoreOpenMessage("BurnMon", `C:\Users\x\AppData\Local\burnmon\burnmon.db`, errors.New("database is locked"))
	for _, want := range []string{"BurnMon could not open its local store", `C:\Users\x\AppData\Local\burnmon\burnmon.db`,
		"database is locked", "Close any other BurnMon window", "then start BurnMon again"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
	if !strings.Contains(StoreOpenMessage("BurnMon Dev", "p", errors.New("e")), "BurnMon Dev could not open its local store") {
		t.Error("the app name is not used")
	}
}

// T-X1, unresolved path (run B20, finding F8): when the store path cannot be
// worked out, the person still gets words and an action.
func TestStorePathMessageNamesCauseAndAction(t *testing.T) {
	msg := StorePathMessage("BurnMon", errors.New("no home folder"))
	for _, want := range []string{"BurnMon could not find where to keep its local store", "no home folder", "then start BurnMon again"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
}

// TestConfigMessage: a settings file that cannot be read reaches the person with
// the file, the place of the mistake, what happened and what to do.
func TestConfigMessage(t *testing.T) {
	err := errors.New(`C:\x\burnmon.json is not valid JSON (line 3, column 3): bad`)
	msg := ConfigMessage("BurnMon", err)
	for _, want := range []string{err.Error(), "Nothing was changed", "then start BurnMon again"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
}
