package main

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetProcessMemoryInfo = windows.NewLazySystemDLL("psapi.dll").NewProc("GetProcessMemoryInfo")

// memoryCounters is PROCESS_MEMORY_COUNTERS_EX.
type memoryCounters struct {
	Cb, PageFaultCount                                                                uint32
	PeakWorkingSetSize, WorkingSetSize, QuotaPeakPaged, QuotaPaged, QuotaPeakNonPaged uintptr
	QuotaNonPaged, PagefileUsage, PeakPagefileUsage, PrivateUsage                     uintptr
}

// treeMemory sums the working set and the private bytes of the process of hwnd
// and all its children, the WebView2 processes included.
func treeMemory(hwnd uintptr) (workingMB, privateMB float64, processes int, err error) {
	var root uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(hwnd), &root); err != nil {
		return 0, 0, 0, err
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, 0, 0, err
	}
	defer windows.CloseHandle(snap)
	parent := map[uint32]uint32{}
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		parent[e.ProcessID] = e.ParentProcessID
	}
	for pid := range parent {
		p, in := pid, false
		for i := 0; i < 8 && p != 0; i++ {
			if p == root {
				in = true
				break
			}
			p = parent[p]
		}
		if !in {
			continue
		}
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			continue
		}
		var c memoryCounters
		c.Cb = uint32(unsafe.Sizeof(c))
		if ok, _, _ := procGetProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.Cb)); ok != 0 {
			workingMB += float64(c.WorkingSetSize) / (1 << 20)
			privateMB += float64(c.PrivateUsage) / (1 << 20)
			processes++
		}
		windows.CloseHandle(h)
	}
	return workingMB, privateMB, processes, nil
}

// caseClassicMemory is the same measure for Classic, the number Glass stands beside.
func caseClassicMemory(hwnd uintptr, _ []string) error {
	const swMinimize, swRestore = 6, 9
	for _, state := range []string{"open", "minimised"} {
		if state == "minimised" {
			procShowWindow.Call(hwnd, swMinimize)
			defer procShowWindow.Call(hwnd, swRestore)
		}
		time.Sleep(20 * time.Second)
		working, private, n, err := treeMemory(hwnd)
		if err != nil {
			return err
		}
		fmt.Printf("uicheck: classic memory %s: working set %.0f MB, private %.0f MB, %d processes (target 250 MB)\n", state, working, private, n)
	}
	return nil
}

// caseGlassMemory writes down the memory of the window open and minimised,
// beside the target of 250 MB, and that no 3D frame is drawn while minimised.
func caseGlassMemory(hwnd uintptr, _ []string) error {
	const swMinimize = 6
	say := func(state string) error {
		working, private, n, err := treeMemory(hwnd)
		if err != nil {
			return err
		}
		fmt.Printf("uicheck: glass memory %s: working set %.0f MB, private %.0f MB, %d processes (target 250 MB)\n", state, working, private, n)
		return nil
	}
	if _, err := evalRaw(`(document.querySelector('#glass [data-view="lanes"]').click(), 1)`); err != nil {
		return err
	}
	time.Sleep(20 * time.Second)
	if err := say("open"); err != nil {
		return err
	}
	procShowWindow.Call(hwnd, swMinimize)
	time.Sleep(20 * time.Second)
	var a, b int
	const frames = `window.__bdevGlassFrames() === null ? -1 : window.__bdevGlassFrames()`
	err := evalInto(frames, &a)
	time.Sleep(2 * time.Second)
	if err == nil {
		err = evalInto(frames, &b)
	}
	if err == nil {
		err = say("minimised")
	}
	const swRestore = 9
	procShowWindow.Call(hwnd, swRestore)
	if err != nil {
		return err
	}
	fmt.Printf("uicheck: glass 3D frames while minimised, over 2 s: %d\n", b-a)
	if b != a {
		return fmt.Errorf("the scene drew %d frames while minimised", b-a)
	}
	return nil
}

// glassOrigin is where the page's top left corner sits in a window screenshot,
// and how many screen pixels one page pixel is.
func glassOrigin(hwnd uintptr) (x, y, scale float64, err error) {
	win, err := getWindowRect(hwnd)
	if err != nil {
		return 0, 0, 0, err
	}
	p, err := clientOrigin(hwnd)
	if err != nil {
		return 0, 0, 0, err
	}
	if err := evalInto(`window.devicePixelRatio`, &scale); err != nil {
		return 0, 0, 0, err
	}
	return float64(p.X - win.Left), float64(p.Y - win.Top), scale, nil
}
