package catalog

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// root is the repo root, two folders above this package.
var root = filepath.Join("..", "..")

// row builds one catalog row as JSON. Every field is set; a test blanks one.
func row(id, extra string) string {
	return `{"id":"` + id + `","kind":"program","title":"Title ` + id + `",` +
		`"does":"Reads the files of ` + id + `.","needs":[],"recommends":[],` +
		`"source":{"repo":"burnmon","folder":"cmd/` + id + `"},` +
		`"platforms":["windows","macos"]` + extra + `}`
}

func cat(rows ...string) []byte { return []byte("[" + strings.Join(rows, ",") + "]") }

// hasFailure reports whether a failure names the part and holds the text.
func hasFailure(fs []Failure, part, text string) bool {
	for _, f := range fs {
		if f.Part == part && strings.Contains(f.Msg, text) {
			return true
		}
	}
	return false
}

func TestCatalogValid(t *testing.T) {
	fs, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("real catalog.json gives failures: %v", fs)
	}
}

func TestMissingField(t *testing.T) {
	r := strings.Replace(row("alpha", ""), `"does":"Reads the files of alpha.",`, "", 1)
	fs := CheckJSON(cat(r), root)
	if len(fs) != 1 || !hasFailure(fs, "alpha", "does") {
		t.Fatalf("want one failure naming alpha and does, got %v", fs)
	}
}

func TestDoesTooLong(t *testing.T) {
	long := func(n int) []byte {
		does := "Reads " + strings.Repeat("x", n-6)
		r := strings.Replace(row("alpha", ""), `Reads the files of alpha.`, does, 1)
		return cat(r)
	}
	if fs := CheckJSON(long(100), root); len(fs) != 0 {
		t.Fatalf("100 characters must pass, got %v", fs)
	}
	if fs := CheckJSON(long(101), root); !hasFailure(fs, "alpha", "does") {
		t.Fatalf("101 characters must fail on does, got %v", fs)
	}
}

func TestUnknownNeed(t *testing.T) {
	r := strings.Replace(row("alpha", ""), `"needs":[]`, `"needs":["ghost"]`, 1)
	fs := CheckJSON(cat(r), root)
	if !hasFailure(fs, "alpha", "ghost") {
		t.Fatalf("want a failure naming alpha and ghost, got %v", fs)
	}
}

func TestNeedCycle(t *testing.T) {
	a := strings.Replace(row("alpha", ""), `"needs":[]`, `"needs":["beta"]`, 1)
	b := strings.Replace(row("beta", ""), `"needs":[]`, `"needs":["alpha"]`, 1)
	fs := CheckJSON(cat(a, b), root)
	for _, f := range fs {
		if strings.Contains(f.Msg, "cycle") && strings.Contains(f.Msg, "alpha") && strings.Contains(f.Msg, "beta") {
			return
		}
	}
	t.Fatalf("want one cycle failure naming alpha and beta, got %v", fs)
}

func TestRecommendsReason(t *testing.T) {
	ok := row("beta", "")
	empty := strings.Replace(row("alpha", ""), `"recommends":[]`, `"recommends":[{"id":"beta","reason":""}]`, 1)
	missing := strings.Replace(row("alpha", ""), `"recommends":[]`, `"recommends":[{"id":"beta"}]`, 1)
	for name, r := range map[string]string{"empty": empty, "missing": missing} {
		fs := CheckJSON(cat(r, ok), root)
		if !hasFailure(fs, "alpha", "reason") {
			t.Fatalf("%s reason: want a failure naming alpha and reason, got %v", name, fs)
		}
	}
	good := strings.Replace(row("alpha", ""), `"recommends":[]`, `"recommends":[{"id":"beta","reason":"Shows the burn beside it."}]`, 1)
	if fs := CheckJSON(cat(good, ok), root); len(fs) != 0 {
		t.Fatalf("a recommends entry with a reason must pass, got %v", fs)
	}
	tooLong := strings.Replace(good, "Shows the burn beside it.", strings.Repeat("y", 81), 1)
	if fs := CheckJSON(cat(tooLong, ok), root); !hasFailure(fs, "alpha", "reason") {
		t.Fatalf("a reason of 81 characters must fail, got %v", fs)
	}
}

func TestAsciiOnly(t *testing.T) {
	// Both characters are built from code points so this file stays ASCII.
	for name, ch := range map[string]string{"e-acute": string(rune(0xe9)), "em dash": string(rune(0x2014))} {
		r := strings.Replace(row("alpha", ""), `Title alpha`, "Title "+ch, 1)
		fs := CheckJSON(cat(r), root)
		if !hasFailure(fs, "alpha", "ASCII") {
			t.Fatalf("%s: want an ASCII failure naming alpha, got %v", name, fs)
		}
	}
}

func TestEmptyRequiredFields(t *testing.T) {
	cases := map[string]string{
		"id":       `"id":"alpha"`,
		"kind":     `"kind":"program"`,
		"title":    `"title":"Title alpha"`,
		"does":     `"does":"Reads the files of alpha."`,
		"repo":     `"repo":"burnmon"`,
		"folder":   `"folder":"cmd/alpha"`,
		"platform": `"platforms":["windows","macos"]`,
	}
	empty := map[string]string{
		"id":       `"id":""`,
		"kind":     `"kind":""`,
		"title":    `"title":""`,
		"does":     `"does":""`,
		"repo":     `"repo":""`,
		"folder":   `"folder":""`,
		"platform": `"platforms":[]`,
	}
	for name, was := range cases {
		r := strings.Replace(row("alpha", ""), was, empty[name], 1)
		if r == row("alpha", "") {
			t.Fatalf("%s: the test row was not changed", name)
		}
		fs := CheckJSON(cat(r), root)
		if len(fs) == 0 {
			t.Fatalf("an empty %s must fail, got no failure", name)
		}
	}
	// Two rows with an empty id are each named by their row number.
	a := strings.Replace(row("alpha", ""), `"id":"alpha"`, `"id":""`, 1)
	b := strings.Replace(row("beta", ""), `"id":"beta"`, `"id":""`, 1)
	fs := CheckJSON(cat(a, b), root)
	if !hasFailure(fs, "row 1", "id") || !hasFailure(fs, "row 2", "id") {
		t.Fatalf("want an id failure for row 1 and row 2, got %v", fs)
	}
}

// TestFilesAreAscii scans the files of this build for bytes above 127.
func TestFilesAreAscii(t *testing.T) {
	var files []string
	for _, dir := range []string{".", filepath.Join(root, "herdr-app")} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			// herdr-app check writes these two into a mod folder; they are the
			// app's files, not ours, and are not committed.
			// A sprite is a PNG: binary by nature, so it is not a text file to scan.
			if err == nil && !d.IsDir() && d.Name() != "gpui-kit.d.ts" && d.Name() != "jsconfig.json" && !strings.HasSuffix(d.Name(), ".png") {
				files = append(files, p)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	files = append(files, filepath.Join(root, "THIRD-PARTY.md"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range b {
			if c > 127 {
				t.Errorf("%s holds a byte above 127 at offset %d", f, i)
				break
			}
		}
	}
}
