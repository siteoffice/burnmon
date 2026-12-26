package lamp

import "testing"

func TestLoadsAByteOrderMark(t *testing.T) {
	if got := ParseSettings([]byte("\xef\xbb\xbf" + `{"lamp_language":"nl"}`)).Language; got != "nl" {
		t.Errorf("language = %q, want nl", got)
	}
}
