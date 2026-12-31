package look

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io/fs"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"burnmon/internal/testexec"
)

var fontNames = []string{
	"ibm-plex-sans-latin-400-normal.woff2",
	"ibm-plex-sans-latin-500-normal.woff2",
	"ibm-plex-sans-latin-600-normal.woff2",
	"jetbrains-mono-latin-400-normal.woff2",
	"jetbrains-mono-latin-500-normal.woff2",
	"jetbrains-mono-latin-600-normal.woff2",
}

func TestLookFilesPresent(t *testing.T) {
	for name, s := range map[string]string{"look.css": CSS, "frame.css": FrameCSS, "frame.js": FrameJS, "base.js": BaseJS, "three.min.js": ThreeJS} {
		if strings.TrimSpace(s) == "" {
			t.Errorf("%s is empty", name)
		}
	}
	css := FontCSS()
	if n := strings.Count(css, "@font-face"); n != len(fontNames) {
		t.Errorf("FontCSS has %d faces, want %d", n, len(fontNames))
	}
	for _, name := range fontNames {
		b, err := fs.ReadFile(Fonts, "fonts/"+name)
		if err != nil || !bytes.HasPrefix(b, []byte("wOF2")) {
			t.Errorf("font %s: not an embedded woff2 file (%v)", name, err)
			continue
		}
		if !strings.Contains(css, "url(data:font/woff2;base64,"+base64.StdEncoding.EncodeToString(b)+")") {
			t.Errorf("FontCSS does not carry the bytes of %s", name)
		}
	}
	for name, want := range map[string]string{
		"ibm-plex-sans.txt":  "SIL OPEN FONT LICENSE",
		"jetbrains-mono.txt": "SIL OPEN FONT LICENSE",
		"three.txt":          "The MIT License",
	} {
		b, err := fs.ReadFile(Licenses, "licenses/"+name)
		if err != nil || !strings.Contains(string(b), want) {
			t.Errorf("licence %s: missing or without %q (%v)", name, want, err)
		}
	}
}

// The line of the Control Centre belongs to another repo. Its name is built
// from two parts, or this test would find itself.
func TestNoControlCentreLine(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	grep := func(word string) (string, error) {
		// Tracked files, and new ones that are not ignored.
		out, err := testexec.CommandContext(ctx, "git", "-C", filepath.Join("..", ".."), "grep", "--untracked", "-l", "-F", "-e", word).Output()
		return strings.TrimSpace(string(out)), err
	}
	// A word that is there, so a search that finds nothing at all cannot pass.
	if out, err := grep("func TestNoControlCentreLine"); err != nil || out == "" {
		t.Fatalf("git grep does not find this test: %v", err)
	}
	word := "Z" + "Line"
	out, err := grep(word)
	if out != "" {
		t.Errorf("these files hold %s:\n%s", word, out)
	}
	// git grep ends with code 1 when it finds nothing.
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		t.Fatalf("git grep: %v", err)
	}
}

var spacing = regexp.MustCompile(`(?:^|[;{\s])((?:row-|column-)?gap|(?:padding|margin)(?:-[a-z]+)*)\s*:\s*([^;}]+)`)

func TestSpacingScale(t *testing.T) {
	ok := map[string]bool{"0": true, "4px": true, "8px": true, "16px": true, "24px": true, "32px": true, "auto": true}
	found := spacing.FindAllStringSubmatch(CSS+FrameCSS, -1)
	if len(found) < 20 {
		t.Fatalf("found only %d spacing rules: the pattern is wrong", len(found))
	}
	for _, m := range found {
		for _, v := range strings.Fields(m[2]) {
			if !ok[v] {
				t.Errorf("%s: %s uses %s, not on the scale", m[1], strings.TrimSpace(m[2]), v)
			}
		}
	}
}

var remote = regexp.MustCompile(`(?i)(url\(\s*['"]?|\bsrc\s*[=:]\s*['"]|\bimport\s*\(?\s*['"]|\bfrom\s+['"])\s*(https?:)?//`)

func TestNothingFromTheInternet(t *testing.T) {
	for name, s := range map[string]string{"look.css": CSS, "frame.css": FrameCSS, "frame.js": FrameJS, "font CSS": FontCSS(), "base.js": BaseJS, "three.min.js": ThreeJS} {
		if m := remote.FindString(s); m != "" {
			t.Errorf("%s loads from the internet: %q", name, m)
		}
	}
}
