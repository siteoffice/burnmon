# Builds burnmon-cli.exe (console CLI), burnmon.exe (windowed app),
# burnmon-dev.exe (the BurnMon Dev monitor, Windows-only) and
# controlcentre.exe (the Control Centre window).
# Naming convention flipped 2026-08-31: burnmon.exe is now the app. Both
# binaries check for burnmon.json next to the exe first, then fall back
# to %LOCALAPPDATA%\burnmon\burnmon.json (see cmd/burnmon/main.go
# appDataDir), so dropping the exe and burnmon.json in one portable
# folder works for either. Run from the project root in PowerShell:
# .\build.ps1
# A release build names its tag: .\build.ps1 -Version v1.2.3. Without it znd --version says dev.
# First run needs internet access (go mod tidy + go-winres download).
# If build.local.ps1 exists next to this script (gitignored, machine-local),
# it runs afterward for any private post-build step, such as copying the
# built app into another folder outside this repo.
param([string]$Version = "")
$ErrorActionPreference = "Stop"
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "Go is not installed. Install it first: winget install GoLang.Go, then re-run."
    exit 1
}
Set-Location $PSScriptRoot
$goWinres = "go-winres"
if (-not (Get-Command go-winres -ErrorAction SilentlyContinue)) {
    $gopathBin = Join-Path (go env GOPATH) "bin\go-winres.exe"
    if (-not (Test-Path $gopathBin)) {
        Write-Host "Installing go-winres (one-time)..."
        go install github.com/tc-hib/go-winres@latest
    }
    $goWinres = $gopathBin
}
& $goWinres make --in winres\cli.json --out cmd\burnmon-cli\rsrc
if ($LASTEXITCODE -ne 0) { Write-Host "go-winres failed for CLI; building without icon." }
& $goWinres make --in winres\app.json --out cmd\burnmon\rsrc
if ($LASTEXITCODE -ne 0) { Write-Host "go-winres failed for app; building without icon." }
& $goWinres make --in winres\burnmon-dev.json --out cmd\burnmon-dev\rsrc
if ($LASTEXITCODE -ne 0) { Write-Host "go-winres failed for burnmon-dev; building without icon." }
& $goWinres make --in winres\controlcentre.json --out cmd\controlcentre\rsrc
if ($LASTEXITCODE -ne 0) { Write-Host "go-winres failed for controlcentre; building without icon." }
& $goWinres make --in winres\znd.json --out cmd\znd\rsrc
if ($LASTEXITCODE -ne 0) { Write-Host "go-winres failed for znd; building without icon." }
go mod tidy
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w" -o burnmon-cli.exe .\cmd\burnmon-cli
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go build -trimpath -ldflags "-s -w -H windowsgui" -o burnmon.exe .\cmd\burnmon
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go build -trimpath -ldflags "-s -w -H windowsgui" -o burnmon-dev.exe .\cmd\burnmon-dev
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go build -trimpath -ldflags "-s -w -H windowsgui" -o controlcentre.exe .\cmd\controlcentre
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
# The commit and the date go into znd.exe (znd --version) and into a stamp.json in each Herdr mod folder,
# so the Settings page can say which build runs (run B26). stamp.json is not committed.
$stampCommit = "unknown"
$stampDate = Get-Date -Format "yyyy-MM-dd"
try { $c = (git rev-parse --short HEAD 2>$null); if ($LASTEXITCODE -eq 0 -and $c) { $stampCommit = $c.Trim() } } catch { }
go build -trimpath -ldflags "-s -w -X main.version=$Version -X main.commit=$stampCommit -X main.buildDate=$stampDate" -o znd.exe .\cmd\znd
Get-ChildItem -Directory herdr-app\mods | ForEach-Object {
    $stamp = '{"commit": "' + $stampCommit + '", "date": "' + $stampDate + '"}'
    [System.IO.File]::WriteAllText((Join-Path $_.FullName "stamp.json"), $stamp)
}
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host "Built burnmon-cli.exe (CLI), burnmon.exe (app), burnmon-dev.exe (BurnMon Dev), controlcentre.exe (Control Centre) and znd.exe (the program the Herdr mods run)"
$localHook = Join-Path $PSScriptRoot "build.local.ps1"
if (Test-Path $localHook) {
    & $localHook
}
