package report_test

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
	"time"

	"burnmon/internal/testexec"
)

// pageAfterScripts loads page in headless Chrome, with a profile of its own,
// and returns the document after its scripts ran, without script and style
// blocks. It skips when Chrome is not installed.
func pageAfterScripts(t *testing.T, page string) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("the Chrome page test runs on Windows")
	}
	if os.Getenv("BURNMON_NO_BROWSER") != "" {
		t.Skip("BURNMON_NO_BROWSER is set: a test with a real browser needs a desktop computer")
	}
	chrome := ""
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		p := filepath.Join(os.Getenv(env), "Google", "Chrome", "Application", "chrome.exe")
		if _, err := os.Stat(p); err == nil {
			chrome = p
			break
		}
	}
	if chrome == "" {
		t.Skip("Chrome is not installed")
	}
	// Not t.TempDir: Chrome may hold a profile file for a moment after it
	// exits, and that must not fail the test.
	dir, err := os.MkdirTemp("", "burnmon-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	f := filepath.Join(dir, "page.html")
	if err := os.WriteFile(f, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(f)}
	out, err := testexec.CommandContext(ctx, chrome, "--headless=new", "--disable-gpu", "--no-first-run",
		"--disable-background-networking", "--user-data-dir="+filepath.Join(dir, "profile"),
		"--dump-dom", u.String()).Output()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	return regexp.MustCompile(`(?s)<(script|style)\b.*?</(script|style)>`).ReplaceAllString(string(out), "")
}
