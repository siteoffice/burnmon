package jscheck

import "testing"

func TestScriptsSkipsJSONAndSrc(t *testing.T) {
	html := `<script id="d" type="application/json">{"a":1}</script><script src="x.js"></script><script>var a = 1;</script>`
	got := Scripts(html)
	if len(got) != 1 || got[0] != "var a = 1;" {
		t.Fatalf("got %q", got)
	}
}

func TestParseAcceptsGoodScript(t *testing.T) {
	Parse(t, `<script>var a = 'it\'s fine';</script>`)
}
