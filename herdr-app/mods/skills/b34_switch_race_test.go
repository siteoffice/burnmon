package skillspanel

// Morning repair B34.1 (b), Wilco's call of 2026-12-11: the late dry-run reply fix of the Rules switch (run B31,
// strip identity) also holds for the Skills switch. A reply that comes after the strip was dropped or replaced
// (Cancel, Escape, another Disable) must not bring the strip back, and a late Confirm result must not overwrite
// a newer strip.

import (
	"strings"
	"testing"
)

func TestB34SkillsLateDryRunReplyDoesNotRevive(t *testing.T) {
	src := readFile(t, "main.js")
	press := src[strings.Index(src, "  pressSwitch("):strings.Index(src, "  // confirmSwitch:")]
	if !strings.Contains(press, "const mine = {") || !strings.Contains(press, "this.strip = mine;") {
		t.Error("pressSwitch must keep the strip object it started with")
	}
	reply := press[strings.Index(press, "await zndSwitch("):]
	drop := strings.Index(reply, "if (this.strip !== mine) return;")
	apply := strings.Index(reply, "this.strip = {")
	if drop < 0 {
		t.Fatal("pressSwitch must drop a dry-run reply when the strip is no longer the one it started")
	}
	if apply < drop {
		t.Error("the check of the strip must come before the reply is applied")
	}
}

func TestB34SkillsLateConfirmResultDoesNotOverwriteANewerStrip(t *testing.T) {
	src := readFile(t, "main.js")
	confirm := src[strings.Index(src, "  confirmSwitch("):strings.Index(src, "  // cancelSwitch:")]
	if !strings.Contains(confirm, "const mine = Object.assign({}, st, { phase: \"running\" });") || !strings.Contains(confirm, "this.strip = mine;") {
		t.Error("confirmSwitch must keep the strip object it started with")
	}
	if !strings.Contains(confirm, "if (this.strip === mine) this.strip = {") {
		t.Error("confirmSwitch must set the result only while the strip is still the one it started")
	}
	// The change was written or refused either way, so the skills are read again after a good run.
	if !strings.Contains(confirm, "await this.maybeRun(true);") {
		t.Error("confirmSwitch must read the skills again after a good run, also when the strip changed")
	}
}
