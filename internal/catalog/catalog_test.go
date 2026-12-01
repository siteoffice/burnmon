package catalog

import (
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
	// The em dash is written as an escape so this file stays ASCII.
	for name, ch := range map[string]string{"e-acute": "é", "em dash": "—"} {
		r := strings.Replace(row("alpha", ""), `Title alpha`, "Title "+ch, 1)
		fs := CheckJSON(cat(r), root)
		if !hasFailure(fs, "alpha", "ASCII") {
			t.Fatalf("%s: want an ASCII failure naming alpha, got %v", name, fs)
		}
	}
}
