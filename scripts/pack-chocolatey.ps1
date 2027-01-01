# Pack the Chocolatey package for a published release.
# Usage: pwsh scripts/pack-chocolatey.ps1 vX.Y.Z [output-dir]
# Downloads the release checksums.txt, writes the version and Windows x64 checksum into a copy of
# packaging/chocolatey, and runs choco pack. Prints the path of the .nupkg.
param(
  [Parameter(Mandatory = $true)][string]$Tag,
  [string]$OutDir = (Join-Path ([System.IO.Path]::GetTempPath()) 'boatfactory-choco')
)
$ErrorActionPreference = 'Stop'
if ($Tag -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') { throw "Expected a release tag like v12.4.0, got $Tag" }
$version = $Tag.Substring(1)
$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path $OutDir "src-$version"
if (Test-Path $OutDir) { Remove-Item -Recurse -Force $OutDir }
New-Item -ItemType Directory -Force -Path $work | Out-Null

$sums = (Invoke-WebRequest -UseBasicParsing "https://github.com/zozo123/boat-factory/releases/download/$Tag/checksums.txt").Content
if ($sums -is [byte[]]) { $sums = [System.Text.Encoding]::UTF8.GetString($sums) }
$line = $sums -split "\r?\n" | Where-Object { $_ -match '\s\*?boatfactory-windows-amd64\.exe$' } | Select-Object -First 1
if (-not $line) { throw "checksums.txt for $Tag has no boatfactory-windows-amd64.exe entry" }
$hash = ($line -split '\s+')[0].ToLower()
if ($hash -notmatch '^[0-9a-f]{64}$') { throw "Bad checksum: $hash" }

Copy-Item -Recurse (Join-Path $root 'packaging/chocolatey/*') $work
$nuspec = Join-Path $work 'boatfactory.nuspec'
(Get-Content $nuspec -Raw) -replace '<version>[^<]+</version>', "<version>$version</version>" | Set-Content $nuspec -NoNewline
$install = Join-Path $work 'tools/chocolateyinstall.ps1'
(Get-Content $install -Raw) -replace 'download/v[0-9.]+/', "download/v$version/" -replace 'CHECKSUM_WINDOWS_AMD64', $hash | Set-Content $install -NoNewline

Push-Location $work
try {
  choco pack $nuspec --outdir $OutDir --nologo
  if ($LASTEXITCODE -ne 0) { throw "choco pack failed: $LASTEXITCODE" }
} finally { Pop-Location }
$pkg = Join-Path $OutDir "boatfactory.$version.nupkg"
if (-not (Test-Path $pkg)) { throw "Missing $pkg" }
Write-Output $pkg
