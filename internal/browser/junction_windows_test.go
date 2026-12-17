//go:build windows

package browser

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// makeJunction makes link a folder junction to target with the Windows API, so the test starts no program.
func makeJunction(t *testing.T, link, target string) {
	t.Helper()
	if err := os.Mkdir(link, 0o755); err != nil {
		t.Fatal(err)
	}
	name, _ := windows.UTF16PtrFromString(link)
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	sub := utf16.Encode([]rune(`\??\` + target))
	print := utf16.Encode([]rune(target))
	subLen, printLen := len(sub)*2, len(print)*2
	data := 8 + subLen + 2 + printLen + 2
	buf := make([]byte, 8+data)
	binary.LittleEndian.PutUint32(buf[0:], 0xA0000003) // IO_REPARSE_TAG_MOUNT_POINT
	binary.LittleEndian.PutUint16(buf[4:], uint16(data))
	binary.LittleEndian.PutUint16(buf[8:], 0)
	binary.LittleEndian.PutUint16(buf[10:], uint16(subLen))
	binary.LittleEndian.PutUint16(buf[12:], uint16(subLen+2))
	binary.LittleEndian.PutUint16(buf[14:], uint16(printLen))
	off := 16
	for _, c := range sub {
		binary.LittleEndian.PutUint16(buf[off:], c)
		off += 2
	}
	off += 2
	for _, c := range print {
		binary.LittleEndian.PutUint16(buf[off:], c)
		off += 2
	}
	var n uint32
	if err := windows.DeviceIoControl(h, 0x000900A4, &buf[0], uint32(len(buf)), nil, 0, &n, nil); err != nil { // FSCTL_SET_REPARSE_POINT
		t.Skip("no junction here: " + err.Error())
	}
	_ = unsafe.Pointer(nil)
}

// S2: a cwd that leaves the worktree through a folder junction is refused.
func TestS2CwdThroughAJunctionIsRefused(t *testing.T) {
	m, _, pf := previewMgr(t)
	pf.lookup["serve"] = `C:\bin\serve.exe`
	folder, outside := t.TempDir(), t.TempDir()
	makeJunction(t, filepath.Join(folder, "link"), outside)
	if insideFolder(folder, filepath.Join(folder, "link")) || insideFolder(folder, filepath.Join(folder, "link", "sub", "deeper")) {
		t.Error("insideFolder follows no junction")
	}
	for _, cwd := range []string{"link", "link/sub", `link\sub\deeper`} {
		_, err := planFor(t, m, folder, `{"name":"w","runtimeExecutable":"serve","port":4000,"cwd":"`+strings.ReplaceAll(cwd, `\`, `\\`)+`"}`)
		refusedWith(t, err, cwd, "inside")
	}
	// a folder that stays inside is still fine, also when it does not exist yet
	os.Mkdir(filepath.Join(folder, "web"), 0o755)
	if !insideFolder(folder, filepath.Join(folder, "web")) || !insideFolder(folder, filepath.Join(folder, "new", "deeper")) {
		t.Error("a real inner folder was refused")
	}
}
