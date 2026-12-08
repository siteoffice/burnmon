package controls

import "testing"

// pinWindows sets the module flag controlsGOOS to "windows" for one test and puts it back. The tests
// that expect the Windows reasons use it, so they give the same result on a Mac runner. Never patch
// os.name or runtime.GOOS for this (house rule 2026-08-13).
func pinWindows(t *testing.T) {
	t.Helper()
	old := controlsGOOS
	controlsGOOS = "windows"
	t.Cleanup(func() { controlsGOOS = old })
}

// Off Windows the reason "agent controls are off here" comes before any missing-claude reason, for
// Stop and Attach alike, even when claude and agent_view are both absent.
func TestDarwinOrderOffWindowsReasonFirst(t *testing.T) {
	old := controlsGOOS
	controlsGOOS = "darwin"
	defer func() { controlsGOOS = old }()
	r := newRig(t)
	r.env.ClaudePath, r.env.ClaudeWhy = "", ""
	r.env.AgentViewOn = false
	r.rebuild()
	a := r.svc.Availability()
	for _, c := range []string{Stop, Attach} {
		if a.Ready[c] || a.Why[c] != WhyAgentOffWindows {
			t.Errorf("%s: ready %v why %q, want %q first", c, a.Ready[c], a.Why[c], WhyAgentOffWindows)
		}
	}
}

// The helper puts the flag back after the test that used it.
func TestPinWindowsPutsTheFlagBack(t *testing.T) {
	before := controlsGOOS
	t.Run("pinned", func(t *testing.T) {
		pinWindows(t)
		if controlsGOOS != "windows" {
			t.Errorf("flag %q inside, want windows", controlsGOOS)
		}
	})
	if controlsGOOS != before {
		t.Errorf("flag %q after, want %q", controlsGOOS, before)
	}
}
