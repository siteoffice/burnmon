package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// Run B47: znd review list --json reads the open pull requests of one repo with gh pr list, oldest first by
// creation time, with the file count. It is a read command like review show.
const ghListRecorded = `[
 {"number": 41, "title": "newer one", "createdAt": "2026-12-08T10:00:00Z", "changedFiles": 3},
 {"number": 17, "title": "older one", "createdAt": "2026-11-20T08:30:00Z", "changedFiles": 12},
 {"number": 29, "title": "middle one", "createdAt": "2026-12-01T09:00:00Z", "changedFiles": 0}
]`

func listGh(out string, err error, seen *[]string) func(dir string, args ...string) ([]byte, error) {
	return func(dir string, args ...string) ([]byte, error) {
		if seen != nil {
			*seen = append(*seen, strings.Join(args, " "))
		}
		if err != nil {
			return nil, err
		}
		if len(args) >= 2 && args[0] == "pr" && args[1] == "list" {
			return []byte(out), nil
		}
		return nil, errors.New("unexpected gh call: " + strings.Join(args, " "))
	}
}

func TestReviewListSortsOldestFirst(t *testing.T) {
	var seen []string
	code, out, errb := reviewCmd(t, reviewEnv{Gh: listGh(ghListRecorded, nil, &seen), Now: fixedNow}, "list", "--json", "--cwd", t.TempDir())
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errb)
	}
	var doc struct {
		PRs []struct {
			Number    int    `json:"number"`
			Title     string `json:"title"`
			CreatedAt string `json:"created_at"`
			Files     int    `json:"files"`
		} `json:"prs"`
		Source struct {
			Via    string `json:"via"`
			ReadAt string `json:"read_at"`
		} `json:"source"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, p := range doc.PRs {
		got = append(got, p.Number)
	}
	if len(got) != 3 || got[0] != 17 || got[1] != 29 || got[2] != 41 {
		t.Errorf("order = %v, want 17 29 41 (oldest created first)", got)
	}
	if doc.PRs[0].Files != 12 || doc.PRs[0].CreatedAt != "2026-11-20T08:30:00Z" {
		t.Errorf("first pull request = %+v", doc.PRs[0])
	}
	if doc.Source.Via != "gh" || doc.Source.ReadAt == "" {
		t.Errorf("source = %+v", doc.Source)
	}
	if len(seen) != 1 || !strings.Contains(seen[0], "--state open") || !strings.Contains(seen[0], "changedFiles") {
		t.Errorf("gh call = %v, want an open-only list with changedFiles", seen)
	}
}

func TestReviewListEmptyAndErrors(t *testing.T) {
	code, out, _ := reviewCmd(t, reviewEnv{Gh: listGh("[]", nil, nil), Now: fixedNow}, "list", "--json", "--cwd", t.TempDir())
	if code != exitOK || !strings.Contains(out, `"prs":[]`) {
		t.Errorf("empty list: exit %d, out %q (want an empty array, not null)", code, out)
	}
	code, _, errb := reviewCmd(t, reviewEnv{Gh: listGh("", errors.New("gh is not signed in"), nil), Now: fixedNow}, "list", "--json", "--cwd", t.TempDir())
	if code != exitFailed || !strings.Contains(errb, "gh is not signed in") {
		t.Errorf("gh failure: exit %d, stderr %q", code, errb)
	}
	code, _, _ = reviewCmd(t, reviewEnv{Gh: listGh("[]", nil, nil), Now: fixedNow}, "list", "--json")
	if code != exitUsage {
		t.Errorf("list without --cwd: exit %d, want %d", code, exitUsage)
	}
	code, _, _ = reviewCmd(t, reviewEnv{Gh: listGh("[]", nil, nil), Now: fixedNow}, "list", "--json", "--cwd", t.TempDir(), "--pr", "7")
	if code != exitUsage {
		t.Errorf("list with --pr: exit %d, want %d", code, exitUsage)
	}
	code, _, _ = reviewCmd(t, reviewEnv{Gh: listGh("[]", nil, nil), Now: fixedNow}, "list", "--dry-run", "--cwd", t.TempDir())
	if code != exitUsage {
		t.Errorf("list --dry-run: exit %d, want %d", code, exitUsage)
	}
}
