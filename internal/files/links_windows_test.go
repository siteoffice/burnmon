//go:build windows

package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// makeJunction makes link a mount point (junction) to target, natively, as the first-turn probe F5 of run
// B10 did. The test is skipped with a note when the junction cannot be made.
func makeJunction(link, target string) error {
	if err := os.Mkdir(link, 0o755); err != nil {
		return err
	}
	p, _ := windows.UTF16PtrFromString(link)
	h, err := windows.CreateFile(p, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	sub, _ := windows.UTF16FromString(`\??\` + target)
	pr, _ := windows.UTF16FromString(target)
	pathBuf := append(sub, pr...)
	dataLen := 8 + len(pathBuf)*2
	buf := make([]byte, 8+dataLen)
	put16 := func(off int, v uint16) { *(*uint16)(unsafe.Pointer(&buf[off])) = v }
	*(*uint32)(unsafe.Pointer(&buf[0])) = 0xA0000003 // IO_REPARSE_TAG_MOUNT_POINT
	put16(4, uint16(dataLen))
	put16(8, 0)
	put16(10, uint16((len(sub)-1)*2))
	put16(12, uint16(len(sub)*2))
	put16(14, uint16((len(pr)-1)*2))
	for i, c := range pathBuf {
		put16(16+i*2, c)
	}
	var ret uint32
	return windows.DeviceIoControl(h, 0x000900A4, &buf[0], uint32(len(buf)), nil, 0, &ret, nil)
}

// Row F5 and choice L4: a junction inside the root that points outside it is refused by list and peek with
// ErrOutside. Go sees a junction as ModeIrregular, not ModeSymlink, so the check reads both bits.
func TestJunctionLeavingTheRootIsRefused(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(outside, "x.txt"), "outside\n")
	link := filepath.Join(root, "jn")
	if err := makeJunction(link, outside); err != nil {
		t.Skipf("cannot make a junction here: %v", err)
	}
	if _, err := List(Env{}, root, link); !errors.Is(err, ErrOutside) {
		t.Errorf("list through the junction: %v", err)
	}
	if _, err := Peek(Env{}, root, filepath.Join(link, "x.txt"), 12); !errors.Is(err, ErrOutside) {
		t.Errorf("peek through the junction: %v", err)
	}
	// The junction listed as a row of its parent folder is a link, with no size and no follow.
	rep, err := List(Env{}, root, "")
	if err != nil || len(rep.Entries) != 1 || !rep.Entries[0].Link || rep.Entries[0].Type != "file" && rep.Entries[0].Type != "dir" {
		t.Fatalf("the parent folder: %+v %v", rep, err)
	}
	if rep.Entries[0].Size != 0 {
		t.Errorf("a link row has no size: %+v", rep.Entries[0])
	}
}
