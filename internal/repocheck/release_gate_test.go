package repocheck

import (
	"regexp"
	"strings"
	"testing"
)

// The release gate: release.yml runs the Windows and macOS tests before it makes a release. These tests read the
// workflow files as text; the workflows themselves run only on GitHub.

var releaseNeeds = []string{"build", "package", "windows", "macos"}

// releaseRuns evaluates the if: of the release job for one set of job results. It knows only the two terms the
// condition may hold, joined by &&, so any other term fails the test.
func releaseRuns(t *testing.T, cond string, result map[string]string) bool {
	t.Helper()
	term := regexp.MustCompile(`^needs\.(\w+)\.result == 'success'$`)
	runs := true
	for _, part := range strings.Split(cond, "&&") {
		part = strings.TrimSpace(part)
		if part == "!cancelled()" {
			continue // a cancelled run also shows as a cancelled job result below
		}
		m := term.FindStringSubmatch(part)
		if m == nil {
			t.Fatalf("release.yml: unknown term %q in the release condition", part)
		}
		if result[m[1]] != "success" {
			runs = false
		}
	}
	return runs
}

func TestWorkflowsGateTheRelease(t *testing.T) {
	release := readLF(t, "../../.github/workflows/release.yml")
	for _, want := range []string{
		"uses: ./.github/workflows/package.yml",
		"uses: ./.github/workflows/windows.yml",
		"uses: ./.github/workflows/macos.yml",
		"needs: [" + strings.Join(releaseNeeds, ", ") + "]",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("release.yml lacks %q", want)
		}
	}
	m := regexp.MustCompile(`(?m)^    if: \$\{\{ (.*) \}\}$`).FindStringSubmatch(release)
	if m == nil {
		t.Fatal("release.yml: the release job has no if:")
	}
	all := map[string]string{}
	for _, job := range releaseNeeds {
		all[job] = "success"
	}
	if !releaseRuns(t, m[1], all) {
		t.Error("the release does not run when every job succeeds")
	}
	for _, job := range releaseNeeds {
		for _, bad := range []string{"failure", "cancelled", "skipped"} {
			all[job] = bad
			if releaseRuns(t, m[1], all) {
				t.Errorf("the release runs when %s ends with %s", job, bad)
			}
			all[job] = "success"
		}
	}
	// The release is made only with the four zips, checked by name before the upload.
	upload := strings.Index(release, "softprops/action-gh-release")
	for _, zip := range []string{
		"burnmon-$TAG-windows-amd64.zip", "herdr-cockpit-$TAG-windows-amd64.zip",
		"burnmon-$TAG-macos-arm64.zip", "burnmon-$TAG-macos-amd64.zip",
	} {
		if i := strings.Index(release, zip); i < 0 || i > upload {
			t.Errorf("release.yml does not check %s before the upload", zip)
		}
	}

	windows := readLF(t, "../../.github/workflows/windows.yml")
	for _, want := range []string{
		"pull_request:", "workflow_call:", "- main", "runs-on: windows-latest", "timeout-minutes: 30",
		"go vet ./...", "go test ./... -count=1 -p 4", `BURNMON_NO_BROWSER: "1"`, "--- SKIP:",
		"claude plugin test .", "working-directory: plugins/burnmon-cloud", "contents: read",
	} {
		if !strings.Contains(windows, want) {
			t.Errorf("windows.yml lacks %q", want)
		}
	}
	macos := readLF(t, "../../.github/workflows/macos.yml")
	if !strings.Contains(macos, "workflow_call:") {
		t.Error("macos.yml lacks workflow_call:, so release.yml cannot call it")
	}
	// Set on the job, so that go test and maccheck.sh, which runs the tests again, both see it.
	if !strings.Contains(macos, "\n    env:\n      CGO_ENABLED: \"1\"\n      BURNMON_NO_BROWSER: \"1\"\n") {
		t.Error("macos.yml does not set BURNMON_NO_BROWSER on the job, so a real browser test can stop a release")
	}
}

// Each test that starts a real browser skips when BURNMON_NO_BROWSER is set, as on the Windows and macOS runners.
func TestRealBrowserTestsCanBeSkipped(t *testing.T) {
	for file, want := range map[string]int{
		"../browser/real_test.go":                      2,
		"../report/chrome_test.go":                     1,
		"../../cmd/burnmon/page_work_test.go":          1,
		"../../cmd/burnmon-dev/pane_rows_page_test.go": 1,
	} {
		if n := strings.Count(readLF(t, file), `os.Getenv("BURNMON_NO_BROWSER")`); n != want {
			t.Errorf("%s reads BURNMON_NO_BROWSER %d times, want %d", file, n, want)
		}
	}
}
