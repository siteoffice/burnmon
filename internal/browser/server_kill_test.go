package browser

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"burnmon/internal/testexec"
)

// TestHelperServerProcess is no test. The tests below start this test binary as a stand-in for a dev server.
func TestHelperServerProcess(t *testing.T) {
	switch os.Getenv("ZND_HELPER") {
	case "parent":
		c := testexec.Command(os.Args[0], "-test.run=^TestHelperServerProcess$")
		c.Env = append(os.Environ(), "ZND_HELPER=child")
		if err := c.Start(); err != nil {
			os.Exit(2)
		}
		for i := 0; i < 100; i++ { // leave when the child is listening
			if _, err := os.Stat(os.Getenv("ZND_PORTFILE")); err == nil {
				os.Exit(0)
			}
			time.Sleep(50 * time.Millisecond)
		}
		os.Exit(3)
	case "child":
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			os.Exit(2)
		}
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				c.Close()
			}
		}()
		os.WriteFile(os.Getenv("ZND_PORTFILE"), []byte(l.Addr().String()), 0o644)
		time.Sleep(60 * time.Second)
		os.Exit(0)
	case "env":
		os.WriteFile(os.Getenv("ZND_ENVFILE"), []byte(strings.Join(os.Environ(), "\n")), 0o644)
		os.Exit(0)
	case "erroring":
		os.Stderr.WriteString("warning: slow\nError: config missing\n")
		os.Exit(2)
	}
}

// R7: the child of a dev server whose parent has ended goes away with preview-stop.
func TestR7KillEndsTheChildOfAnEndedParent(t *testing.T) {
	dir := t.TempDir()
	portFile := filepath.Join(dir, "port")
	p, err := realStartServer([]string{os.Args[0], "-test.run=^TestHelperServerProcess$"}, dir, []string{"ZND_HELPER=parent", "ZND_PORTFILE=" + portFile})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	select {
	case <-p.Done():
	case <-time.After(20 * time.Second):
		t.Fatal("the parent did not end")
	}
	b, err := os.ReadFile(portFile)
	if err != nil {
		t.Fatal("the child never listened")
	}
	addr := strings.TrimSpace(string(b))
	if c, err := net.DialTimeout("tcp", addr, time.Second); err != nil {
		t.Fatalf("the child does not answer before the kill: %v", err)
	} else {
		c.Close()
	}
	p.Kill()
	for i := 0; i < 50; i++ {
		c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err != nil {
			return
		}
		c.Close()
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("the child of an ended parent still answers after Kill")
}

// R9: the real server keeps the first error line of its output.
func TestR9RealServerKeepsItsFirstErrorLine(t *testing.T) {
	p, err := realStartServer([]string{os.Args[0], "-test.run=^TestHelperServerProcess$"}, t.TempDir(), []string{"ZND_HELPER=erroring"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	select {
	case <-p.Done():
	case <-time.After(20 * time.Second):
		t.Fatal("the server did not end")
	}
	el, ok := p.(interface{ ErrLine() string })
	if !ok || el.ErrLine() != "Error: config missing" {
		t.Errorf("error line %v", ok)
		if ok {
			t.Errorf("got %q", el.ErrLine())
		}
	}
}
