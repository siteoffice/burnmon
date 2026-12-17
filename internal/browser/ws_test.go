package browser

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeChrome answers /json/version and one Target.getTargets call on a browser websocket.
func fakeChrome(t *testing.T, targets string) int {
	t.Helper()
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/json/version", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"webSocketDebuggerUrl":"ws://%s/devtools/browser/x"}`, srv.Listener.Addr().String())
	})
	mux.HandleFunc("/devtools/browser/x", func(w http.ResponseWriter, r *http.Request) {
		h := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(h[:]))
		rw.Flush()
		hdr := make([]byte, 2)
		io.ReadFull(rw, hdr)
		n := int(hdr[1] & 0x7f)
		buf := make([]byte, 4+n)
		io.ReadFull(rw, buf)
		body := make([]byte, n)
		for i := range body {
			body[i] = buf[4+i] ^ buf[i%4]
		}
		if !strings.Contains(string(body), "Target.getTargets") {
			return
		}
		reply := fmt.Sprintf(`{"id":1,"result":{"targetInfos":%s}}`, targets)
		out := []byte{0x81}
		if len(reply) < 126 {
			out = append(out, byte(len(reply)))
		} else {
			out = append(out, 126, byte(len(reply)>>8), byte(len(reply)))
		}
		rw.Write(append(out, reply...))
		rw.Flush()
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	var port int
	fmt.Sscanf(srv.Listener.Addr().String()[strings.LastIndex(srv.Listener.Addr().String(), ":")+1:], "%d", &port)
	return port
}

func TestQueryTargetsCountsAttachedPages(t *testing.T) {
	port := fakeChrome(t, `[{"type":"page","attached":true},{"type":"page","attached":false},{"type":"browser","attached":true},{"type":"service_worker","attached":true}]`)
	pages, attached, err := QueryTargets(port)
	if err != nil || pages != 2 || attached != 1 {
		t.Errorf("pages %d attached %d err %v", pages, attached, err)
	}
}

func TestQueryTargetsFailsWithoutChrome(t *testing.T) {
	if _, _, err := QueryTargets(1); err == nil {
		t.Error("no error without a browser")
	}
}
