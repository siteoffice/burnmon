package centre

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestChecksOfRollupUsesTheWordsOfChecksOf(t *testing.T) {
	cases := map[string]string{
		`[]`: "",
		`[{"status":"COMPLETED","conclusion":"SUCCESS"}]`:                                               "pass",
		`[{"status":"COMPLETED","conclusion":"SUCCESS"},{"status":"COMPLETED","conclusion":"FAILURE"}]`: "fail",
		`[{"status":"IN_PROGRESS"}]`:                                                                    "pending",
	}
	for in, want := range cases {
		got, err := ChecksOfRollup([]byte(in))
		if err != nil || got != want {
			t.Errorf("%s = %q, %v; want %q", in, got, err, want)
		}
	}
	if got, err := ChecksOfRollup(nil); err != nil || got != "" {
		t.Errorf("nil = %q, %v", got, err)
	}
	if _, err := ChecksOfRollup([]byte(`{`)); err == nil {
		t.Error("broken json gave no error")
	}
}

func TestGhReadRunnerFixedLinesWhenGhIsMissing(t *testing.T) {
	run := GhReadRunner(func(string) (string, error) { return "", errors.New("no") }, time.Second)
	_, err := run(t.TempDir(), "pr", "view", "1")
	if !errors.Is(err, ErrGhMissing) || !strings.Contains(err.Error(), GhMissingLine) {
		t.Fatalf("err = %v", err)
	}
}
