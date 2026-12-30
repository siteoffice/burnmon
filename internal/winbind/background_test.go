package winbind

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Background returns at once and hands the answer to the page by key.
func TestBackgroundAnswersLater(t *testing.T) {
	js := make(chan string, 2)
	dispatch := func(f func()) { f() }
	eval := func(s string) { js <- s }

	start := time.Now()
	Background(dispatch, eval, "__r", "7", func() (any, error) {
		time.Sleep(time.Second)
		return map[string]int{"a": 1}, nil
	})
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Fatalf("Background blocked for %v", d)
	}
	if got := <-js; !strings.Contains(got, `window.__r("7", {"value":{"a":1}})`) {
		t.Errorf("js = %s", got)
	}

	Background(dispatch, eval, "__r", "8", func() (any, error) { return 5, errors.New("no") })
	if got := <-js; !strings.Contains(got, `window.__r("8", {"value":5,"error":"no"})`) {
		t.Errorf("js = %s", got)
	}
}
