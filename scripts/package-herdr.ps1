# Makes the Windows zip of the Herdr cockpit: dist\herdr-cockpit-<tag>-windows-amd64.zip. Run .\build.ps1 first: it makes
# znd.exe and the stamp.json of each panel.
#   .\scripts\package-herdr.ps1 -Tag v0.7.0
# It ends with a check: every file of herdr-app that git knows, without the Go tests, must be in the zip, and nothing else.
param([Parameter(Mandatory = $true)][string]$Tag)
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot)
if ($Tag -notmatch '^[A-Za-z0-9._-]+$') { throw "a tag holds letters, digits, dots and dashes only: $Tag" }
if (-not (Test-Path znd.exe)) { throw "znd.exe is missing: run .\build.ps1 first" }

$files = @(git ls-files herdr-app | Where-Object { $_ -notlike "*.go" })
if ($LASTEXITCODE -ne 0 -or $files.Count -eq 0) { throw "git lists no files under herdr-app" }
foreach ($mod in Get-ChildItem -Directory herdr-app\mods) {
  $stamp = "herdr-app/mods/$($mod.Name)/stamp.json"
  if (-not (Test-Path $stamp)) { throw "$stamp is missing: run .\build.ps1 first" }
  $files += $stamp
}

$name = "herdr-cockpit-$Tag-windows-amd64"
$zip = "dist\$name.zip"
if (Test-Path $zip) { throw "$zip exists already: move it away first" }
$stage = Join-Path ([IO.Path]::GetTempPath()) ("znd-pack-" + [Guid]::NewGuid().ToString("N"))
$top = Join-Path $stage $name
$want = @{}
function Add-File($source, $rel) {
  $target = Join-Path $top $rel
  New-Item -ItemType Directory -Force (Split-Path $target) | Out-Null
  Copy-Item -LiteralPath $source -Destination $target
  $script:want["$name/$($rel -replace '\\', '/')"] = $true
}
foreach ($f in $files) { Add-File $f $f }
Add-File "znd.exe" "znd.exe"
Add-File "packaging\herdr\install.ps1" "install.ps1"
Add-File "packaging\herdr\README-FIRST.txt" "README-FIRST.txt"
Add-File "CHANGELOG.md" "CHANGELOG.md"
Add-File "LICENSE" "LICENSE"
Add-File "THIRD-PARTY.md" "THIRD-PARTY.md"

New-Item -ItemType Directory -Force dist | Out-Null
Compress-Archive -Path $top -DestinationPath $zip
Remove-Item -Recurse -Force $stage   # the stage folder made above, in the temp folder

Add-Type -AssemblyName System.IO.Compression.FileSystem
$read = [IO.Compression.ZipFile]::OpenRead((Resolve-Path $zip))
$have = @($read.Entries | Where-Object { $_.Name } | ForEach-Object { $_.FullName -replace '\\', '/' })
$read.Dispose()
$missing = @($want.Keys | Where-Object { $have -notcontains $_ })
$extra = @($have | Where-Object { -not $want.ContainsKey($_) })
if ($missing -or $extra) { throw "the zip is not right. Missing: $($missing -join ', '). Not expected: $($extra -join ', ')" }
"Made $zip with $($have.Count) files, $([math]::Round((Get-Item $zip).Length / 1MB, 1)) MB"
