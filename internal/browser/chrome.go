package browser

import (
	"encoding/json"
	"errors"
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

// backgroundHosts serve only the browser itself: updates, field trials, model downloads, push messages. With these
// names not found, Chrome cannot call them, while every page still opens. Two hosts are left out on purpose.
// accounts.google.com: a page may need it for a sign-in (--gaia-url moves the browser's own account check away from it).
// safebrowsing.googleapis.com: it warns about dangerous sites. The list comes from the names of the services, not from
// a measure; the effect on a real Chrome is measured by TestRealChromeBlankPageStaysQuiet.
var backgroundHosts = []string{"clients2.google.com", "clients4.google.com", "clientservices.googleapis.com", "update.googleapis.com",
	"optimizationguide-pa.googleapis.com", "content-autofill.googleapis.com", "android.clients.google.com", "mtalk.google.com",
	"edgedl.me.gvt1.com", "redirector.gvt1.com"}

func hostRules() string {
	var r []string
	for _, h := range backgroundHosts {
		r = append(r, "MAP "+h+" ~NOTFOUND")
	}
	return strings.Join(r, ", ")
}

// Measured with a real Chrome on a blank page before the host rules (real_test.go): the flags remove the UDP sockets
// on 0.0.0.0, two of them on port 5353, that the first list had. Two or three connections to addresses of Google on
// port 443 remained. A rule that blocks all names would stop them but also stop browsing, and any site may be opened
// (spec scope 8).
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
		"--disable-client-side-phishing-detection",
		"--disable-domain-reliability",
		"--no-pings",
		"--metrics-recording-only",
		"--disable-breakpad",
		"--disable-quic",
		"--disable-field-trial-config",
		"--safebrowsing-disable-auto-update",
		"--disable-search-engine-choice-screen",
		"--no-service-autorun",
		"--disable-component-extensions-with-background-pages",
		"--disable-features=MediaRouter,DialMediaRouteProvider,GlobalMediaControls,OptimizationHints,OptimizationGuideModelDownloading,OptimizationHintsFetching,Translate,AutofillServerCommunication,CertificateTransparencyComponentUpdater,PrivacySandboxSettings4",
		"--disable-component-update",
		"--disable-default-apps",
		"--password-store=basic",
		"--use-mock-keychain",
		"--gaia-url=http://127.0.0.1:9",
		"--host-resolver-rules=" + hostRules(),
		"--window-size=1280,800",
		"about:blank",
	}
}

// ProfileHasAccount is the account rule of row L5: a non-empty account_info in the Preferences of any profile
// folder (Default, Profile 1 and so on), or a non-empty gaia_id or user_name anywhere in Local State. A file that
// exists but cannot be read or parsed counts as an account: znd cannot tell, so it refuses.
func ProfileHasAccount(profile string) bool {
	files := []string{filepath.Join(profile, "Local State")}
	if ents, err := os.ReadDir(profile); err == nil {
		for _, e := range ents {
			if e.IsDir() && (e.Name() == "Default" || strings.HasPrefix(e.Name(), "Profile ")) {
				files = append(files, filepath.Join(profile, e.Name(), "Preferences"))
			}
		}
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return true
		}
		var v any
		if json.Unmarshal(b, &v) != nil || hasAccountKey(v) {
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
