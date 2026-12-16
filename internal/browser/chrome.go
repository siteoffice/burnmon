package browser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// IsEdge reports whether a path is Microsoft Edge. znd never starts it.
func IsEdge(path string) bool {
	l := strings.ToLower(path)
	return strings.Contains(l, "msedge") || strings.Contains(l, "microsoft edge") || strings.Contains(l, `\edge\`) || strings.Contains(l, "/edge/")
}

// FindChrome returns the first candidate that exists and is not Edge, or "".
func FindChrome(candidates []string, exists func(string) bool) string {
	for _, c := range candidates {
		if c != "" && !IsEdge(c) && exists(c) {
			return c
		}
	}
	return ""
}

// DefaultChromeCandidates are the places Chrome lives, by system.
func DefaultChromeCandidates(goos string, getenv func(string) string) []string {
	switch goos {
	case "windows":
		var out []string
		for _, v := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
			if d := getenv(v); d != "" {
				out = append(out, filepath.Join(d, "Google", "Chrome", "Application", "chrome.exe"))
			}
		}
		return out
	case "darwin":
		return []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
	}
	return []string{"/usr/bin/google-chrome", "/usr/bin/google-chrome-stable"}
}

// ChromeArgs is the argument list of the browser: headless, a port Chrome picks on 127.0.0.1, an own profile, and
// flags for no first run, no sync and no background network.
func ChromeArgs(profile string) []string {
	return []string{
		"--headless=new",
		"--remote-debugging-port=0",
		"--remote-debugging-address=127.0.0.1",
		"--user-data-dir=" + profile,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-sync",
		"--disable-background-networking",
		"--disable-component-update",
		"--disable-default-apps",
		"--password-store=basic",
		"--use-mock-keychain",
		"--window-size=1280,800",
		"about:blank",
	}
}

// ProfileHasAccount is the account rule of row L5: a non-empty account_info in Default\Preferences, or a
// non-empty gaia_id or user_name anywhere in Local State.
func ProfileHasAccount(profile string) bool {
	for _, f := range []string{filepath.Join(profile, "Default", "Preferences"), filepath.Join(profile, "Local State")} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var v any
		if json.Unmarshal(b, &v) == nil && hasAccountKey(v) {
			return true
		}
	}
	return false
}

func hasAccountKey(v any) bool {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			switch k {
			case "account_info":
				if a, ok := x.([]any); ok && len(a) > 0 {
					return true
				}
			case "gaia_id", "user_name":
				if s, ok := x.(string); ok && s != "" {
					return true
				}
			}
			if hasAccountKey(x) {
				return true
			}
		}
	case []any:
		for _, x := range t {
			if hasAccountKey(x) {
				return true
			}
		}
	}
	return false
}
