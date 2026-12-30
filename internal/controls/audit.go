package controls

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// AuditLine is one line of controls-audit.ndjson. It holds no output, no
// session text and no preview token.
type AuditLine struct {
	Time     string `json:"time"`
	Control  string `json:"control"`
	Target   string `json:"target"`
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
	Refused  string `json:"refused,omitempty"`
	// Phase is "start" on the line written before a control runs, and empty on
	// the result line and on refusals.
	Phase string `json:"phase,omitempty"`
	// Via names a non-default decision path. It is "foreman_read" when a gate
	// was decided from a fresh Foreman read without a current snapshot.
	Via string `json:"via,omitempty"`
	// Caller is who asked: window, herdr, terminal, agent with its name, or
	// not known. Older lines have none.
	Caller string `json:"caller,omitempty"`
}

// AuditPath is the audit file next to the store file.
func AuditPath(storePath string) string {
	return filepath.Join(filepath.Dir(storePath), "controls-audit.ndjson")
}

// OpenAudit opens the audit file for append, creating it and its folder. A
// partial last line left by an earlier failed write is closed with a newline
// first, so the next line is never glued to it.
func OpenAudit(path string) (*os.File, error) {
	// A folder that cannot be made shows as the error of the open.
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	if err == nil && fi.Size() > 0 {
		var last [1]byte
		if _, err = f.ReadAt(last[:], fi.Size()-1); err == nil && last[0] != '\n' {
			_, err = f.Write([]byte{'\n'})
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

var addressRE = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s"'<>]+`)

// MaskUserinfo replaces the user and password part of every address in a text with ***. An @ that comes after the host
// stays, for example a package version in a path. A password with a / or # in it breaks the address; then the part
// after the first colon is not a port, and everything up to the last @ is masked.
func MaskUserinfo(s string) string {
	return addressRE.ReplaceAllStringFunc(s, func(a string) string {
		i := strings.Index(a, "://") + 3
		scheme, rest := a[:i], a[i:]
		host := rest
		if j := strings.IndexAny(rest, "/?#"); j >= 0 {
			host = rest[:j]
		}
		if at := strings.LastIndex(host, "@"); at >= 0 {
			return scheme + "***" + rest[at:]
		}
		if c := strings.LastIndex(host, ":"); c >= 0 && !strings.HasSuffix(host, "]") && strings.Trim(host[c+1:], "0123456789") != "" {
			if at := strings.LastIndex(rest, "@"); at >= 0 {
				return scheme + "***" + rest[at:]
			}
		}
		return a
	})
}

// WriteAudit writes one JSON line with a single Write call. It masks the user and password part of every address
// first, so no caller can put one in the file.
func WriteAudit(w io.Writer, l AuditLine) error {
	for _, f := range []*string{&l.Target, &l.Command, &l.Refused, &l.Via} {
		*f = MaskUserinfo(*f)
	}
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	_, err = w.Write(append(b, '\n'))
	return err
}
