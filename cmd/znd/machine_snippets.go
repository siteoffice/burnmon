package main

import (
	"fmt"
	"regexp"
	"strings"

	"burnmon/internal/machine"
)

// The fix and stop snippets of the Machine panel. Each is PowerShell text for a hand step: the panel opens
// it in the viewer and never runs it. Every snippet says where it runs, and every one that changes
// something says how to undo it. ASCII only (a script with non-ASCII characters does not run on this
// laptop's PowerShell 5.1).

// serviceName is the display name of a Windows service as event 7031 prints it. Anything else (a quote, a
// semicolon) is refused, so a crafted name cannot add a command to the snippet.
var serviceName = regexp.MustCompile(`^[A-Za-z0-9 ._()-]{1,80}$`)

var isoSeconds = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)

// fixSnippet is the text for a check id with a known fix: W5 (a service in a crash loop), W9 (power plan)
// and W10 (Herdr on the slow GPU). subject is the service of W5.
func fixSnippet(id, subject string) string {
	switch id {
	case "W5":
		if !serviceName.MatchString(subject) {
			subject = "SERVICE DISPLAY NAME (type it here, the event log name could not be used)"
		}
		return strings.Join([]string{
			"# Fix W5: a service ends in a crash loop. Your hand step: the panel never runs this.",
			"# runs in: PowerShell, elevated (Run as administrator), any folder",
			"$svc = Get-Service -DisplayName '" + subject + "'",
			"$before = $svc.StartType",
			"Write-Host \"Start type before: $before\"",
			"Stop-Service -InputObject $svc -Force",
			"Set-Service -Name $svc.Name -StartupType Disabled",
			"# undo, same window: Set-Service -Name $svc.Name -StartupType $before; Start-Service -Name $svc.Name",
			"# undo, new window: Get-Service -DisplayName '" + subject + "' | Set-Service -StartupType <the Start type before printed above>; Start-Service -DisplayName '" + subject + "'",
			"",
		}, "\n")
	case "W9":
		return strings.Join([]string{
			"# Fix W9: the plan is Power saver, or the laptop runs on battery (plug it in for the battery case).",
			"# Your hand step: the panel never runs this.",
			"# runs in: PowerShell, not elevated, any folder",
			"$before = powercfg /getactivescheme",
			"Write-Host \"Plan before: $before\"",
			"powercfg /setactive SCHEME_BALANCED",
			"# undo: read the GUID in the line printed above, then powercfg /setactive <that GUID>",
			"",
		}, "\n")
	case "W10":
		return strings.Join([]string{
			"# Fix W10: Windows may draw Herdr on the slow GPU. This sets the per-app choice to high performance.",
			"# Your hand step: the panel never runs this. Herdr must be running, and needs a restart after it.",
			"# runs in: PowerShell, not elevated, any folder",
			"$exe = (Get-Process herdr-app -ErrorAction Stop | Select-Object -First 1).Path",
			"$regPath = 'HKCU:\\Software\\Microsoft\\DirectX\\UserGpuPreferences'",
			"if (-not (Test-Path $regPath)) { New-Item -Path $regPath | Out-Null }",
			"$before = (Get-ItemProperty -Path $regPath -Name $exe -ErrorAction SilentlyContinue).$exe",
			"Write-Host \"Choice before: $before\"",
			"Set-ItemProperty -Path $regPath -Name $exe -Value 'GpuPreference=2;'",
			"# undo: if ($before) { Set-ItemProperty -Path $regPath -Name $exe -Value $before } else { Set-ItemProperty -Path $regPath -Name $exe -Value 'GpuPreference=0;' }",
			"# (no choice before: 0 means Windows decides, the same as no value)",
			"",
		}, "\n")
	}
	return ""
}

// stopSnippet is the hand step that stops one lane. It holds the PID and the start time, so a process that
// took the PID after the lane ended is never hit. It names no label: a wall lane has none to show.
func stopSnippet(l machine.Lane) string {
	if l.PID <= 0 || !isoSeconds.MatchString(l.StartedAt) {
		return ""
	}
	return strings.Join([]string{
		fmt.Sprintf("# Stop one lane: process %d (%s). Your hand step: the panel never runs this.", l.PID, l.Kind),
		"# runs in: PowerShell, not elevated, any folder",
		fmt.Sprintf("$id = %d", l.PID),
		"$started = [datetimeoffset]::Parse('" + l.StartedAt + "').UtcDateTime",
		"$p = Get-Process -Id $id -ErrorAction Stop",
		"if ([math]::Abs(($p.StartTime.ToUniversalTime() - $started).TotalSeconds) -gt 2) { throw 'The PID belongs to another process now. Nothing was stopped.' }",
		"Stop-Process -Id $id",
		"# undo: none. A stopped process stays stopped; start the job again by hand if you need it.",
		"",
	}, "\n")
}
