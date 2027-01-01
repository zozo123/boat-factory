$ErrorActionPreference = 'Stop'

# The release ships the Windows x64 binary as a bare .exe (there is no zip), so download it as boatfactory.exe.
# Chocolatey adds a shim for every .exe in the tools folder, which puts boatfactory on PATH.
$toolsDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
$packageArgs = @{
  packageName   = $env:ChocolateyPackageName
  fileFullPath  = Join-Path $toolsDir 'boatfactory.exe'
  url64bit      = 'https://github.com/zozo123/boat-factory/releases/download/v12.4.0/boatfactory-windows-amd64.exe'
  checksum64    = 'CHECKSUM_WINDOWS_AMD64'
  checksumType64 = 'sha256'
}
Get-ChocolateyWebFile @packageArgs
