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
