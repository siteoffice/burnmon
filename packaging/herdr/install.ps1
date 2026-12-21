# Puts the ZND Herdr cockpit in the home folder of the Herdr app and znd.exe in a program folder.
# Run it from the unzipped folder:
#   powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1 -DryRun
#   powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
# It deletes nothing. A file it replaces is first copied to <app home>\znd-old\<date and time>. It uses no network.
param(
  [string]$AppHome = $(if ($env:HERDR_APP_HOME) { $env:HERDR_APP_HOME } else { Join-Path $env:USERPROFILE ".config\herdr-app" }),
  [string]$ProgramDir = (Join-Path $env:LOCALAPPDATA "Programs\znd"),
  [switch]$NoPath,   # leave the PATH of the user alone
  [switch]$DryRun    # print the plan, change nothing
)
$ErrorActionPreference = "Stop"
$from = Join-Path $PSScriptRoot "herdr-app"
$znd = Join-Path $PSScriptRoot "znd.exe"
if (-not (Test-Path -LiteralPath $from) -or -not (Test-Path -LiteralPath $znd)) {
  throw "herdr-app or znd.exe is not next to this script. Unzip the whole download first."
}
$default = Join-Path $env:USERPROFILE ".config\herdr-app"
if (-not $DryRun -and $AppHome -eq $default -and (Get-Process herdr-app -ErrorAction SilentlyContinue)) {
  throw "Herdr is open. Close every Herdr window, then run this again."
}
$old = Join-Path $AppHome ("znd-old\" + (Get-Date -Format "yyyyMMdd-HHmmss"))

$new = 0; $replaced = 0; $same = 0
function Same($a, $b) {
  if ((Get-Item -LiteralPath $a).Length -ne (Get-Item -LiteralPath $b).Length) { return $false }
  return (Get-FileHash -LiteralPath $a).Hash -eq (Get-FileHash -LiteralPath $b).Hash
}
function Put($source, $target, $backup) {
  if (Test-Path -LiteralPath $target) {
    if (Same $source $target) { $script:same++; return }
    $script:replaced++
    if ($DryRun) { return }
    New-Item -ItemType Directory -Force (Split-Path $backup) | Out-Null
    Copy-Item -LiteralPath $target -Destination $backup
  } else {
    $script:new++
    if ($DryRun) { return }
    New-Item -ItemType Directory -Force (Split-Path $target) | Out-Null
  }
  Copy-Item -LiteralPath $source -Destination $target -Force
}

# znd.exe first: Windows refuses to replace it while it runs, and then nothing else has changed yet
Put $znd (Join-Path $ProgramDir "znd.exe") (Join-Path $old "znd.exe")
$root = (Get-Item -LiteralPath $from).FullName.TrimEnd("\", "/")
foreach ($f in Get-ChildItem -LiteralPath $from -Recurse -File) {
  $rel = $f.FullName.Substring($root.Length + 1)
  Put $f.FullName (Join-Path $AppHome $rel) (Join-Path $old $rel)
}

$onPath = @("$env:Path;$([Environment]::GetEnvironmentVariable('Path', 'User'))" -split ";" | ForEach-Object { $_.TrimEnd("\") }) -contains $ProgramDir.TrimEnd("\")
$word = if ($DryRun) { "Would install" } else { "Installed" }
"$word the ZND Herdr cockpit"
"  app home:  $AppHome"
"  znd.exe:   $ProgramDir"
"  files:     $new new, $replaced replaced, $same already there"
if ($replaced) { "  old files: $old" }
if ($onPath) {
  "  PATH:      already holds the program folder"
} elseif ($NoPath) {
  "  PATH:      not changed. The panels start 'znd' by name, so add the program folder to your PATH."
} elseif ($DryRun) {
  "  PATH:      would add the program folder to the PATH of your user"
} else {
  # read and write the raw value, so entries such as %USERPROFILE%\bin stay as they are
  $key = Get-Item "HKCU:\Environment"
  $raw = [string]$key.GetValue("Path", "", "DoNotExpandEnvironmentNames")
  Set-ItemProperty "HKCU:\Environment" -Name Path -Type ExpandString -Value ((@($raw.TrimEnd(";"), $ProgramDir) | Where-Object { $_ }) -join ";")
  [Environment]::SetEnvironmentVariable("ZND_PATH_CHANGED", $null, "User")   # tells Windows that the environment changed
  "  PATH:      program folder added for your user"
}
if (-not $DryRun) {
  "Next: start Herdr and press Ctrl+Shift+L until the ZND cockpit shows (layout 'groundwork')."
}
