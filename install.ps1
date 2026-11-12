#Requires -Version 5.1
<#
.SYNOPSIS
  Build and install xxljob onto this Windows machine.

.DESCRIPTION
  Builds xxljob.exe from the repo, copies it (and skills/) into
  %USERPROFILE%\.local\bin, ensures that directory is on the user PATH,
  and optionally adds the repo root to PATH (plumelog/nacos style).
  Then runs: xxljob skills install --force

.PARAMETER SkipPath
  Do not modify user PATH.

.PARAMETER SkipSkills
  Do not run skills install.

.PARAMETER SkipRepoPath
  Do not add the repo directory to user PATH (only .local\bin).
#>
[CmdletBinding()]
param(
  [switch]$SkipPath,
  [switch]$SkipSkills,
  [switch]$SkipRepoPath
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$LocalBin = Join-Path $env:USERPROFILE ".local\bin"

function Ensure-UserPath([string]$Dir) {
  $normDir = [System.IO.Path]::GetFullPath($Dir).TrimEnd("\")
  $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
  $parts = @()
  if ($userPath) { $parts = $userPath -split ";" | Where-Object { $_ -ne "" } }
  $has = $false
  foreach ($p in $parts) {
    try {
      if ([System.IO.Path]::GetFullPath($p).TrimEnd("\") -ieq $normDir) { $has = $true; break }
    } catch {}
  }
  if (-not $has) {
    $newPath = if ($parts.Count -gt 0) { ($normDir + ";" + ($parts -join ";")) } else { $normDir }
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "Prepended to user PATH: $normDir"
  } else {
    Write-Host "User PATH already contains $normDir"
  }
  if ($env:PATH -notlike "*$normDir*") {
    $env:PATH = "$normDir;$env:PATH"
  }
}

# Prefer local Go toolchain if present
if (Test-Path "D:\tools\go\bin") {
  $env:PATH = "D:\tools\go\bin;" + $env:PATH
}
if (-not $env:GOPROXY) { $env:GOPROXY = "goproxy.cn,direct" }

Push-Location $RepoRoot
try {
  Write-Host "Building xxljob.exe ..."
  go build -o xxljob.exe .
  if ($LASTEXITCODE -ne 0) { throw "go build failed" }
} finally {
  Pop-Location
}

New-Item -ItemType Directory -Force -Path $LocalBin | Out-Null
Copy-Item -Force (Join-Path $RepoRoot "xxljob.exe") (Join-Path $LocalBin "xxljob.exe")
$skillsSrc = Join-Path $RepoRoot "skills"
$skillsDst = Join-Path $LocalBin "skills"
if (Test-Path $skillsSrc) {
  if (Test-Path $skillsDst) {
    Get-ChildItem $skillsDst -Directory -Filter "xxljob-*" -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force
    if (Test-Path (Join-Path $skillsDst "README.md")) {
      # keep other CLIs' skills; only refresh xxljob README if ours
    }
  } else {
    New-Item -ItemType Directory -Force -Path $skillsDst | Out-Null
  }
  Get-ChildItem $skillsSrc -Directory -Filter "xxljob-*" | ForEach-Object {
    $dst = Join-Path $skillsDst $_.Name
    if (Test-Path $dst) { Remove-Item -Recurse -Force $dst }
    Copy-Item -Recurse -Force $_.FullName $dst
  }
  Copy-Item -Force (Join-Path $skillsSrc "README.md") (Join-Path $skillsDst "xxljob-README.md") -ErrorAction SilentlyContinue
  Write-Host "Installed skills/xxljob-* -> $skillsDst"
}

if (-not $SkipPath) {
  Ensure-UserPath $LocalBin
  if (-not $SkipRepoPath) {
    Ensure-UserPath $RepoRoot
  }
}

$exe = Join-Path $LocalBin "xxljob.exe"
& $exe --version
if (-not $SkipSkills) {
  Write-Host "Installing agent skills -> %USERPROFILE%\.agents\skills ..."
  & $exe skills install --force
}

Write-Host "OK: $exe"
Write-Host "Tip: open a new shell, then: Get-Command xxljob; xxljob skills list --check"