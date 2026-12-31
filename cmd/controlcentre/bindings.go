//go:build windows || darwin

package main

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"log"
	"sync"
	"time"

	"burnmon/internal/centre"
	"burnmon/internal/controls"
	"burnmon/internal/pricing"
	"burnmon/internal/uistyle"
	"burnmon/internal/winbind"
)

// settingsBox holds the current settings under a mutex: the bindings run on
// the window thread and may run while another call is still saving.
type settingsBox struct {
	mu sync.Mutex
	s  centre.Settings
}

func newSettingsBox(s centre.Settings) *settingsBox { return &settingsBox{s: s} }

func (b *settingsBox) get() centre.Settings {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.s
}

func (b *settingsBox) set(s centre.Settings) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.s = s
}

// bindEnv is what the bindings read from main(): the window, the root (roots
// when main made a box; root is the fixed one tests pass), the folders and
// files, the clock, the controls service (nil when main could not build it,
// svcWhy says why), the settings, the Git page scanner and the native folder
// picker (nil without one).
type bindEnv struct {
	w                                                winbind.Window
	root, dataDir, exeDir, settingsPath, snapPath, auditPath string
	gitRead *gitReadBox // the one Git reader, run in the background (nil in tests that skip it)
	roots                                            *rootBox
	now                                              func() time.Time
	svc                                              *controls.Service
	svcWhy                                           string
	settings                                         *settingsBox
	git                                              *centre.GitScanner
	pickFolder                                       func(start string) (string, bool, error)
	// guard decides what closing the window does while the page holds a change (nil in tests).
	guard *winbind.CloseGuard
}

func (e bindEnv) clock() time.Time {
	if e.now == nil {
		return time.Now()
	}
	return e.now()
}

// StateRequest is what the page sends with ccState: rows per page.
type StateRequest struct {
	Rows int `json:"rows"`
}

// bindAll registers every cc binding on the window, in the order of
// ccBindingNames (binding_names.go), and nothing else.
func bindAll(e bindEnv) {
	bind := func(name string, f interface{}) {
		if err := e.w.Bind(name, f); err != nil {
			log.Println("could not bind", name+":", err)
		}
	}
	bind("ccState", func(req StateRequest) centre.State {
		return stateNow(e, req)
	})
	bind("ccFile", func(path string) (centre.FileText, error) {
		return filePage(e, path)
	})
	bind("ccBoard", func(path string) (centre.BoardPage, error) {
		return boardPage(e, path)
	})
	bind("ccSettingsGet", func() centre.Settings {
		return e.settings.get()
	})
	bind("ccSettingsSet", func(s centre.Settings) (centre.Settings, error) {
		return settingsSet(e, s)
	})
	// ccSettingsNotes: the settings files with a mistake, for the Settings page.
	bind("ccSettingsNotes", func() []string {
		return settingsNotes(e)
	})
	// ccSkin: the ZND skin state the page applies (CSS, light or dark, the settings line), read at
	// start and every 5 s. ccSkinFollowSet: the Settings page's opt out, written to znd.json (skin.go).
	bind("ccSkin", func() uistyle.SkinState {
		return skinNow()
	})
	bind("ccSkinFollowSet", func(follow bool) error {
		return setSkinFollow(follow)
	})
	// ccGitRead and ccGitReadSet: the Settings row "Git reading", one value in znd.json for every Git view.
	bind("ccGitRead", func() string {
		return gitReadNow(e)
	})
	bind("ccGitReadSet", func(v string) error {
		return gitReadSet(e, v)
	})
	// ccPlanWeeks and ccPlanWeeksSet: the Settings row "Planning horizon", plan_weeks in znd.json.
	bind("ccPlanWeeks", func() PlanWeeksView {
		return planWeeksNow(e)
	})
	bind("ccPlanWeeksSet", func(weeks int) error {
		return planWeeksSet(e, weeks)
	})
	bind("ccComment", func(req centre.CommentRequest) (centre.CommentResult, error) {
		return commentWrite(e, req)
	})
	// A preview and a decision can take seconds, and a binding runs on the
	// window thread. Both return at once; the page gets the answer by key.
	bind("ccPreviewStart", func(key string, req DecisionRequest) {
		winbind.Background(e.w.Dispatch, e.w.Eval, "__ccResolve", key, func() (any, error) {
			return previewDecision(e, req)
		})
	})
	bind("ccRunStart", func(key, token string) {
		winbind.Background(e.w.Dispatch, e.w.Eval, "__ccResolve", key, func() (any, error) {
			return runBinding(e, token)
		})
	})
	bind("ccAgents", func(rows int) AgentsView {
		return agentsView(e, rows)
	})
	bind("ccRoot", func() RootView {
		return rootView(e)
	})
	bind("ccRootCheck", func(p string) centre.RootCheck {
		return rootCheck(e, p)
	})
	bind("ccRootSet", func(p string) (RootView, error) {
		return rootSet(e, p)
	})
	bind("ccRootBrowse", func(start string) BrowseResult {
		return rootBrowse(e, start)
	})
	bind("ccGit", func(req GitRequest) centre.GitView {
		return gitView(e, req)
	})
	bind("ccGitRepo", func(id string) centre.GitDetailView {
		return gitRepo(e, id)
	})
	bind("ccControls", func() ControlsView {
		return controlsView(e)
	})
	bind("ccControlSet", func(c ControlSwitch) (ControlsView, error) {
		return controlSet(e, c)
	})
	// ccHeld: the page tells the window whether a change is held; ccCloseNow: Save or Discard ended, close.
	bind("ccHeld", func(on bool) {
		if e.guard != nil {
			e.guard.SetHeld(on)
		}
	})
	bind("ccCloseNow", func() {
		if e.guard != nil {
			e.guard.CloseNow()
		}
	})
}

// settingsSet is the ccSettingsSet handler: it keeps the current Root,
// normalizes, writes what differs from the box to e.settingsPath and returns
// the settings the file holds then.
func settingsSet(e bindEnv, s centre.Settings) (centre.Settings, error) {
	cur := e.settings.get()
	s.Root = cur.Root
	// The horizon lives in znd.json now (ccPlanWeeksSet). The old weeks stays as it was, so the
	// migration read still finds it while znd.json has no plan_weeks.
	s.Weeks = cur.Weeks
	saved, err := centre.SaveSettingsChange(e.settingsPath, cur, s.Normalized())
	if err != nil {
		return e.settings.get(), err
	}
	e.settings.set(saved)
	return saved, nil
}

// settingsNotes is one line per settings file that does not load, empty (never
// nil) when both do: controlcentre.json, and the burnmon.json the controls read.
func settingsNotes(e bindEnv) []string {
	notes := []string{}
	if err := centre.SettingsProblem(e.settingsPath); err != nil {
		notes = append(notes, err.Error()+". Save is refused until the file is right")
	}
	path := pricing.FindConfig(e.exeDir, e.dataDir)
	if _, err := pricing.Load(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		notes = append(notes, err.Error()+". The Control Centre starts with the defaults while the file is wrong: "+
			"correct it, then start the Control Centre again")
	}
	return notes
}

// runBinding is the ccRun handler. A refusal comes back as a view with a nil
// error: the binding drops the value of a call that errors, and the page must
// draw the refusal and the audit file path (spec item 6).
func runBinding(e bindEnv, token string) (RunView, error) {
	v, err := runDecision(e, token)
	if err != nil && v.Refused != "" {
		return v, nil
	}
	return v, err
}

// errNoRoot is the refusal of a read or write below the root while no folder is
// chosen: an empty root must never read the current folder instead.
var errNoRoot = errors.New("no folder is chosen yet; choose one in Settings")

// filePage is the ccFile handler.
func filePage(e bindEnv, path string) (centre.FileText, error) {
	if e.rootNow() == "" {
		return centre.FileText{}, errNoRoot
	}
	return centre.ReadUnitFile(e.rootNow(), path)
}

// commentWrite is the ccComment handler.
func commentWrite(e bindEnv, req centre.CommentRequest) (centre.CommentResult, error) {
	if e.rootNow() == "" {
		return centre.CommentResult{}, errNoRoot
	}
	return centre.WriteComment(e.rootNow(), e.clock(), rand.Reader, req)
}

// boardPage is the ccBoard handler.
func boardPage(e bindEnv, path string) (centre.BoardPage, error) {
	if e.rootNow() == "" {
		return centre.BoardPage{}, errNoRoot
	}
	return centre.ReadBoard(e.rootNow(), path)
}
