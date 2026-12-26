//go:build windows || (darwin && cgo)

// lamp_child.go keeps the lamp running as a child of BurnMon Dev while
// lamp_enabled is true: it starts the own exe with the one argument lamp,
// stops it on exit and when the switch goes off, and starts it again when it
// dies, at most 3 times in 10 minutes. The start goes through os/exec on the
// own exe path only, never through WMI, CIM, PowerShell or cmd.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"burnmon/internal/fsutil"
	"burnmon/internal/lamp"
)

const (
	lampRestartMax    = 3
	lampRestartWindow = 10 * time.Minute
)

// lampProc is one running lamp process.
type lampProc interface {
	Stop()
	Done() <-chan struct{}
}

// lampStarter starts the exe with args. The tests swap it for a fake.
type lampStarter func(exe string, args []string) (lampProc, error)

type lampChild struct {
	exe       string
	start     lampStarter
	now       func() time.Time
	logf      func(string, ...any)
	supported bool        // false only where the lamp has no window (lampChildSupported)
	savedOff  func() bool // true only when the file was read and says lamp_enabled false; an unreadable file is not off. Tick uses it when set
	enabled   func() bool // lamp_enabled as the file says now; nil means on. A lamp closed from its menu saved false before it ended

	syncMu       sync.Mutex                 // one file read plus Sync at a time, so the later read of the file wins
	fileMu       sync.Mutex                 // held while burnmon-dev.json is read by a follow-up or replaced by a save: on Windows a rename over a file that is open for reading fails with "Access is denied"
	readSettings func(string) lamp.Settings // reads the lamp keys under fileMu; nil means readLampSettings (a test holds the read open)
	pending      sync.WaitGroup             // follow-ups started by startLampAsync still running (tests wait on it)

	mu       sync.Mutex
	want     bool
	gaveUp   bool // the restart limit was hit; only off and on again clears it
	proc     lampProc
	restarts []time.Time
}

// lampChildSupported says whether BurnMon Dev keeps a lamp child on goos. This
// file only builds for Windows and for macOS with cgo, the two systems that
// have a lamp window; on Linux and on macOS without cgo the lamp subcommand
// prints a sentence and exits, so no child is started there.
func lampChildSupported(goos string) bool {
	return goos == "windows" || goos == "darwin"
}

func newLampChild(exe string, start lampStarter, now func() time.Time, logf func(string, ...any)) *lampChild {
	return &lampChild{exe: exe, start: start, now: now, logf: logf, supported: lampChildSupported(runtime.GOOS)}
}

// Sync makes the child match the switch: on starts one (once), off stops it.
func (c *lampChild) Sync(on bool) {
	if c == nil || !c.supported {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.want = on
	if !on {
		c.gaveUp = false
		c.restarts = nil
		c.stopLocked()
		return
	}
	if c.proc != nil || c.gaveUp {
		return
	}
	c.startLocked()
}

// Tick stops a running child when the saved lamp_enabled is false. A lamp that
// closed itself from its menu saves false first, but a lamp that stays up (or
// a file changed by hand) must not outlive the file. The stop is on purpose,
// so died() does not start it again. Called by BurnMon Dev every 2 seconds.
func (c *lampChild) Tick() {
	if c == nil || !c.supported || (c.enabled == nil && c.savedOff == nil) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.proc == nil {
		return
	}
	// Read under the lock: a Sync(true) that ran just before must not be undone
	// by an older read of the file.
	if c.savedOff != nil {
		if !c.savedOff() {
			return
		}
	} else if c.enabled() {
		return
	}
	c.want = false
	c.stopLocked()
}

// lampEnd ends the lamp from any goroutine. Terminate of go-webview2 is
// PostQuitMessage, which posts the quit message to the thread that calls it, so
// from another goroutine the window's message loop never sees it. terminate
// therefore runs inside dispatch (the window's own thread). As a second line,
// when the process still lives after grace, exit ends it; the ledger is
// written before this is called.
func lampEnd(dispatch func(func()), terminate func(), exit func(int), grace time.Duration) {
	dispatch(terminate)
	time.AfterFunc(grace, func() { exit(0) })
}

// lampEndGrace is how long the lamp gets to end on its own after the ledger
// was written.
const lampEndGrace = 3 * time.Second

// Stop ends the child for good, at BurnMon Dev exit.
func (c *lampChild) Stop() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.want = false
	c.stopLocked()
}

func (c *lampChild) stopLocked() {
	if c.proc != nil {
		p := c.proc
		c.proc = nil
		p.Stop()
	}
}

func (c *lampChild) startLocked() {
	p, err := c.start(c.exe, []string{"lamp"})
	if err != nil {
		c.logf("lamp child: start: %v", err)
		c.gaveUp = true
		return
	}
	c.proc = p
	go func() {
		<-p.Done()
		c.died(p)
	}()
}

// died runs when p ended. A child stopped on purpose is no longer c.proc and
// is ignored. Otherwise it starts again unless 3 restarts already ran in the
// last 10 minutes.
func (c *lampChild) died(p lampProc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.proc != p {
		return
	}
	c.proc = nil
	if !c.want {
		return
	}
	// The lamp closed itself from its menu: the file already says off, so it is
	// not started again.
	if c.enabled != nil && !c.enabled() {
		c.want = false
		return
	}
	now := c.now()
	kept := c.restarts[:0]
	for _, t := range c.restarts {
		if now.Sub(t) < lampRestartWindow {
			kept = append(kept, t)
		}
	}
	c.restarts = kept
	if len(c.restarts) >= lampRestartMax {
		c.gaveUp = true
		c.logf("lamp child: died %d times in %v, not starting it again", lampRestartMax+1, lampRestartWindow)
		return
	}
	c.restarts = append(c.restarts, now)
	c.startLocked()
}

// execLampProc is a real child process.
type execLampProc struct {
	cmd  *exec.Cmd
	done chan struct{}
}

func (p *execLampProc) Stop()                 { _ = p.cmd.Process.Kill() }
func (p *execLampProc) Done() <-chan struct{} { return p.done }

func execLampStart(exe string, args []string) (lampProc, error) {
	cmd := exec.Command(exe, args...)
	// The lamp ends when this process is gone (lampParentGone).
	cmd.Env = lampChildEnv(os.Environ(), os.Getpid())
	// Not started hidden: a hidden start (SW_HIDE in the start-up info) made the
	// window of a lamp that BurnMon Dev started invisible. Not taking the focus
	// stays a best effort of the lamp itself.
	cmd.SysProcAttr = lampChildAttr()
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &execLampProc{cmd: cmd, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// newLampChildForApp is the child BurnMon Dev uses: its own exe, os/exec.
func newLampChildForApp() *lampChild {
	exe, err := os.Executable()
	if err != nil {
		log.Println("lamp child: own exe path:", err)
	}
	c := newLampChild(exe, execLampStart, time.Now, log.Printf)
	c.enabled = func() bool { return readLampSettings(settingsDir()).Enabled }
	c.savedOff = func() bool {
		b, err := os.ReadFile(devConfigReadPath(settingsDir()))
		return err == nil && !lamp.ParseSettings(b).Enabled
	}
	return c
}

// lampPreviewFile holds the keys the Lamp tab of the gear shows on the lamp
// before Save. It sits next to burnmon-dev.json and never replaces it.
const lampPreviewFile = "lamp-preview.json"

// lampSettingsBytes is burnmon-dev.json with the keys of the preview file on
// top, so the lamp shows an unsaved change at once. A missing or unreadable
// preview file changes nothing.
func lampSettingsBytes(setDir string) ([]byte, error) {
	b, err := os.ReadFile(devConfigReadPath(setDir))
	pb, perr := os.ReadFile(filepath.Join(setDir, lampPreviewFile))
	if perr != nil {
		return b, err
	}
	var over map[string]json.RawMessage
	if json.Unmarshal(pb, &over) != nil || len(over) == 0 {
		return b, err
	}
	base := map[string]json.RawMessage{}
	if err == nil {
		_ = json.Unmarshal(fsutil.TrimBOM(b), &base)
	}
	for k, v := range over {
		base[k] = v
	}
	merged, merr := json.Marshal(base)
	return merged, merr
}

// readLampSettings reads the lamp keys from the settings folder's burnmon-dev.json,
// with the gear's preview on top.
func readLampSettings(setDir string) lamp.Settings {
	b, err := lampSettingsBytes(setDir)
	if err != nil {
		return lamp.DefaultSettings()
	}
	return lamp.ParseSettings(b)
}

// previewLampKeys is bdevPreviewLamp: the keys of the Lamp tab that differ from
// the saved values, shown on the lamp before Save. Every key is checked like
// setLampKey checks it, and lamp_enabled and lamp_monitor are refused because
// starting, stopping or moving the lamp waits for Save. An empty map puts the
// lamp back to the saved values. burnmon-dev.json is not touched and no lamp
// is started or stopped.
func previewLampKeys(setDir string, keys map[string]any) error {
	for k, v := range keys {
		if k == "lamp_enabled" || k == "lamp_monitor" {
			return fmt.Errorf("%s is not shown before Save", k)
		}
		if err := checkLampKey(k, v); err != nil {
			return err
		}
	}
	b, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(setDir, 0o755); err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath.Join(setDir, lampPreviewFile), b, 0o644)
}

// syncLampFromFile starts or stops the child from the saved lamp_enabled. The
// read and the Sync run under syncMu, so two follow-ups never apply an older
// read of the file after a newer one. The file is held (fileMu) only while it
// is read, never while the child starts, so a save waits for the read and not
// for a slow start.
func syncLampFromFile(setDir string, c *lampChild) {
	if c == nil {
		return
	}
	c.syncMu.Lock()
	defer c.syncMu.Unlock()
	c.fileMu.Lock()
	read := c.readSettings
	if read == nil {
		read = readLampSettings
	}
	on := read(setDir).Enabled
	c.fileMu.Unlock()
	c.Sync(on)
}

// startLampAsync runs syncLampFromFile on its own goroutine and returns at
// once. The start of the child can take many seconds (CreateProcess of an
// unsigned exe under Defender, measured 2.4 to 22.8 s on 2026-12-05), and on
// the window thread it left the window white and unanswering.
func startLampAsync(setDir string, c *lampChild) {
	if c == nil {
		return
	}
	c.pending.Add(1)
	go func() {
		defer c.pending.Done()
		syncLampFromFile(setDir, c)
	}()
}

// setLampKey is bdevSetLamp: one of the thirteen gear keys with a value of the
// right kind is saved into burnmon-dev.json, then the child follows the file in
// the background (startLampAsync): the binding runs on the window thread, and
// the lamp start can take many seconds. Anything else is refused before a byte
// is written.
func setLampKey(setDir, key string, value any, c *lampChild) error {
	if err := checkLampKey(key, value); err != nil {
		return err
	}
	// The save renames over burnmon-dev.json, so it waits for a follow-up of an
	// earlier save that is still reading the file (two quick saves in a row).
	if c != nil {
		c.fileMu.Lock()
	}
	err := saveDevConfigKey(setDir, key, value)
	if c != nil {
		c.fileMu.Unlock()
	}
	if err != nil {
		return err
	}
	startLampAsync(setDir, c)
	return nil
}

// checkLampKey refuses a key that is not a gear key and a value of the wrong
// kind or range. setLampKey and previewLampKeys both call it.
func checkLampKey(key string, value any) error {
	switch key {
	case "lamp_enabled", "lamp_lines", "lamp_foreman_items":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s takes true or false", key)
		}
	case "lamp_position":
		if s, _ := value.(string); s != "top-center" && s != "top-left" && s != "top-right" {
			return fmt.Errorf("lamp_position takes top-center, top-left or top-right")
		}
	case "lamp_language":
		if s, _ := value.(string); s != "en" && s != "nl" {
			return fmt.Errorf("lamp_language takes en or nl")
		}
	case "lamp_ticker_rows":
		if f, ok := value.(float64); !ok || f < 1 || f > 4 || f != float64(int(f)) {
			return fmt.Errorf("lamp_ticker_rows takes 1, 2, 3 or 4")
		}
	case "lamp_size":
		if f, ok := value.(float64); !ok || f < 100 || f > 200 || f != float64(int(f)) || int(f)%5 != 0 {
			return fmt.Errorf("lamp_size takes a whole number from 100 to 200 in steps of 5")
		}
	case "lamp_burn_floor_tpm":
		if f, ok := value.(float64); !ok || f < 0 || f != float64(int(f)) {
			return fmt.Errorf("lamp_burn_floor_tpm takes a whole number of 0 or more")
		}
	case "lamp_monitor":
		// The gear only sends the empty name (the primary screen); the lamp saves
		// the monitor it was dropped on itself.
		if s, ok := value.(string); !ok || s != "" {
			return fmt.Errorf("lamp_monitor takes only the empty name from the gear")
		}
	case "lamp_theme":
		if s, _ := value.(string); s != "system" && s != "light" && s != "dark" {
			return fmt.Errorf("lamp_theme takes system, light or dark")
		}
	case "lamp_motion":
		if s, _ := value.(string); s != "lively" && s != "calm" && s != "off" {
			return fmt.Errorf("lamp_motion takes lively, calm or off")
		}
	case "lamp_quiet":
		if s, _ := value.(string); s != "hide" && s != "stay" {
			return fmt.Errorf("lamp_quiet takes hide or stay")
		}
	case "lamp_backdrop":
		if s, _ := value.(string); s != "clear" && s != "card" {
			return fmt.Errorf("lamp_backdrop takes clear or card")
		}
	default:
		return fmt.Errorf("%q is not a lamp setting of the gear", key)
	}
	return nil
}

// lampGear is the lamp object of bdevSections (lampGearPayload).
func lampGear(setDir string) lampGearPayload {
	s := readLampSettings(setDir)
	return lampGearPayload{s.Enabled, s.Position, s.Language, s.Lines, s.ForemanItems,
		s.TickerRows, s.SizePct, s.Monitor, s.Theme, s.Motion, s.Quiet, s.Backdrop, s.BurnFloorTPM}
}
