//go:build windows

package machine

import (
	"errors"
	"regexp"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// The Windows readers, each measured in the first turn of run B8 (rows M2 to M5): native calls only, no
// wmic and no powercfg, none of them needs admin rights. Nothing starts a process and nothing is written.

// crashRenderCap is how many events of the System log are rendered for their service name. The rest are
// counted but not read, and the detail of W5 says so.
const crashRenderCap = 5000

// powerSaverGUID is the Windows power plan "Power saver"; the GUID is the same on every display language.
const powerSaverGUID = "a1841308-3541-4fab-bc81-f71556f20b4a"

type perfInfo struct {
	Cb                                            uint32
	CommitTotal, CommitLimit, CommitPeak          uintptr
	PhysicalTotal, PhysicalAvailable, SystemCache uintptr
	KernelTotal, KernelPaged, KernelNonpaged      uintptr
	PageSize                                      uintptr
	HandleCount, ProcessCount, ThreadCount        uint32
}

type powerStatus struct {
	ACLineStatus, BatteryFlag, BatteryLifePercent, SystemStatusFlag byte
	BatteryLifeTime, BatteryFullLifeTime                            uint32
}

func native(in *Input, full bool) {
	readCommit(in)
	readUptime(in)
	if !full {
		return
	}
	readPower(in)
	readGPUs(in)
	readCrashes(in)
}

func readCommit(in *Input) {
	var pi perfInfo
	pi.Cb = uint32(unsafe.Sizeof(pi))
	r, _, err := windows.NewLazySystemDLL("psapi.dll").NewProc("GetPerformanceInfo").Call(uintptr(unsafe.Pointer(&pi)), uintptr(pi.Cb))
	if r == 0 || pi.PhysicalTotal == 0 {
		in.CommitWhy = "the commit charge could not be read (" + errText(err) + ")"
		return
	}
	in.CommitPct, in.CommitRead = 100*float64(pi.CommitTotal)/float64(pi.PhysicalTotal), true
}

func errText(err error) string {
	if err == nil {
		return "no detail"
	}
	return err.Error()
}

func readUptime(in *Input) {
	r, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount64").Call()
	if r == 0 {
		return
	}
	in.UptimeDays, in.UptimeRead = float64(uint64(r))/86400000, true
}

func readPower(in *Input) {
	var st powerStatus
	r, _, err := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&st)))
	if r == 0 {
		in.PowerWhy = "the power state could not be read (" + errText(err) + ")"
		return
	}
	in.PowerRead = true
	in.OnBattery = st.ACLineStatus == 0
	powrprof := windows.NewLazySystemDLL("powrprof.dll")
	var guid *windows.GUID
	if rc, _, _ := powrprof.NewProc("PowerGetActiveScheme").Call(0, uintptr(unsafe.Pointer(&guid))); rc != 0 || guid == nil {
		return
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(guid)))
	in.PowerSaver = strings.EqualFold(strings.Trim(guid.String(), "{}"), powerSaverGUID)
	var size uint32
	powrprof.NewProc("PowerReadFriendlyName").Call(0, uintptr(unsafe.Pointer(guid)), 0, 0, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return
	}
	buf := make([]uint16, size/2+1)
	if rc, _, _ := powrprof.NewProc("PowerReadFriendlyName").Call(0, uintptr(unsafe.Pointer(guid)), 0, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); rc == 0 {
		in.PlanName = windows.UTF16ToString(buf)
	}
}

// readGPUs reads the names of the display adapters that sit on the PCI bus (a remote display adapter does
// not) and, when the user has chosen a GPU for herdr-app.exe, that choice.
func readGPUs(in *Input) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return
	}
	defer k.Close()
	subs, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return
	}
	for _, s := range subs {
		sk, err := registry.OpenKey(k, s, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		id, _, _ := sk.GetStringValue("MatchingDeviceId")
		name, _, nerr := sk.GetStringValue("DriverDesc")
		sk.Close()
		if nerr == nil && strings.HasPrefix(strings.ToLower(id), `pci\`) {
			in.GPUNames = append(in.GPUNames, name)
		}
	}
	in.GPUsRead = true
	in.GPUPref, in.GPUPrefRead = readGPUChoice()
}

var gpuPrefRe = regexp.MustCompile(`GpuPreference=(\d)`)

// readGPUChoice is the Windows per-app GPU choice for herdr-app.exe: 2 high performance, 1 power saving,
// 0 Windows decides (also when the user set no choice at all).
func readGPUChoice() (int, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\DirectX\UserGpuPreferences`, registry.QUERY_VALUE)
	if err != nil {
		return 0, errors.Is(err, registry.ErrNotExist)
	}
	defer k.Close()
	names, err := k.ReadValueNames(-1)
	if err != nil {
		return 0, false
	}
	for _, n := range names {
		if strings.HasSuffix(strings.ToLower(n), `\herdr-app.exe`) {
			v, _, err := k.GetStringValue(n)
			if err != nil {
				return 0, false
			}
			if m := gpuPrefRe.FindStringSubmatch(v); m != nil {
				return int(m[1][0] - '0'), true
			}
			return 0, true
		}
	}
	return 0, true
}

var param1Re = regexp.MustCompile(`<Data Name=['"]param1['"]>([^<]*)</Data>`)

// readCrashes counts service crash events (System log, event 7031) of the last 24 hours per service.
func readCrashes(in *Input) {
	wevt := windows.NewLazySystemDLL("wevtapi.dll")
	q, _ := windows.UTF16PtrFromString(`*[System[(EventID=7031) and TimeCreated[timediff(@SystemTime) <= 86400000]]]`)
	ch, _ := windows.UTF16PtrFromString("System")
	h, _, err := wevt.NewProc("EvtQuery").Call(0, uintptr(unsafe.Pointer(ch)), uintptr(unsafe.Pointer(q)), 0x1|0x200)
	if h == 0 {
		in.CrashWhy = "the System event log could not be read (" + errText(err) + "); W5 needs read rights on it"
		return
	}
	defer wevt.NewProc("EvtClose").Call(h)
	in.Crashes = map[string]int{}
	rendered, total := 0, 0
	evs := make([]uintptr, 64)
	for {
		var got uint32
		r, _, nerr := wevt.NewProc("EvtNext").Call(h, uintptr(len(evs)), uintptr(unsafe.Pointer(&evs[0])), 2000, 0, uintptr(unsafe.Pointer(&got)))
		if r == 0 {
			// Only the end of the list counts. A timeout or any other stop leaves W5 not measured, with the reason.
			errno, _ := nerr.(windows.Errno)
			if why := crashReadStop(uintptr(errno)); why != "" {
				in.Crashes = nil
				in.CrashWhy = why
				return
			}
			break
		}
		for i := 0; i < int(got); i++ {
			if rendered < crashRenderCap {
				rendered++
				buf := make([]uint16, 16384)
				var used, props uint32
				if rr, _, _ := wevt.NewProc("EvtRender").Call(0, evs[i], 1, uintptr(len(buf)*2), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&used)), uintptr(unsafe.Pointer(&props))); rr != 0 {
					if m := param1Re.FindStringSubmatch(windows.UTF16ToString(buf)); m != nil {
						in.Crashes[m[1]]++
					}
				}
			}
			wevt.NewProc("EvtClose").Call(evs[i])
		}
		total += int(got)
	}
	in.CrashRead = true
	in.CrashTotal = total
}
