package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The seven groups, in the order a full run takes (B7.2 spec item 6).
func TestDevGroupOrder(t *testing.T) {
	want := []string{"fit", "charts", "station", "layout", "pct", "panes", "map", "waits", "gear", "rule19", "shell"}
	var got []string
	for _, g := range devGroups {
		got = append(got, g.Name)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("group order = %v, want %v", got, want)
	}
}

func TestDevGroupsNotEmpty(t *testing.T) {
	for _, g := range devGroups {
		if len(g.Cases) == 0 {
			t.Errorf("group %s has no cases", g.Name)
		}
	}
}

func TestDevCaseInOneGroup(t *testing.T) {
	seen := map[string]string{}
	for _, g := range devGroups {
		for _, c := range g.Cases {
			if c.Run == nil {
				t.Errorf("%s/%s has no Run", g.Name, c.Name)
			}
			if prev, ok := seen[c.Name]; ok {
				t.Errorf("case %s is in %s and %s", c.Name, prev, g.Name)
			}
			seen[c.Name] = g.Name
		}
	}
	for alias, target := range devAliases {
		if _, ok := seen[alias]; ok {
			t.Errorf("alias %s is also a case", alias)
		}
		if _, ok := seen[target]; !ok {
			t.Errorf("alias %s points at %s, which is no case", alias, target)
		}
	}
}

// Every old name d0 to d43 still runs, as a case or an alias, and is a dev
// check; so are the group and group/case names. d42 (the drag handles) is
// gone with the drag bars (2026-11-15) and must not resolve.
func TestOldNamesResolve(t *testing.T) {
	// d42 (the drag handles) is retired with the drag bars (2026-11-15) and
	// must not resolve; d34 (the B7 fill) runs d47 through devAliases.
	if checks["d42"] != nil {
		t.Error("d42 still resolves; it was retired")
	}
	if devAliases["d34"] != "d47" {
		t.Errorf("d34 alias = %q, want d47", devAliases["d34"])
	}
	for i := 0; i <= 43; i++ {
		name := fmt.Sprintf("d%d", i)
		if name == "d42" {
			continue
		}
		if checks[name] == nil {
			t.Errorf("old check %s does not resolve", name)
		}
		if !isDevCheck(name) {
			t.Errorf("%s is not a dev check", name)
		}
	}
	for _, g := range devGroups {
		if checks[g.Name] == nil || !isDevCheck(g.Name) {
			t.Errorf("group %s is not a registered dev check", g.Name)
		}
		for _, c := range g.Cases {
			full := g.Name + "/" + c.Name
			if checks[full] == nil || !isDevCheck(full) {
				t.Errorf("%s is not a registered dev check", full)
			}
		}
	}
}

// The w checks stay burnmon.exe checks, "waits" and "shell" do not.
func TestWChecksAreNotDev(t *testing.T) {
	for i := 0; i <= 8; i++ {
		name := fmt.Sprintf("w%d", i)
		if checks[name] == nil {
			t.Errorf("%s not registered", name)
		}
		if isDevCheck(name) {
			t.Errorf("%s counted as a dev check", name)
		}
	}
}

// A group runs its cases in order, backwards on "reverse", passes other args
// through, and stops at the first failure naming group/case.
func TestRunDevGroup(t *testing.T) {
	stubApplyStart(t, func(uintptr, startState) error { return nil })
	var ran []string
	var gotArgs [][]string
	mk := func(name string, fail bool) devCase {
		return devCase{name, func(hwnd uintptr, args []string) error {
			ran = append(ran, name)
			gotArgs = append(gotArgs, args)
			if fail {
				return errors.New("boom")
			}
			return nil
		}}
	}
	g := devGroup{"g", []devCase{mk("a", false), mk("b", false), mk("c", false)}, appStart()}

	if err := runDevGroup(0, g, []string{"x"}); err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.Join(ran, " ") != "a b c" {
		t.Fatalf("order = %v", ran)
	}
	if !reflect.DeepEqual(gotArgs[0], []string{"x"}) {
		t.Fatalf("args = %v, want [x]", gotArgs[0])
	}

	ran, gotArgs = nil, nil
	if err := runDevGroup(0, g, []string{"reverse"}); err != nil {
		t.Fatalf("reverse: %v", err)
	}
	if strings.Join(ran, " ") != "c b a" {
		t.Fatalf("reverse order = %v", ran)
	}
	if len(gotArgs[0]) != 0 {
		t.Fatalf("reverse leaked into case args: %v", gotArgs[0])
	}
	if strings.Join(caseNames(g), " ") != "a b c" {
		t.Fatalf("reverse changed the group itself: %v", caseNames(g))
	}

	ran = nil
	g2 := devGroup{"g", []devCase{mk("a", false), mk("b", true), mk("c", false)}, appStart()}
	err := runDevGroup(0, g2, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "g/b: ") {
		t.Fatalf("err = %v, want it to start with g/b: ", err)
	}
	if strings.Join(ran, " ") != "a b" {
		t.Fatalf("ran after the failure: %v", ran)
	}
}

// latency/gate writes into the real Foreman tree, so only its full name runs
// it. A full run, "dev" and "reverse" take the seven devGroups, which both
// scripts list again as $devGroups: none holds latency. The bare "latency"
// and "gate" do not resolve either, since uicheck.ps1 would send them to
// burnmon.exe; "latency/gate" matches its ^[a-z]+/ route to burnmon-dev.exe.
func TestLatencyNotInDefaultRun(t *testing.T) {
	var names []string
	for _, g := range devGroups {
		names = append(names, g.Name)
		if g.Name == "latency" {
			t.Error("devGroups holds latency")
		}
	}
	for _, script := range []string{"uicheck.ps1", "uicheck-dev.ps1"} {
		got, err := scriptDevGroups(filepath.Join("..", "..", "scripts", script))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, names) {
			t.Errorf("%s $devGroups = %v, want %v", script, got, names)
		}
	}
	if checks["latency/gate"] == nil || !isDevCheck("latency/gate") {
		t.Error("latency/gate is not a registered dev check")
	}
	for _, n := range []string{"latency", "gate"} {
		if checks[n] != nil || isDevCheck(n) {
			t.Errorf("%q resolves; only latency/gate may", n)
		}
	}
}

// scriptDevGroups reads a script's $devGroups = @("fit", ...) line.
func scriptDevGroups(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := regexp.MustCompile(`\$devGroups = @\(([^)]*)\)`).FindSubmatch(b)
	if m == nil {
		return nil, fmt.Errorf("%s: no $devGroups line", path)
	}
	var out []string
	for _, q := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(m[1], -1) {
		out = append(out, string(q[1]))
	}
	return out, nil
}

func caseNames(g devGroup) []string {
	var n []string
	for _, c := range g.Cases {
		n = append(n, c.Name)
	}
	return n
}

// A cold launch right after a build is slower than 3 s before any window
// exists (B20f.2 run 1, B20f.4 run 1), so scripts\uicheck.ps1 launches
// burnmon.exe once, unchecked, before w1 (Wilco, 2026-12-04, B20f.6). The
// script has no runner of its own, so this reads its text: the warm-up
// function exists, w1 runs only after it, it waits for a window for at most
// 15 s, stops the exe, prints its own window time, and cannot fail the run.
func TestUicheckScriptWarmsUpBeforeW1(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "scripts", "uicheck.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	def := regexp.MustCompile(`(?s)function Invoke-BurnmonWarmup\b.*?\r?\n}\r?\n`).FindString(src)
	if def == "" {
		t.Fatal("uicheck.ps1 has no function Invoke-BurnmonWarmup")
	}
	for _, want := range []string{"Start-Process", "AddSeconds(15)", "Stop-Process", "warm-up: window after"} {
		if !strings.Contains(def, want) {
			t.Errorf("Invoke-BurnmonWarmup does not hold %q", want)
		}
	}
	if regexp.MustCompile(`\bexit\b|\bthrow\b`).MatchString(def) {
		t.Error("Invoke-BurnmonWarmup may exit or throw: the warm-up must never fail the run")
	}
	// Measured on 2026-12-05 (B20f.6, 20 runs): the window exists at about
	// 1.6 s but paints after 3 s, so a warm-up that stops at the window never
	// warms the WebView2 engine. It stays open a settle time after the window.
	if !strings.Contains(def, "$settleMs") || !strings.Contains(def, "Start-Sleep -Milliseconds $settleMs") {
		t.Error("Invoke-BurnmonWarmup does not hold the exe open for $settleMs after its window exists")
	}
	if strings.Contains(def, "BURNMON_UICHECK") {
		t.Error("the warm-up is unchecked: it must not touch BURNMON_UICHECK")
	}
	call := strings.Index(src[strings.Index(src, def)+len(def):], "Invoke-BurnmonWarmup")
	w1Run := strings.Index(src, "go run . $sm")
	if call < 0 || w1Run < 0 {
		t.Fatalf("call of the warm-up or the w1 run not found (call %d, w1 %d)", call, w1Run)
	}
	if callAt := strings.Index(src, def) + len(def) + call; callAt > w1Run {
		t.Error("the warm-up is called after the w1 run, it must come before")
	}
}
