package browser

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// A minimal WebSocket client for the one question the supervisor asks Chrome: which pages have a client attached
// (Target.getTargets on the browser address, contract section 4). It dials 127.0.0.1 only.

type wsConn struct {
	c  net.Conn
	br *bufio.Reader
}

func wsDial(raw string) (*wsConn, error) {
	if err := CheckLoopbackURL(raw); err != nil {
		return nil, err
	}
	u, _ := url.Parse(raw)
	c, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		return nil, err
	}
	key := make([]byte, 16)
	rand.Read(key)
	k := base64.StdEncoding.EncodeToString(key)
	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", u.RequestURI(), u.Host, k)
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(c, req); err != nil {
		c.Close()
		return nil, err
	}
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		c.Close()
		return nil, err
	}
	if resp.StatusCode != 101 {
		c.Close()
		return nil, fmt.Errorf("websocket refused: %s", resp.Status)
	}
	return &wsConn{c: c, br: br}, nil
}

func (w *wsConn) Close() { w.c.Close() }

func (w *wsConn) writeText(b []byte) error {
	hdr := []byte{0x81}
	switch n := len(b); {
	case n < 126:
		hdr = append(hdr, 0x80|byte(n))
	case n < 65536:
		hdr = append(hdr, 0x80|126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 0x80|127)
		hdr = binary.BigEndian.AppendUint64(hdr, uint64(n))
	}
	mask := make([]byte, 4)
	rand.Read(mask)
	hdr = append(hdr, mask...)
	body := make([]byte, len(b))
	for i := range b {
		body[i] = b[i] ^ mask[i%4]
	}
	_, err := w.c.Write(append(hdr, body...))
	return err
}

func (w *wsConn) readText() ([]byte, error) {
	var msg []byte
	for {
		h := make([]byte, 2)
		if _, err := io.ReadFull(w.br, h); err != nil {
			return nil, err
		}
		fin, op, n := h[0]&0x80 != 0, h[0]&0x0f, uint64(h[1]&0x7f)
		switch n {
		case 126:
			e := make([]byte, 2)
			if _, err := io.ReadFull(w.br, e); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(e))
		case 127:
			e := make([]byte, 8)
			if _, err := io.ReadFull(w.br, e); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(e)
		}
		if n > 16<<20 {
			return nil, errors.New("websocket frame too large")
		}
		if h[1]&0x80 != 0 {
			return nil, errors.New("a server frame must not be masked")
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(w.br, p); err != nil {
			return nil, err
		}
		switch op {
		case 8:
			return nil, io.EOF
		case 1, 0:
			msg = append(msg, p...)
			if fin {
				return msg, nil
			}
		}
	}
}

// QueryTargets asks Chrome on 127.0.0.1:port for its pages and how many of them have a client attached.
func QueryTargets(port int) (pages, attached int, err error) {
	hc := http.Client{Timeout: 3 * time.Second}
	resp, err := hc.Get(fmt.Sprintf("http://127.0.0.1:%d/json/version", port))
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	var v struct {
		WS string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&v); err != nil {
		return 0, 0, err
	}
	w, err := wsDial(v.WS)
	if err != nil {
		return 0, 0, err
	}
	defer w.Close()
	if err := w.writeText([]byte(`{"id":1,"method":"Target.getTargets"}`)); err != nil {
		return 0, 0, err
	}
	for {
		b, err := w.readText()
		if err != nil {
			return 0, 0, err
		}
		var r struct {
			ID     int `json:"id"`
			Result struct {
				TargetInfos []struct {
					Type     string `json:"type"`
					Attached bool   `json:"attached"`
				} `json:"targetInfos"`
			} `json:"result"`
		}
		if json.Unmarshal(b, &r) != nil || r.ID != 1 {
			continue
		}
		for _, t := range r.Result.TargetInfos {
			if t.Type == "page" {
				pages++
				if t.Attached {
					attached++
				}
			}
		}
		return pages, attached, nil
	}
}
